package settings

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// base is the numbering a new venue has, as the screen would send it.
func base() NumberingInput {
	return NumberingInput{
		InvoiceSeries: "INV", CreditSeries: "CN", Template: "{prefix}/{fy:short}/{seq:06d}",
		FinancialYearStartMonth: 4, CashRoundingStep: 50,
	}
}

func with(f func(*NumberingInput)) NumberingInput {
	in := base()
	f(&in)
	return in
}

// stock is what the venue's numbering reads as with nothing changed.
func stock() NumberingInput {
	in := base()
	in.InvoicePrefix, in.CreditPrefix = "INV", "CN"
	in.CashRoundingRule = "half_up" // a venue that has not chosen (ADR-548)
	return in
}

// issue gives the venue an invoice in series code, at its next sequence, in
// the financial year starting 2026: as a sale would have.
func issue(t *testing.T, d *db.DB, code, no string) {
	t.Helper()
	ctx := context.Background()
	if _, err := d.Writer().ExecContext(ctx,
		`INSERT INTO orders (public_id, venue_id, channel, status, last_seq, opened_at, updated_at)
		 VALUES (?, 1, 'counter', 'closed', 1, ?, ?)`, "ord_"+no[:3]+no[len(no)-2:], now, now); err != nil {
		t.Fatal(err)
	}
	err := d.WriteTx(ctx, func(q *gen.Queries) error {
		seq, err := q.NextInvoiceSeq(ctx, gen.NextInvoiceSeqParams{VenueID: 1, Series: code, FyStart: 2026})
		if err != nil {
			return err
		}
		_, err = q.CreateInvoice(ctx, gen.CreateInvoiceParams{
			VenueID: 1, OrderID: 1, Series: code, FyStart: 2026, Seq: seq, InvoiceNo: no, IssuedAt: now,
		})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestNumberingOfANewVenue(t *testing.T) {
	s, _ := newService(t)
	got, err := s.Numbering(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	want := Numbering{
		NumberingInput: stock(),
		Currency:       "INR", NextInvoiceNo: "INV/26-27/000001", NextCreditNo: "CN/26-27/000001",
		NumberLimit: 16, FYLocked: false, MaxRoundingStep: 100,
	}
	if got != want {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
	if _, err := s.Numbering(context.Background(), 99); !errors.Is(err, ErrNoVenue) {
		t.Fatalf("an unknown venue: %v", err)
	}
}

// TestNumberingRefusalsSayWhatToDo: a template that cannot number an
// invoice is told what to change, not the chain of causes that found it
// ("That cannot issue a number: venue is not configured to sell: invoice
// series: ..."; EB-19, Phase 20 Task 49e, ADR-678).
func TestNumberingRefusalsSayWhatToDo(t *testing.T) {
	tests := []struct {
		name, template, field, want string
	}{
		{"a { not closed", "{prefix}/{fy:short}/{seq", "template", "A { in the template is not closed: each { } holds one part, like {seq:06d}."},
		{"a } with no {", "{prefix}/{fy:short}/{seq:06d}}", "template", "A } in the template has no { before it."},
		{"a part mez does not know", "{prefix}/{fy:short}/{sq:06d}", "template",
			"The template has {sq:06d}, which mez does not know: use {prefix}, {fy}, {fy:short}, {seq} or {seq:06d}."},
		{"a sequence that cannot be read", "{prefix}/{fy:short}/{seq:6}", "template", "{seq:6} cannot be read: write it as {seq:06d}, with 1 to 18 digits."},
		{"no sequence", "{prefix}/{fy:short}", "template", "The template needs {seq}, where each invoice's own number goes."},
		{"two sequences", "{prefix}/{fy:short}/{seq}/{seq}", "template", "The template has {seq} 2 times: it needs it once, where each invoice's own number goes."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newService(t)
			err := s.UpdateNumbering(context.Background(), 1, with(func(in *NumberingInput) { in.Template = tt.template }))
			var inv *Invalid
			if !errors.As(err, &inv) || inv.Field != tt.field || inv.Message != tt.want {
				t.Errorf("got %v, want %q on %s", err, tt.want, tt.field)
			}
		})
	}
	t.Run("a number too long", func(t *testing.T) {
		s, _ := newService(t)
		err := s.UpdateNumbering(context.Background(), 1, with(func(in *NumberingInput) { in.Template = "{prefix}/{fy}/{seq:06d}" }))
		var inv *Invalid
		if !errors.As(err, &inv) || inv.Field != "template" ||
			!strings.HasSuffix(inv.Message, "characters: an invoice number may be 16. Shorten the prefix or the template.") ||
			strings.Contains(inv.Message, "configured") || strings.Contains(inv.Message, "series:") {
			t.Errorf("got %v", err)
		}
	})
}

func TestUpdateNumberingRefusals(t *testing.T) {
	tests := []struct {
		name  string
		in    NumberingInput
		field string
	}{
		{"lower case codes are made capitals", with(func(in *NumberingInput) { in.InvoiceSeries = "nf" }), ""},
		{"the same series for both", with(func(in *NumberingInput) { in.CreditSeries = "INV" }), "credit_series"},
		{"a series code with a slash", with(func(in *NumberingInput) { in.InvoiceSeries = "A/B" }), "invoice_series"},
		{"a long prefix", with(func(in *NumberingInput) { in.InvoicePrefix = "ABCDEFGHI" }), "invoice_prefix"},
		{"braces in a prefix", with(func(in *NumberingInput) { in.CreditPrefix = "{x}" }), "credit_prefix"},
		{"a template that does not parse", with(func(in *NumberingInput) { in.Template = "{prefix}/{seq" }), "template"},
		{"a template with no year", with(func(in *NumberingInput) { in.Template = "{prefix}-{seq:06d}" }), "template"},
		{"a template with no prefix", with(func(in *NumberingInput) { in.Template = "{fy:short}/{seq:06d}" }), "template"},
		{"a template with two sequences", with(func(in *NumberingInput) { in.Template = "{prefix}/{seq}/{seq}" }), "template"},
		{"a number too long for GST", with(func(in *NumberingInput) { in.Template = "{prefix}/{fy}/{seq:06d}" }), "template"},
		{"one prefix for both", with(func(in *NumberingInput) { in.InvoicePrefix, in.CreditPrefix = "X", "X" }), "credit_prefix"},
		{"month 13", with(func(in *NumberingInput) { in.FinancialYearStartMonth = 13 }), "financial_year_start_month"},
		{"month 0", with(func(in *NumberingInput) { in.FinancialYearStartMonth = 0 }), "financial_year_start_month"},
		{"a rounding step of 0", with(func(in *NumberingInput) { in.CashRoundingStep = 0 }), "cash_rounding_step"},
		{"a step over a rupee", with(func(in *NumberingInput) { in.CashRoundingStep = 101 }), "cash_rounding_step"},
		{"a step of a rupee", with(func(in *NumberingInput) { in.CashRoundingStep = 100 }), ""},
		{"no rounding", with(func(in *NumberingInput) { in.CashRoundingStep = 1 }), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newService(t)
			ctx := context.Background()
			err := s.UpdateNumbering(ctx, 1, tt.in)
			var inv *Invalid
			switch {
			case tt.field == "" && err != nil:
				t.Fatal(err)
			case tt.field != "" && (!errors.As(err, &inv) || inv.Field != tt.field):
				t.Fatalf("want a refusal of %q, got %v", tt.field, err)
			}
			if tt.field == "" {
				return
			}
			got, err := s.Numbering(ctx, 1)
			if err != nil {
				t.Fatal(err)
			}
			if got.NumberingInput != stock() {
				t.Fatalf("a refused save was kept: %+v", got.NumberingInput)
			}
		})
	}
}

func TestDefaultsAreNotStoredSoPrefixesKeepFollowingTheirCode(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	if err := s.UpdateNumbering(ctx, 1, base()); err != nil {
		t.Fatal(err)
	}
	o, err := s.Read(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range o.Entries {
		if e.Set {
			t.Errorf("%s was stored though it is the default", e.Key)
		}
	}

	// Renaming the series with no prefix given: the prefix comes along.
	if err := s.UpdateNumbering(ctx, 1, with(func(in *NumberingInput) { in.InvoiceSeries = "NF" })); err != nil {
		t.Fatal(err)
	}
	got, err := s.Numbering(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.InvoicePrefix != "NF" || got.NextInvoiceNo != "NF/26-27/000001" {
		t.Fatalf("%+v", got)
	}
}

// TestPrefixesAreKeptInCapitals: a prefix is saved as the screens show it,
// in capitals, so "cc" typed is CC/26-27/000001 on paper (SET-15). One kept
// in small letters before the rule is kept while it is sent back as it
// stands, and goes to capitals once it is changed.
func TestPrefixesAreKeptInCapitals(t *testing.T) {
	tests := []struct {
		name               string
		kept               string // an invoice prefix stored before the save, or ""
		invoice, credit    string // as typed
		wantInv, wantCred  string
		wantNextInvoice    string
		wantNextCreditNote string
	}{
		{"small letters are made capitals", "", "cc", "cr", "CC", "CR", "CC/26-27/000001", "CR/26-27/000001"},
		{"mixed, with spaces round it", "", " Ab1 ", "", "AB1", "CN", "AB1/26-27/000001", "CN/26-27/000001"},
		{"capitals stay as they are", "", "NF", "NFC", "NF", "NFC", "NF/26-27/000001", "NFC/26-27/000001"},
		{"one kept before the rule, sent back", "cc", "cc", "", "cc", "CN", "cc/26-27/000001", "CN/26-27/000001"},
		{"one kept before the rule, changed", "cc", "dd", "", "DD", "CN", "DD/26-27/000001", "CN/26-27/000001"},
		{"one kept before the rule, typed in capitals", "cc", "CC", "", "CC", "CN", "CC/26-27/000001", "CN/26-27/000001"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, d := newService(t)
			ctx := context.Background()
			if tt.kept != "" {
				err := d.WriteTx(ctx, func(q *gen.Queries) error {
					return q.SetSetting(ctx, gen.SetSettingParams{VenueID: 1, Key: "invoice.prefix", Value: tt.kept, UpdatedAt: now})
				})
				if err != nil {
					t.Fatal(err)
				}
			}
			in := with(func(in *NumberingInput) {
				in.InvoicePrefix, in.CreditPrefix, in.CashRoundingStep = tt.invoice, tt.credit, 100
			})

			preview, err := s.PreviewNumbering(ctx, 1, in)
			if err != nil {
				t.Fatal(err)
			}
			if preview.InvoicePrefix != tt.wantInv || preview.NextInvoiceNo != tt.wantNextInvoice {
				t.Errorf("preview: %q, next %q; want %q, %q", preview.InvoicePrefix, preview.NextInvoiceNo, tt.wantInv, tt.wantNextInvoice)
			}

			if err := s.UpdateNumbering(ctx, 1, in); err != nil {
				t.Fatal(err)
			}
			got, err := s.Numbering(ctx, 1)
			if err != nil {
				t.Fatal(err)
			}
			if got.InvoicePrefix != tt.wantInv || got.CreditPrefix != tt.wantCred ||
				got.NextInvoiceNo != tt.wantNextInvoice || got.NextCreditNo != tt.wantNextCreditNote || got.CashRoundingStep != 100 {
				t.Errorf("saved %+v\nwant prefixes %q and %q, next %q and %q", got, tt.wantInv, tt.wantCred, tt.wantNextInvoice, tt.wantNextCreditNote)
			}
		})
	}
}

// TestASettingPrefixIsKeptInCapitals: the settings' own path keeps a prefix
// as the numbering screen does: in capitals, and one kept in small letters
// before the rule as it is while it is sent back unchanged.
func TestASettingPrefixIsKeptInCapitals(t *testing.T) {
	s, d := newService(t)
	ctx := context.Background()
	if err := s.Set(ctx, 1, map[string]string{"invoice.prefix": " nf ", "credit_note.prefix": "nfc"}); err != nil {
		t.Fatal(err)
	}
	got, err := s.Numbering(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.InvoicePrefix != "NF" || got.CreditPrefix != "NFC" || got.NextInvoiceNo != "NF/26-27/000001" {
		t.Errorf("%+v", got)
	}

	err = d.WriteTx(ctx, func(q *gen.Queries) error {
		return q.SetSetting(ctx, gen.SetSettingParams{VenueID: 1, Key: "invoice.prefix", Value: "cc", UpdatedAt: now})
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct{ typed, want string }{{"cc", "cc"}, {" cc ", "cc"}, {"dd", "DD"}} {
		if err := s.Set(ctx, 1, map[string]string{"invoice.prefix": step.typed}); err != nil {
			t.Fatal(err)
		}
		if got, err := s.Numbering(ctx, 1); err != nil || got.InvoicePrefix != step.want {
			t.Errorf("after setting %q: %q, %v; want %q", step.typed, got.InvoicePrefix, err, step.want)
		}
	}
}

func TestNumberingAfterNumbersAreIssued(t *testing.T) {
	s, d := newService(t)
	ctx := context.Background()
	issue(t, d, "INV", "INV/26-27/000001")

	got, err := s.Numbering(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !got.FYLocked || got.NextInvoiceNo != "INV/26-27/000002" {
		t.Fatalf("%+v", got)
	}

	// The financial year start is fixed now.
	err = s.UpdateNumbering(ctx, 1, with(func(in *NumberingInput) { in.FinancialYearStartMonth = 1 }))
	var inv *Invalid
	if !errors.Is(err, ErrNumberingLocked) || !errors.As(err, &inv) || inv.Field != "financial_year_start_month" {
		t.Fatalf("moving the financial year: %v", err)
	}
	if got, _ = s.Numbering(ctx, 1); got.FinancialYearStartMonth != 4 {
		t.Fatal("the refused year was kept")
	}

	// A prefix change continues the same counter.
	if err := s.UpdateNumbering(ctx, 1, with(func(in *NumberingInput) { in.InvoicePrefix = "AB" })); err != nil {
		t.Fatal(err)
	}
	if got, _ = s.Numbering(ctx, 1); got.NextInvoiceNo != "AB/26-27/000002" {
		t.Fatalf("after a prefix change: %s", got.NextInvoiceNo)
	}

	// So does a template change, and the rounding changes freely.
	err = s.UpdateNumbering(ctx, 1, with(func(in *NumberingInput) {
		in.Template, in.CashRoundingStep = "{prefix}-{fy:short}-{seq:04d}", 1
	}))
	if err != nil {
		t.Fatal(err)
	}
	if got, _ = s.Numbering(ctx, 1); got.NextInvoiceNo != "INV-26-27-0002" || got.CashRoundingStep != 1 {
		t.Fatalf("after a template change: %+v", got)
	}
}

func TestANewSeriesMustNotRepeatAnIssuedNumber(t *testing.T) {
	s, d := newService(t)
	ctx := context.Background()
	issue(t, d, "INV", "INV/26-27/000001")

	// A new code starts at 1. Keeping the old prefix would write the first
	// number a second time.
	err := s.UpdateNumbering(ctx, 1, with(func(in *NumberingInput) { in.InvoiceSeries, in.InvoicePrefix = "NF", "INV" }))
	var inv *Invalid
	if !errors.Is(err, ErrNumberTaken) || !errors.As(err, &inv) || inv.Field != "invoice_prefix" {
		t.Fatalf("a renamed series on the old prefix: %v", err)
	}
	if got, _ := s.Numbering(ctx, 1); got.InvoiceSeries != "INV" {
		t.Fatalf("the refused series was kept: %+v", got)
	}

	// With its own prefix it is a new run at 1.
	if err := s.UpdateNumbering(ctx, 1, with(func(in *NumberingInput) { in.InvoiceSeries = "NF" })); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Numbering(ctx, 1); got.NextInvoiceNo != "NF/26-27/000001" {
		t.Fatalf("%s", got.NextInvoiceNo)
	}

	// Going back to INV continues INV's own counter: its number 1 is used.
	if err := s.UpdateNumbering(ctx, 1, base()); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Numbering(ctx, 1); got.NextInvoiceNo != "INV/26-27/000002" {
		t.Fatalf("back to INV: %s", got.NextInvoiceNo)
	}
}

func TestACreditSeriesMustNotRepeatAnIssuedNumber(t *testing.T) {
	s, d := newService(t)
	ctx := context.Background()
	issue(t, d, "INV", "INV/26-27/000001")
	if _, err := d.Writer().ExecContext(ctx, `INSERT INTO invoice_series (venue_id, series, fy_start, last_seq) VALUES (1, 'CN', 2026, 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Writer().ExecContext(ctx,
		`INSERT INTO credit_notes (venue_id, order_id, series, fy_start, seq, credit_no, against_invoice_no, total_minor, issued_at)
		 VALUES (1, 1, 'CN', 2026, 1, 'CN/26-27/000001', 'INV/26-27/000001', 100, ?)`, now); err != nil {
		t.Fatal(err)
	}
	err := s.UpdateNumbering(ctx, 1, with(func(in *NumberingInput) { in.CreditSeries, in.CreditPrefix = "CR", "CN" }))
	var inv *Invalid
	if !errors.Is(err, ErrNumberTaken) || !errors.As(err, &inv) || inv.Field != "credit_prefix" {
		t.Fatalf("a renamed credit series on the old prefix: %v", err)
	}
}

func TestTheFinancialYearCanMoveBeforeAnythingIsIssued(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	if err := s.UpdateNumbering(ctx, 1, with(func(in *NumberingInput) { in.FinancialYearStartMonth = 1 })); err != nil {
		t.Fatal(err)
	}
	got, err := s.Numbering(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.FinancialYearStartMonth != 1 || got.NextInvoiceNo != "INV/26/000001" {
		t.Fatalf("%+v", got)
	}
}

func TestNumberingKeepsTheRestOfTheVenue(t *testing.T) {
	s, d := newService(t)
	ctx := context.Background()
	if err := s.UpdateNumbering(ctx, 1, with(func(in *NumberingInput) { in.CashRoundingStep = 10 })); err != nil {
		t.Fatal(err)
	}
	v, err := d.Queries().VenueByID(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if v.Name != "Cafe" || v.TaxProfile != "gst_in" || v.TaxRegistrationID != gstin || v.Timezone != "Asia/Kolkata" || v.CashRoundingStepMinor != 10 {
		t.Fatalf("%+v", v)
	}
	if err := s.UpdateNumbering(ctx, 99, base()); !errors.Is(err, ErrNoVenue) {
		t.Fatalf("an unknown venue: %v", err)
	}
}

// A preview is what a save would give, with nothing saved.
func TestPreviewNumbering(t *testing.T) {
	s, d := newService(t)
	ctx := context.Background()

	got, err := s.PreviewNumbering(ctx, 1, with(func(in *NumberingInput) {
		in.InvoiceSeries, in.Template, in.FinancialYearStartMonth, in.CashRoundingStep = "nf", "{prefix}-{fy:short}-{seq:04d}", 1, 100
	}))
	if err != nil {
		t.Fatal(err)
	}
	// January start: the financial year 2026 is "26", uppercase code, own prefix.
	if got.NextInvoiceNo != "NF-26-0001" || got.NextCreditNo != "CN-26-0001" || got.InvoicePrefix != "NF" ||
		got.FinancialYearStartMonth != 1 || got.CashRoundingStep != 100 || got.Currency != "INR" || got.MaxRoundingStep != 100 {
		t.Fatalf("preview = %+v", got)
	}

	// Nothing was saved.
	if saved, err := s.Numbering(ctx, 1); err != nil || saved.NumberingInput != stock() || saved.NextInvoiceNo != "INV/26-27/000001" {
		t.Fatalf("after the preview: %+v, %v", saved, err)
	}
	o, _ := s.Read(ctx, 1)
	for _, e := range o.Entries {
		if e.Set {
			t.Errorf("%s was stored by a preview", e.Key)
		}
	}
	if v, err := s.db.Queries().VenueByID(ctx, 1); err != nil || v.FinancialYearStartMonth != 4 || v.CashRoundingStepMinor != 50 {
		t.Errorf("the venue row changed: %+v, %v", v, err)
	}

	// It continues the counter of the series it names, as a save would.
	issue(t, d, "INV", "INV/26-27/000001")
	got, err = s.PreviewNumbering(ctx, 1, with(func(in *NumberingInput) { in.InvoicePrefix = "AB" }))
	if err != nil || got.NextInvoiceNo != "AB/26-27/000002" || !got.FYLocked {
		t.Fatalf("with a number issued: %+v, %v", got, err)
	}
}

// A draft a save would refuse is refused by the preview, with the same field.
func TestPreviewNumberingRefusesWhatASaveWould(t *testing.T) {
	tests := []struct {
		name  string
		in    NumberingInput
		field string
	}{
		{"a template with no year", with(func(in *NumberingInput) { in.Template = "{prefix}-{seq:06d}" }), "template"},
		{"the same series for both", with(func(in *NumberingInput) { in.CreditSeries = "INV" }), "credit_series"},
		{"month 13", with(func(in *NumberingInput) { in.FinancialYearStartMonth = 13 }), "financial_year_start_month"},
		{"a step over a rupee", with(func(in *NumberingInput) { in.CashRoundingStep = 101 }), "cash_rounding_step"},
		{"a number too long for GST", with(func(in *NumberingInput) { in.Template = "{prefix}/{fy}/{seq:06d}" }), "template"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newService(t)
			_, err := s.PreviewNumbering(context.Background(), 1, tt.in)
			var inv *Invalid
			if !errors.As(err, &inv) || inv.Field != tt.field {
				t.Fatalf("err = %v, want a refusal of %q", err, tt.field)
			}
		})
	}
	s, d := newService(t)
	issue(t, d, "NF", "NF/26-27/000001")
	// Renaming a series to one whose next number was issued: refused as a save is.
	if err := s.UpdateNumbering(context.Background(), 1, with(func(in *NumberingInput) { in.InvoiceSeries, in.InvoicePrefix = "NF", "NF" })); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PreviewNumbering(context.Background(), 1, with(func(in *NumberingInput) { in.InvoiceSeries, in.InvoicePrefix = "NF", "NF" })); err != nil {
		t.Fatalf("a continuing series: %v", err)
	}
	if _, err := s.PreviewNumbering(context.Background(), 99, base()); !errors.Is(err, ErrNoVenue) {
		t.Errorf("an unknown venue: %v", err)
	}
}

// Moving the financial year under issued numbers is refused by a save but
// previewed, so the screen can show it beside its own note.
func TestPreviewNumberingIgnoresTheYearLock(t *testing.T) {
	s, d := newService(t)
	issue(t, d, "INV", "INV/26-27/000001")
	got, err := s.PreviewNumbering(context.Background(), 1, with(func(in *NumberingInput) { in.FinancialYearStartMonth = 1 }))
	if err != nil || got.FinancialYearStartMonth != 1 || !got.FYLocked {
		t.Fatalf("%+v, %v", got, err)
	}
}

// TestTheCashRoundingRule (ADR-548): half up until the owner chooses, kept
// only when it is not the default, left alone by a save that does not name
// it, and refused, in a save and in a preview, when it is none of the two.
// (That the next order reads it is the order service's test, and make sim's
// probe walks the whole way.)
func TestTheCashRoundingRule(t *testing.T) {
	ctx := context.Background()
	s, d := newService(t)
	stored := func() (string, bool) {
		t.Helper()
		rows, err := d.Queries().SettingsForVenue(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range rows {
			if r.Key == svcorder.SettingCashRounding {
				return r.Value, true
			}
		}
		return "", false
	}
	rule := func() string {
		t.Helper()
		n, err := s.Numbering(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		return n.CashRoundingRule
	}

	if got := rule(); got != "half_up" {
		t.Fatalf("a new venue's rule = %q, want half_up", got)
	}
	if err := s.UpdateNumbering(ctx, 1, with(func(in *NumberingInput) { in.CashRoundingRule = "half_even" })); err != nil {
		t.Fatal(err)
	}
	if v, ok := stored(); rule() != "half_even" || !ok || v != "half_even" {
		t.Fatalf("after choosing half_even: read %q, stored %q %v", rule(), v, ok)
	}
	// A save that does not name the rule (the step alone) keeps it.
	if err := s.UpdateNumbering(ctx, 1, with(func(in *NumberingInput) { in.CashRoundingStep = 100 })); err != nil {
		t.Fatal(err)
	}
	if got := rule(); got != "half_even" {
		t.Errorf("a save without the rule changed it to %q", got)
	}
	// Back to the default: nothing is kept, so the default stands.
	if err := s.UpdateNumbering(ctx, 1, with(func(in *NumberingInput) { in.CashRoundingRule = "half_up" })); err != nil {
		t.Fatal(err)
	}
	if v, ok := stored(); ok {
		t.Errorf("the default was kept as %q", v)
	}
	for _, bad := range []string{"half_down", "Half_Up"} {
		err := s.UpdateNumbering(ctx, 1, with(func(in *NumberingInput) { in.CashRoundingRule = bad }))
		var inv *Invalid
		if !errors.As(err, &inv) || inv.Field != "cash_rounding_rule" {
			t.Errorf("saving %q: %v, want a refusal of cash_rounding_rule", bad, err)
		}
		_, err = s.PreviewNumbering(ctx, 1, with(func(in *NumberingInput) { in.CashRoundingRule = bad }))
		if !errors.As(err, &inv) || inv.Field != "cash_rounding_rule" {
			t.Errorf("previewing %q: %v, want a refusal of cash_rounding_rule", bad, err)
		}
	}
	// Spaces around it are not the owner's choice.
	if err := s.UpdateNumbering(ctx, 1, with(func(in *NumberingInput) { in.CashRoundingRule = " half_even " })); err != nil || rule() != "half_even" {
		t.Errorf("a rule with spaces: %v, read %q", err, rule())
	}
}

// A credit series that shares the invoices' code, as only settings written by
// hand can (the screen refuses it first), is said under the credit series,
// and a fault with no words is not put on the template (ADR-678).
func TestSeriesInvalidSaysWhere(t *testing.T) {
	_, _, err := svcorder.SeriesOf(gen.Venue{TaxProfile: "none", FinancialYearStartMonth: 4}, map[string]string{
		svcorder.SettingInvoiceSeries: "INV", svcorder.SettingCreditSeries: "INV",
	})
	if got := seriesInvalid(err); got.Field != "credit_series" || got.Message != "Credit notes need a series of their own, apart from the invoices'." {
		t.Errorf("a shared series: %+v", got)
	}
	if got := seriesInvalid(svcorder.ErrVenueConfig); got.Field != "template" || strings.Contains(got.Message, "{") {
		t.Errorf("a fault with no words: %+v", got)
	}
}

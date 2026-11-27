package settings

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/service/restored"
)

// clockAt is a clock that reads one moment.
type clockAt time.Time

func (c clockAt) Now() time.Time { return time.Time(c) }

// restoredCafe is a venue numbering SLC/26-27/..., three bills sold, then
// restored at now from a backup a minute behind: INV closed at
// SLC/26-27/000003, and SLC2 started under SL2; CN closed, CN2 under CN2.
func restoredCafe(t *testing.T) (*Service, *db.DB) {
	t.Helper()
	s, d := newService(t)
	ctx := context.Background()
	if err := s.UpdateNumbering(ctx, 1, with(func(in *NumberingInput) { in.InvoiceSeries = "SLC" })); err != nil {
		t.Fatal(err)
	}
	for _, no := range []string{"SLC/26-27/000001", "SLC/26-27/000002", "SLC/26-27/000003"} {
		issue(t, d, "SLC", no)
	}
	if _, err := restored.NewSeries(ctx, d, now, restored.From{Generation: "g", Written: now.Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	got, err := s.Numbering(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.InvoiceSeries != "SLC2" || got.InvoicePrefix != "SL2" || got.NextInvoiceNo != "SL2/26-27/000001" || got.CreditSeries != "CN2" {
		t.Fatalf("the restore left %+v", got)
	}
	return s, d
}

// restoredNumbering is the restored cafe's numbering as the card sends it,
// changed by f.
func restoredNumbering(f func(*NumberingInput)) NumberingInput {
	return with(func(in *NumberingInput) {
		in.InvoiceSeries, in.InvoicePrefix, in.CreditSeries, in.CreditPrefix = "SLC2", "SL2", "CN2", "CN2"
		f(in)
	})
}

// TestTheCardRefusesASeriesARestoreClosed (ADR-689): back to SLC, which
// would write SLC/26-27/000004 and on, numbers a bill printed before the
// failure may carry; SLC's code under another prefix, its counter where the
// backup left it; a prefix whose numbers could be SLC's, either way round;
// the credit notes' the same; and a format that does not lead with the
// prefix. Each refused under its field, by save and by preview alike, and
// nothing saved.
func TestTheCardRefusesASeriesARestoreClosed(t *testing.T) {
	s, _ := restoredCafe(t)
	ctx := context.Background()
	const when = "the restore on 2 Oct 2026"
	cases := []struct {
		name  string
		f     func(*NumberingInput)
		field string
		words string
	}{
		{"back to SLC", func(in *NumberingInput) { in.InvoicePrefix = "SLC" }, "invoice_prefix",
			"Numbers under SLC may be on bills printed before " + when + ". Choose another prefix."},
		{"slc, in small letters", func(in *NumberingInput) { in.InvoicePrefix = "slc" }, "invoice_prefix",
			"Numbers under SLC may be on bills printed before " + when + ". Choose another prefix."},
		{"SLC's code under another prefix", func(in *NumberingInput) { in.InvoiceSeries, in.InvoicePrefix = "SLC", "SLR" }, "invoice_series",
			"Series SLC was closed by " + when + ": its next numbers may be on paper from before it. Choose another series."},
		{"the credit notes' closed code for invoices", func(in *NumberingInput) { in.InvoiceSeries, in.InvoicePrefix = "CN", "SLR" }, "invoice_series",
			"Series CN was closed by " + when + ": its next numbers may be on paper from before it. Choose another series."},
		{"CN for credit notes", func(in *NumberingInput) { in.CreditSeries, in.CreditPrefix = "CN", "CN9" }, "credit_series",
			"Series CN was closed by " + when + ": its next numbers may be on paper from before it. Choose another series."},
		{"back to CN's prefix", func(in *NumberingInput) { in.CreditPrefix = "CN" }, "credit_prefix",
			"Numbers under CN may be on credit notes printed before " + when + ". Choose another prefix."},
		{"another prefix, the same numbers", func(in *NumberingInput) {
			in.InvoicePrefix, in.Template = "SLC/", "{prefix}{fy:short}/{seq:06d}"
		}, "invoice_prefix", "Numbers under SLC/ may be on bills printed before " + when + ". Choose another prefix."},
		{"a prefix whose numbers could be SLC's", func(in *NumberingInput) {
			in.InvoicePrefix, in.CreditPrefix, in.Template = "SL", "CR", "{prefix}{seq:06d}/{fy:short}"
		}, "invoice_prefix", "Numbers under SL could be ones under SLC, which may be on bills printed before " + when + ". Choose another prefix."},
		{"the sequence first", func(in *NumberingInput) { in.Template = "{seq:06d}/{prefix}/{fy:short}" }, "template",
			"Since " + when + ", the format must write the year, and {prefix} before {seq}: a new number is told by its prefix from one that may be on paper from before it."},
	}
	for _, c := range cases {
		in := restoredNumbering(c.f)
		for name, run := range map[string]func() error{
			"save":    func() error { return s.UpdateNumbering(ctx, 1, in) },
			"preview": func() error { _, err := s.PreviewNumbering(ctx, 1, in); return err },
		} {
			err := run()
			var inv *Invalid
			if !errors.Is(err, ErrSeriesClosed) || !errors.As(err, &inv) || inv.Field != c.field || inv.Message != c.words {
				t.Errorf("%s, %s: %v (%#v)", c.name, name, err, inv)
			}
		}
	}
	got, err := s.Numbering(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.InvoiceSeries != "SLC2" || got.InvoicePrefix != "SL2" || got.CreditSeries != "CN2" || got.CreditPrefix != "CN2" {
		t.Errorf("a refused save was kept: %+v", got.NumberingInput)
	}
}

// TestTheNewSeriesPrefixChangesBeforeItsFirstNumber: SL2 to SLR, before
// the first sale, as the restore says it may; and the cash rounding saved
// on the restore's own series, untouched.
func TestTheNewSeriesPrefixChangesBeforeItsFirstNumber(t *testing.T) {
	s, _ := restoredCafe(t)
	ctx := context.Background()
	if err := s.UpdateNumbering(ctx, 1, restoredNumbering(func(in *NumberingInput) { in.CashRoundingStep = 100 })); err != nil {
		t.Fatalf("the restore's own series, saved: %v", err)
	}
	if err := s.UpdateNumbering(ctx, 1, restoredNumbering(func(in *NumberingInput) { in.InvoicePrefix = "SLR" })); err != nil {
		t.Fatalf("SL2 to SLR: %v", err)
	}
	got, err := s.Numbering(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.NextInvoiceNo != "SLR/26-27/000001" {
		t.Errorf("next: %s", got.NextInvoiceNo)
	}
}

// TestAClosedSeriesIsOpenAgainTheNextYear: from 1 April 2027 every number
// writes 27-28, which no number lost before the restore can: SLC under SLC
// again, counting from 1.
func TestAClosedSeriesIsOpenAgainTheNextYear(t *testing.T) {
	_, d := restoredCafe(t)
	ctx := context.Background()
	next, err := New(Options{DB: d, Clock: clockAt(time.Date(2027, 4, 2, 6, 30, 0, 0, time.UTC))})
	if err != nil {
		t.Fatal(err)
	}
	if err := next.UpdateNumbering(ctx, 1, with(func(in *NumberingInput) { in.InvoiceSeries, in.InvoicePrefix = "SLC", "SLC" })); err != nil {
		t.Fatalf("SLC the next year: %v", err)
	}
	got, err := next.Numbering(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.NextInvoiceNo != "SLC/27-28/000001" || got.NextCreditNo != "CN/27-28/000001" {
		t.Errorf("next: %s and %s", got.NextInvoiceNo, got.NextCreditNo)
	}
}

// TestTheCardRemembersEveryRestoreInTheYear: restored once (SLC closed,
// SL2 started), the format changed to {prefix}-{fy:short}-{seq:05d}, and
// restored again (SL2 closed under the new format, SL3 started). The card
// refuses each restore's series: SL2 in the format it numbered in, SLC in
// its own, and both codes. SLC in the dashed format writes SLC-26-27-00061,
// which no lost bill can carry, and is let through.
func TestTheCardRemembersEveryRestoreInTheYear(t *testing.T) {
	s, d := restoredCafe(t)
	ctx := context.Background()
	const dashed = "{prefix}-{fy:short}-{seq:05d}"
	if err := s.UpdateNumbering(ctx, 1, restoredNumbering(func(in *NumberingInput) { in.Template = dashed })); err != nil {
		t.Fatalf("the dashed format: %v", err)
	}
	later := now.Add(time.Hour)
	if _, err := restored.NewSeries(ctx, d, later, restored.From{Generation: "g2", Written: later.Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	got, err := s.Numbering(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.InvoicePrefix != "SL3" || got.Template != dashed {
		t.Fatalf("the second restore left %+v", got.NumberingInput)
	}
	current := func(f func(*NumberingInput)) NumberingInput {
		in := got.NumberingInput
		f(&in)
		return in
	}
	refused := []struct {
		name  string
		in    NumberingInput
		field string
	}{
		{"SL2, the second restore's", current(func(in *NumberingInput) { in.InvoicePrefix = "SL2" }), "invoice_prefix"},
		{"SLC in its own format, the first restore's", current(func(in *NumberingInput) { in.InvoicePrefix, in.Template = "SLC", "{prefix}/{fy:short}/{seq:06d}" }), "invoice_prefix"},
		{"the first restore's code", current(func(in *NumberingInput) { in.InvoiceSeries = "SLC" }), "invoice_series"},
		{"the second restore's code", current(func(in *NumberingInput) { in.InvoiceSeries = "SLC2" }), "invoice_series"},
	}
	for _, c := range refused {
		var inv *Invalid
		if err := s.UpdateNumbering(ctx, 1, c.in); !errors.Is(err, ErrSeriesClosed) || !errors.As(err, &inv) || inv.Field != c.field {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	if err := s.UpdateNumbering(ctx, 1, current(func(in *NumberingInput) { in.InvoicePrefix = "SLC" })); err != nil {
		t.Errorf("SLC in the dashed format: %v", err)
	}
}

package restored

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// at is when the restore runs: 20 Nov 2026, 17:30 in Bengaluru, in the
// 2026-27 financial year.
var at = time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)

// backup was last written a minute before.
var backup = From{Generation: "5f2c9a1b3d4e6f70", Written: at.Add(-time.Minute)}

func newDB(t *testing.T) *db.DB {
	t.Helper()
	ctx := context.Background()
	d, err := db.Open(ctx, db.Options{Path: filepath.Join(t.TempDir(), db.FileName)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close(context.Background()) })
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	return d
}

func exec(t *testing.T, d *db.DB, stmt string, args ...any) {
	t.Helper()
	if _, err := d.Writer().ExecContext(context.Background(), stmt, args...); err != nil {
		t.Fatalf("%s: %v", stmt, err)
	}
}

// venue is a Bengaluru cafe under GST, with its own settings.
func venue(t *testing.T, d *db.DB, id int64, name string, settings map[string]string) {
	t.Helper()
	exec(t, d, `INSERT INTO venues (id, public_id, name, currency, timezone, tax_profile, tax_registration_id, created_at, updated_at)
		VALUES (?, ?, ?, 'INR', 'Asia/Kolkata', 'gst_in', '29ABCDE1234F1ZW', ?, ?)`, id, fmt.Sprintf("ven_RESTORE%d", id), name, at, at)
	for k, v := range settings {
		exec(t, d, `INSERT INTO settings (venue_id, key, value, updated_at) VALUES (?, ?, ?, ?)`, id, k, v, at)
	}
}

// links numbers each invoice's link: twenty hex digits, unique.
var links int

// issued puts numbers on the venue's books as a sale would: an order, its
// invoice or credit note, and the series' counter.
func issued(t *testing.T, d *db.DB, venueID int64, table, series string, seq int64, no string) {
	t.Helper()
	exec(t, d, `INSERT INTO orders (public_id, venue_id, channel, status, last_seq, opened_at, updated_at)
		VALUES (?, ?, 'counter', 'closed', 1, ?, ?)`, fmt.Sprintf("ord_%s_%d", series, seq), venueID, at, at)
	exec(t, d, `INSERT INTO invoice_series (venue_id, series, fy_start, last_seq) VALUES (?, ?, 2026, ?)
		ON CONFLICT (venue_id, series, fy_start) DO UPDATE SET last_seq = excluded.last_seq`, venueID, series, seq)
	switch table {
	case "invoices":
		links++
		exec(t, d, `INSERT INTO invoices (venue_id, order_id, series, fy_start, seq, invoice_no, issued_at, link)
			VALUES (?, (SELECT max(id) FROM orders), ?, 2026, ?, ?, ?, ?)`, venueID, series, seq, no, at, fmt.Sprintf("%020x", links))
	default:
		exec(t, d, `INSERT INTO credit_notes (venue_id, order_id, series, fy_start, seq, credit_no, against_invoice_no, total_minor, issued_at)
			VALUES (?, (SELECT max(id) FROM orders), ?, 2026, ?, ?, 'SLC/26-27/000001', 100, ?)`, venueID, series, seq, no, at)
	}
}

// numbering is the venue's two series as a sale reads them now, and the
// first number each would issue.
func numbering(t *testing.T, d *db.DB, venueID int64) (string, string) {
	t.Helper()
	ctx := context.Background()
	v, err := d.Queries().VenueByID(ctx, venueID)
	if err != nil {
		t.Fatal(err)
	}
	settings, err := settingsOf(ctx, d.Queries(), venueID)
	if err != nil {
		t.Fatal(err)
	}
	inv, credit, err := svcorder.SeriesOf(v, settings)
	if err != nil {
		t.Fatal(err)
	}
	loc, _ := time.LoadLocation("Asia/Kolkata")
	fy, err := inv.FY.YearOf(at, loc)
	if err != nil {
		t.Fatal(err)
	}
	a, err := inv.Number(fy, 1)
	if err != nil {
		t.Fatal(err)
	}
	b, err := credit.Number(fy, 1)
	if err != nil {
		t.Fatal(err)
	}
	return a, b
}

// TestARestoreStartsNewSeries (ADR-688): a venue numbering SLC/26-27/...,
// its backup's last invoice SLC/26-27/000060 and credit note CN/26-27/000003.
// The restore closes both series where they stand and starts INV2 under SL2
// (SLC2/26-27/000001 is 17 characters, one past GST's 16) and CN2 under CN2;
// the record keeps both, and a sale now numbers in the new series.
func TestARestoreStartsNewSeries(t *testing.T) {
	ctx := context.Background()
	d := newDB(t)
	venue(t, d, 1, "Saffron Lane Cafe", map[string]string{svcorder.SettingInvoiceSeries: "INV", svcorder.SettingInvoicePrefix: "SLC"})
	issued(t, d, 1, "invoices", "INV", 59, "SLC/26-27/000059")
	issued(t, d, 1, "invoices", "INV", 60, "SLC/26-27/000060")
	issued(t, d, 1, "credit_notes", "CN", 3, "CN/26-27/000003")

	got, err := NewSeries(ctx, d, at, backup)
	if err != nil {
		t.Fatal(err)
	}
	want := Restore{
		VenueID: 1, Venue: "Saffron Lane Cafe",
		InvoicesWere: Series{Code: "INV", Prefix: "SLC", No: "SLC/26-27/000060"},
		CreditsWere:  Series{Code: "CN", Prefix: "CN", No: "CN/26-27/000003"},
		Invoices:     Series{Code: "INV2", Prefix: "SL2", No: "SL2/26-27/000001"},
		Credits:      Series{Code: "CN2", Prefix: "CN2", No: "CN2/26-27/000001"},
		TemplateWas:  svcorder.DefaultTemplate, Template: svcorder.DefaultTemplate,
	}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("restored\n got %+v\nwant %+v", got, want)
	}
	if inv, credit := numbering(t, d, 1); inv != "SL2/26-27/000001" || credit != "CN2/26-27/000001" {
		t.Errorf("a sale now numbers %s and %s", inv, credit)
	}

	rows, err := d.Queries().RestoresForVenue(ctx, 1)
	if err != nil || len(rows) != 1 {
		t.Fatalf("records = %+v, %v", rows, err)
	}
	r := rows[0]
	if r.Generation != backup.Generation || !r.BackupWrittenAt.Equal(backup.Written) || !r.RestoredAt.Equal(at) || r.ReadAt.Valid ||
		r.InvoiceLastNo != "SLC/26-27/000060" || r.CreditLastNo != "CN/26-27/000003" || r.InvoicePrefix != "SL2" || r.CreditSeries != "CN2" {
		t.Errorf("record = %+v", r)
	}
}

// TestASecondRestore: restored again, the venue moves on to the next
// series, SL3 and CN3, and keeps both records.
func TestASecondRestore(t *testing.T) {
	ctx := context.Background()
	d := newDB(t)
	venue(t, d, 1, "Saffron Lane Cafe", map[string]string{svcorder.SettingInvoiceSeries: "INV", svcorder.SettingInvoicePrefix: "SLC"})
	issued(t, d, 1, "invoices", "INV", 60, "SLC/26-27/000060")
	if _, err := NewSeries(ctx, d, at, backup); err != nil {
		t.Fatal(err)
	}
	issued(t, d, 1, "invoices", "INV2", 4, "SL2/26-27/000004")
	got, err := NewSeries(ctx, d, at.Add(time.Hour), backup)
	if err != nil {
		t.Fatal(err)
	}
	if g := got[0]; g.InvoicesWere != (Series{Code: "INV2", Prefix: "SL2", No: "SL2/26-27/000004"}) ||
		g.Invoices != (Series{Code: "INV3", Prefix: "SL3", No: "SL3/26-27/000001"}) || g.Credits.Prefix != "CN3" {
		t.Errorf("the second restore: %+v", g)
	}
	if rows, err := d.Queries().RestoresForVenue(ctx, 1); err != nil || len(rows) != 2 || rows[0].InvoiceSeries != "INV3" {
		t.Errorf("records = %+v, %v", rows, err)
	}
}

// TestAnOlderBackupPassesOverALaterRestoresSeries (Phase 20 Task 42c1): the
// venue was restored once and took SL2, backed up to the same place again,
// and that newer backup is damaged. Restored now from the older one, which
// has no word of SL2, it must not take SL2 again: as many free prefixes as
// generations were begun after it are passed over. A prefix issued under
// already is no free one, and is not counted.
func TestAnOlderBackupPassesOverALaterRestoresSeries(t *testing.T) {
	tests := []struct {
		name          string
		later         int
		issuedSL3     bool
		invoice, cred string
	}{
		{"the newest", 0, false, "SL2", "CN2"},
		{"one begun after it", 1, false, "SL3", "CN3"},
		{"two begun after it", 2, false, "SL4", "CN4"},
		{"one begun after it, and SL3 issued here once", 1, true, "SL4", "CN3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := newDB(t)
			venue(t, d, 1, "Saffron Lane Cafe", map[string]string{svcorder.SettingInvoiceSeries: "INV", svcorder.SettingInvoicePrefix: "SLC"})
			issued(t, d, 1, "invoices", "INV", 60, "SLC/26-27/000060")
			if tt.issuedSL3 {
				issued(t, d, 1, "invoices", "OLD", 1, "SL3/26-27/000001")
			}
			from := backup
			from.Later = tt.later
			got, err := NewSeries(context.Background(), d, at, from)
			if err != nil {
				t.Fatal(err)
			}
			if g := got[0]; g.Invoices.Prefix != tt.invoice || g.Credits.Prefix != tt.cred {
				t.Errorf("took %s and %s, want %s and %s", g.Invoices.Prefix, g.Credits.Prefix, tt.invoice, tt.cred)
			}
		})
	}
}

// TestANewSeriesTakesNoPrefixAlreadyIssued: numbers under SL2 were issued
// once, by a series since renamed, so the new series takes SL3: none of its
// numbers can be one of theirs.
func TestANewSeriesTakesNoPrefixAlreadyIssued(t *testing.T) {
	d := newDB(t)
	venue(t, d, 1, "Saffron Lane Cafe", map[string]string{svcorder.SettingInvoiceSeries: "INV", svcorder.SettingInvoicePrefix: "SLC"})
	issued(t, d, 1, "invoices", "OLD", 5, "SL2/26-27/000005")
	issued(t, d, 1, "credit_notes", "CN", 1, "CN2/26-27/000001")
	got, err := NewSeries(context.Background(), d, at, backup)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Invoices.Prefix != "SL3" || got[0].Credits.Prefix != "CN3" {
		t.Errorf("prefixes %s and %s, want SL3 and CN3", got[0].Invoices.Prefix, got[0].Credits.Prefix)
	}
}

// TestARestoreOfAVenueWithNoSales: nothing issued yet; the series are new
// all the same, and the record says nothing was issued. The default INV
// would write INV2/26-27/000001, 17 characters, so IN2.
func TestARestoreOfAVenueWithNoSales(t *testing.T) {
	d := newDB(t)
	venue(t, d, 1, "Saffron Lane Cafe", nil)
	got, err := NewSeries(context.Background(), d, at, backup)
	if err != nil {
		t.Fatal(err)
	}
	if g := got[0]; g.InvoicesWere != (Series{Code: "INV", Prefix: "INV"}) ||
		g.Invoices != (Series{Code: "INV2", Prefix: "IN2", No: "IN2/26-27/000001"}) ||
		g.Credits != (Series{Code: "CN2", Prefix: "CN2", No: "CN2/26-27/000001"}) {
		t.Errorf("restored %+v", g)
	}
}

// TestAFormatWithNoPrefixTakesTheDefault: a venue from before numbering
// required {prefix} writes 26-27/000060, which no new prefix could tell
// apart; the default format is taken, and said.
func TestAFormatWithNoPrefixTakesTheDefault(t *testing.T) {
	d := newDB(t)
	venue(t, d, 1, "Saffron Lane Cafe", map[string]string{svcorder.SettingInvoiceTemplate: "{fy:short}/{seq:06d}"})
	issued(t, d, 1, "invoices", "INV", 60, "26-27/000060")
	got, err := NewSeries(context.Background(), d, at, backup)
	if err != nil {
		t.Fatal(err)
	}
	if g := got[0]; !g.TemplateReset || g.Template != svcorder.DefaultTemplate || g.TemplateWas != "{fy:short}/{seq:06d}" || g.Invoices.No != "IN2/26-27/000001" {
		t.Errorf("restored %+v", g)
	}
	if inv, _ := numbering(t, d, 1); inv != "IN2/26-27/000001" {
		t.Errorf("a sale now numbers %s", inv)
	}
}

// TestEveryVenueOrNone: two venues restored together, each its own series;
// none in the database, nothing to do.
func TestEveryVenueOrNone(t *testing.T) {
	ctx := context.Background()
	if got, err := NewSeries(ctx, newDB(t), at, backup); err != nil || len(got) != 0 {
		t.Errorf("no venue: %+v, %v", got, err)
	}
	d := newDB(t)
	venue(t, d, 1, "Saffron Lane Cafe", nil)
	venue(t, d, 2, "Saffron Lane Bakery", map[string]string{svcorder.SettingInvoicePrefix: "SLB"})
	got, err := NewSeries(ctx, d, at, backup)
	if err != nil || len(got) != 2 {
		t.Fatalf("two venues: %+v, %v", got, err)
	}
	// Each venue's numbers are its own: SLB's new prefix is SL2 (SLB2/...
	// is 17 characters), the cafe's default IN2.
	prefixes := map[int64]string{got[0].VenueID: got[0].Invoices.Prefix, got[1].VenueID: got[1].Invoices.Prefix}
	if prefixes[1] != "IN2" || prefixes[2] != "SL2" {
		t.Errorf("two venues' prefixes %v, want 1: IN2, 2: SL2", prefixes)
	}

	// A venue whose numbering cannot issue a number fails the restore's
	// series at every venue: the first is not left half done.
	d = newDB(t)
	venue(t, d, 1, "Saffron Lane Cafe", nil)
	venue(t, d, 2, "Broken", map[string]string{svcorder.SettingInvoiceTemplate: "{prefix}"})
	if _, err := NewSeries(ctx, d, at, backup); err == nil {
		t.Fatal("a venue that cannot number was restored")
	}
	if rows, _ := d.Queries().RestoresForVenue(ctx, 1); len(rows) != 0 {
		t.Errorf("the first venue was recorded: %+v", rows)
	}
	if inv, _ := numbering(t, d, 1); inv != "INV/26-27/000001" {
		t.Errorf("the first venue's numbering moved: %s", inv)
	}
}

// TestFormatsANewPrefixCannotTellApart: a format whose numbers do not begin
// with the prefix, or that writes no year, takes the default, and the
// restore of a venue that has sold under it goes through.
func TestFormatsANewPrefixCannotTellApart(t *testing.T) {
	for _, tt := range []struct{ template, last string }{
		{"{fy:short}-{seq:06d}-{prefix}", "26-27-000060-SLC"},
		{"{seq:06d}/{fy:short}/{prefix}", "000060/26-27/SLC"},
		{"{prefix}/{seq:06d}", "SLC/000060"},
	} {
		d := newDB(t)
		venue(t, d, 1, "Saffron Lane Cafe", map[string]string{svcorder.SettingInvoicePrefix: "SLC", svcorder.SettingInvoiceTemplate: tt.template})
		issued(t, d, 1, "invoices", "INV", 60, tt.last)
		got, err := NewSeries(context.Background(), d, at, backup)
		if err != nil {
			t.Fatalf("%s: %v", tt.template, err)
		}
		if g := got[0]; !g.TemplateReset || g.Template != svcorder.DefaultTemplate || g.Invoices.No != "SL2/26-27/000001" {
			t.Errorf("%s: %+v", tt.template, g)
		}
	}
}

// TestANewStemOverlapsNoOldOne: in {prefix}{seq:04d}/{fy:short} the old
// series SL writes SL0021/26-27, so a new SL2 could write a number that
// begins as one of SL's lost bills might: never a stem the old one's is the
// start of. S2 is taken instead, and C2 for the credit notes beside CN.
func TestANewStemOverlapsNoOldOne(t *testing.T) {
	d := newDB(t)
	venue(t, d, 1, "Saffron Lane Cafe", map[string]string{svcorder.SettingInvoicePrefix: "SL", svcorder.SettingInvoiceTemplate: "{prefix}{seq:04d}/{fy:short}"})
	issued(t, d, 1, "invoices", "INV", 20, "SL0020/26-27")
	got, err := NewSeries(context.Background(), d, at, backup)
	if err != nil {
		t.Fatal(err)
	}
	if g := got[0]; g.TemplateReset || g.Invoices.Prefix != "S2" || g.Invoices.No != "S20001/26-27" || g.Credits.Prefix != "C2" {
		t.Errorf("restored %+v", g)
	}
}

// TestANumberOfEitherKindBarsAPrefix: an invoice number written under CN2
// bars CN2 for the credit notes, and the two new series never overlap each
// other: AB and AB1 before become AB2 and AB3.
func TestANumberOfEitherKindBarsAPrefix(t *testing.T) {
	d := newDB(t)
	venue(t, d, 1, "Saffron Lane Cafe", nil)
	issued(t, d, 1, "invoices", "OLD", 1, "CN2/26-27/000001")
	got, err := NewSeries(context.Background(), d, at, backup)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Credits.Prefix != "CN3" {
		t.Errorf("credit prefix %s, want CN3", got[0].Credits.Prefix)
	}

	d = newDB(t)
	venue(t, d, 1, "Saffron Lane Cafe", map[string]string{svcorder.SettingInvoicePrefix: "AB", svcorder.SettingCreditPrefix: "AB1"})
	if got, err = NewSeries(context.Background(), d, at, backup); err != nil {
		t.Fatal(err)
	}
	if got[0].Invoices.Prefix != "AB2" || got[0].Credits.Prefix != "AB3" {
		t.Errorf("prefixes %s and %s, want AB2 and AB3", got[0].Invoices.Prefix, got[0].Credits.Prefix)
	}
}

// TestAPrefixInSmallLetters: a prefix kept as typed before prefixes were
// kept in capitals, slc; a number once issued as sl2/... bars SL2 as well,
// since the two are one number to the tax office; the new one is SL3.
func TestAPrefixInSmallLetters(t *testing.T) {
	d := newDB(t)
	venue(t, d, 1, "Saffron Lane Cafe", map[string]string{svcorder.SettingInvoicePrefix: "slc"})
	issued(t, d, 1, "invoices", "INV", 60, "slc/26-27/000060")
	issued(t, d, 1, "invoices", "OLD", 3, "sl2/26-27/000003")
	got, err := NewSeries(context.Background(), d, at, backup)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Invoices.Prefix != "SL3" {
		t.Errorf("prefix %s, want SL3", got[0].Invoices.Prefix)
	}
}

// TestAnUntaxedVenueHasNoLimit: no limit on a number's length, so the
// letters are kept whole: INV2.
func TestAnUntaxedVenueHasNoLimit(t *testing.T) {
	d := newDB(t)
	venue(t, d, 1, "Saffron Lane Cafe", nil)
	exec(t, d, `UPDATE venues SET tax_profile = 'none', tax_registration_id = '' WHERE id = 1`)
	got, err := NewSeries(context.Background(), d, at, backup)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Invoices != (Series{Code: "INV2", Prefix: "INV2", No: "INV2/26-27/000001"}) {
		t.Errorf("restored %+v", got[0].Invoices)
	}
}

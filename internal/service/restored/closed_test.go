package restored

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/invoice"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// seriesNow is the venue and its two series as a sale reads them now.
func seriesNow(t *testing.T, d *db.DB, venueID int64) (gen.Venue, invoice.Series, invoice.Series) {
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
	return v, inv, credit
}

// passesTheCard fails the test where the venue's numbering as it stands is
// one the numbering card would refuse.
func passesTheCard(t *testing.T, d *db.DB, venueID int64, now time.Time) {
	t.Helper()
	v, inv, credit := seriesNow(t, d, venueID)
	if err := CheckSeries(context.Background(), d.Queries(), v, inv, credit, now); err != nil {
		t.Errorf("the series a restore started are refused by the card: %v", err)
	}
}

// TestTheSeriesARestoreStartsPassTheCard (ADR-689): whatever the venue
// numbered under, the series a restore starts are never ones the numbering
// card refuses, restored once or again, so a save of anything else on the
// card is never refused for them.
func TestTheSeriesARestoreStartsPassTheCard(t *testing.T) {
	cases := []struct {
		name     string
		settings map[string]string
		sales    func(t *testing.T, d *db.DB)
	}{
		{"SLC with sales", map[string]string{svcorder.SettingInvoiceSeries: "INV", svcorder.SettingInvoicePrefix: "SLC"}, func(t *testing.T, d *db.DB) {
			issued(t, d, 1, "invoices", "INV", 60, "SLC/26-27/000060")
			issued(t, d, 1, "credit_notes", "CN", 3, "CN/26-27/000003")
		}},
		{"no sales", nil, func(*testing.T, *db.DB) {}},
		{"the sequence first", map[string]string{svcorder.SettingInvoiceTemplate: "{seq:06d}/{prefix}/{fy:short}"}, func(t *testing.T, d *db.DB) {
			issued(t, d, 1, "invoices", "INV", 7, "000007/INV/26-27")
		}},
		{"the prefix bare", map[string]string{svcorder.SettingInvoicePrefix: "SL", svcorder.SettingCreditPrefix: "CN", svcorder.SettingInvoiceTemplate: "{prefix}{seq:04d}/{fy:short}"}, func(t *testing.T, d *db.DB) {
			issued(t, d, 1, "invoices", "INV", 4, "SL0004/26-27")
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			d := newDB(t)
			venue(t, d, 1, "Saffron Lane Cafe", c.settings)
			c.sales(t, d)
			for i, when := range []time.Time{at, at.Add(time.Hour)} {
				if _, err := NewSeries(ctx, d, when, From{Generation: "g", Written: when.Add(-time.Minute)}); err != nil {
					t.Fatalf("restore %d: %v", i+1, err)
				}
				passesTheCard(t, d, 1, when)
			}
		})
	}
}

// TestARestoreTakesNoCodeAnEarlierOneClosed: a venue on INV2 that had sold
// nothing in its backup is restored (INV2 closed, INV3 started); its owner
// moves to INV9, and it is restored again. INV2 never counted, so nothing in
// the tables bars it, but bills printed before the first restore may be on
// paper under it: the second restore does not take it.
func TestARestoreTakesNoCodeAnEarlierOneClosed(t *testing.T) {
	ctx := context.Background()
	d := newDB(t)
	venue(t, d, 1, "Saffron Lane Cafe", map[string]string{svcorder.SettingInvoiceSeries: "INV2", svcorder.SettingInvoicePrefix: "SLC"})
	first, err := NewSeries(ctx, d, at, backup)
	if err != nil {
		t.Fatal(err)
	}
	if first[0].Invoices.Code != "INV3" {
		t.Fatalf("the first restore started %s", first[0].Invoices.Code)
	}
	exec(t, d, `UPDATE settings SET value = 'INV9' WHERE venue_id = 1 AND key = ?`, svcorder.SettingInvoiceSeries)
	second, err := NewSeries(ctx, d, at.Add(time.Hour), From{Generation: "g2", Written: at.Add(50 * time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	if got := second[0].Invoices.Code; got == "INV2" || got == "INV9" {
		t.Errorf("the second restore started %s, a closed series", got)
	}
	passesTheCard(t, d, 1, at.Add(time.Hour))
}

// TestTheYearsALostNumberMayBeIn: from the year the backup was last written
// to the year of the restore, and the year before where the backup's time
// is not known; never a later one.
func TestTheYearsALostNumberMayBeIn(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Kolkata")
	fy := func(start int) invoice.FinancialYear {
		return invoice.FinancialYear{StartYear: start, Rule: invoice.IndiaFY}
	}
	restored := time.Date(2027, 4, 1, 1, 0, 0, 0, loc) // the first hour of 2027-28
	cases := []struct {
		name    string
		written time.Time
		year    int
		want    bool
	}{
		{"the restore's own year", restored.Add(-time.Minute), 2027, true},
		{"a backup written the year before, its own year", time.Date(2027, 3, 31, 23, 50, 0, 0, loc), 2026, true},
		{"a backup written the year before, the restore's year", time.Date(2027, 3, 31, 23, 50, 0, 0, loc), 2027, true},
		{"a backup in the restore's year, the year before", restored.Add(-time.Minute), 2026, false},
		{"not known: the year before", time.Time{}, 2026, true},
		{"not known: two years before", time.Time{}, 2025, false},
		{"a later year", restored.Add(-time.Minute), 2028, false},
		{"a backup written after the restore, read as not known", restored.Add(time.Hour), 2026, true},
	}
	for _, c := range cases {
		got, err := lostIn(restored, c.written, fy(c.year), loc)
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// TestCheckSeriesSaysWhichRestore: the refusal names the restore by its
// date in the venue's own time zone, and is a *ClosedError.
func TestCheckSeriesSaysWhichRestore(t *testing.T) {
	ctx := context.Background()
	d := newDB(t)
	venue(t, d, 1, "Saffron Lane Cafe", map[string]string{svcorder.SettingInvoicePrefix: "SLC"})
	issued(t, d, 1, "invoices", "INV", 60, "SLC/26-27/000060")
	// 20 Nov 2026, 23:30 in Bengaluru: still the 20th there, the 21st nowhere.
	late := time.Date(2026, 11, 20, 18, 0, 0, 0, time.UTC)
	if _, err := NewSeries(ctx, d, late, From{Generation: "g", Written: late.Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	v, inv, credit := seriesNow(t, d, 1)
	inv.Prefix = "SLC"
	var ce *ClosedError
	err := CheckSeries(ctx, d.Queries(), v, inv, credit, late)
	if !errors.As(err, &ce) || ce.Field != "invoice_prefix" ||
		ce.Words != "Numbers under SLC may be on bills printed before the restore on 20 Nov 2026. Choose another prefix." {
		t.Fatalf("%#v", err)
	}
}

// refusedAt is the card's check, at now, of the venue's numbering with its
// invoice prefix changed to prefix: nil where it is let through.
func refusedAt(t *testing.T, d *db.DB, prefix string, now time.Time) *ClosedError {
	t.Helper()
	v, inv, credit := seriesNow(t, d, 1)
	inv.Prefix = prefix
	err := CheckSeries(context.Background(), d.Queries(), v, inv, credit, now)
	var ce *ClosedError
	if errors.As(err, &ce) {
		return ce
	}
	if err != nil {
		t.Fatal(err)
	}
	return nil
}

// TestTheCardAtTheYearsEdges: a backup written at 23:59 on 31 March and
// restored at 00:05 on 1 April, its lost bills in either year; a restore on
// 2 April whose backup's time is not known, read through the database as
// the zero time. Each closes SLC in the restore's year, and neither a year
// later.
func TestTheCardAtTheYearsEdges(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Kolkata")
	cases := []struct {
		name     string
		restored time.Time
		written  time.Time
	}{
		{"across 31 March", time.Date(2027, 4, 1, 0, 5, 0, 0, loc), time.Date(2027, 3, 31, 23, 59, 0, 0, loc)},
		{"the backup's time not known", time.Date(2027, 4, 2, 11, 0, 0, 0, loc), time.Time{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			d := newDB(t)
			venue(t, d, 1, "Saffron Lane Cafe", map[string]string{svcorder.SettingInvoicePrefix: "SLC"})
			issued(t, d, 1, "invoices", "INV", 60, "SLC/26-27/000060")
			if _, err := NewSeries(ctx, d, c.restored, From{Generation: "g", Written: c.written}); err != nil {
				t.Fatal(err)
			}
			rows, err := d.Queries().RestoresForVenue(ctx, 1)
			if err != nil || len(rows) != 1 || rows[0].BackupWrittenAt.IsZero() != c.written.IsZero() {
				t.Fatalf("the record: %+v, %v", rows, err)
			}
			if ce := refusedAt(t, d, "SLC", c.restored); ce == nil || ce.Field != "invoice_prefix" {
				t.Errorf("SLC on the day of the restore: %+v", ce)
			}
			if ce := refusedAt(t, d, "SLC", c.restored.AddDate(1, 0, 0)); ce != nil {
				t.Errorf("SLC a year later: %v", ce)
			}
		})
	}
}

// TestALongerPrefixOverABareStem: numbered SL0001/26-27 under
// {prefix}{seq:04d}/{fy:short}, the stem is SL alone, and SL9's first
// number SL90001/26-27 is what SL's 90,001st would have been: refused, the
// other way round from a shorter prefix under a longer stem.
func TestALongerPrefixOverABareStem(t *testing.T) {
	ctx := context.Background()
	d := newDB(t)
	venue(t, d, 1, "Saffron Lane Cafe", map[string]string{
		svcorder.SettingInvoicePrefix: "SL", svcorder.SettingInvoiceTemplate: "{prefix}{seq:04d}/{fy:short}",
	})
	issued(t, d, 1, "invoices", "INV", 4, "SL0004/26-27")
	if _, err := NewSeries(ctx, d, at, backup); err != nil {
		t.Fatal(err)
	}
	ce := refusedAt(t, d, "SL9", at)
	if ce == nil || ce.Words != "Numbers under SL9 could be ones under SL, which may be on bills printed before the restore on 20 Nov 2026. Choose another prefix." {
		t.Errorf("%+v", ce)
	}
}

// TestAFormatThatCannotBeReadKeepsItsCodesClosed: a restore whose old
// format a later build could not read has no stem to compare, so its
// prefixes are let through; its codes stay closed, and nothing is shut.
func TestAFormatThatCannotBeReadKeepsItsCodesClosed(t *testing.T) {
	ctx := context.Background()
	d := newDB(t)
	venue(t, d, 1, "Saffron Lane Cafe", map[string]string{
		svcorder.SettingInvoiceSeries: "INV2", svcorder.SettingInvoicePrefix: "SL2",
		svcorder.SettingCreditSeries: "CN2", svcorder.SettingCreditPrefix: "CN2",
	})
	exec(t, d, `INSERT INTO restores (venue_id, restored_at, generation, backup_written_at,
		invoice_series_was, invoice_prefix_was, credit_series_was, credit_prefix_was,
		invoice_series, invoice_prefix, credit_series, credit_prefix, template_was, template)
		VALUES (1, ?, 'g', ?, 'INV', 'SLC', 'CN', 'CN', 'INV2', 'SL2', 'CN2', 'CN2', '{prefix}/{yy}/{seq:06d}', '{prefix}/{fy:short}/{seq:06d}')`,
		at, at.Add(-time.Minute))
	if ce := refusedAt(t, d, "SLC", at); ce != nil {
		t.Errorf("a prefix, with no stem to compare: %v", ce)
	}
	v, inv, credit := seriesNow(t, d, 1)
	inv.Code = "INV"
	var ce *ClosedError
	if err := CheckSeries(ctx, d.Queries(), v, inv, credit, at); !errors.As(err, &ce) || ce.Field != "invoice_series" {
		t.Errorf("the closed code: %v", err)
	}
}

// TestWhereTheLostNumbersBegin (ADR-690): restored in the backup's own
// year, the next numbers after its last; in a year begun since, the new
// year's first, and the old year's last that they may run on from; a
// series that had issued none, its first. The old series are free again
// at the first moment of the next financial year.
func TestWhereTheLostNumbersBegin(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Kolkata")
	cases := []struct {
		name        string
		sold        bool
		restored    time.Time
		inv, credit Lost
		openAgain   time.Time
	}{
		{"the backup's own year", true, at,
			Lost{From: "SLC/26-27/000061"}, Lost{From: "CN/26-27/000004"}, time.Date(2027, 4, 1, 0, 0, 0, 0, loc)},
		{"a year begun since", true, time.Date(2027, 4, 2, 11, 0, 0, 0, loc),
			Lost{From: "SLC/27-28/000001", Earlier: "SLC/26-27/000060"}, Lost{From: "CN/27-28/000001", Earlier: "CN/26-27/000003"}, time.Date(2028, 4, 1, 0, 0, 0, 0, loc)},
		{"nothing issued", false, at,
			Lost{From: "SLC/26-27/000001"}, Lost{From: "CN/26-27/000001"}, time.Date(2027, 4, 1, 0, 0, 0, 0, loc)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			d := newDB(t)
			venue(t, d, 1, "Saffron Lane Cafe", map[string]string{svcorder.SettingInvoicePrefix: "SLC"})
			if c.sold {
				issued(t, d, 1, "invoices", "INV", 60, "SLC/26-27/000060")
				issued(t, d, 1, "credit_notes", "CN", 3, "CN/26-27/000003")
			}
			if _, err := NewSeries(ctx, d, c.restored, From{Generation: "g", Written: c.restored.Add(-time.Minute)}); err != nil {
				t.Fatal(err)
			}
			rows, err := d.Queries().RestoresForVenue(ctx, 1)
			if err != nil {
				t.Fatal(err)
			}
			v, _, _ := seriesNow(t, d, 1)
			inv, credit, openAgain, err := Paper(ctx, d.Queries(), v, rows[0])
			if err != nil {
				t.Fatal(err)
			}
			if inv != c.inv || credit != c.credit || !openAgain.Equal(c.openAgain) {
				t.Errorf("%+v, %+v, %v; want %+v, %+v, %v", inv, credit, openAgain, c.inv, c.credit, c.openAgain)
			}
		})
	}
}

package shift

import (
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/service/restored"
)

// TestAZReportSaysTheVenueWasRestored (ADR-691): the Z-report of the shift
// a restore fell in says when, when the backup was last written and where
// the lost numbers begin; the shifts before and after it say nothing; a
// correction of it says the same.
func TestAZReportSaysTheVenueWasRestored(t *testing.T) {
	f := newFixture(t)
	before := must(f.svc.Open(ctx, cashier, float(t, 0)))
	f.clock.set(start.Add(time.Hour))
	closeExact(t, f, cashier, before.ID)

	during := must(f.svc.Open(ctx, cashier, float(t, 0)))
	at := start.Add(2 * time.Hour)
	if _, err := restored.NewSeries(ctx, f.db, at, restored.From{Generation: "g", Written: at.Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	f.clock.set(start.Add(3 * time.Hour))
	closed := closeExact(t, f, cashier, during.ID)

	after := must(f.svc.Open(ctx, cashier, float(t, 0)))
	f.clock.set(start.Add(4 * time.Hour))
	closeExact(t, f, cashier, after.ID)

	if z := must(f.svc.ZReport(ctx, 1, 1)); len(z.Document.Restored) != 0 {
		t.Errorf("the shift before the restore: %+v", z.Document.Restored)
	}
	if z := must(f.svc.ZReport(ctx, 1, 3)); len(z.Document.Restored) != 0 {
		t.Errorf("the shift after the restore: %+v", z.Document.Restored)
	}
	check := func(name string, got []ZRestored) {
		t.Helper()
		if len(got) != 1 {
			t.Fatalf("%s: %+v", name, got)
		}
		r := got[0]
		if !r.At.Equal(at) || r.BackupWrittenAt == nil || !r.BackupWrittenAt.Equal(at.Add(-time.Minute)) ||
			!strings.HasPrefix(r.Invoices.From, "INV/") || !strings.HasPrefix(r.Credits.From, "CN/") || r.Invoices.Earlier != "" {
			t.Errorf("%s: %+v", name, r)
		}
	}
	check("the shift it fell in", must(f.svc.ZReport(ctx, 1, closed.ZReport)).Document.Restored)
	fixed := must(f.svc.CorrectZReport(ctx, Meta{VenueID: 1, ActorID: 2}, during.ID, "a count mistyped"))
	check("its correction", fixed.Document.Restored)
}

// TestTwoRestoresInOneShift: restored at the moment the shift opened, and
// again an hour later; the report says both, the first first, each with
// where its own lost numbers begin.
func TestTwoRestoresInOneShift(t *testing.T) {
	f := newFixture(t)
	f.clock.set(start.Add(time.Hour))
	open := must(f.svc.Open(ctx, cashier, float(t, 0)))
	sh := must(f.svc.ByID(ctx, 1, open.ID))
	for _, at := range []time.Time{sh.OpenedAt, sh.OpenedAt.Add(time.Hour)} {
		if _, err := restored.NewSeries(ctx, f.db, at, restored.From{Generation: "g", Written: at.Add(-time.Minute)}); err != nil {
			t.Fatal(err)
		}
	}
	f.clock.set(start.Add(3 * time.Hour))
	closed := closeExact(t, f, cashier, open.ID)
	got := must(f.svc.ZReport(ctx, 1, closed.ZReport)).Document.Restored
	if len(got) != 2 || !got[0].At.Equal(sh.OpenedAt) || !got[1].At.Equal(sh.OpenedAt.Add(time.Hour)) {
		t.Fatalf("%+v", got)
	}
	// The first closed INV and CN; the second closed what the first started.
	if !strings.HasPrefix(got[0].Invoices.From, "INV/") || strings.HasPrefix(got[1].Invoices.From, "INV/") || got[1].Invoices.From == "" {
		t.Errorf("where the lost numbers begin: %+v and %+v", got[0].Invoices, got[1].Invoices)
	}
}

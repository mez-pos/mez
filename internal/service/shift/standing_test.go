package shift

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/shift"
)

func standing(t *testing.T, f *fixture, venueID int64) Standing {
	t.Helper()
	st, err := ReadStanding(ctx, f.db.Queries(), venueID)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// The dashboard's shift (EB-6, ADR-612), through a day: none open and none
// closed, then open, then counted, then closed short with a reason, then
// the next day's open beside the night's close.
func TestTheShiftAsTheDashboardSaysIt(t *testing.T) {
	f := newFixture(t)
	withStaff(t, f)
	if st := standing(t, f, 1); st.Open != nil || st.Last != nil {
		t.Fatalf("a venue that never traded: %+v, want nothing open and nothing closed", st)
	}

	open := must(f.svc.Open(ctx, cashier, float(t, 200000)))
	st := standing(t, f, 1)
	if o := st.Open; o == nil || o.TradingDay != "2026-09-27" || o.OpenedBy != 3 || o.OpenedByName != "Ravi" || !o.OpenedAt.Equal(start) || o.Counted {
		t.Errorf("open = %+v, want Ravi's of the 27th at the start, not counted", o)
	}
	if st.Last != nil {
		t.Errorf("last = %+v before any close", st.Last)
	}
	// The count is blind (ADR-095): the open shift says no figure of cash.
	if keys := openKeys(t, st); !slices.Equal(keys, []string{"counted", "opened_at", "opened_by", "opened_by_name", "trading_day"}) {
		t.Errorf("the open shift says %v; want who, when and whether counted, no cash", keys)
	}

	f.clock.set(start.Add(5 * time.Hour))
	must(f.svc.Count(ctx, cashier, open.ID, must(shift.LumpSum(shift.CountClosing, inr(195000)))))
	if o := standing(t, f, 1).Open; o == nil || !o.Counted {
		t.Errorf("open after the count = %+v, want counted", o)
	}
	must(f.svc.ExplainVariance(ctx, cashier, open.ID, "a 50 went to the bank bag"))
	manager := Meta{VenueID: 1, ActorID: 2, DeviceID: 7}
	must(f.svc.Close(ctx, manager, open.ID))

	st = standing(t, f, 1)
	if st.Open != nil {
		t.Errorf("open after the close = %+v, want none", st.Open)
	}
	want := LastClose{
		ZReport: 1, TradingDay: "2026-09-27", ClosedBy: 2, ClosedByName: "Priya", ClosedAt: start.Add(5 * time.Hour),
		Expected: inr(200000), Counted: inr(195000), Variance: inr(-5000), Reason: "a 50 went to the bank bag",
	}
	if st.Last == nil || *st.Last != want {
		t.Errorf("last = %+v, want %+v", st.Last, want)
	}

	// The next morning: the night's close stays beside the new open.
	f.clock.set(start.Add(16 * time.Hour))
	must(f.svc.Open(ctx, Meta{VenueID: 1, ActorID: 1, DeviceID: 7}, float(t, 0)))
	st = standing(t, f, 1)
	if st.Open == nil || st.Open.OpenedByName != "Asha" || st.Open.TradingDay != "2026-09-28" {
		t.Errorf("open next morning = %+v, want Asha's of the 28th", st.Open)
	}
	if st.Last == nil || st.Last.ZReport != 1 {
		t.Errorf("last next morning = %+v, want Z 1 still", st.Last)
	}
	if other := standing(t, f, 2); other.Open != nil || other.Last != nil {
		t.Errorf("venue 2 = %+v, want nothing of venue 1's", other)
	}
}

// The last close is the shift closed last, as its report now stands: a
// correction of it is what is said, and a correction of an older shift's
// report, though newer, is not the last close.
func TestTheLastCloseIsTheShiftsNotTheNewestReport(t *testing.T) {
	f := newFixture(t)
	first := must(f.svc.Open(ctx, cashier, float(t, 0)))
	closeExact(t, f, cashier, first.ID)
	second := must(f.svc.Open(ctx, cashier, float(t, 0)))
	closeExact(t, f, cashier, second.ID)

	must(f.svc.CorrectZReport(ctx, cashier, first.ID, "the cakes were in the wrong category"))
	if last := standing(t, f, 1).Last; last == nil || last.ZReport != 2 || last.Corrects != 0 {
		t.Errorf("after correcting the first shift: last = %+v, want the second's Z 2, no correction", last)
	}
	must(f.svc.CorrectZReport(ctx, cashier, second.ID, "a tip was keyed as a sale"))
	if last := standing(t, f, 1).Last; last == nil || last.ZReport != 4 || last.Corrects != 2 {
		t.Errorf("after correcting the second: last = %+v, want its correction, Z 4, of Z 2", last)
	}
}

// Each venue's last close is its own: a shift another venue closed later,
// with a higher id, is not this one's.
func TestTheLastCloseIsTheVenuesOwn(t *testing.T) {
	f := newFixture(t)
	mine := must(f.svc.Open(ctx, cashier, float(t, 0)))
	closeExact(t, f, cashier, mine.ID)
	other := Meta{VenueID: 2, ActorID: 3, DeviceID: 7}
	f.clock.set(start.Add(time.Hour))
	theirs := must(f.svc.Open(ctx, other, float(t, 0)))
	closeExact(t, f, other, theirs.ID)
	must(f.svc.Open(ctx, other, float(t, 0)))

	st := standing(t, f, 1)
	if st.Last == nil || st.Last.ZReport != 1 || !st.Last.ClosedAt.Equal(start) {
		t.Errorf("venue 1's last = %+v, want its own Z 1, closed at the start", st.Last)
	}
	if st.Open != nil {
		t.Errorf("venue 1's open = %+v, want none: venue 2's is not its", st.Open)
	}
	if theirs := standing(t, f, 2); theirs.Last == nil || !theirs.Last.ClosedAt.Equal(start.Add(time.Hour)) || theirs.Open == nil {
		t.Errorf("venue 2 = %+v, want its own close and its open shift", theirs)
	}
}

// openKeys is what the open shift says, as the dashboard reads it.
func openKeys(t *testing.T, st Standing) []string {
	t.Helper()
	raw, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Open map[string]any `json:"open"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	return slices.Sorted(maps.Keys(got.Open))
}

// Someone the venue has no name for is "Staff 3", as a Z-report says them.
func TestAnUnnamedOpenerIsSaidByNumber(t *testing.T) {
	f := newFixture(t)
	open := must(f.svc.Open(ctx, cashier, float(t, 0)))
	if o := standing(t, f, 1).Open; o == nil || o.OpenedByName != "Staff 3" {
		t.Errorf("open = %+v, want Staff 3", o)
	}
	closeExact(t, f, cashier, open.ID)
	if l := standing(t, f, 1).Last; l == nil || l.ClosedByName != "Staff 3" || l.Variance != inr(0) || l.Reason != "" {
		t.Errorf("last = %+v, want Staff 3, balanced, no reason", l)
	}
}

// A name changed after the close: the open shift is said by the name its
// opener has now, the close by the name its report was issued with.
func TestTheCloseKeepsTheNameItWasIssuedWith(t *testing.T) {
	f := newFixture(t)
	withStaff(t, f)
	open := must(f.svc.Open(ctx, cashier, float(t, 0)))
	closeExact(t, f, cashier, open.ID)
	must(f.svc.Open(ctx, cashier, float(t, 0)))
	err := f.db.WriteTx(ctx, func(q *gen.Queries) error {
		_, err := q.UpdateStaff(ctx, gen.UpdateStaffParams{ID: 3, VenueID: 1, Name: "Ravi K", RoleID: 1, Now: start})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	st := standing(t, f, 1)
	if st.Open == nil || st.Open.OpenedByName != "Ravi K" {
		t.Errorf("open = %+v, want Ravi K, as named now", st.Open)
	}
	if st.Last == nil || st.Last.ClosedByName != "Ravi" {
		t.Errorf("last = %+v, want Ravi, as the report was issued", st.Last)
	}
}

package shift

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/shift"
)

// TestTheZReportListsEachCashMove (RT-19, Phase 20 Task 66): the Z-report
// keeps each cash in and out its drawer sums, in order, with what it was
// for, who moved it, who allowed it and when, and names both; its
// correction keeps the same, and the paper prints them, the close's, the
// correction's and a copy's alike.
func TestTheZReportListsEachCashMove(t *testing.T) {
	f := newFixture(t)
	withStaff(t, f)
	withPrinter(t, f)
	svc, err := New(Options{DB: f.db, Clock: f.clock, Prints: &waker{}})
	if err != nil {
		t.Fatal(err)
	}
	f.svc = svc
	manager := Meta{VenueID: 1, ActorID: 2, DeviceID: 7}
	open := must(f.svc.Open(ctx, cashier, float(t, 200000)))
	f.clock.set(start.Add(time.Hour))
	must(f.svc.MoveCash(ctx, cashier, open.ID, movement(t, shift.CashIn, 50000, "coins from the safe")))
	f.clock.set(start.Add(3 * time.Hour))
	must(f.svc.MoveCash(ctx, manager, open.ID, movement(t, shift.CashOut, 12050, "milk from the corner shop")))
	f.clock.set(start.Add(5 * time.Hour))
	closeExact(t, f, manager, open.ID)

	want := []ZMove{
		{Kind: EventCashIn, Amount: inr(50000), Reason: "coins from the safe", By: 3, AuthorisedBy: 2, At: start.Add(time.Hour).UTC()},
		{Kind: EventCashOut, Amount: inr(12050), Reason: "milk from the corner shop", By: 2, AuthorisedBy: 2, At: start.Add(3 * time.Hour).UTC()},
	}
	check := func(what string, doc ZDocument) {
		t.Helper()
		d := doc.Drawer
		if d.CashIn != inr(50000) || d.CashOut != inr(12050) || len(d.Moves) != len(want) {
			t.Fatalf("%s: drawer in %s, out %s, moves %+v", what, d.CashIn, d.CashOut, d.Moves)
		}
		for i, m := range d.Moves {
			if m != want[i] {
				t.Errorf("%s: move %d = %+v\n want %+v", what, i, m, want[i])
			}
		}
		if doc.Names[2] != "Priya" || doc.Names[3] != "Ravi" {
			t.Errorf("%s: names %v", what, doc.Names)
		}
	}
	check("Z-report 1", must(f.svc.ZReport(ctx, 1, 1)).Document)
	check("its correction", must(f.svc.CorrectZReport(ctx, manager, open.ID, "a late category fix")).Document)
	if err := f.svc.PrintZReport(ctx, manager, 1); err != nil {
		t.Fatal(err)
	}

	jobs := zJobs(t, f)
	if len(jobs) != 3 {
		t.Fatalf("jobs = %+v, want the close, the correction and a copy", jobs)
	}
	for _, j := range jobs {
		for _, s := range []string{"CASH IN AND OUT", "In at ", "500.00", "coins from the safe", "By Ravi, allowed by Priya",
			"Out at ", "-120.50", "milk from the corner shop", "By and allowed by Priya"} {
			if !bytes.Contains(j.payload, []byte(s)) {
				t.Errorf("%s does not say %q", j.label, s)
			}
		}
	}
}

// TestAReportFromBeforeTheMovesReadsAsItDid: a stored report from before the
// moves were kept has none, and a drawer with none stores none: the two
// read alike, the sums alone.
func TestAReportFromBeforeTheMovesReadsAsItDid(t *testing.T) {
	var old ZDrawer
	if err := json.Unmarshal([]byte(`{"float":{"minor":200000,"currency":"INR"},"cash_in":{"minor":0,"currency":"INR"},"cash_out":{"minor":12050,"currency":"INR"},"counted_by":2}`), &old); err != nil {
		t.Fatal(err)
	}
	if old.Moves != nil || old.CashOut != inr(12050) {
		t.Errorf("an old drawer = %+v", old)
	}
	if body := must(json.Marshal(ZDrawer{})); bytes.Contains(body, []byte("moves")) {
		t.Errorf("a drawer with no moves stores %s", body)
	}
	if z := layoutZ(ZDocument{Drawer: old}, "Saffron Lane Cafe", "Till", time.UTC, false); z.Moves != nil || z.CashOut != inr(12050) {
		t.Errorf("an old report prints moves %+v, cash out %s", z.Moves, z.CashOut)
	}
}

// TestTwoStaffOfOneNameAreTwo (a review's MEDIUM): one person moved cash and
// allowed it by who they are, not by name. A cashier and a manager both
// called Priya are two, and the paper says one allowed the other's.
func TestTwoStaffOfOneNameAreTwo(t *testing.T) {
	doc := ZDocument{
		Names: map[int64]string{2: "Priya", 4: "Priya"},
		Drawer: ZDrawer{Moves: []ZMove{
			{Kind: EventCashOut, Amount: inr(12050), Reason: "ice", By: 4, AuthorisedBy: 2},
			{Kind: EventCashOut, Amount: inr(5000), Reason: "milk", By: 2, AuthorisedBy: 2},
			{Kind: EventCashIn, Amount: inr(5000), Reason: "change", By: 4},
		}},
	}
	z := layoutZ(doc, "Saffron Lane Cafe", "Till", time.UTC, false)
	if len(z.Moves) != 3 || z.Moves[0].Self || !z.Moves[1].Self || z.Moves[2].AllowedBy != "" || !z.Moves[0].Out || z.Moves[2].Out {
		t.Errorf("moves = %+v", z.Moves)
	}
}

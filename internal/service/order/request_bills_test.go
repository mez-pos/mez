package order

import (
	"context"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/order"
)

// A request names the bills it could join (Phase 20 Task 70a, ADR-727,
// RG-1). In 41f's walk a new party's phone at T8 asked staff to "join the
// table's open bill", naming nothing: it was Monday's, still owed.

// TestARequestNamesTheBillsItCouldJoin: a request at a table with bills open
// names each, the oldest first, with its number, its trading day, whether
// that day is before the venue's, its total and what is still owed; one at a
// table joined to a party's bill names the party's; one at a free table
// names none.
func TestARequestNamesTheBillsItCouldJoin(t *testing.T) {
	w := newRequestWorld(t)
	ctx := context.Background()
	clock := &movedClock{at: now} // 18 Sep, 10:00 at the venue
	s, err := New(Options{DB: w.d, Clock: clock})
	if err != nil {
		t.Fatal(err)
	}

	// The 18th's party at table 4, its request accepted and half of it paid:
	// left open, as a close lets it be.
	first := party(t, s)
	asked, err := first.PlaceRound(ctx, guest("t4-first"), w.g.twoOatAndABrownie(4))
	if err != nil {
		t.Fatal(err)
	}
	took, err := s.AcceptRound(ctx, cashier("t4-accept"), asked.PublicID, AcceptRequest{Covers: 2})
	if err != nil {
		t.Fatal(err)
	}
	old := must(t)(s.Order(ctx, 1, took.Round.OrderID))
	half := inr(old.State.Totals.Total.Minor / 2)
	if _, err := s.TenderPayment(ctx, cashier("t4-pay"), took.Round.OrderID, TenderPayment{Method: order.PaymentCash, Amount: half}); err != nil {
		t.Fatal(err)
	}

	// Two days on: table 4 seats a second party, table 5 a party whose bill
	// takes table 7 in; table 6 is free.
	clock.at = now.Add(48 * time.Hour)
	second := must(t)(s.Open(ctx, cashier("t4-second"), OpenOrder{Channel: order.ChannelCounter, TableID: 4, Covers: 1, AnotherParty: true}))
	five := must(t)(s.Open(ctx, cashier("t5"), OpenOrder{Channel: order.ChannelCounter, TableID: 5, Covers: 3}))
	if _, err := s.JoinTables(ctx, cashier("t5-join"), five.OrderID, JoinTables{Tables: []int64{7}}); err != nil {
		t.Fatal(err)
	}
	for _, table := range []int64{4, 5, 7} {
		// A phone with no session at a table with a bill open: a request to join.
		if _, err := s.PlaceRound(ctx, guest("new-"+string(rune('0'+table))), w.g.twoOatAndABrownie(table)); err != nil {
			t.Fatalf("a new phone at table %d: %v", table, err)
		}
	}
	if _, err := party(t, s).PlaceRound(ctx, guest("free-6"), w.g.twoOatAndABrownie(6)); err != nil {
		t.Fatal(err)
	}

	list, err := s.WaitingRounds(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	at := map[int64]Request{}
	for _, r := range list {
		at[r.TableID] = r
	}
	oldBill := JoinableBill{
		PublicID: old.PublicID, Number: old.State.Number, TradingDay: "2026-09-18", EarlierDay: true,
		Total: old.State.Totals.Total, BalanceDue: inr(old.State.Totals.Total.Minor - half.Minor),
	}
	today := func(r Result) JoinableBill {
		return JoinableBill{PublicID: r.PublicID, Number: r.State.Number, TradingDay: "2026-09-20", Total: inr(0), BalanceDue: inr(0)}
	}
	tests := []struct {
		name  string
		table int64
		want  []JoinableBill
	}{
		{"an earlier day's bill and today's, the oldest first", 4, []JoinableBill{oldBill, today(second)}},
		{"today's bill alone", 5, []JoinableBill{today(five)}},
		{"a table joined to a party's bill: the party's", 7, []JoinableBill{today(five)}},
		{"a free table: none", 6, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, ok := at[tt.table]
			if !ok {
				t.Fatalf("no request at table %d among %d", tt.table, len(list))
			}
			if r.JoinsOpenTicket != (len(tt.want) > 0) {
				t.Errorf("joins open ticket = %v", r.JoinsOpenTicket)
			}
			if len(r.Joins) != len(tt.want) {
				t.Fatalf("joins = %+v\nwant %+v", r.Joins, tt.want)
			}
			for i := range tt.want {
				if r.Joins[i] != tt.want[i] {
					t.Errorf("bill %d = %+v\nwant     %+v", i, r.Joins[i], tt.want[i])
				}
			}
		})
	}
	if oldBill.Number == 0 || second.State.Number == 0 || oldBill.BalanceDue.Minor == 0 {
		t.Errorf("the bills were not numbered or owed nothing: %+v, %d", oldBill, second.State.Number)
	}

	// The first bill named is the one Accept puts the request on: the till
	// says so, and until staff can say which (Task 70b) it is the oldest.
	took, err = s.AcceptRound(ctx, cashier("t4-new-accept"), at[4].PublicID, AcceptRequest{})
	if err != nil || took.OrderPublicID != at[4].Joins[0].PublicID {
		t.Errorf("accepted onto %q (%v), want the first named, %s", took.OrderPublicID, err, at[4].Joins[0].PublicID)
	}
}

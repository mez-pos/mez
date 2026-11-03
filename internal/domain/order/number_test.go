package order

import (
	"errors"
	"testing"
)

// TestOpenedCarriesTheDailyNumber: the number an order opens with, and the
// trading day it belongs to, are the order's for good (Phase 19 Task 5,
// ADR-431). An order opened before numbers existed has neither; a number
// with no day, a day with no number, or either malformed, is refused.
func TestOpenedCarriesTheDailyNumber(t *testing.T) {
	numbered := func(n int64, day string) OrderOpened {
		o := opened()
		o.Number, o.TradingDay = n, day
		return o
	}
	tests := []struct {
		name    string
		open    OrderOpened
		number  int64
		day     string
		refused bool
	}{
		{name: "the first of the day", open: numbered(1, "2026-11-03"), number: 1, day: "2026-11-03"},
		{name: "a busy day past four figures", open: numbered(10_042, "2026-11-03"), number: 10_042, day: "2026-11-03"},
		{name: "an order from before numbers", open: opened()},
		{name: "a negative number", open: numbered(-1, "2026-11-03"), refused: true},
		{name: "a number with no day", open: numbered(7, ""), refused: true},
		{name: "a day with no number", open: numbered(0, "2026-11-03"), refused: true},
		{name: "a day that is not a date", open: numbered(7, "3 Nov 2026"), refused: true},
		{name: "a day that does not exist", open: numbered(7, "2026-02-30"), refused: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := Project(stream(tt.open), untaxed)
			if tt.refused {
				if !errors.Is(err, ErrInvalidPayload) {
					t.Fatalf("Project = %v, want ErrInvalidPayload", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if s.Number != tt.number || s.TradingDay != tt.day {
				t.Errorf("number %d on %q, want %d on %q", s.Number, s.TradingDay, tt.number, tt.day)
			}
		})
	}
}

// TestTheNumberOutlivesTheOrder: nothing after the opening changes it, not a
// close and a reopen, nor a move to a table.
func TestTheNumberOutlivesTheOrder(t *testing.T) {
	o := opened()
	o.Number, o.TradingDay = 142, "2026-11-03"
	s := mustProject(t, o, coffee(1), pay(PaymentCash, 22000), closed, OrderReopened{Reason: "wrong tender", AuthorisedBy: 3})
	if s.Number != 142 || s.TradingDay != "2026-11-03" {
		t.Errorf("after a close and a reopen: %d on %q", s.Number, s.TradingDay)
	}
}

package order

import (
	"context"
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

func TestOrderingOf(t *testing.T) {
	state := func(invoiced bool, due int64, status order.Status) *order.State {
		return &order.State{Status: status, Invoiced: invoiced, Totals: order.Totals{BalanceDue: inr(due)}}
	}
	tests := []struct {
		name      string
		shiftOpen bool
		ticket    *order.State
		bound     bool
		want      NotOrdering
	}{
		{"no shift open", false, nil, false, OrderingClosed},
		{"no shift open, the sitting's phone", false, state(false, 4200, order.StatusOpen), true, OrderingClosed},
		{"no ticket", true, nil, false, ""},
		{"a ticket taking lines, a phone joining", true, state(false, 4200, order.StatusOpen), false, ""},
		{"a ticket taking lines, the sitting's phone", true, state(false, 4200, order.StatusOpen), true, ""},
		{"part paid", true, state(false, 2200, order.StatusSettling), true, ""},
		{"paid in full, the sitting's phone: a new bill", true, state(true, 0, order.StatusSettling), true, ""},
		{"paid in full, a phone of no sitting", true, state(true, 0, order.StatusSettling), false, OrderingSettling},
		{"invoiced and owing again", true, state(true, 1000, order.StatusSettling), true, OrderingSettling},
		{"invoiced and owed change", true, state(true, -500, order.StatusSettling), true, OrderingSettling},
		{"on hold", true, state(false, 4200, order.StatusHeld), true, OrderingSettling},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := orderingOf(tt.shiftOpen, tt.ticket, tt.bound); got != tt.want {
				t.Errorf("orderingOf = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestATableSaysWhetherItTakesOrders: read from the venue as it stands, the
// shift and the table's ticket.
func TestATableSaysWhetherItTakesOrders(t *testing.T) {
	w := newPrepayWorld(t, true, PayAtTable)
	ctx := context.Background()
	if got, err := w.s.TableOrdering(ctx, 1, 4, false); err != nil || got != "" {
		t.Fatalf("an open venue, an empty table: %q, %v", got, err)
	}
	opened := must(t)(w.s.Open(ctx, cashier(""), OpenOrder{Channel: order.ChannelCounter, TableID: 4, Covers: 2}))
	must(t)(w.s.AddLine(ctx, cashier(""), opened.OrderID, dosa(1)))
	if got, _ := w.s.TableOrdering(ctx, 1, 4, false); got != "" {
		t.Errorf("a table with a ticket owing: %q", got)
	}
	w.closeShift(t)
	if got, err := w.s.TableOrdering(ctx, 1, 4, true); err != nil || got != OrderingClosed {
		t.Errorf("the venue shut: %q, %v", got, err)
	}
}

// paidTicket seats table 4 and settles it in full: a bill invoiced and done.
func (w *prepayWorld) paidTicket(t *testing.T) Result {
	t.Helper()
	ctx := context.Background()
	opened := must(t)(w.s.Open(ctx, cashier(""), OpenOrder{Channel: order.ChannelCounter, TableID: 4, Covers: 2}))
	added := must(t)(w.s.AddLine(ctx, cashier(""), opened.OrderID, dosa(1)))
	paid := must(t)(w.s.TenderPayment(ctx, cashier(""), opened.OrderID, TenderPayment{Method: order.PaymentCash, Amount: added.State.Totals.BalanceDue}))
	if !paid.State.Invoiced || !paid.State.Totals.BalanceDue.IsZero() {
		t.Fatalf("the paid ticket: invoiced %v, owing %v", paid.State.Invoiced, paid.State.Totals.BalanceDue)
	}
	return paid
}

// TestTheLandingSaysWhatPlacingDoes: at a bill paid in full, the landing's
// answer is what a round meets. The sitting's phone is told it orders, and
// its round rolls the bill into a new one; a phone of no sitting is told the
// bill is being settled, and is refused when it places a round where guests
// pay first, or when staff accept it where they pay later.
func TestTheLandingSaysWhatPlacingDoes(t *testing.T) {
	ctx := context.Background()
	t.Run("pay first, a phone of no sitting", func(t *testing.T) {
		w := newPrepayWorld(t, true, PayFirst)
		w.paidTicket(t)
		if got, _ := w.s.TableOrdering(ctx, 1, 4, false); got != OrderingSettling {
			t.Fatalf("the landing says %q", got)
		}
		if _, err := w.s.PlaceRound(ctx, guest("k1"), w.g.twoOatAndABrownie(4)); !errors.Is(err, ErrTableBusy) {
			t.Errorf("placing: %v, want ErrTableBusy", err)
		}
	})
	t.Run("pay later, a phone of no sitting", func(t *testing.T) {
		w := newPrepayWorld(t, true, PayAtTable)
		w.paidTicket(t)
		if got, _ := w.s.TableOrdering(ctx, 1, 4, false); got != OrderingSettling {
			t.Fatalf("the landing says %q", got)
		}
		round, err := w.s.PlaceRound(ctx, guest("k1"), w.g.twoOatAndABrownie(4))
		if err != nil {
			t.Fatalf("placing: %v", err)
		}
		if _, err := w.s.AcceptRound(ctx, cashier("a1"), round.PublicID, AcceptRequest{}); !errors.Is(err, ErrTableBusy) {
			t.Errorf("accepting: %v, want ErrTableBusy", err)
		}
	})
	for _, mode := range []PayMode{PayFirst, PayAtTable} {
		t.Run(string(mode)+", the sitting's phone", func(t *testing.T) {
			w := newPrepayWorld(t, true, mode)
			paid := w.paidTicket(t)
			if got, _ := w.s.TableOrdering(ctx, 1, 4, true); got != "" {
				t.Fatalf("the landing says %q", got)
			}
			if _, err := party(t, w.s).PlaceRound(ctx, guest("k1"), w.g.twoOatAndABrownie(4)); err != nil {
				t.Fatalf("placing: %v", err)
			}
			if old := must(t)(w.s.Order(ctx, 1, paid.OrderID)); old.State.Status != order.StatusClosed {
				t.Errorf("the paid bill is %s, want it rolled", old.State.Status)
			}
		})
	}
	t.Run("the venue shut", func(t *testing.T) {
		w := newPrepayWorld(t, true, PayAtTable)
		w.closeShift(t)
		if got, _ := w.s.TableOrdering(ctx, 1, 4, false); got != OrderingClosed {
			t.Fatalf("the landing says %q", got)
		}
		if _, err := party(t, w.s).PlaceRound(ctx, guest("k1"), w.g.twoOatAndABrownie(4)); !errors.Is(err, shift.ErrNoOpenShift) {
			t.Errorf("placing: %v, want ErrNoOpenShift", err)
		}
	})
}

package order

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
)

// paidTableWithDessert is a table's ticket paid in full with its dessert
// never fired: the coffee went with Send, the tart waits for course 2.
func paidTableWithDessert(t *testing.T, s *Service) int64 {
	t.Helper()
	ctx := context.Background()
	coffee1 := AddLine{ItemID: 2, Name: "Filter coffee", Qty: 1, UnitPrice: inr(4000), Station: "bar", Course: 1, TaxRate: 5000, HSN: "996331"}
	tart := AddLine{ItemID: 3, Name: "Lemon tart", Qty: 1, UnitPrice: inr(19000), Station: "kitchen", Course: 2, TaxRate: 5000, HSN: "996331"}
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), id, coffee1))
	must(t)(s.AddLine(ctx, cashier(""), id, tart))
	res := must(t)(s.Send(ctx, cashier(""), id))
	paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: res.State.Totals.BalanceDue}))
	if paid.State.Status == order.StatusClosed || !paid.State.Invoiced {
		t.Fatalf("a table's ticket paid in full: status %s, invoiced %v; want it open at its table, invoiced", paid.State.Status, paid.State.Invoiced)
	}
	return id
}

// TestATablesTicketIsNotClosedOverADishNeverSent (TILL-52, ADR-533): a
// table paid in full before its dessert was fired. A plain close is refused,
// appending nothing, so the till can ask; the close that sends sends the
// tart, then closes. A ticket with nothing waiting closes as before.
func TestATablesTicketIsNotClosedOverADishNeverSent(t *testing.T) {
	ctx := context.Background()
	s, _, _ := newService(t)
	id := paidTableWithDessert(t, s)
	before := must(t)(s.Order(ctx, 1, id)).State.LastSeq

	if _, err := s.Close(ctx, cashier(""), id); !errors.Is(err, ErrLinesWaiting) {
		t.Fatalf("closing a ticket with its dessert never sent: %v, want ErrLinesWaiting", err)
	}
	if after := must(t)(s.Order(ctx, 1, id)); after.State.LastSeq != before || after.State.Status == order.StatusClosed {
		t.Fatalf("a refused close appended: last seq %d (was %d), status %s", after.State.LastSeq, before, after.State.Status)
	}

	closed := must(t)(s.CloseSending(ctx, cashier(""), id))
	if closed.State.Status != order.StatusClosed {
		t.Fatalf("status %s, events %v: want it closed", closed.State.Status, kinds(closed))
	}
	if got := sentTo(closed); !slices.Equal(got, []string{"kitchen"}) {
		t.Errorf("sent to %v, want the tart to the kitchen", got)
	}
	for _, l := range closed.State.Lines {
		if !l.Sent {
			t.Errorf("line %d (%s) was paid for and never sent", l.ID, l.Name)
		}
	}

	// Everything sent: a plain close closes, as it always did.
	other := open(t, s).OrderID
	res := must(t)(s.AddLine(ctx, cashier(""), other, coffee(1)))
	must(t)(s.Send(ctx, cashier(""), other))
	must(t)(s.TenderPayment(ctx, cashier(""), other, TenderPayment{Method: order.PaymentCash, Amount: res.State.Totals.BalanceDue}))
	if done := must(t)(s.Close(ctx, cashier(""), other)); done.State.Status != order.StatusClosed || len(sentTo(done)) != 0 {
		t.Errorf("a ticket with nothing waiting: status %s, sent %v", done.State.Status, sentTo(done))
	}
}

// TestThePartysNextRoundSendsTheDessertItsTicketHeld (TILL-52, ADR-533): a
// guest's phone orders again at a table whose ticket is paid. Nobody is
// there to ask, so the roll's close sends the tart rather than drop it.
func TestThePartysNextRoundSendsTheDessertItsTicketHeld(t *testing.T) {
	ctx := context.Background()
	s, _, _ := newService(t)
	id := paidTableWithDessert(t, s)

	rolled, err := s.rollSettledTicket(ctx, 1, id)
	if err != nil || !rolled {
		t.Fatalf("rollSettledTicket = %v, %v; want the paid ticket rolled", rolled, err)
	}
	after := must(t)(s.Order(ctx, 1, id))
	if after.State.Status != order.StatusClosed {
		t.Fatalf("status %s: want the paid ticket closed for the next round", after.State.Status)
	}
	for _, l := range after.State.Lines {
		if !l.Sent {
			t.Errorf("line %d (%s) was dropped by the roll", l.ID, l.Name)
		}
	}
}

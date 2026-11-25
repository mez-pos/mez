package order

import (
	"context"
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
)

// The cash handed over (ADR-624) goes on the payment's event as the till
// sent it, and is read back with the order. It is not part of what makes
// the payment the one it is: sent again under its key with the notes keyed
// otherwise, as a retry of a lost answer may be, the payment is replayed
// as it was recorded, never taken twice.
func TestTheCashHandedOverIsKept(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), id, dosa(1)))

	part := must(t)(s.TenderPayment(ctx, cashier("part"), id, TenderPayment{
		Method: order.PaymentCash, Amount: inr(10000), Tip: inr(500), Received: inr(50000),
	}))
	var tendered *order.PaymentTendered
	for _, e := range part.Events {
		if p, ok := e.Payload.(order.PaymentTendered); ok {
			tendered = &p
		}
	}
	if tendered == nil || tendered.Received != inr(50000) {
		t.Fatalf("the event = %+v", tendered)
	}

	// The rest, a 500 note for what is left: settling, it issues the invoice.
	due := part.State.Totals.CashDue
	if due.IsZero() {
		due = part.State.Totals.BalanceDue
	}
	settled := must(t)(s.TenderPayment(ctx, cashier("rest"), id, TenderPayment{
		Method: order.PaymentCash, Amount: due, Received: inr(50000),
	}))
	if !settled.State.Invoiced {
		t.Fatalf("the settling payment issued no invoice: %+v", settled.State.Totals)
	}

	got, err := s.Order(ctx, 1, id)
	if err != nil {
		t.Fatal(err)
	}
	tenders := got.State.Tenders
	if len(tenders) != 2 {
		t.Fatalf("tenders = %+v", tenders)
	}
	if c := tenders[0].Change(); tenders[0].Received != inr(50000) || c != inr(39500) {
		t.Errorf("the first payment read back with %+v received, %+v change; want 50000 and 39500", tenders[0].Received, c)
	}
	if c := tenders[1].Change(); c.Minor != 50000-due.Minor {
		t.Errorf("the second payment's change = %+v, want %d", c, 50000-due.Minor)
	}

	// Sent again under its key with other notes: the first, as recorded.
	again, err := s.TenderPayment(ctx, cashier("part"), id, TenderPayment{
		Method: order.PaymentCash, Amount: inr(10000), Tip: inr(500), Received: inr(20000),
	})
	if err != nil {
		t.Fatalf("the key again with other notes: %v, want the first payment replayed", err)
	}
	after, err := s.Order(ctx, 1, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.State.Tenders) != 2 || after.State.Tenders[0].Received != inr(50000) {
		t.Errorf("after the replay: tenders %+v, want the same two, the first with 50000 received", after.State.Tenders)
	}
	if len(again.Events) == 0 || again.Events[0].Seq != part.Events[0].Seq {
		t.Errorf("the replay answered events %+v, want the first payment's", again.Events)
	}
	// Another amount under the key is another payment, and refused as such.
	_, err = s.TenderPayment(ctx, cashier("part"), id, TenderPayment{
		Method: order.PaymentCash, Amount: inr(9000), Tip: inr(500), Received: inr(50000),
	})
	if !errors.Is(err, ErrIdempotencyKeyReused) {
		t.Errorf("the key again with another amount: %v, want ErrIdempotencyKeyReused", err)
	}
}

// A figure that could not have been handed over is refused, and nothing is
// written: cash handed over on a card.
func TestCashHandedOverOnACardIsRefused(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), id, dosa(1)))
	_, err := s.TenderPayment(ctx, cashier(""), id, TenderPayment{
		Method: order.PaymentCard, Amount: inr(10000), Received: inr(50000),
	})
	if !errors.Is(err, order.ErrInvalidPayload) {
		t.Fatalf("err = %v, want ErrInvalidPayload", err)
	}
	got, err := s.Order(ctx, 1, id)
	if err != nil || len(got.State.Tenders) != 0 {
		t.Fatalf("a refused payment left one: %+v, %v", got.State.Tenders, err)
	}
}

package order

import (
	"context"
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
)

// TestGuestsCountedAgain: the count an order opened with is put right by a
// command of its own (Phase 20 Task 37b, ADR-644, 1 and 2), once under its
// key, refused from a stale screen, and refused once the bill is invoiced.
func TestGuestsCountedAgain(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()
	opened := must(t)(s.Open(ctx, cashier(""), OpenOrder{Channel: order.ChannelCounter, TableID: 4, Covers: 2}))
	id := opened.OrderID

	res := must(t)(s.ChangeCovers(ctx, cashier("guests-1"), id, ChangeCovers{From: 2, To: 4}))
	if len(res.Events) != 1 || res.Events[0].Type != order.TypeOrderCoversChanged || res.State.Covers != 4 {
		t.Fatalf("counted again: %d events, %+v, covers %d", len(res.Events), res.Events, res.State.Covers)
	}
	// The same request again, its answer lost on the way: the same answer,
	// and nothing counted twice.
	again := must(t)(s.ChangeCovers(ctx, cashier("guests-1"), id, ChangeCovers{From: 2, To: 4}))
	if again.State.LastSeq != res.State.LastSeq || again.State.Covers != 4 {
		t.Errorf("a retry under its key moved the order to seq %d with %d guests", again.State.LastSeq, again.State.Covers)
	}

	refusals := []struct {
		name    string
		cmd     ChangeCovers
		wantErr error
	}{
		{"from the count before", ChangeCovers{From: 2, To: 5}, order.ErrCoversMismatch},
		{"to nobody", ChangeCovers{From: 4, To: 0}, order.ErrInvalidPayload},
		{"to what it has", ChangeCovers{From: 4, To: 4}, order.ErrInvalidPayload},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.ChangeCovers(ctx, cashier(""), id, tt.cmd); !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
	if _, err := s.ChangeCovers(ctx, cashier(""), id+99, ChangeCovers{From: 2, To: 3}); !errors.Is(err, ErrOrderNotFound) {
		t.Errorf("an order nobody has: err = %v", err)
	}

	// Put aside, the order takes no count; brought back, it does.
	must(t)(s.Hold(ctx, cashier(""), id))
	if _, err := s.ChangeCovers(ctx, cashier(""), id, ChangeCovers{From: 4, To: 5}); !errors.Is(err, order.ErrOrderHeld) {
		t.Errorf("put aside: err = %v, want %v", err, order.ErrOrderHeld)
	}
	must(t)(s.Resume(ctx, cashier(""), id))

	// Part paid, the guests are still counted: the bill is not yet invoiced.
	must(t)(s.AddLine(ctx, cashier(""), id, coffee(1)))
	must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentUPI, Amount: inr(1000)}))
	if got := must(t)(s.ChangeCovers(ctx, cashier(""), id, ChangeCovers{From: 4, To: 3})).State.Covers; got != 3 {
		t.Errorf("part paid: covers = %d, want 3", got)
	}
	must(t)(s.ChangeCovers(ctx, cashier(""), id, ChangeCovers{From: 3, To: 4}))

	// Paid in full, the bill is invoiced and stays at its table: its guests
	// were counted with the invoice.
	due := must(t)(s.Order(ctx, 1, id)).State.Totals.BalanceDue
	paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentUPI, Amount: due}))
	if !paid.State.Invoiced {
		t.Fatal("the bill paid in full was not invoiced")
	}
	if _, err := s.ChangeCovers(ctx, cashier(""), id, ChangeCovers{From: 4, To: 6}); !errors.Is(err, order.ErrOrderInvoiced) {
		t.Errorf("once invoiced: err = %v, want %v", err, order.ErrOrderInvoiced)
	}
	if got := must(t)(s.Order(ctx, 1, id)).State.Covers; got != 4 {
		t.Errorf("covers = %d after the refusals, want 4", got)
	}
}

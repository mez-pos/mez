package order

import (
	"errors"
	"testing"
)

// billOf is the bill as it stands after the payloads before it: its price
// snapshot carries the order's total, as the service builds it.
func billOf(t *testing.T, before ...Payload) BillPrinted {
	t.Helper()
	st := mustProject(t, before...)
	return BillPrinted{Prices: InvoicePrices{Total: st.Totals.Total, Subtotal: st.Totals.Subtotal}}
}

// TestABillIsPrintedBeforePayment: a bill printed for the guest to read
// (ADR-434) is counted on the order and changes nothing it owes. It is
// refused on an order with nothing to bill, once the order is invoiced (the
// invoice is the paper then, ADR-078), on hold, after close, and when its
// total is not the order's.
func TestABillIsPrintedBeforePayment(t *testing.T) {
	two := []Payload{opened(), coffee(2)}
	bill := billOf(t, two...)

	t.Run("printed, twice, owing the same", func(t *testing.T) {
		before := mustProject(t, two...)
		s := mustProject(t, append(two, bill, bill)...)
		if s.BillsPrinted != 2 {
			t.Errorf("BillsPrinted = %d, want 2", s.BillsPrinted)
		}
		if s.Totals != before.Totals || s.Status != StatusOpen {
			t.Errorf("printing a bill changed the order: %+v, %s", s.Totals, s.Status)
		}
	})

	t.Run("and after part of it is paid", func(t *testing.T) {
		paid := append(two, pay(PaymentCash, 10000))
		s := mustProject(t, append(paid, billOf(t, paid...))...)
		if s.BillsPrinted != 1 {
			t.Errorf("BillsPrinted = %d", s.BillsPrinted)
		}
	})

	tests := []struct {
		name     string
		payloads []Payload
		want     error
	}{
		{"nothing on the order", []Payload{opened(), billOf(t, opened())}, ErrNothingToBill},
		{"every line voided", []Payload{opened(), coffee(1), void(2), billOf(t, opened(), coffee(1), void(2))}, ErrNothingToBill},
		{"a total that is not the bill's", append(two, BillPrinted{Prices: InvoicePrices{Total: inr(1)}}), ErrInvalidPayload},
		{"on hold", append(two, OrderHeld{}, bill), ErrOrderHeld},
		{
			"once invoiced",
			append(two, pay(PaymentCash, 44000), invoiceNo("NF/1"), bill),
			ErrAlreadyInvoiced,
		},
		{
			"after close",
			append(two, pay(PaymentCash, 44000), invoiceNo("NF/1"), closed, bill),
			ErrOrderClosed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Project(stream(tt.payloads...), untaxed); !errors.Is(err, tt.want) {
				t.Errorf("Project = %v, want %v", err, tt.want)
			}
		})
	}
}

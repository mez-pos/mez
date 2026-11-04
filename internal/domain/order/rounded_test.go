package order_test

import (
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
)

// TestRoundedTotal (Phase 19 Task 15c): the total as the bill was settled,
// the invoice's total with its cash rounding (ADR-377), up or down; the
// total itself where nothing was rounded, a snapshot's zero rounding
// carrying no currency of its own; and a rounding in another currency is
// an error, never a guess.
func TestRoundedTotal(t *testing.T) {
	inr := func(minor int64) money.Amount { return money.Amount{Minor: minor, Currency: "INR"} }
	tests := []struct {
		name    string
		prices  order.InvoicePrices
		want    money.Amount
		wantErr bool
	}{
		{"nothing rounded", order.InvoicePrices{Total: inr(10125)}, inr(10125), false},
		{"a zero rounding with no currency", order.InvoicePrices{Total: inr(10125), Rounding: money.Amount{}}, inr(10125), false},
		{"rounded down", order.InvoicePrices{Total: inr(10125), Rounding: inr(-25)}, inr(10100), false},
		{"rounded up", order.InvoicePrices{Total: inr(10130), Rounding: inr(20)}, inr(10150), false},
		{"in another currency", order.InvoicePrices{Total: inr(10125), Rounding: money.Amount{Minor: -25, Currency: "GBP"}}, money.Amount{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.prices.RoundedTotal()
			if (err != nil) != tt.wantErr || (tt.wantErr && !errors.Is(err, money.ErrCurrencyMismatch)) {
				t.Fatalf("err = %v, want an error %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("RoundedTotal = %+v, want %+v", got, tt.want)
			}
		})
	}
}

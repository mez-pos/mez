package order

import (
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/domain/money"
)

// TestCollected (Phase 20 Task 62, ADR-713): what a day's payments, voids
// and refunds come to, tips apart, whichever day took the money.
func TestCollected(t *testing.T) {
	card := PaymentTendered{Method: PaymentCard, Amount: inr(100000), Tip: inr(5000)}
	cash := PaymentTendered{Method: PaymentCash, Amount: inr(56200), Tip: inr(0), Received: inr(60000)}
	tests := []struct {
		name    string
		takings []Taking
		want    int64
		err     error
	}{
		{"nothing taken", nil, 0, nil},
		{"a payment at what it paid of the bill, its tip apart", []Taking{{Payload: card}}, 100000, nil},
		{"the change is never counted", []Taking{{Payload: cash}}, 56200, nil},
		{"two payments", []Taking{{Payload: card}, {Payload: cash}}, 156200, nil},
		{"a refund the same day", []Taking{
			{Payload: card},
			{Payload: RefundIssued{Amount: inr(12600), AgainstPaymentID: 4}},
		}, 87400, nil},
		{"a refund alone, against a bill paid on a day before: the day gave it back", []Taking{
			{Payload: cash},
			{Payload: RefundIssued{Amount: inr(12600), AgainstPaymentID: 4}},
		}, 43600, nil},
		{"a day of refunds alone is below nothing", []Taking{
			{Payload: RefundIssued{Amount: inr(12600), AgainstPaymentID: 4}},
		}, -12600, nil},
		{"a void at what its payment paid, its tip apart", []Taking{
			{Payload: card},
			{Payload: PaymentVoided{PaymentID: 4, Reason: "charged twice"}, Voided: &card},
		}, 0, nil},
		{"a void of a payment taken on a day before", []Taking{
			{Payload: cash},
			{Payload: PaymentVoided{PaymentID: 4, Reason: "charged twice"}, Voided: &card},
		}, -43800, nil},
		{"a void whose payment was not read with it is refused", []Taking{
			{Payload: PaymentVoided{PaymentID: 4, Reason: "charged twice"}},
		}, 0, ErrPaymentNotFound},
		{"an event that moves no money is refused", []Taking{
			{Payload: card}, {Payload: OrderClosed{ClosedBy: 7}},
		}, 0, ErrNotATaking},
		{"a payment in another currency is refused", []Taking{
			{Payload: PaymentTendered{Method: PaymentCard, Amount: money.Amount{Minor: 100, Currency: "USD"}}},
		}, 0, money.ErrCurrencyMismatch},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Collected("INR", tc.takings)
			if !errors.Is(err, tc.err) {
				t.Fatalf("err = %v, want %v", err, tc.err)
			}
			if tc.err != nil {
				return
			}
			if got != inr(tc.want) {
				t.Errorf("collected = %+v, want %d INR", got, tc.want)
			}
		})
	}
	if _, err := Collected("", nil); err == nil {
		t.Error("no currency: collected nothing in nothing")
	}
}

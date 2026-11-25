package order

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/money"
)

// The cash handed over (ADR-624): a cash payment may say what the guest
// handed over, whole, and the change is what that leaves after the bill's
// part and the tip. A payment that does not say is taken as ever.

// handed is a cash payment of minor toward the bill, tip on top, with the
// notes handed over.
func handed(minor, tip, received int64) PaymentTendered {
	p := pay(PaymentCash, minor)
	p.Tip, p.Received = inr(tip), inr(received)
	return p
}

func TestTheCashReceivedAndItsChange(t *testing.T) {
	tests := []struct {
		name         string
		tender       PaymentTendered
		wantReceived int64
		wantChange   int64
	}{
		{"a 100 note for 85", handed(8500, 0, 10000), 10000, 1500},
		{"a tip out of the change", handed(8500, 1000, 10000), 10000, 500},
		{"exactly the bill", handed(8500, 0, 8500), 8500, 0},
		{"exactly the bill and the tip", handed(8500, 1500, 10000), 10000, 0},
		{"a part of the bill, all of it handed over", handed(5000, 0, 5000), 5000, 0},
		{"a 2,000 note for a tea", handed(8500, 0, 200000), 200000, 191500},
		{"cash that does not say", pay(PaymentCash, 8500), 0, 0},
		{"a card", pay(PaymentCard, 8500), 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := mustProject(t, opened(), dish("Filter coffee", 1, 8500), tt.tender)
			if len(s.Tenders) != 1 {
				t.Fatalf("tenders = %+v", s.Tenders)
			}
			got := s.Tenders[0]
			if got.Received.Minor != tt.wantReceived {
				t.Errorf("received = %d, want %d", got.Received.Minor, tt.wantReceived)
			}
			if c := got.Change(); c.Minor != tt.wantChange || c.Currency != "INR" {
				t.Errorf("change = %+v, want %d INR", c, tt.wantChange)
			}
		})
	}
}

func TestACashReceivedThatCannotBeIsRefused(t *testing.T) {
	card, upi := pay(PaymentCard, 8500), pay(PaymentUPI, 8500)
	card.Received, upi.Received = inr(10000), inr(10000)
	dollars := handed(8500, 0, 0)
	dollars.Received = money.Amount{Minor: 10000, Currency: "USD"}
	tests := []struct {
		name   string
		tender PaymentTendered
		says   string
	}{
		{"handed over by card", card, "hands no cash over"},
		{"handed over by UPI", upi, "hands no cash over"},
		{"less than the payment", handed(8500, 0, 8000), "less than the payment"},
		{"less than the payment and its tip", handed(8500, 1000, 9000), "less than the payment and its tip, 9500"},
		{"below zero", handed(8500, 0, -10000), "negative"},
		{"in another currency", dollars, `"USD"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Project(stream(opened(), dish("Filter coffee", 1, 8500), tt.tender), untaxed)
			if !errors.Is(err, ErrInvalidPayload) {
				t.Fatalf("err = %v, want ErrInvalidPayload", err)
			}
			if !strings.Contains(err.Error(), tt.says) {
				t.Errorf("err = %q, want it to say %q", err, tt.says)
			}
		})
	}
}

// TestTheCashReceivedMovesNothing: the notes handed over are a record of
// the sale, not money of the bill's. Every total, what is paid, the tips,
// the rounding and what is due, is as it would be without them.
func TestTheCashReceivedMovesNothing(t *testing.T) {
	bill := cashOrder(100, money.HalfUp, 8452)
	plain := mustProject(t, append(bill, handed(8500, 1000, 0))...)
	notes := mustProject(t, append(bill, handed(8500, 1000, 20000))...)
	if !reflect.DeepEqual(plain.Totals, notes.Totals) {
		t.Errorf("totals moved:\nwithout %+v\n   with %+v", plain.Totals, notes.Totals)
	}
	if !plain.Totals.BalanceDue.IsZero() || !notes.Totals.BalanceDue.IsZero() {
		t.Errorf("the bill did not settle: %d and %d due", plain.Totals.BalanceDue.Minor, notes.Totals.BalanceDue.Minor)
	}
}

// TestAPaymentThatDoesNotSayIsAsBefore: no figure is no key, so a payment
// from before ADR-624, and a card's, are the same JSON as they always were,
// and an old payment read back has none.
func TestAPaymentThatDoesNotSayIsAsBefore(t *testing.T) {
	b, err := json.Marshal(pay(PaymentCash, 8500))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "received") {
		t.Errorf("a payment with no cash received says one: %s", b)
	}
	old := `{"method":"cash","amount":{"minor":8500,"currency":"INR"},"tip":{"minor":0,"currency":"INR"},"tendered_by":11}`
	got, err := DecodePayload(TypePaymentTendered, json.RawMessage(old))
	if err != nil {
		t.Fatal(err)
	}
	if p := got.(PaymentTendered); !p.Received.IsZero() {
		t.Errorf("an old payment read back with %+v received", p.Received)
	}
}

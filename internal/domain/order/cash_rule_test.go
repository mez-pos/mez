package order

import (
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/domain/money"
)

// Cash exactly half a step between two settles by the venue's rule as the
// order opened (ADR-548, EC-7): half up asks for 137.00 on 136.50, where half
// to even asked for 136.00 and then 116.00 on 115.50, which to a cashier and
// a guest looked random. An order opened before the rule keeps half to even.

// cashOrder opens an order rounding cash to step by rule ("" as one opened
// before the rule) and rings one line of unit paise.
func cashOrder(step int64, rule money.Rule, unit int64) []Payload {
	o := opened()
	o.CashRoundingStep, o.CashRoundingRule = step, rule
	return []Payload{o, item("Masala omelette", 1, unit)}
}

func TestCashExactlyHalfAStepSettlesByTheRule(t *testing.T) {
	tests := []struct {
		name     string
		step     int64
		rule     money.Rule
		unit     int64
		wantCash int64
	}{
		{"136.50, half up", 100, money.HalfUp, 13650, 13700},
		{"136.50, half to even", 100, money.HalfEven, 13650, 13600},
		{"136.50, opened before the rule", 100, "", 13650, 13600},
		{"115.50, half up", 100, money.HalfUp, 11550, 11600},
		{"115.50, half to even goes up too", 100, money.HalfEven, 11550, 11600},
		{"136.25 to fifty paise, half up", 50, money.HalfUp, 13625, 13650},
		{"136.25 to fifty paise, half to even", 50, money.HalfEven, 13625, 13600},
		{"136.49, either rule", 100, money.HalfUp, 13649, 13600},
		{"136.51, either rule", 100, money.HalfEven, 13651, 13700},
		{"no rounding at all", 1, money.HalfUp, 13650, 13650},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bill := cashOrder(tt.step, tt.rule, tt.unit)
			s := mustProject(t, bill...)
			if s.Totals.CashDue.Minor != tt.wantCash {
				t.Fatalf("cash due = %d, want %d", s.Totals.CashDue.Minor, tt.wantCash)
			}
			// Paid as asked, the bill settles and the round-off is the difference.
			paid := mustProject(t, append(bill, pay(PaymentCash, tt.wantCash))...)
			if !paid.Totals.BalanceDue.IsZero() || paid.Totals.Rounding.Minor != tt.wantCash-tt.unit {
				t.Errorf("paid %d: balance %d, rounding %d, want 0 and %d",
					tt.wantCash, paid.Totals.BalanceDue.Minor, paid.Totals.Rounding.Minor, tt.wantCash-tt.unit)
			}
		})
	}
}

// TestCashAfterACardSettlesByTheRule: what cash owes after a card paid part
// is rounded by the same rule, and paying the other neighbour does not settle.
func TestCashAfterACardSettlesByTheRule(t *testing.T) {
	bill := append(cashOrder(100, money.HalfUp, 23650), pay(PaymentCard, 10000)) // cash owes 136.50
	s := mustProject(t, bill...)
	if s.Totals.CashDue.Minor != 13700 {
		t.Fatalf("cash due after the card = %d, want 137.00", s.Totals.CashDue.Minor)
	}
	settled := mustProject(t, append(bill, pay(PaymentCash, 13700))...)
	if !settled.Totals.BalanceDue.IsZero() || settled.Totals.Rounding.Minor != 50 {
		t.Errorf("137.00 in cash: balance %d, rounding %d, want 0 and 0.50", settled.Totals.BalanceDue.Minor, settled.Totals.Rounding.Minor)
	}
	short := mustProject(t, append(bill, pay(PaymentCash, 13600))...)
	if short.Totals.BalanceDue.Minor != 50 || !short.Totals.Rounding.IsZero() {
		t.Errorf("136.00 in cash by half up: balance %d, rounding %d, want 0.50 still due and no rounding", short.Totals.BalanceDue.Minor, short.Totals.Rounding.Minor)
	}
}

func TestAnUnknownCashRuleIsRefused(t *testing.T) {
	_, err := Project(stream(cashOrder(100, "half_down", 13650)...), untaxed)
	if !errors.Is(err, ErrInvalidPayload) {
		t.Errorf("err = %v, want ErrInvalidPayload", err)
	}
}

// TestTheRuleRidesWithTheOrder: a resumed projection settles by the rule the
// order opened under.
func TestTheRuleRidesWithTheOrder(t *testing.T) {
	bill := cashOrder(100, money.HalfUp, 13650)
	s := mustProject(t, bill...)
	if s.CashRoundingRule != money.HalfUp {
		t.Fatalf("rule = %q", s.CashRoundingRule)
	}
	later := []Event{NewEvent(int64(len(bill)+1), testAt, 11, 2, pay(PaymentCash, 13700))}
	r, err := Resume(s, later, untaxed)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Totals.BalanceDue.IsZero() || r.Totals.Rounding.Minor != 50 {
		t.Errorf("resumed: balance %d, rounding %d", r.Totals.BalanceDue.Minor, r.Totals.Rounding.Minor)
	}
}

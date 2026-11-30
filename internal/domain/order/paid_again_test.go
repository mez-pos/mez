package order

import "testing"

// TestTheRoundingOfABillPaidAgain (Phase 20 Task 65a): a bill paid once has
// none beyond its invoice's round-off, rounded or not; one whose card was
// voided after its invoice and paid again in cash has the rounding that
// cash added, and nothing while it still owes.
func TestTheRoundingOfABillPaidAgain(t *testing.T) {
	o := opened()
	o.CashRoundingStep = 100
	// 346.53 by card (seq 4), invoiced (seq 5), closed; its card voided as the wrong method.
	byCard := []Payload{o, dish("Chocolate brownie", 2, 15000), dish("Idli", 3, 1001), pay(PaymentCard, 34653), invoiceNo("NF/26-27/000001"), closed}
	voided := append(append([]Payload{}, byCard...), OrderReopened{Reason: "wrong_method", AuthorisedBy: 3}, PaymentVoided{PaymentID: 4, Reason: "wrong_method", AuthorisedBy: 3})

	for _, tt := range []struct {
		name    string
		bill    []Payload
		printed int64 // the invoice's own round-off, as its snapshot has it
		want    int64
	}{
		{"paid once by card", byCard, 0, 0},
		{"paid once in cash, rounded up", roundedUp, 47, 0},
		{"paid once in cash, rounded down", roundedDown, -43, 0},
		{"voided, owing all of it", voided, 0, 0},
		{"voided, a part paid again", then(voided, pay(PaymentUPI, 10000)), 0, 0},
		{"voided, paid again in cash at the rupee", then(voided, pay(PaymentCash, 34700)), 0, 47},
		{"voided, paid again by card", then(voided, pay(PaymentCard, 34653)), 0, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := projectTaxed(t, gst, tt.bill...)
			if got := s.RoundingPaidAgain(inr(tt.printed)); got != inr(tt.want) {
				t.Errorf("RoundingPaidAgain = %d, want %d (rounding %d, due %d)", got.Minor, tt.want, s.Totals.Rounding.Minor, s.Totals.BalanceDue.Minor)
			}
		})
	}
	if got := mustProject(t, opened(), item("Tea", 1, 2000)).RoundingPaidAgain(inr(0)); !got.IsZero() {
		t.Errorf("a bill with no invoice: %d", got.Minor)
	}
}

// then is bill with p after it, in a slice of its own: an append to a
// shared bill would write each case's payment into the same place.
func then(bill []Payload, p Payload) []Payload {
	return append(append([]Payload{}, bill...), p)
}

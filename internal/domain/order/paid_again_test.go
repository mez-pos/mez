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

	// None of these invoices carries a price snapshot: the round-off each
	// printed is the bill's at issue (Invoice.Rounding, Phase 20 Task 65b),
	// as the Z-report reads it, so a bill paid once in rounded cash has
	// nothing beyond it on the paper, the till and the report alike.
	for _, tt := range []struct {
		name    string
		bill    []Payload
		printed int64 // the invoice's own round-off, as the projection keeps it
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
			if got := s.Invoices[0].Rounding; got.Minor != tt.printed {
				t.Errorf("the invoice's round-off = %d, want %d", got.Minor, tt.printed)
			}
			if got := s.RoundingPaidAgain(); got != inr(tt.want) {
				t.Errorf("RoundingPaidAgain = %d, want %d (rounding %d, due %d)", got.Minor, tt.want, s.Totals.Rounding.Minor, s.Totals.BalanceDue.Minor)
			}
		})
	}
	if got := mustProject(t, opened(), item("Tea", 1, 2000)).RoundingPaidAgain(); !got.IsZero() {
		t.Errorf("a bill with no invoice: %d", got.Minor)
	}
}

// TestTheRoundingOfABillPaidAgainAndCredited (Phase 20 Task 65b): credited
// once paid again in rounded cash, the bill's rounding stands on it, so what
// its payments came to over the invoice is still there while the refund is
// owed, and after it; a note from before, which let the rounding be worked
// out again, leaves none while it owes the guest.
func TestTheRoundingOfABillPaidAgainAndCredited(t *testing.T) {
	o := opened()
	o.CashRoundingStep = 100
	// 346.53 by card (seq 4), invoiced, closed, reopened; its card voided (seq 8); 347.00 in cash (seq 9).
	repaid := []Payload{o, dish("Chocolate brownie", 2, 15000), dish("Idli", 3, 1001), pay(PaymentCard, 34653), invoiceNo("NF/26-27/000001"), closed,
		OrderReopened{Reason: "wrong_method", AuthorisedBy: 3}, PaymentVoided{PaymentID: 4, Reason: "wrong_method", AuthorisedBy: 3}, pay(PaymentCash, 34700)}
	s := projectTaxed(t, gst, repaid...)
	brownie := plan(t, s, CreditRequest{Lines: []CreditItem{{LineID: 2, Qty: 1}}})
	owed := then(repaid, note(brownie, "CN/26-27/000001"))
	fromBefore := note(brownie, "CN/26-27/000001")
	fromBefore.BillRounding = nil // as a note issued before ADR-544 said nothing of the rounding

	for _, tt := range []struct {
		name string
		bill []Payload
		want int64
	}{
		{"a brownie credited, its refund owed", owed, 47},
		{"a brownie credited and refunded", then(owed, refund(9, brownie.Total.Minor)), 47},
		{"a brownie credited by a note from before, its refund owed", then(repaid, fromBefore), 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := projectTaxed(t, gst, tt.bill...)
			if got := s.RoundingPaidAgain(); got != inr(tt.want) {
				t.Errorf("RoundingPaidAgain = %d, want %d (rounding %d, due %d, stands %v)", got.Minor, tt.want, s.Totals.Rounding.Minor, s.Totals.BalanceDue.Minor, s.RoundingStands)
			}
		})
	}
}

// then is bill with p after it, in a slice of its own: an append to a
// shared bill would write each case's payment into the same place.
func then(bill []Payload, p Payload) []Payload {
	return append(append([]Payload{}, bill...), p)
}

package order

import (
	"errors"
	"reflect"
	"testing"
)

// A credit note on a bill rounded in cash (Phase 20 Task 2a, ADR-544).
//
// roundedBill is a GST bill at a venue that rounds cash to the rupee: two
// brownies (line 2, 315.00 with tax) and three idlis (line 3, 31.53), 346.53
// in all, paid card first (seq 4) and the rest in cash (seq 5), rounded,
// then invoiced (seq 6) and closed (seq 7). A card of 200.10 leaves cash
// 146.43, paid as 146.00: rounded down by 43 paise. A card of 200.00 leaves
// 146.53, paid as 147.00: rounded up by 47.
func roundedBill(card int64) []Payload {
	o := opened()
	o.CashRoundingStep = 100
	bill := []Payload{o, dish("Chocolate brownie", 2, 15000), dish("Idli", 3, 1001), pay(PaymentCard, card)}
	s, err := Project(stream(bill...), gst)
	if err != nil {
		panic(err)
	}
	return append(bill, pay(PaymentCash, s.Totals.CashDue.Minor), invoiceNo("NF/26-27/000001"), closed)
}

var (
	roundedDown = roundedBill(20010) // paid 346.10 for 346.53
	roundedUp   = roundedBill(20000) // paid 347.00 for 346.53
)

func units(line, qty int64) CreditRequest {
	return CreditRequest{Lines: []CreditItem{{LineID: line, Qty: qty}}}
}

func amountOf(minor int64) CreditRequest {
	a := inr(minor)
	return CreditRequest{Amount: &a}
}

// everything is the whole bill by units: both brownies and all three idlis.
var everything = CreditRequest{Lines: []CreditItem{{LineID: 2, Qty: 2}, {LineID: 3, Qty: 3}}}

// TestTheRoundedBills holds the figures the tests below are worked from.
func TestTheRoundedBills(t *testing.T) {
	for _, tt := range []struct {
		name           string
		bill           []Payload
		rounding, paid int64
	}{
		{"rounded down", roundedDown, -43, 34610},
		{"rounded up", roundedUp, 47, 34700},
	} {
		s := projectTaxed(t, gst, tt.bill...)
		if s.Totals.Total != inr(34653) || s.Totals.Rounding != inr(tt.rounding) || s.Totals.NetPaid != inr(tt.paid) || s.Status != StatusClosed {
			t.Errorf("%s: total %d, rounding %d, paid %d, %s", tt.name, s.Totals.Total.Minor, s.Totals.Rounding.Minor, s.Totals.NetPaid.Minor, s.Status)
		}
	}
}

// TestACreditOnARoundedBillRefundsItsOwnTotal is EC-1: the bill's rounding
// stands once it is credited, so what is owed back is the credit note's
// total to the paisa, to whichever payment it goes back to, and the bill
// ends closed with nothing owed either way. Before, the rounding was worked
// out again from what was left, fell away, and every credit on a bill
// rounded down owed the guest its rounding less than it said.
func TestACreditOnARoundedBillRefundsItsOwnTotal(t *testing.T) {
	tests := []struct {
		name     string
		bill     []Payload
		req      CreditRequest
		refunds  []RefundIssued
		rounding int64
	}{
		{"rounded down, an idli back in cash", roundedDown, units(3, 1), []RefundIssued{refund(5, 1051)}, -43},
		{"rounded down, a brownie back on the card", roundedDown, units(2, 1), []RefundIssued{refund(4, 15750)}, -43},
		{"rounded down, an amount over card and cash", roundedDown, amountOf(20000), []RefundIssued{refund(4, 10000), refund(5, 10000)}, -43},
		{"rounded down, what was paid, by amount", roundedDown, amountOf(34610), []RefundIssued{refund(4, 20010), refund(5, 14600)}, -43},
		{"rounded up, an idli back in cash", roundedUp, units(3, 1), []RefundIssued{refund(5, 1051)}, 47},
		{"rounded up, a brownie back on the card", roundedUp, units(2, 1), []RefundIssued{refund(4, 15750)}, 47},
		// The whole of a bill gives back all that was paid, its round-off
		// booked back on the note (ADR-695): rounded up, the 47 paise too.
		{"rounded up, the whole bill", roundedUp, everything, []RefundIssued{refund(4, 20000), refund(5, 14700)}, 47},
		{"rounded down, the whole bill", roundedDown, everything, []RefundIssued{refund(4, 20010), refund(5, 14600)}, -43},
		{"rounded down, the whole bill as an amount", roundedDown, amountOf(34653), []RefundIssued{refund(4, 20010), refund(5, 14600)}, -43},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := projectTaxed(t, gst, tt.bill...)
			p := plan(t, s, tt.req)
			events := append(append(append([]Payload{}, tt.bill...), note(p, "CN/26-27/000001")), payloads(tt.refunds)...)
			after := projectTaxed(t, gst, events...)
			got := after.Totals
			var refunded int64
			for _, r := range tt.refunds {
				refunded += r.Amount.Minor
			}
			if refunded != p.RoundedTotal().Minor {
				t.Fatalf("the test's refunds come to %d, the credit to %d", refunded, p.RoundedTotal().Minor)
			}
			if !got.BalanceDue.IsZero() || !got.CashDue.IsZero() || got.Rounding != inr(tt.rounding) || got.Credited != p.RoundedTotal() || got.Refunded != inr(refunded) || after.Status != StatusClosed {
				t.Errorf("after the credit: balance %d, cash due %d, rounding %d, credited %d, refunded %d, %s",
					got.BalanceDue.Minor, got.CashDue.Minor, got.Rounding.Minor, got.Credited.Minor, got.Refunded.Minor, after.Status)
			}
			if after.RoundingAtCredit != inr(tt.rounding) {
				t.Errorf("rounding at the credit %d, want %d", after.RoundingAtCredit.Minor, tt.rounding)
			}
		})
	}
}

// TestACreditGivesBackNoMoreThanWasPaid: on a bill rounded down the last
// paise of its total were never paid, so a part credit reaching into them
// is refused before it is issued, with what can be given back: no payment
// holds them. The credit of the whole bill books the round-off back and
// gives back what was paid (ADR-695).
func TestACreditGivesBackNoMoreThanWasPaid(t *testing.T) {
	down := projectTaxed(t, gst, roundedDown...)
	for _, tt := range []struct {
		name string
		req  CreditRequest
	}{
		{"a paisa more than was paid", amountOf(34611)},
		{"the whole bill less a paisa", amountOf(34652)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := PlanCredit(down, tt.req); !errors.Is(err, ErrCreditOverPaid) {
				t.Errorf("err = %v, want %v", err, ErrCreditOverPaid)
			}
		})
	}
	// More than is left on the bill is still over credit, rounded or not.
	if _, err := PlanCredit(down, amountOf(34654)); !errors.Is(err, ErrOverCredit) {
		t.Errorf("more than the bill: %v, want %v", err, ErrOverCredit)
	}
	// The whole bill, rounded either way or not rounded, is credited, and
	// gives back what was paid.
	for _, tt := range []struct {
		name           string
		bill           []Payload
		req            CreditRequest
		roundOff, back int64
	}{
		{"rounded down, by units", roundedDown, everything, -43, 34610},
		{"rounded down, as an amount", roundedDown, amountOf(34653), -43, 34610},
		{"rounded up", roundedUp, everything, 47, 34700},
		{"not rounded", invoicedBill(), amountOf(42000), 0, 42000},
	} {
		p, err := PlanCredit(projectTaxed(t, gst, tt.bill...), tt.req)
		if err != nil {
			t.Errorf("the whole bill, %s: %v", tt.name, err)
			continue
		}
		if p.RoundOff.Minor != tt.roundOff || p.RoundedTotal() != inr(tt.back) {
			t.Errorf("the whole bill, %s: round-off %d, back %d, want %d and %d", tt.name, p.RoundOff.Minor, p.RoundedTotal().Minor, tt.roundOff, tt.back)
		}
		if (p.RoundOffBooked() == nil) != (tt.roundOff == 0) {
			t.Errorf("the whole bill, %s: the round-off a note carries is %v", tt.name, p.RoundOffBooked())
		}
	}
}

// TestTwoCreditsInARowOnABillRoundedDown: a brownie on the card, then the
// rest. The rest takes the bill to nothing, so it books the round-off back
// (ADR-695) and gives back what is left of what was paid; the bill ends at
// nothing owed with its rounding as it was, and nothing is left to credit.
func TestTwoCreditsInARowOnABillRoundedDown(t *testing.T) {
	first := plan(t, projectTaxed(t, gst, roundedDown...), units(2, 1))
	if !first.RoundOff.IsZero() {
		t.Fatalf("a part credit books a round-off of %d", first.RoundOff.Minor)
	}
	events := append(append([]Payload{}, roundedDown...), note(first, "CN/26-27/000001"), refund(4, 15750))
	s := projectTaxed(t, gst, events...)
	if !s.Totals.BalanceDue.IsZero() {
		t.Fatalf("after the first credit: balance %d", s.Totals.BalanceDue.Minor)
	}
	for name, rest := range map[string]CreditRequest{
		"by units":     {Lines: []CreditItem{{LineID: 2, Qty: 1}, {LineID: 3, Qty: 3}}},
		"as an amount": amountOf(34653 - 15750),
	} {
		second := plan(t, s, rest)
		if second.Total != inr(34653-15750) || second.RoundOff != inr(-43) || second.RoundedTotal() != inr(34610-15750) {
			t.Fatalf("the rest %s: total %d, round-off %d, back %d", name, second.Total.Minor, second.RoundOff.Minor, second.RoundedTotal().Minor)
		}
		after := projectTaxed(t, gst, append(append([]Payload{}, events...), note(second, "CN/26-27/000002"), refund(4, 20010-15750), refund(5, 14600))...)
		if got := after.Totals; !got.BalanceDue.IsZero() || got.Rounding != inr(-43) || got.Credited != inr(34610) || !got.NetPaid.IsZero() || after.Status != StatusClosed {
			t.Errorf("the rest %s, after both: balance %d, rounding %d, credited %d, net paid %d, %s",
				name, got.BalanceDue.Minor, got.Rounding.Minor, got.Credited.Minor, got.NetPaid.Minor, after.Status)
		}
		if after.Credits[1].RoundOff != inr(-43) || after.Credits[0].RoundOff != inr(0) {
			t.Errorf("the rest %s: the notes booked back %d and %d", name, after.Credits[0].RoundOff.Minor, after.Credits[1].RoundOff.Minor)
		}
		// Nothing is left to credit: not a paisa more.
		if _, err := PlanCredit(after, amountOf(1)); !errors.Is(err, ErrOverCredit) {
			t.Errorf("the rest %s, then a paisa: %v, want %v", name, err, ErrOverCredit)
		}
	}
}

// TestACreditAfterAPaymentVoid: the card is voided after the invoice and
// paid again by UPI; a credit after it refunds its total to the UPI, the
// rounding as the cash made it.
func TestACreditAfterAPaymentVoid(t *testing.T) {
	fixed := append(append([]Payload{}, roundedDown...),
		OrderReopened{Reason: "card charged twice", AuthorisedBy: 3},
		PaymentVoided{PaymentID: 4, Reason: "card reversed", AuthorisedBy: 3},
		pay(PaymentUPI, 20010), // seq 10
		closed,
	)
	s := projectTaxed(t, gst, fixed...)
	if s.Totals.Rounding != inr(-43) || !s.Totals.BalanceDue.IsZero() {
		t.Fatalf("after the payment fix: rounding %d, balance %d", s.Totals.Rounding.Minor, s.Totals.BalanceDue.Minor)
	}
	p := plan(t, s, units(2, 1))
	after := projectTaxed(t, gst, append(fixed, note(p, "CN/26-27/000001"), refund(10, 15750))...)
	if got := after.Totals; !got.BalanceDue.IsZero() || got.Rounding != inr(-43) || got.Refunded != inr(15750) || after.Status != StatusClosed {
		t.Errorf("after the credit: balance %d, rounding %d, refunded %d, %s", got.BalanceDue.Minor, got.Rounding.Minor, got.Refunded.Minor, after.Status)
	}
	// The voided card takes nothing back.
	if _, err := Project(stream(append(fixed, note(p, "CN/26-27/000001"), refund(4, 15750))...), gst); !errors.Is(err, ErrPaymentNotCaptured) {
		t.Errorf("a refund to the voided card: %v, want %v", err, ErrPaymentNotCaptured)
	}
}

// TestARefundOfMoreThanTheCreditOnARoundedBill: the rounding standing does
// not let a refund take the round-off back: owed back is the credit, to the
// paisa, on a bill rounded up as on one rounded down.
func TestARefundOfMoreThanTheCreditOnARoundedBill(t *testing.T) {
	for name, bill := range map[string][]Payload{"down": roundedDown, "up": roundedUp} {
		p := plan(t, projectTaxed(t, gst, bill...), units(2, 1))
		if _, err := Project(stream(append(append([]Payload{}, bill...), note(p, "CN/26-27/000001"), refund(4, 15751))...), gst); !errors.Is(err, ErrOverRefund) {
			t.Errorf("rounded %s, a paisa over the credit: %v, want %v", name, err, ErrOverRefund)
		}
	}
}

// TestACreditedRoundedBillResumes: the rounding a credit found is carried
// by a snapshot, so a projection resumed after it agrees with a full fold.
func TestACreditedRoundedBillResumes(t *testing.T) {
	p := plan(t, projectTaxed(t, gst, roundedDown...), units(2, 1))
	events := stream(append(append([]Payload{}, roundedDown...), note(p, "CN/26-27/000001"), refund(4, 15750))...)
	want, err := Project(events, gst)
	if err != nil {
		t.Fatal(err)
	}
	for k := 1; k <= len(events); k++ {
		head, err := Project(events[:k], gst)
		if err != nil {
			t.Fatalf("Project(events[:%d]): %v", k, err)
		}
		got, err := Resume(roundTrip(t, head), events[k:], gst)
		if err != nil {
			t.Fatalf("Resume at %d: %v", k, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("resumed at %d:\n got %+v\nwant %+v", k, got.Totals, want.Totals)
		}
	}
}

func payloads(refunds []RefundIssued) []Payload {
	out := make([]Payload, len(refunds))
	for i, r := range refunds {
		out[i] = r
	}
	return out
}

// beforeTask2a is a credit note as issued before ADR-544: no BillRounding,
// and so no round-off booked back (ADR-695).
func beforeTask2a(p CreditPlan, no string) CreditNoteIssued {
	n := note(p, no)
	n.BillRounding, n.RoundOff = nil, nil
	return n
}

// TestAStoredStreamProjectsAsItDid: a credit note issued before ADR-544
// leaves its bill on the old rule, so every stream stored by an earlier
// build still projects, figures and all. An order that no longer projects
// cannot be read at all, which is worse than the fault mended.
func TestAStoredStreamProjectsAsItDid(t *testing.T) {
	// A bill rounded up by 47, credited in full: the old rule left 47 owed
	// back, and a bare refund of it was taken.
	full := plan(t, projectTaxed(t, gst, roundedUp...), everything)
	up := append(append([]Payload{}, roundedUp...), beforeTask2a(full, "CN/26-27/000001"), refund(4, 20000), refund(5, 14653))
	s := projectTaxed(t, gst, up...)
	if s.RoundingStands || s.Totals.BalanceDue != inr(-47) {
		t.Fatalf("the old rule: stands %v, balance %d, want -47", s.RoundingStands, s.Totals.BalanceDue.Minor)
	}
	if s = projectTaxed(t, gst, append(up, refund(5, 47))...); !s.Totals.BalanceDue.IsZero() {
		t.Errorf("the round-up refunded on its own: balance %d", s.Totals.BalanceDue.Minor)
	}

	// Paid by card and UPI, an idli credited back to the card, then the UPI
	// voided and taken again in cash at the step: the old rule rounded it.
	o := opened()
	o.CashRoundingStep = 100
	paid := []Payload{o, dish("Chocolate brownie", 2, 15000), dish("Idli", 3, 1001), pay(PaymentCard, 20000), pay(PaymentUPI, 14653), invoiceNo("NF/26-27/000001"), closed}
	idli := plan(t, projectTaxed(t, gst, paid...), units(3, 1))
	retaken := append(append([]Payload{}, paid...), beforeTask2a(idli, "CN/26-27/000001"), refund(4, 1051),
		OrderReopened{Reason: "UPI failed", AuthorisedBy: 3}, PaymentVoided{PaymentID: 5, Reason: "UPI reversed", AuthorisedBy: 3},
		pay(PaymentCash, 14700), closed)
	if s = projectTaxed(t, gst, retaken...); s.Status != StatusClosed || s.Totals.Rounding != inr(47) {
		t.Errorf("cash taken again after an old credit: %s, rounding %d", s.Status, s.Totals.Rounding.Minor)
	}
}

// TestAfterACreditCashPaysToThePaisa: under the new rule a payment voided
// and taken again after a credit is paid to the paisa, cash too: no
// document could carry a new round-off (ADR-544, Cost).
func TestAfterACreditCashPaysToThePaisa(t *testing.T) {
	o := opened()
	o.CashRoundingStep = 100
	paid := []Payload{o, dish("Chocolate brownie", 2, 15000), dish("Idli", 3, 1001), pay(PaymentCard, 20000), pay(PaymentUPI, 14653), invoiceNo("NF/26-27/000001"), closed}
	idli := plan(t, projectTaxed(t, gst, paid...), units(3, 1))
	voided := append(append([]Payload{}, paid...), note(idli, "CN/26-27/000001"), refund(4, 1051),
		OrderReopened{Reason: "UPI failed", AuthorisedBy: 3}, PaymentVoided{PaymentID: 5, Reason: "UPI reversed", AuthorisedBy: 3})
	s := projectTaxed(t, gst, voided...)
	if s.Totals.BalanceDue != inr(14653) || s.Totals.CashDue != inr(14653) {
		t.Fatalf("after the void: balance %d, cash due %d, want 14653 both", s.Totals.BalanceDue.Minor, s.Totals.CashDue.Minor)
	}
	if s = projectTaxed(t, gst, append(voided, pay(PaymentCash, 14653), closed)...); s.Status != StatusClosed || !s.Totals.Rounding.IsZero() {
		t.Errorf("cash to the paisa: %s, rounding %d", s.Status, s.Totals.Rounding.Minor)
	}
}

// TestACreditNoteMadeAgainstAnotherRounding is refused: the rounding a
// note carries is the bill's, or the note was planned on another bill.
func TestACreditNoteMadeAgainstAnotherRounding(t *testing.T) {
	n := note(plan(t, projectTaxed(t, gst, roundedDown...), units(3, 1)), "CN/26-27/000001")
	wrong := inr(-42)
	n.BillRounding = &wrong
	if _, err := Project(stream(append(append([]Payload{}, roundedDown...), n)...), gst); !errors.Is(err, ErrInvalidPayload) {
		t.Errorf("a note made against -42 on a bill rounded by -43: %v, want %v", err, ErrInvalidPayload)
	}
}

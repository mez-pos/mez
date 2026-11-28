package order

import (
	"errors"
	"reflect"
	"testing"

	"github.com/mez-pos/mez/internal/domain/money"
)

// The round-off booked back on the credit note that takes a rounded bill to
// nothing (Phase 20 Task 2b, ADR-695). The bills are roundedDown and
// roundedUp (credit_rounded_test.go): 346.53, paid 346.10 (card 200.10,
// cash 146.00) or 347.00 (card 200.00, cash 147.00).

// TestWhatWasPaidThenTheRest is a bill a cashier gave back by amount, the
// way the till asked before this task: what was paid goes back, and 43
// paise of the bill stay to credit with no payment holding them. The rest
// books them and the round-off back together, and gives back nothing.
func TestWhatWasPaidThenTheRest(t *testing.T) {
	paid := plan(t, projectTaxed(t, gst, roundedDown...), amountOf(34610))
	events := append(append([]Payload{}, roundedDown...), note(paid, "CN/26-27/000001"), refund(4, 20010), refund(5, 14600))
	s := projectTaxed(t, gst, events...)
	if !s.Totals.BalanceDue.IsZero() || s.Totals.Credited != inr(34610) {
		t.Fatalf("after what was paid: balance %d, credited %d", s.Totals.BalanceDue.Minor, s.Totals.Credited.Minor)
	}
	rest := plan(t, s, amountOf(43))
	if rest.RoundOff != inr(-43) || !rest.RoundedTotal().IsZero() {
		t.Fatalf("the rest: round-off %d, back %d, want -43 and nothing", rest.RoundOff.Minor, rest.RoundedTotal().Minor)
	}
	after := projectTaxed(t, gst, append(events, note(rest, "CN/26-27/000002"))...)
	if got := after.Totals; !got.BalanceDue.IsZero() || got.Credited != inr(34610) || got.Rounding != inr(-43) || after.Status != StatusClosed {
		t.Errorf("after the rest: balance %d, credited %d, rounding %d, %s", got.BalanceDue.Minor, got.Credited.Minor, got.Rounding.Minor, after.Status)
	}
	for _, l := range after.Lines {
		if c := after.CreditedFor(l.ID); c.Amount != l.Due {
			t.Errorf("line %d credited %d of %d", l.ID, c.Amount.Minor, l.Due.Minor)
		}
	}
}

// TestTheWholeOfABillAfterAPaymentVoid: the card voided after the invoice
// and taken again by UPI, then the whole bill back. The rounding the cash
// made stands and is booked back; the UPI and the cash take back what each
// holds.
func TestTheWholeOfABillAfterAPaymentVoid(t *testing.T) {
	fixed := append(append([]Payload{}, roundedDown...),
		OrderReopened{Reason: "card charged twice", AuthorisedBy: 3},
		PaymentVoided{PaymentID: 4, Reason: "card reversed", AuthorisedBy: 3},
		pay(PaymentUPI, 20010), // seq 10
		closed,
	)
	p := plan(t, projectTaxed(t, gst, fixed...), everything)
	if p.RoundOff != inr(-43) {
		t.Fatalf("round-off %d, want -43", p.RoundOff.Minor)
	}
	after := projectTaxed(t, gst, append(fixed, note(p, "CN/26-27/000001"), refund(10, 20010), refund(5, 14600))...)
	if got := after.Totals; !got.BalanceDue.IsZero() || !got.NetPaid.IsZero() || after.Status != StatusClosed {
		t.Errorf("after the credit: balance %d, net paid %d, %s", got.BalanceDue.Minor, got.NetPaid.Minor, after.Status)
	}
}

// TestARoundOffIsBookedBackOnlyAsTheBillWasRounded: the projection holds a
// note's round-off to the bill. Only the note that takes the bill to
// nothing books one, it is the bill's rounding to the paisa, and the note
// says the rounding it found; anything else was planned on another bill,
// or by hand.
func TestARoundOffIsBookedBackOnlyAsTheBillWasRounded(t *testing.T) {
	down := projectTaxed(t, gst, roundedDown...)
	whole := note(plan(t, down, everything), "CN/26-27/000001")
	part := note(plan(t, down, units(3, 1)), "CN/26-27/000001")
	at := func(minor int64) *money.Amount { a := inr(minor); return &a }
	usd := money.Amount{Minor: -43, Currency: "USD"}
	for _, tt := range []struct {
		name string
		edit func(n *CreditNoteIssued)
		on   CreditNoteIssued
		want error
	}{
		{"on a part credit", func(n *CreditNoteIssued) { n.RoundOff = at(-43) }, part, ErrInvalidPayload},
		{"not the bill's", func(n *CreditNoteIssued) { n.RoundOff = at(-42) }, whole, ErrInvalidPayload},
		{"the other way", func(n *CreditNoteIssued) { n.RoundOff = at(43) }, whole, ErrInvalidPayload},
		{"of nothing", func(n *CreditNoteIssued) { n.RoundOff = at(0) }, whole, ErrInvalidPayload},
		{"with no rounding said", func(n *CreditNoteIssued) { n.BillRounding = nil }, whole, ErrInvalidPayload},
		{"in another currency", func(n *CreditNoteIssued) { n.RoundOff = &usd }, whole, money.ErrCurrencyMismatch},
	} {
		t.Run(tt.name, func(t *testing.T) {
			n := tt.on
			tt.edit(&n)
			if _, err := Project(stream(append(append([]Payload{}, roundedDown...), n)...), gst); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
	// On a bill not rounded there is no round-off to book back.
	plain := projectTaxed(t, gst, invoicedBill()...)
	n := note(plan(t, plain, amountOf(42000)), "CN/26-27/000001")
	n.RoundOff = at(-43)
	if _, err := Project(stream(append(invoicedBill(), n)...), gst); !errors.Is(err, ErrInvalidPayload) {
		t.Errorf("a round-off on a bill not rounded: %v, want %v", err, ErrInvalidPayload)
	}
}

// TestANoteGivesBackNothingLess: a note never gives back less than nothing.
// A bill rounded down by 43 whose first note credited 34620 by hand, ten
// paise past what was paid (the planner refuses it; a note made some other
// way may not), leaves 33 to credit: with its round-off booked back the
// rest would give back -10. The planner refuses it as past what was paid,
// and the projection refuses such a note.
func TestANoteGivesBackNothingLess(t *testing.T) {
	down := projectTaxed(t, gst, roundedDown...)
	lines, err := creditAmount(down, inr(34620))
	if err != nil {
		t.Fatal(err)
	}
	past := summarise(down, lines)
	past.Rounding = down.Totals.Rounding
	events := append(append([]Payload{}, roundedDown...), note(past, "CN/26-27/000001"), refund(4, 20010), refund(5, 14600))
	s := projectTaxed(t, gst, events...)
	if _, err := PlanCredit(s, amountOf(33)); !errors.Is(err, ErrCreditOverPaid) {
		t.Errorf("the rest, -10 back: %v, want %v", err, ErrCreditOverPaid)
	}
	restLines, err := creditAmount(s, inr(33))
	if err != nil {
		t.Fatal(err)
	}
	rest := summarise(s, restLines)
	rest.Rounding, rest.RoundOff = s.Totals.Rounding, inr(-43)
	if _, err := Project(stream(append(events, note(rest, "CN/26-27/000002"))...), gst); !errors.Is(err, ErrInvalidPayload) {
		t.Errorf("a note giving back -10: %v, want %v", err, ErrInvalidPayload)
	}
}

// TestANoteThatBookedNoRoundOffStands: the whole of a bill rounded up,
// credited by a note from before this task (ADR-544's rule, the round-off
// kept by the venue), still projects as it did: its total back, nothing
// owed. A stored stream must never stop projecting.
func TestANoteThatBookedNoRoundOffStands(t *testing.T) {
	full := plan(t, projectTaxed(t, gst, roundedUp...), everything)
	old := note(full, "CN/26-27/000001")
	old.RoundOff = nil
	after := projectTaxed(t, gst, append(append([]Payload{}, roundedUp...), old, refund(4, 20000), refund(5, 14653))...)
	if got := after.Totals; !got.BalanceDue.IsZero() || got.Credited != inr(34653) || got.Rounding != inr(47) || after.Credits[0].RoundOff != inr(0) {
		t.Errorf("the old note: balance %d, credited %d, rounding %d, booked back %d",
			got.BalanceDue.Minor, got.Credited.Minor, got.Rounding.Minor, after.Credits[0].RoundOff.Minor)
	}
}

// TestARoundOffBookedBackResumes: a snapshot taken at any point carries
// the round-off a note booked back, so a resume agrees with a full fold.
func TestARoundOffBookedBackResumes(t *testing.T) {
	first := plan(t, projectTaxed(t, gst, roundedDown...), units(2, 1))
	head := append(append([]Payload{}, roundedDown...), note(first, "CN/26-27/000001"), refund(4, 15750))
	rest := plan(t, projectTaxed(t, gst, head...), CreditRequest{Lines: []CreditItem{{LineID: 2, Qty: 1}, {LineID: 3, Qty: 3}}})
	events := stream(append(head, note(rest, "CN/26-27/000002"), refund(4, 4260), refund(5, 14600))...)
	want, err := Project(events, gst)
	if err != nil {
		t.Fatal(err)
	}
	if want.Credits[1].RoundOff != inr(-43) || !want.Totals.BalanceDue.IsZero() {
		t.Fatalf("the fold: booked back %d, balance %d", want.Credits[1].RoundOff.Minor, want.Totals.BalanceDue.Minor)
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

// TestARefundOfLessThanWhatTheWholeGivesBack: the note that books the
// round-off back owes the guest all they paid, so refunds of its Total
// alone, on a bill rounded up, leave the round-up owed.
func TestARefundOfLessThanWhatTheWholeGivesBack(t *testing.T) {
	p := plan(t, projectTaxed(t, gst, roundedUp...), everything)
	after := projectTaxed(t, gst, append(append([]Payload{}, roundedUp...), note(p, "CN/26-27/000001"), refund(4, 20000), refund(5, 14653))...)
	if after.Totals.BalanceDue != inr(-47) {
		t.Errorf("refunded the Total only: balance %d, want -47", after.Totals.BalanceDue.Minor)
	}
	if _, err := Project(stream(append(append([]Payload{}, roundedUp...), note(p, "CN/26-27/000001"), refund(4, 20000), refund(5, 14701))...), gst); !errors.Is(err, ErrOverRefund) {
		t.Errorf("a paisa over all that was paid: %v, want %v", err, ErrOverRefund)
	}
}

package zreport

import (
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// Tips are tallied by who took the payment (the staff report's Tips column,
// D17). A payment voided takes its tip back from whoever took it.
//
//	Bill 1  Kabir (5) takes 126.00 cash with a 20.00 tip
//	Bill 2  Kabir (5) takes 126.00 card with a 10.00 tip
//	Bill 3  Meera (3) takes 126.00 cash with a 15.00 tip, voided: wrong bill;
//	        then 126.00 UPI with a 5.00 tip
//	Bill 4  Meera (3) takes 126.00 cash with no tip
func tippedDay(t *testing.T) Input {
	t.Helper()
	paid := func(no string, tenders ...func(b *bill)) []shift.StampedEvent {
		b := newBill(t, 1, order.ChannelCounter, 3)
		b.line(2, "Espresso", 1, 12000, gst5)
		for _, tender := range tenders {
			tender(b)
		}
		b.invoice(no)
		return b.events
	}
	take := func(by int64, method order.PaymentMethod, tip int64) func(b *bill) {
		return func(b *bill) {
			b.as(by, order.PaymentTendered{Method: method, Amount: inr(12600), Tip: inr(tip), TenderedBy: by})
		}
	}
	voided := func(by int64, tip int64) func(b *bill) {
		return func(b *bill) {
			id := b.as(by, order.PaymentTendered{Method: order.PaymentCash, Amount: inr(12600), Tip: inr(tip), TenderedBy: by})
			b.as(2, order.PaymentVoided{PaymentID: id, Reason: "wrong bill", AuthorisedBy: 2})
		}
	}
	return Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Categories: menu, Orders: [][]shift.StampedEvent{
		paid("INV/26-27/000001", take(5, order.PaymentCash, 2000)),
		paid("INV/26-27/000002", take(5, order.PaymentCard, 1000)),
		paid("INV/26-27/000003", voided(3, 1500), take(3, order.PaymentUPI, 500)),
		paid("INV/26-27/000004", take(3, order.PaymentCash, 0)),
	}}
}

func TestTipsByWhoTookThePayment(t *testing.T) {
	r, err := build(t, tippedDay(t))
	if err != nil {
		t.Fatal(err)
	}
	if r.Tips != inr(3500) {
		t.Fatalf("tips = %s, want 35.00", r.Tips)
	}
	// The most first; a payment with no tip is not counted.
	want := []StaffTally{
		{StaffID: 5, Tally: Tally{Count: 2, Amount: inr(3000)}},
		{StaffID: 3, Tally: Tally{Count: 1, Amount: inr(500)}},
	}
	if !equalSlices(r.TipsBy, want) {
		t.Errorf("tips by = %+v\n   want %+v", r.TipsBy, want)
	}
	sum := int64(0)
	for _, s := range r.TipsBy {
		sum += s.Amount.Minor
	}
	if sum != r.Tips.Minor {
		t.Errorf("tips by person come to %d, the tips to %s", sum, r.Tips)
	}
}

func TestSomeoneWhoseOnlyTipWasVoidedIsNotListed(t *testing.T) {
	b := newBill(t, 1, order.ChannelCounter, 3)
	b.line(2, "Espresso", 1, 12000, gst5)
	id := b.as(3, order.PaymentTendered{Method: order.PaymentCash, Amount: inr(12600), Tip: inr(1500), TenderedBy: 3})
	b.as(2, order.PaymentVoided{PaymentID: id, Reason: "wrong bill", AuthorisedBy: 2})
	b.as(5, order.PaymentTendered{Method: order.PaymentCash, Amount: inr(12600), Tip: inr(0), TenderedBy: 5})
	b.invoice("INV/26-27/000001")
	r, err := build(t, Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Categories: menu, Orders: [][]shift.StampedEvent{b.events}})
	if err != nil {
		t.Fatal(err)
	}
	if r.TipsBy == nil || len(r.TipsBy) != 0 {
		t.Errorf("tips by = %+v, want an empty list", r.TipsBy)
	}
}

// A report counts the events of its own shift. A tipped payment taken in one
// shift and voided in the next takes the tip back in the next: that shift's
// tips, and that person's, go below zero, as its payments do. The two shifts
// together come to nothing.
func TestATipVoidedInALaterShiftIsTakenBackThere(t *testing.T) {
	b := newBill(t, 1, order.ChannelCounter, 3)
	b.line(2, "Espresso", 1, 12000, gst5)
	id := b.as(3, order.PaymentTendered{Method: order.PaymentCash, Amount: inr(12600), Tip: inr(1500), TenderedBy: 3})
	b.in(2).as(2, order.PaymentVoided{PaymentID: id, Reason: "wrong bill", AuthorisedBy: 2})
	in := func(shiftID int64) Input {
		return Input{ShiftID: shiftID, Currency: "INR", Taxes: gstCafe, Categories: menu, Orders: [][]shift.StampedEvent{b.events}}
	}

	first, err := build(t, in(1))
	if err != nil {
		t.Fatal(err)
	}
	if want := []StaffTally{{StaffID: 3, Tally: Tally{Count: 1, Amount: inr(1500)}}}; !equalSlices(first.TipsBy, want) || first.Tips != inr(1500) {
		t.Errorf("the first shift: tips %s by %+v, want 15.00 by %+v", first.Tips, first.TipsBy, want)
	}
	second, err := build(t, in(2))
	if err != nil {
		t.Fatal(err)
	}
	if want := []StaffTally{{StaffID: 3, Tally: Tally{Count: -1, Amount: inr(-1500)}}}; !equalSlices(second.TipsBy, want) || second.Tips != inr(-1500) {
		t.Errorf("the second shift: tips %s by %+v, want -15.00 by %+v", second.Tips, second.TipsBy, want)
	}
}

// The tips a manager let through over the venue's ceiling are counted apart,
// so the close of day shows how many needed one (ADR-261). A payment voided
// takes its approved tip back with it.
//
//	Bill 1  card 126.00 with a 90.00 tip, approved by 2
//	Bill 2  cash 126.00 with a 70.00 tip, approved by 2, voided; then
//	        cash 126.00 with a 10.00 tip, needing nobody
//	Bill 3  UPI 126.00 with a 5.00 tip, needing nobody
func TestTipsThatNeededAManagerAreCountedApart(t *testing.T) {
	paid := func(no string, steps func(b *bill)) []shift.StampedEvent {
		b := newBill(t, 1, order.ChannelCounter, 3)
		b.line(2, "Espresso", 1, 12000, gst5)
		steps(b)
		b.invoice(no)
		return b.events
	}
	approved := func(method order.PaymentMethod, tip int64) order.PaymentTendered {
		return order.PaymentTendered{Method: method, Amount: inr(12600), Tip: inr(tip), TenderedBy: 3, AuthorisedBy: 2}
	}
	r, err := build(t, Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Categories: menu, Orders: [][]shift.StampedEvent{
		paid("INV/26-27/000001", func(b *bill) { b.as(3, approved(order.PaymentCard, 9000)) }),
		paid("INV/26-27/000002", func(b *bill) {
			id := b.as(3, approved(order.PaymentCash, 7000))
			b.as(2, order.PaymentVoided{PaymentID: id, Reason: "wrong bill", AuthorisedBy: 2})
			b.as(3, order.PaymentTendered{Method: order.PaymentCash, Amount: inr(12600), Tip: inr(1000), TenderedBy: 3})
		}),
		paid("INV/26-27/000003", func(b *bill) {
			b.as(3, order.PaymentTendered{Method: order.PaymentUPI, Amount: inr(12600), Tip: inr(500), TenderedBy: 3})
		}),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Tips != inr(10500) {
		t.Errorf("tips = %s, want 105.00", r.Tips)
	}
	if want := (Tally{Count: 1, Amount: inr(9000)}); r.TipsApproved != want {
		t.Errorf("tips approved = %+v, want %+v", r.TipsApproved, want)
	}

	// A day with none still says so, in the venue's currency.
	none, err := build(t, tippedDay(t))
	if err != nil {
		t.Fatal(err)
	}
	if want := (Tally{Amount: inr(0)}); none.TipsApproved != want {
		t.Errorf("tips approved on a day with none = %+v", none.TipsApproved)
	}
}

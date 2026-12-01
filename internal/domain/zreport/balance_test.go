package zreport

import (
	"encoding/json"
	"testing"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// The balance says where its difference came from (EC-6, ADR-549): the
// cash rounding on the bills invoiced, the money taken on bills still open,
// the money taken before on the bills invoiced now, and what is left. On
// Monday the audit's paper said "Paid for other shifts 999.70": a 1,000.00
// deposit on an open table less 30 paise of rounding, neither named.

// omelette opens a bill rounding cash to the rupee, half up, in shiftID,
// and rings one 130.00 dish at 5%: 136.50, which cash pays as 137.00.
func omelette(t *testing.T, shiftID int64) *bill {
	t.Helper()
	b := &bill{t: t, shift: shiftID}
	b.as(3, order.OrderOpened{Channel: order.ChannelCounter, Currency: "INR", OpenedBy: 3,
		CashRoundingStep: 100, CashRoundingRule: money.HalfUp})
	b.line(1, "Masala omelette", 1, 13000, gst5)
	return b
}

func (b *bill) pay(method order.PaymentMethod, minor int64) int64 {
	return b.add(order.PaymentTendered{Method: method, Amount: inr(minor), Tip: inr(0), TenderedBy: 3})
}

// cashDue is what cash asks for the bill now.
func (b *bill) cashDue() int64 {
	b.t.Helper()
	return b.state().Totals.CashDue.Minor
}

// shiftReport builds shift id's report from the bills.
func shiftReport(t *testing.T, id int64, bills ...*bill) Report {
	t.Helper()
	var orders [][]shift.StampedEvent
	for _, b := range bills {
		orders = append(orders, b.events)
	}
	r, err := build(t, Input{ShiftID: id, Currency: "INR", Taxes: gstCafe, Orders: orders, Categories: menu})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestCashRoundingIsItsOwnPart(t *testing.T) {
	b := omelette(t, 2)
	if due := b.cashDue(); due != 13700 {
		t.Fatalf("cash due = %d, want 137.00", due)
	}
	b.pay(order.PaymentCash, 13700)
	b.invoice("INV/26-27/000001")

	r := shiftReport(t, 2, b)
	checkBalance(t, r.Balance, Balance{Payments: inr(13700), Sales: inr(13650), Difference: inr(50)}, parts(50, 0, 0, 0))
}

// TestADepositIsOpenOnOneDayAndEarlierOnTheNext: taken on Monday on a bill
// still open, it is Monday's money taken on an open bill and Tuesday's
// money taken earlier, when Tuesday invoices the bill with the rest in cash.
func TestADepositIsOpenOnOneDayAndEarlierOnTheNext(t *testing.T) {
	b := omelette(t, 1)
	b.pay(order.PaymentCard, 10000) // Monday's deposit
	b.in(2)
	if due := b.cashDue(); due != 3700 {
		t.Fatalf("cash due on Tuesday = %d, want 37.00 for 36.50", due)
	}
	b.pay(order.PaymentCash, 3700)
	b.invoice("INV/26-27/000002")

	monday := shiftReport(t, 1, b)
	checkBalance(t, monday.Balance, Balance{Payments: inr(10000), Sales: inr(0), Difference: inr(10000)}, parts(0, 10000, 0, 0))
	tuesday := shiftReport(t, 2, b)
	checkBalance(t, tuesday.Balance, Balance{Payments: inr(3700), Sales: inr(13650), Difference: inr(-9950)}, parts(50, 0, 10000, 0))

	// Built together, as a range report builds its days, the same.
	both, err := buildEach(t, Input{Currency: "INR", Taxes: gstCafe, Orders: [][]shift.StampedEvent{b.events}, Categories: menu},
		[]string{"mon", "tue"}, func(se shift.StampedEvent) []string {
			return []string{map[int64]string{1: "mon", 2: "tue"}[se.ShiftID]}
		})
	if err != nil {
		t.Fatal(err)
	}
	checkBalance(t, both["mon"].Balance, monday.Balance, *monday.Balance.Parts)
	checkBalance(t, both["tue"].Balance, tuesday.Balance, *tuesday.Balance.Parts)
}

// TestAShareOfASplitBillStillOpen: a guest's share paid, the rest not yet.
func TestAShareOfASplitBillStillOpen(t *testing.T) {
	b := omelette(t, 2)
	b.pay(order.PaymentUPI, 6825)
	r := shiftReport(t, 2, b)
	checkBalance(t, r.Balance, Balance{Payments: inr(6825), Sales: inr(0), Difference: inr(6825)}, parts(0, 6825, 0, 0))
}

// TestWhatIsLeftIsOther: a bill invoiced yesterday whose payment is voided
// today and not taken again (TILL-51) is neither rounding nor an open bill
// nor money taken earlier: it is Other, and the parts still make the
// difference.
func TestWhatIsLeftIsOther(t *testing.T) {
	b := omelette(t, 1)
	card := b.pay(order.PaymentCard, 13650)
	b.invoice("INV/26-27/000003")
	b.in(2)
	b.add(order.PaymentVoided{PaymentID: card, Reason: "wrong card", AuthorisedBy: 2})

	today := omelette(t, 2)
	today.pay(order.PaymentCash, 13700)
	today.invoice("INV/26-27/000004")

	r := shiftReport(t, 2, b, today)
	checkBalance(t, r.Balance, Balance{Payments: inr(13700 - 13650), Sales: inr(13650), Difference: inr(50 - 13650)}, parts(50, 0, 0, -13650))
}

// TestAReportIssuedBeforeThePartsHasNone: a stored report from before the
// parts decodes with none, and says only its difference.
func TestAReportIssuedBeforeThePartsHasNone(t *testing.T) {
	var old Balance
	if err := json.Unmarshal([]byte(`{"payments":{"minor":100,"currency":"INR"},"sales":{"minor":0,"currency":"INR"},"difference":{"minor":100,"currency":"INR"}}`), &old); err != nil {
		t.Fatal(err)
	}
	if old.Parts != nil || old.Difference != inr(100) {
		t.Errorf("an old balance = %+v", old)
	}
}

// TestADepositAndItsInvoiceInOneShift: money taken in the shift before it
// invoiced the bill is not money taken earlier.
func TestADepositAndItsInvoiceInOneShift(t *testing.T) {
	b := omelette(t, 2)
	b.pay(order.PaymentCard, 10000)
	b.pay(order.PaymentCash, b.cashDue())
	b.invoice("INV/26-27/000005")
	r := shiftReport(t, 2, b)
	checkBalance(t, r.Balance, Balance{Payments: inr(13700), Sales: inr(13650), Difference: inr(50)}, parts(50, 0, 0, 0))
}

// TestACreditNoteWithItsRefundAndWithout: refunded in the shift, a credit
// note leaves nothing over; not refunded, it is Other, the venue owing it.
func TestACreditNoteWithItsRefundAndWithout(t *testing.T) {
	sold := func(refund bool) *bill {
		b := omelette(t, 2)
		card := b.pay(order.PaymentCard, 13650)
		b.invoice("INV/26-27/000006")
		cn := b.credit(2, 1)
		if refund {
			b.as(2, order.RefundIssued{Amount: cn.Total, AgainstPaymentID: card, Reason: "cold"})
		}
		return b
	}
	refunded := shiftReport(t, 2, sold(true))
	checkBalance(t, refunded.Balance, Balance{Payments: inr(0), Sales: inr(0), Difference: inr(0)}, parts(0, 0, 0, 0))
	owed := shiftReport(t, 2, sold(false))
	checkBalance(t, owed.Balance, Balance{Payments: inr(13650), Sales: inr(0), Difference: inr(13650)}, parts(0, 0, 0, 13650))
}

// TestAPaymentVoidedAfterItsInvoiceKeepsItsRoundOff: the rounding is the
// invoice's round-off as printed (ADR-550), and the bill now owed is Other.
func TestAPaymentVoidedAfterItsInvoiceKeepsItsRoundOff(t *testing.T) {
	b := omelette(t, 2)
	cash := b.pay(order.PaymentCash, 13700)
	b.invoice("INV/26-27/000007")
	b.add(order.PaymentVoided{PaymentID: cash, Reason: "counted wrong", AuthorisedBy: 2})
	r := shiftReport(t, 2, b)
	checkBalance(t, r.Balance, Balance{Payments: inr(0), Sales: inr(13650), Difference: inr(-13650)}, parts(50, 0, 0, -13700))
}

// TestARoundOffOnAPaymentTakenAgainIsRounding (Phase 20 Task 65b, RC-5):
// the omelette paid by card (136.50) and invoiced, its card voided as the
// wrong method and 137.00 taken in cash. The 0.50 cash added is the
// rounding of the payment taken again, as its copy prints it (ADR-717), not
// Other: in the shift of the invoice, and in a shift after it. Paid in cash
// and taken again by card to the paisa, the invoice's 0.50 is given up, in
// the shift that took the card.
func TestARoundOffOnAPaymentTakenAgainIsRounding(t *testing.T) {
	sameDay := omelette(t, 2)
	card := sameDay.pay(order.PaymentCard, 13650)
	sameDay.invoice("INV/26-27/000010")
	sameDay.add(order.PaymentVoided{PaymentID: card, Reason: "wrong method", AuthorisedBy: 2})
	sameDay.pay(order.PaymentCash, sameDay.cashDue())
	r := shiftReport(t, 2, sameDay)
	checkBalance(t, r.Balance, Balance{Payments: inr(13700), Sales: inr(13650), Difference: inr(50)}, parts(50, 0, 0, 0))

	nextDay := omelette(t, 1)
	card = nextDay.pay(order.PaymentCard, 13650)
	nextDay.invoice("INV/26-27/000011")
	nextDay.in(2)
	nextDay.add(order.PaymentVoided{PaymentID: card, Reason: "wrong method", AuthorisedBy: 2})
	nextDay.pay(order.PaymentCash, nextDay.cashDue())
	r = shiftReport(t, 2, nextDay)
	checkBalance(t, r.Balance, Balance{Payments: inr(50), Sales: inr(0), Difference: inr(50)}, parts(50, 0, 0, 0))

	byCard := omelette(t, 1)
	cash := byCard.pay(order.PaymentCash, 13700)
	byCard.invoice("INV/26-27/000012")
	byCard.in(2)
	byCard.add(order.PaymentVoided{PaymentID: cash, Reason: "wrong method", AuthorisedBy: 2})
	byCard.in(3)
	byCard.pay(order.PaymentCard, 13650)
	voidDay, cardDay := shiftReport(t, 2, byCard), shiftReport(t, 3, byCard)
	checkBalance(t, voidDay.Balance, Balance{Payments: inr(-13700), Sales: inr(0), Difference: inr(-13700)}, parts(0, 0, 0, -13700))
	checkBalance(t, cardDay.Balance, Balance{Payments: inr(13650), Sales: inr(0), Difference: inr(13650)}, parts(-50, 0, 0, 13700))
}

// TestAnEarlierPaymentVoidedIsOther: yesterday's card voided today did not
// pay the bill; the bill paid in cash today took nothing earlier.
func TestAnEarlierPaymentVoidedIsOther(t *testing.T) {
	b := omelette(t, 1)
	card := b.pay(order.PaymentCard, 10000)
	b.in(2)
	b.add(order.PaymentVoided{PaymentID: card, Reason: "wrong card", AuthorisedBy: 2})
	b.pay(order.PaymentCash, b.cashDue())
	b.invoice("INV/26-27/000008")
	r := shiftReport(t, 2, b)
	checkBalance(t, r.Balance, Balance{Payments: inr(13700 - 10000), Sales: inr(13650), Difference: inr(-9950)}, parts(50, 0, 0, -10000))
}

// TestTheWholeOfARoundedBillCreditedLeavesNoRounding: the omelette paid in
// rounded cash (137.00 for 136.50) and credited whole, its round-off booked
// back on the note and all that was paid given back (ADR-695). In the shift
// of its invoice the rounding is undone with it and nothing is left over;
// credited the next day, that day's payments fall short of its credit by
// the round-off given back, and the rounding says so, not Other.
func TestTheWholeOfARoundedBillCreditedLeavesNoRounding(t *testing.T) {
	sameDay := omelette(t, 2)
	cash := sameDay.pay(order.PaymentCash, 13700)
	sameDay.invoice("INV/26-27/000008")
	cn := sameDay.credit(2, 1)
	if cn.RoundOff == nil || cn.RoundOff.Minor != 50 || cn.RoundedTotal() != inr(13700) {
		t.Fatalf("the note books back %v, gives back %d", cn.RoundOff, cn.RoundedTotal().Minor)
	}
	sameDay.as(2, order.RefundIssued{Amount: cn.RoundedTotal(), AgainstPaymentID: cash, Reason: "cold"})
	r := shiftReport(t, 2, sameDay)
	checkBalance(t, r.Balance, Balance{Payments: inr(0), Sales: inr(0), Difference: inr(0)}, parts(0, 0, 0, 0))

	nextDay := omelette(t, 2)
	cash = nextDay.pay(order.PaymentCash, 13700)
	nextDay.invoice("INV/26-27/000009")
	nextDay.shift = 3
	cn = nextDay.credit(2, 1)
	nextDay.as(2, order.RefundIssued{Amount: cn.RoundedTotal(), AgainstPaymentID: cash, Reason: "cold"})
	r = shiftReport(t, 3, nextDay)
	checkBalance(t, r.Balance, Balance{Payments: inr(-13700), Sales: inr(-13650), Difference: inr(-50)}, parts(-50, 0, 0, 0))
}

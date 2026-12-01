package export

import (
	"maps"
	"slices"
	"testing"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// The ledger entries file books money that moved apart from its invoice
// (Phase 20 Task 65b, RC-5): a voucher for each move row of the day's
// sales, so its payment ledgers come to the Z-report's payments by method
// and Round off to its cash rounding (addsUp holds every shift of
// moves_test.go's to both), and what a bill held or owed between its
// invoice and its money is in Customer advances or Customer credit until
// it is settled.

// omelette opens bill number n rounding cash to the rupee, half up, with
// one 130.00 dish at 5%: 136.50, which cash pays as 137.00.
func omelette(t *testing.T, n int64) *bill {
	b := &bill{t: t, taxes: gstCafe, cur: "INR"}
	b.add(order.OrderOpened{Channel: order.ChannelCounter, Currency: "INR", Covers: 1, OpenedBy: 3, Number: n, TradingDay: "2026-09-28",
		CashRoundingStep: 100, CashRoundingRule: money.HalfUp})
	b.line("Masala omelette", "996331", 1, 13000, 5000, false)
	return b
}

func (b *bill) invoice(no string) int64 {
	return b.add(order.InvoiceIssued{InvoiceNo: no, Series: "INV"})
}

func (b *bill) void(payment int64) int64 {
	return b.add(order.PaymentVoided{PaymentID: payment, Reason: "wrong method", AuthorisedBy: 2})
}

// creditWhole credits the omelette whole, as the till does (ADR-695: the
// note books the bill's rounding back), and gives what goes back.
func (b *bill) creditWhole(no string) money.Amount {
	b.t.Helper()
	st := b.state()
	plan, err := order.PlanCredit(st, order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 1}}})
	if err != nil {
		b.t.Fatal(err)
	}
	b.add(order.CreditNoteIssued{
		CreditNo: no, Series: "CN", AgainstInvoiceNo: st.Invoices[0].InvoiceNo, Reason: "cold", AuthorisedBy: 2,
		Lines: plan.Lines, Taxable: plan.Taxable, Tax: plan.Tax, Total: plan.Total, Components: plan.Components,
		BillRounding: &plan.Rounding, RoundOff: plan.RoundOffBooked(),
	})
	return plan.RoundedTotal()
}

// shiftOf is shift id's files, the shift closed with Z-report 40 + id.
func shiftOf(id int64, b *bill) Input {
	return Input{ShiftID: id, ZReport: 40 + id, Currency: "INR", Taxes: gstCafe, Location: kolkata, Staff: staff, Orders: [][]shift.StampedEvent{b.events}}
}

// TestEachMoveIsAVoucherOfItsOwn: a deposit on a bill still open is
// received into Customer advances; taken earlier, it leaves them for the
// invoice that took it as paid; a payment voided on a bill invoiced before
// is owed by the guest.
func TestEachMoveIsAVoucherOfItsOwn(t *testing.T) {
	open := numbered(t, 42)
	open.line("Latte", "996331", 1, 20000, 5000, false)
	open.pay(order.PaymentUPI, 10000)
	f := addsUp(t, shiftOf(1, open))
	equalRows(t, "open", f.Tally.Rows, [][]string{
		{"28-09-2026", "Receipt", "Z41-1 #0042 open", "", "UPI", "100.00", "", ""},
		{"28-09-2026", "Receipt", "Z41-1 #0042 open", "", "Customer advances", "", "100.00", ""},
	})

	earlier := numbered(t, 7)
	earlier.line("Latte", "996331", 2, 20000, 5000, false) // 420.00
	deposit := earlier.pay(order.PaymentCard, 10000)
	earlier.pay(order.PaymentCash, 32000)
	earlier.invoice("INV/26-27/000003")
	stampFrom(earlier.events, deposit+1, 2)
	f = addsUp(t, shiftOf(2, earlier))
	equalRows(t, "earlier", f.Tally.Rows[len(f.Tally.Rows)-2:], [][]string{
		{"28-09-2026", "Payment", "Z42-1 #0007 earlier", "INV/26-27/000003", "Card", "", "100.00", "28-09-2026"},
		{"28-09-2026", "Payment", "Z42-1 #0007 earlier", "INV/26-27/000003", "Customer advances", "100.00", "", "28-09-2026"},
	})

	// Monday's S11: a card voided after its invoice, the same taken by UPI.
	method := numbered(t, 13)
	method.line("Latte", "996331", 1, 20000, 5000, false)
	method.void(method.settle(order.PaymentCard, "INV/26-27/000005"))
	method.pay(order.PaymentUPI, 21000)
	f = addsUp(t, shiftOf(1, method))
	equalRows(t, "between methods", f.Tally.Rows[len(f.Tally.Rows)-2:], [][]string{
		{"28-09-2026", "Contra", "Z41-1 #0013 other", "INV/26-27/000005", "Card", "", "210.00", "28-09-2026"},
		{"28-09-2026", "Contra", "Z41-1 #0013 other", "INV/26-27/000005", "UPI", "210.00", "", "28-09-2026"},
	})

	old := numbered(t, 9)
	old.line("Latte", "996331", 1, 20000, 5000, false)
	card := old.settle(order.PaymentCard, "INV/26-27/000004")
	stampFrom(old.events, old.void(card), 2)
	f = addsUp(t, shiftOf(2, old))
	equalRows(t, "other", f.Tally.Rows, [][]string{
		{"28-09-2026", "Payment", "Z42-1 #0009 other", "INV/26-27/000004", "Card", "", "210.00", "28-09-2026"},
		{"28-09-2026", "Payment", "Z42-1 #0009 other", "INV/26-27/000004", "Customer credit", "210.00", "", "28-09-2026"},
	})
}

// TestACardVoidedAfterItsInvoiceAndTakenInCash is RC-5: the omelette paid
// by card and invoiced, its card voided as the wrong method and 137.00
// taken in cash. The invoice's voucher stands as it was; a Receipt books
// the cash in, the card out and the 0.50 cash added to Round off, and the
// day's sales say the 0.50 in their Round off column. The same in the shift
// of the invoice and in the next.
func TestACardVoidedAfterItsInvoiceAndTakenInCash(t *testing.T) {
	sale := []string{"28-09-2026", "Sales", "INV/26-27/000020", ""}
	row := func(head []string, ledger, dr, cr, refDate string) []string {
		return append(append([]string{}, head...), ledger, dr, cr, refDate)
	}
	vouchers := func(z string) [][]string {
		receipt := []string{"28-09-2026", "Receipt", z + "-1 #0031 other", "INV/26-27/000020"}
		return [][]string{
			row(receipt, "Cash", "137.00", "", "28-09-2026"),
			row(receipt, "Card", "", "136.50", "28-09-2026"),
			row(receipt, "Round off", "", "0.50", "28-09-2026"),
		}
	}
	other := []string{"2026-09-28", "13:30", "Other", "#0031", "INV/26-27/000020", "counter", "Meera", "", "", "", "", "", "137.00", "-136.50", "", "", "0.50", ""}

	sameDay := omelette(t, 31)
	card := sameDay.pay(order.PaymentCard, 13650)
	sameDay.invoice("INV/26-27/000020")
	sameDay.void(card)
	sameDay.pay(order.PaymentCash, 13700)
	f := addsUp(t, shiftOf(1, sameDay))
	equalRows(t, "the ledger entries", f.Tally.Rows, append([][]string{
		row(sale, "Card", "136.50", "", ""),
		row(sale, "Sales @ 5%", "", "130.00", ""),
		row(sale, "CGST @ 2.5%", "", "3.25", ""),
		row(sale, "SGST @ 2.5%", "", "3.25", ""),
	}, vouchers("Z41")...))
	equalRows(t, "the day's sales", beforeBuyer(t, f.Sales), [][]string{
		{"2026-09-28", "13:30", "Invoice", "INV/26-27/000020", "", "counter", "Meera", "130.00", "0.00", "130.00", "6.50", "136.50", "", "136.50", "", "", "", ""},
		other,
	})

	nextDay := omelette(t, 31)
	card = nextDay.pay(order.PaymentCard, 13650)
	nextDay.invoice("INV/26-27/000020")
	voided := nextDay.void(card)
	nextDay.pay(order.PaymentCash, 13700)
	stampFrom(nextDay.events, voided, 2)
	f = addsUp(t, shiftOf(2, nextDay))
	equalRows(t, "the next day's ledger entries", f.Tally.Rows, vouchers("Z42"))
	equalRows(t, "the next day's sales", beforeBuyer(t, f.Sales), [][]string{other})
}

// TestTwoBillsOfOneNumberAreTwoVouchers (a review's MEDIUM): a daily number
// comes round again each day, so Monday's #0007 invoiced on Tuesday and
// Tuesday's own #0007, each card voided and paid again in cash, are in one
// file. Each is a voucher of its own, numbered by the Z-report and its place
// among the file's moves.
func TestTwoBillsOfOneNumberAreTwoVouchers(t *testing.T) {
	var orders [][]shift.StampedEvent
	for _, no := range []string{"INV/26-27/000071", "INV/26-27/000072"} {
		b := omelette(t, 7)
		card := b.pay(order.PaymentCard, 13650)
		b.invoice(no)
		b.void(card)
		b.pay(order.PaymentCash, 13700)
		orders = append(orders, b.events)
	}
	in := shiftOf(1, omelette(t, 7))
	in.Orders = orders
	f := addsUp(t, in)
	var numbers []string
	for _, r := range f.Tally.Rows {
		if r[1] == "Receipt" && !slices.Contains(numbers, r[2]) {
			numbers = append(numbers, r[2])
		}
	}
	if want := []string{"Z41-1 #0007 other", "Z41-2 #0007 other"}; !slices.Equal(numbers, want) {
		t.Errorf("the two bills' vouchers are %q, want %q", numbers, want)
	}
}

// TestTheGuestsLedgersComeToNothing: a bill over the shifts its money moved
// in, each shift's files held to its Z-report, then all of them added. Once
// the bill is settled, Customer advances and Customer credit are back to
// nothing, and every other ledger says what the bill came to: what it was
// paid by, its sales and tax, and its round-off.
func TestTheGuestsLedgersComeToNothing(t *testing.T) {
	sold := map[string]int64{"Sales @ 5%": -13000, "CGST @ 2.5%": -325, "SGST @ 2.5%": -325}
	books := func(paid map[string]int64) map[string]int64 {
		out := maps.Clone(sold)
		maps.Copy(out, paid)
		return out
	}
	for _, tt := range []struct {
		name  string
		bill  func(t *testing.T) *bill // its events stamped with shifts 1 to 3
		books map[string]int64         // debits less credits over every shift
	}{
		{"a deposit, then the rest and the invoice the next day", func(t *testing.T) *bill {
			b := omelette(t, 51)
			dep := b.pay(order.PaymentCard, 10000)
			b.pay(order.PaymentCash, 3700)
			b.invoice("INV/26-27/000051")
			stampFrom(b.events, dep+1, 2)
			return b
		}, books(map[string]int64{"Card": 10000, "Cash": 3700, "Round off": -50})},
		{"a deposit voided the next day, before the invoice", func(t *testing.T) *bill {
			b := omelette(t, 52)
			dep := b.pay(order.PaymentCard, 10000)
			voided := b.void(dep)
			b.pay(order.PaymentCash, 13700)
			b.invoice("INV/26-27/000052")
			stampFrom(b.events, voided, 2)
			return b
		}, books(map[string]int64{"Cash": 13700, "Round off": -50})},
		{"a deposit voided after its invoice, the rest by UPI the day after", func(t *testing.T) *bill {
			b := omelette(t, 53)
			dep := b.pay(order.PaymentCard, 10000)
			b.pay(order.PaymentCash, 3700)
			b.invoice("INV/26-27/000053")
			b.void(dep)
			upi := b.pay(order.PaymentUPI, 9950)
			stampFrom(b.events, dep+1, 2)
			stampFrom(b.events, upi, 3)
			return b
		}, books(map[string]int64{"Cash": 3700, "UPI": 9950})},
		{"cash voided the next day, paid by card the day after", func(t *testing.T) *bill {
			b := omelette(t, 54)
			cash := b.pay(order.PaymentCash, 13700)
			b.invoice("INV/26-27/000054")
			voided := b.void(cash)
			card := b.pay(order.PaymentCard, 13650)
			stampFrom(b.events, voided, 2)
			stampFrom(b.events, card, 3)
			return b
		}, books(map[string]int64{"Card": 13650})},
		{"a card voided the next day and the bill paid in cash (RC-5)", func(t *testing.T) *bill {
			b := omelette(t, 55)
			card := b.pay(order.PaymentCard, 13650)
			b.invoice("INV/26-27/000055")
			voided := b.void(card)
			b.pay(order.PaymentCash, 13700)
			stampFrom(b.events, voided, 2)
			return b
		}, books(map[string]int64{"Cash": 13700, "Round off": -50})},
		{"credited whole, refunded the next day", func(t *testing.T) *bill {
			b := omelette(t, 56)
			card := b.pay(order.PaymentCard, 13650)
			b.invoice("INV/26-27/000056")
			back := b.creditWhole("CN/26-27/000056")
			refund := b.add(order.RefundIssued{Amount: back, AgainstPaymentID: card, Reason: "cold"})
			stampFrom(b.events, refund, 2)
			return b
		}, map[string]int64{}},
		{"paid again in rounded cash and credited whole, refunded the day after", func(t *testing.T) *bill {
			b := omelette(t, 57)
			card := b.pay(order.PaymentCard, 13650)
			b.invoice("INV/26-27/000057")
			voided := b.void(card)
			cash := b.pay(order.PaymentCash, 13700)
			back := b.creditWhole("CN/26-27/000057")
			if back.Minor != 13700 {
				t.Fatalf("the note gives back %d, want all 137.00 paid", back.Minor)
			}
			refund := b.add(order.RefundIssued{Amount: back, AgainstPaymentID: cash, Reason: "cold"})
			stampFrom(b.events, voided, 2)
			stampFrom(b.events, refund, 3)
			return b
		}, map[string]int64{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			b := tt.bill(t)
			if st := b.state(); !st.Totals.BalanceDue.IsZero() {
				t.Fatalf("the bill owes %d at the end", st.Totals.BalanceDue.Minor)
			}
			got := map[string]int64{}
			for id := int64(1); id <= 3; id++ {
				f := addsUp(t, shiftOf(id, b))
				for k, v := range ledgers(t, f.Tally) {
					got[k] += v
				}
			}
			for k, v := range got {
				if v != tt.books[k] {
					t.Errorf("%s comes to %d over the shifts, want %d", k, v, tt.books[k])
				}
			}
			for k, v := range tt.books {
				if got[k] != v {
					t.Errorf("%s comes to %d over the shifts, want %d", k, got[k], v)
				}
			}
		})
	}
}

// TestAMoveVouchersType: by what it did with money.
func TestAMoveVouchersType(t *testing.T) {
	inr := func(minor int64) money.Amount { return money.Amount{Minor: minor, Currency: "INR"} }
	for _, tt := range []struct {
		name   string
		paid   []entry
		others bool
		want   string
	}{
		{"money in", []entry{{"Cash", inr(13700)}, {"Card", inr(-13650)}}, true, "Receipt"},
		{"money out", []entry{{"Card", inr(-21000)}}, true, "Payment"},
		{"between methods alone", []entry{{"UPI", inr(21000)}, {"Card", inr(-21000)}}, false, "Contra"},
		{"between methods, a round-off beside", []entry{{"UPI", inr(21000)}, {"Card", inr(-21000)}}, true, "Journal"},
		{"no money", nil, true, "Journal"},
	} {
		if got := moveKind(tt.paid, tt.others); got != tt.want {
			t.Errorf("%s: %s, want %s", tt.name, got, tt.want)
		}
	}
}

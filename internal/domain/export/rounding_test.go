package export

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// snapshot is how an invoice in these tests records its prices.
type snapshot int

const (
	withRounding    snapshot = iota // as the settling tender issues it (ADR-377)
	withoutRounding                 // a snapshot that left the rounding out
	noSnapshot                      // no prices at all, as an older invoice
)

// roundedBill is a coffee at price (5% GST) at a venue that rounds cash to
// 50 paise, paid in cash as the till rounds it and invoiced with prices
// recorded as snap says.
func roundedBill(t *testing.T, price int64, no string, snap snapshot) *bill {
	t.Helper()
	b := &bill{t: t, taxes: gstCafe, cur: "INR"}
	b.add(order.OrderOpened{Channel: order.ChannelCounter, Currency: "INR", Covers: 1, OpenedBy: 3, CashRoundingStep: 50})
	b.line("Filter coffee", "996331", 1, price, 5000, false)
	due := b.state().Totals
	b.add(order.PaymentTendered{Method: order.PaymentCash, Amount: due.CashDue, Tip: b.m(0), TenderedBy: 3})
	inv := order.InvoiceIssued{InvoiceNo: no, Series: "INV"}
	switch snap {
	case withRounding:
		inv.Prices = &order.InvoicePrices{Total: due.Total, Rounding: b.state().Totals.Rounding}
	case withoutRounding:
		inv.Prices = &order.InvoicePrices{Total: due.Total}
	}
	b.add(inv)
	return b
}

func roundedDay(t *testing.T, snap snapshot) Input {
	t.Helper()
	down := roundedBill(t, 13400, "INV/26-27/000001", snap) // 140.70, paid 140.50
	up := roundedBill(t, 13600, "INV/26-27/000002", snap)   // 142.80, paid 143.00
	return Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Location: kolkata, Staff: staff, Orders: [][]shift.StampedEvent{down.events, up.events}}
}

// A bill settled in cash under the venue's rounding is booked as paid, the
// difference on a round-off ledger: a debit where the bill was rounded
// down, a credit where up (ADR-482). Before, the voucher did not balance
// and the export, and with it the shift's close, failed.
func TestACashRoundedBillBooksItsRoundOff(t *testing.T) {
	for _, tt := range []struct {
		name string
		snap snapshot
	}{
		{"from the invoice's prices", withRounding},
		{"from the bill, the prices without it", withoutRounding},
		{"from the bill, an invoice without prices", noSnapshot},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f, err := Build(roundedDay(t, tt.snap))
			if err != nil {
				t.Fatal(err)
			}
			equalRows(t, "tally", beforeRefDate(t, f.Tally), [][]string{
				{"28-09-2026", "Sales", "INV/26-27/000001", "", "Cash", "140.50", ""},
				{"28-09-2026", "Sales", "INV/26-27/000001", "", "Sales @ 5%", "", "134.00"},
				{"28-09-2026", "Sales", "INV/26-27/000001", "", "CGST @ 2.5%", "", "3.35"},
				{"28-09-2026", "Sales", "INV/26-27/000001", "", "SGST @ 2.5%", "", "3.35"},
				{"28-09-2026", "Sales", "INV/26-27/000001", "", "Round off", "0.20", ""},
				{"28-09-2026", "Sales", "INV/26-27/000002", "", "Cash", "143.00", ""},
				{"28-09-2026", "Sales", "INV/26-27/000002", "", "Sales @ 5%", "", "136.00"},
				{"28-09-2026", "Sales", "INV/26-27/000002", "", "CGST @ 2.5%", "", "3.40"},
				{"28-09-2026", "Sales", "INV/26-27/000002", "", "SGST @ 2.5%", "", "3.40"},
				{"28-09-2026", "Sales", "INV/26-27/000002", "", "Round off", "", "0.20"},
			})
		})
	}
}

// The day's sales keep the total before rounding, so taxable and tax still
// make it, and say the round-off in a column of its own, the last, so a
// sheet that reads the columns by place still finds the others: total and
// round-off make what was paid.
func TestTheDaysSalesSayTheRoundOff(t *testing.T) {
	f, err := Build(roundedDay(t, withRounding))
	if err != nil {
		t.Fatal(err)
	}
	// Each added after the others, so a sheet that reads by place finds what it did (ADR-482, ADR-632):
	// the round-off, then the packing, in the places they have had, and after them only the buyer's (ADR-640)
	// and last the invoice's date (Phase 20 Task 64).
	h := f.Sales.Header
	last := len(h) - 1
	if n := len(salesHeader); h[n-2] != "Round off" || h[n-1] != "Packing" || h[last] != againstDateHeader ||
		slices.ContainsFunc(h[n:last], func(c string) bool { return !strings.HasPrefix(c, "Buyer") }) {
		t.Errorf("the columns from the round-off on are %q, want Round off, Packing, the buyer's, then Against date", h[n-2:])
	}
	equalRows(t, "sales", beforeBuyer(t, f.Sales), [][]string{
		{"2026-09-28", "13:30", "Invoice", "INV/26-27/000001", "", "counter", "Meera", "134.00", "0.00", "134.00", "6.70", "140.70", "140.50", "", "", "", "-0.20", ""},
		{"2026-09-28", "13:30", "Invoice", "INV/26-27/000002", "", "counter", "Meera", "136.00", "0.00", "136.00", "6.80", "142.80", "143.00", "", "", "", "0.20", ""},
	})
}

// The register's invoice value is the invoice as printed, its TOTAL under
// the round-off line (ADR-459); its taxable value and tax are as computed.
func TestTheRegisterValuesARoundedInvoiceAsPrinted(t *testing.T) {
	f, err := Build(roundedDay(t, withRounding))
	if err != nil {
		t.Fatal(err)
	}
	equalRows(t, "register", beforeBuyer(t, f.Register), [][]string{
		{"INV/26-27/000001", "2026-09-28", "29", "996331", "5%", "134.00", "3.35", "3.35", "0.00", "140.50", "140.70"},
		{"INV/26-27/000002", "2026-09-28", "29", "996331", "5%", "136.00", "3.40", "3.40", "0.00", "143.00", "142.80"},
	})
}

// The round-off is the invoice's own: one that does not account for what
// was paid is still refused, so a voucher never balances by a guess.
func TestARoundOffThatDoesNotMatchIsRefused(t *testing.T) {
	b := &bill{t: t, taxes: gstCafe, cur: "INR"}
	b.add(order.OrderOpened{Channel: order.ChannelCounter, Currency: "INR", Covers: 1, OpenedBy: 3, CashRoundingStep: 50})
	b.line("Filter coffee", "996331", 1, 13400, 5000, false)
	due := b.state().Totals
	b.add(order.PaymentTendered{Method: order.PaymentCash, Amount: due.CashDue, Tip: b.m(0), TenderedBy: 3})
	b.add(order.InvoiceIssued{InvoiceNo: "INV/26-27/000001", Series: "INV", Prices: &order.InvoicePrices{Total: due.Total, Rounding: b.m(-10)}})
	in := Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Location: kolkata, Staff: staff, Orders: [][]shift.StampedEvent{b.events}}
	if _, err := Build(in); !errors.Is(err, ErrExport) {
		t.Errorf("a round-off of -0.10 on 140.70 paid as 140.50: err = %v, want refused", err)
	}
}

// TestTheDaysSalesSayThePacking: an invoice whose dishes were sold at their
// price to take away says how much of its Gross was packing, in the last
// column; one with none, and a credit note, leave it empty (ADR-632).
func TestTheDaysSalesSayThePacking(t *testing.T) {
	a := newBill(t, gstCafe, "INR", order.ChannelCounter)
	coffee := a.add(order.LineAdded{ItemID: 1, Name: "Cold coffee", Qty: 2, UnitPrice: a.m(12000), Packing: a.m(1000), Station: "bar", TaxRate: 5000, HSN: "996331"})
	card := a.settle(order.PaymentCard, "INV/26-27/000001")
	a.credit(coffee, 1, card, "CN/26-27/000001")
	b := newBill(t, gstCafe, "INR", order.ChannelCounter)
	b.line("Tea", "996331", 1, 4000, 5000, false)
	b.settle(order.PaymentCard, "INV/26-27/000002")

	f, err := Build(Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Location: kolkata, Staff: staff, Orders: [][]shift.StampedEvent{a.events, b.events}})
	if err != nil {
		t.Fatal(err)
	}
	equalRows(t, "sales", beforeBuyer(t, f.Sales), [][]string{
		{"2026-09-28", "13:30", "Invoice", "INV/26-27/000001", "", "counter", "Meera", "260.00", "0.00", "260.00", "13.00", "273.00", "", "273.00", "", "", "", "20.00"},
		{"2026-09-28", "13:30", "Credit note", "CN/26-27/000001", "INV/26-27/000001", "counter", "Meera", "", "", "-130.00", "-6.50", "-136.50", "", "-136.50", "", "", "", ""},
		{"2026-09-28", "13:30", "Invoice", "INV/26-27/000002", "", "counter", "Meera", "40.00", "0.00", "40.00", "2.00", "42.00", "", "42.00", "", "", "", ""},
	})
	// Booked with its dish: the Tally file has no ledger for packing.
	for _, row := range f.Tally.Rows {
		if strings.Contains(strings.Join(row, " "), "acking") {
			t.Errorf("the Tally file names packing: %q", row)
		}
	}
}

// roundedDayCredited is roundedDay with each bill credited whole in the
// same shift: the round-off booked back on the note and what was paid
// given back (ADR-695).
func roundedDayCredited(t *testing.T) Input {
	t.Helper()
	down := roundedBill(t, 13400, "INV/26-27/000001", withRounding) // 140.70, paid 140.50
	down.creditAmount(14070, 3, "CN/26-27/000001")
	up := roundedBill(t, 13600, "INV/26-27/000002", withRounding) // 142.80, paid 143.00
	up.creditAmount(14280, 3, "CN/26-27/000002")
	return Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Location: kolkata, Staff: staff, Orders: [][]shift.StampedEvent{down.events, up.events}}
}

// TestTheWholeOfARoundedBillBooksItsRoundOffBack: the credit note that
// takes a rounded bill to nothing books the round-off back on the other
// side from its invoice's (ADR-695): a credit where the invoice debited
// it, a debit where it credited it, so the note's voucher balances with
// what went back, all that was paid, and Round off nets to nothing.
func TestTheWholeOfARoundedBillBooksItsRoundOffBack(t *testing.T) {
	f, err := Build(roundedDayCredited(t))
	if err != nil {
		t.Fatal(err)
	}
	var notes [][]string
	for _, r := range beforeRefDate(t, f.Tally) {
		if r[1] == "Credit Note" {
			notes = append(notes, r)
		}
	}
	equalRows(t, "tally", notes, [][]string{
		{"28-09-2026", "Credit Note", "CN/26-27/000001", "INV/26-27/000001", "Cash", "", "140.50"},
		{"28-09-2026", "Credit Note", "CN/26-27/000001", "INV/26-27/000001", "Sales @ 5%", "134.00", ""},
		{"28-09-2026", "Credit Note", "CN/26-27/000001", "INV/26-27/000001", "CGST @ 2.5%", "3.35", ""},
		{"28-09-2026", "Credit Note", "CN/26-27/000001", "INV/26-27/000001", "SGST @ 2.5%", "3.35", ""},
		{"28-09-2026", "Credit Note", "CN/26-27/000001", "INV/26-27/000001", "Round off", "", "0.20"},
		{"28-09-2026", "Credit Note", "CN/26-27/000002", "INV/26-27/000002", "Cash", "", "143.00"},
		{"28-09-2026", "Credit Note", "CN/26-27/000002", "INV/26-27/000002", "Sales @ 5%", "136.00", ""},
		{"28-09-2026", "Credit Note", "CN/26-27/000002", "INV/26-27/000002", "CGST @ 2.5%", "3.40", ""},
		{"28-09-2026", "Credit Note", "CN/26-27/000002", "INV/26-27/000002", "SGST @ 2.5%", "3.40", ""},
		{"28-09-2026", "Credit Note", "CN/26-27/000002", "INV/26-27/000002", "Round off", "0.20", ""},
	})
	// The register values each note as printed, its TOTAL as refunded under
	// its round-off line, as it values an invoice (ADR-482, 5).
	var reg [][]string
	for _, r := range beforeBuyer(t, f.Register) {
		if strings.HasPrefix(r[0], "CN/") {
			reg = append(reg, r)
		}
	}
	equalRows(t, "register", reg, [][]string{
		{"CN/26-27/000001", "2026-09-28", "29", "996331", "5%", "-134.00", "-3.35", "-3.35", "0.00", "-140.50", "-140.70"},
		{"CN/26-27/000002", "2026-09-28", "29", "996331", "5%", "-136.00", "-3.40", "-3.40", "0.00", "-143.00", "-142.80"},
	})
	// The day's sales: the note's total before the round-off, and the
	// round-off in its column, so the two make what went back.
	var sales [][]string
	for _, r := range beforeBuyer(t, f.Sales) {
		if r[2] == "Credit note" {
			sales = append(sales, r)
		}
	}
	equalRows(t, "sales", sales, [][]string{
		{"2026-09-28", "13:30", "Credit note", "CN/26-27/000001", "INV/26-27/000001", "counter", "Meera", "", "", "-134.00", "-6.70", "-140.70", "-140.50", "", "", "", "0.20", ""},
		{"2026-09-28", "13:30", "Credit note", "CN/26-27/000002", "INV/26-27/000002", "counter", "Meera", "", "", "-136.00", "-6.80", "-142.80", "-143.00", "", "", "", "-0.20", ""},
	})
}

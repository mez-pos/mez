package export

import (
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// The accountant's files (EC-14, ADR-551): the tax register and the Tally
// file in number order, and the day's sales naming who opened each bill.

// staff is the venue's people as the tests name them.
var staff = map[int64]string{3: "Meera"}

// openedBy is a bill opened by someone other than the tests' cashier.
func openedBy(t *testing.T, id int64) *bill {
	b := &bill{t: t, taxes: gstCafe, cur: "INR"}
	b.add(order.OrderOpened{Channel: order.ChannelCounter, Currency: "INR", Covers: 1, OpenedBy: id})
	return b
}

// TestTheRegisterIsInNumberOrder: a bill read first and paid last came
// first in the register ("49 before 48 after a rush"); now the invoices
// are in number order, then the credit notes in theirs, in the Tally file
// too. The day's sales stays by bill, each with its own rows.
func TestTheRegisterIsInNumberOrder(t *testing.T) {
	first := newBill(t, gstCafe, "INR", order.ChannelCounter)
	latte := first.line("Latte", "996331", 2, 20000, 5000, false)
	card := first.settle(order.PaymentCard, "INV/26-27/000049")
	first.credit(latte, 1, card, "CN/26-27/000002")

	second := newBill(t, gstCafe, "INR", order.ChannelCounter)
	second.line("Filter coffee", "996331", 1, 6000, 5000, false)
	second.settle(order.PaymentCash, "INV/26-27/000048")

	third := newBill(t, gstCafe, "INR", order.ChannelCounter)
	coffee := third.line("Filter coffee", "996331", 2, 6000, 5000, false)
	cash := third.settle(order.PaymentCash, "INV/26-27/000050")
	third.credit(coffee, 1, cash, "CN/26-27/000001")

	f, err := Build(Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Location: kolkata, Staff: staff,
		Orders: [][]shift.StampedEvent{first.events, second.events, third.events}})
	if err != nil {
		t.Fatal(err)
	}
	column := func(rows [][]string, i int) []string {
		var out []string
		for _, r := range rows {
			if len(out) == 0 || out[len(out)-1] != r[i] {
				out = append(out, r[i])
			}
		}
		return out
	}
	want := []string{"INV/26-27/000048", "INV/26-27/000049", "INV/26-27/000050", "CN/26-27/000001", "CN/26-27/000002"}
	equalRows(t, "register", [][]string{column(f.Register.Rows, 0)}, [][]string{want})
	equalRows(t, "tally", [][]string{column(f.Tally.Rows, 2)}, [][]string{want})
	byBill := []string{"INV/26-27/000049", "CN/26-27/000002", "INV/26-27/000048", "INV/26-27/000050", "CN/26-27/000001"}
	equalRows(t, "sales", [][]string{column(f.Sales.Rows, 3)}, [][]string{byBill})
}

// TestNumbersAreReadAsAPersonReadsThem: digits by their value, so an
// unpadded series and a new financial year come in order.
func TestNumbersAreReadAsAPersonReadsThem(t *testing.T) {
	for _, c := range []struct{ a, b string }{
		{"INV/26-27/000048", "INV/26-27/000049"},
		{"INV/9", "INV/10"},
		{"INV/26-27/9", "INV/26-27/10"},
		{"INV/25-26/000999", "INV/26-27/000001"},
		{"DLV/26-27/000001", "INV/26-27/000001"},
		{"INV/1", "INV/1/A"},
		{"INV1", "INVA"},
		{"INV/007", "INV/08"},
		{"INV/07", "INV/007"}, // the same value: the shorter first, so the order is total
	} {
		if got := compareNumbers(c.a, c.b); got >= 0 {
			t.Errorf("compareNumbers(%q, %q) = %d, want below zero", c.a, c.b, got)
		}
		if got := compareNumbers(c.b, c.a); got <= 0 {
			t.Errorf("compareNumbers(%q, %q) = %d, want above zero", c.b, c.a, got)
		}
	}
	if got := compareNumbers("INV/26-27/000048", "INV/26-27/000048"); got != 0 {
		t.Errorf("a number against itself = %d", got)
	}
	// The limit ADR-551, 2 records: a template with the sequence before the
	// year reads the sequence first, so a new year's 1 comes before 119.
	if got := compareNumbers("INV/1/27-28", "INV/119/26-27"); got >= 0 {
		t.Errorf("a sequence-first template: compareNumbers = %d, want the new year's 1 first", got)
	}
}

// TestNumberOrderIsWhole: whatever a venue types, the order is a whole one,
// so a sort is deterministic: antisymmetric, zero only for the same
// number, and transitive; and nothing panics on an empty or non-ASCII one.
func TestNumberOrderIsWhole(t *testing.T) {
	numbers := []string{
		"", "0", "00", "1", "01", "9", "10", "/", "-", "A", "a", "é", "INV", "INV/", "INV/1", "INV/01",
		"INV/9", "INV/10", "INV/1/A", "INV/1A", "INV/26-27/000001", "INV/27-28/1", "बिल/1", "बिल/2", "1/INV", " 1",
	}
	sign := func(n int) int {
		switch {
		case n < 0:
			return -1
		case n > 0:
			return 1
		}
		return 0
	}
	for _, a := range numbers {
		for _, b := range numbers {
			ab, ba := sign(compareNumbers(a, b)), sign(compareNumbers(b, a))
			if ab != -ba || (ab == 0) != (a == b) {
				t.Errorf("compareNumbers(%q, %q) = %d and back %d", a, b, ab, ba)
			}
			for _, c := range numbers {
				if ab < 0 && compareNumbers(b, c) < 0 && compareNumbers(a, c) >= 0 {
					t.Errorf("%q < %q < %q, but not %q < %q", a, b, c, a, c)
				}
			}
		}
	}
}

// TestTwoSeriesEachInOrder: a venue with a delivery series beside its own
// has each in its order, read in bill order mixed.
func TestTwoSeriesEachInOrder(t *testing.T) {
	var orders [][]shift.StampedEvent
	for _, no := range []string{"INV/26-27/10", "DLV/26-27/2", "INV/26-27/9", "DLV/26-27/1"} {
		b := newBill(t, gstCafe, "INR", order.ChannelCounter)
		b.line("Latte", "996331", 1, 20000, 5000, false)
		b.settle(order.PaymentCash, no)
		orders = append(orders, b.events)
	}
	f, err := Build(Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Location: kolkata, Staff: staff, Orders: orders})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range f.Register.Rows {
		got = append(got, r[0])
	}
	equalRows(t, "register", [][]string{got}, [][]string{{"DLV/26-27/1", "DLV/26-27/2", "INV/26-27/9", "INV/26-27/10"}})
}

// TestTheSalesFileNamesWhoOpened: a name, not a number (EC-14), on the
// document rows and the move rows; a name that reads as a formula kept as
// text; someone the venue has no name for is "Staff 9", as on the
// Z-report; a bill no one opened is blank.
func TestTheSalesFileNamesWhoOpened(t *testing.T) {
	meera := newBill(t, gstCafe, "INR", order.ChannelCounter)
	meera.line("Latte", "996331", 1, 20000, 5000, false)
	meera.settle(order.PaymentCash, "INV/26-27/000001")

	formula := openedBy(t, 5)
	formula.line("Latte", "996331", 1, 20000, 5000, false)
	formula.pay(order.PaymentUPI, 5000) // a move row: the bill is still open

	unknown := openedBy(t, 9)
	unknown.line("Latte", "996331", 1, 20000, 5000, false)
	unknown.settle(order.PaymentCard, "INV/26-27/000002")

	nobody := openedBy(t, 0)
	nobody.line("Latte", "996331", 1, 20000, 5000, false)
	nobody.settle(order.PaymentCard, "INV/26-27/000003")

	f, err := Build(Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Location: kolkata,
		Staff:  map[int64]string{3: "Meera", 5: "=Kabir"},
		Orders: [][]shift.StampedEvent{meera.events, formula.events, unknown.events, nobody.events}})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range f.Sales.Rows {
		got = append(got, r[2]+": "+r[6])
	}
	want := []string{"Invoice: Meera", MoveOpen + ": '=Kabir", "Invoice: Staff 9", "Invoice: "}
	equalRows(t, "opened by", [][]string{got}, [][]string{want})

	// No names given at all: each person is still someone.
	f, err = Build(Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Location: kolkata, Orders: [][]shift.StampedEvent{meera.events}})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.Sales.Rows[0][6]; got != "Staff 3" {
		t.Errorf("with no names, Opened by = %q, want Staff 3", got)
	}
}

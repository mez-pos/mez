package export

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
	"github.com/mez-pos/mez/internal/domain/zreport"
)

// The day's sales file adds up to the shift's payments (EC-6, ADR-550): a
// move row for each order's money in the shift its documents' rows do not
// say, its sales columns blank.

// stampFrom moves an order's events from seq from on to shift id.
func stampFrom(events []shift.StampedEvent, from, id int64) {
	for i := range events {
		if events[i].Event.Seq >= from {
			events[i].ShiftID = id
		}
	}
}

// numbered is a bill opened with a daily number, so its move row names it.
func numbered(t *testing.T, n int64) *bill {
	b := &bill{t: t, taxes: gstCafe, cur: "INR"}
	b.add(order.OrderOpened{Channel: order.ChannelCounter, Currency: "INR", Covers: 1, OpenedBy: 3, Number: n, TradingDay: "2026-09-28"})
	return b
}

func (b *bill) pay(method order.PaymentMethod, minor int64) int64 {
	return b.add(order.PaymentTendered{Method: method, Amount: b.m(minor), Tip: b.m(0), TenderedBy: 3})
}

func TestMoneyOnABillStillOpenIsARow(t *testing.T) {
	b := numbered(t, 42)
	b.line("Latte", "996331", 1, 20000, 5000, false) // 210.00
	b.pay(order.PaymentUPI, 10000)
	f, err := Build(Input{ShiftID: 1, ZReport: 7, Currency: "INR", Taxes: gstCafe, Location: kolkata, Staff: staff, Orders: [][]shift.StampedEvent{b.events}})
	if err != nil {
		t.Fatal(err)
	}
	equalRows(t, "sales", beforeBuyer(t, f.Sales), [][]string{
		{"2026-09-28", "13:30", "Taken on an open bill", "#0042", "", "counter", "Meera", "", "", "", "", "", "", "", "100.00", "", "", ""},
	})
	if len(f.Register.Rows) != 0 {
		t.Errorf("a bill not invoiced reached the register %v", f.Register.Rows)
	}
	// Its money is an advance held for the guest (Phase 20 Task 65b).
	equalRows(t, "ledger entries", f.Tally.Rows, [][]string{
		{"28-09-2026", "Receipt", "Z7-1 #0042 open", "", "UPI", "100.00", "", ""},
		{"28-09-2026", "Receipt", "Z7-1 #0042 open", "", "Customer advances", "", "100.00", ""},
	})
}

func TestMoneyTakenEarlierIsTakenOff(t *testing.T) {
	b := numbered(t, 7)
	b.line("Latte", "996331", 2, 20000, 5000, false) // 420.00
	deposit := b.pay(order.PaymentCard, 10000)       // yesterday
	b.pay(order.PaymentCash, 32000)                  // today
	b.add(order.InvoiceIssued{InvoiceNo: "INV/26-27/000003", Series: "INV"})
	stampFrom(b.events, 1, 0)
	stampFrom(b.events, deposit+1, 1)

	f, err := Build(Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Location: kolkata, Staff: staff, Orders: [][]shift.StampedEvent{b.events}})
	if err != nil {
		t.Fatal(err)
	}
	equalRows(t, "sales", beforeBuyer(t, f.Sales), [][]string{
		{"2026-09-28", "13:30", "Invoice", "INV/26-27/000003", "", "counter", "Meera", "400.00", "0.00", "400.00", "20.00", "420.00", "320.00", "100.00", "", "", "", ""},
		{"2026-09-28", "13:30", "Taken earlier", "#0007", "INV/26-27/000003", "counter", "Meera", "", "", "", "", "", "", "-100.00", "", "", "", ""},
	})
}

func TestMoneyOnABillInvoicedBeforeIsOther(t *testing.T) {
	b := numbered(t, 9)
	b.line("Latte", "996331", 1, 20000, 5000, false)
	card := b.settle(order.PaymentCard, "INV/26-27/000004")
	voided := b.add(order.PaymentVoided{PaymentID: card, Reason: "wrong card", AuthorisedBy: 2})
	stampFrom(b.events, 1, 0)
	stampFrom(b.events, voided, 1)

	f, err := Build(Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Location: kolkata, Staff: staff, Orders: [][]shift.StampedEvent{b.events}})
	if err != nil {
		t.Fatal(err)
	}
	equalRows(t, "sales", beforeBuyer(t, f.Sales), [][]string{
		{"2026-09-28", "13:30", "Other", "#0009", "INV/26-27/000004", "counter", "Meera", "", "", "", "", "", "", "-210.00", "", "", "", ""},
	})
}

// TestTheFileAddsUpToTheZReport: over a day of every kind (the gstDay's
// bills, a deposit on an open bill, a bill paid partly yesterday and
// invoiced today, yesterday's bill with its payment voided today), each
// payment column of the file sums to that method's net on the Z-report, the
// Total column to its sales net of credits, and the round-off column to its
// cash rounding.
func TestTheFileAddsUpToTheZReport(t *testing.T) {
	in := gstDay(t)

	open := numbered(t, 11)
	open.line("Latte", "996331", 1, 20000, 5000, false)
	open.pay(order.PaymentCash, 5000)

	earlier := numbered(t, 12)
	earlier.line("Latte", "996331", 2, 20000, 5000, false)
	dep := earlier.pay(order.PaymentUPI, 12000)
	earlier.pay(order.PaymentCard, 30000)
	earlier.add(order.InvoiceIssued{InvoiceNo: "INV/26-27/000005", Series: "INV"})
	stampFrom(earlier.events, 1, 0)
	stampFrom(earlier.events, dep+1, 1)

	old := numbered(t, 13)
	old.line("Latte", "996331", 1, 20000, 5000, false)
	card := old.settle(order.PaymentCard, "INV/26-27/000006")
	voided := old.add(order.PaymentVoided{PaymentID: card, Reason: "wrong card", AuthorisedBy: 2})
	stampFrom(old.events, 1, 0)
	stampFrom(old.events, voided, 1)

	in.Orders = append(in.Orders, open.events, earlier.events, old.events)
	f := addsUp(t, in)
	kinds := map[string]int{}
	for _, r := range f.Sales.Rows {
		kinds[r[2]]++
	}
	if kinds[MoveOpen] != 1 || kinds[MoveEarlier] != 1 || kinds[MoveOther] != 1 || kinds["Invoice"] != 3 || kinds["Credit note"] != 1 {
		t.Errorf("rows by kind = %v", kinds)
	}
}

// addsUp builds the files and the Z-report from the same orders, and checks
// that each payment column of the day's sales comes to that method's net on
// the report, the Total column to its sales net of credits, and the round-off
// column to its cash rounding.
func addsUp(t *testing.T, in Input) Files {
	t.Helper()
	f, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zreport.Build(zreport.Input{ShiftID: in.ShiftID, Currency: "INR", Taxes: in.Taxes, Orders: in.Orders, Categories: map[int64]zreport.Category{}})
	if err != nil {
		t.Fatal(err)
	}
	column := func(name string) int64 {
		i := slices.Index(f.Sales.Header, name)
		if i < 0 {
			t.Fatalf("no column %q", name)
		}
		var sum int64
		for _, r := range f.Sales.Rows {
			if len(r) != len(f.Sales.Header) {
				t.Fatalf("a row of %d cells under %d headings: %v", len(r), len(f.Sales.Header), r)
			}
			if r[i] != "" {
				sum += minorOf(t, r[i])
			}
		}
		return sum
	}
	net := map[order.PaymentMethod]int64{}
	for _, p := range z.Payments {
		net[p.Method] = p.Net.Minor
	}
	for _, c := range []struct {
		column string
		method order.PaymentMethod
	}{{"Cash", order.PaymentCash}, {"Card", order.PaymentCard}, {"UPI", order.PaymentUPI}, {"Other", order.PaymentOther}} {
		if got := column(c.column); got != net[c.method] {
			t.Errorf("the %s column comes to %d, the Z-report's %s to %d\n%v", c.column, got, c.method, net[c.method], f.Sales.Rows)
		}
	}
	if got := column("Total"); got != z.Sales.NetOfCredits.Minor {
		t.Errorf("the Total column comes to %d, the Z-report's sales net of credits to %d", got, z.Sales.NetOfCredits.Minor)
	}
	if got := column("Round off"); got != z.Balance.Parts.Rounding.Minor {
		t.Errorf("the Round off column comes to %d, the Z-report's cash rounding to %d", got, z.Balance.Parts.Rounding.Minor)
	}
	for _, r := range f.Sales.Rows {
		if strings.HasPrefix(r[0], "0001") {
			t.Errorf("a row with no date: %v", r)
		}
	}
	ledgersAddUp(t, f.Tally, z)
	return f
}

// ledgersAddUp holds the ledger entries file to the same Z-report (Phase 20
// Task 65b): every voucher balances and is one voucher (its type and number
// name no other's rows: its rows are together, on one date, about one
// invoice), each payment ledger comes to that method's net, and Round off to
// the cash rounding.
func ledgersAddUp(t *testing.T, tb Table, z zreport.Report) {
	t.Helper()
	by := ledgers(t, tb)
	net := map[order.PaymentMethod]int64{}
	for _, p := range z.Payments {
		net[p.Method] = p.Net.Minor
	}
	for _, ml := range methodLedgers {
		if by[ml.name] != net[ml.m] {
			t.Errorf("the %s ledger comes to %d, the Z-report's %s to %d\n%s", ml.name, by[ml.name], ml.m, net[ml.m], dump(tb.Rows))
		}
	}
	if got := -by[roundOffLedger]; got != z.Balance.Parts.Rounding.Minor {
		t.Errorf("Round off comes to %d (credit), the Z-report's cash rounding to %d\n%s", got, z.Balance.Parts.Rounding.Minor, dump(tb.Rows))
	}
	kind, no := slices.Index(tb.Header, "Voucher Type"), slices.Index(tb.Header, "Voucher No")
	date, ref := slices.Index(tb.Header, "Date"), slices.Index(tb.Header, "Reference")
	sums, ended, about := map[string]int64{}, map[string]bool{}, map[string]string{}
	last := ""
	for _, r := range tb.Rows {
		key := r[kind] + " " + r[no]
		if key != last && ended[key] {
			t.Errorf("voucher %q's rows are not together", key)
		}
		if was, ok := about[key]; ok && was != r[date]+" "+r[ref] {
			t.Errorf("voucher %q is two: %q and %q", key, was, r[date]+" "+r[ref])
		}
		about[key] = r[date] + " " + r[ref]
		ended[last], last = true, key
		sums[key] += debitOf(t, tb, r)
	}
	for key, s := range sums {
		if s != 0 {
			t.Errorf("voucher %q is off by %d", key, s)
		}
	}
}

// ledgers is each ledger's debits less its credits over a ledger entries
// file, in minor units.
func ledgers(t *testing.T, tb Table) map[string]int64 {
	t.Helper()
	at := slices.Index(tb.Header, "Ledger")
	out := map[string]int64{}
	for _, r := range tb.Rows {
		out[r[at]] += debitOf(t, tb, r)
	}
	return out
}

// debitOf is a ledger row's debit, or less its credit.
func debitOf(t *testing.T, tb Table, r []string) int64 {
	t.Helper()
	dr, cr := slices.Index(tb.Header, "Debit"), slices.Index(tb.Header, "Credit")
	if (r[dr] == "") == (r[cr] == "") {
		t.Fatalf("a ledger row with both sides or neither: %v", r)
	}
	if r[dr] != "" {
		return minorOf(t, r[dr])
	}
	return -minorOf(t, r[cr])
}

// TestEveryShiftsFileAddsUp: scenarios a review named, each shift of each
// checked against its Z-report.
func TestEveryShiftsFileAddsUp(t *testing.T) {
	type scenario struct {
		name   string
		orders func(t *testing.T) [][]shift.StampedEvent
	}
	round := func(t *testing.T, n int64) *bill {
		b := &bill{t: t, taxes: gstCafe, cur: "INR"}
		b.add(order.OrderOpened{Channel: order.ChannelCounter, Currency: "INR", Covers: 1, OpenedBy: 3, Number: n, TradingDay: "2026-09-28",
			CashRoundingStep: 100, CashRoundingRule: "half_up"})
		b.line("Masala omelette", "996331", 1, 13000, 5000, false) // 136.50
		return b
	}
	for _, sc := range []scenario{
		{"a credit note refunded in the next shift", func(t *testing.T) [][]shift.StampedEvent {
			b := numbered(t, 21)
			latte := b.line("Latte", "996331", 2, 20000, 5000, false)
			card := b.settle(order.PaymentCard, "INV/26-27/000010")
			st := b.state()
			plan, err := order.PlanCredit(st, order.CreditRequest{Lines: []order.CreditItem{{LineID: latte, Qty: 1}}})
			if err != nil {
				t.Fatal(err)
			}
			b.add(order.CreditNoteIssued{CreditNo: "CN/26-27/000005", Series: "CN", AgainstInvoiceNo: "INV/26-27/000010", Reason: "cold", AuthorisedBy: 2,
				Lines: plan.Lines, Taxable: plan.Taxable, Tax: plan.Tax, Total: plan.Total, Components: plan.Components})
			refund := b.add(order.RefundIssued{Amount: plan.Total, AgainstPaymentID: card, Reason: "cold"})
			stampFrom(b.events, refund, 2)
			return [][]shift.StampedEvent{b.events}
		}},
		{"a payment voided after its invoice", func(t *testing.T) [][]shift.StampedEvent {
			b := round(t, 22)
			cash := b.pay(order.PaymentCash, 13700)
			b.add(order.InvoiceIssued{InvoiceNo: "INV/26-27/000011", Series: "INV"})
			b.add(order.PaymentVoided{PaymentID: cash, Reason: "counted wrong", AuthorisedBy: 2})
			return [][]shift.StampedEvent{b.events}
		}},
		{"yesterday's card voided, the bill paid in cash today", func(t *testing.T) [][]shift.StampedEvent {
			b := round(t, 23)
			card := b.pay(order.PaymentCard, 10000)
			voided := b.add(order.PaymentVoided{PaymentID: card, Reason: "wrong card", AuthorisedBy: 2})
			b.pay(order.PaymentCash, 13700)
			b.add(order.InvoiceIssued{InvoiceNo: "INV/26-27/000012", Series: "INV"})
			stampFrom(b.events, voided, 2)
			return [][]shift.StampedEvent{b.events}
		}},
		{"a deposit, then the rest in cash, rounded", func(t *testing.T) [][]shift.StampedEvent {
			b := round(t, 24)
			dep := b.pay(order.PaymentUPI, 5000)
			b.pay(order.PaymentCash, 8700)
			b.add(order.InvoiceIssued{InvoiceNo: "INV/26-27/000013", Series: "INV"})
			stampFrom(b.events, dep+1, 2)
			return [][]shift.StampedEvent{b.events}
		}},
	} {
		t.Run(sc.name, func(t *testing.T) {
			orders := sc.orders(t)
			for _, id := range []int64{1, 2} {
				addsUp(t, Input{ShiftID: id, Currency: "INR", Taxes: gstCafe, Location: kolkata, Staff: staff, Orders: orders})
			}
		})
	}
}

// TestARefundOfALaterShiftIsNotTheNotes: a credit note's row carries only
// the refunds made with it in its shift (a review's MEDIUM).
func TestARefundOfALaterShiftIsNotTheNotes(t *testing.T) {
	b := numbered(t, 25)
	latte := b.line("Latte", "996331", 2, 20000, 5000, false)
	card := b.settle(order.PaymentCard, "INV/26-27/000014")
	plan, err := order.PlanCredit(b.state(), order.CreditRequest{Lines: []order.CreditItem{{LineID: latte, Qty: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	b.add(order.CreditNoteIssued{CreditNo: "CN/26-27/000006", Series: "CN", AgainstInvoiceNo: "INV/26-27/000014", Reason: "cold", AuthorisedBy: 2,
		Lines: plan.Lines, Taxable: plan.Taxable, Tax: plan.Tax, Total: plan.Total, Components: plan.Components})
	refund := b.add(order.RefundIssued{Amount: plan.Total, AgainstPaymentID: card, Reason: "cold"})
	stampFrom(b.events, refund, 2)

	first := addsUp(t, Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Location: kolkata, Staff: staff, Orders: [][]shift.StampedEvent{b.events}})
	for _, r := range first.Sales.Rows {
		if r[2] == "Credit note" && r[13] != "" {
			t.Errorf("the credit note carries the next shift's refund: %v", r)
		}
	}
	second := addsUp(t, Input{ShiftID: 2, Currency: "INR", Taxes: gstCafe, Location: kolkata, Staff: staff, Orders: [][]shift.StampedEvent{b.events}})
	equalRows(t, "the next shift", beforeBuyer(t, second.Sales), [][]string{
		{"2026-09-28", "13:30", "Other", "#0025", "INV/26-27/000014", "counter", "Meera", "", "", "", "", "", "", "-210.00", "", "", "", ""},
	})
}

// TestAMoveFollowsItsOrder: a bill still open between two invoiced ones has
// its row where it is.
func TestAMoveFollowsItsOrder(t *testing.T) {
	in := gstDay(t)
	open := numbered(t, 26)
	open.line("Latte", "996331", 1, 20000, 5000, false)
	open.pay(order.PaymentCash, 5000)
	in.Orders = [][]shift.StampedEvent{in.Orders[0], open.events, in.Orders[1]}
	f := addsUp(t, in)
	var kinds []string
	for _, r := range f.Sales.Rows {
		kinds = append(kinds, r[2])
	}
	if want := []string{"Invoice", MoveOpen, "Invoice", "Credit note"}; !slices.Equal(kinds, want) {
		t.Errorf("rows = %v, want %v", kinds, want)
	}
}

// minorOf reads a Decimal cell back as minor units of a two-place currency.
func minorOf(t *testing.T, cell string) int64 {
	t.Helper()
	neg := strings.HasPrefix(cell, "-")
	whole, frac, _ := strings.Cut(strings.TrimPrefix(cell, "-"), ".")
	n, err := strconv.ParseInt(whole+frac, 10, 64)
	if err != nil {
		t.Fatalf("cell %q: %v", cell, err)
	}
	if neg {
		return -n
	}
	return n
}

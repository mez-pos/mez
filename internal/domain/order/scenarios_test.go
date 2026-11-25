package order

import (
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/domain/kitchen"
)

// figures is the money of an order in paise, for comparing a whole Totals at
// a glance. These scenarios run untaxed, so subtotal equals total; the taxed
// ones are in tax_scenarios_test.go.
type figures struct {
	gross, lineDisc, orderDisc, total int64
	paid, refunded, balance, tips     int64
	voided, comped                    int64
}

// checkDues asserts the invariant split-by-item relies on: the active lines'
// Due adds up to the bill's Total.
func checkDues(t *testing.T, s State) {
	t.Helper()
	var dues int64
	for _, l := range s.Lines {
		if l.Status != LineStatusActive && !l.Due.IsZero() {
			t.Errorf("line %d is %s but due %d", l.ID, l.Status, l.Due.Minor)
		}
		dues += l.Due.Minor
	}
	if dues != s.Totals.Total.Minor {
		t.Errorf("lines are due %d, the bill is %d", dues, s.Totals.Total.Minor)
	}
}

func checkFigures(t *testing.T, got Totals, want figures) {
	t.Helper()
	have := figures{
		gross: got.Gross.Minor, lineDisc: got.LineDiscounts.Minor, orderDisc: got.OrderDiscounts.Minor,
		total: got.Total.Minor, paid: got.Paid.Minor, refunded: got.Refunded.Minor,
		balance: got.BalanceDue.Minor, tips: got.Tips.Minor, voided: got.Voided.Minor, comped: got.Comped.Minor,
	}
	if have != want {
		t.Errorf("totals\n got: %+v\nwant: %+v", have, want)
	}
	if got.Tax != inr(0) || got.Subtotal != got.Total {
		t.Errorf("tax %+v and subtotal %+v: want zero tax and subtotal == total", got.Tax, got.Subtotal)
	}
	if got.NetPaid.Minor != got.Paid.Minor-got.Refunded.Minor {
		t.Errorf("net paid %d is not paid %d less refunded %d", got.NetPaid.Minor, got.Paid.Minor, got.Refunded.Minor)
	}
}

// scenarios are whole orders as a cafe or bar would produce them. Each is a
// full stream with the exact figures it must project to. Line IDs and payment
// IDs are the seq of the event that created them, so the comments count.
var scenarios = []struct {
	name     string
	payloads []Payload
	want     figures
	status   Status
	check    func(t *testing.T, s State)
}{
	{
		// "A GST bill, please": the guest's company goes on the bill before
		// it is paid, typed wrong the first time and put right (ADR-633).
		name: "a bill to the guest's company",
		payloads: []Payload{
			opened(),                     // 1
			coffee(2),                    // 2: 2 x 220.00
			BuyerSet{Name: "Acme Foods"}, // 3: the cashier's first go
			BuyerCleared{},               // 4: the guest pays for themselves after all
			BuyerSet{Name: "Acme Foods Pvt Ltd", Registration: "27AAACB1234C1ZF", Address: []string{"14 MG Road", "Pune 411001"}}, // 5: no
			pay(PaymentUPI, 44000), // 6
			InvoiceIssued{InvoiceNo: "NF/2026-27/000009", Series: "NF", TaxSnapshot: []byte(`{}`), Prices: &InvoicePrices{
				Total: inr(44000),
				Buyer: &Buyer{Name: "Acme Foods Pvt Ltd", Registration: "27AAACB1234C1ZF", Address: []string{"14 MG Road", "Pune 411001"}},
			}},
			closed,
		},
		want:   figures{gross: 44000, total: 44000, paid: 44000},
		status: StatusClosed,
		check: func(t *testing.T, s State) {
			if s.Buyer == nil || s.Buyer.Registration != "27AAACB1234C1ZF" || len(s.Invoices) != 1 || s.Invoices[0].Buyer == nil ||
				s.Invoices[0].Buyer.Name != "Acme Foods Pvt Ltd" {
				t.Errorf("the bill's buyer %+v, its invoice's %+v", s.Buyer, s.Invoices)
			}
		},
	},
	{
		name: "counter coffee paid in exact cash",
		payloads: []Payload{
			opened(),                // 1
			coffee(2),               // 2: 2 x 220.00
			pay(PaymentCash, 44000), // 3
			// A venue that prints a receipt only when asked (Phase 19 Task 9b).
			InvoiceIssued{InvoiceNo: "NF/2026-27/000001", Series: "NF", TaxSnapshot: []byte(`{}`), NoReceipt: true},
			closed,
			// The guest asks for it on the paid panel, after the sale closed.
			ReceiptPrinted{InvoiceNo: "NF/2026-27/000001"},
			// The guest comes back for a copy: after the close, no new number.
			InvoiceReprinted{InvoiceNo: "NF/2026-27/000001", Reason: "guest_copy", AuthorisedBy: 2},
		},
		want:   figures{gross: 44000, total: 44000, paid: 44000},
		status: StatusClosed,
		check: func(t *testing.T, s State) {
			if len(s.Invoices) != 1 || s.Invoices[0].InvoiceNo != "NF/2026-27/000001" || s.ClosedAt.IsZero() {
				t.Errorf("invoices %+v, closed at %v", s.Invoices, s.ClosedAt)
			}
			if s.Invoices[0].Reprints != 1 || !s.Invoices[0].ReceiptPrinted {
				t.Errorf("reprints = %d, want 1; receipt printed %v", s.Invoices[0].Reprints, s.Invoices[0].ReceiptPrinted)
			}
		},
	},
	{
		name: "table dinner fired by course, card with a tip",
		payloads: []Payload{
			OrderOpened{Channel: ChannelCounter, Currency: "INR", TableID: 4, Covers: 2, OpenedBy: 11},               // 1
			LineAdded{ItemID: 10, Name: "Tomato soup", Qty: 2, UnitPrice: inr(18000), Course: 1, Station: "kitchen"}, // 2: 360.00
			LineAdded{ItemID: 11, Name: "Penne arrabbiata", Qty: 1, UnitPrice: inr(42000), Course: 2, Station: "kitchen",
				Modifiers: []Modifier{{ModifierID: 3, Name: "Extra cheese", Price: inr(6000)}}}, // 3: 480.00
			LineAdded{ItemID: 12, Name: "Sula Shiraz, glass", Qty: 2, UnitPrice: inr(35000), Station: "bar"}, // 4: 700.00
			CourseFired{Course: 1},
			TicketSent{Station: "kitchen", LineIDs: []int64{2}},
			TicketSent{Station: "bar", LineIDs: []int64{4}},
			NoteAdded{Scope: ScopeLine, LineID: 3, Text: "no chilli"},
			CourseFired{Course: 2},
			TicketSent{Station: "kitchen", LineIDs: []int64{3}},
			// The bill brought to the table before the card (ADR-434).
			BillPrinted{Prices: InvoicePrices{Total: inr(154000)}},
			PaymentTendered{Method: PaymentCard, Amount: inr(154000), Tip: inr(15000), Reference: "AUTH 7731", TenderedBy: 11},
			invoiceNo("NF/2026-27/000002"),
			closed,
		},
		want:   figures{gross: 154000, total: 154000, paid: 154000, tips: 15000},
		status: StatusClosed,
		check: func(t *testing.T, s State) {
			for _, l := range s.Lines {
				if !l.Sent {
					t.Errorf("line %d was never marked sent", l.ID)
				}
			}
			if !s.Lines[0].CourseFired || !s.Lines[1].CourseFired || s.Lines[2].CourseFired {
				t.Errorf("course fired flags: %v %v %v, want true true false", s.Lines[0].CourseFired, s.Lines[1].CourseFired, s.Lines[2].CourseFired)
			}
			if len(s.Tickets) != 3 || len(s.FiredCourses) != 2 || len(s.Notes) != 1 || s.BillsPrinted != 1 {
				t.Errorf("tickets %d, fired courses %v, notes %d, bills %d", len(s.Tickets), s.FiredCourses, len(s.Notes), s.BillsPrinted)
			}
		},
	},
	{
		name: "split tender, cash and UPI",
		payloads: []Payload{
			opened(),
			item("Group brunch platter", 1, 100000), // 2
			pay(PaymentCash, 33334),                 // 3
			pay(PaymentUPI, 66666),                  // 4
			closed,
		},
		want:   figures{gross: 100000, total: 100000, paid: 100000},
		status: StatusClosed,
		check: func(t *testing.T, s State) {
			if len(s.Tenders) != 2 || s.Tenders[1].ID != 4 || s.Tenders[1].Method != PaymentUPI {
				t.Errorf("tenders = %+v", s.Tenders)
			}
		},
	},
	{
		name: "void before payment",
		payloads: []Payload{
			opened(),
			coffee(1),                          // 2: 220.00
			item("Almond croissant", 1, 18000), // 3: 180.00
			LineVoided{LineID: 3, ReasonCode: "out_of_stock", AuthorisedBy: 3},
			pay(PaymentCash, 22000),
			closed,
		},
		want:   figures{gross: 22000, total: 22000, paid: 22000, voided: 18000},
		status: StatusClosed,
		check: func(t *testing.T, s State) {
			l := s.Lines[1]
			if l.Status != LineStatusVoided || l.ReasonCode != "out_of_stock" || l.AuthorisedBy != 3 || !l.Net.IsZero() {
				t.Errorf("voided line = %+v", l)
			}
		},
	},
	{
		name: "void after payment, refunded before close",
		payloads: []Payload{
			opened(),
			coffee(1),                          // 2: 220.00
			item("Almond croissant", 1, 18000), // 3: 180.00
			pay(PaymentCard, 40000),            // 4
			LineVoided{LineID: 3, ReasonCode: "never_served", AuthorisedBy: 3},
			RefundIssued{Amount: inr(18000), AgainstPaymentID: 4, Reason: "croissant never served"},
			closed,
		},
		want:   figures{gross: 22000, total: 22000, paid: 40000, refunded: 18000, voided: 18000},
		status: StatusClosed,
		check: func(t *testing.T, s State) {
			tn := s.Tenders[0]
			if tn.Status != PaymentStatusCaptured || tn.Refunded != inr(18000) || s.Totals.NetPaid != inr(22000) {
				t.Errorf("tender %+v, net paid %+v", tn, s.Totals.NetPaid)
			}
		},
	},
	{
		name: "comp for a long wait",
		payloads: []Payload{
			opened(),
			item("Eggs Benedict", 1, 30000), // 2
			coffee(1),                       // 3
			LineComped{LineID: 3, ReasonCode: "long_wait", AuthorisedBy: 3},
			pay(PaymentCash, 30000),
			closed,
		},
		want:   figures{gross: 30000, total: 30000, paid: 30000, comped: 22000},
		status: StatusClosed,
		check: func(t *testing.T, s State) {
			if s.Lines[1].Status != LineStatusComped || s.Lines[1].Gross != inr(22000) {
				t.Errorf("comped line = %+v", s.Lines[1])
			}
		},
	},
	{
		// A reopen fixes a payment, never the sale: the invoice stands and no
		// second number is taken (ADR-083).
		name: "reopened to fix a reversed card payment",
		payloads: []Payload{
			opened(),
			coffee(1),               // 2
			pay(PaymentCard, 22000), // 3
			invoiceNo("NF/2026-27/000003"),
			closed,
			OrderReopened{Reason: "card reversed by the bank", AuthorisedBy: 3},
			PaymentVoided{PaymentID: 3, Reason: "reversed by the bank", AuthorisedBy: 3},
			pay(PaymentUPI, 22000), // 8
			closed,
		},
		want:   figures{gross: 22000, total: 22000, paid: 22000},
		status: StatusClosed,
		check: func(t *testing.T, s State) {
			if s.Reopens != 1 || len(s.Invoices) != 1 || s.LastSeq != 9 || s.Tenders[0].Status != PaymentStatusVoided {
				t.Errorf("reopens %d, invoices %+v, last seq %d, tender %s", s.Reopens, s.Invoices, s.LastSeq, s.Tenders[0].Status)
			}
		},
	},
	{
		// The invoice stands at 780.00; the credit note says 180.00 of it
		// came back (ADR-083). The bill stays closed throughout.
		name: "partial refund after close, by credit note",
		payloads: []Payload{
			opened(),
			LineAdded{Name: "Tomato soup", Qty: 2, UnitPrice: inr(18000), Station: "kitchen"},      // 2: 360.00
			LineAdded{Name: "Penne arrabbiata", Qty: 1, UnitPrice: inr(42000), Station: "kitchen"}, // 3: 420.00
			pay(PaymentCard, 78000), // 4
			invoiceNo("NF/2026-27/000005"),
			closed,
			CreditNoteIssued{
				CreditNo: "CN/2026-27/000001", Series: "CN", AgainstInvoiceNo: "NF/2026-27/000005",
				Reason: "one soup served cold", AuthorisedBy: 3,
				Lines:   []CreditLine{{LineID: 2, Name: "Tomato soup", Qty: 1, Taxable: inr(18000), Tax: inr(0), Amount: inr(18000)}},
				Taxable: inr(18000), Tax: inr(0), Total: inr(18000),
			},
			RefundIssued{Amount: inr(18000), AgainstPaymentID: 4, Reason: "soup served cold"},
		},
		want:   figures{gross: 78000, total: 78000, paid: 78000, refunded: 18000},
		status: StatusClosed,
		check: func(t *testing.T, s State) {
			if s.Tenders[0].Status != PaymentStatusCaptured || s.Tenders[0].Refunded != inr(18000) {
				t.Errorf("tender after a partial refund = %+v", s.Tenders[0])
			}
			if s.Totals.Credited != inr(18000) || len(s.Invoices) != 1 || s.Reopens != 0 {
				t.Errorf("credited %d, invoices %+v, reopens %d", s.Totals.Credited.Minor, s.Invoices, s.Reopens)
			}
		},
	},
	{
		name: "declined card voided, paid by UPI",
		payloads: []Payload{
			opened(),
			item("Sourdough loaf", 1, 50000), // 2
			pay(PaymentCard, 50000),          // 3
			PaymentVoided{PaymentID: 3, Reason: "card declined after capture", AuthorisedBy: 3},
			pay(PaymentUPI, 50000), // 5
			closed,
		},
		want:   figures{gross: 50000, total: 50000, paid: 50000},
		status: StatusClosed,
		check: func(t *testing.T, s State) {
			if s.Tenders[0].Status != PaymentStatusVoided || s.Tenders[0].VoidReason == "" || s.Tenders[1].Status != PaymentStatusCaptured {
				t.Errorf("tenders = %+v", s.Tenders)
			}
		},
	},
	{
		name: "line and order discounts round half to even",
		payloads: []Payload{
			opened(),
			item("Macaron", 3, 3350),   // 2: 100.50
			item("Gift box", 1, 12345), // 3: 123.45
			pct(ScopeLine, 2, 1500),    // 15% of 100.50 = 15.075 -> 15.08
			pct(ScopeLine, 3, 1000),    // 10% of 123.45 = 12.345 -> 12.34
			pct(ScopeOrder, 0, 1000),   // 10% of 196.53 = 19.653 -> 19.65
			off(ScopeOrder, 0, 500),    // 5.00 off
			pay(PaymentCard, 17188),
			closed,
		},
		want:   figures{gross: 22395, lineDisc: 2742, orderDisc: 2465, total: 17188, paid: 17188},
		status: StatusClosed,
		check: func(t *testing.T, s State) {
			values := []int64{}
			for _, d := range s.Discounts {
				values = append(values, d.Value.Minor)
			}
			want := []int64{1508, 1234, 1965, 500}
			if len(values) != len(want) {
				t.Fatalf("discount values %v, want %v", values, want)
			}
			for i := range want {
				if values[i] != want[i] {
					t.Errorf("discount values %v, want %v", values, want)
					break
				}
			}
		},
	},
	{
		// ADR-373: a 200.00 discount on a 220.00 order, then the guest takes
		// one item back. Voiding it would leave the discount worth more
		// than the bill, so the discount comes off first, and the bill is
		// what was sold: one coffee, paid in full.
		name: "a discount taken off again frees the order",
		payloads: []Payload{
			opened(),
			coffee(1),                 // 2: 220.00
			coffee(1),                 // 3: 220.00
			off(ScopeOrder, 0, 20000), // 4: 200.00 off
			DiscountRemoved{Seq: 4, Reason: "entered_in_error", AuthorisedBy: 3},
			void(3),
			pay(PaymentCash, 22000),
			closed,
		},
		want:   figures{gross: 22000, orderDisc: 0, total: 22000, paid: 22000, voided: 22000},
		status: StatusClosed,
		check: func(t *testing.T, s State) {
			if len(s.Discounts) != 1 || !s.Discounts[0].Removed || !s.Discounts[0].Value.IsZero() {
				t.Errorf("discounts = %+v, want the one, removed and worth nothing", s.Discounts)
			}
		},
	},
	{
		name: "quantity changes carry a percentage discount",
		payloads: []Payload{
			opened(),
			item("Iced latte", 2, 25000),              // 2: 500.00
			pct(ScopeLine, 2, 1000),                   // 10%
			LineQtyChanged{LineID: 2, From: 2, To: 4}, // 1000.00, 100.00 off
			LineQtyChanged{LineID: 2, From: 4, To: 3}, // 750.00, 75.00 off
			pay(PaymentCash, 67500),
			closed,
		},
		want:   figures{gross: 75000, lineDisc: 7500, total: 67500, paid: 67500},
		status: StatusClosed,
		check: func(t *testing.T, s State) {
			if l := s.Lines[0]; l.Qty != 3 || l.Discount != inr(7500) || l.Net != inr(67500) {
				t.Errorf("line = %+v", l)
			}
		},
	},
	{
		name: "QR guest order comped in full closes at zero",
		payloads: []Payload{
			OrderOpened{Channel: ChannelQRTable, Currency: "INR", TableID: 9, Covers: 1}, // a guest, no staff
			item("Masala chai", 1, 15000), // 2
			LineComped{LineID: 2, ReasonCode: "birthday", AuthorisedBy: 3},
			closed,
		},
		want:   figures{comped: 15000},
		status: StatusClosed,
		check: func(t *testing.T, s State) {
			if s.OpenedBy != 0 || len(s.Tenders) != 0 {
				t.Errorf("opened by %d with %d tenders, want a guest and none", s.OpenedBy, len(s.Tenders))
			}
		},
	},
	{
		name: "open tab mid-service, part paid",
		payloads: []Payload{
			opened(),
			item("Kingfisher pint", 3, 32000), // 2: 960.00
			pay(PaymentCash, 50000),
			item("Fries", 1, 19000), // 4
		},
		want:   figures{gross: 115000, total: 115000, paid: 50000, balance: 65000},
		status: StatusSettling,
	},
	{
		name: "a party moves to the window, grows over two more tables, then lets one go",
		payloads: []Payload{
			OrderOpened{Channel: ChannelCounter, Currency: "INR", TableID: 4, Covers: 6, OpenedBy: 11},
			item("Thali", 2, 30000), // 2: 600.00
			OrderTableChanged{From: 4, To: 7},
			TablesJoined{Tables: []int64{8, 9}},
			item("Thali", 2, 30000), // 5
			TablesParted{Tables: []int64{9}},
			// Two friends came with the second round (ADR-644).
			CoversChanged{From: 6, To: 8},
			pay(PaymentCash, 120000),
			closed,
		},
		want:   figures{gross: 120000, total: 120000, paid: 120000},
		status: StatusClosed,
		check: func(t *testing.T, s State) {
			if s.TableID != 7 || len(s.Joined) != 1 || s.Joined[0] != 8 {
				t.Errorf("tables = %d + %v, want 7 + [8]", s.TableID, s.Joined)
			}
			if s.Covers != 8 {
				t.Errorf("covers = %d, want the 8 it closed with", s.Covers)
			}
		},
	},
	{
		// ADR-644: friends at T7 push their table up to T4's. Their order,
		// #0143, joins T4's bill and ends: nothing sold on it, nothing owed.
		name: "a party joins the next table's bill, and its own order ends",
		payloads: []Payload{
			OrderOpened{Channel: ChannelCounter, Currency: "INR", TableID: 7, Covers: 2, OpenedBy: 11},
			item("Filter coffee", 2, 6000),                  // 2
			item("Cortado", 1, 20000),                       // 3: rung up by mistake
			TicketSent{Station: "bar", LineIDs: []int64{2}}, // 4
			void(3),
			OrderJoinedInto{Order: "ord_STAYS001", Number: 142},
			NoteAdded{Scope: ScopeOrder, Text: "with table 4 now"},
		},
		want:   figures{voided: 20000},
		status: StatusClosed,
		check: func(t *testing.T, s State) {
			if s.JoinedInto == nil || s.JoinedInto.Number != 142 || len(s.Moved) != 1 || len(s.Tickets) != 0 {
				t.Errorf("joined into %+v, moved %+v, %d tickets", s.JoinedInto, s.Moved, len(s.Tickets))
			}
			if len(s.Lines) != 1 || s.Lines[0].Status != LineStatusVoided {
				t.Errorf("lines left = %+v, want the voided cortado alone", s.Lines)
			}
		},
	},
	{
		// The other side of it: T4's bill takes #0143 in, its coffees with
		// the ticket already at the bar, T7 and its two guests, and is paid
		// once.
		name: "a bill takes the next table's order in, and is paid once",
		payloads: []Payload{
			OrderOpened{Channel: ChannelCounter, Currency: "INR", TableID: 4, Covers: 2, OpenedBy: 11},
			item("Masala chai", 2, 4000), // 2: 80.00
			OrderTookIn{Order: "ord_GOES0001", Number: 143},
			LineCarried{LineAdded: item("Filter coffee", 2, 6000), FromOrder: "ord_GOES0001", FromLine: 2},                                                     // 4: 120.00
			TicketCarried{Station: "bar", LineIDs: []int64{4}, FromOrder: "ord_GOES0001", FromSeq: 4, SentAt: testAt, SentBy: 11, Status: kitchen.TicketFired}, // 5
			TablesJoined{Tables: []int64{7}},
			CoversChanged{From: 2, To: 4},
			TicketBumped{TicketSeq: 5, Station: "bar"},
			pay(PaymentCash, 20000),
			closed,
		},
		want:   figures{gross: 20000, total: 20000, paid: 20000},
		status: StatusClosed,
		check: func(t *testing.T, s State) {
			if s.Covers != 4 || len(s.Joined) != 1 || s.Joined[0] != 7 {
				t.Errorf("covers %d, joined %v; want 4 guests over T4 and T7", s.Covers, s.Joined)
			}
			if len(s.TookIn) != 1 || s.Lines[1].CarriedFrom.Order != "ord_GOES0001" || !s.Lines[1].Sent {
				t.Errorf("took in %+v, the carried line %+v", s.TookIn, s.Lines[1])
			}
			if s.Tickets[0].Status != kitchen.TicketReady {
				t.Errorf("the carried ticket is %s, want ready: the bar bumped it on this bill", s.Tickets[0].Status)
			}
		},
	},
	{
		name: "paid at the counter, the coffee bumped after, recalled, bumped again",
		payloads: []Payload{
			opened(),
			coffee(1), // 2
			TicketSent{Station: "bar", LineIDs: []int64{2}}, // 3
			pay(PaymentUPI, 22000),
			closed,
			TicketBumped{TicketSeq: 3, Station: "bar"},
			TicketRecalled{TicketSeq: 3, Station: "bar"},
			// The ticket lost after the bill, printed again: paper only (ADR-467).
			TicketReprinted{TicketSeq: 3, Station: "bar"},
			TicketStarted{TicketSeq: 3, Station: "bar"},
			// The coffee done ahead of its ticket, after the bill: the kitchen's own (ADR-449).
			TicketLineDone{TicketSeq: 3, Station: "bar", LineID: 2, Done: true},
			TicketBumped{TicketSeq: 3, Station: "bar"},
			// Served after the bill, by mistake, back on the pass, and served (ADR-452).
			TicketServed{TicketSeq: 3, Station: "bar", Served: true},
			TicketServed{TicketSeq: 3, Station: "bar", Served: false},
			TicketServed{TicketSeq: 3, Station: "bar", Served: true},
		},
		want:   figures{gross: 22000, total: 22000, paid: 22000},
		status: StatusClosed,
		check: func(t *testing.T, s State) {
			if tk := s.Tickets[0]; tk.Status != kitchen.TicketCollected || tk.ReadyAt.IsZero() || tk.StartedAt.IsZero() || tk.ServedAt.IsZero() {
				t.Errorf("ticket = %+v", tk)
			}
			if !s.Lines[0].Done {
				t.Errorf("the coffee done: %+v", s.Lines[0])
			}
		},
	},
	{
		name: "held while the guest finds a friend, resumed, a note on hold",
		payloads: []Payload{
			opened(),
			coffee(1), // 2: 220.00
			OrderHeld{},
			NoteAdded{Scope: ScopeOrder, Text: "back in five"},
			OrderResumed{},
			coffee(1), // 6
			pay(PaymentCash, 44000),
			closed,
		},
		want:   figures{gross: 44000, total: 44000, paid: 44000},
		status: StatusClosed,
	},
	{
		name: "guest changes their milk before the coffee is made",
		payloads: []Payload{
			opened(),
			LineAdded{ItemID: 5, Name: "Flat white", Qty: 2, UnitPrice: inr(21000), Course: 1, Station: "bar",
				Modifiers: []Modifier{{ModifierID: 3, Name: "Dairy", Price: inr(0)}}}, // 2: 420.00
			LineModified{LineID: 2,
				From: []Modifier{{ModifierID: 3, Name: "Dairy", Price: inr(0)}},
				To:   []Modifier{{ModifierID: 4, Name: "Oat", Price: inr(5000)}}}, // 2 x 260.00
			TicketSent{Station: "bar", LineIDs: []int64{2}},
			pay(PaymentUPI, 52000),
			closed,
		},
		want:   figures{gross: 52000, total: 52000, paid: 52000},
		status: StatusClosed,
		check: func(t *testing.T, s State) {
			if m := s.Lines[0].Modifiers; len(m) != 1 || m[0].Name != "Oat" {
				t.Errorf("the ticket went out with %+v, want oat", m)
			}
		},
	},
}

func TestScenarios(t *testing.T) {
	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			s := mustProject(t, sc.payloads...)
			checkFigures(t, s.Totals, sc.want)
			checkDues(t, s)
			if s.Status != sc.status {
				t.Errorf("status = %q, want %q", s.Status, sc.status)
			}
			if s.LastSeq != int64(len(sc.payloads)) {
				t.Errorf("last seq = %d, want %d", s.LastSeq, len(sc.payloads))
			}
			if sc.check != nil {
				sc.check(t, s)
			}
		})
	}
}

// TestScenariosCoverEveryType keeps the scenarios honest: every event type
// this build knows must appear in at least one realistic order.
func TestScenariosCoverEveryType(t *testing.T) {
	seen := map[Type]bool{}
	for _, sc := range scenarios {
		for _, p := range sc.payloads {
			seen[p.EventType()] = true
		}
	}
	for _, typ := range Types() {
		if !seen[typ] {
			t.Errorf("no scenario uses %q", typ)
		}
	}
	if len(scenarios) < 10 {
		t.Errorf("%d scenarios; phase 03 asks for at least ten", len(scenarios))
	}
}

// TestCashRoundsOnceAtTheEnd (ADR-377): with a step of fifty paise, cash
// pays the balance rounded to it, the difference is Rounding, and the bill
// is settled; card pays to the paisa and is never rounded; a bill with no
// step is as it always was.
func TestCashRoundsOnceAtTheEnd(t *testing.T) {
	rounding := opened()
	rounding.CashRoundingStep = 50
	base := []Payload{rounding, item("Vada", 1, 10125)} // 101.25

	s := mustProject(t, base...)
	wantCash, err := inr(10125).RoundToNearest(50)
	if err != nil {
		t.Fatal(err)
	}
	if s.Totals.BalanceDue != inr(10125) || s.Totals.CashDue != wantCash || !s.Totals.Rounding.IsZero() {
		t.Fatalf("before paying: due %v, cash due %v, rounding %v", s.Totals.BalanceDue, s.Totals.CashDue, s.Totals.Rounding)
	}

	// Cash pays the rounded amount: settled, with the difference as rounding.
	s = mustProject(t, append(base, pay(PaymentCash, wantCash.Minor))...)
	if !s.Totals.BalanceDue.IsZero() || s.Totals.Rounding.Minor != wantCash.Minor-10125 || s.Status != StatusSettling {
		t.Fatalf("cash of %v: due %v, rounding %v, %s", wantCash, s.Totals.BalanceDue, s.Totals.Rounding, s.Status)
	}
	// What was paid is the total plus the rounding.
	if paid := s.Totals.Paid.Minor; paid != s.Totals.Total.Minor+s.Totals.Rounding.Minor {
		t.Errorf("paid %d, total %d, rounding %d", paid, s.Totals.Total.Minor, s.Totals.Rounding.Minor)
	}

	// Cash of the exact balance is still taken, and rounds nothing.
	s = mustProject(t, append(base, pay(PaymentCash, 10125))...)
	if !s.Totals.BalanceDue.IsZero() || !s.Totals.Rounding.IsZero() {
		t.Errorf("exact cash: due %v, rounding %v", s.Totals.BalanceDue, s.Totals.Rounding)
	}

	// Card may not pay the rounded amount when it is over the balance.
	if wantCash.Minor > 10125 {
		if _, err := Project(stream(append(base, pay(PaymentCard, wantCash.Minor))...), untaxed); !errors.Is(err, ErrOverTender) {
			t.Errorf("card over the balance: %v, want %v", err, ErrOverTender)
		}
	}

	// Cash short of the rounded amount by any other sum writes nothing off:
	// 101.49 rounds to 101.50, and 101.01 in cash leaves 48 paise due.
	short := opened()
	short.CashRoundingStep = 50
	s = mustProject(t, short, item("Vada", 1, 10149), pay(PaymentCash, 10101))
	if s.Totals.BalanceDue != inr(48) || !s.Totals.Rounding.IsZero() || s.Status != StatusSettling {
		t.Errorf("cash short by 48: due %v, rounding %v, %s", s.Totals.BalanceDue, s.Totals.Rounding, s.Status)
	}
	// And card finishing a bill that cash started is never rounded.
	s = mustProject(t, short, item("Vada", 1, 10149), pay(PaymentCash, 5000), pay(PaymentCard, 5149))
	if !s.Totals.BalanceDue.IsZero() || !s.Totals.Rounding.IsZero() {
		t.Errorf("cash then card to the paisa: due %v, rounding %v", s.Totals.BalanceDue, s.Totals.Rounding)
	}
	// Cash finishing what card started rounds what cash owed.
	s = mustProject(t, short, item("Vada", 1, 10149), pay(PaymentCard, 5000), pay(PaymentCash, 5150))
	if !s.Totals.BalanceDue.IsZero() || s.Totals.Rounding != inr(1) {
		t.Errorf("card then rounded cash: due %v, rounding %v", s.Totals.BalanceDue, s.Totals.Rounding)
	}

	// No step: nothing changes.
	plain := mustProject(t, opened(), item("Vada", 1, 10125))
	if plain.Totals.CashDue != inr(10125) || !plain.Totals.Rounding.IsZero() {
		t.Errorf("no step: cash due %v, rounding %v", plain.Totals.CashDue, plain.Totals.Rounding)
	}
}

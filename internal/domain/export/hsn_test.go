package export

import (
	"errors"
	"slices"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// The month's HSN summary is GSTR-1's Table 12 (Phase 20 Task 40a,
// ADR-680): by HSN or SAC and rate, B2B apart from B2C, net of credit
// notes. A service (a SAC, 99...) is "NA" with no quantity; goods are
// counted in units.
func TestTheHSNSummary(t *testing.T) {
	in := gstDay(t)
	// A third bill to a registered buyer: a cake and a coffee, invoiced to Acme.
	c := newBill(t, gstCafe, "INR", order.ChannelCounter)
	c.line("Carrot cake", "1905", 2, 15000, 18000, false)
	c.line("Filter coffee", "996331", 1, 6000, 5000, false)
	c.billTo(acme)
	c.settleNamed(order.PaymentCard, "INV/26-27/000003")
	in.Orders = append(in.Orders, c.events)

	got, err := HSNSummary(in)
	if err != nil {
		t.Fatal(err)
	}
	wantHeader := []string{
		"Supplies to", "HSN/SAC", "Description", "UQC", "Total quantity", "Total value", "Rate", "Taxable value",
		"Integrated tax", "Central tax", "State/UT tax", "Cess",
	}
	if !slices.Equal(got.Header, wantHeader) {
		t.Errorf("header = %q", got.Header)
	}
	want := [][]string{
		// Acme's: 2 cakes at 150 at 18%, a coffee at 60 at 5%.
		{"B2B", "1905", "", "NOS", "2", "354.00", "18%", "300.00", "0.00", "27.00", "27.00", "0.00"},
		{"B2B", "996331", "", "NA", "0", "63.00", "5%", "60.00", "0.00", "1.50", "1.50", "0.00"},
		// The rest: a cake at 135 after its discount; coffee 120 and lattes 400, less the latte credited, 200.
		{"B2C", "1905", "", "NOS", "1", "159.30", "18%", "135.00", "0.00", "12.15", "12.15", "0.00"},
		{"B2C", "996331", "", "NA", "0", "336.00", "5%", "320.00", "0.00", "8.00", "8.00", "0.00"},
	}
	if !slices.EqualFunc(got.Rows, want, slices.Equal[[]string]) {
		t.Errorf("rows =\n%q\nwant\n%q", got.Rows, want)
	}
}

// A good's quantity nets its credit notes: two cakes sold and one credited is one.
func TestTheHSNSummaryNetsAGoodsQuantity(t *testing.T) {
	a := newBill(t, gstCafe, "INR", order.ChannelCounter)
	cake := a.line("Carrot cake", "1905", 2, 15000, 18000, false)
	pay := a.settle(order.PaymentCash, "INV/26-27/000001")
	a.credit(cake, 1, pay, "CN/26-27/000001")
	got, err := HSNSummary(Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, TaxProfile: "gst_in", Location: kolkata, Staff: staff,
		Orders: [][]shift.StampedEvent{a.events}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Rows) != 1 || got.Rows[0][4] != "1" || got.Rows[0][7] != "150.00" {
		t.Errorf("rows = %q, want one cake worth 150.00", got.Rows)
	}
}

// An HSN summary is a GST return's: a venue not under GST has none.
func TestNoHSNSummaryWithoutGST(t *testing.T) {
	in := gstDay(t)
	in.TaxProfile = "vat_generic"
	if _, err := HSNSummary(in); !errors.Is(err, ErrNotGST) {
		t.Errorf("err = %v, want ErrNotGST", err)
	}
}

// The edges (ADR-680): a credit by amount takes off value and tax and no
// units; a line with no HSN is said so, never a blank code; a 0% line is a
// row of its own; and a credit note in a later month than its sale leaves
// that month a negative row, net as the return reads it.
func TestTheHSNSummaryEdges(t *testing.T) {
	a := newBill(t, gstCafe, "INR", order.ChannelCounter)
	a.line("Carrot cake", "1905", 2, 15000, 18000, false)
	a.line("House bread", "", 1, 5000, 0, true) // exempt, and no code given
	a.line("Banana", "080390", 3, 1000, 0, false)
	pay := a.settle(order.PaymentCash, "INV/26-27/000001")
	st := a.state()
	back := a.m(5900)
	plan, err := order.PlanCredit(st, order.CreditRequest{Amount: &back})
	if err != nil {
		t.Fatal(err)
	}
	a.add(order.CreditNoteIssued{
		CreditNo: "CN/26-27/000001", Series: "CN", AgainstInvoiceNo: "INV/26-27/000001", Reason: "goodwill", AuthorisedBy: 2,
		Lines: plan.Lines, Taxable: plan.Taxable, Tax: plan.Tax, Total: plan.Total, Components: plan.Components,
	})
	a.add(order.RefundIssued{Amount: plan.Total, AgainstPaymentID: pay, Reason: "goodwill"})
	in := Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, TaxProfile: "gst_in", Location: kolkata, Staff: staff, Orders: [][]shift.StampedEvent{a.events}}

	got, err := HSNSummary(in)
	if err != nil {
		t.Fatal(err)
	}
	byCode := map[string][]string{}
	for _, r := range got.Rows {
		byCode[r[1]] = r
	}
	if r := byCode["1905"]; r == nil || r[4] != "2" {
		t.Errorf("the cakes after a credit by amount: %q, want still 2", r)
	}
	if r := byCode["Not set"]; r == nil || r[3] != "NOS" || r[4] != "1" {
		t.Errorf("the line with no HSN: %q, want it said Not set", r)
	}
	if r := byCode["080390"]; r == nil || r[6] != "0%" || r[4] != "3" {
		t.Errorf("the 0%% line: %q", r)
	}
	if _, blank := byCode[""]; blank {
		t.Errorf("a blank code in %q", got.Rows)
	}

	// The credit note a month later: that month has it alone, negative.
	for i := range a.events {
		if _, ok := a.events[i].Event.Payload.(order.CreditNoteIssued); ok {
			a.events[i].Event.At = at.AddDate(0, 1, 0)
		}
	}
	later := in
	later.Orders = [][]shift.StampedEvent{a.events}
	later.From, later.To = at.AddDate(0, 1, -5), at.AddDate(0, 2, 0)
	next, err := HSNSummary(later)
	if err != nil {
		t.Fatal(err)
	}
	if len(next.Rows) == 0 {
		t.Fatal("the later month has no rows")
	}
	for _, r := range next.Rows {
		if r[5] == "" || r[5][0] != '-' {
			t.Errorf("a credit-only month's row %q, want its value negative", r)
		}
	}
}

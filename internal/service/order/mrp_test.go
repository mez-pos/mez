package order

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// water is a bottle at its printed MRP: 18% GST inside its price, rung as
// its tax class says (ADR-683, ADR-684).
func water(qty int64) AddLine {
	return AddLine{ItemID: 3, Name: "Water 1l", Qty: qty, UnitPrice: inr(2000), Station: "bar", TaxRate: 18000, HSN: "2201", PriceIncludesTax: true}
}

// TestAnMRPLineIsSoldAtItsMRP: at the fixture's cafe, which adds GST on top,
// two coffees at 40.00 and a bottle of water at its MRP of 20.00. The coffee
// is due 84.00 with its 5%, the water 20.00 with its 18% inside: 104.00.
// Paid, the invoice keeps the water's mark and the bill as charged, and the
// order read back from the database is the same.
func TestAnMRPLineIsSoldAtItsMRP(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()
	m := cashier("")
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, m, id, coffee(2)))
	added := must(t)(s.AddLine(ctx, m, id, water(1)))

	tot := added.State.Totals
	// The water: 2000 / 1.18 is 1695, CGST 152.55 so 153, SGST the same,
	// taxable 1694. The coffees: 8000 and 2.00 each of CGST and SGST.
	if tot.Subtotal != inr(10000) || tot.Taxable != inr(9694) || tot.Tax != inr(706) || tot.Total != inr(10400) {
		t.Fatalf("totals: subtotal %d, taxable %d, tax %d, total %d; want 10000, 9694, 706, 10400",
			tot.Subtotal.Minor, tot.Taxable.Minor, tot.Tax.Minor, tot.Total.Minor)
	}
	if l := added.State.Lines; l[0].Due != inr(8400) || l[1].Due != inr(2000) || !l[1].PriceIncludesTax {
		t.Fatalf("lines: %+v", l)
	}

	paid := must(t)(s.TenderPayment(ctx, m, id, TenderPayment{Method: order.PaymentUPI, Amount: inr(10400)}))
	if len(paid.Events) != 2 || paid.Events[1].Type != order.TypeInvoiceIssued {
		t.Fatalf("paying appended %+v", paid.Events)
	}
	issued := paid.Events[1].Payload.(order.InvoiceIssued)
	var snapshot tax.TaxResult
	if err := json.Unmarshal(issued.TaxSnapshot, &snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.Total != inr(10400) || snapshot.Lines[0].IncludesTax || !snapshot.Lines[1].IncludesTax || snapshot.Lines[1].Taxable != inr(1694) {
		t.Errorf("the invoice's tax: %+v", snapshot)
	}
	if p := issued.Prices; p == nil || p.Total != inr(10400) || p.Lines[0].PriceIncludesTax || !p.Lines[1].PriceIncludesTax {
		t.Errorf("the invoice's prices: %+v", issued.Prices)
	}

	read, err := s.Order(ctx, 1, id)
	if err != nil || !reflect.DeepEqual(read.State, paid.State) {
		t.Errorf("the order read back differs from the last result: %v", err)
	}
	if !read.State.Lines[1].PriceIncludesTax {
		t.Error("the stored line lost its word")
	}
}

// TestAnInvoiceMarksNoLineWherePricesHoldTheirTax: under inclusive pricing
// every price holds its tax, so the engine marks nothing and the paper says
// nothing of the water (ADR-685).
func TestAnInvoiceMarksNoLineWherePricesHoldTheirTax(t *testing.T) {
	st := order.State{
		Lines: []order.Line{
			{ID: 2, Name: "Filter coffee", Qty: 1, Status: order.LineStatusActive, PriceIncludesTax: false},
			{ID: 3, Name: "Water 1l", Qty: 1, Status: order.LineStatusActive, PriceIncludesTax: true},
		},
		TaxDetail: tax.TaxResult{Pricing: tax.Inclusive, Lines: []tax.LineTax{{LineID: 2}, {LineID: 3}}},
	}
	for _, l := range pricesOf(st, order.InvoiceSeller{}).Lines {
		if l.PriceIncludesTax {
			t.Errorf("line %d marked on a bill whose prices all hold their tax", l.LineID)
		}
	}
	// Marked by the engine, it is said.
	st.TaxDetail = tax.TaxResult{Pricing: tax.Exclusive, Lines: []tax.LineTax{{LineID: 2}, {LineID: 3, IncludesTax: true}}}
	if got := pricesOf(st, order.InvoiceSeller{}).Lines; got[0].PriceIncludesTax || !got[1].PriceIncludesTax {
		t.Errorf("marked %v and %v, want the water alone", got[0].PriceIncludesTax, got[1].PriceIncludesTax)
	}
}

package zreport

import (
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// TestAZReportTakesAnMRPLinesBackedOutValue (ADR-685): at a cafe that adds
// GST on top, a cappuccino at 60.00 and 5%, and two bottles of water at
// their MRP of 20.00 with 18% inside, 103.00 in cash; one bottle credited.
// The day's sales are what was charged, 103.00, not 110.20; the tax is the
// tax the invoice holds, the waters' backed out of their price; and the
// rates say, net of the credit, one water at 16.94 and 1.53 of each.
func TestAZReportTakesAnMRPLinesBackedOutValue(t *testing.T) {
	a := newBill(t, 1, order.ChannelCounter, 3)
	a.line(1, "Cappuccino", 1, 6000, gst5)
	water := a.add(order.LineAdded{ItemID: 9, Name: "Water 1l", Qty: 2, UnitPrice: inr(2000), Station: "bar", TaxRate: gst18, HSN: "2201", PriceIncludesTax: true})
	a.add(order.PaymentTendered{Method: order.PaymentCash, Amount: inr(10300), Tip: inr(0), TenderedBy: 3})
	a.invoice("INV/26-27/000001")
	cn := a.credit(water, 1)
	if cn.Total != inr(2000) || cn.Tax != inr(304) {
		t.Fatalf("the water's credit: %d with %d of tax, want 2000 with 304", cn.Total.Minor, cn.Tax.Minor)
	}

	r, err := build(t, Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Orders: [][]shift.StampedEvent{a.events}, Categories: menu})
	if err != nil {
		t.Fatal(err)
	}
	// Taxable: 60.00 and the waters' 33.90; tax 3.00 and 6.10.
	want := Sales{
		Bills: 1, Gross: inr(10000), Discounts: inr(0), Net: inr(10000),
		Taxable: inr(9390), Tax: inr(910), Total: inr(10300), NetOfCredits: inr(8300),
		Covers: 2,
	}
	if r.Sales != want {
		t.Errorf("sales = %+v\n want %+v", r.Sales, want)
	}
	wantTax := []TaxLine{
		{Name: "CGST", Rate: 2500, Taxable: inr(6000), Amount: inr(150)},
		{Name: "SGST", Rate: 2500, Taxable: inr(6000), Amount: inr(150)},
		{Name: "CGST", Rate: 9000, Taxable: inr(1694), Amount: inr(153)},
		{Name: "SGST", Rate: 9000, Taxable: inr(1694), Amount: inr(153)},
	}
	if !equalSlices(r.Taxes, wantTax) {
		t.Errorf("taxes = %+v\n want %+v", r.Taxes, wantTax)
	}
}

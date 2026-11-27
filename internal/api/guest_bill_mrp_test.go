package api

import (
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// TestTheGuestsBillAddsUpWithAnMRPLine (ADR-686): at a cafe that adds GST
// on top, a coffee at 60.00 and 5% and a bottle of water at its MRP of
// 20.00 with 18% inside. The guest's bill carries the taxable value the
// rows add up from, 76.94 and 6.06 of tax to 83.00, and marks the water.
func TestTheGuestsBillAddsUpWithAnMRPLine(t *testing.T) {
	inr := func(m int64) money.Amount { return money.Amount{Minor: m, Currency: "INR"} }
	at := time.Date(2026, 11, 27, 13, 0, 0, 0, time.UTC)
	taxes := order.Taxes{Profile: tax.GST{}, Venue: tax.VenueContext{Currency: "INR", Pricing: tax.Exclusive, GSTIN: "29ABCDE1234F1ZW", StateCode: "29"}}
	events := []order.Event{
		order.NewEvent(1, at, 7, 3, order.OrderOpened{Channel: order.ChannelQRTable, Currency: "INR", TableID: 4, Covers: 2}),
		order.NewEvent(2, at, 7, 3, order.LineAdded{Name: "Cappuccino", Qty: 1, UnitPrice: inr(6000), Station: "bar", TaxRate: 5000, HSN: "996331", Modifiers: []order.Modifier{}}),
		order.NewEvent(3, at, 7, 3, order.LineAdded{Name: "Water 1l", Qty: 1, UnitPrice: inr(2000), Station: "bar", TaxRate: 18000, HSN: "2201", PriceIncludesTax: true, Modifiers: []order.Modifier{}}),
	}
	st, err := order.Project(events, taxes)
	if err != nil {
		t.Fatal(err)
	}
	out, err := toGuestBillResponse(svcorder.Result{PublicID: "ord_MRPBILL1", State: st})
	if err != nil {
		t.Fatal(err)
	}
	if out.Items != inr(8000) || out.Taxable != inr(7694) || out.Total != inr(8300) || out.TaxIncluded {
		t.Errorf("items %d, taxable %d, total %d, tax included %v; want 8000, 7694, 8300, false",
			out.Items.Minor, out.Taxable.Minor, out.Total.Minor, out.TaxIncluded)
	}
	var taxSum int64
	for _, c := range out.Taxes {
		taxSum += c.Amount.Minor
	}
	if out.Taxable.Minor+taxSum != out.Total.Minor {
		t.Errorf("the rows come to %d + %d, the bill is %d", out.Taxable.Minor, taxSum, out.Total.Minor)
	}
	if len(out.Lines) != 2 || out.Lines[0].PriceIncludesTax || !out.Lines[1].PriceIncludesTax {
		t.Errorf("lines = %+v, want the water alone marked", out.Lines)
	}

	// The water voided: no line is marked, and the bill is an ordinary one,
	// its taxable value its subtotal.
	voided := append(append([]order.Event{}, events...), order.NewEvent(4, at, 7, 3, order.LineVoided{LineID: 3, ReasonCode: order.ReasonEnteredInError, AuthorisedBy: 7}))
	if st, err = order.Project(voided, taxes); err != nil {
		t.Fatal(err)
	}
	if out, err = toGuestBillResponse(svcorder.Result{PublicID: "ord_MRPBILL1", State: st}); err != nil {
		t.Fatal(err)
	}
	for _, l := range out.Lines {
		if l.PriceIncludesTax {
			t.Errorf("a line marked with the water voided: %+v", out.Lines)
		}
	}
	if out.Taxable != inr(6000) || out.Total != inr(6300) {
		t.Errorf("the water voided: taxable %d, total %d; want 6000, 6300", out.Taxable.Minor, out.Total.Minor)
	}

	// Under inclusive pricing every price holds its tax: nothing is marked,
	// and the bill is 80.00.
	inclusive := taxes
	inclusive.Venue.Pricing = tax.Inclusive
	if st, err = order.Project(events, inclusive); err != nil {
		t.Fatal(err)
	}
	if out, err = toGuestBillResponse(svcorder.Result{PublicID: "ord_MRPBILL1", State: st}); err != nil {
		t.Fatal(err)
	}
	if out.Lines[0].PriceIncludesTax || out.Lines[1].PriceIncludesTax || !out.TaxIncluded || out.Total != inr(8000) {
		t.Errorf("inclusive pricing: lines %+v, tax included %v, total %d", out.Lines, out.TaxIncluded, out.Total.Minor)
	}
}

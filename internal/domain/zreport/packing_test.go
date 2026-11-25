package zreport

import (
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// Packing on the report (ADR-627, ADR-632): a takeaway's dishes are sold at
// their price to take away, so every row has the packing in it and adds up
// as ever, and one line says how much of the gross it was.

// away opens an order with no table, a takeaway, and adds two cold coffees at
// 120.00, 10.00 each to pack, and a tea with no packing.
func away(t *testing.T, packing int64) *bill {
	b := &bill{t: t, shift: 1}
	b.as(3, order.OrderOpened{Channel: order.ChannelCounter, Currency: "INR", Service: order.ServiceTakeaway, OpenedBy: 3})
	b.add(order.LineAdded{ItemID: 1, Name: "Cold coffee", Qty: 2, UnitPrice: inr(12000), Packing: inr(packing), Station: "bar", TaxRate: 5000, HSN: "996331"})
	b.line(2, "Tea", 1, 4000, 5000)
	return b
}

func settle(b *bill, no string) {
	b.add(order.PaymentTendered{Method: order.PaymentCard, Amount: b.state().Totals.BalanceDue, Tip: inr(0), TenderedBy: 3})
	b.invoice(no)
}

func TestPackingIsSaidOnTheReport(t *testing.T) {
	// A takeaway with packing: 2 x 130.00 and a tea at 40.00, 300.00 and 15.00 of tax.
	a := away(t, 1000)
	settle(a, "INV/26-27/000001")
	// The same dishes at a table: the line carries its packing and is not charged it.
	b := newBill(t, 1, order.ChannelCounter, 3)
	b.add(order.LineAdded{ItemID: 1, Name: "Cold coffee", Qty: 2, UnitPrice: inr(12000), Packing: inr(1000), Station: "bar", TaxRate: 5000, HSN: "996331"})
	settle(b, "INV/26-27/000002")
	// A takeaway of a dish with none.
	c := away(t, 0)
	settle(c, "INV/26-27/000003")

	r, err := build(t, Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Orders: [][]shift.StampedEvent{a.events, b.events, c.events}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Packing.Count != 1 || r.Packing.Amount != inr(2000) {
		t.Errorf("packing = %+v, want one bill and 20.00", r.Packing)
	}
	// 300.00 + 240.00 + 280.00: the packing is in the gross, and added to nothing.
	if r.Sales.Gross != inr(82000) || r.Sales.Total != inr(86100) {
		t.Errorf("gross %s, total %s, want 820.00 and 861.00", r.Sales.Gross, r.Sales.Total)
	}
	// The dish's row has its packing in it, so the rows add up to the sales as ever.
	var rows int64
	for _, g := range r.ByItem {
		rows += g.Gross.Minor
		if g.Name == "Cold coffee" && (g.Qty != 6 || g.Gross != inr(74000)) {
			t.Errorf("cold coffee's row = %+v, want 6 for 740.00", g)
		}
	}
	if rows != r.Sales.Gross.Minor {
		t.Errorf("the dishes' rows come to %d, the gross is %d", rows, r.Sales.Gross.Minor)
	}
}

func TestADayWithNoPackingSaysNone(t *testing.T) {
	c := away(t, 0)
	settle(c, "INV/26-27/000001")
	r, err := build(t, Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Orders: [][]shift.StampedEvent{c.events}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Packing.Count != 0 || r.Packing.Amount != inr(0) {
		t.Errorf("packing = %+v, want none, at zero in the venue's currency", r.Packing)
	}
	empty, err := build(t, Input{ShiftID: 1, Currency: "INR"})
	if err != nil || empty.Packing.Amount != inr(0) {
		t.Errorf("an empty shift's packing = %+v, %v", empty.Packing, err)
	}
}

// A discount is taken off the price to take away; the packing line stays
// the packing as priced, as the gross stays the gross.
func TestPackingOnADiscountedBillIsAsPriced(t *testing.T) {
	a := away(t, 1000)
	a.add(order.DiscountApplied{Scope: order.ScopeOrder, Kind: order.DiscountPercent, BasisPoints: 1000, Reason: "staff"})
	settle(a, "INV/26-27/000001")
	r, err := build(t, Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Orders: [][]shift.StampedEvent{a.events}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Packing.Amount != inr(2000) || r.Sales.Gross != inr(30000) || r.Sales.Discounts != inr(3000) {
		t.Errorf("packing %s, gross %s, discounts %s; want 20.00, 300.00, 30.00", r.Packing.Amount, r.Sales.Gross, r.Sales.Discounts)
	}
}

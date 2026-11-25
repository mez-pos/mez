package zreport

import (
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// Two parties joined into one bill are counted once (Phase 20 Task 37c,
// ADR-644, 12): the bill that stays is one bill, with the guests of both
// and every dish, sold as its invoice is issued. The order that went is no
// bill, no sale and no guests; a dish voided on it before the join and a
// dish comped on it are counted where they were done, and the comp is not
// counted again on the bill that carries it.
func TestAJoinIsCountedOnce(t *testing.T) {
	seated := func(table, covers int64) *bill {
		b := &bill{t: t, shift: 1}
		b.as(3, order.OrderOpened{Channel: order.ChannelCounter, Currency: "INR", TableID: table, Covers: covers, OpenedBy: 3})
		return b
	}
	espresso := order.LineAdded{ItemID: 2, Name: "Espresso", Qty: 2, UnitPrice: inr(12000), Station: "bar", TaxRate: gst5, HSN: "996331"}
	cappuccino := order.LineAdded{ItemID: 4, Name: "Cappuccino", Qty: 1, UnitPrice: inr(19000), Station: "bar", TaxRate: gst5, HSN: "996331"}

	// The order that goes, at table 7: two espressos, a cappuccino comped
	// for a birthday, and a third espresso a manager took off.
	goes := seated(7, 2)
	esp := goes.add(espresso)
	capp := goes.add(cappuccino)
	wrong := goes.line(2, "Espresso", 1, 12000, gst5)
	goes.as(2, order.LineComped{LineID: capp, ReasonCode: "birthday", AuthorisedBy: 2})
	goes.as(2, order.LineVoided{LineID: wrong, ReasonCode: "wrong_item", AuthorisedBy: 2})
	goes.add(order.OrderJoinedInto{Order: "ord_STAYS001", Number: 1})

	// The bill that stays, at table 4: a latte of its own, then the other
	// order's dishes, its guests, and one payment.
	stays := seated(4, 2)
	stays.line(3, "Latte", 1, 20000, gst5)
	stays.add(order.OrderTookIn{Order: "ord_GOES0001", Number: 2})
	stays.add(order.LineCarried{LineAdded: espresso, FromOrder: "ord_GOES0001", FromLine: esp})
	stays.add(order.LineCarried{LineAdded: cappuccino, FromOrder: "ord_GOES0001", FromLine: capp, Comp: &order.CarriedComp{ReasonCode: "birthday", AuthorisedBy: 2}})
	stays.add(order.TablesJoined{Tables: []int64{7}})
	stays.add(order.CoversChanged{From: 2, To: 4})
	// Latte 200.00 and two espressos 240.00: 440.00, and 5% on top, 22.00.
	stays.add(order.PaymentTendered{Method: order.PaymentUPI, Amount: inr(46200), Tip: inr(0), TenderedBy: 3})
	stays.invoice("INV/26-27/000001")

	r, err := build(t, Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Orders: [][]shift.StampedEvent{goes.events, stays.events}, Categories: menu})
	if err != nil {
		t.Fatal(err)
	}
	want := Sales{
		Bills: 1, Covers: 4,
		Gross: inr(44000), Discounts: inr(0), Net: inr(44000), Taxable: inr(44000), Tax: inr(2200), Total: inr(46200), NetOfCredits: inr(46200),
	}
	if r.Sales != want {
		t.Errorf("sales = %+v\n want %+v", r.Sales, want)
	}
	if r.Comps.Count != 1 || r.Comps.Amount != inr(19000) {
		t.Errorf("comps = %+v, want the one cappuccino, 190.00, counted where it was given", r.Comps)
	}
	if r.Voids.Count != 1 || r.Voids.Amount != inr(12000) {
		t.Errorf("voids = %+v, want the one espresso, 120.00; a dish carried to another bill is no void", r.Voids)
	}
	if r.Invoices.Count != 1 {
		t.Errorf("invoices = %+v, want one", r.Invoices)
	}

	// The order that went, alone in a shift: nothing sold, nobody counted.
	alone, err := build(t, Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Orders: [][]shift.StampedEvent{goes.events}, Categories: menu})
	if err != nil {
		t.Fatal(err)
	}
	if alone.Sales.Bills != 0 || alone.Sales.Covers != 0 || alone.Sales.Total != inr(0) || alone.Sales.Gross != inr(0) {
		t.Errorf("the order that went, alone: sales = %+v, want none", alone.Sales)
	}
}

// A comp given in one shift on an order that joins another's bill in the
// next is that first shift's comp, and the sale is the second's: each is
// counted in the shift its own event was stamped with, and once.
func TestAJoinAcrossAShiftIsCountedWhereEachThingHappened(t *testing.T) {
	cappuccino := order.LineAdded{ItemID: 4, Name: "Cappuccino", Qty: 1, UnitPrice: inr(19000), Station: "bar", TaxRate: gst5, HSN: "996331"}
	espresso := order.LineAdded{ItemID: 2, Name: "Espresso", Qty: 1, UnitPrice: inr(12000), Station: "bar", TaxRate: gst5, HSN: "996331"}

	goes := &bill{t: t, shift: 1}
	goes.as(3, order.OrderOpened{Channel: order.ChannelCounter, Currency: "INR", TableID: 7, Covers: 2, OpenedBy: 3})
	capp := goes.add(cappuccino)
	esp := goes.add(espresso)
	goes.as(2, order.LineComped{LineID: capp, ReasonCode: "birthday", AuthorisedBy: 2})
	goes.in(2).add(order.OrderJoinedInto{Order: "ord_STAYS001", Number: 1})

	stays := &bill{t: t, shift: 2}
	stays.as(3, order.OrderOpened{Channel: order.ChannelCounter, Currency: "INR", TableID: 4, Covers: 2, OpenedBy: 3})
	stays.add(order.OrderTookIn{Order: "ord_GOES0001", Number: 2})
	stays.add(order.LineCarried{LineAdded: cappuccino, FromOrder: "ord_GOES0001", FromLine: capp, Comp: &order.CarriedComp{ReasonCode: "birthday", AuthorisedBy: 2}})
	stays.add(order.LineCarried{LineAdded: espresso, FromOrder: "ord_GOES0001", FromLine: esp})
	stays.add(order.CoversChanged{From: 2, To: 4})
	stays.add(order.PaymentTendered{Method: order.PaymentUPI, Amount: inr(12600), Tip: inr(0), TenderedBy: 3})
	stays.invoice("INV/26-27/000001")

	orders := [][]shift.StampedEvent{goes.events, stays.events}
	first, err := build(t, Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Orders: orders, Categories: menu})
	if err != nil {
		t.Fatal(err)
	}
	second, err := build(t, Input{ShiftID: 2, Currency: "INR", Taxes: gstCafe, Orders: orders, Categories: menu})
	if err != nil {
		t.Fatal(err)
	}
	if first.Comps.Count != 1 || first.Comps.Amount != inr(19000) || first.Sales.Bills != 0 || first.Sales.Covers != 0 {
		t.Errorf("the first shift: comps %+v, sales %+v; want the comp and no sale", first.Comps, first.Sales)
	}
	if second.Comps.Count != 0 || second.Sales.Bills != 1 || second.Sales.Covers != 4 || second.Sales.Total != inr(12600) {
		t.Errorf("the second shift: comps %+v, sales %+v; want no comp, and one bill of four for 126.00", second.Comps, second.Sales)
	}
}

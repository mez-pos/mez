package export

import (
	"slices"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// mrpDay is one bill at a cafe that adds GST on top (ADR-683): a cappuccino
// at 60.00 and 5%, and two bottles of water at their MRP of 20.00 with 18%
// inside, 103.00 in cash; then one bottle credited, 20.00 back.
//
// The waters: 4000 / 1.18 is 3389.83, so 3390; CGST 9% of it 305.1, so
// 305, SGST the same; taxable 4000 - 610 = 3390. One credited carries half
// of each, 152.5 so 152: 20.00, 3.04 of tax, 16.96 taxable. What is left
// is one water as if sold alone: 16.94 and 1.53 of each.
func mrpDay(t *testing.T) Input {
	a := newBill(t, gstCafe, "INR", order.ChannelCounter)
	a.line("Cappuccino", "996331", 1, 6000, 5000, false)
	water := a.add(order.LineAdded{ItemID: 2, Name: "Water 1l", Qty: 2, UnitPrice: a.m(2000), Station: "bar", TaxRate: 18000, HSN: "2201", PriceIncludesTax: true})
	if total := a.state().Totals.Total; total != a.m(10300) {
		t.Fatalf("the bill is %d, want 103.00: 63.00 and the waters at their MRP", total.Minor)
	}
	pay := a.settle(order.PaymentCash, "INV/26-27/000001")
	a.credit(water, 1, pay, "CN/26-27/000001")
	return Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, TaxProfile: "gst_in", Location: kolkata, Staff: staff, Orders: [][]shift.StampedEvent{a.events}}
}

// TestTheFilesTakeAnMRPLinesBackedOutValue (ADR-685): the register, the
// HSN summary and the B2C summary read what the invoice and the credit note
// hold, so a water at its MRP is in them at its value with the tax backed
// out, never at its price, and its tax is the tax inside the price.
func TestTheFilesTakeAnMRPLinesBackedOutValue(t *testing.T) {
	in := mrpDay(t)
	f, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}
	equalRows(t, "register", beforeBuyer(t, f.Register), [][]string{
		{"INV/26-27/000001", "2026-09-28", "29", "996331", "5%", "60.00", "1.50", "1.50", "0.00", "103.00", "63.00"},
		{"INV/26-27/000001", "2026-09-28", "29", "2201", "18%", "33.90", "3.05", "3.05", "0.00", "103.00", "40.00"},
		{"CN/26-27/000001", "2026-09-28", "29", "2201", "18%", "-16.96", "-1.52", "-1.52", "0.00", "-20.00", "-20.00"},
	})

	hsn, err := HSNSummary(in)
	if err != nil {
		t.Fatal(err)
	}
	wantHSN := [][]string{
		{"B2C", "2201", "", "NOS", "1", "20.00", "18%", "16.94", "0.00", "1.53", "1.53", "0.00"},
		{"B2C", "996331", "", "NA", "0", "63.00", "5%", "60.00", "0.00", "1.50", "1.50", "0.00"},
	}
	if !slices.EqualFunc(hsn.Rows, wantHSN, slices.Equal[[]string]) {
		t.Errorf("HSN summary rows =\n%q\nwant\n%q", hsn.Rows, wantHSN)
	}

	b2c, err := B2CSummary(in)
	if err != nil {
		t.Fatal(err)
	}
	wantB2C := [][]string{
		{"OE", "29-Karnataka", "5%", "60.00", "0.00", "1.50", "1.50", "0.00", ""},
		{"OE", "29-Karnataka", "18%", "16.94", "0.00", "1.53", "1.53", "0.00", ""},
	}
	if !slices.EqualFunc(b2c.Rows, wantB2C, slices.Equal[[]string]) {
		t.Errorf("B2C summary rows =\n%q\nwant\n%q", b2c.Rows, wantB2C)
	}
}

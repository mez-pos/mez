package export

import (
	"errors"
	"slices"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// The month's B2C summary is GSTR-1's Table 7 (Phase 20 Task 40b,
// ADR-681): sales to buyers with no GSTIN, net of their credit notes, by
// place of supply and rate. A registered buyer's bill is B2B, not here; a
// 0% line is nil-rated, Table 8, not here either.
func TestTheB2CSummary(t *testing.T) {
	in := gstDay(t)
	c := newBill(t, gstCafe, "INR", order.ChannelCounter)
	c.line("Carrot cake", "1905", 2, 15000, 18000, false)
	c.billTo(acme)
	c.settleNamed(order.PaymentCard, "INV/26-27/000003")
	d := newBill(t, gstCafe, "INR", order.ChannelCounter)
	d.line("Banana", "080390", 3, 1000, 0, false)
	d.settle(order.PaymentCash, "INV/26-27/000004")
	in.Orders = append(in.Orders, c.events, d.events)

	got, err := B2CSummary(in)
	if err != nil {
		t.Fatal(err)
	}
	wantHeader := []string{"Type", "Place of supply", "Rate", "Taxable value", "Integrated tax", "Central tax", "State/UT tax", "Cess", "E-commerce GSTIN"}
	if !slices.Equal(got.Header, wantHeader) {
		t.Errorf("header = %q", got.Header)
	}
	want := [][]string{
		// Coffee 120 and lattes 400, less the latte credited, 200: 320 at 5%.
		{"OE", "29-Karnataka", "5%", "320.00", "0.00", "8.00", "8.00", "0.00", ""},
		// The cake after its discount; Acme's two cakes are B2B, not here.
		{"OE", "29-Karnataka", "18%", "135.00", "0.00", "12.15", "12.15", "0.00", ""},
	}
	if !slices.EqualFunc(got.Rows, want, slices.Equal[[]string]) {
		t.Errorf("rows =\n%q\nwant\n%q", got.Rows, want)
	}
}

func TestNoB2CSummaryWithoutGST(t *testing.T) {
	in := gstDay(t)
	in.TaxProfile = "gst_in_composition"
	if _, err := B2CSummary(in); !errors.Is(err, ErrNotGST) {
		t.Errorf("a composition dealer's: err = %v, want ErrNotGST", err)
	}
}

// Left out (ADR-681): an order through a delivery app, taxed in its
// operator's hands; a credit note to a registered buyer, as its invoice is.
// And a bill's place is where it was when it opened, not where the venue is
// now: a bill opened in Maharashtra stays 27-Maharashtra.
func TestTheB2CSummarysEdges(t *testing.T) {
	app := newBill(t, gstCafe, "INR", order.ChannelAggregator)
	app.line("Filter coffee", "996331", 1, 6000, 5000, false)
	app.settle(order.PaymentOther, "INV/26-27/000001")

	acmes := newBill(t, gstCafe, "INR", order.ChannelCounter)
	cake := acmes.line("Carrot cake", "1905", 2, 15000, 18000, false)
	acmes.billTo(acme)
	paid := acmes.settleNamed(order.PaymentCard, "INV/26-27/000002")
	acmes.creditNamed(cake, 1, paid, "CN/26-27/000001")

	mumbai := order.Taxes{Profile: gstCafe.Profile, Venue: gstCafe.Venue}
	mumbai.Venue.StateCode, mumbai.Venue.GSTIN = "27", "27ABCDE1234F1ZW"
	moved := &bill{t: t, taxes: mumbai, cur: "INR"}
	moved.add(order.OrderOpened{Channel: order.ChannelCounter, Currency: "INR", Covers: 1, OpenedBy: 3,
		Taxes: &order.TaxSnapshot{Profile: "gst_in", Currency: "INR", Pricing: mumbai.Venue.Pricing, GSTIN: "27ABCDE1234F1ZW", StateCode: "27"}})
	moved.line("Filter coffee", "996331", 1, 6000, 5000, false)
	moved.settle(order.PaymentCash, "INV/26-27/000003")

	got, err := B2CSummary(Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, TaxProfile: "gst_in", Location: kolkata, Staff: staff,
		Orders: [][]shift.StampedEvent{app.events, acmes.events, moved.events}})
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{{"OE", "27-Maharashtra", "5%", "60.00", "0.00", "1.50", "1.50", "0.00", ""}}
	if !slices.EqualFunc(got.Rows, want, slices.Equal[[]string]) {
		t.Errorf("rows =\n%q\nwant the Mumbai bill alone\n%q", got.Rows, want)
	}
}

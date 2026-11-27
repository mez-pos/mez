package order

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/payment"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// mrp is goods at a printed MRP: 18% GST inside the price, on a bill that
// may add tax on top of everything else (ADR-683).
func mrp(name string, qty, unitMinor int64) LineAdded {
	l := dish18(name, qty, unitMinor)
	l.HSN, l.PriceIncludesTax = "2201", true
	return l
}

func dues(s State) []int64 {
	out := make([]int64, len(s.Lines))
	for i, l := range s.Lines {
		out[i] = l.Due.Minor
	}
	return out
}

// TestAMixedBillAddsTaxOnlyWhereThePriceHasNone: a cappuccino at 60.00 plus
// 5%, and a bottle of water at its MRP of 20.00 with 18% inside, at a cafe
// that adds tax on top. The coffee is due 63.00, the water 20.00: never
// 23.60. A discount comes off before tax, as on any line, and the water's
// tax is backed out of what it is left at.
func TestAMixedBillAddsTaxOnlyWhereThePriceHasNone(t *testing.T) {
	cases := []struct {
		name     string
		discount []Payload
		want     taxedFigures
		taxes    []int64
		dues     []int64
	}{
		{
			// The water: 2000 / 1.18 is 1695, CGST 152.55 so 153, SGST
			// the same; taxable 1694. Taxable 7694 + tax 606 = 83.00.
			name:  "as rung",
			want:  taxedFigures{subtotal: 8000, taxable: 7694, tax: 606, total: 8300, balance: 8300},
			taxes: []int64{300, 306},
			dues:  []int64{6300, 2000},
		},
		{
			// 10.00 off the order, spread 7.50 and 2.50: the coffee at
			// 52.50, CGST 131.25 so 131; the water at 17.50, 1750 / 1.18 is
			// 1483, CGST 133.47 so 133, taxable 1750 - 266 = 1484.
			name:     "10.00 off the order",
			discount: []Payload{off(ScopeOrder, 0, 1000)},
			want:     taxedFigures{subtotal: 7000, taxable: 6734, tax: 528, total: 7262, balance: 7262},
			taxes:    []int64{262, 266},
			dues:     []int64{5512, 1750},
		},
		{
			// 5.00 off the water: 1500 / 1.18 is 1271, CGST 114.39 so 114,
			// taxable 1500 - 228 = 1272. The coffee as rung.
			name:     "5.00 off the water",
			discount: []Payload{off(ScopeLine, 3, 500)},
			want:     taxedFigures{subtotal: 7500, taxable: 7272, tax: 528, total: 7800, balance: 7800},
			taxes:    []int64{300, 228},
			dues:     []int64{6300, 1500},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			bill := append([]Payload{opened(), dish("Cappuccino", 1, 6000), mrp("Water 1l", 1, 2000)}, c.discount...)
			s := projectTaxed(t, gstCafe(tax.Exclusive), bill...)
			checkTaxed(t, s.Totals, c.want)
			if got := lineTaxes(s); !reflect.DeepEqual(got, c.taxes) {
				t.Errorf("line taxes %v, want %v", got, c.taxes)
			}
			if got := dues(s); !reflect.DeepEqual(got, c.dues) {
				t.Errorf("line dues %v, want %v", got, c.dues)
			}
			if lt := s.TaxDetail.Lines; lt[0].IncludesTax || !lt[1].IncludesTax {
				t.Errorf("the invoice's snapshot marks %v and %v, want only the water", lt[0].IncludesTax, lt[1].IncludesTax)
			}
		})
	}
}

// TestAnMRPLineAddsNoTaxToAQuote: what the lines add, as a guest's cart or
// a table's request says it (ADR-386), counts no tax on top for goods whose
// price holds theirs.
func TestAnMRPLineAddsNoTaxToAQuote(t *testing.T) {
	at := time.Date(2026, 11, 27, 13, 0, 0, 0, time.UTC)
	rise, err := RiseOf(nil, []LineAdded{dish("Cappuccino", 1, 6000), mrp("Water 1l", 2, 2000)}, gstCafe(tax.Exclusive), "INR", 4, at)
	if err != nil {
		t.Fatal(err)
	}
	if rise.Dishes != inr(10000) || rise.Tax != inr(300) || rise.Total != inr(10300) {
		t.Errorf("the rise: dishes %d, tax %d, total %d; want 10000, 300, 10300", rise.Dishes.Minor, rise.Tax.Minor, rise.Total.Minor)
	}
}

// TestAMixedBillSplitsByItem: each pays the line they had as it is due, the
// water at its MRP, and the bill closes at nothing.
func TestAMixedBillSplitsByItem(t *testing.T) {
	taxes := gstCafe(tax.Exclusive)
	bill := []Payload{opened(), dish("Cappuccino", 1, 6000), mrp("Water 1l", 1, 2000)}
	s := projectTaxed(t, taxes, bill...)
	split, err := payment.ByItem(s.Totals.Total, 2, []payment.Item{
		{LineID: 2, Amount: s.Lines[0].Due, Payers: []int{0}},
		{LineID: 3, Amount: s.Lines[1].Due, Payers: []int{1}},
	})
	if err != nil {
		t.Fatalf("ByItem: %v", err)
	}
	if split.Shares[0].Amount != inr(6300) || split.Shares[1].Amount != inr(2000) {
		t.Errorf("shares %d and %d, want 6300 and 2000", split.Shares[0].Amount.Minor, split.Shares[1].Amount.Minor)
	}
	for _, sh := range split.Shares {
		bill = append(bill, pay(PaymentUPI, sh.Amount.Minor))
	}
	s = projectTaxed(t, taxes, append(bill, closed)...)
	if s.Status != StatusClosed || !s.Totals.BalanceDue.IsZero() {
		t.Errorf("status %q, balance %d: the split did not settle the bill", s.Status, s.Totals.BalanceDue.Minor)
	}
}

// TestCreditingTheMRPLine: the water given back is its MRP, with the tax
// the invoice backed out of it, CGST and SGST alike; a part of the bill by
// amount takes the water's share at what it was due.
func TestCreditingTheMRPLine(t *testing.T) {
	s := projectTaxed(t, gstCafe(tax.Exclusive), paidBill(gstCafe(tax.Exclusive), dish("Cappuccino", 1, 6000), mrp("Water 1l", 1, 2000))...)

	water := plan(t, s, units(3, 1))
	evenGST(t, "the water", water)
	if water.Total != inr(2000) || water.Tax != inr(306) || water.Taxable != inr(1694) {
		t.Errorf("the water's credit: total %d, tax %d, taxable %d; want 2000, 306, 1694", water.Total.Minor, water.Tax.Minor, water.Taxable.Minor)
	}
	want := []tax.ComponentTotal{
		{Name: "CGST", Rate: 9000, Taxable: inr(1694), Amount: inr(153)},
		{Name: "SGST", Rate: 9000, Taxable: inr(1694), Amount: inr(153)},
	}
	if !reflect.DeepEqual(water.Components, want) {
		t.Errorf("the water's summary %+v, want %+v", water.Components, want)
	}
	// The note says what its invoice said of the line (ADR-685).
	if !water.Lines[0].PriceIncludesTax {
		t.Error("the water's credit does not say its price held its tax")
	}

	// 83.00 less 20.75 back, spread over 63.00 and 20.00: 15.75 and 5.00.
	part := plan(t, s, amountOf(2075))
	evenGST(t, "a part by amount", part)
	if len(part.Lines) != 2 || part.Lines[0].Amount != inr(1575) || part.Lines[1].Amount != inr(500) {
		t.Fatalf("a part by amount: %+v, want 1575 and 500", part.Lines)
	}
	// A quarter of the water: CGST 153 x 500 / 2000 is 38.25, so 38, and
	// SGST the same.
	if part.Lines[1].Tax != inr(76) {
		t.Errorf("a quarter of the water carries tax %d, want 76", part.Lines[1].Tax.Minor)
	}
	if part.Lines[0].PriceIncludesTax || !part.Lines[1].PriceIncludesTax {
		t.Errorf("a part by amount marks %v and %v, want the water alone", part.Lines[0].PriceIncludesTax, part.Lines[1].PriceIncludesTax)
	}
}

// TestAnMRPLineIsTaxedOnTopUnderUSSalesTax: US sales tax is always added at
// the till, so a line's word that its price holds its tax changes nothing
// there, and the line is due its price and its tax.
func TestAnMRPLineIsTaxedOnTopUnderUSSalesTax(t *testing.T) {
	usd := func(m int64) money.Amount { return money.Amount{Minor: m, Currency: "USD"} }
	taxes := Taxes{Profile: tax.USSalesTax{}, Venue: tax.VenueContext{Currency: "USD", Pricing: tax.Exclusive,
		Jurisdiction: []tax.Component{{Name: "New York", Rate: 8875}}}}
	// 2.00 at 8.875%: 17.75 cents, so 18.
	s := projectTaxed(t, taxes,
		OrderOpened{Channel: ChannelCounter, Currency: "USD", Covers: 1},
		LineAdded{Name: "Water", Qty: 1, UnitPrice: usd(200), PriceIncludesTax: true},
	)
	checkTaxed(t, s.Totals, taxedFigures{subtotal: 200, taxable: 200, tax: 18, total: 218, balance: 218})
	if s.Lines[0].Due != usd(218) || s.TaxDetail.Lines[0].IncludesTax {
		t.Errorf("due %d, marked %v: want 218, unmarked", s.Lines[0].Due.Minor, s.TaxDetail.Lines[0].IncludesTax)
	}
}

// TestAPriceThatIncludesTaxIsStored: a line's word goes into its stored
// event and comes back, and the bill projected from the stored stream is the
// same; a line stored before has no word and reads back as before.
func TestAPriceThatIncludesTaxIsStored(t *testing.T) {
	raw, err := json.Marshal(mrp("Water 1l", 1, 2000))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"price_includes_tax":true`) {
		t.Fatalf("stored as %s", raw)
	}
	back, err := DecodePayload(TypeLineAdded, raw)
	if err != nil {
		t.Fatal(err)
	}
	if l, ok := back.(LineAdded); !ok || !l.PriceIncludesTax {
		t.Errorf("read back as %+v", back)
	}
	plain, err := json.Marshal(dish("Cappuccino", 1, 6000))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(plain), "price_includes_tax") {
		t.Errorf("a dish's line is stored with the word: %s", plain)
	}

	// The whole stream through JSON, as the database keeps it.
	events := stream(opened(), dish("Cappuccino", 1, 6000), mrp("Water 1l", 1, 2000))
	stored, err := json.Marshal(events)
	if err != nil {
		t.Fatal(err)
	}
	var read []Event
	if err := json.Unmarshal(stored, &read); err != nil {
		t.Fatal(err)
	}
	s, err := Project(read, gstCafe(tax.Exclusive))
	if err != nil {
		t.Fatal(err)
	}
	if s.Totals.Total != inr(8300) || !s.Lines[1].PriceIncludesTax || s.Lines[0].PriceIncludesTax {
		t.Errorf("projected from the stored stream: total %d, lines %+v", s.Totals.Total.Minor, s.Lines)
	}

	// The invoice's snapshot keeps the mark, and one from before reads
	// back unmarked.
	snap, err := json.Marshal(s.TaxDetail)
	if err != nil {
		t.Fatal(err)
	}
	var res tax.TaxResult
	if err := json.Unmarshal(snap, &res); err != nil || !reflect.DeepEqual(res, s.TaxDetail) {
		t.Errorf("the snapshot changed in a round trip: %v\n%s", err, snap)
	}
	var old tax.LineTax
	if err := json.Unmarshal([]byte(`{"line_id":3,"rate":18000,"taxable":{"minor":1694,"currency":"INR"},"components":[],"tax":{"minor":306,"currency":"INR"},"total":{"minor":2000,"currency":"INR"}}`), &old); err != nil || old.IncludesTax {
		t.Errorf("a line from before reads back as %+v, %v", old, err)
	}
}

// TestALineCarriedKeepsItsPriceThatIncludesTax: a bill that takes another
// order in carries each line as it was rung (ADR-644), its tax facts all.
func TestALineCarriedKeepsItsPriceThatIncludesTax(t *testing.T) {
	c := carriedLine(Line{ID: 3, Name: "Water 1l", Qty: 1, UnitPrice: inr(2000), TaxRate: 18000, HSN: "2201", PriceIncludesTax: true}, "01J0000000000000000000ABCD")
	if !c.PriceIncludesTax || c.TaxRate != 18000 || c.HSN != "2201" {
		t.Errorf("carried as %+v", c.LineAdded)
	}
}

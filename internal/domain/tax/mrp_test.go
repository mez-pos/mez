package tax

import (
	"reflect"
	"testing"
)

// water is a bottle of water at its printed MRP: 18% GST, inside the price
// whatever the venue's pricing (ADR-683).
func water(id, minor int64) Line {
	return Line{ID: id, Name: "Water 1l", HSN: "2201", Amount: inr(minor), Rate: 18000, IncludesTax: true}
}

// TestAnMRPLineHoldsItsTaxOnABillThatAddsIt is the case the owner asked
// for: a coffee at 60.00 plus 5%, and a bottle of water at its MRP of
// 20.00 with 18% inside it, on one bill.
func TestAnMRPLineHoldsItsTaxOnABillThatAddsIt(t *testing.T) {
	cases := []struct {
		name   string
		lines  []Line
		want   []lineWant
		marked []bool
		// taxable, tax, total
		totals [3]int64
		// CGST by rate: taxable and amount
		cgst map[Rate][2]int64
	}{
		{
			// The coffee: 3.00 of tax on top, 63.00. The water: 2000 / 1.18
			// is 1694.92, so 1695; CGST 9% of it 152.55, so 153, and SGST
			// the same; its taxable value takes what the price leaves,
			// 2000 - 306 = 1694. The bill: 83.00, not 86.05.
			name:   "a coffee at 5% and water at its MRP",
			lines:  []Line{restaurant(1, 6000), water(2, 2000)},
			want:   []lineWant{{6000, []int64{150, 150}, 6300}, {1694, []int64{153, 153}, 2000}},
			marked: []bool{false, true},
			totals: [3]int64{7694, 606, 8300},
			cgst:   map[Rate][2]int64{2500: {6000, 150}, 9000: {1694, 153}},
		},
		{
			// A cocktail at 18% added on top beside the water at 18% inside:
			// one group, reconciled on their bases, 6000 + 1695 at 9% is
			// 692.55, so 693 = 540 + 153.
			name:   "the same rate either way",
			lines:  []Line{{ID: 1, Name: "Mojito", HSN: "996331", Amount: inr(6000), Rate: 18000}, water(2, 2000)},
			want:   []lineWant{{6000, []int64{540, 540}, 7080}, {1694, []int64{153, 153}, 2000}},
			marked: []bool{false, true},
			totals: [3]int64{7694, 1386, 9080},
			cgst:   map[Rate][2]int64{9000: {7694, 693}},
		},
		{
			// A soda at 5.50 and 18% on top beside the water: the group is
			// reconciled on their bases, 550 + 1695 at 9% is 202.05, so 202,
			// where the lines round to 49.5 so 50 (half to even) and 153. The
			// paisa comes off the line rounded furthest up, the soda's.
			name:   "a group settled across both",
			lines:  []Line{{ID: 1, Name: "Soda", HSN: "996331", Amount: inr(550), Rate: 18000}, water(2, 2000)},
			want:   []lineWant{{550, []int64{49, 49}, 648}, {1694, []int64{153, 153}, 2000}},
			marked: []bool{false, true},
			totals: [3]int64{2244, 404, 2648},
			cgst:   map[Rate][2]int64{9000: {2244, 202}},
		},
		{
			// An exempt line says nothing of tax inside it: it has none.
			name:   "an exempt line at its price",
			lines:  []Line{restaurant(1, 6000), {ID: 2, Name: "Milk", HSN: "0401", Amount: inr(3000), Rate: 0, Exempt: true, IncludesTax: true}},
			want:   []lineWant{{6000, []int64{150, 150}, 6300}, {3000, []int64{}, 3000}},
			marked: []bool{false, false},
			totals: [3]int64{9000, 300, 9300},
			cgst:   map[Rate][2]int64{2500: {6000, 150}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := GST{}.Compute(c.lines, bengaluru(Exclusive))
			if err != nil {
				t.Fatal(err)
			}
			checkLines(t, res, c.want)
			checkTotals(t, res, c.totals[0], c.totals[1], c.totals[2])
			for i, lt := range res.Lines {
				if lt.IncludesTax != c.marked[i] {
					t.Errorf("line %d marked %v, want %v", lt.LineID, lt.IncludesTax, c.marked[i])
				}
			}
			for _, ct := range res.Components {
				if ct.Name != "CGST" {
					continue
				}
				if got := [2]int64{ct.Taxable.Minor, ct.Amount.Minor}; got != c.cgst[ct.Rate] {
					t.Errorf("CGST %s: taxable %d, amount %d; want %v", ct.Rate, got[0], got[1], c.cgst[ct.Rate])
				}
			}
			var gross int64
			for _, l := range c.lines {
				gross += l.Amount.Minor
			}
			if res.Gross.Minor != gross {
				t.Errorf("gross %d, the prices come to %d", res.Gross.Minor, gross)
			}
		})
	}
}

// TestAnMRPLineIsAsAnyOtherWhereTaxIsInsideOrAlwaysAdded: under inclusive
// pricing every price holds its tax, so the line's word changes nothing and
// marks nothing; under US sales tax tax is always added at the till, so it
// is ignored, as the line's rate is.
func TestAnMRPLineIsAsAnyOtherWhereTaxIsInsideOrAlwaysAdded(t *testing.T) {
	plain := water(2, 2000)
	plain.IncludesTax = false

	inside, err := GST{}.Compute([]Line{restaurant(1, 6000), water(2, 2000)}, bengaluru(Inclusive))
	if err != nil {
		t.Fatal(err)
	}
	same, err := GST{}.Compute([]Line{restaurant(1, 6000), plain}, bengaluru(Inclusive))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(inside, same) {
		t.Errorf("inclusive pricing: an MRP line changed the bill\n got: %+v\nwant: %+v", inside, same)
	}

	ny := VenueContext{Currency: "USD", Pricing: Exclusive, Jurisdiction: []Component{{Name: "NY state", Rate: 4000}, {Name: "New York City", Rate: 4875}}}
	marked := []Line{{ID: 1, Name: "Water", Amount: usd(200), IncludesTax: true}}
	added, err := USSalesTax{}.Compute(marked, ny)
	if err != nil {
		t.Fatal(err)
	}
	as, err := USSalesTax{}.Compute([]Line{{ID: 1, Name: "Water", Amount: usd(200)}}, ny)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(added, as) || added.Lines[0].IncludesTax || added.Total.Minor <= 200 {
		t.Errorf("US sales tax: an MRP line was not taxed on top\n got: %+v\nwant: %+v", added, as)
	}
	if !marked[0].IncludesTax {
		t.Error("US sales tax changed the caller's line")
	}
}

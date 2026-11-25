package escpos

import (
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
)

// coffeeAndDosa are a bill's two lines: a short name with small figures and
// a long name with large ones, each with secondary lines or none.
var coffeeAndDosa = []item{
	{qty: "2", name: "Filter coffee", rate: "60.00", amount: "120.00", notes: []string{"Oat milk, Extra hot", "HSN/SAC 996331"}},
	{qty: "1", name: "Masala dosa with extra chutney and podi on the side", rate: "12,000.00", amount: "12,000.00"},
}

// laidOut is items in the column model on p, replayed.
func laidOut(t *testing.T, p Paper, items []item, withRate bool) printed {
	t.Helper()
	b := New()
	c := columnsFor(p, items, withRate)
	c.header(b)
	for _, it := range items {
		c.row(b, it)
	}
	data, err := b.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	return decode(t, data)
}

// TestTheColumnModelAt48 (Phase 19 Task 15b1): quantity, rate and amount
// are as wide as the widest figure on the document, the name takes the rest
// and wraps under itself, and the secondary lines are Font B, in under the
// name.
func TestTheColumnModelAt48(t *testing.T) {
	p := laidOut(t, Paper80, coffeeAndDosa, true)
	want := []printedLine{
		{text: "Qty Item                          Rate    Amount", width: 1},
		{text: "  2 Filter coffee                60.00    120.00", width: 1},
		{text: "     Oat milk, Extra hot", width: 1, font: FontB},
		{text: "     HSN/SAC 996331", width: 1, font: FontB},
		{text: "  1 Masala dosa with extra   12,000.00 12,000.00", width: 1},
		{text: "    chutney and podi on the", width: 1},
		{text: "    side", width: 1},
	}
	if len(p.lines) != len(want) {
		t.Fatalf("%d lines, want %d:\n%s", len(p.lines), len(want), p.text())
	}
	for i, w := range want {
		if p.lines[i] != w {
			t.Errorf("line %d = %+v, want %+v", i, p.lines[i], w)
		}
	}
}

// TestTheColumnModelAtEveryWidth: on each paper every line fits its font's
// columns, the figures share one right edge, and where the name would be
// narrower than minName beside its figures it goes above them instead.
func TestTheColumnModelAtEveryWidth(t *testing.T) {
	small := []item{{qty: "2", name: "Filter coffee", rate: "60.00", amount: "120.00"}}
	lakh := []item{{qty: "12", name: "Masala dosa", rate: "12,000.00", amount: "1,44,000.00"}}
	tests := []struct {
		name     string
		paper    Paper
		items    []item
		withRate bool
		stacked  bool
	}{
		{"80mm, small figures", Paper80, small, true, false},
		{"80mm at 42, small figures", Paper80x42, small, true, false},
		{"58mm, small figures", Paper58, small, true, false},
		{"80mm, a lakh", Paper80, lakh, true, false},
		{"80mm at 42, a lakh", Paper80x42, lakh, true, false},
		{"58mm, a lakh", Paper58, lakh, true, true},
		{"58mm, a long name and large figures", Paper58, coffeeAndDosa, true, true},
		{"58mm, no rate", Paper58, coffeeAndDosa, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := laidOut(t, tt.paper, tt.items, tt.withRate)
			p.fits(t, tt.paper)
			c := columnsFor(tt.paper, tt.items, tt.withRate)
			if stacked := c.name == 0; stacked != tt.stacked {
				t.Errorf("stacked %v, want %v (name %d wide)", stacked, tt.stacked, c.name)
			}
			if !tt.stacked && c.name < minName {
				t.Errorf("the name is %d wide beside its figures, under %d", c.name, minName)
			}
			for _, it := range tt.items {
				found := false
				for _, l := range p.lines {
					if strings.HasSuffix(l.text, it.amount) {
						found = true
						if len(l.text) != tt.paper.Columns {
							t.Errorf("%q does not end at the paper's edge", l.text)
						}
						if tt.withRate && !strings.Contains(l.text, it.rate+" ") {
							t.Errorf("%q has no rate %s beside its amount", l.text, it.rate)
						}
					}
				}
				if !found {
					t.Errorf("no line ends with %s:\n%s", it.amount, p.text())
				}
			}
			if strings.Contains(p.text(), "Rate") != tt.withRate {
				t.Errorf("a document with rate %v heads it so or not:\n%s", tt.withRate, p.text())
			}
		})
	}
}

// TestAStackedLine: on 58mm with figures too wide to leave the name room,
// the quantity and name lead and the figures follow on their own line,
// their header too.
func TestAStackedLine(t *testing.T) {
	p := laidOut(t, Paper58, []item{{qty: "12", name: "Masala dosa", rate: "12,000.00", amount: "1,44,000.00"}}, true)
	want := []string{
		"Qty Item",
		"                Rate      Amount",
		" 12 Masala dosa",
		"           12,000.00 1,44,000.00",
	}
	got := strings.Split(strings.TrimRight(p.text(), "\n"), "\n")
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("stacked:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestTheRateIsTheLinesPriceForOne: the unit price with its choices' prices
// in it, so the quantity times the rate is the amount; a choice that costs
// nothing adds nothing; a snapshot whose figures do not multiply out prints
// no rate.
func TestTheRateIsTheLinesPriceForOne(t *testing.T) {
	tests := []struct {
		name string
		line order.InvoiceLine
		want string
	}{
		{"a dish", order.InvoiceLine{Qty: 2, UnitPrice: inr(19000), Gross: inr(38000)}, "190.00"},
		{"with a priced choice", order.InvoiceLine{Qty: 2, UnitPrice: inr(19000),
			Modifiers: []order.Modifier{{Name: "Oat milk", Price: inr(4000)}, {Name: "No sugar"}}, Gross: inr(46000)}, "230.00"},
		// A choice may take money off (ADR-546): the rate is the dish less it.
		{"with a choice that takes off", order.InvoiceLine{Qty: 2, UnitPrice: inr(22000),
			Modifiers: []order.Modifier{{Name: "No fries", Price: inr(-2000)}}, Gross: inr(40000)}, "200.00"},
		// Food that left is sold at its takeaway price (ADR-627): the rate has the packing.
		{"packed to take away", order.InvoiceLine{Qty: 2, UnitPrice: inr(12000), Packing: inr(1000), Gross: inr(26000)}, "130.00"},
		{"packed, with a priced choice", order.InvoiceLine{Qty: 2, UnitPrice: inr(12000), Packing: inr(1000),
			Modifiers: []order.Modifier{{Name: "Oat milk", Price: inr(3000)}}, Gross: inr(32000)}, "160.00"},
		{"packing in another currency", order.InvoiceLine{Qty: 1, UnitPrice: inr(12000),
			Packing: money.Amount{Minor: 1000, Currency: "USD"}, Gross: inr(13000)}, ""},
		{"a lakh, grouped", order.InvoiceLine{Qty: 1, UnitPrice: inr(12000000), Gross: inr(12000000)}, "1,20,000.00"},
		{"figures that do not multiply out", order.InvoiceLine{Qty: 3, UnitPrice: inr(10000), Gross: inr(29999)}, ""},
		{"a choice in another currency", order.InvoiceLine{Qty: 1, UnitPrice: inr(10000),
			Modifiers: []order.Modifier{{Name: "Shot", Price: money.Amount{Minor: 50, Currency: "USD"}}}, Gross: inr(10050)}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rateOf(tt.line); got != tt.want {
				t.Errorf("rateOf = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestTheNumberAndTheDate: on one line, the date flush right, where both
// fit; on 58mm, each on its own line with its label; a bill, which has no
// number, its date with the label.
func TestTheNumberAndTheDate(t *testing.T) {
	tests := []struct {
		name  string
		no    string
		paper Paper
		want  []string
	}{
		{"80mm", "INV/26-27/000042", Paper80, []string{"No. INV/26-27/000042            25/09/2026 13:05"}},
		{"80mm at 42", "INV/26-27/000042", Paper80x42, []string{"No. INV/26-27/000042      25/09/2026 13:05"}},
		{"58mm", "INV/26-27/000042", Paper58, []string{"No.  INV/26-27/000042", "Date 25/09/2026 13:05"}},
		{"58mm, a short number", "INV/42", Paper58, []string{"No. INV/42      25/09/2026 13:05"}},
		{"a bill", "", Paper80, []string{"Date 25/09/2026 13:05"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := New()
			numberAndDate(b, tt.no, issued, tt.paper.Columns)
			data, err := b.Bytes()
			if err != nil {
				t.Fatal(err)
			}
			p := decode(t, data)
			p.fits(t, tt.paper)
			var got []string
			for _, l := range p.lines {
				got = append(got, l.text)
			}
			if strings.Join(got, "|") != strings.Join(tt.want, "|") {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// TestACreditNoteHasNoRate (Phase 19 Task 15b1): its lines credit amounts,
// a share or a count at whatever the bill's discounts left, so it heads no
// rate and prints none; its figures still line up at the paper's edge.
func TestACreditNoteHasNoRate(t *testing.T) {
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		data, err := creditNote().Layout(paper)
		if err != nil {
			t.Fatal(err)
		}
		p := decode(t, data)
		if strings.Contains(p.text(), "Rate") {
			t.Errorf("%d columns: a rate on a credit note:\n%s", paper.Columns, p.text())
		}
		for _, want := range []string{"126.00", "10.00"} {
			for _, l := range p.lines {
				if strings.HasSuffix(l.text, " "+want) && len(l.text) != paper.Columns {
					t.Errorf("%d columns: %q does not end at the paper's edge", paper.Columns, l.text)
				}
			}
		}
	}
}

// TestTheColumnModelsEdges (the review's): a name the printer spells longer
// than it is typed, a word longer than the name's column, a credit's share
// with no count on 58mm, a choice with no name, a document whose lines have
// no rate, and figures too wide to sit side by side, each still fits its
// paper and keeps its figures at the edge.
func TestTheColumnModelsEdges(t *testing.T) {
	tests := []struct {
		name     string
		paper    Paper
		items    []item
		withRate bool
		rate     bool // whether the Rate column prints
		want     []string
	}{
		{"a rupee in the name", Paper58, []item{{qty: "1", name: "₹99 thali – the full one", rate: "99.00", amount: "99.00"}}, true, true,
			[]string{"Rs.99 thali", "99.00"}},
		{"a word longer than the column", Paper80x42, []item{{qty: "1", name: "Supercalifragilisticexpialidocious", rate: "10.00", amount: "10.00"}}, true, true,
			[]string{"Supercalifragilisticex", "10.00"}},
		{"a share with no count on 58mm", Paper58, []item{{name: "Filter coffee (part)", amount: "1,44,000.00"}, {qty: "1", name: "Thali", amount: "99,999.00"}}, false, false,
			[]string{"    Filter coffee    1,44,000.00", "    (part)", "  1 Thali"}},
		{"a choice with no name", Paper80, []item{{qty: "1", name: "Dosa", rate: "90.00", amount: "90.00", notes: []string{" ", "HSN/SAC 996331"}}}, true, true,
			[]string{"HSN/SAC 996331"}},
		{"no line has a rate", Paper58, []item{{qty: "1", name: "Dosa", amount: "90.00"}}, true, false,
			[]string{"  1 Dosa", "90.00"}},
		{"figures past a crore on 58mm", Paper58, []item{{qty: "1", name: "Wedding", rate: "1,00,00,00,000.00", amount: "1,00,00,00,000.00"}}, true, false,
			[]string{"1,00,00,00,000.00"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := laidOut(t, tt.paper, tt.items, tt.withRate)
			p.fits(t, tt.paper)
			p.has(t, tt.want...)
			if strings.Contains(p.text(), "Rate") != tt.rate {
				t.Errorf("a Rate column %v, want %v:\n%s", !tt.rate, tt.rate, p.text())
			}
			for _, l := range p.lines {
				if l.font == FontB && strings.TrimSpace(l.text) == "" {
					t.Errorf("a blank Font B line:\n%s", p.text())
				}
			}
			for _, it := range tt.items {
				for _, l := range p.lines {
					if strings.HasSuffix(l.text, " "+it.amount) && len(l.text) != tt.paper.Columns {
						t.Errorf("%q does not end at the paper's edge", l.text)
					}
				}
			}
		})
	}
}

// TestALongNumberWrapsOn58: a venue's own long prefix wraps the number under
// itself rather than over the paper's edge.
func TestALongNumberWrapsOn58(t *testing.T) {
	b := New()
	numberAndDate(b, "NOFILTR-CAFE/2026-27/0000042", issued, Paper58.Columns)
	data, err := b.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	p := decode(t, data)
	p.fits(t, Paper58)
	p.has(t, "No.  NOFILTR-CAFE/2026-27/000004\n     2\n", "Date 25/09/2026 13:05")
}

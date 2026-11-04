package escpos

import "strings"

// The column model of a document's lines (Phase 19 Task 15b1): the
// quantity, the rate and the amount each a column as wide as the widest
// figure on the document, so every figure lines up under its heading, and
// the name taking what is left. One model at every width: the paper and the
// figures decide, not a layout per printer.

// The headings over the columns.
const (
	qtyHeading    = "Qty"
	itemHeading   = "Item"
	rateHeading   = "Rate"
	amountHeading = "Amount"
)

// minName is the narrowest the name may be beside its figures. Narrower, a
// dish's name wraps a word to a line, so it goes above its figures instead:
// on 58mm paper with a lakh on the bill.
const minName = 10

// item is one line of a document in the column model, as text.
type item struct {
	qty    string // "" for a share of a line, which has no count
	name   string
	rate   string // "" where there is none
	amount string
	notes  []string // what a guest reads second, under the name in Font B
}

// itemColumns is how a document's items sit on its paper.
type itemColumns struct {
	paper             Paper
	qty, rate, amount int // widths; rate is 0 on a document with no rate
	// name is the name's width beside its figures, or 0 where it goes above
	// them.
	name int
}

// columnsFor sizes the columns for items on p: each as wide as its widest
// figure or its heading. A document asked for a rate has none where no line
// has one, or where a rate and an amount side by side would be wider than
// the paper (figures past a crore on 58mm): the amount is what it owes.
func columnsFor(p Paper, items []item, withRate bool) itemColumns {
	c := itemColumns{paper: p, qty: len(qtyHeading), amount: len(amountHeading)}
	rate := len(rateHeading)
	anyRate := false
	for _, it := range items {
		c.qty = max(c.qty, len(it.qty))
		c.amount = max(c.amount, len(it.amount))
		rate = max(rate, len(it.rate))
		anyRate = anyRate || it.rate != ""
	}
	if withRate && anyRate && rate+1+c.amount <= p.Columns {
		c.rate = rate
	}
	// The quantity, a space, the name, a space, the figures.
	if name := p.Columns - c.qty - 2 - len(c.figures("", "")); name >= minName {
		c.name = name
	}
	return c
}

// figures is the rate and the amount, each flush right in its column.
func (c itemColumns) figures(rate, amount string) string {
	s := pad(amount, c.amount)
	if c.rate > 0 {
		s = pad(rate, c.rate) + " " + s
	}
	return s
}

// indent is the space before the name: where a wrapped name, a line's
// discount and its notes start.
func (c itemColumns) indent() string { return strings.Repeat(" ", c.qty+1) }

// header writes the headings, over their columns.
func (c itemColumns) header(b *Builder) {
	if c.name > 0 {
		b.Line(c.beside(qtyHeading, itemHeading, rateHeading, amountHeading))
		return
	}
	b.Line(pad(qtyHeading, c.qty) + " " + itemHeading)
	b.Line(pad(c.figures(rateHeading, amountHeading), c.paper.Columns))
}

// beside is one line: the quantity, the name and the figures.
func (c itemColumns) beside(qty, name, rate, amount string) string {
	return pad(qty, c.qty) + " " + name + strings.Repeat(" ", c.name-len(name)) + " " + c.figures(rate, amount)
}

// row writes one item: its name beside its figures, wrapping under itself,
// or where the paper is too narrow for that, the quantity and the name and
// then the figures on their own line; then its notes.
func (c itemColumns) row(b *Builder, it item) {
	if c.name > 0 {
		names := wrap(it.name, c.name)
		b.Line(c.beside(it.qty, names[0], it.rate, it.amount))
		for _, n := range names[1:] {
			b.Line(c.indent() + n)
		}
	} else {
		for i, n := range wrap(it.name, c.paper.Columns-c.qty-1) {
			qty := ""
			if i == 0 {
				qty = it.qty
			}
			b.Line(pad(qty, c.qty) + " " + n)
		}
		b.Line(pad(c.figures(it.rate, it.amount), c.paper.Columns))
	}
	c.notes(b, it.notes)
}

// notes writes an item's secondary lines in Font B, starting under its
// name as near as Font B's narrower characters allow.
func (c itemColumns) notes(b *Builder, notes []string) {
	if len(notes) == 0 {
		return
	}
	in := (c.qty + 1) * fontADots / fontBDots
	b.Font(FontB)
	for _, n := range notes {
		if strings.TrimSpace(n) == "" {
			continue // a choice with no name: nothing to read
		}
		for _, l := range wrap(n, c.paper.FontBColumns-in) {
			b.Line(strings.Repeat(" ", in) + l)
		}
	}
	b.Font(FontA)
}

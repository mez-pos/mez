package zreport

import (
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// builder is one report's working state while the orders are walked: its
// sums, the headed ones by pointer while they grow. Money is added through
// add and sub, which keep the first error, so a mismatched currency
// anywhere fails the report instead of being skipped. sums hands out what
// it came to; Finish makes that the report.
type builder struct {
	zero money.Amount
	err  error
	// id is the order being walked: a group keeps the first it was met on.
	id int64
	// s is the figures with no heading. Its maps and Taxes are filled from
	// the ones below by sums.
	s Sums

	items, channels, services, staff map[string]*GroupSums
	removed, tips                    map[int64]*Tally
	payments                         map[order.PaymentMethod]*PaymentSums
	taxes                            map[taxKey]*TaxLine
}

type taxKey struct {
	name string
	rate tax.Rate
}

func newBuilder(zero money.Amount) *builder {
	return &builder{
		zero:     zero,
		s:        zeroFigures(zero),
		items:    map[string]*GroupSums{},
		channels: map[string]*GroupSums{},
		services: map[string]*GroupSums{},
		staff:    map[string]*GroupSums{},
		removed:  map[int64]*Tally{},
		tips:     map[int64]*Tally{},
		payments: map[order.PaymentMethod]*PaymentSums{},
		taxes:    map[taxKey]*TaxLine{},
	}
}

func (b *builder) add(to *money.Amount, x money.Amount) {
	if b.err != nil {
		return
	}
	*to, b.err = to.Add(x)
}

func (b *builder) sub(to *money.Amount, x money.Amount) {
	if b.err != nil {
		return
	}
	*to, b.err = to.Sub(x)
}

func (b *builder) tally(t *Tally, x money.Amount) error {
	t.Count++
	b.add(&t.Amount, x)
	return b.err
}

// group is the group under key, met now on the order being walked. Should
// that order come before the one it was first met on, its name is the
// group's: orders are walked in the order of their IDs, so this is Add's
// rule too.
func (b *builder) group(in map[string]*GroupSums, key, name string) *GroupSums {
	g, ok := in[key]
	if !ok {
		z := b.zero
		g = &GroupSums{Name: name, First: b.id, Gross: z, Discounts: z, Tax: z, Total: z}
		in[key] = g
	}
	if b.id < g.First {
		g.Name, g.First = name, b.id
	}
	return g
}

// staffTally is the tally under a staff member's ID.
func (b *builder) staffTally(in map[int64]*Tally, staffID int64) *Tally {
	t, ok := in[staffID]
	if !ok {
		t = &Tally{Amount: b.zero}
		in[staffID] = t
	}
	return t
}

func (b *builder) payment(m order.PaymentMethod) *PaymentSums {
	p, ok := b.payments[m]
	if !ok {
		z := b.zero
		p = &PaymentSums{Taken: z, Voided: z, Refunded: z}
		b.payments[m] = p
	}
	return p
}

func (b *builder) taxLine(name string, rate tax.Rate) *TaxLine {
	k := taxKey{name, rate}
	t, ok := b.taxes[k]
	if !ok {
		t = &TaxLine{Name: name, Rate: rate, Taxable: b.zero, Amount: b.zero}
		b.taxes[k] = t
	}
	return t
}

// invoice counts an invoice's number, issued at at, into the run.
func (b *builder) invoice(no string, at time.Time) {
	b.s.Invoices = addInvoices(b.s.Invoices, Invoices{Count: 1, First: no, Last: no, FirstAt: at, LastAt: at})
}

// sums is what the builder came to, as a value of its own: nothing in it
// is shared with the builder.
func (b *builder) sums() (Sums, error) {
	if b.err != nil {
		return Sums{}, b.err
	}
	s := b.s
	s.Items, s.Channels, s.Services, s.Staff = values(b.items), values(b.channels), values(b.services), values(b.staff)
	s.Removed, s.TipsBy = values(b.removed), values(b.tips)
	s.Payments = values(b.payments)
	s.Taxes = make([]TaxLine, 0, len(b.taxes))
	for _, t := range b.taxes {
		s.Taxes = append(s.Taxes, *t)
	}
	sortTaxes(s.Taxes)
	return s, nil
}

// values is a map of the values pointed to, a copy of each.
func values[K comparable, V any](in map[K]*V) map[K]V {
	out := make(map[K]V, len(in))
	for k, v := range in {
		out[k] = *v
	}
	return out
}

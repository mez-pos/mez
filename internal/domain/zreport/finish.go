package zreport

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
)

// methods is the order payments are reported in.
var methods = []order.PaymentMethod{order.PaymentCash, order.PaymentCard, order.PaymentUPI, order.PaymentOther}

// Finish makes sums a report: it works out every net, adds the categories
// up from the items against categories (the menu as it stands, an item not
// on it Uncategorised; each line counts the same into its item and its
// item's category), balances payments against sales, and puts every list
// in its order. It changes nothing of sums, so the same sums finish to the
// same report each time.
func Finish(s Sums, categories map[int64]Category) (Report, error) {
	z, err := money.New(0, s.Currency)
	if err != nil {
		return Report{}, fmt.Errorf("zreport: %w", err)
	}
	f := finisher{zero: z}
	r := Report{
		Currency: s.Currency,
		Sales: Sales{
			Bills: s.Sales.Bills, Covers: s.Sales.Covers,
			Gross: s.Sales.Gross, Discounts: s.Sales.Discounts, Taxable: s.Sales.Taxable, Tax: s.Sales.Tax, Total: s.Sales.Total,
			Net: f.minus(f.plus(z, s.Sales.Gross), s.Sales.Discounts), NetOfCredits: f.minus(f.plus(z, s.Sales.Total), s.CreditNotes.Amount),
		},
		Invoices: s.Invoices, Discounts: s.Discounts, Packing: s.Packing, Comps: s.Comps, Voids: s.Voids,
		CreditNotes: s.CreditNotes, Refunds: s.Refunds, Reprints: s.Reprints,
		Tips: s.Tips, TipsApproved: s.TipsApproved,
	}
	byCategory, err := f.categories(s.Items, categories)
	if err != nil {
		return Report{}, err
	}
	r.ByCategory = f.groups(byCategory)
	r.ByItem = f.groups(s.Items)
	r.ByChannel = f.groups(s.Channels)
	r.ByService = f.groups(s.Services)
	r.ByStaff = f.groups(s.Staff)
	r.Removed, r.TipsBy = removedAndTips(s)
	r.Taxes = slices.Clone(s.Taxes)
	if r.Taxes == nil {
		r.Taxes = []TaxLine{}
	}
	sortTaxes(r.Taxes)
	r.Payments, r.Balance = f.balance(s, r.Sales.NetOfCredits)
	if f.err != nil {
		return Report{}, f.err
	}
	return r, nil
}

// removedAndTips is the lines removed by who removed them, and the tips by
// who took them, the most first. Someone whose every tipped payment was
// voided took no tips; only the whole decides it, so a tip in one part and
// its void in another come to nothing together.
func removedAndTips(s Sums) ([]StaffTally, []StaffTally) {
	removed := staffTallies(s.Removed, func(Tally) bool { return true })
	slices.SortFunc(removed, func(x, y StaffTally) int { return cmp.Compare(x.StaffID, y.StaffID) })
	tips := staffTallies(s.TipsBy, func(t Tally) bool { return t.Count > 0 || t.Amount.Minor != 0 })
	slices.SortFunc(tips, func(x, y StaffTally) int {
		return cmp.Or(cmp.Compare(y.Amount.Minor, x.Amount.Minor), cmp.Compare(x.StaffID, y.StaffID))
	})
	return removed, tips
}

// balance is each method's payments with its net, in the report's order,
// and what they come to set against sales, with the parts of the
// difference: Other is what the named parts leave of it, so they always
// add up to it.
func (f *finisher) balance(s Sums, sales money.Amount) ([]Payment, Balance) {
	z := f.zero
	payments := []Payment{}
	b := Balance{Payments: z, Sales: sales, Difference: z}
	for _, m := range methods {
		p, ok := s.Payments[m]
		if !ok {
			continue
		}
		net := f.minus(f.minus(f.plus(z, p.Taken), p.Voided), p.Refunded)
		b.Payments = f.plus(b.Payments, net)
		payments = append(payments, Payment{Method: m, Count: p.Count, Taken: p.Taken, Voided: p.Voided, Refunded: p.Refunded, Net: net})
	}
	b.Difference = f.minus(f.plus(z, b.Payments), b.Sales)
	parts := Parts{Rounding: s.Balance.Rounding, TakenOnOpen: s.Balance.TakenOnOpen, TakenEarlier: s.Balance.TakenEarlier}
	parts.Other = f.plus(f.minus(f.minus(f.plus(z, b.Difference), parts.Rounding), parts.TakenOnOpen), parts.TakenEarlier)
	b.Parts = &parts
	return payments, b
}

// finisher works out a report's figures in one currency, its zero, and
// keeps the first error.
type finisher struct {
	zero money.Amount
	err  error
}

func (f *finisher) plus(x, y money.Amount) money.Amount {
	if f.err != nil {
		return x
	}
	sum, err := x.Add(y)
	if err != nil {
		f.err = err
		return x
	}
	return sum
}

func (f *finisher) minus(x, y money.Amount) money.Amount {
	if f.err != nil {
		return x
	}
	diff, err := x.Sub(y)
	if err != nil {
		f.err = err
		return x
	}
	return diff
}

// categories is the items' sums by the category each item is in now. The
// items are taken in the order they were first met (a category's name is
// the menu's, the same for each of its items, so the order only decides
// between two categories a menu gave one ID).
func (f *finisher) categories(items map[string]GroupSums, categories map[int64]Category) (map[string]GroupSums, error) {
	keys := slices.Collect(maps.Keys(items))
	slices.SortFunc(keys, func(x, y string) int { return cmp.Or(cmp.Compare(items[x].First, items[y].First), cmp.Compare(x, y)) })
	z := f.zero
	out := make(map[string]GroupSums)
	for _, key := range keys {
		it := items[key]
		id, err := strconv.ParseInt(key, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("zreport: an item's sums are under %q, not an item's ID", key)
		}
		cat, ok := categories[id]
		if !ok {
			cat = Uncategorised
		}
		k := strconv.FormatInt(cat.ID, 10)
		g, ok := out[k]
		if !ok {
			g = GroupSums{Name: cat.Name, Gross: z, Discounts: z, Tax: z, Total: z}
		}
		out[k] = GroupSums{
			Name: g.Name, Qty: g.Qty + it.Qty,
			Gross: f.plus(g.Gross, it.Gross), Discounts: f.plus(g.Discounts, it.Discounts),
			Tax: f.plus(g.Tax, it.Tax), Total: f.plus(g.Total, it.Total),
		}
	}
	return out, nil
}

// groups is a heading's groups with their nets, largest total first.
func (f *finisher) groups(in map[string]GroupSums) []Group {
	z := f.zero
	out := make([]Group, 0, len(in))
	for key, g := range in {
		out = append(out, Group{
			Key: key, Name: g.Name, Qty: g.Qty, Gross: g.Gross, Discounts: g.Discounts, Tax: g.Tax, Total: g.Total,
			Net: f.minus(f.plus(z, g.Gross), g.Discounts),
		})
	}
	slices.SortFunc(out, func(x, y Group) int {
		return cmp.Or(cmp.Compare(y.Total.Minor, x.Total.Minor), cmp.Compare(x.Name, y.Name), cmp.Compare(x.Key, y.Key))
	})
	return out
}

func staffTallies(in map[int64]Tally, keep func(Tally) bool) []StaffTally {
	out := []StaffTally{}
	for id, t := range in {
		if keep(t) {
			out = append(out, StaffTally{StaffID: id, Tally: t})
		}
	}
	return out
}

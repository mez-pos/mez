package zreport

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
)

// Sums is a report before it is finished (Phase 20 Task 14b, ADR-563): what
// its events came to under each heading, every figure one that adds. The
// sums of some orders added to the sums of the others (Add) finish to the
// report of all of them (Finish), every figure as one Build over them all
// gives it, so a range can be read as its stored days and the rest. What
// Finish works out is never summed: each net, the balance's sales,
// difference and Other, the categories, and the order of every list.
//
// Sums survives JSON as it is, to be stored, with SumsVersion beside it.
type Sums struct {
	Currency string   `json:"currency"`
	Sales    SaleSums `json:"sales"`
	Invoices Invoices `json:"invoices"`

	// Items, Channels, Services and Staff are the sales by heading, each by
	// its key: the item's ID, the channel, the way of serving, and who
	// opened the bill. The categories are not kept: Finish adds them up
	// from the items, against the menu as it stands then.
	Items    map[string]GroupSums `json:"items"`
	Channels map[string]GroupSums `json:"channels"`
	Services map[string]GroupSums `json:"services"`
	Staff    map[string]GroupSums `json:"staff"`

	Discounts Tally `json:"discounts"`
	// Packing is the packing in the sales' gross, and the bills that had any
	// (ADR-632).
	Packing     Tally           `json:"packing"`
	Comps       Tally           `json:"comps"`
	Voids       Tally           `json:"voids"`
	Removed     map[int64]Tally `json:"removed"` // by who removed the lines
	CreditNotes Tally           `json:"credit_notes"`
	Refunds     Tally           `json:"refunds"`
	Reprints    int64           `json:"reprints"`

	// Taxes is by component and rate, in the report's order.
	Taxes    []TaxLine                           `json:"taxes"`
	Payments map[order.PaymentMethod]PaymentSums `json:"payments"`

	Tips         money.Amount    `json:"tips"`
	TipsBy       map[int64]Tally `json:"tips_by"` // by who took the payment
	TipsApproved Tally           `json:"tips_approved"`

	Balance BalanceSums `json:"balance"`
}

// SumsVersion is what Sums holds and how it is counted: a Sums stored under
// another is not added to one summed now (ADR-563, 4). Bump it with any
// change to Sums, to what the builder counts into it, or to how Add adds.
//
// 1: Phase 20 Task 14b, ADR-564.
//
// 2: Packing, the packing in the gross and the bills that had any (Phase 20
// Task 35b5, ADR-632). A day stored under 1 has none and is summed again.
//
// 3: the run of invoices by when they were issued, Invoices.FirstAt and
// LastAt (Phase 20 Task 42a2c, ADR-691). A day stored under 2 has no times,
// and a day of two series read its first and last by text: summed again.
//
// 4: the balance's Rounding counts what payments taken again after an
// invoice moved of a bill's cash rounding (RoundingMoved, Phase 20 Task 65b,
// ADR-718). A day stored under 3 had it in Other: summed again.
const SumsVersion = 4

// SaleSums is Sales before Net and NetOfCredits are worked out.
type SaleSums struct {
	Bills     int64        `json:"bills"`
	Covers    int64        `json:"covers"`
	Gross     money.Amount `json:"gross"`
	Discounts money.Amount `json:"discounts"`
	Taxable   money.Amount `json:"taxable"`
	Tax       money.Amount `json:"tax"`
	Total     money.Amount `json:"total"`
}

// GroupSums is a Group before its net is worked out. First is the ID of the
// first order it was met on, and Name is that order's: an item renamed
// between two bills is reported under the name on the earlier, however the
// orders were summed.
type GroupSums struct {
	Name      string       `json:"name"`
	First     int64        `json:"first_order"`
	Qty       int64        `json:"qty"`
	Gross     money.Amount `json:"gross"`
	Discounts money.Amount `json:"discounts"`
	Tax       money.Amount `json:"tax"`
	Total     money.Amount `json:"total"`
}

// PaymentSums is a Payment before its net is worked out.
type PaymentSums struct {
	Count    int64        `json:"count"`
	Taken    money.Amount `json:"taken"`
	Voided   money.Amount `json:"voided"`
	Refunded money.Amount `json:"refunded"`
}

// BalanceSums is the parts of a Balance that are summed, order by order;
// the rest of it Finish works out.
type BalanceSums struct {
	Rounding     money.Amount `json:"rounding"`
	TakenOnOpen  money.Amount `json:"taken_on_open"`
	TakenEarlier money.Amount `json:"taken_earlier"`
}

// NewSums is the sums of no orders in currency: what any sums in it add to
// unchanged.
func NewSums(currency string) (Sums, error) {
	zero, err := money.New(0, currency)
	if err != nil {
		return Sums{}, fmt.Errorf("zreport: %w", err)
	}
	return emptySums(zero), nil
}

func emptySums(z money.Amount) Sums {
	s := zeroFigures(z)
	s.Items, s.Channels, s.Services, s.Staff = map[string]GroupSums{}, map[string]GroupSums{}, map[string]GroupSums{}, map[string]GroupSums{}
	s.Removed, s.TipsBy = map[int64]Tally{}, map[int64]Tally{}
	s.Taxes = []TaxLine{}
	s.Payments = map[order.PaymentMethod]PaymentSums{}
	return s
}

// zeroFigures is the figures with no heading at zero, and no headings.
func zeroFigures(z money.Amount) Sums {
	return Sums{
		Currency:     z.Currency,
		Sales:        SaleSums{Gross: z, Discounts: z, Taxable: z, Tax: z, Total: z},
		Discounts:    Tally{Amount: z},
		Packing:      Tally{Amount: z},
		Comps:        Tally{Amount: z},
		Voids:        Tally{Amount: z},
		CreditNotes:  Tally{Amount: z},
		Refunds:      Tally{Amount: z},
		Tips:         z,
		TipsApproved: Tally{Amount: z},
		Balance:      BalanceSums{Rounding: z, TakenOnOpen: z, TakenEarlier: z},
	}
}

// Add is the sums of s's orders and o's together, as one builder over all of
// them would have summed them. Neither is changed. The two must be of
// different orders, each summed with its orders' own IDs (Input.IDs), so a
// group's name is its first order's whichever side met it; a group both
// met first on one order is refused, as sums of the same order twice.
func (s Sums) Add(o Sums) (Sums, error) {
	if s.Currency != o.Currency {
		return Sums{}, fmt.Errorf("zreport: adding sums in %q to sums in %q", o.Currency, s.Currency)
	}
	var a adder
	out := Sums{
		Currency: s.Currency,
		Sales: SaleSums{
			Bills: s.Sales.Bills + o.Sales.Bills, Covers: s.Sales.Covers + o.Sales.Covers,
			Gross: a.money(s.Sales.Gross, o.Sales.Gross), Discounts: a.money(s.Sales.Discounts, o.Sales.Discounts),
			Taxable: a.money(s.Sales.Taxable, o.Sales.Taxable), Tax: a.money(s.Sales.Tax, o.Sales.Tax),
			Total: a.money(s.Sales.Total, o.Sales.Total),
		},
		Invoices:     addInvoices(s.Invoices, o.Invoices),
		Items:        addEach(s.Items, o.Items, a.group),
		Channels:     addEach(s.Channels, o.Channels, a.group),
		Services:     addEach(s.Services, o.Services, a.group),
		Staff:        addEach(s.Staff, o.Staff, a.group),
		Discounts:    a.tally(s.Discounts, o.Discounts),
		Packing:      a.tally(s.Packing, o.Packing),
		Comps:        a.tally(s.Comps, o.Comps),
		Voids:        a.tally(s.Voids, o.Voids),
		Removed:      addEach(s.Removed, o.Removed, a.tally),
		CreditNotes:  a.tally(s.CreditNotes, o.CreditNotes),
		Refunds:      a.tally(s.Refunds, o.Refunds),
		Reprints:     s.Reprints + o.Reprints,
		Taxes:        a.taxes(s.Taxes, o.Taxes),
		Payments:     addEach(s.Payments, o.Payments, a.payment),
		Tips:         a.money(s.Tips, o.Tips),
		TipsBy:       addEach(s.TipsBy, o.TipsBy, a.tally),
		TipsApproved: a.tally(s.TipsApproved, o.TipsApproved),
		Balance: BalanceSums{
			Rounding:     a.money(s.Balance.Rounding, o.Balance.Rounding),
			TakenOnOpen:  a.money(s.Balance.TakenOnOpen, o.Balance.TakenOnOpen),
			TakenEarlier: a.money(s.Balance.TakenEarlier, o.Balance.TakenEarlier),
		},
	}
	if a.err != nil {
		return Sums{}, fmt.Errorf("zreport: adding sums: %w", a.err)
	}
	return out, nil
}

// adder adds sums and keeps the first error, as the builder does.
type adder struct{ err error }

func (a *adder) money(x, y money.Amount) money.Amount {
	if a.err != nil {
		return x
	}
	sum, err := x.Add(y)
	if err != nil {
		a.err = err
		return x
	}
	return sum
}

func (a *adder) tally(x, y Tally) Tally {
	return Tally{Count: x.Count + y.Count, Amount: a.money(x.Amount, y.Amount)}
}

func (a *adder) group(x, y GroupSums) GroupSums {
	if x.First == y.First && a.err == nil {
		a.err = fmt.Errorf("both sums hold order %d", x.First)
	}
	name, first := x.Name, x.First
	if y.First < x.First {
		name, first = y.Name, y.First
	}
	return GroupSums{
		Name: name, First: first, Qty: x.Qty + y.Qty,
		Gross: a.money(x.Gross, y.Gross), Discounts: a.money(x.Discounts, y.Discounts),
		Tax: a.money(x.Tax, y.Tax), Total: a.money(x.Total, y.Total),
	}
}

func (a *adder) payment(x, y PaymentSums) PaymentSums {
	return PaymentSums{
		Count: x.Count + y.Count, Taken: a.money(x.Taken, y.Taken),
		Voided: a.money(x.Voided, y.Voided), Refunded: a.money(x.Refunded, y.Refunded),
	}
}

// taxes is both lists of tax lines, a component at a rate on both once.
func (a *adder) taxes(x, y []TaxLine) []TaxLine {
	out := slices.Clone(x)
	for _, t := range y {
		i := slices.IndexFunc(out, func(u TaxLine) bool { return u.Name == t.Name && u.Rate == t.Rate })
		if i < 0 {
			out = append(out, t)
			continue
		}
		out[i] = TaxLine{Name: t.Name, Rate: t.Rate, Taxable: a.money(out[i].Taxable, t.Taxable), Amount: a.money(out[i].Amount, t.Amount)}
	}
	sortTaxes(out)
	return out
}

// sortTaxes puts tax lines in the report's order: by rate, then by name.
func sortTaxes(t []TaxLine) {
	slices.SortFunc(t, func(x, y TaxLine) int { return cmp.Or(cmp.Compare(x.Rate, y.Rate), cmp.Compare(x.Name, y.Name)) })
}

// addEach is a new map with every key of x and y, a key in both added.
func addEach[K comparable, V any](x, y map[K]V, add func(V, V) V) map[K]V {
	out := make(map[K]V, max(len(x), len(y)))
	maps.Copy(out, x)
	for k, v := range y {
		if have, ok := out[k]; ok {
			v = add(have, v)
		}
		out[k] = v
	}
	return out
}

// addInvoices is two runs of invoice numbers as one: the first issued and
// the last, by when (ADR-691), and at one moment the least and the greatest
// number, which in one series and year, its numbers zero-padded, is the
// same thing. It is the least and the greatest under one order
// (issuedBefore), so runs add up the same however they are grouped.
func addInvoices(x, y Invoices) Invoices {
	switch {
	case x.Count == 0:
		return y
	case y.Count == 0:
		return x
	}
	out := Invoices{Count: x.Count + y.Count, First: x.First, FirstAt: x.FirstAt, Last: x.Last, LastAt: x.LastAt}
	if issuedBefore(y.First, y.FirstAt, x.First, x.FirstAt) {
		out.First, out.FirstAt = y.First, y.FirstAt
	}
	if issuedBefore(x.Last, x.LastAt, y.Last, y.LastAt) {
		out.Last, out.LastAt = y.Last, y.LastAt
	}
	return out
}

// issuedBefore reports whether number a, issued at atA, came before b,
// issued at atB: by time, then by text. A time not known, as in a report
// stored before times were kept, is the zero time and comes first; two such
// runs are ordered by their text, as they always were. One order for all
// three cases, so that adding runs is the same whichever way it is grouped.
func issuedBefore(a string, atA time.Time, b string, atB time.Time) bool {
	if !atA.Equal(atB) {
		return atA.Before(atB)
	}
	return a < b
}

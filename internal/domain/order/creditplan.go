package order

import (
	"fmt"
	"slices"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// CreditRequest is what a credit note should take off the bill: whole units
// of lines, or an amount. Exactly one of the two.
type CreditRequest struct {
	Lines  []CreditItem  `json:"lines,omitempty"`
	Amount *money.Amount `json:"amount,omitempty"`
}

// CreditItem is some units of one line: "one of the two coffees".
type CreditItem struct {
	LineID int64 `json:"line_id"`
	Qty    int64 `json:"qty"`
}

// CreditPlan is a credit note's figures, before it has a number: what the
// planner decided, and what the till shows before anyone approves it.
type CreditPlan struct {
	Lines      []CreditLine
	Taxable    money.Amount
	Tax        money.Amount
	Total      money.Amount
	Components []tax.ComponentTotal
	// Rounding is the bill's cash rounding the plan was made against: the
	// credit note carries it as BillRounding (ADR-544).
	Rounding money.Amount
	// RoundOff is that rounding booked back, where the plan takes a
	// rounded bill to nothing (ADR-695): the note carries it as RoundOff.
	// Zero on every other plan.
	RoundOff money.Amount
	// Exempt is what the plan credits of exempt lines, excluding tax
	// (ADR-696): inside Taxable, printed apart on the note.
	Exempt money.Amount
}

// RoundedTotal is what the credit note gives back: its Total with the
// round-off it books back, its TOTAL as printed.
func (p CreditPlan) RoundedTotal() money.Amount {
	return money.Amount{Minor: p.Total.Minor + p.RoundOff.Minor, Currency: p.Total.Currency}
}

// RoundOffBooked is RoundOff as a credit note carries it: nil where the
// plan books none.
func (p CreditPlan) RoundOffBooked() *money.Amount {
	if p.RoundOff.IsZero() {
		return nil
	}
	r := p.RoundOff
	return &r
}

// PlanCredit works out a credit note against the bill's invoice.
//
// By units, a line's share is its Due times the units over its quantity,
// rounded once, half to even, held to what is left of it; the units that
// finish a line take exactly what is left of it, so a line credited in parts
// comes to its Due and its tax to the paisa.
//
// By amount, the amount is spread over the lines by what each has left to
// credit (money.Allocate). A share that finishes a line takes exactly what is
// left.
//
// Either way a line's share carries tax by one rule (taxOf): each component
// in proportion to what is left of it, worked out on its own, and the line's
// tax their sum, as an invoice's is. CGST and SGST see the same figure and
// come out equal, so the note's rate-wise summary reads like the invoice's
// (EC-2, ADR-545).
func PlanCredit(s State, req CreditRequest) (CreditPlan, error) {
	if !s.Invoiced || len(s.Invoices) == 0 {
		return CreditPlan{}, ErrNotInvoiced
	}
	var (
		lines []CreditLine
		err   error
	)
	switch {
	case len(req.Lines) > 0 && req.Amount != nil:
		return CreditPlan{}, invalid("credit by lines or by an amount, not both")
	case len(req.Lines) > 0:
		lines, err = creditUnits(s, req.Lines)
	case req.Amount != nil:
		lines, err = creditAmount(s, *req.Amount)
	default:
		return CreditPlan{}, invalid("a credit note credits nothing")
	}
	if err != nil {
		return CreditPlan{}, err
	}
	p := summarise(s, lines)
	p.Rounding = s.Totals.Rounding
	p.Exempt = exemptOf(s, lines)
	p.RoundOff = roundOffBack(s, p.Total)
	if err := withinPaid(s, p.RoundedTotal()); err != nil {
		return CreditPlan{}, err
	}
	return p, nil
}

// roundOffBack is the round-off a credit of total books back (ADR-695):
// the bill's cash rounding, rounded down or up, where the credit takes
// the bill to nothing, so that it gives back all the guest paid and the
// round-off the invoice booked is undone with it. Zero for any other
// credit: a part credit gives back its own total (ADR-544).
func roundOffBack(s State, total money.Amount) money.Amount {
	z := money.Amount{Minor: 0, Currency: s.Currency}
	if s.Totals.Rounding.IsZero() || total.Minor != s.Totals.Total.Minor-creditedValue(s.Credits) {
		return z
	}
	return money.Amount{Minor: s.Totals.Rounding.Minor, Currency: s.Currency}
}

// withinPaid refuses a credit that would give back more than the guest paid
// for the bill (ADR-544). The bill as paid is its total with its cash
// rounding, so on a bill rounded down the last paise of its total were
// never paid and no payment holds them: a part credit reaching into them
// could not be refunded. The credit that takes the bill to nothing books
// the round-off back and gives back what was paid (ADR-695), so it is
// always within it; a bill rounded up, or not rounded, never reaches it.
func withinPaid(s State, credit money.Amount) error {
	t := s.Totals
	most := t.Total.Minor + t.Rounding.Minor - t.Credited.Minor
	// Nor less than nothing: a note whose round-off is more than the rest
	// it credits (a bill credited past what was paid by a note not made
	// here) would give back less than nothing (ADR-695).
	if credit.Minor > most || credit.Minor < 0 {
		return fmt.Errorf("%w: the bill was rounded by %d in cash, so %d is left to give back, asked for %d",
			ErrCreditOverPaid, t.Rounding.Minor, max(most, 0), credit.Minor)
	}
	return nil
}

// left is what is still creditable on a line: units, value, tax, and tax by
// component, in the line's component order.
type left struct {
	line       Line
	qty        int64
	amount     money.Amount
	tax        money.Amount
	components []tax.ComponentAmount
	// includesTax: the engine marked the line's price as holding its tax
	// on a bill that added tax to the others (ADR-683).
	includesTax bool
}

func leftOn(s State, id int64) (left, error) {
	i := slices.IndexFunc(s.Lines, func(l Line) bool { return l.ID == id })
	if i < 0 {
		return left{}, fmt.Errorf("%w: %d", ErrLineNotFound, id)
	}
	l := s.Lines[i]
	if l.Status != LineStatusActive {
		return left{}, fmt.Errorf("%w: line %d is %s", ErrLineNotActive, id, l.Status)
	}
	done := s.CreditedFor(id)
	out := left{
		line: l, qty: l.Qty - done.Qty,
		amount: money.Amount{Minor: l.Due.Minor - done.Amount.Minor, Currency: s.Currency},
		tax:    money.Amount{Minor: l.Tax.Minor - done.Tax.Minor, Currency: s.Currency},
	}
	for _, lt := range s.TaxDetail.Lines {
		if lt.LineID != id {
			continue
		}
		out.includesTax = lt.IncludesTax
		for _, c := range lt.Components {
			rest := c.Amount.Minor - done.Components[c.Name].Minor
			out.components = append(out.components, tax.ComponentAmount{Name: c.Name, Rate: c.Rate, Amount: money.Amount{Minor: rest, Currency: s.Currency}})
		}
	}
	return out, nil
}

func creditUnits(s State, items []CreditItem) ([]CreditLine, error) {
	var out []CreditLine
	seen := map[int64]bool{}
	for _, it := range items {
		if seen[it.LineID] {
			return nil, invalid("line %d is asked for twice", it.LineID)
		}
		seen[it.LineID] = true
		l, err := leftOn(s, it.LineID)
		if err != nil {
			return nil, err
		}
		if it.Qty < 1 {
			return nil, invalid("line %d: credit at least one", it.LineID)
		}
		if it.Qty > l.qty {
			return nil, fmt.Errorf("%w: line %d has %d left to credit, asked for %d", ErrOverCredit, it.LineID, l.qty, it.Qty)
		}
		// Units can be left on a line whose value went back by amount: they
		// have nothing left to give back.
		if l.amount.Minor <= 0 {
			return nil, fmt.Errorf("%w: line %d has units left but no value: it was credited by amount", ErrOverCredit, it.LineID)
		}
		amount, comps, taxPart := l.amount, l.components, l.tax
		if it.Qty < l.qty {
			if amount, err = l.line.Due.Scale(it.Qty, l.line.Qty); err != nil {
				return nil, err
			}
			amount.Minor = min(amount.Minor, l.amount.Minor)
			if comps, taxPart, err = l.taxOf(amount); err != nil {
				return nil, err
			}
		}
		cl, err := creditLine(l, it.Qty, amount, taxPart, comps)
		if err != nil {
			return nil, err
		}
		out = append(out, cl)
	}
	return out, nil
}

func creditAmount(s State, amount money.Amount) ([]CreditLine, error) {
	if amount.Currency != s.Currency {
		return nil, fmt.Errorf("%w: a credit in %s on a bill in %s", money.ErrCurrencyMismatch, amount.Currency, s.Currency)
	}
	if amount.Minor <= 0 {
		return nil, invalid("a credit of %d", amount.Minor)
	}
	var (
		rest    []left
		weights []int64
		total   int64
	)
	for _, l := range s.Lines {
		if l.Status != LineStatusActive {
			continue
		}
		lf, err := leftOn(s, l.ID)
		if err != nil {
			return nil, err
		}
		if lf.amount.Minor > 0 {
			rest = append(rest, lf)
			weights = append(weights, lf.amount.Minor)
			total += lf.amount.Minor
		}
	}
	if amount.Minor > total {
		return nil, fmt.Errorf("%w: the bill has %d left to credit, asked for %d", ErrOverCredit, total, amount.Minor)
	}
	shares, err := money.Allocate(amount, weights)
	if err != nil {
		return nil, err
	}
	var out []CreditLine
	for i, share := range shares {
		if share.Minor == 0 {
			continue
		}
		l := rest[i]
		comps, taxPart := l.components, l.tax
		if share.Minor < l.amount.Minor {
			if comps, taxPart, err = l.taxOf(share); err != nil {
				return nil, err
			}
		}
		cl, err := creditLine(l, 0, share, taxPart, comps)
		if err != nil {
			return nil, err
		}
		out = append(out, cl)
	}
	return out, nil
}

// taxOf is the tax a share of what is left of a line carries, worked out
// component by component (EC-2, ADR-545): each component's share is what
// is left of it times the share over the value left, half to even, held to
// what is left of it, and the line's tax is their sum. CGST and SGST are
// equal on the invoice and every credit takes them alike, so they see the
// same figure and come out equal, as the invoice's do; a sum split after
// the fact gave an odd paisa to one of them. Units and amounts take tax by
// this one rule, so neither can leave a line out of proportion for the
// other (a review found units taxed from the line as invoiced leaving a
// line with a paisa of value and two of tax).
//
// What is left may never carry more tax than value, or it could not be
// credited: where rounding would leave that, the share takes a paisa more
// of every component at a time until it does not, so CGST and SGST stay
// equal. A line with no components (an untaxed venue's) scales its tax.
func (l left) taxOf(share money.Amount) ([]tax.ComponentAmount, money.Amount, error) {
	keep := l.amount.Minor - share.Minor // the value left after this share
	if len(l.components) == 0 {
		t, err := l.tax.Scale(share.Minor, l.amount.Minor)
		if err != nil {
			return nil, money.Amount{}, err
		}
		t.Minor = min(max(t.Minor, l.tax.Minor-keep), l.tax.Minor)
		return nil, t, nil
	}
	parts := make([]tax.ComponentAmount, len(l.components))
	var sum int64
	for i, c := range l.components {
		part, err := c.Amount.Scale(share.Minor, l.amount.Minor)
		if err != nil {
			return nil, money.Amount{}, err
		}
		part.Minor = min(part.Minor, c.Amount.Minor)
		parts[i] = tax.ComponentAmount{Name: c.Name, Rate: c.Rate, Amount: part}
		sum += part.Minor
	}
	for short := l.tax.Minor - sum - keep; short > 0; {
		took := false
		for i := range parts {
			if parts[i].Amount.Minor < l.components[i].Amount.Minor {
				parts[i].Amount.Minor++
				sum++
				short--
				took = true
			}
		}
		if !took {
			break
		}
	}
	return parts, money.Amount{Minor: sum, Currency: l.tax.Currency}, nil
}

// creditLine builds one line of the note from its share and its tax, by
// component where the line has components.
func creditLine(l left, qty int64, amount, taxPart money.Amount, comps []tax.ComponentAmount) (CreditLine, error) {
	cl := CreditLine{
		LineID: l.line.ID, Name: l.line.Name, Qty: qty, Amount: amount, Tax: taxPart,
		Taxable:          money.Amount{Minor: amount.Minor - taxPart.Minor, Currency: amount.Currency},
		PriceIncludesTax: l.includesTax,
	}
	if cl.Taxable.Minor < 0 {
		return CreditLine{}, invalid("line %d: a credit of %d would carry tax %d, more than itself", l.line.ID, amount.Minor, taxPart.Minor)
	}
	if len(comps) == 0 || taxPart.Minor == 0 {
		return cl, nil
	}
	cl.Components = slices.Clone(comps)
	return cl, nil
}

// summarise adds the lines up, and sums the tax by component and rate the
// way an invoice's summary does.
func summarise(s State, lines []CreditLine) CreditPlan {
	z := money.Amount{Minor: 0, Currency: s.Currency}
	p := CreditPlan{Lines: lines, Taxable: z, Tax: z, Total: z}
	type key struct {
		name string
		rate tax.Rate
	}
	index := map[key]int{}
	for _, l := range lines {
		p.Taxable.Minor += l.Taxable.Minor
		p.Tax.Minor += l.Tax.Minor
		p.Total.Minor += l.Amount.Minor
		for _, c := range l.Components {
			k := key{c.Name, c.Rate}
			i, ok := index[k]
			if !ok {
				i = len(p.Components)
				index[k] = i
				p.Components = append(p.Components, tax.ComponentTotal{Name: c.Name, Rate: c.Rate, Taxable: z, Amount: z})
			}
			p.Components[i].Taxable.Minor += l.Taxable.Minor
			p.Components[i].Amount.Minor += c.Amount.Minor
		}
	}
	return p
}

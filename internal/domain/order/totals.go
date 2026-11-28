package order

import (
	"fmt"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// recompute derives every figure in State from the lines, discounts and
// tenders, then derives the status and checks the move against the order
// machine. It runs after every event, so a figure is never stale and an event
// that breaks an invariant fails at its own seq.
//
// The order of operations is the rule: line gross, then line discounts off
// each line, then order discounts off what is left. Each percentage is
// rounded once, half to even, by money.Mul. Nothing here is a float.
func (p *projector) recompute() error {
	if err := p.lineFigures(); err != nil {
		return err
	}
	t, err := p.orderFigures()
	if err != nil {
		return err
	}
	p.s.Totals = t
	return p.moveTo(p.status())
}

// moveTo sets the derived status, checking the change against the order
// machine. A legal stream never fails here; if one does, the projection and
// the machine disagree, and refusing the event is safer than guessing which
// is right.
func (p *projector) moveTo(next Status) error {
	if p.s.Status != "" && next != p.s.Status {
		if _, err := TransitionOrder(p.s.Status, next); err != nil {
			return err
		}
	}
	p.s.Status = next
	return nil
}

// lineFigures sets Gross, Discount and Net on every line and Value on every
// line discount.
func (p *projector) lineFigures() error {
	cur := p.s.Currency
	for i := range p.s.Lines {
		l := &p.s.Lines[i]
		unit, err := money.Sum(cur, l.UnitPrice)
		for _, m := range l.Modifiers {
			if err == nil {
				unit, err = unit.Add(m.Price)
			}
		}
		l.PackingCharged = p.zero()
		if err == nil && p.packs() && l.Packing.Minor > 0 {
			if unit, err = unit.Add(l.Packing); err == nil {
				l.PackingCharged, err = l.Packing.Times(l.Qty)
			}
		}
		if err != nil {
			return fmt.Errorf("pricing line %d: %w", l.ID, err)
		}
		if l.Gross, err = unit.Times(l.Qty); err != nil {
			return fmt.Errorf("pricing line %d: %w", l.ID, err)
		}
		l.Discount, l.Net = p.zero(), p.zero()
	}

	for i := range p.s.Discounts {
		d := &p.s.Discounts[i]
		if d.Scope != ScopeLine {
			continue
		}
		d.Value = p.zero()
		l, err := p.line(d.LineID)
		if err != nil {
			// Its line left when the order joined another's bill (ADR-647):
			// the discount is the order's history, and takes nothing off.
			if _, moved := p.s.LineEver(d.LineID); moved {
				continue
			}
			return err
		}
		if l.Status != LineStatusActive || d.Removed {
			continue
		}
		if d.Value, err = discountValue(*d, l.Gross); err != nil {
			return err
		}
		if l.Discount, err = l.Discount.Add(d.Value); err != nil {
			return err
		}
	}

	for i := range p.s.Lines {
		l := &p.s.Lines[i]
		if l.Status != LineStatusActive {
			continue
		}
		if l.Discount.Minor > l.Gross.Minor {
			return fmt.Errorf("%w: line %d is worth %d, discounted %d", ErrDiscountExceedsValue, l.ID, l.Gross.Minor, l.Discount.Minor)
		}
		net, err := l.Gross.Sub(l.Discount)
		if err != nil {
			return err
		}
		l.Net = net
	}
	return nil
}

// packs reports whether the order's food leaves the venue, so a line's
// packing is in its price (ADR-627): takeaway and delivery, never dine-in.
func (p *projector) packs() bool {
	return p.s.Service != ServiceDineIn
}

// orderFigures sums the lines, applies order discounts, and settles the
// balance against the tenders and refunds.
func (p *projector) orderFigures() (Totals, error) {
	var sum summer
	t := Totals{}
	z := p.zero()
	t.Gross, t.LineDiscounts, t.Voided, t.Comped, t.Packing = z, z, z, z, z
	for _, l := range p.s.Lines {
		switch l.Status {
		case LineStatusActive:
			t.Gross = sum.add(t.Gross, l.Gross)
			t.Packing = sum.add(t.Packing, l.PackingCharged)
			t.LineDiscounts = sum.add(t.LineDiscounts, l.Discount)
		case LineStatusVoided:
			t.Voided = sum.add(t.Voided, l.Gross)
		case LineStatusComped:
			t.Comped = sum.add(t.Comped, l.Gross)
		}
	}
	base := sum.sub(t.Gross, t.LineDiscounts)
	if sum.err != nil {
		return Totals{}, sum.err
	}

	orderDiscounts, err := p.orderDiscounts(base)
	if err != nil {
		return Totals{}, err
	}
	t.OrderDiscounts = orderDiscounts
	t.Subtotal = sum.sub(base, t.OrderDiscounts)
	if sum.err != nil {
		return Totals{}, sum.err
	}
	if err := p.taxFigures(&t); err != nil {
		return Totals{}, err
	}

	t.Paid, t.Tips, t.Refunded = z, z, z
	for _, tn := range p.s.Tenders {
		if tn.Status == PaymentStatusVoided {
			continue
		}
		t.Paid = sum.add(t.Paid, tn.Amount)
		t.Tips = sum.add(t.Tips, tn.Tip)
	}
	for _, r := range p.s.Refunds {
		t.Refunded = sum.add(t.Refunded, r.Amount)
	}
	t.NetPaid = sum.sub(t.Paid, t.Refunded)
	// Credited is what the credit notes give back: their TOTALs as
	// printed, a round-off booked back included (ADR-695), so a bill
	// credited to nothing owes the guest what they paid.
	t.Credited = z
	for _, c := range p.s.Credits {
		t.Credited = sum.add(t.Credited, c.RoundedTotal())
	}
	t.BalanceDue = sum.sub(sum.sub(t.Total, t.Credited), t.NetPaid)
	if sum.err != nil {
		return Totals{}, sum.err
	}
	return p.roundCash(t)
}

// roundCash applies the venue's cash rounding, once, at the end (ADR-377):
// CashDue is what cash pays now, the balance rounded to the step; and once
// the cash on the bill is exactly what cash owed rounded to the step, the
// difference is Rounding and the balance is nothing. Only then: a cash
// tender short of that by any other amount leaves the shortfall due, so
// nothing is written off that the rule did not round. A bill settled by
// card or UPI, which pay to the paisa, is never rounded.
func (p *projector) roundCash(t Totals) (Totals, error) {
	t.CashDue, t.Rounding = t.BalanceDue, p.zero()
	if p.s.RoundingStands {
		return p.roundingStands(t)
	}
	step := p.s.CashRoundingStep
	if step <= 1 {
		return t, nil
	}
	cashNet, err := p.cashNet()
	if err != nil {
		return Totals{}, err
	}
	if cashNet.Minor > 0 {
		// What cash owed: the bill less the credits and what the other
		// methods paid net. Cash that paid exactly that, rounded, settles.
		otherNet, err := t.NetPaid.Sub(cashNet)
		if err != nil {
			return Totals{}, err
		}
		owedToCash, err := t.Total.Sub(t.Credited)
		if err != nil {
			return Totals{}, err
		}
		if owedToCash, err = owedToCash.Sub(otherNet); err != nil {
			return Totals{}, err
		}
		if owedToCash.Minor > 0 {
			rounded, err := owedToCash.RoundToNearestBy(step, p.cashRule())
			if err != nil {
				return Totals{}, err
			}
			if cashNet.Minor == rounded.Minor && rounded.Minor != owedToCash.Minor {
				rounding, err := cashNet.Sub(owedToCash)
				if err != nil {
					return Totals{}, err
				}
				t.Rounding, t.BalanceDue, t.CashDue = rounding, p.zero(), p.zero()
				return t, nil
			}
		}
	}
	if t.BalanceDue.Minor > 0 {
		rounded, err := t.BalanceDue.RoundToNearestBy(step, p.cashRule())
		if err != nil {
			return Totals{}, err
		}
		t.CashDue = rounded
	}
	return t, nil
}

// cashRule is how the order settles cash exactly half a step between two:
// the venue's rule as it opened (ADR-548), or half to even for an order
// opened before there was one.
func (p *projector) cashRule() money.Rule {
	if p.s.CashRoundingRule == "" {
		return money.HalfEven
	}
	return p.s.CashRoundingRule
}

// roundingStands is the balance once a credit note that says the bill's
// rounding stands on it (ADR-544; one issued before keeps the rule above,
// so a stored stream projects as it did). The rounding is what it was as
// that note found it, the invoice's round-off, and is not worked out again
// from what the credits leave: worked out again it fell away (EC-1), so a bill rounded
// down owed the guest its round-off less than each credit, and one rounded
// up owed the round-off more. The balance is the bill as it was paid, its
// total with that rounding, less what is credited and what is paid net; on
// a settled bill what is owed back is the credits less their refunds, to
// the paisa. Nothing more is rounded: cash after a credit pays to the
// paisa, since no document would carry a new round-off.
func (p *projector) roundingStands(t Totals) (Totals, error) {
	rounding := p.s.RoundingAtCredit
	if rounding.IsZero() {
		rounding = p.zero()
	}
	due, err := t.BalanceDue.Add(rounding)
	if err != nil {
		return Totals{}, err
	}
	t.Rounding, t.BalanceDue, t.CashDue = rounding, due, due
	return t, nil
}

// cashNet is what the cash tenders standing on the bill paid, less what was
// refunded against them.
func (p *projector) cashNet() (money.Amount, error) {
	net := p.zero()
	cash := map[int64]bool{}
	var err error
	for _, tn := range p.s.Tenders {
		if tn.Method != PaymentCash || tn.Status == PaymentStatusVoided {
			continue
		}
		cash[tn.ID] = true
		if net, err = net.Add(tn.Amount); err != nil {
			return money.Amount{}, err
		}
	}
	for _, r := range p.s.Refunds {
		if !cash[r.AgainstPaymentID] {
			continue
		}
		if net, err = net.Sub(r.Amount); err != nil {
			return money.Amount{}, err
		}
	}
	return net, nil
}

// orderDiscounts values every order discount against base, the order after
// line discounts, and checks they do not take off more than base.
func (p *projector) orderDiscounts(base money.Amount) (money.Amount, error) {
	total := p.zero()
	for i := range p.s.Discounts {
		d := &p.s.Discounts[i]
		if d.Scope != ScopeOrder {
			continue
		}
		if d.Removed {
			d.Value = p.zero()
			continue
		}
		v, err := discountValue(*d, base)
		if err != nil {
			return money.Amount{}, err
		}
		d.Value = v
		if total, err = total.Add(v); err != nil {
			return money.Amount{}, err
		}
	}
	if total.Minor > base.Minor {
		return money.Amount{}, fmt.Errorf("%w: order is worth %d, discounted %d", ErrDiscountExceedsValue, base.Minor, total.Minor)
	}
	return total, nil
}

// taxFigures spreads the order discounts over the active lines, in
// proportion to what each is worth, then asks the venue's tax profile for the
// tax on what each line is left with. It sets Taxable, Tax and Total, each
// line's OrderDiscount and Tax, and the TaxDetail snapshot.
func (p *projector) taxFigures(t *Totals) error {
	var active []*Line
	for i := range p.s.Lines {
		l := &p.s.Lines[i]
		l.OrderDiscount, l.Tax, l.Due = p.zero(), p.zero(), p.zero()
		if l.Status == LineStatusActive {
			active = append(active, l)
		}
	}
	weights := make([]int64, len(active))
	for i, l := range active {
		weights[i] = l.Net.Minor
	}
	shares, err := money.Allocate(t.OrderDiscounts, weights)
	if err != nil {
		return fmt.Errorf("spreading order discounts: %w", err)
	}
	for i, l := range active {
		l.OrderDiscount = shares[i]
	}

	if p.taxes.Profile == nil {
		t.Taxable, t.Tax, t.Total = t.Subtotal, p.zero(), t.Subtotal
		p.s.TaxDetail = tax.TaxResult{}
		return p.lineDues(active, nil, t.Total)
	}
	lines := make([]tax.Line, len(active))
	for i, l := range active {
		amount, err := l.Net.Sub(l.OrderDiscount)
		if err != nil {
			return err
		}
		lines[i] = tax.Line{
			ID: l.ID, Name: l.Name, HSN: l.HSN, Amount: amount, Rate: l.TaxRate, Exempt: l.TaxExempt,
			IncludesTax: l.PriceIncludesTax,
		}
	}
	res, err := p.taxes.Profile.Compute(lines, p.taxes.Venue)
	if err != nil {
		return fmt.Errorf("computing tax: %w", err)
	}
	// The profile says, line by line, which prices held their tax: a line
	// whose class says so, unless the profile always adds it (ADR-683).
	onTop := make([]bool, len(active))
	for i, l := range active {
		l.Tax = res.Lines[i].Tax
		onTop[i] = res.Pricing == tax.Exclusive && !res.Lines[i].IncludesTax
	}
	// The profile sees exactly the subtotal, split by line, so one of these
	// must hold. If neither does, the bill and its tax disagree.
	if res.Gross != t.Subtotal {
		return fmt.Errorf("%w: tax was computed on %d, the subtotal is %d", ErrTaxConfig, res.Gross.Minor, t.Subtotal.Minor)
	}
	t.Taxable, t.Tax, t.Total = res.Taxable, res.Tax, res.Total
	p.s.TaxDetail = res
	return p.lineDues(active, onTop, t.Total)
}

// lineDues sets what the guest pays for each active line and checks the
// lines add up to the bill. onTop says, for each active line, whether the
// bill adds the line's tax to its price: under exclusive pricing, on a line
// whose price does not hold it already. Nil, untaxed: every price is due as
// it is.
func (p *projector) lineDues(active []*Line, onTop []bool, total money.Amount) error {
	var sum summer
	dues := p.zero()
	for i, l := range active {
		l.Due = sum.sub(l.Net, l.OrderDiscount)
		if onTop != nil && onTop[i] {
			l.Due = sum.add(l.Due, l.Tax)
		}
		dues = sum.add(dues, l.Due)
	}
	if sum.err != nil {
		return sum.err
	}
	if dues != total {
		return fmt.Errorf("%w: lines are due %d, the bill is %d", ErrTaxConfig, dues.Minor, total.Minor)
	}
	return nil
}

// discountValue is what a discount takes off base. Percentages are taken of
// base and rounded half to even; amounts are what they say.
func discountValue(d Discount, base money.Amount) (money.Amount, error) {
	if d.Kind == DiscountPercent {
		return base.Mul(d.BasisPoints)
	}
	return *d.Amount, nil
}

// status derives the order's status. Closed wins; then a reopen, until the
// next close; then any live tender makes it settling.
func (p *projector) status() Status {
	switch {
	case p.closed:
		return StatusClosed
	case p.reopened:
		return StatusReopened
	case p.held:
		return StatusHeld
	}
	for _, t := range p.s.Tenders {
		if t.Status == PaymentStatusCaptured {
			return StatusSettling
		}
	}
	return StatusOpen
}

// summer chains money additions and keeps the first error, so a column of
// totals reads as a column and not as a ladder of if err != nil.
type summer struct{ err error }

func (s *summer) add(a, b money.Amount) money.Amount {
	if s.err != nil {
		return a
	}
	r, err := a.Add(b)
	if err != nil {
		s.err = err
		return a
	}
	return r
}

func (s *summer) sub(a, b money.Amount) money.Amount {
	if s.err != nil {
		return a
	}
	r, err := a.Sub(b)
	if err != nil {
		s.err = err
		return a
	}
	return r
}

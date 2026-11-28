package order

import (
	"github.com/mez-pos/mez/internal/domain/money"
)

// The exempt value on a tax document (Phase 20 Task 7b, ADR-696). A bill
// with an exempt line charges tax on its other lines only, so a document's
// "Taxable value" is theirs, and the exempt lines' value is a line of its
// own above it: each tax reads against the value it was charged on (the
// audit's EC-16). A nil-rated line, at 0% and not exempt, is a taxable
// supply at no tax, and stays in the taxable value.

// ExemptValue is what the bill's active exempt lines are worth, excluding
// tax, as the tax engine valued them: their share of any order discount
// taken off. Zero on a bill with none, and on an untaxed venue's, whose tax
// detail is empty.
func (s State) ExemptValue() money.Amount {
	exempt := map[int64]bool{}
	for _, l := range s.Lines {
		if l.Status == LineStatusActive && l.TaxExempt {
			exempt[l.ID] = true
		}
	}
	sum := money.Amount{Minor: 0, Currency: s.Currency}
	for _, lt := range s.TaxDetail.Lines {
		if exempt[lt.LineID] {
			sum.Minor += lt.Taxable.Minor
		}
	}
	return sum
}

// TaxedValue is the document's "Taxable value": the bill's value excluding
// tax, less what its exempt lines are worth (ADR-696). Taxable on a
// snapshot that names no exempt value, every one from before.
func (p InvoicePrices) TaxedValue() money.Amount {
	return money.Amount{Minor: p.Taxable.Minor - p.Exempt.Minor, Currency: p.Taxable.Currency}
}

// checkExempt holds a price snapshot's exempt value to the bill's: a
// document whose words split its value otherwise than its lines do is not
// this bill's. A snapshot with none is taken, as every one from before is,
// and so is any on an order opened before orders kept their taxes
// (ADR-374): it is folded by the venue's taxes as they are now, which may
// have moved since it was invoiced, and an order that no longer projects
// cannot be read at all, which is worse than words it cannot check.
func (p *projector) checkExempt(what string, exempt money.Amount) error {
	if exempt.IsZero() || p.s.Taxes == nil {
		return nil
	}
	if want := p.s.ExemptValue(); exempt != want {
		return invalid("%s exempt value is %d, the bill's exempt lines are worth %d", what, exempt.Minor, want.Minor)
	}
	return nil
}

// exemptOf is what a credit note's lines credit of exempt lines: their
// value excluding tax, an exempt line carrying none (ADR-696). Only lines
// the bill's tax detail has, as its invoice's figure counts them: an
// untaxed venue's bill has none, and so names no exempt value.
func exemptOf(s State, lines []CreditLine) money.Amount {
	taxed := map[int64]bool{}
	for _, lt := range s.TaxDetail.Lines {
		taxed[lt.LineID] = true
	}
	exempt := map[int64]bool{}
	for _, l := range s.Lines {
		if l.TaxExempt && taxed[l.ID] {
			exempt[l.ID] = true
		}
	}
	sum := money.Amount{Minor: 0, Currency: s.Currency}
	for _, cl := range lines {
		if exempt[cl.LineID] {
			sum.Minor += cl.Taxable.Minor
		}
	}
	return sum
}

// checkCreditExempt holds a credit note's exempt value to its lines, on an
// order that kept its taxes, as checkExempt does.
func (p *projector) checkCreditExempt(pl CreditNoteIssued) error {
	if pl.Exempt.IsZero() || p.s.Taxes == nil {
		return nil
	}
	if want := exemptOf(p.s, pl.Lines); pl.Exempt != want {
		return invalid("the credit note's exempt value is %d, its exempt lines are worth %d", pl.Exempt.Minor, want.Minor)
	}
	return nil
}

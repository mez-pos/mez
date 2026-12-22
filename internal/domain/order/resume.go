package order

import (
	"slices"

	"github.com/mez-pos/mez/internal/domain/tax"
)

// ProjectionVersion names the rules Project folds by and the shape of State.
// A stored snapshot records the version it was projected under, and one from
// any other version is ignored and rebuilt from events.
//
// Bump it in the same commit as any change that makes an old State wrong for
// the same events: a new field, a changed rule, a changed rounding. Leaving it
// alone after such a change serves stale snapshots until they happen to be
// retaken, which is the one way a snapshot can disagree with its events.
//
// 11: Invoice.ReceiptPrinted (Phase 19 Task 9b). An older snapshot has it
// false for an invoice whose receipt printed with the payment.
//
// 12: State.RoundingStands and RoundingAtCredit: a bill credited by a note
// that carries its rounding keeps that rounding (Phase 20 Task 2a,
// ADR-544). An older snapshot has neither field; rebuilt, a bill credited
// before keeps the old rule, as its events say.
//
// 13: State.CashRoundingRule: cash exactly half a step between two settles
// by the venue's rule as the order opened, half up by default (Phase 20
// Task 5, ADR-548). An older snapshot has none, which is half to even, as
// its events say.
//
// 14: a ticket.recalled with remake clears its ticket's dishes' done marks
// (Phase 20 Task 25f3, ADR-597). Every event before it has no remake and
// folds as it did; the bump is for an older build on the same database,
// which reads a remake as a plain recall and would store a snapshot with a
// dish still done that this build would trust.
//
// 15: Line.Packing and PackingCharged, Totals.Packing: a line's packing is
// in its price on a takeaway or a delivery (Phase 20 Task 35b1, ADR-627).
// Every line before has none and folds to the same money; the bump is for
// the new fields, and for an older build on the same database, which would
// price a packed line without its packing and store that.
//
// 16: State.Buyer and Invoice.Buyer: who the bill is to, named by buyer.set
// and taken off by buyer.cleared until the invoice keeps it (Phase 20 Task
// 36b1, ADR-633). Every order before names nobody and folds as it did; the
// bump is for the new fields. An older build does not know the two events
// at all: it stops at one (ErrUnknownEventType) and never folds past it.
//
// 17: State.JoinedInto, Moved and TookIn, and Line.CarriedFrom: two parties
// become one bill (Phase 20 Task 37c, ADR-644, ADR-647). Every order before
// has none and folds as it did; the bump is for the new fields. An older
// build does not know the four events at all and stops at one.
//
// 18: Credit.RoundOff, and Totals.Credited with it: the credit note that
// takes a rounded bill to nothing books the round-off back (Phase 20 Task
// 2b, ADR-695). Every note before books none and folds to the same money;
// the bump is for the new field, and for an older build on the same
// database, which would read such a note's bill as owing the guest its
// round-off and store that.
//
// 19: Invoice.IssuedAt and Credit.AgainstInvoiceAt: a credit note gives its
// invoice's date (Phase 20 Task 64, ADR-716). Every order before folds to
// the same money; the bump is for the new fields, which an older snapshot
// has as zero.
//
// 20: Invoice.Rounding, the round-off an invoice printed, which
// RoundingPaidAgain reads, so the paper, the till and the Z-report count a
// payment taken again's rounding by one rule (Phase 20 Task 65b, ADR-718).
// Every order before folds to the same money; the bump is for the new
// field, which an older snapshot has as zero.
//
// 21: Line.DoneUnits, the portions of a line made, each by a
// ticket.line_done naming its unit (ADR-742). Every event before names none
// and folds as it did; the bump is for the new field, and for an older build
// on the same database, which reads the first portion as the whole line and
// refuses the second as done already, so the order cannot be read at all.
const ProjectionVersion = 21

// Resume carries a projection on from a State that Project or Resume
// returned, folding in the events after it. It is the same fold with the same
// checks: the first event must be from.LastSeq+1, and an event that could not
// have happened is a *ProjectionError.
//
// Resume(Project(events[:k]), events[k:]) equals Project(events) for every
// k, under the same taxes. That is what makes a snapshot an optimisation and
// never a second source of truth. A zero from is a projection from scratch.
//
// from is not modified, and the result does not alias it.
func Resume(from State, events []Event, taxes Taxes) (State, error) {
	if from.LastSeq == 0 {
		return Project(events, taxes)
	}
	// The taxes the order opened under stand over the venue's (ADR-374).
	if from.Taxes != nil {
		frozen, err := from.Taxes.Taxes()
		if err != nil {
			return State{}, err
		}
		taxes = frozen
	}
	p := projector{
		taxes:    taxes,
		s:        from.clone(),
		opened:   true,
		closed:   from.Status == StatusClosed,
		reopened: from.Status == StatusReopened,
		held:     from.Status == StatusHeld,
		invoiced: from.Invoiced,
	}
	for i, e := range events {
		if err := p.step(from.LastSeq+int64(i+1), e); err != nil {
			return State{}, &ProjectionError{Seq: e.Seq, Type: e.Type, Err: err}
		}
	}
	return p.s, nil
}

// clone is a deep copy. The projector edits lines, tenders and tickets in
// place, so resuming from a State that shared their backing arrays would
// rewrite the caller's copy. Nil slices stay nil, so a clone compares equal
// to its original.
func (s State) clone() State {
	c := s
	c.Taxes = s.Taxes.clone()
	c.Lines = slices.Clone(s.Lines)
	for i := range c.Lines {
		c.Lines[i].Modifiers = slices.Clone(s.Lines[i].Modifiers)
		c.Lines[i].DoneUnits = slices.Clone(s.Lines[i].DoneUnits)
	}
	c.Discounts = slices.Clone(s.Discounts)
	for i, d := range c.Discounts {
		if d.Amount != nil {
			amount := *d.Amount
			c.Discounts[i].Amount = &amount
		}
	}
	c.Joined = slices.Clone(s.Joined)
	c.Moved = slices.Clone(s.Moved)
	for i := range c.Moved {
		c.Moved[i].Modifiers = slices.Clone(s.Moved[i].Modifiers)
		c.Moved[i].DoneUnits = slices.Clone(s.Moved[i].DoneUnits)
	}
	c.TookIn = slices.Clone(s.TookIn)
	if s.JoinedInto != nil {
		into := *s.JoinedInto
		c.JoinedInto = &into
	}
	c.Notes = slices.Clone(s.Notes)
	c.FiredCourses = slices.Clone(s.FiredCourses)
	c.Tickets = slices.Clone(s.Tickets)
	for i := range c.Tickets {
		c.Tickets[i].LineIDs = slices.Clone(s.Tickets[i].LineIDs)
	}
	c.Tenders = slices.Clone(s.Tenders)
	c.Refunds = slices.Clone(s.Refunds)
	c.Invoices = slices.Clone(s.Invoices)
	for i := range c.Invoices {
		c.Invoices[i].Buyer = s.Invoices[i].Buyer.Clone()
	}
	c.Buyer = s.Buyer.Clone()
	c.Credits = slices.Clone(s.Credits)
	for i := range c.Credits {
		c.Credits[i].Lines = cloneCreditLines(s.Credits[i].Lines)
	}
	c.TaxDetail = cloneTaxResult(s.TaxDetail)
	return c
}

func cloneTaxResult(r tax.TaxResult) tax.TaxResult {
	c := r
	c.Lines = slices.Clone(r.Lines)
	for i := range c.Lines {
		c.Lines[i].Components = slices.Clone(r.Lines[i].Components)
	}
	c.Components = slices.Clone(r.Components)
	return c
}

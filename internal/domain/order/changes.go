package order

import "slices"

// What changes for the kitchen once a ticket is sent (ADR-446). A line's
// quantity and choices are locked once it is sent (ErrLineInKitchen), so
// what can still change is a void, a line's note and the order's note. The
// board marks a ticket CHANGED by this rule, and the printer prints a
// ticket headed VOIDED or CHANGED by it (Phase 19 Task 16a2): one rule, so
// the paper and the screen never disagree.

// kitchenChange is what p changes for the kitchen: the line it touches, or
// 0 for every line (the order's note); ok is false for a payload that
// changes nothing to make. voided says whether a line is voided: a note on
// a voided line ("sent back: too salty") is history, not something to make.
// A comp, a discount, a payment and a recall change nothing to make.
func kitchenChange(p Payload, voided func(int64) bool) (lineID int64, ok bool) {
	switch pl := p.(type) {
	case LineVoided:
		return pl.LineID, true
	case NoteAdded:
		if pl.Scope != ScopeLine {
			return 0, true
		}
		if voided(pl.LineID) {
			return 0, false
		}
		return pl.LineID, true
	}
	return 0, false
}

// TicketsChangedBy is the tickets already sent that p changes for the
// kitchen, read against the order after p: a void or a note of one of
// their lines, or the order's note, which changes them all. None for any
// other payload, and none for a change to lines not sent yet, which go out
// with their ticket.
func (s State) TicketsChangedBy(p Payload) []Ticket {
	lineID, ok := kitchenChange(p, s.lineVoided)
	if !ok {
		return nil
	}
	var out []Ticket
	for _, t := range s.Tickets {
		if lineID == 0 || slices.Contains(t.LineIDs, lineID) {
			out = append(out, t)
		}
	}
	return out
}

// lineVoided reports whether line id is voided.
func (s State) lineVoided(id int64) bool {
	for _, l := range s.Lines {
		if l.ID == id {
			return l.Status == LineStatusVoided
		}
	}
	return false
}

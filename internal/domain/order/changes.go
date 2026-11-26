package order

import (
	"slices"

	"github.com/mez-pos/mez/internal/domain/kitchen"
)

// What changes for the kitchen once a ticket is sent (ADR-446). A line's
// quantity and choices are locked once it is sent (ErrLineInKitchen), so
// what can still change is a void, a line's note, the order's note, and
// where it goes: the party moved to another table (EC-17, ADR-589). The
// board marks a ticket CHANGED by this rule, and the printer prints a
// ticket headed VOIDED, CHANGED or MOVED by it (Phase 19 Task 16a2): one
// rule, so the paper and the screen never disagree.

// kitchenChange is which tickets p changes for the kitchen, as a test of a
// ticket; nil for a payload that changes nothing to make or to take.
// voided says whether a line is voided: a note on a voided line ("sent
// back: too salty") is history, not something to make. A comp, a
// discount, a payment and a recall change nothing to make; a table joined
// or parted leaves the party at its own table, where the dishes still go.
func kitchenChange(p Payload, voided func(int64) bool) func(Ticket) bool {
	switch pl := p.(type) {
	case LineVoided:
		return holding(pl.LineID)
	case NoteAdded:
		if pl.Scope != ScopeLine {
			return everyTicket
		}
		if voided(pl.LineID) {
			return nil
		}
		return holding(pl.LineID)
	case OrderTableChanged:
		return stillToGo(voided)
	}
	return nil
}

// holding is the tickets with line id on them.
func holding(id int64) func(Ticket) bool {
	return func(t Ticket) bool { return slices.Contains(t.LineIDs, id) }
}

// everyTicket is every ticket the order has sent: its note is read at each.
func everyTicket(Ticket) bool { return true }

// stillToGo is a ticket still to go to the table, in the kitchen or on the
// pass: the one a move changes. One served went to the old table, and the
// party takes it with them; one with every dish voided has nothing to take
// (NothingToMake, read through voided as the rest of this rule reads it).
func stillToGo(voided func(int64) bool) func(Ticket) bool {
	return func(t Ticket) bool {
		if t.Status == kitchen.TicketCollected {
			return false
		}
		return slices.ContainsFunc(t.LineIDs, func(id int64) bool { return !voided(id) })
	}
}

// TicketsChangedBy is the tickets already sent that e changes for the
// kitchen, read against the order after e: a void or a note of one of
// their lines, the order's note, which changes them all, or a move, which
// changes every one not yet served. None for any other payload, and none
// for a change to lines not sent yet, which go out with their ticket.
//
// Sent before e, that is: a guest's round appends its notes and then the
// tickets they go out on in one command (ADR-600), and the order after it
// holds those tickets too. A ticket sent after e carries it already, as the
// board, which replays the events in order, says by not marking it.
func (s State) TicketsChangedBy(e Event) []Ticket {
	touches := kitchenChange(e.Payload, s.lineVoided)
	if touches == nil {
		return nil
	}
	var out []Ticket
	for _, t := range s.Tickets {
		if t.Seq < e.Seq && touches(t) {
			out = append(out, t)
		}
	}
	return out
}

// ReachesItsStations is whether p is to reach every station holding one of
// the order's tickets at once, though it names none (EC-17, ADR-589): a
// move and a note, each a change to tickets already sent by this rule, and
// an order joining another's bill, whose tickets leave every board that
// held one (ADR-649). A ticket's own events and a void name their station,
// and reach it by that.
func ReachesItsStations(p Payload) bool {
	switch p.(type) {
	case OrderTableChanged, NoteAdded, OrderJoinedInto:
		return true
	}
	return false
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

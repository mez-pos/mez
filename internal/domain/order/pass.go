package order

import (
	"time"

	"github.com/mez-pos/mez/internal/domain/kitchen"
)

// Pass is what of an order waits on the kitchen's pass for someone to take
// it to the guests (Phase 19 Task 19a, ADR-487): what a waiter's home says
// first, "T3 · Ready at the pass".
type Pass struct {
	// Since is when the earliest of it was put on the pass: how long it has
	// waited. Zero with nothing there.
	Since time.Time
	// Dishes is how many dishes wait there: the quantities of the lines on
	// those tickets, a line voided since it was sent not counted.
	Dishes int64
}

// GoneFromPass reports whether the boards have let the ticket go unserved:
// bumped to the pass before passSince, when their recall window began
// (ADR-487). Every screen takes such a ticket as served, as the boards show
// it, so the till and the waiter say one word of the same dish (Phase 20
// Task 53). One served is taken, not let go; one not yet bumped is not on
// the pass at all.
func (t Ticket) GoneFromPass(passSince time.Time) bool {
	return t.Status == kitchen.TicketReady && t.ReadyAt.Before(passSince)
}

// WaitingAtThePass reports what of the order waits on the pass, as dishes:
// its tickets bumped and not yet served, put there since passSince, the
// oldest a ticket on the pass may be and still be on the boards (the recall
// window). A ticket the boards have let go is not waited for here either.
// OnThePass, by contrast, is every ticket on the pass, by seq.
func (s State) WaitingAtThePass(passSince time.Time) Pass {
	qty := make(map[int64]int64, len(s.Lines))
	for _, l := range s.Lines {
		if l.Status != LineStatusVoided {
			qty[l.ID] = l.Qty
		}
	}
	var p Pass
	for _, t := range s.Tickets {
		if t.Status != kitchen.TicketReady || t.GoneFromPass(passSince) {
			continue
		}
		var dishes int64
		for _, id := range t.LineIDs {
			dishes += qty[id]
		}
		p = p.Add(Pass{Since: t.ReadyAt, Dishes: dishes})
	}
	return p
}

// Add is two orders' food on the pass at one table: every dish, since the
// earlier. A pass with no dishes adds nothing, and has no Since of its own.
func (p Pass) Add(q Pass) Pass {
	if q.Dishes == 0 {
		return p
	}
	if p.Dishes == 0 {
		return q
	}
	since := p.Since
	if q.Since.Before(since) {
		since = q.Since
	}
	return Pass{Since: since, Dishes: p.Dishes + q.Dishes}
}

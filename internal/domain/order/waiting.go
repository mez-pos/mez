package order

import (
	"time"

	"github.com/mez-pos/mez/internal/domain/kitchen"
)

// Wait is how an order stands for its guests while one of its tickets is
// late (Phase 19 Task 17c2, ADR-473): what the dashboard says of a table
// waiting too long. Late is by the rule each station's board keeps
// (ADR-447): a ticket in the kitchen from its station's late minutes after
// it was sent.
type Wait struct {
	// Since is when the earliest late ticket was sent: how long the guests
	// have waited for it.
	Since time.Time
	// Late are the tickets in the kitchen past their station's late
	// minutes; Cooking those in the kitchen not yet late.
	Late    []Ticket
	Cooking []Ticket
	// AtPass are those on the pass and not yet served, put there since the
	// time the boards still show it.
	AtPass []Ticket
	// Held is how many of its dishes wait for their course to be fired: a
	// held course is not sent, so it has no ticket yet.
	Held int
}

// Waiting reports how the order stands when any of its tickets is late.
// timing gives a station's timing, and whether the station is timed at all:
// one that never puts a ticket on the pass works from paper, not a board,
// and its tickets stay in the kitchen for good, so none of them is late and
// none is counted. passSince is the oldest a ticket on the pass may be and
// still be on it.
func (s State) Waiting(timing func(station string) (kitchen.Timing, bool), now, passSince time.Time) (Wait, bool) {
	var w Wait
	for _, t := range s.Tickets {
		tm, timed := timing(t.Station)
		if !timed {
			continue
		}
		switch t.Status {
		case kitchen.TicketFired, kitchen.TicketInProgress:
			if now.Sub(t.At) >= time.Duration(tm.LateMinutes)*time.Minute {
				w.Late = append(w.Late, t)
				if w.Since.IsZero() || t.At.Before(w.Since) {
					w.Since = t.At
				}
			} else {
				w.Cooking = append(w.Cooking, t)
			}
		case kitchen.TicketReady:
			if !t.ReadyAt.Before(passSince) {
				w.AtPass = append(w.AtPass, t)
			}
		}
	}
	for _, l := range s.Lines {
		if l.Status != LineStatusVoided && !l.Sent && l.Course > 0 && !l.CourseFired {
			w.Held++
		}
	}
	return w, len(w.Late) > 0
}

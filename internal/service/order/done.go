package order

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// The done drawer (Phase 19 Task 14b3, ADR-455): a station's tickets made
// today and gone from its pass, served or past the recall window, so a cook
// asked "did table 4's dosa go?" at nine has the answer, and can bring one
// back that was not served.

// maxDone caps the drawer: the newest of a day, more than a service holds.
const maxDone = 100

// Done is a station's drawer: its tickets made today and off its pass, the
// newest on the pass first, and whether there were more than it holds.
type Done struct {
	Tickets []BoardTicket
	More    bool
	Tables  map[int64]string
	Staff   map[int64]string
}

// Done reads a station's done drawer.
func (s *Service) Done(ctx context.Context, venueID int64, station string) (Done, error) {
	v, err := loadVenue(ctx, s.db.Queries(), venueID)
	if err != nil {
		return Done{}, err
	}
	q := s.db.Queries()
	dayStart, err := dayStartOf(ctx, q, venueID)
	if err != nil {
		return Done{}, err
	}
	now := s.clock.Now()
	since, err := shift.DayStartAt(now, v.Location, dayStart)
	if err != nil {
		return Done{}, fmt.Errorf("the trading day of venue %d: %w", venueID, err)
	}
	// Timestamps are stored in UTC and compared as text.
	rows, err := q.StationDone(ctx, gen.StationDoneParams{
		VenueID: venueID, Station: station,
		DaySince:   sql.NullTime{Time: since.UTC(), Valid: true},
		PassSince:  sql.NullTime{Time: now.UTC().Add(-RecallWindow), Valid: true},
		MaxTickets: maxDone + 1,
	})
	if err != nil {
		return Done{}, fmt.Errorf("reading the %q station's done tickets: %w", station, err)
	}
	out := Done{Tickets: make([]BoardTicket, 0, min(len(rows), maxDone)), More: len(rows) > maxDone}
	rows = rows[:min(len(rows), maxDone)]
	if out.Tables, out.Staff, err = names(ctx, q, venueID); err != nil {
		return Done{}, err
	}
	passSince := now.UTC().Add(-RecallWindow)
	orders := map[int64]order.State{}
	for _, r := range rows {
		state, ok := orders[r.OrderID]
		if !ok {
			if state, err = s.db.LoadOrder(ctx, r.OrderID, v.Taxes); err != nil {
				return Done{}, err
			}
			orders[r.OrderID] = state
		}
		for _, t := range state.Tickets {
			// The order is what the drawer draws: a ticket recalled, or put back on the pass, since the index was read is not done.
			if t.Seq == r.TicketSeq && offThePass(t, passSince) {
				out.Tickets = append(out.Tickets, BoardTicket{OrderID: r.OrderID, PublicID: r.PublicID, Ticket: t, Order: state})
			}
		}
	}
	return out, nil
}

// offThePass reports whether a ticket is done and gone from its pass: served,
// or on the pass since before the recall window began.
func offThePass(t order.Ticket, passSince time.Time) bool {
	switch t.Status {
	case kitchen.TicketCollected:
		return true
	case kitchen.TicketReady:
		return t.ReadyAt.Before(passSince)
	}
	return false
}

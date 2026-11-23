package order

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// The expo's Done today (Phase 20 Task 25d2, EK-6, ADR-593): the orders it
// served today, the one served last first, each with what went and when, so
// an expo asked at nine "did table 4's food go?" has the answer. Read-only:
// a served order went to the table (ADR-455). A station's drawer is its
// tickets (Done); the expo's is orders, as its board is.

// maxExpoDone caps the drawer by order, as the board is capped: the newest
// of a day, more than a service holds.
const maxExpoDone = 100

// ExpoDone is the expo's drawer: the orders with a ticket served today, the
// one served last first, each with its tickets served today and those still
// on the expo's board (in the kitchen, or on the pass), in the order they
// were sent. An order served in part is here for what went, and says what
// has not.
type ExpoDone struct {
	Orders []ExpoOrder
	// More is true when the day served more orders than the drawer holds:
	// it keeps the orders whose food went on the pass last, which are
	// nearly always the ones served last.
	More   bool
	Tables map[int64]string
	Staff  map[int64]string
}

// ExpoDone reads the expo's drawer for an expo station.
func (s *Service) ExpoDone(ctx context.Context, venueID int64, station string) (ExpoDone, error) {
	return s.expoDone(ctx, venueID, station, maxExpoDone)
}

// expoDone reads it holding at most limit orders.
func (s *Service) expoDone(ctx context.Context, venueID int64, station string, limit int) (ExpoDone, error) {
	v, err := loadVenue(ctx, s.db.Queries(), venueID)
	if err != nil {
		return ExpoDone{}, err
	}
	q := s.db.Queries()
	_, kind, err := stationOf(ctx, q, venueID, station)
	if err != nil {
		return ExpoDone{}, err
	}
	if kind != kitchen.StationExpo {
		return ExpoDone{}, fmt.Errorf("%w: %q", ErrNotExpo, station)
	}
	dayStart, err := dayStartOf(ctx, q, venueID)
	if err != nil {
		return ExpoDone{}, err
	}
	now := s.clock.Now()
	since, err := shift.DayStartAt(now, v.Location, dayStart)
	if err != nil {
		return ExpoDone{}, fmt.Errorf("the trading day of venue %d: %w", venueID, err)
	}
	since = since.UTC()
	// The index knows when a ticket went on the pass, not when it was served. One served today went on the pass
	// at most the recall window before (the pass shows it no longer), so the read reaches back that far, and
	// servedSince keeps today's.
	rows, err := q.ExpoServed(ctx, gen.ExpoServedParams{
		VenueID:    venueID,
		ReadySince: sql.NullTime{Time: since.Add(-RecallWindow), Valid: true},
		MaxOrders:  int64(limit) + 1,
	})
	if err != nil {
		return ExpoDone{}, fmt.Errorf("reading the orders the expo served: %w", err)
	}
	out := ExpoDone{Orders: make([]ExpoOrder, 0, min(len(rows), limit)), More: len(rows) > limit}
	rows = rows[:min(len(rows), limit)]
	passSince := now.UTC().Add(-RecallWindow)
	if out.Tables, out.Staff, err = names(ctx, q, venueID); err != nil {
		return ExpoDone{}, err
	}
	for _, r := range rows {
		state, err := s.db.LoadOrder(ctx, r.OrderID, v.Taxes)
		if err != nil {
			return ExpoDone{}, err
		}
		eo := ExpoOrder{OrderID: r.OrderID, PublicID: r.PublicID}
		served := false
		for _, t := range state.Tickets {
			// The order is what the drawer draws: a Served undone since the index was read is not done, and a
			// ticket with nothing to make was made by nobody (KDS-43, ADR-533). What is still on the board comes
			// too, so the drawer says what has not gone without the board's own read.
			if state.NothingToMake(t) {
				continue
			}
			if servedSince(t, since) {
				served = true
			} else if !onExpo(t, passSince) {
				continue
			}
			eo.Tickets = append(eo.Tickets, BoardTicket{OrderID: r.OrderID, PublicID: r.PublicID, Ticket: t, Order: state})
		}
		if served {
			out.Orders = append(out.Orders, eo)
		}
	}
	// The index reads by when the food went on the pass; the drawer is by when it went to the table.
	slices.SortStableFunc(out.Orders, func(a, b ExpoOrder) int { return lastServed(b).Compare(lastServed(a)) })
	return out, nil
}

// servedSince reports whether a ticket was served from the pass since a
// time: today's, and not one served yesterday of an order still open.
func servedSince(t order.Ticket, since time.Time) bool {
	return t.Status == kitchen.TicketCollected && !t.ServedAt.Before(since)
}

// lastServed is when the last of an order's tickets went to the table: one
// still on the board has no ServedAt, and counts for nothing.
func lastServed(o ExpoOrder) time.Time {
	var last time.Time
	for _, bt := range o.Tickets {
		if bt.Ticket.ServedAt.After(last) {
			last = bt.Ticket.ServedAt
		}
	}
	return last
}

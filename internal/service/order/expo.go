package order

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/order"
)

// The expo's side of an order (Phase 19 Task 14b2b1, ADR-453): every
// station's tickets in the kitchen or on the pass, a table's together, for
// the one who calls its food and serves it (ADR-452).

// maxExpo caps the orders the expo's board reads: every station's at once,
// so more than any one station's board.
const maxExpo = 60

// ErrNotExpo means a station named for the expo's board is not an expo: a
// prep station's board is its own, and a code the venue does not have is
// no station's (ADR-453).
var ErrNotExpo = errors.New("no such expo station at this venue")

// ExpoOrder is one order on the expo's board: its tickets in the kitchen or
// on the pass, every station's, in the order they were sent.
type ExpoOrder struct {
	OrderID  int64
	PublicID string
	Tickets  []BoardTicket
}

// ExpoBoard is an expo's display: the orders with a ticket in the kitchen or
// on the pass, the one sent longest ago first, and what names them.
type ExpoBoard struct {
	Orders []ExpoOrder
	// More is true when more orders wait than the board reads: the newest
	// are left off whole, never an order in part.
	More   bool
	Tables map[int64]string
	Staff  map[int64]string
	// Stations names every station by its code, a retired one too, so a dish
	// says where it is made: "Kitchen · Ready".
	Stations map[string]string
	// WarnAfter and LateAfter are the expo station's own (ADR-447): an order
	// is Waiting, then Late, this long after its first ticket was sent.
	WarnAfter time.Duration
	LateAfter time.Duration
	// Shift is whether the venue is taking orders: with none, nothing comes
	// (EK-8, ADR-594).
	Shift ShiftState
}

// Expo reads the expo's board for an expo station. A ticket served is
// collected, and on no pass; a ticket on the pass longer than the recall
// window has gone from every station's pass, and from this one. An order's
// tickets are read from the order, so it is on the board whole.
func (s *Service) Expo(ctx context.Context, venueID int64, station string) (ExpoBoard, error) {
	v, err := loadVenue(ctx, s.db.Queries(), venueID)
	if err != nil {
		return ExpoBoard{}, err
	}
	q := s.db.Queries()
	set, kind, err := stationOf(ctx, q, venueID, station)
	if err != nil {
		return ExpoBoard{}, err
	}
	if kind != kitchen.StationExpo {
		return ExpoBoard{}, fmt.Errorf("%w: %q", ErrNotExpo, station)
	}
	since := s.clock.Now().UTC().Add(-RecallWindow)
	rows, err := q.ExpoOrders(ctx, gen.ExpoOrdersParams{VenueID: venueID, ReadySince: sql.NullTime{Time: since, Valid: true}, MaxOrders: maxExpo + 1})
	if err != nil {
		return ExpoBoard{}, fmt.Errorf("reading the expo's board: %w", err)
	}
	out := ExpoBoard{
		Orders: []ExpoOrder{}, Stations: map[string]string{}, More: len(rows) > maxExpo,
		WarnAfter: time.Duration(set.WarnMinutes) * time.Minute, LateAfter: time.Duration(set.LateMinutes) * time.Minute,
	}
	rows = rows[:min(len(rows), maxExpo)]
	if out.Tables, out.Staff, err = names(ctx, q, venueID); err != nil {
		return ExpoBoard{}, err
	}
	if out.Shift, err = shiftStateOf(ctx, q, venueID); err != nil {
		return ExpoBoard{}, err
	}
	stations, err := q.EditorStations(ctx, venueID)
	if err != nil {
		return ExpoBoard{}, fmt.Errorf("reading the stations: %w", err)
	}
	for _, st := range stations {
		out.Stations[st.Code] = st.Name
	}
	for _, r := range rows {
		state, err := s.db.LoadOrder(ctx, r.OrderID, v.Taxes)
		if err != nil {
			return ExpoBoard{}, err
		}
		eo := ExpoOrder{OrderID: r.OrderID, PublicID: r.PublicID}
		for _, t := range state.Tickets {
			// A ticket with nothing to make is not the expo's to wait on (KDS-43, ADR-533).
			if onExpo(t, since) && !state.NothingToMake(t) {
				eo.Tickets = append(eo.Tickets, BoardTicket{OrderID: r.OrderID, PublicID: r.PublicID, Ticket: t, Order: state})
			}
		}
		// The index and the order agree but for a move landing between the
		// two reads; the order is what the board draws.
		if len(eo.Tickets) > 0 {
			out.Orders = append(out.Orders, eo)
		}
	}
	return out, nil
}

// onExpo reports whether a ticket is the expo's to see: in the kitchen, or
// on the pass within the recall window, as on its station's pass.
func onExpo(t order.Ticket, since time.Time) bool {
	switch t.Status {
	case kitchen.TicketFired, kitchen.TicketInProgress:
		return true
	case kitchen.TicketReady:
		return !t.ReadyAt.Before(since)
	}
	return false
}

// names is the venue's table names and the names of everyone who has worked
// there, by id: what a ticket on a board is named by.
func names(ctx context.Context, q *gen.Queries, venueID int64) (map[int64]string, map[int64]string, error) {
	tables, err := q.TablesForVenue(ctx, venueID)
	if err != nil {
		return nil, nil, fmt.Errorf("reading the tables: %w", err)
	}
	staff, err := q.StaffNamesForVenue(ctx, venueID)
	if err != nil {
		return nil, nil, fmt.Errorf("reading the staff: %w", err)
	}
	t := make(map[int64]string, len(tables))
	for _, row := range tables {
		t[row.ID] = row.Name
	}
	p := make(map[int64]string, len(staff))
	for _, row := range staff {
		p[row.ID] = row.Name
	}
	return t, p, nil
}

package order

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// The orders a guest waits on too long (Phase 19 Task 17c2, ADR-473): a
// ticket in the kitchen past its station's late minutes, by the rule each
// station's board keeps, for the back office's Needs attention.

// workedWindow is how recently a station must have put a ticket on the pass
// to be timed: one worked from a board does every day it trades, and one
// that only prints never does.
const workedWindow = 7 * 24 * time.Hour

// maxWaiting caps the orders read, the one sent longest ago first.
const maxWaiting = 60

// WaitingOrder is an order with a ticket late in the kitchen, and how it
// stands for its guests.
type WaitingOrder struct {
	OrderID  int64
	PublicID string
	// Number is its daily number, what names it without a table (ADR-431).
	Number  int64
	TableID int64
	Wait    order.Wait
}

// Waits is the orders waiting too long now, the one waiting longest first,
// and the names to say them by.
type Waits struct {
	At     time.Time
	Orders []WaitingOrder
	// More is true when more orders had a ticket in the kitchen than were
	// read: the newest are left unread, and one of them may be late too.
	More     bool
	Tables   map[int64]string
	Stations map[string]string
}

// Waiting reads the orders with a ticket late in the kitchen: sent since the
// trading day began, at a station worked from a board, past its late
// minutes. A ticket left in the kitchen from a day before is the board's to
// clear, not a table waiting now.
func (s *Service) Waiting(ctx context.Context, venueID int64) (Waits, error) {
	q := s.db.Queries()
	v, err := loadVenue(ctx, q, venueID)
	if err != nil {
		return Waits{}, err
	}
	dayStart, err := dayStartOf(ctx, q, venueID)
	if err != nil {
		return Waits{}, err
	}
	now := s.clock.Now().UTC()
	began, err := shift.DayStartAt(now, v.Location, dayStart)
	if err != nil {
		return Waits{}, fmt.Errorf("the trading day of venue %d: %w", venueID, err)
	}
	worked := sql.NullTime{Time: now.Add(-workedWindow), Valid: true}
	rows, err := q.WaitingOrders(ctx, gen.WaitingOrdersParams{
		VenueID: venueID, SentSince: began.UTC(), AlsoVenueID: venueID, WorkedSince: worked, MaxOrders: maxWaiting + 1,
	})
	if err != nil {
		return Waits{}, fmt.Errorf("reading the orders in the kitchen: %w", err)
	}
	timing, stationNames, err := stationTimings(ctx, q, venueID, worked)
	if err != nil {
		return Waits{}, err
	}
	out := Waits{At: now, Orders: []WaitingOrder{}, More: len(rows) > maxWaiting, Stations: stationNames}
	rows = rows[:min(len(rows), maxWaiting)]
	if out.Tables, _, err = names(ctx, q, venueID); err != nil {
		return Waits{}, err
	}
	passSince := now.Add(-RecallWindow)
	for _, r := range rows {
		st, err := s.db.LoadOrder(ctx, r.OrderID, v.Taxes)
		if err != nil {
			return Waits{}, err
		}
		if w, late := st.Waiting(timing, now, passSince); late {
			out.Orders = append(out.Orders, WaitingOrder{OrderID: r.OrderID, PublicID: r.PublicID, Number: st.Number, TableID: st.TableID, Wait: w})
		}
	}
	sort.SliceStable(out.Orders, func(i, j int) bool { return out.Orders[i].Wait.Since.Before(out.Orders[j].Wait.Since) })
	return out, nil
}

// stationTimings is each station's timing, for a station worked from a board
// since a time, and every station's name by its code.
func stationTimings(ctx context.Context, q *gen.Queries, venueID int64, worked sql.NullTime) (func(string) (kitchen.Timing, bool), map[string]string, error) {
	codes, err := q.WorkedStations(ctx, gen.WorkedStationsParams{VenueID: venueID, WorkedSince: worked})
	if err != nil {
		return nil, nil, fmt.Errorf("reading the stations worked from a board: %w", err)
	}
	isWorked := make(map[string]bool, len(codes))
	for _, c := range codes {
		isWorked[c] = true
	}
	rows, err := q.EditorStations(ctx, venueID)
	if err != nil {
		return nil, nil, fmt.Errorf("reading the stations: %w", err)
	}
	timings := make(map[string]kitchen.Timing, len(rows))
	stationNames := make(map[string]string, len(rows))
	for _, r := range rows {
		timings[r.Code] = kitchen.Timing{WarnMinutes: r.WarnMinutes, LateMinutes: r.LateMinutes}
		stationNames[r.Code] = r.Name
	}
	timing := func(code string) (kitchen.Timing, bool) {
		if !isWorked[code] {
			return kitchen.Timing{}, false
		}
		if t, ok := timings[code]; ok {
			return t, true
		}
		return kitchen.DefaultTiming(code), true
	}
	return timing, stationNames, nil
}

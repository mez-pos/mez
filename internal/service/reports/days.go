package reports

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/report"
	"github.com/mez-pos/mez/internal/domain/shift"
	"github.com/mez-pos/mez/internal/domain/zreport"
)

// summedUnder is what a day of the venue is summed under (ADR-563, 4,
// ADR-566): a day stored under anything else is not taken, and is read
// live until it is summed again. The venue's taxes are as an order opened
// now would freeze them; an order opened before ADR-374 is projected with
// them.
type summedUnder struct {
	Sums       int                `json:"sums"`
	Projection int                `json:"projection"`
	Release    string             `json:"release"`
	Zone       string             `json:"zone"`
	DayStart   string             `json:"day_start"`
	Currency   string             `json:"currency"`
	Taxes      *order.TaxSnapshot `json:"taxes"`
}

// stamp is what the venue's days are summed under now, as stored.
func (f frame) stamp(release string) (string, error) {
	b, err := json.Marshal(summedUnder{
		Sums: zreport.SumsVersion, Projection: order.ProjectionVersion, Release: release,
		Zone: f.zone, DayStart: shift.FormatDayStart(f.dayStart), Currency: f.currency,
		Taxes: order.SnapshotTaxes(f.taxCode, f.taxes),
	})
	if err != nil {
		return "", fmt.Errorf("reports: what a day is summed under: %w", err)
	}
	return string(b), nil
}

// SumDay sums a trading day of the venue from its orders and stores it over
// whatever was stored for it (Phase 20 Task 14c2, ADR-566). Any day may be
// summed: one summed before it is over, or written to since, is not taken
// by a range that does not read its orders as it holds them, so a day
// summed too soon makes a report slower, never different.
func (s *Service) SumDay(ctx context.Context, venueID int64, day string) error {
	q := s.db.Queries()
	f, err := frameOf(ctx, q, venueID)
	if err != nil {
		return err
	}
	stamp, err := f.stamp(s.db.Release())
	if err != nil {
		return err
	}
	return s.sumDay(ctx, q, f, stamp, venueID, day)
}

// sumDay is SumDay with the venue's frame and stamp already read.
func (s *Service) sumDay(ctx context.Context, q *gen.Queries, f frame, stamp string, venueID int64, day string) error {
	rg := f.rangeOf(day, day, report.Day)
	periods, err := rg.Periods()
	if err != nil {
		return err
	}
	from, to, err := instants(rg, periods)
	if err != nil {
		return err
	}
	orders, ids, err := ordersTouching(ctx, q, venueID, from, to)
	if err != nil {
		return err
	}
	d, err := report.SumDay(report.DayInput{
		Day: day, Loc: f.loc, DayStart: f.dayStart, Currency: f.currency, Taxes: f.taxes, Orders: orders, IDs: ids,
	})
	if err != nil {
		return fmt.Errorf("reports: summing %s: %w", day, err)
	}
	body, err := json.Marshal(d)
	if err != nil {
		return fmt.Errorf("reports: storing %s: %w", day, err)
	}
	err = s.db.WriteTx(ctx, func(q *gen.Queries) error {
		return q.PutReportDay(ctx, gen.PutReportDayParams{
			VenueID: venueID, TradingDay: day, SummedUnder: stamp, Body: string(body), SummedAt: s.now().UTC(),
		})
	})
	if err != nil {
		return fmt.Errorf("reports: storing %s: %w", day, err)
	}
	return nil
}

// rangeInput is what a range is built from: the stored days of it that
// still stand, each in place of its orders, and the range's other orders
// live, all read in one snapshot of the database (ADR-566). A range cut at
// a moment, or with no day that stands, is read live whole, as before.
func (s *Service) rangeInput(ctx context.Context, venueID int64, f frame, rg report.Range) (report.Input, error) {
	periods, err := rg.Periods()
	if err != nil {
		return report.Input{}, err
	}
	from, to, err := instants(rg, periods)
	if err != nil {
		return report.Input{}, err
	}
	stamp, err := f.stamp(s.db.Release())
	if err != nil {
		return report.Input{}, err
	}
	tx, err := s.db.Reader().BeginTx(ctx, nil)
	if err != nil {
		return report.Input{}, fmt.Errorf("reports: reading the range: %w", err)
	}
	// Read only: a rollback ends the snapshot, and has nothing to undo.
	defer func() { _ = tx.Rollback() }()
	q := gen.New(tx)

	in := f.input(rg)
	if rg.Until.IsZero() {
		days, reading, dayErr := standingDays(ctx, q, venueID, rg, stamp, from, to)
		if dayErr != nil {
			return report.Input{}, dayErr
		}
		if len(days) > 0 {
			orders, ids, liveErr := ordersNamed(ctx, q, venueID, notHeld(reading, days))
			if liveErr != nil {
				return report.Input{}, liveErr
			}
			in.Days, in.Orders, in.IDs = days, orders, ids
			return in, nil
		}
	}
	in.Orders, in.IDs, err = ordersTouching(ctx, q, venueID, from, to)
	return in, err
}

// standingDays is the range's stored days that were summed under stamp and
// still stand (report.Usable), and its orders each at its last event.
func standingDays(ctx context.Context, q *gen.Queries, venueID int64, rg report.Range, stamp string, from, to time.Time) ([]report.DaySums, map[int64]int64, error) {
	rows, err := q.ReportDaysBetween(ctx, gen.ReportDaysBetweenParams{VenueID: venueID, FromDay: rg.From, ToDay: rg.To})
	if err != nil {
		return nil, nil, fmt.Errorf("reports: reading the stored days: %w", err)
	}
	var days []report.DaySums
	for _, r := range rows {
		if r.SummedUnder != stamp {
			continue
		}
		// A day that does not read as one is summed again, never trusted.
		var d report.DaySums
		if err := json.Unmarshal([]byte(r.Body), &d); err != nil || d.Day != r.TradingDay {
			continue
		}
		days = append(days, d)
	}
	if len(days) == 0 {
		return nil, nil, nil
	}
	at, err := q.OrdersTouchingRangeAt(ctx, gen.OrdersTouchingRangeAtParams{VenueID: venueID, FromAt: from, ToAt: to})
	if err != nil {
		return nil, nil, fmt.Errorf("reports: reading the orders: %w", err)
	}
	reading := make(map[int64]int64, len(at))
	for _, o := range at {
		reading[o.ID] = o.LastSeq
	}
	return report.Usable(rg, days, reading), reading, nil
}

// notHeld is the orders read that no day holds, by ID, in order.
func notHeld(reading map[int64]int64, days []report.DaySums) []int64 {
	held := report.HeldBy(days)
	out := make([]int64, 0, len(reading))
	for id := range reading {
		if !held[id] {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

// ordersNamed is the whole streams of the venue's orders with these IDs,
// in the order of their IDs. Every one named must come back: an order
// read a moment before in the same snapshot and missing now is a fault,
// and a report counted without it would be short.
func ordersNamed(ctx context.Context, q *gen.Queries, venueID int64, ids []int64) ([][]shift.StampedEvent, []int64, error) {
	if len(ids) == 0 {
		return [][]shift.StampedEvent{}, []int64{}, nil
	}
	list, err := json.Marshal(ids)
	if err != nil {
		return nil, nil, fmt.Errorf("reports: naming the orders: %w", err)
	}
	rows, err := q.OrderEventsOfOrders(ctx, gen.OrderEventsOfOrdersParams{VenueID: venueID, Ids: string(list)})
	if err != nil {
		return nil, nil, fmt.Errorf("reports: reading the orders: %w", err)
	}
	events := make([]eventRow, len(rows))
	for i, r := range rows {
		events[i] = eventRow(r)
	}
	orders, got, err := streams(events)
	if err != nil {
		return nil, nil, err
	}
	if !slices.Equal(got, ids) {
		return nil, nil, fmt.Errorf("reports: %d orders named, %d read: the range's orders and their events disagree", len(ids), len(got))
	}
	return orders, got, nil
}

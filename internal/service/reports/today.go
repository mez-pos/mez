package reports

import (
	"context"
	"fmt"
	"time"

	"github.com/mez-pos/mez/internal/domain/report"
	"github.com/mez-pos/mez/internal/domain/shift"
	"github.com/mez-pos/mez/internal/domain/zreport"
	svcshift "github.com/mez-pos/mez/internal/service/shift"
)

// Today is today so far beside the same weekday last week at the same time
// of day: the back office dashboard's figures (Phase 19 Task 17b, ADR-471).
// A morning is set beside last week's morning, not beside a whole day, so
// a quiet start does not read as a bad day.
type Today struct {
	// Day is today's trading day, and At when it was read: every figure is
	// what happened before At.
	Day      string            `json:"day"`
	At       time.Time         `json:"at"`
	Currency string            `json:"currency"`
	Sales    zreport.Sales     `json:"sales"`
	Payments []zreport.Payment `json:"payments"`
	ByItem   []zreport.Group   `json:"by_item"`
	// Hours are today's bills by the hour of the clock.
	Hours  []report.Hour `json:"hours"`
	Before WeekBefore    `json:"before"`
	// Shift is whether a shift is open, who opened it and when, and how
	// the last one closed (Phase 20 Task 30e, EB-6, ADR-612): what the
	// owner opening the laptop asks before the figures.
	Shift svcshift.Standing `json:"shift"`
}

// WeekBefore is the same weekday last week. Its Sales stop at At, the same
// time of day by the venue's clock; its Hours are the whole day, so a chart
// can show what the rest of the day held.
type WeekBefore struct {
	Day string    `json:"day"`
	At  time.Time `json:"at"`
	// Traded says the venue was trading by that day: its first shift was on
	// it or before. Where it was not there is no such day yet, and its
	// empty figures are no day to compare with, not a day that sold nothing.
	Traded bool          `json:"traded"`
	Sales  zreport.Sales `json:"sales"`
	Hours  []report.Hour `json:"hours"`
}

// Today reads today so far, and the same weekday last week up to the same
// time of day, as of now.
func (s *Service) Today(ctx context.Context, venueID int64, now time.Time) (Today, error) {
	q := s.db.Queries()
	f, err := frameOf(ctx, q, venueID)
	if err != nil {
		return Today{}, err
	}
	day, err := shift.TradingDay(now, f.loc, f.dayStart)
	if err != nil {
		return Today{}, fmt.Errorf("reports: today: %w", err)
	}
	cut := report.WeekBefore(now, f.loc)
	before, err := shift.TradingDay(cut, f.loc, f.dayStart)
	if err != nil {
		return Today{}, fmt.Errorf("reports: last week: %w", err)
	}
	first, err := q.FirstTradingDay(ctx, venueID)
	if err != nil {
		return Today{}, fmt.Errorf("reports: reading the first trading day: %w", err)
	}
	standing, err := svcshift.ReadStanding(ctx, q, venueID)
	if err != nil {
		return Today{}, fmt.Errorf("reports: %w", err)
	}

	rg := f.rangeOf(day, day, report.Day)
	rg.Until = now
	orders, err := rangeOrders(ctx, q, venueID, rg)
	if err != nil {
		return Today{}, err
	}
	so, err := f.build(rg, orders)
	if err != nil {
		return Today{}, fmt.Errorf("reports: today, %s: %w", day, err)
	}

	whole := f.rangeOf(before, before, report.Day)
	orders, err = rangeOrders(ctx, q, venueID, whole)
	if err != nil {
		return Today{}, err
	}
	all, err := f.build(whole, orders)
	if err != nil {
		return Today{}, fmt.Errorf("reports: last week, %s: %w", before, err)
	}
	cutRange := whole
	cutRange.Until = cut
	then, err := f.build(cutRange, orders)
	if err != nil {
		return Today{}, fmt.Errorf("reports: last week, %s to the time: %w", before, err)
	}

	return Today{
		Day: day, At: now.UTC(), Currency: f.currency,
		Sales: so.Totals.Sales, Payments: so.Totals.Payments, ByItem: so.Totals.ByItem, Hours: so.Hours,
		Before: WeekBefore{
			Day: before, At: cut,
			Traded: first != "" && first <= before,
			Sales:  then.Totals.Sales, Hours: all.Hours,
		},
		Shift: standing,
	}, nil
}

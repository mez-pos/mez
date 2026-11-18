package reports

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/mez-pos/mez/internal/domain/report"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// SumBehind sums each trading day of the venue that is over at `at`, back a
// year (report.MaxDays) or to its first trading day, whichever is later,
// that has no stored day standing: none stored, one summed under anything
// else, or one an order was written to since (Phase 20 Task 14d, ADR-567).
// The newest go first, the days a report most often reads. After each it
// waits as long as the day took, so a year's catch-up after an upgrade
// takes half of one core and leaves the rest to the tills; ctx stops it
// between days. A day that cannot be summed is passed over, so one cannot
// keep the days before it from being summed, and is read live until a later
// close sums it. It answers how many it summed, and the first day's error.
func (s *Service) SumBehind(ctx context.Context, venueID int64, at time.Time) (int, error) {
	q := s.db.Queries()
	f, err := frameOf(ctx, q, venueID)
	if err != nil {
		return 0, err
	}
	stamp, err := f.stamp(s.db.Release())
	if err != nil {
		return 0, err
	}
	today, err := shift.TradingDay(at, f.loc, f.dayStart)
	if err != nil {
		return 0, fmt.Errorf("reports: the trading day at %s: %w", at, err)
	}
	first, err := q.FirstTradingDay(ctx, venueID)
	if err != nil {
		return 0, fmt.Errorf("reports: reading the first trading day: %w", err)
	}
	need, err := s.daysToSum(ctx, venueID, f, stamp, first, today)
	if err != nil {
		return 0, err
	}
	summed := 0
	var failed error
	for _, day := range need {
		if err := ctx.Err(); err != nil {
			return summed, err
		}
		start := time.Now()
		if err := s.sumDay(ctx, q, f, stamp, venueID, day); err != nil {
			if ctx.Err() != nil {
				return summed, ctx.Err()
			}
			if failed == nil {
				failed = err
			}
		} else {
			summed++
		}
		select {
		case <-ctx.Done():
			return summed, ctx.Err()
		case <-time.After(time.Since(start)):
		}
	}
	return summed, failed
}

// daysToSum is the days from first, or a year before today, to the day
// before today, with no stored day standing, the newest first.
func (s *Service) daysToSum(ctx context.Context, venueID int64, f frame, stamp, first, today string) ([]string, error) {
	if first == "" {
		return nil, nil // nothing was ever sold
	}
	end, err := time.Parse(time.DateOnly, today)
	if err != nil {
		return nil, fmt.Errorf("reports: %w: %q", report.ErrBadRange, today)
	}
	to := end.AddDate(0, 0, -1).Format(time.DateOnly)
	from := max(first, end.AddDate(0, 0, -report.MaxDays).Format(time.DateOnly))
	if from > to {
		return nil, nil
	}
	rg := f.rangeOf(from, to, report.Day)
	periods, err := rg.Periods()
	if err != nil {
		return nil, err
	}
	a, b, err := instants(rg, periods)
	if err != nil {
		return nil, err
	}
	standing, _, err := standingDays(ctx, s.db.Queries(), venueID, rg, stamp, a, b)
	if err != nil {
		return nil, err
	}
	stands := map[string]bool{}
	for _, d := range standing {
		stands[d.Day] = true
	}
	var need []string
	for _, p := range periods {
		if !stands[p.Start] {
			need = append(need, p.Start)
		}
	}
	slices.Reverse(need)
	return need, nil
}

// Behind keeps a venue's stored days up after each close (ADR-567): told
// of one (Ask), it runs SumBehind on a goroutine of its own. Told again
// while it runs, it runs once more after; nothing waits for it, and what
// it cannot do is logged and tried at the next close, a report read live
// meanwhile.
type Behind struct {
	s   *Service
	log *slog.Logger

	mu     sync.Mutex
	asked  map[int64]time.Time
	wake   chan struct{}
	cancel context.CancelFunc
	done   chan struct{}
}

// NewBehind returns a Behind over s. It starts nothing.
func NewBehind(s *Service, log *slog.Logger) (*Behind, error) {
	if s == nil {
		return nil, errors.New("reports: a reports service is required")
	}
	if log == nil {
		log = slog.Default()
	}
	return &Behind{s: s, log: log, asked: map[int64]time.Time{}, wake: make(chan struct{}, 1)}, nil
}

// Ask says the venue closed a shift at at: the days over by then are summed
// soon, on Behind's own goroutine. It never waits.
func (b *Behind) Ask(venueID int64, at time.Time) {
	b.mu.Lock()
	if was, ok := b.asked[venueID]; !ok || at.After(was) {
		b.asked[venueID] = at
	}
	b.mu.Unlock()
	select {
	case b.wake <- struct{}{}:
	default: // a round is already due
	}
}

// Start runs the loop until Close.
func (b *Behind) Start() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.done != nil {
		return errors.New("reports: the stored days are already kept")
	}
	// Not a caller's context: the loop ends by Close, with the rest.
	ctx, cancel := context.WithCancel(context.Background())
	b.cancel, b.done = cancel, make(chan struct{})
	go b.loop(ctx)
	return nil
}

// Close stops the loop between days and waits for it, or for ctx.
func (b *Behind) Close(ctx context.Context) error {
	b.mu.Lock()
	cancel, done := b.cancel, b.done
	b.mu.Unlock()
	if cancel == nil {
		return nil
	}
	cancel()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("reports: closing the stored days: %w", ctx.Err())
	}
}

func (b *Behind) loop(ctx context.Context) {
	defer close(b.done)
	for {
		select {
		case <-ctx.Done():
			return
		case <-b.wake:
		}
		b.round(ctx)
	}
}

// round sums behind each venue asked of since the last round.
func (b *Behind) round(ctx context.Context) {
	b.mu.Lock()
	asked := b.asked
	b.asked = map[int64]time.Time{}
	b.mu.Unlock()
	for venueID, at := range asked {
		start := time.Now()
		n, err := b.sumBehind(ctx, venueID, at)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			b.log.Warn("reports: summing the days behind a close failed; the reports read them live until the next close",
				"venue_id", venueID, "summed", n, "error", err)
		case n > 0:
			b.log.Info("reports: days summed after a close", "venue_id", venueID, "days", n, "took", time.Since(start).Round(time.Millisecond).String())
		}
	}
}

// sumBehind is SumBehind, a panic in it said as an error: the stored days
// make reports fast, and must never take the server down with them.
func (b *Behind) sumBehind(ctx context.Context, venueID int64, at time.Time) (n int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("reports: summing the days behind a close panicked: %v", r)
		}
	}()
	return b.s.SumBehind(ctx, venueID, at)
}

package printers

import (
	"database/sql"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
)

// How each printer's jobs last ended, whatever waits behind them (Phase 19
// Task 17c1): its newest print and its newest failure, a job the queue gave
// up on marked so, and a job with no printer left out.
func TestOutcomesOf(t *testing.T) {
	at := func(m int) time.Time { return time.Date(2026, 11, 5, 13, m, 0, 0, time.UTC) }
	printer := func(id int64) sql.NullInt64 { return sql.NullInt64{Int64: id, Valid: true} }
	got := outcomesOf([]gen.PrintOutcomesForVenueRow{
		{PrinterID: printer(1), State: "done", UpdatedAt: at(21), DoneAt: sql.NullTime{Time: at(20), Valid: true}},
		{PrinterID: printer(1), State: "failed", LastError: "Could not reach the printer", UpdatedAt: at(46)},
		{PrinterID: printer(2), State: "dead", LastError: "Out of paper", UpdatedAt: at(10)},
		{PrinterID: sql.NullInt64{}, State: "dead", UpdatedAt: at(5)},
	})
	if len(got) != 2 {
		t.Fatalf("outcomes for %d printers, want 2: %+v", len(got), got)
	}
	one := got[1]
	if one.LastPrinted == nil || !one.LastPrinted.Equal(at(20)) || one.LastFailed == nil || !one.LastFailed.Equal(at(46)) {
		t.Errorf("printer 1: printed %v, failed %v; want 13:20 (when it was done) and 13:46", one.LastPrinted, one.LastFailed)
	}
	if one.Error != "Could not reach the printer" || one.GivenUp {
		t.Errorf("printer 1: %q, given up %v; want its words, still being tried", one.Error, one.GivenUp)
	}
	two := got[2]
	if two.LastPrinted != nil || two.LastFailed == nil || !two.GivenUp || two.Error != "Out of paper" {
		t.Errorf("printer 2: %+v; want never printed, given up, out of paper", two)
	}
}

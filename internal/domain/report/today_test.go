package report

import (
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/shift"
)

func TestWeekBefore(t *testing.T) {
	london := mustZone("Europe/London")
	tests := []struct {
		name string
		loc  *time.Location
		at   time.Time
		want time.Time
		// The trading days the two fall in, at a 04:00 day start.
		day, before string
	}{
		{
			"a Thursday afternoon", kolkata, ist(10, 8, 14, 5), ist(10, 1, 14, 5),
			"2026-10-08", "2026-10-01",
		},
		{
			"after midnight, still the night before's trade", kolkata, ist(10, 9, 1, 30), ist(10, 2, 1, 30),
			"2026-10-08", "2026-10-01",
		},
		{
			// The clocks went forward on Sunday 29 March: 168 hours back is
			// 1:05 PM, but the wall said 2:05 PM a week before.
			"across the clocks going forward", london,
			time.Date(2026, 4, 2, 14, 5, 0, 0, london).UTC(), time.Date(2026, 3, 26, 14, 5, 0, 0, london).UTC(),
			"2026-04-02", "2026-03-26",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			loc := tt.loc
			got := WeekBefore(tt.at, loc)
			if !got.Equal(tt.want) {
				t.Errorf("WeekBefore = %s, want %s", got.In(loc), tt.want.In(loc))
			}
			day, err := shift.TradingDay(tt.at, loc, 4*time.Hour)
			if err != nil {
				t.Fatal(err)
			}
			before, err := shift.TradingDay(got, loc, 4*time.Hour)
			if err != nil {
				t.Fatal(err)
			}
			if day != tt.day || before != tt.before {
				t.Errorf("trading days %s and %s, want %s and %s", day, before, tt.day, tt.before)
			}
		})
	}
}

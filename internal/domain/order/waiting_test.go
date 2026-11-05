package order

import (
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/kitchen"
)

func TestWaiting(t *testing.T) {
	now := time.Date(2026, 11, 5, 14, 0, 0, 0, time.UTC)
	ago := func(m int) time.Time { return now.Add(-time.Duration(m) * time.Minute) }
	timing := func(station string) (kitchen.Timing, bool) {
		switch station {
		case "kitchen":
			return kitchen.Timing{WarnMinutes: 8, LateMinutes: 15}, true
		case "bar":
			return kitchen.Timing{WarnMinutes: 3, LateMinutes: 6}, true
		}
		// "paper" prints and is never bumped: not timed.
		return kitchen.Timing{}, false
	}
	passSince := now.Add(-30 * time.Minute)
	ticket := func(seq int64, station string, status kitchen.TicketStatus, sent int) Ticket {
		return Ticket{Seq: seq, Station: station, Status: status, At: ago(sent)}
	}

	tests := []struct {
		name    string
		tickets []Ticket
		lines   []Line
		late    bool
		since   time.Time
		counts  [4]int // late, cooking, at the pass, held
	}{
		{
			"a kitchen ticket past its 15 minutes, the bar's on the pass, a course held",
			[]Ticket{
				ticket(3, "kitchen", kitchen.TicketInProgress, 37),
				{Seq: 4, Station: "bar", Status: kitchen.TicketReady, At: ago(40), ReadyAt: ago(30)},
			},
			[]Line{
				{ID: 2, Course: 1, Sent: true, CourseFired: true, Status: LineStatusActive},
				{ID: 6, Course: 2, Status: LineStatusActive},                    // dessert, held
				{ID: 7, Course: 2, Status: LineStatusVoided},                    // taken off: not held
				{ID: 8, Course: 3, CourseFired: true, Status: LineStatusActive}, // fired, about to go
				{ID: 9, Course: 0, Status: LineStatusActive},                    // no course: rung up, not sent
			},
			true, ago(37), [4]int{1, 0, 1, 1},
		},
		{
			"each station's own minutes: the bar is late at 6, the kitchen not yet at 10",
			[]Ticket{ticket(3, "kitchen", kitchen.TicketFired, 10), ticket(4, "bar", kitchen.TicketFired, 7)}, nil,
			true, ago(7), [4]int{1, 1, 0, 0},
		},
		{
			"late from the minute it reaches its late time",
			[]Ticket{ticket(3, "kitchen", kitchen.TicketFired, 15)}, nil,
			true, ago(15), [4]int{1, 0, 0, 0},
		},
		{
			"waited since the earliest late ticket",
			[]Ticket{ticket(3, "kitchen", kitchen.TicketFired, 20), ticket(5, "kitchen", kitchen.TicketFired, 50)}, nil,
			true, ago(50), [4]int{2, 0, 0, 0},
		},
		{
			"nothing late: cooking in time, served, and a pass older than the boards show",
			[]Ticket{
				ticket(3, "kitchen", kitchen.TicketFired, 5),
				{Seq: 4, Station: "bar", Status: kitchen.TicketCollected, At: ago(60), ReadyAt: ago(55)},
				{Seq: 5, Station: "bar", Status: kitchen.TicketReady, At: ago(60), ReadyAt: ago(45)},
			}, nil,
			false, time.Time{}, [4]int{0, 1, 0, 0},
		},
		{
			"a station that works from paper is never late",
			[]Ticket{ticket(3, "paper", kitchen.TicketFired, 120)}, nil,
			false, time.Time{}, [4]int{0, 0, 0, 0},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, late := State{Tickets: tt.tickets, Lines: tt.lines}.Waiting(timing, now, passSince)
			if late != tt.late || !w.Since.Equal(tt.since) {
				t.Errorf("late %v since %v; want %v since %v", late, w.Since, tt.late, tt.since)
			}
			got := [4]int{len(w.Late), len(w.Cooking), len(w.AtPass), w.Held}
			if got != tt.counts {
				t.Errorf("late, cooking, at the pass, held: %v; want %v", got, tt.counts)
			}
		})
	}
}

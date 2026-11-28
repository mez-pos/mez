package order

import (
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/kitchen"
)

func TestWaitingAtThePass(t *testing.T) {
	now := time.Date(2026, 11, 6, 20, 0, 0, 0, time.UTC)
	ago := func(m int) time.Time { return now.Add(-time.Duration(m) * time.Minute) }
	passSince := now.Add(-30 * time.Minute)
	lines := []Line{
		{ID: 2, Qty: 1, Status: LineStatusActive}, // a coffee
		{ID: 3, Qty: 2, Status: LineStatusActive}, // two dosas
		{ID: 4, Qty: 1, Status: LineStatusActive}, // an idli
		{ID: 5, Qty: 1, Status: LineStatusVoided}, // taken off after it was sent
	}

	tests := []struct {
		name    string
		tickets []Ticket
		want    Pass
	}{
		{"nothing sent", nil, Pass{}},
		{
			"in the kitchen, started or not, is not on the pass",
			[]Ticket{
				{Seq: 6, Status: kitchen.TicketFired, LineIDs: []int64{2}},
				{Seq: 7, Status: kitchen.TicketInProgress, LineIDs: []int64{3}},
			},
			Pass{},
		},
		{
			"bumped to the pass: its dishes by their quantities, since it was bumped",
			[]Ticket{{Seq: 7, Status: kitchen.TicketReady, ReadyAt: ago(1), LineIDs: []int64{3}}},
			Pass{Since: ago(1), Dishes: 2},
		},
		{
			"two tickets on the pass: every dish, since the earlier",
			[]Ticket{
				{Seq: 6, Status: kitchen.TicketReady, ReadyAt: ago(4), LineIDs: []int64{2}},
				{Seq: 7, Status: kitchen.TicketReady, ReadyAt: ago(1), LineIDs: []int64{3, 4}},
			},
			Pass{Since: ago(4), Dishes: 4},
		},
		{
			"served is off the pass",
			[]Ticket{
				{Seq: 6, Status: kitchen.TicketCollected, ReadyAt: ago(9), ServedAt: ago(2), LineIDs: []int64{2}},
				{Seq: 7, Status: kitchen.TicketReady, ReadyAt: ago(1), LineIDs: []int64{3}},
			},
			Pass{Since: ago(1), Dishes: 2},
		},
		{
			"on the pass past the boards' window is gone from them, and from here",
			[]Ticket{{Seq: 6, Status: kitchen.TicketReady, ReadyAt: ago(31), LineIDs: []int64{2}}},
			Pass{},
		},
		{
			"at the very start of the window it is still there",
			[]Ticket{{Seq: 6, Status: kitchen.TicketReady, ReadyAt: passSince, LineIDs: []int64{2}}},
			Pass{Since: passSince, Dishes: 1},
		},
		{
			"a voided line on a ticket on the pass is not a dish to take",
			[]Ticket{{Seq: 8, Status: kitchen.TicketReady, ReadyAt: ago(2), LineIDs: []int64{4, 5}}},
			Pass{Since: ago(2), Dishes: 1},
		},
		{
			"a ticket whose every line was voided waits for nobody",
			[]Ticket{{Seq: 8, Status: kitchen.TicketReady, ReadyAt: ago(2), LineIDs: []int64{5}}},
			Pass{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := State{Tickets: tt.tickets, Lines: lines}
			if got := s.WaitingAtThePass(passSince); got != tt.want {
				t.Errorf("WaitingAtThePass = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// TestATicketGoneFromThePass: the boards let a ticket go unserved once it has
// been on the pass since before their recall window began, and only then
// (Phase 20 Task 53). WaitingAtThePass keeps the rest, at the edge included.
func TestATicketGoneFromThePass(t *testing.T) {
	now := time.Date(2026, 11, 28, 20, 0, 0, 0, time.UTC)
	passSince := now.Add(-30 * time.Minute)
	tests := []struct {
		name   string
		ticket Ticket
		want   bool
	}{
		{"in the kitchen", Ticket{Status: kitchen.TicketFired}, false},
		{"being made", Ticket{Status: kitchen.TicketInProgress, StartedAt: now.Add(-time.Hour)}, false},
		{"on the pass a minute", Ticket{Status: kitchen.TicketReady, ReadyAt: now.Add(-time.Minute)}, false},
		{"on the pass the whole window, to the second", Ticket{Status: kitchen.TicketReady, ReadyAt: passSince}, false},
		{"on the pass since before the window", Ticket{Status: kitchen.TicketReady, ReadyAt: passSince.Add(-time.Second)}, true},
		{"served: taken, not let go", Ticket{Status: kitchen.TicketCollected, ReadyAt: now.Add(-2 * time.Hour), ServedAt: now.Add(-time.Hour)}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.ticket.GoneFromPass(passSince); got != tt.want {
				t.Errorf("GoneFromPass = %v, want %v", got, tt.want)
			}
			// What waits at the pass is exactly what is on it and not gone.
			s := State{Lines: []Line{{ID: 1, Qty: 1, Status: LineStatusActive}}, Tickets: []Ticket{{Status: tt.ticket.Status, ReadyAt: tt.ticket.ReadyAt, LineIDs: []int64{1}}}}
			waits := s.WaitingAtThePass(passSince).Dishes == 1
			if onPass := tt.ticket.Status == kitchen.TicketReady && !tt.want; waits != onPass {
				t.Errorf("waits at the pass = %v, want %v", waits, onPass)
			}
		})
	}
}

func TestPassesAddUp(t *testing.T) {
	at := func(m int) time.Time { return time.Date(2026, 11, 6, 20, m, 0, 0, time.UTC) }
	tests := []struct {
		name string
		a, b Pass
		want Pass
	}{
		{"nothing and nothing", Pass{}, Pass{}, Pass{}},
		{"one order's food alone", Pass{Since: at(5), Dishes: 2}, Pass{}, Pass{Since: at(5), Dishes: 2}},
		{"the other's alone", Pass{}, Pass{Since: at(7), Dishes: 1}, Pass{Since: at(7), Dishes: 1}},
		{"both: every dish, since the earlier", Pass{Since: at(7), Dishes: 1}, Pass{Since: at(5), Dishes: 2}, Pass{Since: at(5), Dishes: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.Add(tt.b); got != tt.want {
				t.Errorf("Add = %+v, want %+v", got, tt.want)
			}
		})
	}
}

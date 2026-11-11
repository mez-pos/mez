package order

import (
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/domain/fsm"
	"github.com/mez-pos/mez/internal/domain/kitchen"
)

func TestBumpAndRecall(t *testing.T) {
	sent := []Payload{opened(), coffee(1), TicketSent{Station: "bar", LineIDs: []int64{2}}} // ticket 3
	tests := []struct {
		name    string
		then    []Payload
		status  kitchen.TicketStatus
		wantErr error
	}{
		{"sent is fired", nil, kitchen.TicketFired, nil},
		{"bumped", []Payload{TicketBumped{TicketSeq: 3, Station: "bar"}}, kitchen.TicketReady, nil},
		{"bumped and recalled", []Payload{TicketBumped{TicketSeq: 3, Station: "bar"}, TicketRecalled{TicketSeq: 3, Station: "bar"}}, kitchen.TicketFired, nil},
		{"bumped twice", []Payload{TicketBumped{TicketSeq: 3, Station: "bar"}, TicketBumped{TicketSeq: 3, Station: "bar"}}, "", fsm.ErrInvalidTransition},
		{"recalled unbumped", []Payload{TicketRecalled{TicketSeq: 3, Station: "bar"}}, "", fsm.ErrInvalidTransition},
		{"no such ticket", []Payload{TicketBumped{TicketSeq: 9, Station: "bar"}}, "", ErrTicketNotFound},
		{"another station's ticket", []Payload{TicketBumped{TicketSeq: 3, Station: "kitchen"}}, "", ErrTicketNotFound},
		{"bumped while held", []Payload{OrderHeld{}, TicketBumped{TicketSeq: 3, Station: "bar"}}, kitchen.TicketReady, nil},
		{"started", []Payload{TicketStarted{TicketSeq: 3, Station: "bar"}}, kitchen.TicketInProgress, nil},
		{"started and bumped", []Payload{TicketStarted{TicketSeq: 3, Station: "bar"}, TicketBumped{TicketSeq: 3, Station: "bar"}}, kitchen.TicketReady, nil},
		{"started twice", []Payload{TicketStarted{TicketSeq: 3, Station: "bar"}, TicketStarted{TicketSeq: 3, Station: "bar"}}, "", fsm.ErrInvalidTransition},
		{"started once ready", []Payload{TicketBumped{TicketSeq: 3, Station: "bar"}, TicketStarted{TicketSeq: 3, Station: "bar"}}, "", fsm.ErrInvalidTransition},
		{"recalled while in progress", []Payload{TicketStarted{TicketSeq: 3, Station: "bar"}, TicketRecalled{TicketSeq: 3, Station: "bar"}}, "", fsm.ErrInvalidTransition},
		{"started at another station", []Payload{TicketStarted{TicketSeq: 3, Station: "kitchen"}}, "", ErrTicketNotFound},
		{"started after the bill is closed", []Payload{pay(PaymentCash, 22000), OrderClosed{ClosedBy: 1}, TicketStarted{TicketSeq: 3, Station: "bar"}}, kitchen.TicketInProgress, nil},
		{
			"recalled is new again: it is started afresh",
			[]Payload{TicketStarted{TicketSeq: 3, Station: "bar"}, TicketBumped{TicketSeq: 3, Station: "bar"}, TicketRecalled{TicketSeq: 3, Station: "bar"}},
			kitchen.TicketFired, nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := Project(stream(append(append([]Payload{}, sent...), tt.then...)...), untaxed)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			tk := s.Tickets[0]
			if tk.Status != tt.status || (tt.status == kitchen.TicketReady) == tk.ReadyAt.IsZero() {
				t.Errorf("ticket = %s, ready at %v; want %s", tk.Status, tk.ReadyAt, tt.status)
			}
			// Fired is new on the board: nobody has started it, even after a recall.
			if (tt.status == kitchen.TicketInProgress && tk.StartedAt.IsZero()) || (tt.status == kitchen.TicketFired && !tk.StartedAt.IsZero()) {
				t.Errorf("ticket %s started at %v", tk.Status, tk.StartedAt)
			}
		})
	}
}

// A ticket's round counts the order's tickets at its own station before it,
// and no other station's (KDS-12).
func TestTicketRound(t *testing.T) {
	dosa := coffee(1)
	dosa.Name, dosa.Station = "Masala dosa", "kitchen"
	s, err := Project(stream(
		opened(), coffee(1), TicketSent{Station: "bar", LineIDs: []int64{2}}, // ticket 3: the bar's first
		dosa, TicketSent{Station: "kitchen", LineIDs: []int64{4}}, // ticket 5: the kitchen's first
		coffee(1), TicketSent{Station: "bar", LineIDs: []int64{6}}, // ticket 7: the bar's second
	), untaxed)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int64]int{3: 1, 5: 1, 7: 2}
	for _, tk := range s.Tickets {
		if got := s.TicketRound(tk); got != want[tk.Seq] {
			t.Errorf("ticket %d at %s: round %d, want %d", tk.Seq, tk.Station, got, want[tk.Seq])
		}
	}
}

// TestNothingToMake (KDS-43, ADR-533): a ticket every dish of which was
// voided has nothing to make; one dish left, a comped one (still made), or a
// line the order does not have, and it has.
func TestNothingToMake(t *testing.T) {
	st := State{Lines: []Line{
		{ID: 1, Status: LineStatusVoided},
		{ID: 2, Status: LineStatusVoided},
		{ID: 3, Status: LineStatusActive},
		{ID: 4, Status: LineStatusComped},
	}}
	tests := []struct {
		name  string
		lines []int64
		want  bool
	}{
		{"every dish voided", []int64{1, 2}, true},
		{"one dish still to make", []int64{1, 3}, false},
		{"a comped dish is still made", []int64{1, 4}, false},
		{"a line the order does not have", []int64{1, 9}, false},
		{"no lines", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := st.NothingToMake(Ticket{LineIDs: tt.lines}); got != tt.want {
				t.Errorf("NothingToMake(%v) = %v, want %v", tt.lines, got, tt.want)
			}
		})
	}
}

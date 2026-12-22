package order

import (
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/domain/fsm"
	"github.com/mez-pos/mez/internal/domain/kitchen"
)

// TestALineDone: a cook marks one dish on a ticket made, ahead of the ticket
// (ADR-449), and takes it back with an event of its own.
func TestALineDone(t *testing.T) {
	// Seq 1 opened, 2 a dosa, 3 an idli, 4 the kitchen's ticket with both, 5 a coffee, 6 the bar's.
	sent := []Payload{
		opened(), kitchenItem("Masala dosa"), kitchenItem("Idli vada"),
		TicketSent{Station: "kitchen", LineIDs: []int64{2, 3}},
		coffee(1), TicketSent{Station: "bar", LineIDs: []int64{5}},
	}
	done := func(line int64, yes bool) TicketLineDone {
		return TicketLineDone{TicketSeq: 4, Station: "kitchen", LineID: line, Done: yes}
	}
	with := func(more ...Payload) []Payload { return append(append([]Payload{}, sent...), more...) }

	s := mustProject(t, with(done(2, true))...)
	if !s.Lines[0].Done || s.Lines[0].DoneAt.IsZero() || s.Lines[1].Done {
		t.Errorf("the dosa done: %+v, the idli %+v", s.Lines[0], s.Lines[1])
	}
	// Taken back: not done, and when it was done is gone with it.
	s = mustProject(t, with(done(2, true), done(2, false))...)
	if s.Lines[0].Done || !s.Lines[0].DoneAt.IsZero() {
		t.Errorf("taken back: %+v", s.Lines[0])
	}
	// A ticket picked up, then a dish done; it stays done when the ticket goes on the pass, and when it comes back.
	s = mustProject(t, with(TicketStarted{TicketSeq: 4, Station: "kitchen"}, done(3, true),
		TicketBumped{TicketSeq: 4, Station: "kitchen"}, TicketRecalled{TicketSeq: 4, Station: "kitchen"})...)
	if !s.Lines[1].Done {
		t.Errorf("done, bumped, recalled: %+v", s.Lines[1])
	}
	// Recalled to be made again (EK-9, ADR-597): new, and both its dishes to make, as it was sent; the bar's
	// coffee, done on its own ticket, is not the kitchen's to undo.
	s = mustProject(t, with(done(2, true), done(3, true), TicketLineDone{TicketSeq: 6, Station: "bar", LineID: 5, Done: true},
		TicketBumped{TicketSeq: 4, Station: "kitchen"}, TicketRecalled{TicketSeq: 4, Station: "kitchen", Remake: true})...)
	if s.Tickets[0].Status != kitchen.TicketFired || s.Lines[0].Done || !s.Lines[0].DoneAt.IsZero() || s.Lines[1].Done {
		t.Errorf("remade: ticket %s, the dosa %+v, the idli %+v", s.Tickets[0].Status, s.Lines[0], s.Lines[1])
	}
	if !s.Lines[2].Done {
		t.Errorf("remade, the bar's coffee: %+v", s.Lines[2])
	}
	// Made again, a dish is done again by a tap, as any dish is.
	if _, err := Project(stream(with(done(2, true), TicketBumped{TicketSeq: 4, Station: "kitchen"},
		TicketRecalled{TicketSeq: 4, Station: "kitchen", Remake: true}, done(2, true))...), untaxed); err != nil {
		t.Errorf("a dish done again once remade: %v", err)
	}

	refused := []struct {
		name string
		more []Payload
		want error
	}{
		{"done twice: a second screen's tap", []Payload{done(2, true), done(2, true)}, fsm.ErrInvalidTransition},
		{"taken back when it was never done", []Payload{done(2, false)}, fsm.ErrInvalidTransition},
		{"a line on another ticket", []Payload{TicketLineDone{TicketSeq: 4, Station: "kitchen", LineID: 5, Done: true}}, ErrLineNotFound},
		{"a ticket at another station", []Payload{TicketLineDone{TicketSeq: 4, Station: "bar", LineID: 2, Done: true}}, ErrTicketNotFound},
		{"a ticket there is not", []Payload{TicketLineDone{TicketSeq: 9, Station: "kitchen", LineID: 2, Done: true}}, ErrTicketNotFound},
		{"a voided dish", []Payload{void(2), done(2, true)}, ErrLineNotActive},
		{"a ticket on the pass", []Payload{TicketBumped{TicketSeq: 4, Station: "kitchen"}, done(2, true)}, fsm.ErrInvalidTransition},
	}
	for _, tt := range refused {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Project(stream(with(tt.more...)...), untaxed); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

// The kitchen finishes what it was sent after the bill, as it bumps and
// starts: a dish done is taken on a closed or held order.
func TestALineDoneIsTheKitchens(t *testing.T) {
	if !kitchenEvent(TypeTicketLineDone) {
		t.Error("a line done is not a kitchen event")
	}
}

// A dish sent twice (a send that names lines already sent) is one dish on
// two tickets: done on one is done on both, and taking it back on either
// takes it back (ADR-449). The till and the floor read it by its furthest
// ticket already.
func TestALineDoneOnTwoTickets(t *testing.T) {
	s := mustProject(t, opened(), kitchenItem("Masala dosa"),
		TicketSent{Station: "kitchen", LineIDs: []int64{2}},
		TicketSent{Station: "kitchen", LineIDs: []int64{2}},
		TicketLineDone{TicketSeq: 3, Station: "kitchen", LineID: 2, Done: true})
	if !s.Lines[0].Done {
		t.Fatal("the dosa is not done")
	}
	if _, err := Project(stream(opened(), kitchenItem("Masala dosa"),
		TicketSent{Station: "kitchen", LineIDs: []int64{2}},
		TicketSent{Station: "kitchen", LineIDs: []int64{2}},
		TicketLineDone{TicketSeq: 3, Station: "kitchen", LineID: 2, Done: true},
		TicketLineDone{TicketSeq: 4, Station: "kitchen", LineID: 2, Done: true}), untaxed); !errors.Is(err, fsm.ErrInvalidTransition) {
		t.Errorf("done again on its other ticket: %v", err)
	}
	s = mustProject(t, opened(), kitchenItem("Masala dosa"),
		TicketSent{Station: "kitchen", LineIDs: []int64{2}},
		TicketSent{Station: "kitchen", LineIDs: []int64{2}},
		TicketLineDone{TicketSeq: 3, Station: "kitchen", LineID: 2, Done: true},
		TicketLineDone{TicketSeq: 4, Station: "kitchen", LineID: 2, Done: false})
	if s.Lines[0].Done {
		t.Error("taken back on its other ticket, the dosa is still done")
	}
}

// TestLastDish: the tap that finishes a ticket is known before it is made
// (ADR-451), so a station that readies its tickets with their dishes bumps
// the ticket in the same command.
func TestLastDish(t *testing.T) {
	// Seq 1 opened, 2 a dosa, 3 an idli, 4 a vada, 5 the kitchen's ticket with all three, 6 a coffee, 7 the bar's.
	sent := []Payload{
		opened(), kitchenItem("Masala dosa"), kitchenItem("Idli"), kitchenItem("Medu vada"),
		TicketSent{Station: "kitchen", LineIDs: []int64{2, 3, 4}},
		coffee(1), TicketSent{Station: "bar", LineIDs: []int64{6}},
	}
	done := func(line int64) TicketLineDone {
		return TicketLineDone{TicketSeq: 5, Station: "kitchen", LineID: line, Done: true}
	}
	tests := []struct {
		name string
		more []Payload
		seq  int64
		line int64
		want bool
	}{
		{"the first of three", nil, 5, 2, false},
		{"the second of three", []Payload{done(2)}, 5, 3, false},
		{"the last of three", []Payload{done(2), done(3)}, 5, 4, true},
		{"the last, picked up", []Payload{TicketStarted{TicketSeq: 5, Station: "kitchen"}, done(2), done(3)}, 5, 4, true},
		{"the last but for a voided one", []Payload{void(3), done(2)}, 5, 4, true},
		{"a dish taken back is still to make", []Payload{done(2), done(3), TicketLineDone{TicketSeq: 5, Station: "kitchen", LineID: 3, Done: false}}, 5, 4, false},
		// Nothing to finish: the dish is done already, voided, on another ticket, or the ticket is on the pass.
		{"a dish done already", []Payload{done(2), done(3), done(4)}, 5, 4, false},
		{"a voided dish", []Payload{done(2), done(3), void(4)}, 5, 4, false},
		{"a dish on another ticket", []Payload{done(2), done(3)}, 5, 6, false},
		{"a ticket there is not", nil, 9, 2, false},
		{"a ticket on the pass", []Payload{done(2), done(3), TicketBumped{TicketSeq: 5, Station: "kitchen"}}, 5, 4, false},
		{"the bar's only drink", nil, 7, 6, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := mustProject(t, append(append([]Payload{}, sent...), tt.more...)...)
			if got := s.LastDish(tt.seq, tt.line, 0); got != tt.want {
				t.Errorf("LastDish(%d, %d) = %v, want %v", tt.seq, tt.line, got, tt.want)
			}
		})
	}
}

// TestATicketServed: the expo takes a ticket from the pass to the guest
// (ADR-452), and puts it back with an event of its own.
func TestATicketServed(t *testing.T) {
	// Seq 1 opened, 2 a dosa, 3 the kitchen's ticket, 4 a coffee, 5 the bar's.
	sent := []Payload{
		opened(), kitchenItem("Masala dosa"), TicketSent{Station: "kitchen", LineIDs: []int64{2}},
		coffee(1), TicketSent{Station: "bar", LineIDs: []int64{4}},
	}
	served := func(seq int64, station string, yes bool) TicketServed {
		return TicketServed{TicketSeq: seq, Station: station, Served: yes}
	}
	with := func(more ...Payload) []Payload { return append(append([]Payload{}, sent...), more...) }
	bumped := TicketBumped{TicketSeq: 3, Station: "kitchen"}

	s := mustProject(t, with(bumped, served(3, "kitchen", true))...)
	if tk := s.Tickets[0]; tk.Status != kitchen.TicketCollected || tk.ServedAt.IsZero() || tk.ReadyAt.IsZero() {
		t.Errorf("served: %+v", tk)
	}
	// Taken back: on the pass again, as ready as it was, and no longer served.
	s = mustProject(t, with(bumped, served(3, "kitchen", true), served(3, "kitchen", false))...)
	if tk := s.Tickets[0]; tk.Status != kitchen.TicketReady || !tk.ServedAt.IsZero() || tk.ReadyAt.IsZero() {
		t.Errorf("back on the pass: %+v", tk)
	}
	if got := s.OnThePass(); len(got) != 1 || got[0] != 3 {
		t.Errorf("on the pass: %v", got)
	}
	// The bar's is still in the kitchen: the pass has the kitchen's alone, and not once it is served.
	s = mustProject(t, with(bumped, TicketBumped{TicketSeq: 5, Station: "bar"}, served(5, "bar", true))...)
	if got := s.OnThePass(); len(got) != 1 || got[0] != 3 {
		t.Errorf("on the pass with the bar's served: %v", got)
	}

	refused := []struct {
		name string
		more []Payload
		want error
	}{
		{"served while it is made", []Payload{served(3, "kitchen", true)}, fsm.ErrInvalidTransition},
		{"served while a cook has it", []Payload{TicketStarted{TicketSeq: 3, Station: "kitchen"}, served(3, "kitchen", true)}, fsm.ErrInvalidTransition},
		{"served twice: a second screen's tap", []Payload{bumped, served(3, "kitchen", true), served(3, "kitchen", true)}, fsm.ErrInvalidTransition},
		{"taken back when never served", []Payload{bumped, served(3, "kitchen", false)}, fsm.ErrInvalidTransition},
		{"taken back while it is made", []Payload{served(3, "kitchen", false)}, fsm.ErrInvalidTransition},
		{"taken back while a cook has it", []Payload{TicketStarted{TicketSeq: 3, Station: "kitchen"}, served(3, "kitchen", false)}, fsm.ErrInvalidTransition},
		// A second screen's bump after the expo served it: not a serve undone by the back door.
		{"bumped once served", []Payload{bumped, served(3, "kitchen", true), bumped}, fsm.ErrInvalidTransition},
		{"recalled once served", []Payload{bumped, served(3, "kitchen", true), TicketRecalled{TicketSeq: 3, Station: "kitchen"}}, fsm.ErrInvalidTransition},
		{"a dish done once served", []Payload{bumped, served(3, "kitchen", true), TicketLineDone{TicketSeq: 3, Station: "kitchen", LineID: 2, Done: true}}, fsm.ErrInvalidTransition},
		{"a ticket at another station", []Payload{bumped, served(3, "bar", true)}, ErrTicketNotFound},
		{"a ticket there is not", []Payload{served(9, "kitchen", true)}, ErrTicketNotFound},
	}
	for _, tt := range refused {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Project(stream(with(tt.more...)...), untaxed); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

package order

import (
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/domain/fsm"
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

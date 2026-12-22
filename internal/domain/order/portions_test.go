package order

import (
	"errors"
	"slices"
	"testing"

	"github.com/mez-pos/mez/internal/domain/fsm"
	"github.com/mez-pos/mez/internal/domain/kitchen"
)

// threeDosas is a table's ticket: seq 1 opened, 2 three dosas, 3 an idli, 4
// the kitchen's ticket with both.
func threeDosas(more ...Payload) []Payload {
	dosas := kitchenItem("Masala dosa")
	dosas.Qty = 3
	return append([]Payload{opened(), dosas, kitchenItem("Idli vada"), TicketSent{Station: "kitchen", LineIDs: []int64{2, 3}}}, more...)
}

func portion(line, unit int64, done bool) TicketLineDone {
	return TicketLineDone{TicketSeq: 4, Station: "kitchen", LineID: line, Unit: unit, Done: done}
}

// TestAPortionDone: a cook ticks each plate of a line as it is made
// (ADR-742). The line is done with the last of them and stops being done
// when one is taken back; a line marked whole, as every one was before,
// still folds as it did.
func TestAPortionDone(t *testing.T) {
	remake := []Payload{TicketBumped{TicketSeq: 4, Station: "kitchen"}, TicketRecalled{TicketSeq: 4, Station: "kitchen", Remake: true}}
	undone := []Payload{TicketBumped{TicketSeq: 4, Station: "kitchen"}, TicketRecalled{TicketSeq: 4, Station: "kitchen"}}
	tests := []struct {
		name  string
		more  []Payload
		units []int64
		done  bool
	}{
		{"none", nil, nil, false},
		{"one of three", []Payload{portion(2, 2, true)}, []int64{2}, false},
		{"all three, in any order", []Payload{portion(2, 3, true), portion(2, 1, true), portion(2, 2, true)}, []int64{1, 2, 3}, true},
		{"one taken back once all were made", []Payload{portion(2, 1, true), portion(2, 2, true), portion(2, 3, true), portion(2, 2, false)}, []int64{1, 3}, false},
		{"the only one taken back", []Payload{portion(2, 1, true), portion(2, 1, false)}, nil, false},
		{"the whole line at once", []Payload{portion(2, 0, true)}, nil, true},
		{"one taken back from a line marked whole", []Payload{portion(2, 0, true), portion(2, 2, false)}, []int64{1, 3}, false},
		{"the whole line with one made already", []Payload{portion(2, 1, true), portion(2, 0, true)}, nil, true},
		{"the whole line taken back once every portion was made", []Payload{portion(2, 1, true), portion(2, 2, true), portion(2, 3, true), portion(2, 0, false)}, nil, false},
		{"recalled to be made again", append([]Payload{portion(2, 1, true)}, remake...), nil, false},
		{"a Ready undone keeps what was made", append([]Payload{portion(2, 1, true)}, undone...), []int64{1}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := mustProject(t, threeDosas(tt.more...)...)
			l := s.Lines[0]
			if !slices.Equal(l.DoneUnits, tt.units) || l.Done != tt.done || l.DoneAt.IsZero() == tt.done {
				t.Errorf("portions %v, done %v at %v; want %v, %v", l.DoneUnits, l.Done, l.DoneAt, tt.units, tt.done)
			}
			if s.Lines[1].Done || s.Lines[1].DoneUnits != nil {
				t.Errorf("the idli, untouched: %+v", s.Lines[1])
			}
		})
	}

	refused := []struct {
		name string
		more []Payload
		want error
	}{
		{"made twice: a second screen's tap", []Payload{portion(2, 2, true), portion(2, 2, true)}, fsm.ErrInvalidTransition},
		{"taken back when it was never made", []Payload{portion(2, 1, true), portion(2, 2, false)}, fsm.ErrInvalidTransition},
		{"made on a line marked whole", []Payload{portion(2, 0, true), portion(2, 2, true)}, fsm.ErrInvalidTransition},
		{"the whole line taken back with one made", []Payload{portion(2, 1, true), portion(2, 0, false)}, fsm.ErrInvalidTransition},
		{"a fourth of three", []Payload{portion(2, 4, true)}, ErrLineNotFound},
		{"below the first", []Payload{portion(2, -1, true)}, ErrLineNotFound},
		{"on the pass", []Payload{TicketBumped{TicketSeq: 4, Station: "kitchen"}, portion(2, 1, true)}, fsm.ErrInvalidTransition},
		{"voided", []Payload{void(2), portion(2, 1, true)}, ErrLineNotActive},
	}
	for _, tt := range refused {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Project(stream(threeDosas(tt.more...)...), untaxed); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

// TestTheLastPortionIsTheLastDish: a station that readies its tickets with
// their dishes (ADR-451) readies them with the last portion, and not with
// the first of several (ADR-742).
func TestTheLastPortionIsTheLastDish(t *testing.T) {
	idli := portion(3, 1, true)
	tests := []struct {
		name string
		more []Payload
		line int64
		unit int64
		want bool
	}{
		{"the first portion", []Payload{idli}, 2, 1, false},
		{"the second", []Payload{idli, portion(2, 1, true)}, 2, 3, false},
		{"the last", []Payload{idli, portion(2, 1, true), portion(2, 3, true)}, 2, 2, true},
		{"the last, with another dish to make", []Payload{portion(2, 1, true), portion(2, 3, true)}, 2, 2, false},
		{"one made already, with one left", []Payload{idli, portion(2, 1, true), portion(2, 3, true)}, 2, 3, false},
		{"the whole line, with one made already", []Payload{idli, portion(2, 1, true)}, 2, 0, true},
		{"the only portion of a line of one", []Payload{portion(2, 0, true)}, 3, 1, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mustProject(t, threeDosas(tt.more...)...).LastDish(4, tt.line, tt.unit); got != tt.want {
				t.Errorf("LastDish(4, %d, %d) = %v, want %v", tt.line, tt.unit, got, tt.want)
			}
		})
	}
}

// TestPortionsGoWithTheirDish: two parties become one bill (ADR-644) with a
// dosa of three made: it is still made on the bill, where the kitchen goes
// on with the other two. A carried line whose portions are not its own is
// refused.
func TestPortionsGoWithTheirDish(t *testing.T) {
	bill := mustProject(t, seated(4, 2), food("Idli", 6000), TicketSent{Station: "kitchen", LineIDs: []int64{2}})
	dosas := food("Dosa", 12000)
	dosas.Qty = 3
	goes := mustProject(t, seated(7, 3), dosas, TicketSent{Station: "kitchen", LineIDs: []int64{2}},
		TicketStarted{TicketSeq: 3, Station: "kitchen"},
		TicketLineDone{TicketSeq: 3, Station: "kitchen", LineID: 2, Unit: 2, Done: true})
	stays, _, _ := joined(t, bill, goes)
	i := slices.IndexFunc(stays.Lines, func(l Line) bool { return l.Name == "Dosa" })
	if i < 0 {
		t.Fatalf("the dosas did not come: %+v", stays.Lines)
	}
	if l := stays.Lines[i]; !slices.Equal(l.DoneUnits, []int64{2}) || l.Done {
		t.Errorf("the dosas on the bill: portions %v, done %v; want the second made", l.DoneUnits, l.Done)
	}
	if tk := stays.Tickets[len(stays.Tickets)-1]; tk.Status != kitchen.TicketInProgress {
		t.Errorf("their ticket: %+v", tk)
	}

	for _, units := range [][]int64{{0}, {4}, {1, 1}} {
		carried := LineCarried{LineAdded: dosas, FromOrder: orderThatGoes, FromLine: 2, DoneUnits: units}
		if _, err := Project(stream(seated(4, 2), OrderTookIn(goesRef), carried), untaxed); err == nil {
			t.Errorf("a line of three carried with portions %v made was taken", units)
		}
	}
}

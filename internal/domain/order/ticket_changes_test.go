package order

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"
)

// kitchenItem is a line for the kitchen, so a test can send bar and kitchen apart.
func kitchenItem(name string) LineAdded {
	l := item(name, 1, 12000)
	l.Station = "kitchen"
	return l
}

// TestTicketChanges: a ticket is changed by what its station must now make
// differently, after it was sent, and by nothing else (ADR-446).
func TestTicketChanges(t *testing.T) {
	// Seq 1 opened, 2 a dosa, 3 a coffee, 4 an idli, 5 the kitchen's ticket
	// (lines 2 and 4), 6 the bar's (line 3).
	sent := []Payload{
		opened(), kitchenItem("Masala dosa"), coffee(1), kitchenItem("Idli vada"),
		TicketSent{Station: "kitchen", LineIDs: []int64{2, 4}},
		TicketSent{Station: "bar", LineIDs: []int64{3}},
	}
	tests := []struct {
		name         string
		after        []Payload
		kitchen, bar int64
	}{
		{"nothing since", nil, 0, 0},
		{"a line voided", []Payload{void(4)}, 7, 0},
		{"a line noted", []Payload{NoteAdded{Scope: ScopeLine, LineID: 3, Text: "extra hot"}}, 0, 7},
		{"the order noted", []Payload{NoteAdded{Scope: ScopeOrder, Text: "birthday"}}, 7, 7},
		{"the last change counts", []Payload{void(2), NoteAdded{Scope: ScopeLine, LineID: 4, Text: "no onion"}}, 8, 0},
		// A comp gives a line away: it is still made, so the station has nothing new to do.
		{"a line comped", []Payload{LineComped{LineID: 2, ReasonCode: "regular", AuthorisedBy: 3}}, 0, 0},
		// The void changes it; a note on the voided line afterwards is history, not something to make.
		{"a voided line noted", []Payload{void(4), NoteAdded{Scope: ScopeLine, LineID: 4, Text: "sent back: too salty"}}, 7, 0},
		{"paid for", []Payload{pay(PaymentCash, 1000)}, 0, 0},
		// Where it goes changes every ticket still to go (EC-17, ADR-589): a counter
		// ticket seated, and a party moved on.
		{"seated at a table", []Payload{OrderTableChanged{To: 7}}, 7, 7},
		{"moved again", []Payload{OrderTableChanged{To: 7}, OrderTableChanged{From: 7, To: 9}}, 8, 8},
		// A table joined or parted leaves the party where it is: the dishes go to its own table still.
		{"a table joined", []Payload{OrderTableChanged{To: 7}, TablesJoined{Tables: []int64{8}}}, 7, 7},
		{"a table parted", []Payload{OrderTableChanged{To: 7}, TablesJoined{Tables: []int64{8}}, TablesParted{Tables: []int64{8}}}, 7, 7},
		// One on the pass goes to the new table; one served is at the old one, and moves with the party.
		{"moved once the bar's was served", []Payload{
			TicketBumped{TicketSeq: 5, Station: "kitchen"},
			TicketBumped{TicketSeq: 6, Station: "bar"}, TicketServed{TicketSeq: 6, Station: "bar", Served: true},
			OrderTableChanged{To: 7},
		}, 10, 0},
		// Every dish voided, the kitchen's ticket has nothing to take anywhere: its void is its last change.
		{"moved once the kitchen's every dish was voided", []Payload{void(2), void(4), OrderTableChanged{To: 7}}, 8, 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := mustProject(t, append(append([]Payload{}, sent...), tt.after...)...)
			if got := s.Tickets[0].ChangedSeq; got != tt.kitchen {
				t.Errorf("the kitchen's ticket changed at %d, want %d", got, tt.kitchen)
			}
			if got := s.Tickets[1].ChangedSeq; got != tt.bar {
				t.Errorf("the bar's ticket changed at %d, want %d", got, tt.bar)
			}
		})
	}
}

// TestTicketsChangedBy: what the printer reprints for a change is what the
// board marks CHANGED for it, ticket for ticket (Phase 19 Task 16a2): the
// tickets an event changes are those whose ChangedSeq it set.
func TestTicketsChangedBy(t *testing.T) {
	sent := []Payload{
		opened(), kitchenItem("Masala dosa"), coffee(1), kitchenItem("Idli vada"),
		TicketSent{Station: "kitchen", LineIDs: []int64{2, 4}},
		TicketSent{Station: "bar", LineIDs: []int64{3}},
	}
	tests := []struct {
		name   string
		after  []Payload
		wanted []string // the stations whose tickets the last payload changes
	}{
		{"a line voided", []Payload{void(4)}, []string{"kitchen"}},
		{"a line noted", []Payload{NoteAdded{Scope: ScopeLine, LineID: 3, Text: "extra hot"}}, []string{"bar"}},
		{"the order noted", []Payload{NoteAdded{Scope: ScopeOrder, Text: "birthday"}}, []string{"kitchen", "bar"}},
		{"a line comped", []Payload{LineComped{LineID: 2, ReasonCode: "regular", AuthorisedBy: 3}}, nil},
		{"a voided line noted", []Payload{void(4), NoteAdded{Scope: ScopeLine, LineID: 4, Text: "sent back: too salty"}}, nil},
		{"paid for", []Payload{pay(PaymentCash, 1000)}, nil},
		{"seated at a table", []Payload{OrderTableChanged{To: 7}}, []string{"kitchen", "bar"}},
		{"a table joined", []Payload{OrderTableChanged{To: 7}, TablesJoined{Tables: []int64{8}}}, nil},
		{"moved once the bar's was served", []Payload{
			TicketBumped{TicketSeq: 6, Station: "bar"}, TicketServed{TicketSeq: 6, Station: "bar", Served: true},
			OrderTableChanged{To: 7},
		}, []string{"kitchen"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := mustProject(t, append(append([]Payload{}, sent...), tt.after...)...)
			last := tt.after[len(tt.after)-1]
			seq := int64(len(sent) + len(tt.after))
			var got, marked []string
			for _, tk := range s.TicketsChangedBy(Event{Seq: seq, Payload: last}) {
				got = append(got, tk.Station)
			}
			for _, tk := range s.Tickets {
				if tk.ChangedSeq == seq {
					marked = append(marked, tk.Station)
				}
			}
			if !slices.Equal(got, tt.wanted) || !slices.Equal(got, marked) {
				t.Errorf("changed %q, the board marked %q, want %q", got, marked, tt.wanted)
			}
		})
	}

	// A change before the send changes no ticket: it goes out with it.
	s := mustProject(t, opened(), kitchenItem("Masala dosa"), NoteAdded{Scope: ScopeOrder, Text: "birthday"})
	if got := s.TicketsChangedBy(Event{Seq: 3, Payload: NoteAdded{Scope: ScopeOrder, Text: "birthday"}}); len(got) != 0 {
		t.Errorf("a note before any send changed %d tickets", len(got))
	}

	// Nor one before the send in the same command, as a guest's round
	// appends its notes (ADR-600): the order after it holds the ticket,
	// which went out with the notes on it, and only the earlier ticket of
	// the order is changed by the order's note.
	round := []Payload{
		opened(), kitchenItem("Idli vada"), TicketSent{Station: "kitchen", LineIDs: []int64{2}},
		kitchenItem("Masala dosa"),
		NoteAdded{Scope: ScopeLine, LineID: 4, Text: "no onions"},
		NoteAdded{Scope: ScopeOrder, Text: "a birthday"},
		TicketSent{Station: "kitchen", LineIDs: []int64{4}},
	}
	s = mustProject(t, round...)
	if got := s.TicketsChangedBy(Event{Seq: 5, Payload: round[4]}); len(got) != 0 {
		t.Errorf("a dish's note sent with its ticket changed %+v", got)
	}
	if got := s.TicketsChangedBy(Event{Seq: 6, Payload: round[5]}); len(got) != 1 || got[0].Seq != 3 {
		t.Errorf("the order's note sent with a ticket changed %+v, want only the ticket at 3", got)
	}
	if s.Tickets[1].ChangedSeq != 0 || s.Tickets[0].ChangedSeq != 6 {
		t.Errorf("the board marked %d and %d, want 6 and none", s.Tickets[0].ChangedSeq, s.Tickets[1].ChangedSeq)
	}
}

// TestReachesItsStations: a change that names no station but changes tickets
// already sent goes to every station holding the order's tickets (EC-17,
// ADR-589); a ticket's own events and a void name theirs, and the rest
// change nothing at the kitchen.
func TestReachesItsStations(t *testing.T) {
	tests := []struct {
		p    Payload
		want bool
	}{
		{OrderTableChanged{From: 4, To: 7}, true},
		{NoteAdded{Scope: ScopeOrder, Text: "birthday"}, true},
		{NoteAdded{Scope: ScopeLine, LineID: 2, Text: "extra hot"}, true},
		{LineVoided{LineID: 2, ReasonCode: "wrong_item", Station: "bar"}, false},
		{TicketSent{Station: "bar", LineIDs: []int64{2}}, false},
		{TablesJoined{Tables: []int64{8}}, false},
		{TablesParted{Tables: []int64{8}}, false},
		{pay(PaymentCash, 1000), false},
		// An order that joins another's bill leaves every board that held
		// one of its tickets; what arrives on the bill names its station.
		{OrderJoinedInto{Order: "ord_STAYS001"}, true},
		{OrderTookIn{Order: "ord_GOES0001"}, false},
		{TicketCarried{Station: "bar", LineIDs: []int64{5}, FromOrder: "ord_GOES0001", FromSeq: 3}, false},
	}
	for _, tt := range tests {
		if got := ReachesItsStations(tt.p); got != tt.want {
			t.Errorf("ReachesItsStations(%T) = %v, want %v", tt.p, got, tt.want)
		}
	}
}

// TestTicketReprinted: a sent ticket printed again changes nothing about it,
// not even CHANGED; a ticket the order does not have, or not at that
// station, is refused (ADR-467).
func TestTicketReprinted(t *testing.T) {
	sent := []Payload{opened(), kitchenItem("Masala dosa"), TicketSent{Station: "kitchen", LineIDs: []int64{2}}}
	before := mustProject(t, sent...)
	after := mustProject(t, append(append([]Payload{}, sent...), TicketReprinted{TicketSeq: 3, Station: "kitchen"})...)
	if !reflect.DeepEqual(before.Tickets, after.Tickets) || !reflect.DeepEqual(before.Lines, after.Lines) {
		t.Errorf("a reprint changed the order:\n%+v\n%+v", before.Tickets, after.Tickets)
	}
	if got := after.TicketsChangedBy(Event{Seq: 4, Payload: TicketReprinted{TicketSeq: 3, Station: "kitchen"}}); len(got) != 0 {
		t.Errorf("a reprint is a change to make: %+v", got)
	}
	for _, bad := range []TicketReprinted{{TicketSeq: 9, Station: "kitchen"}, {TicketSeq: 3, Station: "bar"}} {
		if _, err := Project(stream(append(append([]Payload{}, sent...), bad)...), untaxed); !errors.Is(err, ErrTicketNotFound) {
			t.Errorf("reprint %+v: err = %v, want ErrTicketNotFound", bad, err)
		}
	}
}

// A change before a line is sent goes out with it: the ticket is not changed.
func TestTicketChangesBeforeASend(t *testing.T) {
	s := mustProject(t, opened(), kitchenItem("Masala dosa"), NoteAdded{Scope: ScopeLine, LineID: 2, Text: "no onion"},
		NoteAdded{Scope: ScopeOrder, Text: "birthday"}, kitchenItem("Idli vada"), void(5),
		TicketSent{Station: "kitchen", LineIDs: []int64{2}})
	if got := s.Tickets[0].ChangedSeq; got != 0 {
		t.Errorf("a ticket sent after its changes is changed at %d", got)
	}
}

// A ticket keeps who sent it: the actor of its ticket.sent, none for a guest's phone.
func TestTicketSentBy(t *testing.T) {
	events := stream(opened(), kitchenItem("Masala dosa"), kitchenItem("Idli vada"))
	events = append(events,
		NewEvent(4, testAt.Add(3*time.Minute), 27, 2, TicketSent{Station: "kitchen", LineIDs: []int64{2}}),
		NewEvent(5, testAt.Add(4*time.Minute), 0, 0, TicketSent{Station: "kitchen", LineIDs: []int64{3}}),
	)
	s, err := Project(events, untaxed)
	if err != nil {
		t.Fatal(err)
	}
	if s.Tickets[0].SentBy != 27 || s.Tickets[1].SentBy != 0 {
		t.Errorf("sent by %d and %d, want 27 and none", s.Tickets[0].SentBy, s.Tickets[1].SentBy)
	}
}

package order

import (
	"reflect"
	"testing"
)

// routed is a line at a station in a course, priced at 100.00.
func routed(name, station string, course int64) LineAdded {
	return LineAdded{ItemID: 1, Name: name, Qty: 1, UnitPrice: inr(10000), Course: course, Station: station}
}

// dinner is a table's order: drinks in course 1 at the bar, starters in
// course 1 in the kitchen, mains in course 2, one starter voided.
func dinner(t *testing.T, more ...Payload) State {
	t.Helper()
	events := []Payload{
		atTable(4),
		routed("Lime soda", "bar", 1),          // 2
		routed("Samosa", "kitchen", 1),         // 3
		routed("Butter chicken", "kitchen", 2), // 4
		routed("Beer", "bar", 1),               // 5
		routed("Chaat", "kitchen", 1),          // 6
		LineVoided{LineID: 6, ReasonCode: "wrong_item", AuthorisedBy: 1},
		routed("Dal", "kitchen", 2), // 8
	}
	return mustProject(t, append(events, more...)...)
}

func TestTicketsGoOnlyToTheirStations(t *testing.T) {
	s := dinner(t)
	got := Tickets(s, 1)
	want := []TicketSent{
		{Station: "bar", LineIDs: []int64{2, 5}},
		{Station: "kitchen", LineIDs: []int64{3}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("course 1 = %+v, want %+v", got, want)
	}
	if got := Tickets(s, 2); !reflect.DeepEqual(got, []TicketSent{{Station: "kitchen", LineIDs: []int64{4, 8}}}) {
		t.Errorf("course 2 = %+v", got)
	}
	if got := Tickets(s, 3); got != nil {
		t.Errorf("course 3 = %+v", got)
	}
}

func TestFireSendsTheCourseAndNothingElse(t *testing.T) {
	s := dinner(t)
	got := Fire(s, 2)
	want := []Payload{CourseFired{Course: 2}, TicketSent{Station: "kitchen", LineIDs: []int64{4, 8}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("fire 2 = %+v", got)
	}
	// What Fire gives, the order takes.
	after := dinner(t, got...)
	for _, l := range after.Lines {
		if (l.Course == 2) != l.Sent {
			t.Errorf("line %d (course %d) sent = %v", l.ID, l.Course, l.Sent)
		}
	}
	// An empty course is still fired, with no tickets.
	if got := Fire(s, 3); !reflect.DeepEqual(got, []Payload{CourseFired{Course: 3}}) {
		t.Errorf("fire 3 = %+v", got)
	}
}

func TestToSend(t *testing.T) {
	t.Run("nothing fired: the first course goes", func(t *testing.T) {
		got := ToSend(dinner(t))
		want := []Payload{
			CourseFired{Course: 1},
			TicketSent{Station: "bar", LineIDs: []int64{2, 5}},
			TicketSent{Station: "kitchen", LineIDs: []int64{3}},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("= %+v", got)
		}
	})
	t.Run("course 1 out: only what was added to it since, course 2 waits", func(t *testing.T) {
		s := dinner(t)
		s = dinner(t, append(Fire(s, 1), routed("Another beer", "bar", 1), routed("Kulfi", "kitchen", 3))...)
		got := ToSend(s)
		want := []Payload{TicketSent{Station: "bar", LineIDs: []int64{12}}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("= %+v", got)
		}
	})
	t.Run("all sent: nothing", func(t *testing.T) {
		s := dinner(t)
		s = dinner(t, Fire(s, 1)...)
		if got := ToSend(s); got != nil {
			t.Errorf("= %+v", got)
		}
	})
	t.Run("a line in no course goes at once", func(t *testing.T) {
		s := mustProject(t, atTable(4), routed("Water", "bar", 0), routed("Soup", "kitchen", 2))
		got := ToSend(s)
		want := []Payload{
			TicketSent{Station: "bar", LineIDs: []int64{2}},
			CourseFired{Course: 2},
			TicketSent{Station: "kitchen", LineIDs: []int64{3}},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("= %+v", got)
		}
	})
	t.Run("a line with no station goes nowhere", func(t *testing.T) {
		if got := ToSend(mustProject(t, atTable(4), routed("Mystery", "", 1))); got != nil {
			t.Errorf("= %+v", got)
		}
	})
	// RT-2, ADR-714: the till folds a dish taken off with the bin by its
	// sent alone. The send fires its course and marks it so, as every line
	// of the course; it goes on no ticket, so it is never sent.
	t.Run("a dish taken off before the send stays off the ticket, its course fired", func(t *testing.T) {
		taken := []Payload{
			atTable(4), routed("Cold brew", "bar", 1), routed("Cold brew", "bar", 1), routed("Lime soda", "bar", 1),
			LineVoided{LineID: 2, ReasonCode: ReasonEnteredInError, AuthorisedBy: 7},
			LineVoided{LineID: 3, ReasonCode: ReasonEnteredInError, AuthorisedBy: 7},
		}
		send := ToSend(mustProject(t, taken...))
		want := []Payload{CourseFired{Course: 1}, TicketSent{Station: "bar", LineIDs: []int64{4}}}
		if !reflect.DeepEqual(send, want) {
			t.Fatalf("= %+v", send)
		}
		after := mustProject(t, append(taken[:len(taken):len(taken)], send...)...)
		for _, l := range after.Lines[:2] {
			if l.Sent || !l.CourseFired || l.Status != LineStatusVoided {
				t.Errorf("line %d: sent %v, course fired %v, %s", l.ID, l.Sent, l.CourseFired, l.Status)
			}
		}
		if l := after.Lines[2]; !l.Sent {
			t.Errorf("the lime soda was not sent")
		}
	})
}

// TestToSettle (TILL-35, ADR-509): the payment that settles a counter sale
// sends every line still unsent, every course, since the order closes with
// it and a course left for a fire would never go. What Send would comes
// first, then each later course's tickets, ascending, with no course fired
// for them: the ticket's course is the kitchen's word to hold it.
func TestToSettle(t *testing.T) {
	tart := routed("Lemon tart", "kitchen", 2)
	tests := []struct {
		name   string
		events []Payload
		want   []Payload
	}{
		{
			name:   "coffee and a tart, nothing sent: course 1 fired, the tart sent after it",
			events: []Payload{opened(), routed("Filter coffee", "bar", 1), tart},
			want: []Payload{
				CourseFired{Course: 1},
				TicketSent{Station: "bar", LineIDs: []int64{2}},
				TicketSent{Station: "kitchen", LineIDs: []int64{3}},
			},
		},
		{
			name:   "the coffee sent already: the tart alone",
			events: []Payload{opened(), routed("Filter coffee", "bar", 1), tart, CourseFired{Course: 1}, TicketSent{Station: "bar", LineIDs: []int64{2}}},
			want:   []Payload{TicketSent{Station: "kitchen", LineIDs: []int64{3}}},
		},
		{
			name: "two later courses: a ticket a station and a course, ascending",
			events: []Payload{
				opened(),
				routed("Kulfi", "kitchen", 3),  // 2
				routed("Samosa", "kitchen", 1), // 3
				routed("Dal", "kitchen", 2),    // 4
				routed("Lassi", "bar", 3),      // 5
				routed("Paneer", "kitchen", 2), // 6
				CourseFired{Course: 1},
				TicketSent{Station: "kitchen", LineIDs: []int64{3}},
			},
			want: []Payload{
				TicketSent{Station: "kitchen", LineIDs: []int64{4, 6}},
				TicketSent{Station: "kitchen", LineIDs: []int64{2}},
				TicketSent{Station: "bar", LineIDs: []int64{5}},
			},
		},
		{
			name:   "a line in no course and a later course: the first waiting course is fired, as Send does",
			events: []Payload{opened(), routed("Water", "bar", 0), routed("Soup", "kitchen", 2), routed("Kulfi", "kitchen", 3)},
			want: []Payload{
				TicketSent{Station: "bar", LineIDs: []int64{2}},
				CourseFired{Course: 2},
				TicketSent{Station: "kitchen", LineIDs: []int64{3}},
				TicketSent{Station: "kitchen", LineIDs: []int64{4}},
			},
		},
		{
			name: "a later dish voided, or with no station, is not sent",
			events: []Payload{
				opened(), routed("Filter coffee", "bar", 1), tart, routed("Gift card", "", 2),
				LineVoided{LineID: 3, ReasonCode: "wrong_item", AuthorisedBy: 1},
			},
			want: []Payload{CourseFired{Course: 1}, TicketSent{Station: "bar", LineIDs: []int64{2}}},
		},
		{
			name:   "everything sent: nothing",
			events: []Payload{opened(), routed("Filter coffee", "bar", 1), CourseFired{Course: 1}, TicketSent{Station: "bar", LineIDs: []int64{2}}},
		},
		{
			name:   "a later course alone, nothing fired: Send's first waiting course",
			events: []Payload{opened(), tart},
			want:   []Payload{CourseFired{Course: 2}, TicketSent{Station: "kitchen", LineIDs: []int64{2}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := mustProject(t, tt.events...)
			got := ToSettle(s)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("= %+v, want %+v", got, tt.want)
			}
			// Applied, it leaves nothing paid for unsent: every live line
			// with a station has gone.
			after := mustProject(t, append(append([]Payload{}, tt.events...), got...)...)
			for _, l := range after.Lines {
				if l.Status != LineStatusVoided && l.Station != "" && !l.Sent {
					t.Errorf("line %d (%s, course %d) is still unsent", l.ID, l.Name, l.Course)
				}
			}
		})
	}
}

func TestHeld(t *testing.T) {
	mains := []HeldCourse{{Course: 2, LineIDs: []int64{4, 8}}}
	tests := []struct {
		name    string
		then    []Payload
		station string
		want    []HeldCourse
	}{
		{name: "nothing sent yet: a basket, not a course held back", station: "kitchen"},
		{name: "the starters have gone: the mains are coming", then: Fire(dinner(t), 1), station: "kitchen", want: mains},
		{name: "the bar has nothing behind its first round", then: Fire(dinner(t), 1), station: "bar"},
		{name: "no station is nobody's", then: Fire(dinner(t), 1), station: ""},
		{
			name:    "the mains fired too: nothing is held",
			then:    append(Fire(dinner(t), 1), CourseFired{Course: 2}, TicketSent{Station: "kitchen", LineIDs: []int64{4, 8}}),
			station: "kitchen",
		},
		{
			name:    "a held dish voided is not coming",
			then:    append(Fire(dinner(t), 1), LineVoided{LineID: 4, ReasonCode: "wrong_item", AuthorisedBy: 1}),
			station: "kitchen",
			want:    []HeldCourse{{Course: 2, LineIDs: []int64{8}}},
		},
		{
			name:    "a dessert rung up later is held behind the mains, lowest course first",
			then:    append(Fire(dinner(t), 1), routed("Kulfi", "kitchen", 3), routed("Naan", "kitchen", 2)),
			station: "kitchen",
			want:    []HeldCourse{{Course: 2, LineIDs: []int64{4, 8, 13}}, {Course: 3, LineIDs: []int64{12}}},
		},
		{name: "a parked order is not about to be fired", then: append(Fire(dinner(t), 1), OrderHeld{}), station: "kitchen"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Held(dinner(t, tt.then...), tt.station); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Held = %+v, want %+v", got, tt.want)
			}
		})
	}
}

package order

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// What the server writes when two parties become one bill (Phase 20 Task
// 37d, ADR-648): Join's events, folded onto both orders, against what each
// order held before.

var (
	billRef = JoinRef{Order: billThatStays, Number: 142}
	goesRef = JoinRef{Order: orderThatGoes, Number: 143}
)

func seated(table, covers int64) OrderOpened {
	o := opened()
	o.TableID, o.Covers, o.Service = table, covers, ServiceDineIn
	return o
}

func food(name string, minor int64) LineAdded {
	l := item(name, 1, minor)
	l.Station = "kitchen"
	return l
}

// joined folds a join onto both orders, as the store would number it.
func joined(t *testing.T, bill, goes State) (State, State, Joining) {
	t.Helper()
	if err := CheckJoin(bill, goes); err != nil {
		t.Fatalf("CheckJoin: %v", err)
	}
	j := Join(bill, goes, billRef, goesRef)
	at := testAt.Add(3 * time.Hour)
	went, err := Resume(goes, []Event{NewEvent(goes.LastSeq+1, at, 12, 2, j.OnGoes)}, untaxed)
	if err != nil {
		t.Fatalf("the order that goes refused its join: %v", err)
	}
	events := make([]Event, len(j.OnBill))
	for i, p := range j.OnBill {
		events[i] = NewEvent(bill.LastSeq+int64(i)+1, at, 12, 2, p)
	}
	stays, err := Resume(bill, events, untaxed)
	if err != nil {
		t.Fatalf("the bill refused what Join wrote: %v", err)
	}
	return stays, went, j
}

func lineNamed(t *testing.T, s State, name string) Line {
	t.Helper()
	i := slices.IndexFunc(s.Lines, func(l Line) bool { return l.Name == name })
	if i < 0 {
		t.Fatalf("no line %q among %d", name, len(s.Lines))
	}
	return s.Lines[i]
}

func ticketWith(t *testing.T, s State, lineID int64) Ticket {
	t.Helper()
	i := slices.IndexFunc(s.Tickets, func(k Ticket) bool { return slices.Contains(k.LineIDs, lineID) })
	if i < 0 {
		t.Fatalf("no ticket holds line %d", lineID)
	}
	return s.Tickets[i]
}

// TestJoinCarriesAWholeTable is one table with everything on it that a join
// must move or leave: a dish on the pass, a drink served, a comped dessert on
// the dosa's ticket, a dish voided off that ticket, a ticket voided whole, a
// dish not yet sent with a note, the table's own note, a second table and
// two guests.
func TestJoinCarriesAWholeTable(t *testing.T) {
	bill := mustProject(t,
		seated(4, 2),       // 1
		food("Idli", 6000), // 2
		TicketSent{Station: "kitchen", LineIDs: []int64{2}}, // 3
	)
	goes := mustProject(t,
		seated(7, 3),                     // 1
		TablesJoined{Tables: []int64{8}}, // 2
		food("Dosa", 12000),              // 3
		food("Kesari", 8000),             // 4, comped
		food("Vada", 5000),               // 5, voided off the dosa's ticket
		coffee(2),                        // 6, the bar's
		food("Upma", 7000),               // 7, voided, alone on its ticket
		food("Pongal", 9000),             // 8, never sent
		TicketSent{Station: "kitchen", LineIDs: []int64{3, 4, 5}}, // 9
		TicketSent{Station: "bar", LineIDs: []int64{6}},           // 10
		TicketSent{Station: "kitchen", LineIDs: []int64{7}},       // 11
		LineComped{LineID: 4, ReasonCode: "birthday", AuthorisedBy: 9},
		LineVoided{LineID: 5, ReasonCode: "guest_changed_mind", AuthorisedBy: 9},
		LineVoided{LineID: 7, ReasonCode: "guest_changed_mind", AuthorisedBy: 9},
		NoteAdded{Scope: ScopeLine, LineID: 8, Text: "no ghee"},
		NoteAdded{Scope: ScopeOrder, Text: "nut allergy"},
		TicketStarted{TicketSeq: 9, Station: "kitchen"},
		TicketLineDone{TicketSeq: 9, Station: "kitchen", LineID: 3, Done: true},
		TicketBumped{TicketSeq: 9, Station: "kitchen"},
		TicketBumped{TicketSeq: 10, Station: "bar"},
		TicketServed{TicketSeq: 10, Station: "bar", Served: true},
	)
	stays, went, j := joined(t, bill, goes)

	// The order that goes: over, with only what was voided on it, and the
	// ticket nobody has to make still its own.
	if went.Status != StatusClosed || went.JoinedInto == nil || *went.JoinedInto != billRef {
		t.Errorf("the order that went: status %s, joined into %v", went.Status, went.JoinedInto)
	}
	if len(went.Lines) != 2 || len(went.Moved) != 4 || len(went.Tickets) != 1 || went.Tickets[0].Seq != 11 {
		t.Errorf("the order that went keeps %d lines, %d moved, tickets %+v", len(went.Lines), len(went.Moved), went.Tickets)
	}
	if !went.Totals.Total.IsZero() || !went.Totals.BalanceDue.IsZero() {
		t.Errorf("the order that went owes %d of %d", went.Totals.BalanceDue.Minor, went.Totals.Total.Minor)
	}

	// The bill: its own dish and the four that came, priced as they were.
	if len(stays.Lines) != 5 {
		t.Fatalf("the bill has %d lines, want its own and four carried", len(stays.Lines))
	}
	if got, want := stays.Totals.Total.Minor, int64(6000+12000+2*22000+9000); got != want {
		t.Errorf("the bill's total is %d, want %d: the comp gives the kesari away and the voids stayed behind", got, want)
	}
	if got := stays.Totals.Comped.Minor; got != 8000 {
		t.Errorf("comped on the bill: %d, want the kesari's 8000", got)
	}
	if !stays.Totals.Voided.IsZero() {
		t.Errorf("voided on the bill: %d, want nothing: the voids are the other order's", stays.Totals.Voided.Minor)
	}
	kesari := lineNamed(t, stays, "Kesari")
	if kesari.Status != LineStatusComped || kesari.ReasonCode != "birthday" || kesari.AuthorisedBy != 9 {
		t.Errorf("the kesari came as %+v, want the same comp", kesari)
	}
	dosa, pongal, flat := lineNamed(t, stays, "Dosa"), lineNamed(t, stays, "Pongal"), lineNamed(t, stays, "Flat white")
	if !dosa.Done || dosa.DoneAt.IsZero() || !dosa.Sent {
		t.Errorf("the dosa came as done %v at %v, sent %v: want made and sent", dosa.Done, dosa.DoneAt, dosa.Sent)
	}
	if pongal.Sent {
		t.Error("the pongal was never sent and came as sent")
	}
	if dosa.CarriedFrom != (CarriedFrom{Order: orderThatGoes, Line: 3}) {
		t.Errorf("the dosa came from %+v", dosa.CarriedFrom)
	}

	// The tables and the guests.
	if got, want := stays.Tables(), []int64{4, 7, 8}; !slices.Equal(got, want) {
		t.Errorf("the bill sits at %v, want %v", got, want)
	}
	if stays.Covers != 5 {
		t.Errorf("the bill has %d guests, want 2 and 3", stays.Covers)
	}

	// The notes: the dish's on its new line, the table's as the bill's.
	var onPongal, onBill bool
	for _, n := range stays.Notes {
		onPongal = onPongal || (n.Scope == ScopeLine && n.LineID == pongal.ID && n.Text == "no ghee")
		onBill = onBill || (n.Scope == ScopeOrder && n.Text == "nut allergy")
	}
	if !onPongal || !onBill {
		t.Errorf("notes on the bill: %+v, want the pongal's and the table's", stays.Notes)
	}

	// The tickets: the bill's own heard the allergy; the dosa's came on the
	// pass, changed by its own arrival, without the voided vada; the
	// coffee's came served and quiet; the upma's stayed where it was.
	if len(stays.Tickets) != 3 {
		t.Fatalf("the bill has %d tickets, want its own and two carried", len(stays.Tickets))
	}
	own := stays.Tickets[0]
	noteSeq := stays.Notes[len(stays.Notes)-1].Seq
	if own.Seq != 3 || own.ChangedSeq != noteSeq {
		t.Errorf("the bill's own ticket: seq %d changed at %d, want changed by the note at %d", own.Seq, own.ChangedSeq, noteSeq)
	}
	hot := ticketWith(t, stays, dosa.ID)
	if hot.Status != kitchen.TicketReady || hot.StartedAt.IsZero() || hot.ReadyAt.IsZero() || !hot.ServedAt.IsZero() {
		t.Errorf("the dosa's ticket came as %+v, want on the pass with its times", hot)
	}
	if !slices.Equal(hot.LineIDs, []int64{dosa.ID, kesari.ID}) {
		t.Errorf("the dosa's ticket holds %v, want the dosa and the kesari and no vada", hot.LineIDs)
	}
	if hot.ChangedSeq != hot.Seq || hot.Seq <= noteSeq {
		t.Errorf("the dosa's ticket: seq %d changed at %d, want changed by its own arrival, after the note at %d", hot.Seq, hot.ChangedSeq, noteSeq)
	}
	if want := goes.Tickets[0].At; !hot.At.Equal(want) || hot.SentBy != 11 {
		t.Errorf("the dosa's ticket was sent at %v by %d, want %v by 11 as it was", hot.At, hot.SentBy, want)
	}
	cold := ticketWith(t, stays, flat.ID)
	if cold.Status != kitchen.TicketCollected || cold.ServedAt.IsZero() || cold.ChangedSeq != 0 {
		t.Errorf("the coffee's ticket came as %+v, want served and not marked changed", cold)
	}

	// And the events say it in the order that makes that so.
	var kinds []Type
	for _, p := range j.OnBill {
		kinds = append(kinds, p.EventType())
	}
	want := []Type{
		TypeOrderTookIn,
		TypeLineCarried, TypeLineCarried, TypeLineCarried, TypeLineCarried, TypeNoteAdded,
		TypeNoteAdded,
		TypeTicketCarried, TypeTicketCarried,
		TypeTablesJoined, TypeOrderCoversChanged,
	}
	if !slices.Equal(kinds, want) {
		t.Errorf("the bill's events:\n got %v\nwant %v", kinds, want)
	}
}

// TestJoinCarriesATicketFromWhereverItStands: every state the kitchen can
// leave a ticket in, by the events that leave it there, is one the bill
// takes; and the bill's kitchen can go on from it.
func TestJoinCarriesATicketFromWhereverItStands(t *testing.T) {
	k := func(p ...Payload) []Payload { return p }
	started := TicketStarted{TicketSeq: 3, Station: "kitchen"}
	bumped := TicketBumped{TicketSeq: 3, Station: "kitchen"}
	served := TicketServed{TicketSeq: 3, Station: "kitchen", Served: true}
	tests := []struct {
		name   string
		after  []Payload
		want   kitchen.TicketStatus
		thenOK Payload // what the bill's kitchen does next
	}{
		{"just sent", nil, kitchen.TicketFired, TicketStarted{Station: "kitchen"}},
		{"started", k(started), kitchen.TicketInProgress, TicketBumped{Station: "kitchen"}},
		{"bumped straight off the board", k(bumped), kitchen.TicketReady, TicketServed{Station: "kitchen", Served: true}},
		{"started and bumped", k(started, bumped), kitchen.TicketReady, TicketRecalled{Station: "kitchen"}},
		{"served", k(started, bumped, served), kitchen.TicketCollected, TicketServed{Station: "kitchen"}},
		{"served and taken back", k(bumped, served, TicketServed{TicketSeq: 3, Station: "kitchen"}), kitchen.TicketReady, TicketServed{Station: "kitchen", Served: true}},
		{"recalled from the pass", k(started, bumped, TicketRecalled{TicketSeq: 3, Station: "kitchen"}), kitchen.TicketFired, TicketStarted{Station: "kitchen"}},
		{"recalled to make again, and started", k(bumped, TicketRecalled{TicketSeq: 3, Station: "kitchen", Remake: true}, started), kitchen.TicketInProgress, TicketBumped{Station: "kitchen"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bill := mustProject(t, seated(4, 2))
			goes := mustProject(t, with([]Payload{seated(7, 1), food("Dosa", 12000), TicketSent{Station: "kitchen", LineIDs: []int64{2}}}, tt.after...)...)
			stays, went, _ := joined(t, bill, goes)
			if len(went.Tickets) != 0 {
				t.Errorf("the order that went still holds %d tickets", len(went.Tickets))
			}
			if len(stays.Tickets) != 1 || stays.Tickets[0].Status != tt.want {
				t.Fatalf("the bill's tickets: %+v, want one %s", stays.Tickets, tt.want)
			}
			got, was := stays.Tickets[0], goes.Tickets[0]
			if !got.At.Equal(was.At) || !got.StartedAt.Equal(was.StartedAt) || !got.ReadyAt.Equal(was.ReadyAt) || !got.ServedAt.Equal(was.ServedAt) {
				t.Errorf("the ticket's times moved: was %+v, is %+v", was, got)
			}
			// The bill's kitchen goes on from there, by the ticket's new seq.
			var next Payload
			switch p := tt.thenOK.(type) {
			case TicketStarted:
				p.TicketSeq = got.Seq
				next = p
			case TicketBumped:
				p.TicketSeq = got.Seq
				next = p
			case TicketServed:
				p.TicketSeq = got.Seq
				next = p
			case TicketRecalled:
				p.TicketSeq = got.Seq
				next = p
			}
			if _, err := Resume(stays, []Event{NewEvent(stays.LastSeq+1, testAt.Add(4*time.Hour), 12, 2, next)}, untaxed); err != nil {
				t.Errorf("%s on the carried ticket: %v", next.EventType(), err)
			}
		})
	}
}

// TestJoinCountsGuestsOnlyWhereTheyWereCounted: a party with no count adds
// none, and a bill with none takes the other's.
func TestJoinCountsGuestsOnlyWhereTheyWereCounted(t *testing.T) {
	tests := []struct {
		name               string
		bill, goes, covers int64
		counted            bool
	}{
		{"both counted", 2, 3, 5, true},
		{"the bill never counted", 0, 3, 3, true},
		{"the order that goes never counted", 2, 0, 2, false},
		{"neither", 0, 0, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stays, _, j := joined(t, mustProject(t, seated(4, tt.bill)), mustProject(t, seated(7, tt.goes)))
			if stays.Covers != tt.covers {
				t.Errorf("the bill has %d guests, want %d", stays.Covers, tt.covers)
			}
			counted := slices.ContainsFunc(j.OnBill, func(p Payload) bool { return p.EventType() == TypeOrderCoversChanged })
			if counted != tt.counted {
				t.Errorf("guests counted again: %v, want %v", counted, tt.counted)
			}
			// An order seated with nothing ordered still brings its table.
			if !slices.Equal(stays.Tables(), []int64{4, 7}) {
				t.Errorf("the bill sits at %v", stays.Tables())
			}
		})
	}
}

// TestCheckJoin is what only a reader of both orders can refuse.
func TestCheckJoin(t *testing.T) {
	gst := func(pricing tax.Pricing, gstin string) *TaxSnapshot {
		return &TaxSnapshot{Profile: tax.CodeGST, Currency: "INR", Pricing: pricing, GSTIN: gstin, StateCode: "29"}
	}
	acme := &Buyer{Name: "Acme Traders", Registration: "29AAAAA0000A1Z5"}
	open := func(change func(*State)) State {
		s := State{Currency: "INR", Status: StatusOpen, TableID: 4, Taxes: gst(tax.Exclusive, "29ABCDE1234F1ZW")}
		if change != nil {
			change(&s)
		}
		return s
	}
	tests := []struct {
		name       string
		bill, goes State
		want       error
	}{
		{"alike", open(nil), open(nil), nil},
		{"both from before an order carried its taxes", open(func(s *State) { s.Taxes = nil }), open(func(s *State) { s.Taxes = nil }), nil},
		{"both to the same buyer", open(func(s *State) { s.Buyer = acme.Clone() }), open(func(s *State) { s.Buyer = acme.Clone() }), nil},
		{"only the bill names a buyer", open(func(s *State) { s.Buyer = acme }), open(nil), nil},
		{"the order that goes is part paid", open(nil), open(func(s *State) { s.Status = StatusSettling }), nil}, // its fold's to refuse

		{"only the order that goes names a buyer", open(nil), open(func(s *State) { s.Buyer = acme }), ErrJoinBuyer},
		{"two buyers", open(func(s *State) { s.Buyer = &Buyer{Name: "Other Co"} }), open(func(s *State) { s.Buyer = acme }), ErrJoinBuyer},
		{"one priced with tax in, one on top", open(nil), open(func(s *State) { s.Taxes = gst(tax.Inclusive, "29ABCDE1234F1ZW") }), ErrJoinTaxes},
		{"the venue registered between them", open(nil), open(func(s *State) { s.Taxes = gst(tax.Exclusive, "29ZZZZZ9999Z1Z9") }), ErrJoinTaxes},
		{"one taxed, one from before taxes were carried", open(nil), open(func(s *State) { s.Taxes = nil }), ErrJoinTaxes},
		{"another profile", open(nil), open(func(s *State) { s.Taxes = &TaxSnapshot{Profile: tax.CodeNone, Currency: "INR"} }), ErrJoinTaxes},
		{"another currency", open(nil), open(func(s *State) { s.Currency = "USD" }), ErrJoinTaxes},
		{"the order that goes is closed", open(nil), open(func(s *State) { s.Status = StatusClosed }), ErrOrderClosed},
		{"it is closed, and differs too", open(nil), open(func(s *State) { s.Status, s.Buyer = StatusClosed, acme }), ErrOrderClosed},
		{"it has joined a bill already", open(nil), open(func(s *State) { s.Status, s.JoinedInto = StatusClosed, &JoinRef{Order: "ord_OTHER001"} }), ErrOrderJoined},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckJoin(tt.bill, tt.goes)
			if !errors.Is(err, tt.want) || (tt.want == nil && err != nil) {
				t.Errorf("CheckJoin = %v, want %v", err, tt.want)
			}
		})
	}
	// A joined order is closed too, to a reader that knows only that.
	if err := CheckJoin(open(nil), open(func(s *State) { s.Status, s.JoinedInto = StatusClosed, &JoinRef{Order: "ord_OTHER001"} })); !errors.Is(err, ErrOrderClosed) {
		t.Errorf("a joined order's refusal is not also closed: %v", err)
	}
}

// TestJoinKeepsACourseFired: a dish whose course was fired where it came
// from is fired on the bill, sent or not, though the bill never fired that
// course; a dish the bill rings up in that course afterwards still waits.
func TestJoinKeepsACourseFired(t *testing.T) {
	dessert := food("Kesari", 8000)
	dessert.Course = 2
	held := food("Payasam", 7000)
	held.Course = 3
	bill := mustProject(t, seated(4, 2))
	goes := mustProject(t, seated(7, 2), CourseFired{Course: 2}, dessert, held)
	stays, _, _ := joined(t, bill, goes)

	if l := lineNamed(t, stays, "Kesari"); !l.CourseFired || l.Sent {
		t.Errorf("the kesari came as fired %v, sent %v: want fired and waiting to be sent", l.CourseFired, l.Sent)
	}
	if l := lineNamed(t, stays, "Payasam"); l.CourseFired {
		t.Error("the payasam's course was never fired, and it came as fired")
	}
	if len(stays.FiredCourses) != 0 {
		t.Errorf("the bill's fired courses are %v, want none: the join fires no course of the bill's", stays.FiredCourses)
	}
	after, err := Resume(stays, []Event{NewEvent(stays.LastSeq+1, testAt.Add(4*time.Hour), 12, 2, dessert)}, untaxed)
	if err != nil {
		t.Fatal(err)
	}
	if l := after.Lines[len(after.Lines)-1]; l.CourseFired {
		t.Error("a dessert rung up on the bill after the join is fired, though the bill fired no course 2")
	}
}

// TestJoinOfTwoPartiesAtOneTable: strangers who shared a long table (ADR-578)
// and became one party. The bill sits there already, and joins only what it
// does not hold.
func TestJoinOfTwoPartiesAtOneTable(t *testing.T) {
	tests := []struct {
		name       string
		bill, goes []Payload
		tables     []int64
		joins      bool
	}{
		{"the same table and no other", []Payload{seated(4, 2)}, []Payload{seated(4, 1)}, []int64{4}, false},
		{"the same table and one of its own", []Payload{seated(4, 2)}, []Payload{seated(4, 1), TablesJoined{Tables: []int64{8}}}, []int64{4, 8}, true},
		{"a table the bill has joined", []Payload{seated(4, 2), TablesJoined{Tables: []int64{5}}}, []Payload{seated(5, 1)}, []int64{4, 5}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stays, _, j := joined(t, mustProject(t, tt.bill...), mustProject(t, tt.goes...))
			if !slices.Equal(stays.Tables(), tt.tables) {
				t.Errorf("the bill sits at %v, want %v", stays.Tables(), tt.tables)
			}
			joins := slices.ContainsFunc(j.OnBill, func(p Payload) bool { return p.EventType() == TypeTablesJoined })
			if joins != tt.joins {
				t.Errorf("tables joined: %v, want %v", joins, tt.joins)
			}
		})
	}
}

// TestJoinCountsGuestsUpToTheMost: two counts that pass the most an order
// holds still join, at the most.
func TestJoinCountsGuestsUpToTheMost(t *testing.T) {
	stays, _, _ := joined(t, mustProject(t, seated(4, MaxCovers-1)), mustProject(t, seated(7, 5)))
	if stays.Covers != MaxCovers {
		t.Errorf("the bill has %d guests, want the most, %d", stays.Covers, MaxCovers)
	}
	full, _, j := joined(t, mustProject(t, seated(4, MaxCovers)), mustProject(t, seated(7, 5)))
	if full.Covers != MaxCovers || slices.ContainsFunc(j.OnBill, func(p Payload) bool { return p.EventType() == TypeOrderCoversChanged }) {
		t.Errorf("a full bill: %d guests, and a count that changes nothing was written", full.Covers)
	}
}

// TestAJoinedOrderSaysWhereItWent: the refusal of an order that has joined a
// bill carries that bill, whether the fold refuses an event or a reader
// judges the state (ADR-644, 13), and is closed to a reader that knows no
// more than that.
func TestAJoinedOrderSaysWhereItWent(t *testing.T) {
	_, went, _ := joined(t, mustProject(t, seated(4, 2)), mustProject(t, seated(7, 2), food("Dosa", 12000)))

	_, err := Resume(went, []Event{NewEvent(went.LastSeq+1, testAt.Add(4*time.Hour), 12, 2, food("Vada", 5000))}, untaxed)
	for name, err := range map[string]error{"the fold's": err, "the state's": went.JoinedRefusal()} {
		var joined *JoinedError
		if !errors.As(err, &joined) || joined.Into != billRef {
			t.Errorf("%s refusal names %+v, want the bill %+v: %v", name, joined, billRef, err)
		}
		if !errors.Is(err, ErrOrderJoined) || !errors.Is(err, ErrOrderClosed) {
			t.Errorf("%s refusal is not both joined and closed: %v", name, err)
		}
	}
	if err := mustProject(t, seated(4, 2)).JoinedRefusal(); err != nil {
		t.Errorf("an order that joined nothing refuses as joined: %v", err)
	}
}

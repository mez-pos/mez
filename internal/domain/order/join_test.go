package order

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// Two parties become one bill (Phase 20 Task 37c, ADR-644, 6 to 10 and 12;
// ADR-647). The order that goes says order.joined_into: its dishes leave it
// and it ends with no bill. The bill that stays says order.took_in, then a
// line.carried for each dish and a ticket.carried for each ticket. One
// transaction writes both streams (37d); here each order checks its own
// story.

const (
	billThatStays = "ord_STAYS001"
	orderThatGoes = "ord_GOES0001"
)

var (
	joinsBill = OrderJoinedInto{Order: billThatStays, Number: 142}
	takesIn   = OrderTookIn{Order: orderThatGoes, Number: 143}
)

func with(base []Payload, more ...Payload) []Payload {
	return append(append([]Payload{}, base...), more...)
}

// carried is a dish from the order that goes, as line.added rang it up.
func carried(fromLine int64, l LineAdded) LineCarried {
	return LineCarried{LineAdded: l, FromOrder: orderThatGoes, FromLine: fromLine}
}

func TestAnOrderJoinsAnothersBill(t *testing.T) {
	// A table of two: two flat whites (line 2, 440.00) and a third (line 3).
	party := []Payload{atTable(7), coffee(2), coffee(1)}
	ten := inr(1000)
	tests := []struct {
		name    string
		events  []Payload
		wantErr error
		// moved is the ids of the lines that left; kept those still on the order.
		moved, kept []int64
	}{
		{"a party with dishes", with(party, joinsBill), nil, []int64{2, 3}, nil},
		{"a party seated with nothing ordered", []Payload{atTable(7), joinsBill}, nil, nil, nil},
		{"a party over two tables", with(party, TablesJoined{Tables: []int64{8}}, joinsBill), nil, []int64{2, 3}, nil},
		{"a dish voided before stays, with its void", with(party, void(3), joinsBill), nil, []int64{2}, []int64{3}},
		{"a comped dish goes with the rest", with(party, LineComped{LineID: 3, ReasonCode: "birthday", AuthorisedBy: 3}, joinsBill), nil, []int64{2, 3}, nil},
		{"a payment taken back first", with(party, pay(PaymentCash, 10000), PaymentVoided{PaymentID: 4, Reason: "wrong bill", AuthorisedBy: 3}, joinsBill), nil, []int64{2, 3}, nil},
		{"a discount taken off again first", with(party, pct(ScopeOrder, 0, 1000), DiscountRemoved{Seq: 4, Reason: "entered_in_error", AuthorisedBy: 3}, joinsBill), nil, []int64{2, 3}, nil},
		{"a line's discount taken off again first", with(party, pct(ScopeLine, 3, 1000), DiscountRemoved{Seq: 4, Reason: "entered_in_error", AuthorisedBy: 3}, joinsBill), nil, []int64{2, 3}, nil},
		{"a discount on a dish since voided", with(party, pct(ScopeLine, 3, 1000), void(3), joinsBill), nil, []int64{2}, []int64{3}},
		{"a buyer named: the server's to refuse, not the order's", with(party, BuyerSet{Name: "Acme Traders"}, joinsBill), nil, []int64{2, 3}, nil},
		{"brought back from being put aside", with(party, OrderHeld{}, OrderResumed{}, joinsBill), nil, []int64{2, 3}, nil},
		{"with no daily number, an order from before them", with(party, OrderJoinedInto{Order: billThatStays}), nil, []int64{2, 3}, nil},
		// Closed with nothing on it and reopened: it has no invoice, so it is an order like any other.
		{"closed empty, reopened, then ordered at", []Payload{atTable(7), closed, OrderReopened{Reason: "sat down again", AuthorisedBy: 3}, coffee(1), joinsBill}, nil, []int64{4}, nil},

		{"a counter ticket", []Payload{opened(), coffee(1), joinsBill}, ErrNoTable, nil, nil},
		{"a takeaway", []Payload{openedAs(ServiceTakeaway, 0), coffee(1), joinsBill}, ErrNoTable, nil, nil},
		{"part paid", with(party, pay(PaymentCash, 10000), joinsBill), ErrJoinPaid, nil, nil},
		{"paid twice, one taken back", with(party, pay(PaymentCash, 10000), pay(PaymentUPI, 5000), PaymentVoided{PaymentID: 4, Reason: "wrong bill", AuthorisedBy: 3}, joinsBill), ErrJoinPaid, nil, nil},
		{"paid in full and invoiced", with(party, pay(PaymentCash, 66000), invoiceNo("NF/26-27/000001"), joinsBill), ErrOrderInvoiced, nil, nil},
		{"a percentage off the order", with(party, pct(ScopeOrder, 0, 1000), joinsBill), ErrJoinDiscount, nil, nil},
		{"an amount off the order", with(party, DiscountApplied{Scope: ScopeOrder, Kind: DiscountAmount, Amount: &ten, Reason: "regular"}, joinsBill), ErrJoinDiscount, nil, nil},
		{"a percentage off a dish", with(party, pct(ScopeLine, 3, 1000), joinsBill), ErrJoinDiscount, nil, nil},
		{"put aside", with(party, OrderHeld{}, joinsBill), ErrOrderHeld, nil, nil},
		{"closed", []Payload{atTable(7), closed, joinsBill}, ErrOrderClosed, nil, nil},
		{"naming no bill", with(party, OrderJoinedInto{Number: 142}), ErrInvalidPayload, nil, nil},
		{"naming a bill of spaces", with(party, OrderJoinedInto{Order: "  ", Number: 142}), ErrInvalidPayload, nil, nil},
		{"a number below nothing", with(party, OrderJoinedInto{Order: billThatStays, Number: -1}), ErrInvalidPayload, nil, nil},
		{"twice", with(party, joinsBill, joinsBill), ErrOrderJoined, nil, nil},
		{"before the order opens", []Payload{joinsBill}, ErrNotOpened, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := Project(stream(tt.events...), untaxed)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if s.Status != StatusClosed || s.ClosedBy != 11 || s.ClosedAt.IsZero() {
				t.Errorf("status %s, closed by %d at %v; want closed by whoever joined it, then", s.Status, s.ClosedBy, s.ClosedAt)
			}
			if s.JoinedInto == nil || s.JoinedInto.Order != billThatStays {
				t.Fatalf("joined into %+v, want %s", s.JoinedInto, billThatStays)
			}
			var moved, kept []int64
			for _, m := range s.Moved {
				moved = append(moved, m.ID)
			}
			for _, l := range s.Lines {
				kept = append(kept, l.ID)
				if l.Status != LineStatusVoided {
					t.Errorf("line %d is still on the order, %s", l.ID, l.Status)
				}
			}
			if !slices.Equal(moved, tt.moved) || !slices.Equal(kept, tt.kept) {
				t.Errorf("moved %v and kept %v, want %v and %v", moved, kept, tt.moved, tt.kept)
			}
			// It owes nothing and sold nothing: no bill.
			tot := s.Totals
			if tot.Gross.Minor != 0 || tot.Total.Minor != 0 || tot.BalanceDue.Minor != 0 || tot.Comped.Minor != 0 || tot.Tax.Minor != 0 {
				t.Errorf("totals = %+v, want nothing sold and nothing owed", tot)
			}
			if s.Invoiced || len(s.Invoices) != 0 {
				t.Error("an order that joined another's bill has an invoice")
			}
			// Where it sat is its history; the tables are the bill's now.
			if s.TableID != 7 {
				t.Errorf("table = %d, want the 7 it sat at", s.TableID)
			}
		})
	}
}

// What left is said, for the order's own screen: each dish's name and how
// many, in the order they were rung up.
func TestAJoinedOrderSaysWhatLeft(t *testing.T) {
	s := mustProject(t,
		atTable(7),
		coffee(2),                   // 2: 440.00
		item("Brownie", 1, 18000),   // 3
		void(3),                     // 4
		item("Cold brew", 3, 24000), // 5: 720.00, comped
		LineComped{LineID: 5, ReasonCode: "long_wait", AuthorisedBy: 3},
		NoteAdded{Scope: ScopeLine, LineID: 2, Text: "extra hot"},
		pct(ScopeLine, 2, 1000), // 8
		DiscountRemoved{Seq: 8, Reason: "entered_in_error", AuthorisedBy: 3},
		joinsBill,
	)
	if len(s.Moved) != 2 {
		t.Fatalf("moved = %+v, want the flat whites and the cold brews", s.Moved)
	}
	flat, brew := s.Moved[0], s.Moved[1]
	if flat.ID != 2 || flat.Name != "Flat white" || flat.Qty != 2 || flat.Status != LineStatusActive || flat.Gross.Minor != 44000 {
		t.Errorf("the flat whites left as %+v", flat)
	}
	if brew.ID != 5 || brew.Qty != 3 || brew.Status != LineStatusComped || brew.ReasonCode != "long_wait" || brew.AuthorisedBy != 3 || brew.Gross.Minor != 72000 {
		t.Errorf("the comped cold brews left as %+v, want what they were, why and by whom", brew)
	}
	if s.Totals.Voided.Minor != 18000 {
		t.Errorf("voided = %d, want the brownie's 180.00, voided here before the join", s.Totals.Voided.Minor)
	}
	if s.JoinedInto.Number != 142 {
		t.Errorf("joined into #%d, want #142", s.JoinedInto.Number)
	}
	// The order's history still finds each line it names: one that stayed,
	// one that left, and none it never had.
	for id, want := range map[int64]string{2: "Flat white", 3: "Brownie", 5: "Cold brew"} {
		if l, ok := s.LineEver(id); !ok || l.Name != want {
			t.Errorf("LineEver(%d) = %q, %v; want %q", id, l.Name, ok, want)
		}
	}
	if _, ok := s.LineEver(9); ok {
		t.Error("LineEver found a line the order never had")
	}
	// Its note and the discount taken off it are still its history, and
	// take nothing off anything.
	if len(s.Notes) != 1 || s.Notes[0].LineID != 2 {
		t.Errorf("notes = %+v, want the one on the flat whites kept", s.Notes)
	}
	if len(s.Discounts) != 1 || !s.Discounts[0].Removed || s.Discounts[0].Value.Minor != 0 {
		t.Errorf("discounts = %+v, want the one taken off, kept and worth nothing", s.Discounts)
	}
	// A note on a dish that left is refused, and says where the dish is: it
	// is another bill's now, and the note belongs there.
	late := append(stream(atTable(7), coffee(2), joinsBill), NewEvent(4, testAt, 11, 2, NoteAdded{Scope: ScopeLine, LineID: 2, Text: "no sugar"}))
	if _, err := Project(late, untaxed); !errors.Is(err, ErrOrderJoined) {
		t.Errorf("a note on a dish that left: err = %v, want %v", err, ErrOrderJoined)
	}
}

// The kitchen's tickets go with their dishes. One whose every dish was
// voided has nothing to carry and stays, for the cook to see the cancel.
func TestAJoinedOrdersTicketsGoWithTheirDishes(t *testing.T) {
	s := mustProject(t,
		atTable(7),
		coffee(1), // 2
		coffee(1), // 3
		TicketSent{Station: "bar", LineIDs: []int64{2}}, // 4: goes
		TicketSent{Station: "bar", LineIDs: []int64{3}}, // 5: its dish voided, stays
		void(3),
		coffee(1), // 7
		coffee(1), // 8
		TicketSent{Station: "bar", LineIDs: []int64{7, 8}}, // 9: one dish voided, goes with the other
		void(8),
		joinsBill,
	)
	var seqs []int64
	for _, tk := range s.Tickets {
		seqs = append(seqs, tk.Seq)
	}
	if !slices.Equal(seqs, []int64{5}) {
		t.Errorf("tickets left = %v, want only 5, the one with nothing to carry", seqs)
	}
	// A kitchen event on a ticket that went is refused; one on the ticket
	// that stayed is still taken, closed or not.
	events := stream(atTable(7), coffee(1), coffee(1),
		TicketSent{Station: "bar", LineIDs: []int64{2}}, TicketSent{Station: "bar", LineIDs: []int64{3}}, void(3), joinsBill)
	gone := append(slices.Clone(events), NewEvent(8, testAt, 11, 2, TicketBumped{TicketSeq: 4, Station: "bar"}))
	if _, err := Project(gone, untaxed); !errors.Is(err, ErrTicketNotFound) {
		t.Errorf("a bump of a ticket that went: err = %v, want %v", err, ErrTicketNotFound)
	}
	stayed := append(slices.Clone(events), NewEvent(8, testAt, 11, 2, TicketStarted{TicketSeq: 5, Station: "bar"}))
	if _, err := Project(stayed, untaxed); err != nil {
		t.Errorf("a start of the ticket that stayed: %v", err)
	}
}

// Once joined the order takes a note and nothing that would make it a bill
// again. What it refuses it refuses as joined, which is also closed, so a
// till that knows only "closed" still says something true.
func TestAJoinedOrderIsOver(t *testing.T) {
	joined := []Payload{atTable(7), coffee(1), joinsBill}
	tests := []struct {
		name    string
		then    Payload
		wantErr error
		closed  bool // the refusal is also ErrOrderClosed
	}{
		// A closed order takes a note; this one's dishes are cooking for
		// another bill, and "nut allergy" said here would reach nobody
		// (ADR-649, 2).
		{"a note", NoteAdded{Scope: ScopeOrder, Text: "nut allergy"}, ErrOrderJoined, true},
		{"a dish", coffee(1), ErrOrderJoined, true},
		{"a payment", pay(PaymentCash, 100), ErrOrderJoined, true},
		{"a move", OrderTableChanged{From: 7, To: 9}, ErrOrderJoined, true},
		{"a count of its guests", CoversChanged{From: 2, To: 3}, ErrOrderJoined, true},
		{"a close", closed, ErrOrderJoined, true},
		{"joining again", OrderJoinedInto{Order: "ord_OTHER001"}, ErrOrderJoined, true},
		{"taking another in", takesIn, ErrOrderJoined, true},
		{"a reopen", OrderReopened{Reason: "wrong table", AuthorisedBy: 3}, ErrOrderJoined, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Project(stream(with(joined, tt.then)...), untaxed)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.closed && !errors.Is(err, ErrOrderClosed) {
				t.Errorf("err = %v, want it to read as closed too", err)
			}
		})
	}
	// An order closed in the ordinary way still says closed, and not joined.
	_, err := Project(stream(atTable(7), closed, coffee(1)), untaxed)
	if !errors.Is(err, ErrOrderClosed) || errors.Is(err, ErrOrderJoined) {
		t.Errorf("a dish on a closed order: err = %v, want closed and not joined", err)
	}
}

func TestABillTakesAnotherOrderIn(t *testing.T) {
	// The bill that stays: a table of two with one flat white (line 2).
	bill := []Payload{atTable(4), coffee(1)}
	taken := with(bill, takesIn) // seq 3
	comp := &CarriedComp{ReasonCode: "birthday", AuthorisedBy: 3}
	usd := coffee(1)
	usd.UnitPrice.Currency = "USD"
	tests := []struct {
		name    string
		events  []Payload
		wantErr error
	}{
		{"takes an order in", taken, nil},
		{"and its dishes", with(taken, carried(2, coffee(2)), carried(3, item("Brownie", 1, 18000))), nil},
		{"a comped dish, with why and who", with(taken, LineCarried{LineAdded: coffee(1), FromOrder: orderThatGoes, FromLine: 2, Comp: comp}), nil},
		{"a dish the kitchen marked made", with(taken, LineCarried{LineAdded: coffee(1), FromOrder: orderThatGoes, FromLine: 2, DoneAt: testAt}), nil},
		{"two orders, one after the other", with(taken, carried(2, coffee(1)), OrderTookIn{Order: "ord_THIRD001"}, LineCarried{LineAdded: coffee(1), FromOrder: "ord_THIRD001", FromLine: 2}), nil},
		{"part paid, not yet invoiced", with(bill, pay(PaymentCash, 10000), takesIn, carried(2, coffee(1))), nil},

		{"a counter ticket", []Payload{opened(), coffee(1), takesIn}, ErrNoTable},
		{"naming no order", with(bill, OrderTookIn{}), ErrInvalidPayload},
		{"a number below nothing", with(bill, OrderTookIn{Order: orderThatGoes, Number: -3}), ErrInvalidPayload},
		{"the same order twice", with(taken, takesIn), ErrInvalidPayload},
		{"invoiced", with(bill, pay(PaymentCash, 22000), invoiceNo("NF/26-27/000001"), takesIn), ErrOrderInvoiced},
		{"put aside", with(bill, OrderHeld{}, takesIn), ErrOrderHeld},
		{"closed", []Payload{atTable(4), closed, takesIn}, ErrOrderClosed},

		{"a dish from an order never taken in", with(bill, carried(2, coffee(1))), ErrNotTakenIn},
		{"a dish from another order than the one taken in", with(taken, LineCarried{LineAdded: coffee(1), FromOrder: "ord_OTHER001", FromLine: 2}), ErrNotTakenIn},
		{"a dish from no order", with(taken, LineCarried{LineAdded: coffee(1), FromLine: 2}), ErrNotTakenIn},
		{"the same dish twice", with(taken, carried(2, coffee(1)), carried(2, coffee(1))), ErrInvalidPayload},
		{"a dish that was no line", with(taken, carried(0, coffee(1))), ErrInvalidPayload},
		{"none of a dish", with(taken, carried(2, coffee(0))), ErrInvalidPayload},
		{"a dish with no name", with(taken, carried(2, LineAdded{Qty: 1, UnitPrice: inr(100), Station: "bar"})), ErrInvalidPayload},
		{"a dish in another currency", with(taken, carried(2, usd)), ErrInvalidPayload},
		{"a comp with no reason", with(taken, LineCarried{LineAdded: coffee(1), FromOrder: orderThatGoes, FromLine: 2, Comp: &CarriedComp{AuthorisedBy: 3}}), ErrInvalidPayload},
		{"a comp nobody allowed", with(taken, LineCarried{LineAdded: coffee(1), FromOrder: orderThatGoes, FromLine: 2, Comp: &CarriedComp{ReasonCode: "birthday"}}), ErrInvalidPayload},
		{"a dish carried once the bill is invoiced", with(taken, pay(PaymentCash, 22000), invoiceNo("NF/26-27/000001"), carried(2, coffee(1))), ErrOrderInvoiced},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Project(stream(tt.events...), untaxed)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

// A carried dish is a line of the bill like any other: its id the seq of its
// event, its price the one it was rung up at, where it came from kept.
func TestCarriedDishesAreTheBillsLines(t *testing.T) {
	made := testAt.Add(-3 * time.Minute)
	s := mustProject(t,
		atTable(4),
		coffee(1),             // 2: 220.00
		takesIn,               // 3
		carried(2, coffee(2)), // 4: 440.00
		LineCarried{LineAdded: item("Brownie", 1, 18000), FromOrder: orderThatGoes, FromLine: 5, Comp: &CarriedComp{ReasonCode: "birthday", AuthorisedBy: 3}}, // 5
		LineCarried{LineAdded: item("Cold brew", 1, 24000), FromOrder: orderThatGoes, FromLine: 6, DoneAt: made},                                              // 6
	)
	if len(s.TookIn) != 1 || s.TookIn[0] != (JoinRef{Order: orderThatGoes, Number: 143}) {
		t.Fatalf("took in %+v", s.TookIn)
	}
	if len(s.Lines) != 4 {
		t.Fatalf("%d lines, want 4", len(s.Lines))
	}
	own, flat, brownie, brew := s.Lines[0], s.Lines[1], s.Lines[2], s.Lines[3]
	if own.CarriedFrom != (CarriedFrom{}) {
		t.Errorf("the bill's own line says it was carried: %+v", own.CarriedFrom)
	}
	if flat.ID != 4 || flat.Qty != 2 || flat.Gross.Minor != 44000 || flat.Status != LineStatusActive || flat.CarriedFrom != (CarriedFrom{Order: orderThatGoes, Line: 2}) {
		t.Errorf("the flat whites = %+v", flat)
	}
	if flat.Sent || flat.Done {
		t.Error("a dish carried with no ticket is marked sent or made")
	}
	if brownie.ID != 5 || brownie.Status != LineStatusComped || brownie.ReasonCode != "birthday" || brownie.AuthorisedBy != 3 || brownie.Net.Minor != 0 {
		t.Errorf("the comped brownie = %+v", brownie)
	}
	if !brew.Done || !brew.DoneAt.Equal(made) {
		t.Errorf("the cold brew made at %v: done %v at %v", made, brew.Done, brew.DoneAt)
	}
	// 220 + 440 + 240; the brownie is given away.
	if got := s.Totals; got.Gross.Minor != 90000 || got.Total.Minor != 90000 || got.BalanceDue.Minor != 90000 || got.Comped.Minor != 18000 {
		t.Errorf("totals = %+v", got)
	}
	// A carried dish is changed as any dish is: voided, it is off the bill.
	after, err := Resume(s, []Event{NewEvent(7, testAt, 11, 2, void(4))}, untaxed)
	if err != nil {
		t.Fatal(err)
	}
	if after.Totals.Total.Minor != 46000 || after.Totals.Voided.Minor != 44000 {
		t.Errorf("after the carried flat whites are voided: %+v", after.Totals)
	}
}

func TestCarriedTickets(t *testing.T) {
	// Seq 3 takes the order in; 4 and 5 are its flat white and its brownie.
	base := []Payload{atTable(4), coffee(1), takesIn, carried(2, coffee(1)), LineCarried{LineAdded: item("Brownie", 1, 18000), FromOrder: orderThatGoes, FromLine: 3, Comp: nil}}
	sent := testAt.Add(-10 * time.Minute)
	started, ready, served := sent.Add(2*time.Minute), sent.Add(6*time.Minute), sent.Add(8*time.Minute)
	ticket := func(status kitchen.TicketStatus, lines ...int64) TicketCarried {
		tc := TicketCarried{Station: "bar", LineIDs: lines, FromOrder: orderThatGoes, FromSeq: 4, SentAt: sent, SentBy: 12, Status: status}
		switch status {
		case kitchen.TicketInProgress:
			tc.StartedAt = started
		case kitchen.TicketReady:
			tc.StartedAt, tc.ReadyAt = started, ready
		case kitchen.TicketCollected:
			tc.StartedAt, tc.ReadyAt, tc.ServedAt = started, ready, served
		}
		return tc
	}
	states := []struct {
		name    string
		status  kitchen.TicketStatus
		changed bool // still to go, so the board is told it moved
	}{
		{"just sent", kitchen.TicketFired, true},
		{"a cook has it", kitchen.TicketInProgress, true},
		{"on the pass", kitchen.TicketReady, true},
		{"served", kitchen.TicketCollected, false},
	}
	for _, st := range states {
		t.Run(st.name, func(t *testing.T) {
			s := mustProject(t, with(base, ticket(st.status, 4, 5))...) // seq 6
			if len(s.Tickets) != 1 {
				t.Fatalf("%d tickets, want 1", len(s.Tickets))
			}
			tk := s.Tickets[0]
			want := ticket(st.status, 4, 5)
			if tk.Seq != 6 || tk.Station != "bar" || !slices.Equal(tk.LineIDs, []int64{4, 5}) || tk.Status != st.status || tk.SentBy != 12 {
				t.Errorf("ticket = %+v", tk)
			}
			if !tk.At.Equal(sent) || !tk.StartedAt.Equal(want.StartedAt) || !tk.ReadyAt.Equal(want.ReadyAt) || !tk.ServedAt.Equal(want.ServedAt) {
				t.Errorf("times = sent %v started %v ready %v served %v", tk.At, tk.StartedAt, tk.ReadyAt, tk.ServedAt)
			}
			if got := tk.ChangedSeq == 6; got != st.changed {
				t.Errorf("changed by %d, want changed = %v", tk.ChangedSeq, st.changed)
			}
			for _, l := range s.Lines[1:] {
				if !l.Sent {
					t.Errorf("line %d is on a ticket and not marked sent", l.ID)
				}
			}
			if s.Lines[0].Sent {
				t.Error("the bill's own unsent line was marked sent")
			}
		})
	}

	two := ticket(kitchen.TicketFired, 4)
	noStation, noLines, noSent, badStatus, noSeq := two, two, two, two, two
	noStation.Station = ""
	noLines.LineIDs = nil
	noSent.SentAt = time.Time{}
	badStatus.Status = "cooked"
	noSeq.FromSeq = 0
	queued := ticket(kitchen.TicketQueued, 4)
	readyNoTime := ticket(kitchen.TicketReady, 4)
	readyNoTime.ReadyAt = time.Time{}
	servedNoTime := ticket(kitchen.TicketCollected, 4)
	servedNoTime.ServedAt = time.Time{}
	// Times a ticket in that state never has: a later event would read them.
	servedNeverReady := ticket(kitchen.TicketCollected, 4)
	servedNeverReady.ReadyAt = time.Time{}
	firedButStarted, firedButReady := two, two
	firedButStarted.StartedAt = started
	firedButReady.ReadyAt = ready
	cookingNeverStarted := ticket(kitchen.TicketInProgress, 4)
	cookingNeverStarted.StartedAt = time.Time{}
	cookingButReady := ticket(kitchen.TicketInProgress, 4)
	cookingButReady.ReadyAt = ready
	readyButServed := ticket(kitchen.TicketReady, 4)
	readyButServed.ServedAt = served
	kitchens := two
	kitchens.Station = "kitchen"
	other := two
	other.FromOrder = "ord_OTHER001"
	refusals := []struct {
		name    string
		events  []Payload
		wantErr error
	}{
		{"no station", with(base, noStation), ErrInvalidPayload},
		{"no dishes", with(base, noLines), ErrInvalidPayload},
		{"never sent", with(base, noSent), ErrInvalidPayload},
		{"a state the kitchen has none of", with(base, badStatus), ErrInvalidPayload},
		{"waiting for its course: the order's fold makes none such", with(base, queued), ErrInvalidPayload},
		{"on the pass with no time it got there", with(base, readyNoTime), ErrInvalidPayload},
		{"served with no time it went", with(base, servedNoTime), ErrInvalidPayload},
		{"served with no time it reached the pass", with(base, servedNeverReady), ErrInvalidPayload},
		{"just sent, yet started", with(base, firedButStarted), ErrInvalidPayload},
		{"just sent, yet on the pass", with(base, firedButReady), ErrInvalidPayload},
		{"a cook has it, yet never started", with(base, cookingNeverStarted), ErrInvalidPayload},
		{"a cook has it, yet on the pass", with(base, cookingButReady), ErrInvalidPayload},
		{"on the pass, yet served", with(base, readyButServed), ErrInvalidPayload},
		{"from no ticket", with(base, noSeq), ErrInvalidPayload},
		{"a dish the bill has none of", with(base, ticket(kitchen.TicketFired, 9)), ErrLineNotFound},
		{"the bill's own dish", with(base, ticket(kitchen.TicketFired, 2)), ErrInvalidPayload},
		{"a dish of another station", with(base, kitchens), ErrInvalidPayload},
		{"a dish from another order than the ticket's", with(base, other), ErrNotTakenIn},
		{"the same dish twice on it", with(base, ticket(kitchen.TicketFired, 4, 4)), ErrInvalidPayload},
		{"a dish already on a ticket", with(base, ticket(kitchen.TicketFired, 4), ticket(kitchen.TicketFired, 4)), ErrInvalidPayload},
		{"a carried dish voided since", with(base, void(4), ticket(kitchen.TicketFired, 4)), ErrLineNotActive},
		{"from an order never taken in", []Payload{atTable(4), coffee(1), ticket(kitchen.TicketFired, 2)}, ErrNotTakenIn},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Project(stream(tt.events...), untaxed); !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

// What a carried ticket's state allows that is easy to refuse by mistake: one
// bumped straight off the display was never started; a comped dish is still
// made, so it is on a ticket; and a served ticket put back on the pass is
// listed there by the time it first got there.
func TestCarriedTicketsAsTheKitchenLeavesThem(t *testing.T) {
	sent := testAt.Add(-10 * time.Minute)
	ready, served := sent.Add(6*time.Minute), sent.Add(8*time.Minute)
	comp := &CarriedComp{ReasonCode: "birthday", AuthorisedBy: 3}
	base := []Payload{atTable(4), takesIn,
		LineCarried{LineAdded: coffee(1), FromOrder: orderThatGoes, FromLine: 2, Comp: comp, DoneAt: sent.Add(time.Minute)}, // 3
	}
	neverStarted := TicketCarried{Station: "bar", LineIDs: []int64{3}, FromOrder: orderThatGoes, FromSeq: 4, SentAt: sent, Status: kitchen.TicketReady, ReadyAt: ready}
	s := mustProject(t, with(base, neverStarted)...)
	if tk := s.Tickets[0]; tk.Status != kitchen.TicketReady || !tk.StartedAt.IsZero() || !tk.ReadyAt.Equal(ready) {
		t.Errorf("bumped straight off the display: %+v", tk)
	}
	if l := s.Lines[0]; l.Status != LineStatusComped || !l.Sent || !l.Done {
		t.Errorf("the comped dish on its ticket: %+v", l)
	}

	// Recalled from the pass to be made again: its dish is no longer done.
	remade := mustProject(t, with(base, neverStarted, TicketRecalled{TicketSeq: 4, Station: "bar", Remake: true})...)
	if tk := remade.Tickets[0]; tk.Status != kitchen.TicketFired || !tk.ReadyAt.IsZero() {
		t.Errorf("recalled to remake: %+v", tk)
	}
	if remade.Lines[0].Done {
		t.Error("a carried dish recalled to be made again is still marked made")
	}

	// Served where it came from, then put back on the pass on this bill.
	wasServed := neverStarted
	wasServed.Status, wasServed.ServedAt = kitchen.TicketCollected, served
	back := mustProject(t, with(base, wasServed, TicketServed{TicketSeq: 4, Station: "bar", Served: false})...)
	if tk := back.Tickets[0]; tk.Status != kitchen.TicketReady || !tk.ReadyAt.Equal(ready) || !tk.ServedAt.IsZero() {
		t.Errorf("a Served undone: %+v, want it on the pass since %v", tk, ready)
	}
}

// A carried ticket is worked as any ticket: started, put on the pass, served,
// and told of a void of one of its dishes.
func TestACarriedTicketIsTheKitchensAsAnyOther(t *testing.T) {
	sent := testAt.Add(-10 * time.Minute)
	s := mustProject(t,
		atTable(4), coffee(1), takesIn,
		carried(2, coffee(1)),                 // 4
		carried(3, item("Cortado", 1, 20000)), // 5
		TicketCarried{Station: "bar", LineIDs: []int64{4, 5}, FromOrder: orderThatGoes, FromSeq: 4, SentAt: sent, SentBy: 12, Status: kitchen.TicketFired}, // 6
		TicketStarted{TicketSeq: 6, Station: "bar"},
		TicketLineDone{TicketSeq: 6, Station: "bar", LineID: 4, Done: true},
		void(5), // 9: one of its dishes off the bill
		TicketBumped{TicketSeq: 6, Station: "bar"},
		TicketServed{TicketSeq: 6, Station: "bar", Served: true},
	)
	tk := s.Tickets[0]
	if tk.Status != kitchen.TicketCollected || tk.ServedAt.IsZero() || !tk.At.Equal(sent) {
		t.Errorf("ticket = %+v", tk)
	}
	if tk.ChangedSeq != 9 {
		t.Errorf("changed by %d, want 9, the void of its cortado", tk.ChangedSeq)
	}
	if !s.Lines[1].Done {
		t.Error("the carried flat white was not marked made")
	}
	// The bill's own Send then sends only what was never sent.
	if round := s.TicketRound(tk); round != 1 {
		t.Errorf("round = %d, want 1: the bar's first ticket on this bill", round)
	}
}

// The property the join stands on: a dish carried onto a bill prices exactly
// as that dish rung up on it. So the joined bill is one bill, taxed and
// rounded once, and never a paisa from what the same dishes on one order
// come to.
func TestAJoinedBillIsTheSameDishesRungUpOnOneBill(t *testing.T) {
	oat := LineAdded{ItemID: 5, Name: "Flat white", Qty: 2, UnitPrice: inr(21000), Course: 1, Station: "bar", TaxRate: 5000, HSN: "996331",
		Modifiers: []Modifier{{ModifierID: 4, Name: "Oat", Price: inr(5000)}}}
	odd := dish("Thali", 3, 3333)  // 99.99: tax that rounds
	odder := dish("Vada", 1, 1111) // 11.11
	exempt := dish("Water", 2, 2000)
	exempt.TaxExempt = true
	theirs := []LineAdded{oat, odd, exempt}
	ours := []Payload{dish("Dosa", 2, 12050), odder}

	regimes := []struct {
		name  string
		taxes Taxes
	}{
		{"untaxed", untaxed},
		{"GST added on top", gstCafe(tax.Exclusive)},
		{"GST in the price", gstCafe(tax.Inclusive)},
	}
	discounts := []struct {
		name string
		off  []Payload
	}{
		{"no discount", nil},
		{"ten percent off the bill, given before the join", []Payload{pct(ScopeOrder, 0, 1000)}},
	}
	for _, r := range regimes {
		for _, d := range discounts {
			t.Run(r.name+", "+d.name, func(t *testing.T) {
				head := with(with([]Payload{atTable(4)}, ours...), d.off...)

				direct := slices.Clone(head)
				for _, l := range theirs {
					direct = append(direct, l)
				}
				joined := with(head, takesIn)
				for i, l := range theirs {
					joined = append(joined, carried(int64(i+2), l))
				}
				want, err := Project(stream(direct...), r.taxes)
				if err != nil {
					t.Fatal(err)
				}
				got, err := Project(stream(joined...), r.taxes)
				if err != nil {
					t.Fatal(err)
				}
				if got.Totals != want.Totals {
					t.Errorf("the joined bill:\n got %+v\nwant %+v", got.Totals, want.Totals)
				}
				checkDues(t, got)
				// And against the two bills apart: never further than a paisa
				// for each part of the tax (GST within a State is two, CGST
				// and SGST, each rounded on its own), which is what taxing
				// and rounding once, and not twice, makes; with no discount
				// reaching the other party's dishes.
				if d.off != nil {
					return
				}
				mine, err := Project(stream(with([]Payload{atTable(4)}, ours...)...), r.taxes)
				if err != nil {
					t.Fatal(err)
				}
				apart := []Payload{atTable(7)}
				for _, l := range theirs {
					apart = append(apart, l)
				}
				other, err := Project(stream(apart...), r.taxes)
				if err != nil {
					t.Fatal(err)
				}
				diff := got.Totals.Total.Minor - mine.Totals.Total.Minor - other.Totals.Total.Minor
				if diff < -2 || diff > 2 {
					t.Errorf("one bill comes to %d, the two apart to %d and %d: %d paise between them", got.Totals.Total.Minor, mine.Totals.Total.Minor, other.Totals.Total.Minor, diff)
				}
				if got.Totals.Gross.Minor != mine.Totals.Gross.Minor+other.Totals.Gross.Minor {
					t.Errorf("gross %d, want the two apart, %d and %d", got.Totals.Gross.Minor, mine.Totals.Gross.Minor, other.Totals.Gross.Minor)
				}
			})
		}
	}
}

// One bill is not always the two bills added up, and the join does not
// pretend it is. 10.00 and 10.20 at 5% GST on top: apart, each half of the
// tax rounds up on each bill (10.50 and 10.72, 21.22 together); as one bill
// of 20.20 the halves round once (21.20). Two paise, a paisa for each part
// of the tax, and the one bill is the one that is right for one party.
func TestOneBillIsTaxedOnceAndCanDifferFromTwo(t *testing.T) {
	cafe := gstCafe(tax.Exclusive)
	ours, theirs := dish("Chai", 1, 1000), dish("Vada", 1, 1020)
	mine := projectTaxed(t, cafe, atTable(4), ours)
	other := projectTaxed(t, cafe, atTable(7), theirs)
	joined := projectTaxed(t, cafe, atTable(4), ours, takesIn, carried(2, theirs))
	direct := projectTaxed(t, cafe, atTable(4), ours, theirs)

	if mine.Totals.Total.Minor != 1050 || other.Totals.Total.Minor != 1072 {
		t.Fatalf("apart: %d and %d, want 10.50 and 10.72", mine.Totals.Total.Minor, other.Totals.Total.Minor)
	}
	if joined.Totals.Total.Minor != 2120 {
		t.Errorf("joined: %d, want 21.20: 20.20 and 5%% on it, each half of the tax rounded once", joined.Totals.Total.Minor)
	}
	if joined.Totals != direct.Totals {
		t.Errorf("the joined bill:\n got %+v\nwant the same dishes rung up on one bill, %+v", joined.Totals, direct.Totals)
	}
	if diff := mine.Totals.Total.Minor + other.Totals.Total.Minor - joined.Totals.Total.Minor; diff != 2 {
		t.Errorf("the two apart come to %d paise more than the one bill, want 2", diff)
	}
}

// Both orders fold the same from a snapshot taken anywhere along the way.
func TestAJoinFoldsTheSameFromAnySnapshot(t *testing.T) {
	sent := testAt.Add(-10 * time.Minute)
	streams := map[string][]Event{
		"the order that goes": stream(atTable(7), coffee(1), coffee(1), TicketSent{Station: "bar", LineIDs: []int64{2}},
			pct(ScopeLine, 3, 1000), DiscountRemoved{Seq: 5, Reason: "entered_in_error", AuthorisedBy: 3}, void(3), joinsBill),
		"the bill that stays": stream(atTable(4), coffee(1), takesIn, carried(2, coffee(1)),
			LineCarried{LineAdded: item("Brownie", 1, 18000), FromOrder: orderThatGoes, FromLine: 3, Comp: &CarriedComp{ReasonCode: "birthday", AuthorisedBy: 3}},
			TicketCarried{Station: "bar", LineIDs: []int64{4, 5}, FromOrder: orderThatGoes, FromSeq: 4, SentAt: sent, Status: kitchen.TicketInProgress, StartedAt: sent.Add(time.Minute)},
			TablesJoined{Tables: []int64{7}}, CoversChanged{From: 2, To: 4}, TicketBumped{TicketSeq: 6, Station: "bar"},
			pay(PaymentCash, 44000), invoiceNo("NF/26-27/000001"), closed),
	}
	for name, events := range streams {
		t.Run(name, func(t *testing.T) {
			whole, err := Project(events, untaxed)
			if err != nil {
				t.Fatal(err)
			}
			for k := 1; k < len(events); k++ {
				head, err := Project(events[:k], untaxed)
				if err != nil {
					t.Fatalf("to seq %d: %v", k, err)
				}
				// The same fold made again, sharing nothing with head: what
				// head must still equal once it has been resumed from.
				untouched, err := Project(events[:k], untaxed)
				if err != nil {
					t.Fatal(err)
				}
				got, err := Resume(head, events[k:], untaxed)
				if err != nil {
					t.Fatalf("from seq %d: %v", k, err)
				}
				if !reflect.DeepEqual(got, whole) {
					t.Errorf("resumed from seq %d:\n got %+v\nwant %+v", k, got, whole)
				}
				if !reflect.DeepEqual(head, untouched) {
					t.Errorf("resuming from seq %d changed the snapshot it was given:\n now %+v\n was %+v", k, head, untouched)
				}
				// And through the snapshot as it is stored, as JSON.
				raw, err := json.Marshal(head)
				if err != nil {
					t.Fatal(err)
				}
				var stored State
				if err := json.Unmarshal(raw, &stored); err != nil {
					t.Fatal(err)
				}
				fromDisk, err := Resume(stored, events[k:], untaxed)
				if err != nil {
					t.Fatalf("from the stored snapshot at seq %d: %v", k, err)
				}
				if fromDisk.Totals != whole.Totals || fromDisk.Status != whole.Status || len(fromDisk.Lines) != len(whole.Lines) ||
					len(fromDisk.Moved) != len(whole.Moved) || len(fromDisk.TookIn) != len(whole.TookIn) || (fromDisk.JoinedInto == nil) != (whole.JoinedInto == nil) {
					t.Errorf("resumed from the stored snapshot at seq %d:\n got %+v\nwant %+v", k, fromDisk, whole)
				}
			}
		})
	}
}

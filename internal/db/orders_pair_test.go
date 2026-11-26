package db

import (
	"context"
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/order"
)

// Two orders appended in one transaction (Phase 20 Task 37d, ADR-648): what
// a join of two parties is written with. Both streams and every index over
// them move, or none of it does.

func openAt(t *testing.T, d *DB, publicID string, table int64) int64 {
	t.Helper()
	id, _, err := d.OpenOrder(context.Background(), NewOrder{
		PublicID: publicID, VenueID: 1,
		Opened: ev(order.OrderOpened{Channel: order.ChannelCounter, Currency: "INR", TableID: table, Covers: 2, OpenedBy: 1}),
	}, untaxed)
	if err != nil {
		t.Fatalf("OpenOrder at table %d: %v", table, err)
	}
	return id
}

// twoParties is a bill at table 4 with a dish in the kitchen, and an order
// at table 7 with one dish on the pass and one voided, alone on its ticket.
func twoParties(t *testing.T, d *DB) (billID, goesID int64) {
	t.Helper()
	seedTradingVenue(t, d)
	billID = openAt(t, d, "ord_STAYS001", 4)
	mustAppend(t, d, billID, untaxed, emit(dish(1), order.TicketSent{Station: "kitchen", LineIDs: []int64{2}}))
	goesID = openAt(t, d, "ord_GOES0001", 7)
	mustAppend(t, d, goesID, untaxed, emit(
		dish(2), dish(3), // 2, 3
		order.TicketSent{Station: "kitchen", LineIDs: []int64{2}}, // 4
		order.TicketSent{Station: "kitchen", LineIDs: []int64{3}}, // 5
		order.TicketBumped{TicketSeq: 4, Station: "kitchen"},
		order.LineVoided{LineID: 3, ReasonCode: "guest_changed_mind", AuthorisedBy: 1},
	))
	return billID, goesID
}

// joinPair is the join as the service decides it: the order that goes is
// the first of the pair, the bill the second.
func joinPair(_ context.Context, goes, bill *OrderTx) ([]order.Event, []order.Event, error) {
	j := order.Join(bill.State, goes.State, order.JoinRef{Order: bill.PublicID}, order.JoinRef{Order: goes.PublicID})
	on := make([]order.Event, len(j.OnBill))
	for i, p := range j.OnBill {
		on[i] = ev(p)
	}
	return []order.Event{ev(j.OnGoes)}, on, nil
}

type ticketRow struct {
	order, seq int64
	status     string
}

func ticketRows(t *testing.T, d *DB) []ticketRow {
	t.Helper()
	rows, err := d.read.QueryContext(context.Background(), `SELECT order_id, ticket_seq, status FROM station_tickets ORDER BY order_id, ticket_seq`)
	if err != nil {
		t.Fatalf("reading station_tickets: %v", err)
	}
	defer rows.Close()
	var out []ticketRow
	for rows.Next() {
		var r ticketRow
		if err := rows.Scan(&r.order, &r.seq, &r.status); err != nil {
			t.Fatalf("scanning station_tickets: %v", err)
		}
		out = append(out, r)
	}
	return out
}

// tablesOf is the tables an order holds in order_tables, and how many of
// those rows are still open.
func tablesOf(t *testing.T, d *DB, orderID int64) (tables []int64, open int) {
	t.Helper()
	rows, err := d.read.QueryContext(context.Background(), `SELECT table_id, closed_at IS NULL FROM order_tables WHERE order_id = ? ORDER BY table_id`, orderID)
	if err != nil {
		t.Fatalf("reading order_tables: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id     int64
			isOpen bool
		)
		if err := rows.Scan(&id, &isOpen); err != nil {
			t.Fatalf("scanning order_tables: %v", err)
		}
		tables = append(tables, id)
		if isOpen {
			open++
		}
	}
	return tables, open
}

func eventCount(t *testing.T, d *DB, orderID int64) int {
	t.Helper()
	events, err := d.OrderEvents(context.Background(), orderID, 0)
	if err != nil {
		t.Fatalf("OrderEvents: %v", err)
	}
	return len(events)
}

func TestAPairIsAppendedTogether(t *testing.T) {
	d := migratedDB(t)
	ctx := context.Background()
	billID, goesID := twoParties(t, d)

	went, stays, err := d.AppendPair(ctx, goesID, billID, untaxed, joinPair)
	if err != nil {
		t.Fatalf("AppendPair: %v", err)
	}
	checkLoads(t, d, goesID, untaxed, went.State)
	checkLoads(t, d, billID, untaxed, stays.State)

	if len(went.Events) != 1 || went.Events[0].Seq != 8 || went.State.JoinedInto == nil || went.State.Status != order.StatusClosed {
		t.Errorf("the order that goes: events %+v, state %s", went.Events, went.State.Status)
	}
	// took_in, one line, one ticket, the table, the guests, after its 3.
	if len(stays.Events) != 5 || stays.Events[0].Seq != 4 || stays.State.LastSeq != 8 {
		t.Errorf("the bill: %d events from seq %d to %d, want 5 from 4 to 8", len(stays.Events), stays.Events[0].Seq, stays.State.LastSeq)
	}

	// The orders rows moved with their streams.
	for id, want := range map[int64]order.State{goesID: went.State, billID: stays.State} {
		row, err := d.Queries().OrderByID(ctx, id)
		if err != nil {
			t.Fatalf("OrderByID: %v", err)
		}
		if row.LastSeq != want.LastSeq || row.Status != string(want.Status) || row.ClosedAt.Valid != !want.ClosedAt.IsZero() {
			t.Errorf("order %d's row: seq %d, %s, closed %v; its state: seq %d, %s", id, row.LastSeq, row.Status, row.ClosedAt.Valid, want.LastSeq, want.Status)
		}
	}

	// The tables: 7 is the bill's now, and the order that went sits nowhere
	// open. A round from a phone at table 7 lands on the bill.
	if tables, open := tablesOf(t, d, billID); len(tables) != 2 || tables[0] != 4 || tables[1] != 7 || open != 2 {
		t.Errorf("the bill's tables: %v, %d open; want 4 and 7, both open", tables, open)
	}
	if tables, open := tablesOf(t, d, goesID); len(tables) != 1 || tables[0] != 7 || open != 0 {
		t.Errorf("the tables of the order that went: %v, %d open; want 7, closed", tables, open)
	}
	if at, err := d.Queries().UnclosedOrderAtTable(ctx, gen.UnclosedOrderAtTableParams{TableID: 7, VenueID: 1}); err != nil || at != billID {
		t.Errorf("the order open at table 7 is %d (%v), want the bill, %d", at, err, billID)
	}

	// The kitchen's index: the bill's own ticket; the carried one, under the
	// bill, on the pass as it was; and the ticket with nothing left to make,
	// still the order's it was sent on. The row of the ticket that left is
	// gone: it would be a second ticket on the pass.
	carried := stays.State.Tickets[1].Seq
	want := []ticketRow{
		{billID, 3, string(kitchen.TicketFired)},
		{billID, carried, string(kitchen.TicketReady)},
		{goesID, 5, string(kitchen.TicketFired)},
	}
	got := ticketRows(t, d)
	if len(got) != len(want) {
		t.Fatalf("station_tickets: %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("station_tickets[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

// TestAPairIsAppendedWholeOrNotAtAll: wherever a join stops, neither order
// has moved: not its events, its row, its tables or its tickets.
func TestAPairIsAppendedWholeOrNotAtAll(t *testing.T) {
	boom := errors.New("the power went")
	refusing := func(first, second []order.Payload) DecidePair {
		return func(context.Context, *OrderTx, *OrderTx) ([]order.Event, []order.Event, error) {
			a, _ := emit(first...)(context.Background(), nil)
			b, _ := emit(second...)(context.Background(), nil)
			return a, b, nil
		}
	}
	note := order.NoteAdded{Scope: order.ScopeOrder, Text: "hello"}
	noSuchLine := order.LineVoided{LineID: 99, ReasonCode: "x", AuthorisedBy: 1}

	tests := []struct {
		name   string
		decide DecidePair
		want   error
		second *bool // which order a PairError names; nil for none
	}{
		{"the command refuses", func(context.Context, *OrderTx, *OrderTx) ([]order.Event, []order.Event, error) {
			return nil, nil, boom
		}, boom, nil},
		{"it fails between the two appends", func(ctx context.Context, goes, bill *OrderTx) ([]order.Event, []order.Event, error) {
			goes.OnAppended(func(context.Context, *gen.Queries, order.State, []order.Event) error { return boom })
			return joinPair(ctx, goes, bill)
		}, boom, ptr(false)},
		{"it fails after both", func(ctx context.Context, goes, bill *OrderTx) ([]order.Event, []order.Event, error) {
			bill.OnAppended(func(context.Context, *gen.Queries, order.State, []order.Event) error { return boom })
			return joinPair(ctx, goes, bill)
		}, boom, ptr(true)},
		{"the first order's events do not fold", refusing([]order.Payload{noSuchLine}, []order.Payload{note}), order.ErrLineNotFound, ptr(false)},
		{"the second order's events do not fold", refusing([]order.Payload{note}, []order.Payload{noSuchLine}), order.ErrLineNotFound, ptr(true)},
		{"the bill takes in an order that never left", func(ctx context.Context, goes, bill *OrderTx) ([]order.Event, []order.Event, error) {
			_, on, err := joinPair(ctx, goes, bill)
			return []order.Event{ev(note)}, append(on, ev(noSuchLine)), err
		}, order.ErrLineNotFound, ptr(true)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := migratedDB(t)
			ctx := context.Background()
			billID, goesID := twoParties(t, d)
			tickets := ticketRows(t, d)
			billEvents, goesEvents := eventCount(t, d, billID), eventCount(t, d, goesID)

			_, _, err := d.AppendPair(ctx, goesID, billID, untaxed, tt.decide)
			if !errors.Is(err, tt.want) {
				t.Fatalf("AppendPair = %v, want %v", err, tt.want)
			}
			var pe *PairError
			switch named := errors.As(err, &pe); {
			case tt.second == nil && named:
				t.Errorf("the command's own refusal is blamed on an order: %v", err)
			case tt.second != nil && (!named || pe.Second != *tt.second):
				t.Errorf("the refusal names %+v, want the second order: %v", pe, *tt.second)
			}

			if got := eventCount(t, d, billID); got != billEvents {
				t.Errorf("the bill has %d events, had %d", got, billEvents)
			}
			if got := eventCount(t, d, goesID); got != goesEvents {
				t.Errorf("the order that was to go has %d events, had %d", got, goesEvents)
			}
			if tables, open := tablesOf(t, d, billID); len(tables) != 1 || open != 1 {
				t.Errorf("the bill's tables: %v, %d open", tables, open)
			}
			if tables, open := tablesOf(t, d, goesID); len(tables) != 1 || open != 1 {
				t.Errorf("the other order's tables: %v, %d open", tables, open)
			}
			after := ticketRows(t, d)
			if len(after) != len(tickets) {
				t.Fatalf("station_tickets: %+v, was %+v", after, tickets)
			}
			for i := range tickets {
				if after[i] != tickets[i] {
					t.Errorf("station_tickets[%d] = %+v, was %+v", i, after[i], tickets[i])
				}
			}
			// And both still take a command of their own.
			mustAppend(t, d, billID, untaxed, emit(note))
			mustAppend(t, d, goesID, untaxed, emit(note))
		})
	}
}

func ptr[T any](v T) *T { return &v }

// TestAPairsSeqConflictIsRetriedWhole: another writer lands on either order
// between the read and the write, and the whole join is read and decided
// again, once.
func TestAPairsSeqConflictIsRetriedWhole(t *testing.T) {
	for _, onBill := range []bool{false, true} {
		name := map[bool]string{false: "on the order that goes", true: "on the bill"}[onBill]
		t.Run(name, func(t *testing.T) {
			d := migratedDB(t)
			ctx := context.Background()
			billID, goesID := twoParties(t, d)

			calls := 0
			went, stays, err := d.AppendPair(ctx, goesID, billID, untaxed, func(ctx context.Context, goes, bill *OrderTx) ([]order.Event, []order.Event, error) {
				calls++
				if calls == 1 {
					hit := goes
					if onBill {
						hit = bill
					}
					// Behind the store's back, as a second process would.
					err := hit.Queries().AppendOrderEvent(ctx, gen.AppendOrderEventParams{
						OrderID: hit.OrderID, Seq: hit.State.LastSeq + 1, Type: string(order.TypeNoteAdded),
						Payload: `{"scope":"order","text":"from elsewhere"}`, At: at,
					})
					if err != nil {
						return nil, nil, err
					}
				}
				return joinPair(ctx, goes, bill)
			})
			if err != nil {
				t.Fatalf("AppendPair: %v", err)
			}
			if calls != 2 {
				t.Errorf("decided %d times, want a second after the conflict", calls)
			}
			if got := eventCount(t, d, goesID); got != 8 {
				t.Errorf("the order that went has %d events, want its 7 and the join", got)
			}
			if got := eventCount(t, d, billID); got != 8 {
				t.Errorf("the bill has %d events, want its 3 and the join's 5", got)
			}
			checkLoads(t, d, goesID, untaxed, went.State)
			checkLoads(t, d, billID, untaxed, stays.State)
		})
	}
}

func TestAPairMustBeTwoOrdersThatExist(t *testing.T) {
	d := migratedDB(t)
	ctx := context.Background()
	billID, goesID := twoParties(t, d)
	never := func(context.Context, *OrderTx, *OrderTx) ([]order.Event, []order.Event, error) {
		t.Error("the command was asked to decide")
		return nil, nil, nil
	}

	if _, _, err := d.AppendPair(ctx, billID, billID, untaxed, never); !errors.Is(err, ErrSameOrder) {
		t.Errorf("one order as both: %v, want ErrSameOrder", err)
	}
	var pe *PairError
	if _, _, err := d.AppendPair(ctx, 999, billID, untaxed, never); !errors.Is(err, ErrOrderNotFound) || !errors.As(err, &pe) || pe.Second {
		t.Errorf("a first order that does not exist: %v", err)
	}
	if _, _, err := d.AppendPair(ctx, goesID, 999, untaxed, never); !errors.Is(err, ErrOrderNotFound) || !errors.As(err, &pe) || !pe.Second {
		t.Errorf("a second order that does not exist: %v", err)
	}
}

// TestAPairWithNothingForOneOrderLeavesItAlone: a command may have something
// to say to only one of the two.
func TestAPairWithNothingForOneOrderLeavesItAlone(t *testing.T) {
	d := migratedDB(t)
	ctx := context.Background()
	billID, goesID := twoParties(t, d)

	first, second, err := d.AppendPair(ctx, goesID, billID, untaxed, func(context.Context, *OrderTx, *OrderTx) ([]order.Event, []order.Event, error) {
		return nil, []order.Event{ev(order.NoteAdded{Scope: order.ScopeOrder, Text: "only the bill"})}, nil
	})
	if err != nil {
		t.Fatalf("AppendPair: %v", err)
	}
	if len(first.Events) != 0 || first.State.LastSeq != 7 || len(second.Events) != 1 || second.State.LastSeq != 4 {
		t.Errorf("first: %d events at seq %d; second: %d at seq %d", len(first.Events), first.State.LastSeq, len(second.Events), second.State.LastSeq)
	}
	if got := eventCount(t, d, goesID); got != 7 {
		t.Errorf("the order with nothing said to it has %d events, had 7", got)
	}
}

// TestAPairAcrossASnapshot: both orders cross a snapshot boundary with the
// join itself, so each snapshot is of a joined state (what left, what was
// taken in), and each is then read back with events after it: the snapshot
// and the replay must agree, field for field.
func TestAPairAcrossASnapshot(t *testing.T) {
	d := migratedDB(t)
	ctx := context.Background()
	billID, goesID := twoParties(t, d)
	note := order.NoteAdded{Scope: order.ScopeOrder, Text: "another round"}
	// The bill to seq 48 and the other order to 49: the join takes each
	// over 50.
	for i := 3; i < SnapshotEvery-2; i++ {
		mustAppend(t, d, billID, untaxed, emit(note))
	}
	for i := 7; i < SnapshotEvery-1; i++ {
		mustAppend(t, d, goesID, untaxed, emit(note))
	}

	went, stays, err := d.AppendPair(ctx, goesID, billID, untaxed, joinPair)
	if err != nil {
		t.Fatalf("AppendPair: %v", err)
	}
	if went.State.LastSeq != SnapshotEvery || stays.State.LastSeq <= SnapshotEvery {
		t.Fatalf("the join left the orders at seq %d and %d, want both across %d", went.State.LastSeq, stays.State.LastSeq, SnapshotEvery)
	}
	for _, id := range []int64{goesID, billID} {
		if snap, err := d.Queries().OrderSnapshot(ctx, id); err != nil || snap.Seq < SnapshotEvery {
			t.Fatalf("order %d has no snapshot of the join: seq %d, %v", id, snap.Seq, err)
		}
	}
	checkLoads(t, d, goesID, untaxed, went.State)
	checkLoads(t, d, billID, untaxed, stays.State)

	// Each goes on from its snapshot: the cook clears the ticket the order
	// that went still holds, which is all a joined order takes, and a dish
	// is rung up on the bill.
	after := mustAppend(t, d, goesID, untaxed, emit(order.TicketBumped{TicketSeq: 5, Station: "kitchen"}))
	if after.JoinedInto == nil || len(after.Moved) != 1 {
		t.Errorf("read from its snapshot, the order that went has joined %v and %d moved", after.JoinedInto, len(after.Moved))
	}
	checkLoads(t, d, goesID, untaxed, after)
	more := mustAppend(t, d, billID, untaxed, emit(dish(9)))
	if len(more.TookIn) != 1 || len(more.Lines) != 3 {
		t.Errorf("read from its snapshot, the bill took in %d and has %d lines", len(more.TookIn), len(more.Lines))
	}
	checkLoads(t, d, billID, untaxed, more)
}

// TestTheStreamTellsTheBoardsOfAJoin: the order that goes names no station
// as it ends, so the stream carries the stations it had tickets at, for
// their boards to drop them at once; and a ticket that came with it is one
// the bill has at its station, which a later note on the bill reaches.
func TestTheStreamTellsTheBoardsOfAJoin(t *testing.T) {
	d := migratedDB(t)
	ctx := context.Background()
	seedTradingVenue(t, d)
	billID := openAt(t, d, "ord_STAYS001", 4) // nothing sent of its own
	goesID := openAt(t, d, "ord_GOES0001", 7)
	bar := dish(2)
	bar.Station = "bar"
	mustAppend(t, d, goesID, untaxed, emit(
		dish(1), bar, // 2, 3
		order.TicketSent{Station: "kitchen", LineIDs: []int64{2}},
		order.TicketSent{Station: "bar", LineIDs: []int64{3}},
	))
	if _, _, err := d.AppendPair(ctx, goesID, billID, untaxed, joinPair); err != nil {
		t.Fatalf("AppendPair: %v", err)
	}
	mustAppend(t, d, billID, untaxed, emit(order.NoteAdded{Scope: order.ScopeOrder, Text: "a candle"}))

	all, err := d.VenueEventsAfter(ctx, 1, 0, 0)
	if err != nil {
		t.Fatalf("VenueEventsAfter: %v", err)
	}
	var left, noted []string
	for _, e := range all {
		switch p := e.Event.Payload.(type) {
		case order.OrderJoinedInto:
			left = e.Stations
		case order.NoteAdded:
			if p.Text == "a candle" {
				noted = e.Stations
			}
		case order.TicketCarried, order.LineCarried, order.OrderTookIn:
			if len(e.Stations) != 0 {
				t.Errorf("%s names stations %v of its own accord", e.Event.Type, e.Stations)
			}
		}
	}
	want := []string{"bar", "kitchen"}
	if len(left) != 2 || left[0] != want[0] || left[1] != want[1] {
		t.Errorf("the order that went tells %v, want the boards it left, %v", left, want)
	}
	if len(noted) != 2 || noted[0] != want[0] || noted[1] != want[1] {
		t.Errorf("a note on the bill reaches %v, want the stations of the tickets that came, %v", noted, want)
	}
}

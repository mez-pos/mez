package order

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
)

// TestTheExposDoneToday: the orders the expo served today, the one served
// last first, each with its tickets served today and those still on the
// board (ADR-593). On the pass is not done; served is, at once, with what is
// still made; an order served in two goes is one order, moved to the top by
// its second; a Served undone is not done, and served again is on top; a
// dish voided once served was made by nobody; the drawer holds its cap and
// says there are more; tomorrow it is yesterday's, but for a ticket on the
// pass before the day began and served after it; and only an expo has one.
func TestTheExposDoneToday(t *testing.T) {
	s, d, _ := newService(t)
	ctx := context.Background()
	m := cashier("")
	kds := Meta{VenueID: 1, DeviceID: 9}
	err := d.WriteTx(ctx, func(q *gen.Queries) error {
		for _, st := range []gen.CreateStationParams{
			{VenueID: 1, Code: "pass", Name: "Pass", WarnMinutes: 5, LateMinutes: 12, Kind: "expo", CreatedAt: now, UpdatedAt: now},
			{VenueID: 1, Code: "kitchen", Name: "Kitchen", WarnMinutes: 8, LateMinutes: 15, Kind: "prep", CreatedAt: now, UpdatedAt: now},
		} {
			if _, err := q.CreateStation(ctx, st); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	at := func(after time.Duration) *Service {
		t.Helper()
		svc, err := New(Options{DB: d, Clock: laterClock{now.Add(after)}})
		if err != nil {
			t.Fatal(err)
		}
		return svc
	}
	// What the drawer holds: each order, by id, with the stations of its tickets in the drawer's order, a
	// ticket still on the board marked so ("kitchen:board").
	type row struct {
		order    int64
		stations []string
	}
	rows := func(got ExpoDone) []row {
		t.Helper()
		out := make([]row, 0, len(got.Orders))
		for _, o := range got.Orders {
			r := row{order: o.OrderID}
			for _, bt := range o.Tickets {
				if bt.OrderID != o.OrderID || bt.PublicID != o.PublicID || o.PublicID == "" {
					t.Errorf("a ticket in the drawer: %+v of %d %q", bt.Ticket, o.OrderID, o.PublicID)
				}
				station := bt.Ticket.Station
				if bt.Ticket.ServedAt.IsZero() {
					station += ":board"
				}
				r.stations = append(r.stations, station)
			}
			out = append(out, r)
		}
		return out
	}
	done := func(svc *Service) []row {
		t.Helper()
		got, err := svc.ExpoDone(ctx, 1, "pass")
		if err != nil {
			t.Fatal(err)
		}
		if got.Orders == nil || got.More {
			t.Errorf("the drawer: orders %v, more %v", got.Orders, got.More)
		}
		return rows(got)
	}
	want := func(label string, got []row, rows ...row) {
		t.Helper()
		if !slices.EqualFunc(got, rows, func(a, b row) bool { return a.order == b.order && slices.Equal(a.stations, b.stations) }) {
			t.Errorf("%s: the drawer holds %+v, want %+v", label, got, rows)
		}
	}
	sent := func(lines ...AddLine) (int64, map[string]int64) {
		t.Helper()
		id := open(t, s).OrderID
		for _, l := range lines {
			must(t)(s.AddLine(ctx, m, id, l))
		}
		seqs := map[string]int64{}
		for _, tk := range must(t)(s.Send(ctx, m, id)).State.Tickets {
			seqs[tk.Station] = tk.Seq
		}
		return id, seqs
	}
	upAndServed := func(svc *Service, id int64, seq int64) {
		t.Helper()
		must(t)(svc.Bump(ctx, kds, id, BumpTicket{TicketSeq: seq}))
		must(t)(svc.Serve(ctx, kds, id, ServeTickets{TicketSeqs: []int64{seq}}))
	}

	a, aSeq := sent(dosa(1), coffee(1))
	b, bSeq := sent(coffee(2))
	want("nothing served", done(s))

	// A's coffee on the pass is not done; served, A is, and says its dosa is still the board's.
	must(t)(s.Bump(ctx, kds, a, BumpTicket{TicketSeq: aSeq["bar"]}))
	want("on the pass", done(s))
	must(t)(at(time.Minute).Serve(ctx, kds, a, ServeTickets{TicketSeqs: []int64{aSeq["bar"]}}))
	want("A's coffee served", done(s), row{a, []string{"kitchen:board", "bar"}})

	// B served after it is first.
	upAndServed(at(3*time.Minute), b, bSeq["bar"])
	want("B served after A's coffee", done(s), row{b, []string{"bar"}}, row{a, []string{"kitchen:board", "bar"}})

	// A's dosa served last: A is one order, at the top, its tickets in the order sent.
	upAndServed(at(5*time.Minute), a, aSeq["kitchen"])
	want("A's dosa served", done(s), row{a, []string{"kitchen", "bar"}}, row{b, []string{"bar"}})

	// B's Served undone: back on the pass, and not done.
	must(t)(at(6*time.Minute).Unserve(ctx, kds, b, ServeTickets{TicketSeqs: []int64{bSeq["bar"]}}))
	want("B's Served undone", done(s), row{a, []string{"kitchen", "bar"}})

	// C's dosa served, then voided: nothing of it was made, and C is not in the drawer.
	c := open(t, s).OrderID
	added := must(t)(s.AddLine(ctx, m, c, dosa(1))).State.Lines
	cSeq := must(t)(s.Send(ctx, m, c)).State.Tickets[0].Seq
	upAndServed(at(7*time.Minute), c, cSeq)
	want("C served", done(at(8*time.Minute)), row{c, []string{"kitchen"}}, row{a, []string{"kitchen", "bar"}})
	cState := must(t)(s.VoidLine(ctx, m, c, VoidLine{LineID: added[len(added)-1].ID, ReasonCode: "walked_out", AuthorisedBy: 7})).State
	if !cState.NothingToMake(cState.Tickets[0]) {
		t.Fatal("C's one dish voided, and its ticket still has something to make")
	}
	want("C voided", done(s), row{a, []string{"kitchen", "bar"}})

	// E on the pass before F, F served first: the drawer is by when each went to the table, E on top.
	e, eSeq := sent(coffee(1))
	f, fSeq := sent(coffee(1))
	must(t)(at(9*time.Minute).Bump(ctx, kds, e, BumpTicket{TicketSeq: eSeq["bar"]}))
	upAndServed(at(10*time.Minute), f, fSeq["bar"])
	must(t)(at(11*time.Minute).Serve(ctx, kds, e, ServeTickets{TicketSeqs: []int64{eSeq["bar"]}}))
	want("served out of the pass's order", done(at(12*time.Minute)), row{e, []string{"bar"}}, row{f, []string{"bar"}}, row{a, []string{"kitchen", "bar"}})

	// Held to two, the drawer keeps two and says there are more.
	capped, err := at(12*time.Minute).expoDone(ctx, 1, "pass", 2)
	if err != nil {
		t.Fatal(err)
	}
	if got := rows(capped); !capped.More || len(got) != 2 || got[0].order != e || got[1].order != f {
		t.Errorf("held to two: %+v, more %v", got, capped.More)
	}

	// B served again, after its Undo: on top, by its new Served.
	must(t)(at(13*time.Minute).Serve(ctx, kds, b, ServeTickets{TicketSeqs: []int64{bSeq["bar"]}}))
	want("B served again", done(at(14*time.Minute)), row{b, []string{"bar"}}, row{e, []string{"bar"}}, row{f, []string{"bar"}}, row{a, []string{"kitchen", "bar"}})

	// Tomorrow's drawer is empty.
	want("tomorrow", done(at(26*time.Hour)))

	// G across the night: its coffee served before the next trading day begins (04:00 at the venue, 18 hours
	// on), its dosa on the pass before it and served after. Yesterday's drawer has the coffee and the dosa
	// still on the board; today's has the dosa alone, though it went on the pass yesterday.
	g, gSeq := sent(dosa(1), coffee(1))
	upAndServed(at(17*time.Hour+50*time.Minute), g, gSeq["bar"])
	must(t)(at(17*time.Hour+55*time.Minute).Bump(ctx, kds, g, BumpTicket{TicketSeq: gSeq["kitchen"]}))
	if got := done(at(17*time.Hour + 58*time.Minute)); len(got) == 0 || got[0].order != g || !slices.Equal(got[0].stations, []string{"kitchen:board", "bar"}) {
		t.Errorf("before the night's turn, G: %+v", got)
	}
	must(t)(at(18*time.Hour+5*time.Minute).Serve(ctx, kds, g, ServeTickets{TicketSeqs: []int64{gSeq["kitchen"]}}))
	want("after the night's turn", done(at(18*time.Hour+10*time.Minute)), row{g, []string{"kitchen"}})

	// Only an expo has a drawer of orders: a prep station's is its tickets, and a code the venue has not is nobody's.
	for _, station := range []string{"kitchen", "bar", "nonsense"} {
		if _, err := s.ExpoDone(ctx, 1, station); !errors.Is(err, ErrNotExpo) {
			t.Errorf("the expo's drawer for %q: %v", station, err)
		}
	}
}

package order

import (
	"context"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/order"
)

// The kitchen when two parties become one bill (Phase 20 Task 37e, ADR-644,
// 11; ADR-651): what its paper says, what its board shows, and that nothing
// is made, printed or counted twice.

// printedBy runs a command and answers the jobs it queued.
func printedBy(t *testing.T, d *db.DB, do func()) []gen.PrintJobsForVenueRow {
	t.Helper()
	seen := map[int64]bool{}
	for _, j := range jobs(t, d) {
		seen[j.ID] = true
	}
	do()
	var out []gen.PrintJobsForVenueRow
	for _, j := range jobs(t, d) {
		if !seen[j.ID] {
			out = append(out, j)
		}
	}
	return out
}

func labelled(js []gen.PrintJobsForVenueRow, word string) []gen.PrintJobsForVenueRow {
	var out []gen.PrintJobsForVenueRow
	for _, j := range js {
		if strings.Contains(j.Label, word) {
			out = append(out, j)
		}
	}
	return out
}

// TestAJoinTellsTheKitchenWhereTheDishesGo: table 7's dosa is on the pass
// and its coffees served when it joins table 4's bill. The kitchen's printer
// says MOVED, once, from where to where and under the bill's number, with
// nothing to make; the note that came with table 7 is told to the kitchen
// for the bill's own ticket, once; no kitchen ticket prints again; the bar,
// which works from a display, prints nothing.
func TestAJoinTellsTheKitchenWhereTheDishesGo(t *testing.T) {
	s, d, w := printingService(t, true)
	ctx := context.Background()
	bill, goes := twoTables(t, s)
	woken := w.n.Load()

	var joined Result
	got := printedBy(t, d, func() {
		joined = must(t)(s.JoinOrder(ctx, cashier(""), bill.OrderID, JoinOrder{Order: goes.PublicID}))
	})
	for _, j := range got {
		t.Logf("printed: %s at %s", j.Label, j.Station)
	}
	if len(got) != 2 {
		t.Fatalf("the join queued %d jobs, want the kitchen's MOVED and its CHANGED", len(got))
	}
	moved, changed := labelled(got, "MOVED"), labelled(got, "CHANGED")
	if len(moved) != 1 || moved[0].Label != "Kitchen ticket MOVED, Table 4 + 7" || moved[0].Station != "kitchen" || moved[0].PrinterID.Int64 != 2 {
		t.Fatalf("the MOVED slip: %+v", moved)
	}
	slip := string(payload(t, d, moved[0].ID))
	t.Logf("the slip:\n%s", slip)
	for _, want := range []string{"MOVED", "FROM TABLE 7 TO TABLE 4 + 7", "of the ticket sent", "TABLE 4 + 7"} {
		if !strings.Contains(slip, want) {
			t.Errorf("no %q on the slip:\n%s", want, slip)
		}
	}
	if ref := "#000" + string(rune('0'+joined.State.Number)); joined.State.Number > 9 || !strings.Contains(slip, ref) {
		t.Errorf("the slip is not under the bill's number, %s:\n%s", ref, slip)
	}
	if strings.Contains(slip, "MASALA DOSA") || strings.Contains(slip, "MAKE") {
		t.Errorf("the slip asks for something to make:\n%s", slip)
	}
	if len(changed) != 1 || changed[0].Station != "kitchen" {
		t.Fatalf("the CHANGED slip: %+v", changed)
	}
	if said := string(payload(t, d, changed[0].ID)); !strings.Contains(strings.ToLower(said), "nut allergy") {
		t.Errorf("the CHANGED slip does not say the note:\n%s", said)
	}
	if w.n.Load() != woken+1 {
		t.Errorf("the print queue was woken %d times, want once", w.n.Load()-woken)
	}
}

// TestAJoinPrintsForWhatIsStillToGo: one MOVED slip to a station however
// many of the order's tickets it holds; none for a ticket served; none for
// two parties at one table, whose dishes go where they were going; and the
// other table's note is not told again to tickets that came with it.
func TestAJoinPrintsForWhatIsStillToGo(t *testing.T) {
	ctx := context.Background()
	m := cashier("")
	tests := []struct {
		name  string
		goes  func(t *testing.T, s *Service) Result
		moved int
		words []string // on the slip
		never []string
	}{
		{"a ticket in the kitchen, and the bill with none of its own", func(t *testing.T, s *Service) Result {
			g := seat(t, s, 7, 2)
			must(t)(s.AddLine(ctx, m, g.OrderID, dosa(1)))
			must(t)(s.Send(ctx, m, g.OrderID))
			return must(t)(s.AddNote(ctx, m, g.OrderID, AddNote{Scope: order.ScopeOrder, Text: "nut allergy"}))
		}, 1, []string{"FROM TABLE 7 TO TABLE 9 + 7", "of the ticket sent"}, nil},
		{"two tickets at one station", func(t *testing.T, s *Service) Result {
			g := seat(t, s, 7, 2)
			must(t)(s.AddLine(ctx, m, g.OrderID, dosa(1)))
			must(t)(s.Send(ctx, m, g.OrderID))
			must(t)(s.AddLine(ctx, m, g.OrderID, dosa(2)))
			return must(t)(s.Send(ctx, m, g.OrderID))
		}, 1, []string{"FROM TABLE 7 TO TABLE 9 + 7"}, []string{"of the ticket sent"}},
		{"a ticket served, and one still in the kitchen", func(t *testing.T, s *Service) Result {
			g := seat(t, s, 7, 2)
			must(t)(s.AddLine(ctx, m, g.OrderID, dosa(1)))
			first := must(t)(s.Send(ctx, m, g.OrderID)).State.Tickets[0].Seq
			must(t)(s.Bump(ctx, m, g.OrderID, BumpTicket{TicketSeq: first}))
			must(t)(s.Serve(ctx, m, g.OrderID, ServeTickets{TicketSeqs: []int64{first}}))
			must(t)(s.AddLine(ctx, m, g.OrderID, dosa(2)))
			return must(t)(s.Send(ctx, m, g.OrderID))
		}, 1, []string{"of the ticket sent"}, nil},
		{"every ticket served", func(t *testing.T, s *Service) Result {
			g := seat(t, s, 7, 2)
			must(t)(s.AddLine(ctx, m, g.OrderID, dosa(1)))
			first := must(t)(s.Send(ctx, m, g.OrderID)).State.Tickets[0].Seq
			must(t)(s.Bump(ctx, m, g.OrderID, BumpTicket{TicketSeq: first}))
			return must(t)(s.Serve(ctx, m, g.OrderID, ServeTickets{TicketSeqs: []int64{first}}))
		}, 0, nil, nil},
		{"only the bar's, which has no printer", func(t *testing.T, s *Service) Result {
			g := seat(t, s, 7, 2)
			must(t)(s.AddLine(ctx, m, g.OrderID, coffee(1)))
			return must(t)(s.Send(ctx, m, g.OrderID))
		}, 0, nil, nil},
		{"a second party at the bill's own table", func(t *testing.T, s *Service) Result {
			g := must(t)(s.Open(ctx, m, OpenOrder{Channel: order.ChannelCounter, TableID: 9, Covers: 1, AnotherParty: true}))
			must(t)(s.AddLine(ctx, m, g.OrderID, dosa(1)))
			return must(t)(s.Send(ctx, m, g.OrderID))
		}, 0, nil, nil},
		{"nothing sent yet", func(t *testing.T, s *Service) Result {
			g := seat(t, s, 7, 2)
			return must(t)(s.AddLine(ctx, m, g.OrderID, dosa(1)))
		}, 0, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, d, _ := printingService(t, true)
			bill := seat(t, s, 9, 2) // nothing in any kitchen
			goes := tt.goes(t, s)
			got := printedBy(t, d, func() {
				must(t)(s.JoinOrder(ctx, m, bill.OrderID, JoinOrder{Order: goes.PublicID}))
			})
			moved := labelled(got, "MOVED")
			if len(got) != tt.moved || len(moved) != tt.moved {
				for _, j := range got {
					t.Logf("printed: %s at %s", j.Label, j.Station)
				}
				t.Fatalf("the join queued %d jobs, %d of them MOVED; want %d, all MOVED", len(got), len(moved), tt.moved)
			}
			if tt.moved == 0 {
				return
			}
			slip := string(payload(t, d, moved[0].ID))
			for _, want := range tt.words {
				if !strings.Contains(slip, want) {
					t.Errorf("no %q on the slip:\n%s", want, slip)
				}
			}
			for _, not := range tt.never {
				if strings.Contains(slip, not) {
					t.Errorf("%q on the slip:\n%s", not, slip)
				}
			}
		})
	}
}

// TestACarriedTicketOnTheBoard: the kitchen's board shows table 7's ticket
// once, under table 4's bill, with when it was sent and started and the
// dish a cook marked made, flagged changed; the day's figures count it
// once, before and after; and it goes on to the pass and out as the bill's.
func TestACarriedTicketOnTheBoard(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()
	m := cashier("")
	kds := Meta{VenueID: 1, DeviceID: 9}
	board := func() Board {
		t.Helper()
		b, err := s.Board(ctx, 1, "kitchen")
		if err != nil {
			t.Fatal(err)
		}
		return b
	}

	bill := seat(t, s, 4, 2)
	must(t)(s.AddLine(ctx, m, bill.OrderID, dosa(1)))
	bill = must(t)(s.Send(ctx, m, bill.OrderID))
	goes := seat(t, s, 7, 3)
	must(t)(s.AddLine(ctx, m, goes.OrderID, dosa(1))) // 2
	must(t)(s.AddLine(ctx, m, goes.OrderID, dosa(2))) // 3
	goes = must(t)(s.Send(ctx, m, goes.OrderID))
	theirs := goes.State.Tickets[0]
	must(t)(s.Start(ctx, kds, goes.OrderID, BumpTicket{TicketSeq: theirs.Seq}))
	goes = must(t)(s.MarkLine(ctx, kds, goes.OrderID, LineDone{TicketSeq: theirs.Seq, LineID: 2, Done: true}))
	theirs = goes.State.Tickets[0]

	before := board()
	if len(before.Tickets) != 2 || before.Day.Sent != 2 || before.Day.InKitchen != 2 || before.Day.Ready != 0 {
		t.Fatalf("before the join: %d tickets, day %+v", len(before.Tickets), before.Day.DayStats)
	}

	joined := must(t)(s.JoinOrder(ctx, m, bill.OrderID, JoinOrder{Order: goes.PublicID}))
	after := board()
	if len(after.Tickets) != 2 {
		t.Fatalf("after the join the board has %d tickets, want the same two", len(after.Tickets))
	}
	if after.Day.Sent != 2 || after.Day.InKitchen != 2 || after.Day.Ready != 0 {
		t.Errorf("the day's figures moved with the join: %+v, were %+v", after.Day.DayStats, before.Day.DayStats)
	}
	var came *BoardTicket
	for i, bt := range after.Tickets {
		if bt.PublicID != bill.PublicID {
			t.Errorf("a ticket is still under order %s, want every one under the bill", bt.PublicID)
		}
		if bt.Ticket.Seq != bill.State.Tickets[0].Seq {
			came = &after.Tickets[i]
		}
	}
	if came == nil {
		t.Fatal("the ticket that came is not on the board")
	}
	k := came.Ticket
	if k.Status != kitchen.TicketInProgress || !k.At.Equal(theirs.At) || !k.StartedAt.Equal(theirs.StartedAt) || k.StartedAt.IsZero() {
		t.Errorf("the ticket came as %s, sent %v, started %v; was sent %v, started %v", k.Status, k.At, k.StartedAt, theirs.At, theirs.StartedAt)
	}
	if k.ChangedSeq != k.Seq {
		t.Errorf("the ticket that came is changed at %d, want by its own arrival, %d", k.ChangedSeq, k.Seq)
	}
	if came.Order.Number != joined.State.Number || len(came.Order.Tables()) != 2 || came.Order.Covers != 5 {
		t.Errorf("its card: #%d at %v for %d, want the bill's number, both tables and five guests", came.Order.Number, came.Order.Tables(), came.Order.Covers)
	}
	var made, toMake int
	for _, id := range k.LineIDs {
		l, _ := came.Order.LineEver(id)
		if l.Done {
			made++
		} else {
			toMake++
		}
	}
	if made != 1 || toMake != 1 {
		t.Errorf("the ticket that came has %d dishes made and %d to make, want the one a cook marked and the other", made, toMake)
	}
	// The bill's own ticket is not flagged: nothing about it changed.
	for _, bt := range after.Tickets {
		if bt.Ticket.Seq == bill.State.Tickets[0].Seq && bt.Ticket.ChangedSeq != 0 {
			t.Errorf("the bill's own ticket is flagged changed at %d by a join with no note", bt.Ticket.ChangedSeq)
		}
	}

	// It goes on as the bill's: bumped, on the pass, served, done today, once.
	must(t)(s.Bump(ctx, kds, bill.OrderID, BumpTicket{TicketSeq: k.Seq}))
	if day := board().Day; day.Sent != 2 || day.InKitchen != 1 || day.Ready != 1 {
		t.Errorf("after its bump the day reads %+v, want two sent, one in the kitchen, one ready", day.DayStats)
	}
	must(t)(s.Serve(ctx, kds, bill.OrderID, ServeTickets{TicketSeqs: []int64{k.Seq}}))
	done, err := s.Done(ctx, 1, "kitchen")
	if err != nil {
		t.Fatal(err)
	}
	if len(done.Tickets) != 1 || done.Tickets[0].PublicID != bill.PublicID || done.Tickets[0].Ticket.Seq != k.Seq {
		t.Errorf("done today: %d tickets, want the one that came, under the bill", len(done.Tickets))
	}
	// The order that went answers nothing to the kitchen: its ticket is gone.
	if _, err := s.Bump(ctx, kds, goes.OrderID, BumpTicket{TicketSeq: theirs.Seq}); err == nil {
		t.Error("the ticket of the order that went can still be bumped there")
	}
}

// TestAJoinPrintsOncePerStationAndPerJoin: two stations with printers each
// get their own slip, with their own ticket's time; the same join sent again
// under its key prints nothing; a third party joining the same bill later is
// told to its own stations and nobody else's; and a ticket with every dish
// voided, which stays behind, is not spoken of.
func TestAJoinPrintsOncePerStationAndPerJoin(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	m := cashier("")
	// The bar gets the kitchen's printer, so both stations print.
	if _, err := d.Writer().ExecContext(ctx, `UPDATE stations SET printer_id = 2 WHERE code = 'bar'`); err != nil {
		t.Fatal(err)
	}
	bill := seat(t, s, 9, 2)

	goes := seat(t, s, 7, 2)
	must(t)(s.AddLine(ctx, m, goes.OrderID, dosa(1)))   // 2, the kitchen
	must(t)(s.AddLine(ctx, m, goes.OrderID, coffee(1))) // 3, the bar
	must(t)(s.AddLine(ctx, m, goes.OrderID, dosa(3)))   // 4, the kitchen, voided once sent
	must(t)(s.SendTicket(ctx, m, goes.OrderID, SendTicket{Station: "kitchen", LineIDs: []int64{2}}))
	must(t)(s.SendTicket(ctx, m, goes.OrderID, SendTicket{Station: "bar", LineIDs: []int64{3}}))
	must(t)(s.SendTicket(ctx, m, goes.OrderID, SendTicket{Station: "kitchen", LineIDs: []int64{4}}))
	must(t)(s.VoidLine(ctx, m, goes.OrderID, VoidLine{LineID: 4, ReasonCode: "guest_changed_mind", AuthorisedBy: 7}))

	first := printedBy(t, d, func() {
		must(t)(s.JoinOrder(ctx, cashier("join-1"), bill.OrderID, JoinOrder{Order: goes.PublicID}))
	})
	if len(first) != 2 || len(labelled(first, "MOVED")) != 2 {
		for _, j := range first {
			t.Logf("printed: %s at %s", j.Label, j.Station)
		}
		t.Fatalf("the join queued %d jobs, want one MOVED at the kitchen and one at the bar", len(first))
	}
	stations := map[string]bool{}
	for _, j := range first {
		stations[j.Station] = true
		slip := string(payload(t, d, j.ID))
		// One live ticket at each station: the voided one stayed behind, so
		// each slip names the time of the one that came.
		if !strings.Contains(slip, "FROM TABLE 7 TO TABLE 9 + 7") || !strings.Contains(slip, "of the ticket sent") {
			t.Errorf("the slip at %s: %q", j.Station, slip)
		}
	}
	if !stations["kitchen"] || !stations["bar"] {
		t.Errorf("slips went to %v, want the kitchen and the bar", stations)
	}

	// The answer lost on the way, the same join again: nothing prints.
	if again := printedBy(t, d, func() {
		res := must(t)(s.JoinOrder(ctx, cashier("join-1"), bill.OrderID, JoinOrder{Order: goes.PublicID}))
		if !res.Replayed {
			t.Error("the retry was not answered from its key")
		}
	}); len(again) != 0 {
		t.Errorf("a retry of the join printed %d jobs: %q", len(again), again[0].Label)
	}

	// A third party, with one dish at the bar, joins the same bill.
	third := seat(t, s, 6, 1)
	must(t)(s.AddLine(ctx, m, third.OrderID, coffee(2)))
	must(t)(s.Send(ctx, m, third.OrderID))
	later := printedBy(t, d, func() {
		must(t)(s.JoinOrder(ctx, cashier("join-2"), bill.OrderID, JoinOrder{Order: third.PublicID}))
	})
	if len(later) != 1 || later[0].Station != "bar" || !strings.Contains(later[0].Label, "MOVED") {
		t.Fatalf("the second join queued %d jobs, want one MOVED at the bar", len(later))
	}
	if slip := string(payload(t, d, later[0].ID)); !strings.Contains(slip, "FROM TABLE 6 TO TABLE 9 + 7 + 6") {
		t.Errorf("the second join's slip: %q", slip)
	}
}

// TestAJoinAtTablesTheBillHoldsPrintsNoMove: a party whose every table the
// bill sat at already brings it no table, and its dishes go where they were
// going, whatever else the bill holds.
func TestAJoinAtTablesTheBillHoldsPrintsNoMove(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	m := cashier("")
	bill := seat(t, s, 9, 2)
	must(t)(s.JoinTables(ctx, m, bill.OrderID, JoinTables{Tables: []int64{10}}))
	// Strangers at table 9 too, on purpose, who turn out to be with them.
	goes := must(t)(s.Open(ctx, m, OpenOrder{Channel: order.ChannelCounter, TableID: 9, Covers: 1, AnotherParty: true}))
	must(t)(s.AddLine(ctx, m, goes.OrderID, dosa(1)))
	must(t)(s.Send(ctx, m, goes.OrderID))

	got := printedBy(t, d, func() {
		res := must(t)(s.JoinOrder(ctx, m, bill.OrderID, JoinOrder{Order: goes.PublicID}))
		if len(res.State.Tickets) != 1 || len(res.State.Tables()) != 2 {
			t.Errorf("the bill has %d tickets at %v, want the one that came and its own two tables", len(res.State.Tickets), res.State.Tables())
		}
	})
	if len(got) != 0 {
		t.Errorf("a join that moves no dish printed %d jobs: %q", len(got), got[0].Label)
	}
}

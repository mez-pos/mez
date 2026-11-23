package order

import (
	"context"
	"testing"

	"github.com/mez-pos/mez/internal/domain/kitchen"
)

// TestARecallIsMadeAgain: a ticket recalled from the pass comes back new with
// its dishes to make, as it was sent, not NEW over a dish DONE (EK-9,
// ADR-597); a Ready undone in its first seconds comes back as it was, its
// dishes as they were.
func TestARecallIsMadeAgain(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()
	m := cashier("")
	kds := Meta{VenueID: 1, DeviceID: 9}

	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, m, id, dosa(1)))
	idli := dosa(1)
	idli.Name = "Idli vada"
	must(t)(s.AddLine(ctx, m, id, idli))
	sent := must(t)(s.Send(ctx, m, id)).State
	seq, lines := sent.Tickets[0].Seq, sent.Tickets[0].LineIDs
	state := func(res Result) (kitchen.TicketStatus, []bool) {
		t.Helper()
		var done []bool
		for _, id := range lines {
			for _, l := range res.State.Lines {
				if l.ID == id {
					done = append(done, l.Done)
				}
			}
		}
		for _, tk := range res.State.Tickets {
			if tk.Seq == seq {
				return tk.Status, done
			}
		}
		t.Fatalf("ticket %d is gone", seq)
		return "", nil
	}

	// Both dishes done, the ticket on the pass, then recalled: new, both to make.
	must(t)(s.MarkLine(ctx, kds, id, LineDone{TicketSeq: seq, LineID: lines[0], Done: true}))
	must(t)(s.MarkLine(ctx, kds, id, LineDone{TicketSeq: seq, LineID: lines[1], Done: true}))
	must(t)(s.Bump(ctx, kds, id, BumpTicket{TicketSeq: seq}))
	status, done := state(must(t)(s.Recall(ctx, kds, id, BumpTicket{TicketSeq: seq})))
	if status != kitchen.TicketFired || done[0] || done[1] {
		t.Errorf("recalled: %s, dishes done %v", status, done)
	}

	// One dish done, readied, the Ready undone: back in the kitchen with that dish still done.
	must(t)(s.MarkLine(ctx, kds, id, LineDone{TicketSeq: seq, LineID: lines[0], Done: true}))
	must(t)(s.Bump(ctx, kds, id, BumpTicket{TicketSeq: seq}))
	status, done = state(must(t)(s.UndoReady(ctx, kds, id, BumpTicket{TicketSeq: seq})))
	if status != kitchen.TicketFired || !done[0] || done[1] {
		t.Errorf("the Ready undone: %s, dishes done %v", status, done)
	}

	// At a station that readies a ticket with its last dish (ADR-451), that dish's tap is the Ready; its Undo is the
	// Ready undone, then the dish taken back, as the board's putBack makes them: back in the kitchen, the first
	// dish still done and the last to make.
	// The ticket is back in the kitchen with its first dish done: the last dish's tap, then the Ready.
	must(t)(s.MarkLine(ctx, kds, id, LineDone{TicketSeq: seq, LineID: lines[1], Done: true}))
	must(t)(s.Bump(ctx, kds, id, BumpTicket{TicketSeq: seq}))
	must(t)(s.UndoReady(ctx, kds, id, BumpTicket{TicketSeq: seq}))
	status, done = state(must(t)(s.MarkLine(ctx, kds, id, LineDone{TicketSeq: seq, LineID: lines[1], Done: false})))
	if status != kitchen.TicketFired || !done[0] || done[1] {
		t.Errorf("the last dish's Ready undone: %s, dishes done %v", status, done)
	}

	// Neither moves a ticket not on the pass.
	if _, err := s.Recall(ctx, kds, id, BumpTicket{TicketSeq: seq}); err == nil {
		t.Error("recalled from the kitchen")
	}
	if _, err := s.UndoReady(ctx, kds, id, BumpTicket{TicketSeq: seq}); err == nil {
		t.Error("a Ready undone that was never made")
	}
}

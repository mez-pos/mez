package order

import (
	"context"
	"testing"

	"github.com/mez-pos/mez/internal/domain/kitchen"
)

// TestAVoidedTicketIsClearedOffTheBoard (KDS-43, ADR-533): a ticket whose
// every dish was voided after it was sent is taken off its station's board
// in one command, to the pass and off it, so the pass never shows a runner a
// ticket with nothing on it. One with a dish still to make is refused:
// Ready is its move. The other station's ticket is left as it was.
func TestAVoidedTicketIsClearedOffTheBoard(t *testing.T) {
	ctx := context.Background()
	s, d, _ := newService(t)
	id := open(t, s).OrderID
	dosaLine := must(t)(s.AddLine(ctx, cashier(""), id, dosa(1))).State.Lines[0].ID
	must(t)(s.AddLine(ctx, cashier(""), id, coffee(1)))
	sent := must(t)(s.Send(ctx, cashier(""), id))
	var kitchenSeq, barSeq int64
	for _, tk := range sent.State.Tickets {
		switch tk.Station {
		case "kitchen":
			kitchenSeq = tk.Seq
		case "bar":
			barSeq = tk.Seq
		}
	}

	if _, err := s.ClearTicket(ctx, cashier(""), id, BumpTicket{TicketSeq: kitchenSeq}); err == nil {
		t.Fatal("cleared a ticket with a dish still to make; want it refused")
	}

	must(t)(s.VoidLine(ctx, cashier(""), id, VoidLine{LineID: dosaLine, ReasonCode: "walked_out", AuthorisedBy: 7}))
	cleared := must(t)(s.ClearTicket(ctx, cashier(""), id, BumpTicket{TicketSeq: kitchenSeq}))

	for _, tk := range cleared.State.Tickets {
		switch tk.Seq {
		case kitchenSeq:
			if tk.Status != kitchen.TicketCollected || tk.ServedAt.IsZero() {
				t.Errorf("the voided ticket: status %s, served at %v; want it off the board", tk.Status, tk.ServedAt)
			}
		case barSeq:
			if tk.Status != kitchen.TicketFired {
				t.Errorf("the bar's ticket moved to %s; want it left as it was", tk.Status)
			}
		}
	}
	if pass := cleared.State.OnThePass(); len(pass) != 0 {
		t.Errorf("on the pass after a clear: %v; want nothing", pass)
	}
	// Nothing was made: no ticket in the kitchen's index, so none on the pass,
	// in Done today or in the day's figures. The bar's ticket is still there.
	var rows int
	if err := d.Reader().QueryRowContext(ctx, `SELECT COUNT(*) FROM station_tickets WHERE order_id = ? AND ticket_seq = ?`, id, kitchenSeq).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 0 {
		t.Errorf("the cleared ticket is still indexed: %d rows", rows)
	}
	if err := d.Reader().QueryRowContext(ctx, `SELECT COUNT(*) FROM station_tickets WHERE order_id = ? AND ticket_seq = ?`, id, barSeq).Scan(&rows); err != nil || rows != 1 {
		t.Errorf("the bar's ticket: %d rows, %v; want it indexed still", rows, err)
	}
}

// TestAVoidedTicketOnThePassIsKeptAsMade (KDS-43, ADR-534): a ticket readied,
// then voided while on the pass, was made. Clear takes it off the pass, and
// it is kept in the kitchen's index as made (collected), not dropped.
func TestAVoidedTicketOnThePassIsKeptAsMade(t *testing.T) {
	ctx := context.Background()
	s, d, _ := newService(t)
	id := open(t, s).OrderID
	line := must(t)(s.AddLine(ctx, cashier(""), id, dosa(1))).State.Lines[0].ID
	seq := must(t)(s.Send(ctx, cashier(""), id)).State.Tickets[0].Seq
	must(t)(s.Bump(ctx, cashier(""), id, BumpTicket{TicketSeq: seq}))
	must(t)(s.VoidLine(ctx, cashier(""), id, VoidLine{LineID: line, ReasonCode: "walked_out", AuthorisedBy: 7}))

	cleared := must(t)(s.ClearTicket(ctx, cashier(""), id, BumpTicket{TicketSeq: seq}))
	if pass := cleared.State.OnThePass(); len(pass) != 0 {
		t.Errorf("on the pass after a clear: %v", pass)
	}
	var status string
	if err := d.Reader().QueryRowContext(ctx, `SELECT status FROM station_tickets WHERE order_id = ? AND ticket_seq = ?`, id, seq).Scan(&status); err != nil || status != "collected" {
		t.Errorf("the made ticket in the index: %q, %v; want it kept, collected", status, err)
	}
}

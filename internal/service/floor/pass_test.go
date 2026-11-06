package floor

import (
	"context"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/table"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// TestFoodOnThePassReachesTheFloor (ADR-487): a table's food bumped to the
// pass is on its tile, how long since and how many dishes, until it is
// served or the boards let it go; a table joined to the party says nothing
// of its own.
func TestFoodOnThePassReachesTheFloor(t *testing.T) {
	w := newLive(t)
	ctx := context.Background()
	inside := must(w.floor.CreateArea(ctx, 1, AreaSettings{Name: "Inside"}))
	t3 := must(w.floor.CreateTable(ctx, 1, TableSettings{AreaID: inside, Name: "T3", Seats: 4, Shape: Square}))
	t4 := must(w.floor.CreateTable(ctx, 1, TableSettings{AreaID: inside, Name: "T4", Seats: 4, Shape: Square, X: 1}))

	w.clock.tick()
	party := must(w.orders.Open(ctx, staff, svcorder.OpenOrder{Channel: order.ChannelCounter, TableID: t3, Covers: 6}))
	must(w.orders.JoinTables(ctx, staff, party.OrderID, svcorder.JoinTables{Tables: []int64{t4}}))
	price := money.Amount{Minor: 14000, Currency: "INR"}
	must(w.orders.AddLine(ctx, staff, party.OrderID, svcorder.AddLine{ItemID: 1, Name: "Masala dosa", Qty: 2, UnitPrice: price, Station: "kitchen"}))
	must(w.orders.AddLine(ctx, staff, party.OrderID, svcorder.AddLine{ItemID: 2, Name: "Cold coffee", Qty: 1, UnitPrice: price, Station: "bar"}))
	sent := must(w.orders.Send(ctx, staff, party.OrderID))
	seqs := map[string]int64{}
	for _, tk := range sent.State.Tickets {
		seqs[tk.Station] = tk.Seq
	}
	if len(seqs) != 2 {
		t.Fatalf("sent tickets = %+v, want one each for the kitchen and the bar", sent.State.Tickets)
	}

	if lt := w.want(t, t3, table.StatusOrdered); lt.Pass != (order.Pass{}) {
		t.Errorf("in the kitchen, nothing is on the pass: %+v", lt.Pass)
	}

	w.clock.tick()
	bumped := w.clock.Now()
	must(w.orders.Bump(ctx, staff, party.OrderID, svcorder.BumpTicket{TicketSeq: seqs["kitchen"]}))
	if lt := w.tile(t, t3); lt.Pass.Dishes != 2 || !lt.Pass.Since.Equal(bumped) {
		t.Errorf("the dosas on the pass: %+v, want 2 since %s", lt.Pass, bumped)
	}
	if lt := w.tile(t, t4); lt.Pass != (order.Pass{}) {
		t.Errorf("the joined table carries the party's pass: %+v", lt.Pass)
	}

	w.clock.tick()
	must(w.orders.Bump(ctx, staff, party.OrderID, svcorder.BumpTicket{TicketSeq: seqs["bar"]}))
	if lt := w.tile(t, t3); lt.Pass.Dishes != 3 || !lt.Pass.Since.Equal(bumped) {
		t.Errorf("the coffee too: %+v, want 3 since the dosas' %s", lt.Pass, bumped)
	}

	w.clock.tick()
	must(w.orders.Serve(ctx, staff, party.OrderID, svcorder.ServeTickets{TicketSeqs: []int64{seqs["kitchen"]}}))
	if lt := w.tile(t, t3); lt.Pass.Dishes != 1 {
		t.Errorf("the dosas served, the coffee waits: %+v", lt.Pass)
	}

	// Left on the pass past the boards' recall window: gone from them, and from the floor.
	w.clock.mu.Lock()
	w.clock.at = w.clock.at.Add(svcorder.RecallWindow + time.Minute)
	w.clock.mu.Unlock()
	if lt := w.tile(t, t3); lt.Pass != (order.Pass{}) {
		t.Errorf("past the window: %+v", lt.Pass)
	}
}

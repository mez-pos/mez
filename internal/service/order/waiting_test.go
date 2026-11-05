package order

import (
	"context"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/kitchen"
)

// TestTheOrdersWaiting: an order whose kitchen ticket is past the
// kitchen's late minutes is waiting, with the bar's coffee on the pass; a
// station is timed only once it has put a ticket on the pass, so a kitchen
// that only prints is never late; and a ticket from before the trading day
// is not a table waiting now (Phase 19 Task 17c2, ADR-473).
func TestTheOrdersWaiting(t *testing.T) {
	s, d, _ := newService(t)
	ctx := context.Background()
	m := cashier("")
	kds := Meta{VenueID: 1, DeviceID: 9}
	at := func(after time.Duration) *Service {
		t.Helper()
		later, err := New(Options{DB: d, Clock: laterClock{now.Add(after)}})
		if err != nil {
			t.Fatal(err)
		}
		return later
	}
	waiting := func(s *Service) Waits {
		t.Helper()
		w, err := s.Waiting(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		return w
	}
	seqAt := func(id int64, station string) int64 {
		t.Helper()
		for _, tk := range must(t)(s.Order(ctx, 1, id)).State.Tickets {
			if tk.Station == station {
				return tk.Seq
			}
		}
		t.Fatalf("no %s ticket on order %d", station, id)
		return 0
	}

	table := open(t, s).OrderID // table 4
	must(t)(s.AddLine(ctx, m, table, dosa(1)))
	must(t)(s.AddLine(ctx, m, table, coffee(1)))
	must(t)(s.Send(ctx, m, table))
	must(t)(s.Bump(ctx, kds, table, BumpTicket{TicketSeq: seqAt(table, "bar")}))

	// The kitchen has put nothing on the pass: it may work from paper.
	if w := waiting(at(20 * time.Minute)); len(w.Orders) != 0 {
		t.Fatalf("a kitchen never seen to bump made a table wait: %+v", w.Orders)
	}

	// Another order's dosa bumped: the kitchen works from its board.
	other := open(t, s).OrderID
	must(t)(s.AddLine(ctx, m, other, dosa(1)))
	must(t)(s.Send(ctx, m, other))
	must(t)(s.Bump(ctx, kds, other, BumpTicket{TicketSeq: seqAt(other, "kitchen")}))

	if w := waiting(at(10 * time.Minute)); len(w.Orders) != 0 {
		t.Errorf("waiting before the kitchen's 15 minutes: %+v", w.Orders)
	}
	w := waiting(at(20 * time.Minute))
	if len(w.Orders) != 1 {
		t.Fatalf("waiting at 20 minutes: %+v", w.Orders)
	}
	o := w.Orders[0]
	if o.OrderID != table || o.TableID != 4 || o.Number == 0 || !o.Wait.Since.Equal(now) {
		t.Errorf("waiting order %+v, want table 4's, numbered, since it was sent", o)
	}
	if len(o.Wait.Late) != 1 || o.Wait.Late[0].Station != "kitchen" || len(o.Wait.AtPass) != 1 || o.Wait.AtPass[0].Status != kitchen.TicketReady {
		t.Errorf("late %+v, on the pass %+v; want the dosa late and the coffee on the pass", o.Wait.Late, o.Wait.AtPass)
	}
	if w.Tables[4] != "4" || !w.At.Equal(now.Add(20*time.Minute)) {
		t.Errorf("tables %v at %v", w.Tables, w.At)
	}

	// The next trading day, the dosa left in the kitchen is the board's to clear.
	if w := waiting(at(24 * time.Hour)); len(w.Orders) != 0 {
		t.Errorf("yesterday's ticket made a table wait today: %+v", w.Orders)
	}
}

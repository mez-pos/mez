package floor

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/table"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// closingFirst is the order service with a bill closed as the floor comes to
// read the open orders, once: after the floor has read its tables, between
// the reads of one floor (EC-18).
type closingFirst struct {
	*svcorder.Service
	close func()
}

func (c *closingFirst) OpenOrdersIn(ctx context.Context, q *gen.Queries, venueID int64) (svcorder.OpenTickets, error) {
	if c.close != nil {
		closeBill := c.close
		c.close = nil
		closeBill()
	}
	return c.Service.OpenOrdersIn(ctx, q, venueID)
}

// sell rings a dish up at a table and takes cash for it, so the bill closes.
func (w *liveFloor) sell(ctx context.Context, tableID int64) (svcorder.Result, error) {
	opened, err := w.orders.Open(ctx, staff, svcorder.OpenOrder{Channel: order.ChannelCounter, TableID: tableID, Covers: 2})
	if err != nil {
		return svcorder.Result{}, fmt.Errorf("opening: %w", err)
	}
	if _, err := w.orders.AddLine(ctx, staff, opened.OrderID, svcorder.AddLine{ItemID: 1, Name: "Filter coffee", Qty: 1, UnitPrice: money.Amount{Minor: 4000, Currency: "INR"}, Station: "bar"}); err != nil {
		return svcorder.Result{}, fmt.Errorf("ringing up: %w", err)
	}
	return opened, nil
}

func (w *liveFloor) pay(ctx context.Context, orderID int64) error {
	paid, err := w.orders.TenderPayment(ctx, staff, orderID, svcorder.TenderPayment{Method: order.PaymentCash, Amount: money.Amount{Minor: 4000, Currency: "INR"}})
	if err != nil {
		return fmt.Errorf("paying: %w", err)
	}
	if paid.State.Status != order.StatusClosed {
		if _, err := w.orders.Close(ctx, staff, orderID); err != nil {
			return fmt.Errorf("closing: %w", err)
		}
	}
	return nil
}

// TestABillClosingAsTheFloorIsReadIsSeenWhole (EC-18, ADR-700): T3 is
// cleared while P3's bill closes, the close landing after the floor has read
// its tables and before it reads the orders. The floor answers, P3 as it
// stood when the read began, and the next read has P3 to clear.
func TestABillClosingAsTheFloorIsReadIsSeenWhole(t *testing.T) {
	w := newLive(t)
	ctx := context.Background()
	inside := must(w.floor.CreateArea(ctx, 1, AreaSettings{Name: "Inside"}))
	t3 := must(w.floor.CreateTable(ctx, 1, TableSettings{AreaID: inside, Name: "T3", Seats: 4, Shape: Square}))
	p3 := must(w.floor.CreateTable(ctx, 1, TableSettings{AreaID: inside, Name: "P3", Seats: 2, Shape: Round, X: 1}))

	w.clock.tick()
	done := must(w.sell(ctx, t3))
	if err := w.pay(ctx, done.OrderID); err != nil {
		t.Fatal(err)
	}
	w.clock.tick()
	paying := must(w.sell(ctx, p3))
	w.want(t, t3, table.StatusDirty)
	w.want(t, p3, table.StatusOrdered)

	w.clock.tick()
	closing := &closingFirst{Service: w.orders, close: func() {
		if err := w.pay(ctx, paying.OrderID); err != nil {
			t.Fatal(err)
		}
	}}
	reading := must(New(Options{DB: w.floor.db, Orders: closing, Clock: w.clock}))
	if err := reading.Clear(ctx, 1, t3); err != nil {
		t.Fatal(err)
	}
	live, err := reading.Live(ctx, 1)
	if err != nil {
		t.Fatalf("clearing T3 while P3's bill closed: %v", err)
	}
	if closing.close != nil {
		t.Fatal("P3's bill did not close during the read")
	}
	for _, lt := range live.Tables {
		want := map[int64]table.Status{t3: table.StatusFree, p3: table.StatusOrdered}[lt.Table.ID]
		if lt.View.Status != want {
			t.Errorf("%s read %s, want %s: as the floor stood when the read began", lt.Table.Name, lt.View.Status, want)
		}
		if lt.Table.ID == p3 && (len(lt.Orders) != 1 || lt.Orders[0] != paying.PublicID) {
			t.Errorf("P3's orders = %v, want its bill as it stood", lt.Orders)
		}
	}

	w.want(t, t3, table.StatusFree)
	if lt := w.want(t, p3, table.StatusDirty); len(lt.Orders) != 0 {
		t.Errorf("P3 read again: orders %v", lt.Orders)
	}
}

// TestFourSellersClearingAtOnce is the crash run's four sellers (EC-18): each
// at a table of its own sells, takes the cash, clears the table and reads the
// floor as the till does after a clear, while the other three do the same.
// Every clear and every read answers.
func TestFourSellersClearingAtOnce(t *testing.T) {
	w := newLive(t)
	ctx := context.Background()
	inside := must(w.floor.CreateArea(ctx, 1, AreaSettings{Name: "Inside"}))
	const sellers, rounds = 4, 15
	tables := make([]int64, sellers)
	for i := range tables {
		tables[i] = must(w.floor.CreateTable(ctx, 1, TableSettings{AreaID: inside, Name: fmt.Sprintf("T%d", i+1), Seats: 2, Shape: Square, X: int64(i)}))
	}

	// A floor of its own, told of no change: OnChange's list is the
	// single-threaded tests'.
	till := must(New(Options{DB: w.floor.db, Orders: w.orders, Clock: w.clock}))
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		errs []error
	)
	for i, id := range tables {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for r := range rounds {
				if err := w.sellAndClear(ctx, till, id); err != nil {
					mu.Lock()
					errs = append(errs, fmt.Errorf("seller %d, round %d: %w", i+1, r+1, err))
					mu.Unlock()
					return
				}
			}
		}()
	}
	// Two tills read the floor all the while, as the tablets on the stream
	// do after every change.
	selling := make(chan struct{})
	var watching sync.WaitGroup
	for range 2 {
		watching.Add(1)
		go func() {
			defer watching.Done()
			for {
				select {
				case <-selling:
					return
				default:
				}
				if _, err := till.Live(ctx, 1); err != nil {
					mu.Lock()
					errs = append(errs, fmt.Errorf("a till reading the floor: %w", err))
					mu.Unlock()
					return
				}
			}
		}()
	}
	wg.Wait()
	close(selling)
	watching.Wait()
	for _, err := range errs {
		t.Error(err)
	}
	for _, id := range tables {
		w.want(t, id, table.StatusFree)
	}
}

// sellAndClear is one seller's round: a bill sold and paid, the table
// cleared, and the floor read as the clear's answer.
func (w *liveFloor) sellAndClear(ctx context.Context, till *Service, tableID int64) error {
	sold, err := w.sell(ctx, tableID)
	if err != nil {
		return err
	}
	if err := w.pay(ctx, sold.OrderID); err != nil {
		return err
	}
	if err := till.Clear(ctx, 1, tableID); err != nil {
		return fmt.Errorf("clearing: %w", err)
	}
	if _, err := till.Live(ctx, 1); err != nil {
		return fmt.Errorf("reading the floor: %w", err)
	}
	return nil
}

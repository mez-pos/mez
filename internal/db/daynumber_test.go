package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
)

// TestDailyOrderNumbers: an order opened with a trading day takes the day's
// next number in its opening transaction, records it in its order.opened and
// on its row, and the count starts again at 1 the next day (ADR-431). An open
// that fails gives its number back; one with no day takes none.
func TestDailyOrderNumbers(t *testing.T) {
	d := migratedDB(t)
	ctx := context.Background()
	seedTradingVenue(t, d)
	counter := ev(order.OrderOpened{Channel: order.ChannelCounter, Currency: "INR", OpenedBy: 1})

	open := func(publicID, day string) (int64, order.State) {
		t.Helper()
		id, st, err := d.OpenOrder(ctx, NewOrder{PublicID: publicID, VenueID: 1, Opened: counter, TradingDay: day}, untaxed)
		if err != nil {
			t.Fatalf("opening %s: %v", publicID, err)
		}
		return id, st
	}
	row := func(id int64) (int64, string) {
		t.Helper()
		var n int64
		var day string
		if err := d.read.QueryRowContext(ctx, `SELECT day_number, trading_day FROM orders WHERE id = ?`, id).Scan(&n, &day); err != nil {
			t.Fatal(err)
		}
		return n, day
	}

	steps := []struct {
		publicID, day string
		want          int64
	}{
		{"ord_A1", "2026-11-03", 1},
		{"ord_A2", "2026-11-03", 2},
		{"ord_A3", "2026-11-03", 3},
		{"ord_B1", "2026-11-04", 1},
		{"ord_A4", "2026-11-03", 4},
	}
	for _, s := range steps {
		id, st := open(s.publicID, s.day)
		if st.Number != s.want || st.TradingDay != s.day {
			t.Errorf("%s opened as %d on %q, want %d on %q", s.publicID, st.Number, st.TradingDay, s.want, s.day)
		}
		// What is stored says the same: the event, read back and projected, and the row.
		loaded, err := d.LoadOrder(ctx, id, untaxed)
		if err != nil {
			t.Fatal(err)
		}
		if loaded.Number != s.want || loaded.TradingDay != s.day {
			t.Errorf("%s reads back as %d on %q", s.publicID, loaded.Number, loaded.TradingDay)
		}
		if n, day := row(id); n != s.want || day != s.day {
			t.Errorf("%s's row has %d on %q", s.publicID, n, day)
		}
	}

	t.Run("an open that fails gives its number back", func(t *testing.T) {
		refused := errors.New("the table is taken")
		_, _, err := d.OpenOrder(ctx, NewOrder{
			PublicID: "ord_FAIL", VenueID: 1, Opened: counter, TradingDay: "2026-11-03",
			Within: func(context.Context, *OrderTx) error { return refused },
		}, untaxed)
		if !errors.Is(err, refused) {
			t.Fatalf("err = %v", err)
		}
		if _, st := open("ord_A5", "2026-11-03"); st.Number != 5 {
			t.Errorf("after a failed open the next is %d, want 5", st.Number)
		}
	})

	t.Run("an order with no day has no number", func(t *testing.T) {
		id, st := open("ord_NONE", "")
		if st.Number != 0 || st.TradingDay != "" {
			t.Errorf("opened as %d on %q", st.Number, st.TradingDay)
		}
		if n, day := row(id); n != 0 || day != "" {
			t.Errorf("row has %d on %q", n, day)
		}
	})

	t.Run("no two orders share a number on a day", func(t *testing.T) {
		err := d.Tx(ctx, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `UPDATE orders SET day_number = 1, trading_day = '2026-11-03' WHERE public_id = 'ord_A2'`)
			return err
		})
		if err == nil || !IsUniqueViolation(err) {
			t.Errorf("a second #0001 on one day: %v", err)
		}
	})
}

// TestDailyNumbersUnderLoad: opens racing on one day each get their own
// number, with none skipped, since every open takes it in its transaction.
func TestDailyNumbersUnderLoad(t *testing.T) {
	d := migratedDB(t)
	ctx := context.Background()
	seedTradingVenue(t, d)
	counter := ev(order.OrderOpened{Channel: order.ChannelCounter, Currency: "INR", OpenedBy: 1})

	const opens = 20
	got := make(chan int64, opens)
	errs := make(chan error, opens)
	for i := range opens {
		go func() {
			_, st, err := d.OpenOrder(ctx, NewOrder{PublicID: fmt.Sprintf("ord_R%02d", i), VenueID: 1, Opened: counter, TradingDay: "2026-11-03"}, untaxed)
			if err != nil {
				errs <- err
				return
			}
			got <- st.Number
		}()
	}
	seen := make(map[int64]bool, opens)
	for range opens {
		select {
		case err := <-errs:
			t.Fatal(err)
		case n := <-got:
			if seen[n] {
				t.Errorf("#%d given out twice", n)
			}
			seen[n] = true
		}
	}
	for n := int64(1); n <= opens; n++ {
		if !seen[n] {
			t.Errorf("#%d was never given out", n)
		}
	}
}

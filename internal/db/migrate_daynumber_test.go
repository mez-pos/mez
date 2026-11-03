package db

import (
	"context"
	"strings"
	"testing"
)

// dayNumberVersion is 00059_daily_order_numbers.sql (ADR-431).
const dayNumberVersion = 59

// TestTheDayNumberMigrationKeepsEveryOrder: 00059 gives orders a daily number
// and a trading day. An order from before it reads as none (0, no day), a
// number is refused twice on one day and a day that is not a date is refused
// at all, and going down drops the columns and the counter and keeps every
// order; up again works.
func TestTheDayNumberMigrationKeepsEveryOrder(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	p, err := d.migrationProvider()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.UpTo(ctx, dayNumberVersion-1); err != nil {
		t.Fatalf("UpTo %d: %v", dayNumberVersion-1, err)
	}
	w := d.Writer()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := w.ExecContext(ctx, query, args...); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
	const at = "2026-11-03 08:00:00+00:00"
	exec(`INSERT INTO venues (id, public_id, name, currency, timezone, created_at, updated_at)
		VALUES (7, 'ven_TESTTEST', 'Corner Cafe', 'INR', 'Asia/Kolkata', ?, ?)`, at, at)
	order := func(id int, publicID string) {
		t.Helper()
		exec(`INSERT INTO orders (id, public_id, venue_id, channel, status, last_seq, opened_at, updated_at)
			VALUES (?, ?, 7, 'counter', 'open', 1, ?, ?)`, id, publicID, at, at)
	}
	order(1, "ord_BEFORE01")
	orders := func(stage string) {
		t.Helper()
		var n int
		if err := w.QueryRowContext(ctx, `SELECT count(*) FROM orders`).Scan(&n); err != nil || n < 1 {
			t.Errorf("%s: %d orders (%v)", stage, n, err)
		}
	}

	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("Up: %v", err)
	}
	orders("up")
	var number int64
	var day string
	if err := w.QueryRowContext(ctx, `SELECT day_number, trading_day FROM orders WHERE id = 1`).Scan(&number, &day); err != nil || number != 0 || day != "" {
		t.Errorf("an order from before numbers reads as %d on %q (%v)", number, day, err)
	}

	order(2, "ord_AFTER001")
	exec(`UPDATE orders SET day_number = 1, trading_day = '2026-11-03' WHERE id = 2`)
	order(3, "ord_AFTER002")
	refused := func(what, query string) {
		t.Helper()
		if _, err := w.ExecContext(ctx, query); err == nil {
			t.Errorf("%s was let through", what)
		}
	}
	refused("a second #0001 on one day", `UPDATE orders SET day_number = 1, trading_day = '2026-11-03' WHERE id = 3`)
	refused("a day that is not a date", `UPDATE orders SET day_number = 2, trading_day = '3 Nov' WHERE id = 3`)
	refused("a negative number", `UPDATE orders SET day_number = -1, trading_day = '2026-11-03' WHERE id = 3`)
	// The same number on another day is a different order's.
	exec(`UPDATE orders SET day_number = 1, trading_day = '2026-11-04' WHERE id = 3`)
	exec(`INSERT INTO order_numbers (venue_id, trading_day, last) VALUES (7, '2026-11-03', 1)`)
	refused("a counter at zero", `INSERT INTO order_numbers (venue_id, trading_day, last) VALUES (7, '2026-11-05', 0)`)

	if _, err := p.DownTo(ctx, dayNumberVersion-1); err != nil {
		t.Fatalf("Down: %v", err)
	}
	orders("down")
	var leftover int
	if err := w.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_schema WHERE name IN ('order_numbers', 'orders_day_number')`).Scan(&leftover); err != nil || leftover != 0 {
		t.Errorf("down left %d of the counter and its index (%v)", leftover, err)
	}
	var columns string
	if err := w.QueryRowContext(ctx, `SELECT group_concat(name) FROM pragma_table_info('orders')`).Scan(&columns); err != nil || strings.Contains(columns, "day_number") || strings.Contains(columns, "trading_day") {
		t.Errorf("down left the columns: %s (%v)", columns, err)
	}

	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("Up again: %v", err)
	}
	orders("up again")
}

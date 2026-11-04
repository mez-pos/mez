package db

import (
	"context"
	"testing"
)

// stationTicketsServedVersion is 00064_station_tickets_served.sql (ADR-452).
const stationTicketsServedVersion = 64

// TestTheServedTicketMigration: 00064 lets the ticket index keep a served
// ticket. Every row is carried over; a served ticket keeps when it went on
// the pass, and one with no such time is refused; going down puts a served
// ticket back on the pass; up again works.
func TestTheServedTicketMigration(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	p, err := d.migrationProvider()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.UpTo(ctx, stationTicketsServedVersion-1); err != nil {
		t.Fatalf("UpTo %d: %v", stationTicketsServedVersion-1, err)
	}
	w := d.Writer()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := w.ExecContext(ctx, query, args...); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
	const at, ready = "2026-11-04 08:00:00+00:00", "2026-11-04 08:09:00+00:00"
	exec(`INSERT INTO venues (id, public_id, name, currency, timezone, created_at, updated_at)
		VALUES (7, 'ven_TESTTEST', 'Corner Cafe', 'INR', 'Asia/Kolkata', ?, ?)`, at, at)
	exec(`INSERT INTO orders (id, public_id, venue_id, channel, status, last_seq, opened_at, updated_at)
		VALUES (1, 'ord_TESTTEST', 7, 'counter', 'open', 5, ?, ?)`, at, at)
	exec(`INSERT INTO station_tickets (order_id, ticket_seq, venue_id, station, status, sent_at, ready_at) VALUES
		(1, 3, 7, 'kitchen', 'fired', ?, NULL), (1, 5, 7, 'bar', 'ready', ?, ?)`, at, at, ready)

	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("Up: %v", err)
	}
	count := func(where string) int {
		t.Helper()
		var n int
		if err := w.QueryRowContext(ctx, `SELECT count(*) FROM station_tickets WHERE `+where).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if count(`status = 'fired' AND ticket_seq = 3`) != 1 || count(`status = 'ready' AND ticket_seq = 5 AND ready_at IS NOT NULL`) != 1 {
		t.Error("the rows did not come over as they were")
	}
	exec(`UPDATE station_tickets SET status = 'collected' WHERE ticket_seq = 5`)
	for _, q := range []string{
		`UPDATE station_tickets SET ready_at = NULL WHERE ticket_seq = 5`,
		`UPDATE station_tickets SET status = 'served' WHERE ticket_seq = 5`,
		`UPDATE station_tickets SET status = 'collected' WHERE ticket_seq = 3`,
	} {
		if _, err := w.ExecContext(ctx, q); err == nil {
			t.Errorf("%s was let through", q)
		}
	}

	if _, err := p.DownTo(ctx, stationTicketsServedVersion-1); err != nil {
		t.Fatalf("Down: %v", err)
	}
	if count(`status = 'ready' AND ticket_seq = 5`) != 1 || count(`1 = 1`) != 2 {
		t.Error("down: the served ticket is not back on the pass, or a row was lost")
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
	exec(`UPDATE station_tickets SET status = 'collected' WHERE ticket_seq = 5`)
}

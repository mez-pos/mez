package db

import (
	"context"
	"testing"
)

// stationFlowVersion is 00063_station_flow.sql (ADR-451).
const stationFlowVersion = 63

// TestTheStationFlowMigration: 00063 gives each station its flow. A station
// from before it has Preparing and readies its tickets by their button,
// and the one coded "bar" skips Preparing; anything but 0 or 1 is refused;
// going down drops both and keeps every station; up again works.
func TestTheStationFlowMigration(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	p, err := d.migrationProvider()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.UpTo(ctx, stationFlowVersion-1); err != nil {
		t.Fatalf("UpTo %d: %v", stationFlowVersion-1, err)
	}
	w := d.Writer()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := w.ExecContext(ctx, query, args...); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
	const at = "2026-11-04 08:00:00+00:00"
	exec(`INSERT INTO venues (id, public_id, name, currency, timezone, created_at, updated_at)
		VALUES (7, 'ven_TESTTEST', 'Corner Cafe', 'INR', 'Asia/Kolkata', ?, ?)`, at, at)
	for i, code := range []string{"kitchen", "bar", "barbecue"} {
		exec(`INSERT INTO stations (id, venue_id, code, name, sort_order, created_at, updated_at) VALUES (?, 7, ?, ?, ?, ?, ?)`,
			i+1, code, code, i, at, at)
	}

	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("Up: %v", err)
	}
	flow := func(id int) (bool, bool) {
		t.Helper()
		var skip, ready bool
		if err := w.QueryRowContext(ctx, `SELECT skip_preparing, ready_when_done FROM stations WHERE id = ?`, id).Scan(&skip, &ready); err != nil {
			t.Fatal(err)
		}
		return skip, ready
	}
	for _, c := range []struct {
		id          int
		skip, ready bool
	}{{1, false, false}, {2, true, false}, {3, false, false}} {
		if skip, ready := flow(c.id); skip != c.skip || ready != c.ready {
			t.Errorf("station %d reads skip %v and ready when done %v, want %v and %v", c.id, skip, ready, c.skip, c.ready)
		}
	}

	for _, q := range []string{
		`UPDATE stations SET skip_preparing = 2 WHERE id = 1`,
		`UPDATE stations SET ready_when_done = -1 WHERE id = 1`,
		`UPDATE stations SET ready_when_done = NULL WHERE id = 1`,
	} {
		if _, err := w.ExecContext(ctx, q); err == nil {
			t.Errorf("%s was let through", q)
		}
	}
	exec(`UPDATE stations SET ready_when_done = 1 WHERE id = 1`)

	if _, err := p.DownTo(ctx, stationFlowVersion-1); err != nil {
		t.Fatalf("Down: %v", err)
	}
	var n int
	if err := w.QueryRowContext(ctx, `SELECT count(*) FROM stations`).Scan(&n); err != nil || n != 3 {
		t.Errorf("down: %d stations (%v)", n, err)
	}
	if _, err := w.ExecContext(ctx, `SELECT skip_preparing FROM stations`); err == nil {
		t.Error("down kept skip_preparing")
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
	if skip, _ := flow(2); !skip {
		t.Error("up again, the bar has Preparing")
	}
}

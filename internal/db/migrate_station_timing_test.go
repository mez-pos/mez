package db

import (
	"context"
	"testing"
)

// stationTimingVersion is 00062_station_timing.sql (ADR-447).
const stationTimingVersion = 62

// TestTheStationTimingMigration: 00062 gives each station its own Waiting
// and Late minutes. A station from before it is a kitchen's, 8 and 15, and
// the one coded "bar" a bar's, 3 and 6; Waiting before a minute, Late not
// after Waiting and Late past four hours are refused, as kitchen.Timing
// refuses them; going down drops both and keeps every station; up again
// works.
func TestTheStationTimingMigration(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	p, err := d.migrationProvider()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.UpTo(ctx, stationTimingVersion-1); err != nil {
		t.Fatalf("UpTo %d: %v", stationTimingVersion-1, err)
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
	for i, code := range []string{"kitchen", "bar", "juice-bar"} {
		exec(`INSERT INTO stations (id, venue_id, code, name, sort_order, created_at, updated_at) VALUES (?, 7, ?, ?, ?, ?, ?)`,
			i+1, code, code, i, at, at)
	}

	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("Up: %v", err)
	}
	minutes := func(id int) (int64, int64) {
		t.Helper()
		var warn, late int64
		if err := w.QueryRowContext(ctx, `SELECT warn_minutes, late_minutes FROM stations WHERE id = ?`, id).Scan(&warn, &late); err != nil {
			t.Fatal(err)
		}
		return warn, late
	}
	for _, c := range []struct {
		id         int
		warn, late int64
	}{{1, 8, 15}, {2, 3, 6}, {3, 8, 15}} {
		if warn, late := minutes(c.id); warn != c.warn || late != c.late {
			t.Errorf("station %d reads %d and %d, want %d and %d", c.id, warn, late, c.warn, c.late)
		}
	}

	refused := func(what, query string) {
		t.Helper()
		if _, err := w.ExecContext(ctx, query); err == nil {
			t.Errorf("%s was let through", what)
		}
	}
	refused("Waiting at once", `UPDATE stations SET warn_minutes = 0 WHERE id = 1`)
	refused("Late with Waiting", `UPDATE stations SET late_minutes = 8 WHERE id = 1`)
	refused("Late before Waiting", `UPDATE stations SET warn_minutes = 20 WHERE id = 1`)
	refused("Late past four hours", `UPDATE stations SET late_minutes = 241 WHERE id = 1`)
	refused("minutes that are not whole", `UPDATE stations SET warn_minutes = 2.5 WHERE id = 1`)
	exec(`UPDATE stations SET warn_minutes = 1, late_minutes = 240 WHERE id = 1`)

	if _, err := p.DownTo(ctx, stationTimingVersion-1); err != nil {
		t.Fatalf("Down: %v", err)
	}
	var n int
	if err := w.QueryRowContext(ctx, `SELECT count(*) FROM stations`).Scan(&n); err != nil || n != 3 {
		t.Errorf("down: %d stations (%v)", n, err)
	}
	if _, err := w.ExecContext(ctx, `SELECT warn_minutes FROM stations`); err == nil {
		t.Error("down kept warn_minutes")
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
	if warn, late := minutes(2); warn != 3 || late != 6 {
		t.Errorf("up again, the bar reads %d and %d", warn, late)
	}
}

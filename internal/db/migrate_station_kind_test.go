package db

import (
	"context"
	"testing"
)

// stationKindVersion is 00065_station_kind.sql (ADR-453).
const stationKindVersion = 65

// TestTheStationKindMigration: 00065 gives each station its kind. A station
// from before is a prep station; a kind but prep or expo is refused; going
// down drops it and keeps every station; up again works.
func TestTheStationKindMigration(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	p, err := d.migrationProvider()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.UpTo(ctx, stationKindVersion-1); err != nil {
		t.Fatalf("UpTo %d: %v", stationKindVersion-1, err)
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
	exec(`INSERT INTO stations (id, venue_id, code, name, sort_order, created_at, updated_at) VALUES (1, 7, 'kitchen', 'Kitchen', 0, ?, ?)`, at, at)

	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("Up: %v", err)
	}
	var kind string
	if err := w.QueryRowContext(ctx, `SELECT kind FROM stations WHERE id = 1`).Scan(&kind); err != nil || kind != "prep" {
		t.Errorf("a station from before is %q (%v), want prep", kind, err)
	}
	exec(`UPDATE stations SET kind = 'expo' WHERE id = 1`)
	for _, q := range []string{`UPDATE stations SET kind = 'Expo' WHERE id = 1`, `UPDATE stations SET kind = '' WHERE id = 1`} {
		if _, err := w.ExecContext(ctx, q); err == nil {
			t.Errorf("%s was let through", q)
		}
	}

	if _, err := p.DownTo(ctx, stationKindVersion-1); err != nil {
		t.Fatalf("Down: %v", err)
	}
	if _, err := w.ExecContext(ctx, `SELECT kind FROM stations`); err == nil {
		t.Error("down kept kind")
	}
	var n int
	if err := w.QueryRowContext(ctx, `SELECT count(*) FROM stations`).Scan(&n); err != nil || n != 1 {
		t.Errorf("down: %d stations (%v)", n, err)
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
}

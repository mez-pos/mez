package db

import (
	"context"
	"testing"
)

// Migration 00075 gives a guest's round what the guest wrote on it (ADR-600).
// A round from before comes through with none, a note that is not JSON is
// refused, and going down takes the column away and keeps the round.
func TestTheRoundNotesMigration(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	provider, err := d.migrationProvider()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(ctx, 74); err != nil {
		t.Fatalf("migrating to 74: %v", err)
	}
	const at = "'2026-11-23 04:00:00+00:00'"
	exec := func(stmt string) error {
		_, err := d.Writer().ExecContext(ctx, stmt)
		return err
	}
	for _, stmt := range []string{
		`INSERT INTO venues (id, public_id, name, currency, timezone, created_at, updated_at)
		 VALUES (1, 'ven_ROUNDNT1', 'Venue', 'INR', 'Asia/Kolkata', ` + at + `, ` + at + `)`,
		`INSERT INTO areas (id, venue_id, name, created_at, updated_at) VALUES (1, 1, 'Floor', ` + at + `, ` + at + `)`,
		`INSERT INTO tables (id, venue_id, area_id, name, seats, shape, x, y, created_at, updated_at)
		 VALUES (4, 1, 1, 'T4', 4, 'square', 0, 0, ` + at + `, ` + at + `)`,
		`INSERT INTO guest_rounds (id, public_id, venue_id, table_id, status, lines, subtotal_minor, currency,
		                           idempotency_key, fingerprint, created_at)
		 VALUES (1, 'rnd_ASKED001', 1, 4, 'waiting', '[]', 6000, 'INR', 'k1', 'f1', ` + at + `)`,
	} {
		if err := exec(stmt); err != nil {
			t.Fatalf("seeding: %v\n%s", err, stmt)
		}
	}

	if _, err := provider.UpTo(ctx, 75); err != nil {
		t.Fatalf("migrating to 75: %v", err)
	}
	var notes string
	if err := d.Writer().QueryRowContext(ctx, `SELECT notes FROM guest_rounds WHERE id = 1`).Scan(&notes); err != nil || notes != "" {
		t.Errorf("a round from before: notes %q, %v; want none", notes, err)
	}
	for _, c := range []struct {
		set string
		ok  bool
	}{
		{`notes = '{"lines":["no onions"],"order":"a birthday"}'`, true},
		{`notes = ''`, true},
		{`notes = 'no onions'`, false}, // not JSON
		{`notes = NULL`, false},
	} {
		err := exec(`UPDATE guest_rounds SET ` + c.set + ` WHERE id = 1`)
		if (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.set, err, c.ok)
		}
	}

	if _, err := provider.DownTo(ctx, 74); err != nil {
		t.Fatalf("going down to 74: %v", err)
	}
	var n int
	if err := d.Writer().QueryRowContext(ctx, `SELECT count(*) FROM pragma_table_info('guest_rounds') WHERE name = 'notes'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("after going down: notes columns %d, %v", n, err)
	}
	if err := d.Writer().QueryRowContext(ctx, `SELECT count(*) FROM guest_rounds`).Scan(&n); err != nil || n != 1 {
		t.Errorf("after going down: %d rounds, %v; want the one", n, err)
	}
}

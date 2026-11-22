package db

import (
	"context"
	"database/sql"
	"testing"
)

// Migration 00074 gives a print job where a kitchen ticket's head ends and
// whether it may have printed already (ADR-591). A job from before comes
// through with neither, a head's end past the bytes or a mark that is not
// 0 or 1 is refused, and going down takes both away.
func TestThePrintJobMarksMigration(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	provider, err := d.migrationProvider()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(ctx, 73); err != nil {
		t.Fatalf("migrating to 73: %v", err)
	}
	const at = "'2026-11-23 04:00:00+00:00'"
	exec := func(stmt string) error {
		_, err := d.Writer().ExecContext(ctx, stmt)
		return err
	}
	for _, stmt := range []string{
		`INSERT INTO venues (id, public_id, name, currency, timezone, created_at, updated_at)
		 VALUES (1, 'ven_PRINTMRK1', 'Venue', 'INR', 'Asia/Kolkata', ` + at + `, ` + at + `)`,
		`INSERT INTO printers (id, venue_id, name, transport, address, active, created_at, updated_at)
		 VALUES (1, 1, 'Kitchen', 'tcp', '192.168.1.51', 1, ` + at + `, ` + at + `)`,
		`INSERT INTO print_jobs (id, venue_id, printer_id, kind, label, payload, state, next_attempt_at, created_at, updated_at, station)
		 VALUES (1, 1, 1, 'kitchen', 'Kitchen ticket, T4', x'0102030405', 'failed', ` + at + `, ` + at + `, ` + at + `, 'kitchen')`,
	} {
		if err := exec(stmt); err != nil {
			t.Fatalf("seeding: %v\n%s", err, stmt)
		}
	}

	if _, err := provider.UpTo(ctx, 74); err != nil {
		t.Fatalf("migrating to 74: %v", err)
	}
	var head sql.NullInt64
	var maybe int64
	if err := d.Writer().QueryRowContext(ctx, `SELECT head_end, maybe_printed FROM print_jobs WHERE id = 1`).Scan(&head, &maybe); err != nil {
		t.Fatal(err)
	}
	if head.Valid || maybe != 0 {
		t.Errorf("a job from before: head_end %v, maybe_printed %d; want none and 0", head, maybe)
	}
	for _, c := range []struct {
		set string
		ok  bool
	}{
		{"head_end = 3", true},
		{"head_end = 5", true},
		{"head_end = 6", false}, // past its bytes
		{"head_end = 0", false},
		{"maybe_printed = 1", true},
		{"maybe_printed = 2", false},
	} {
		err := exec(`UPDATE print_jobs SET ` + c.set + ` WHERE id = 1`)
		if (err == nil) != c.ok {
			t.Errorf("SET %s: err = %v, want ok %v", c.set, err, c.ok)
		}
	}

	if _, err := provider.DownTo(ctx, 73); err != nil {
		t.Fatalf("migrating down to 73: %v", err)
	}
	if err := exec(`UPDATE print_jobs SET head_end = 3 WHERE id = 1`); err == nil {
		t.Error("head_end is still there after going down")
	}
	var label string
	if err := d.Writer().QueryRowContext(ctx, `SELECT label FROM print_jobs WHERE id = 1`).Scan(&label); err != nil || label != "Kitchen ticket, T4" {
		t.Errorf("the job after going down: %q, %v", label, err)
	}
}

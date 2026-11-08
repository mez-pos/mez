package db

import (
	"context"
	"strconv"
	"testing"
)

// Migration 00070 builds print_jobs again for a sixth state, cancelled
// (ADR-508). Every job must come through as it was, but two kinds: a job a
// person cancelled, which was dead, and a test page not printed on a printer
// already retired, which is what the setup wizard left lighting "Not
// printed" (SET-14). Going down, a cancelled job is dead again.
func TestThePrintJobCancelledMigration(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	provider, err := d.migrationProvider()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(ctx, 69); err != nil {
		t.Fatalf("migrating to 69: %v", err)
	}
	const at = "'2026-11-08 04:00:00+00:00'"
	exec := func(stmt string) error {
		_, err := d.Writer().ExecContext(ctx, stmt)
		return err
	}
	job := func(id int, printer, kind, state, lastError string) string {
		return `INSERT INTO print_jobs (id, venue_id, printer_id, kind, label, payload, state, next_attempt_at, last_error, created_at, updated_at, done_at, station)
		 VALUES (` + strconv.Itoa(id) + `, 1, ` + printer + `, '` + kind + `', 'Job', x'01', '` + state + `', ` + at + `, '` + lastError + `', ` + at + `, ` + at + `, ` +
			map[bool]string{true: at, false: "NULL"}[state == "done"] + `, 'bar')`
	}
	for _, stmt := range []string{
		`INSERT INTO venues (id, public_id, name, currency, timezone, created_at, updated_at)
		 VALUES (1, 'ven_PRINTJOB1', 'Venue', 'INR', 'Asia/Kolkata', ` + at + `, ` + at + `)`,
		`INSERT INTO printers (id, venue_id, name, transport, address, active, created_at, updated_at)
		 VALUES (1, 1, 'Counter', 'tcp', '192.168.1.50', 1, ` + at + `, ` + at + `)`,
		`INSERT INTO printers (id, venue_id, name, transport, address, active, created_at, updated_at)
		 VALUES (2, 1, 'Receipt printer 2', 'tcp', '10.255.255.1', 0, ` + at + `, ` + at + `)`,
		job(1, "1", "receipt", "dead", "cancelled by Asha"),
		job(2, "2", "test", "dead", `printer "Receipt printer 2" has been retired: will not succeed on a retry`),
		job(3, "2", "test", "failed", "Could not reach the printer"),
		job(4, "1", "test", "dead", "Could not reach the printer"),
		job(5, "2", "receipt", "dead", `printer "Receipt printer 2" has been retired: will not succeed on a retry`),
		job(6, "1", "receipt", "done", ""),
		job(7, "NULL", "z_report", "dead", "no printer is set up for this"),
		job(8, "2", "test", "done", ""),
	} {
		if err := exec(stmt); err != nil {
			t.Fatalf("seeding: %v\n%s", err, stmt)
		}
	}

	if _, err := provider.UpTo(ctx, 70); err != nil {
		t.Fatalf("migrating to 70: %v", err)
	}
	want := map[int][2]string{
		1: {"cancelled", "cancelled by Asha"},
		2: {"cancelled", "the printer was retired"},
		3: {"cancelled", "the printer was retired"},
		4: {"dead", "Could not reach the printer"}, // its printer is in service: a person decides
		5: {"dead", `printer "Receipt printer 2" has been retired: will not succeed on a retry`},
		6: {"done", ""},
		7: {"dead", "no printer is set up for this"},
		8: {"done", ""},
	}
	check := func(when string, want map[int][2]string) {
		t.Helper()
		rows, err := d.Writer().QueryContext(ctx, `SELECT id, state, last_error, station FROM print_jobs ORDER BY id`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		n := 0
		for rows.Next() {
			var (
				id                  int
				state, why, station string
			)
			if err := rows.Scan(&id, &state, &why, &station); err != nil {
				t.Fatal(err)
			}
			n++
			if got := [2]string{state, why}; got != want[id] || station != "bar" {
				t.Errorf("%s, job %d: %v at %q, want %v", when, id, got, station, want[id])
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		if n != len(want) {
			t.Errorf("%s: %d jobs, want %d", when, n, len(want))
		}
	}
	check("up", want)
	if err := exec(job(9, "1", "receipt", "cancelled", "cancelled by Ravi")); err != nil {
		t.Errorf("a cancelled job after the migration: %v", err)
	}
	if err := exec(job(10, "1", "receipt", "lost", "")); err == nil {
		t.Error("a state the queue does not know was taken")
	}

	if _, err := provider.DownTo(ctx, 69); err != nil {
		t.Fatalf("migrating down to 69: %v", err)
	}
	down := map[int][2]string{}
	for id, w := range want {
		if w[0] == "cancelled" {
			w[0] = "dead"
		}
		down[id] = w
	}
	down[9] = [2]string{"dead", "cancelled by Ravi"}
	check("down", down)
}

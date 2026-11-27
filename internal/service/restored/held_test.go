package restored

import (
	"context"
	"testing"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/domain/printjob"
)

// job puts a print job on the venue's queue in a state, with no printer.
func job(t *testing.T, d *db.DB, venueID int64, state, lastError string) {
	t.Helper()
	exec(t, d, `INSERT INTO print_jobs (venue_id, kind, label, payload, state, next_attempt_at, last_error, created_at, updated_at, done_at)
		VALUES (?, 'kitchen', ?, x'1b40', ?, ?, ?, ?, ?, CASE WHEN ? = 'done' THEN ? END)`,
		venueID, "Ticket "+state, state, at, lastError, at, at, state, at)
}

// TestARestoreHoldsThePrintJobsNotPrinted (EO-16, ADR-692): at each venue,
// what the backup holds as waiting, being sent or failing is held, given up
// on with the restore's reason and marked as maybe printed; what printed,
// was given up on for its own reason, or was let go is left as it is, and
// so is a test page. The restore counts them, and the tills are told.
func TestARestoreHoldsThePrintJobsNotPrinted(t *testing.T) {
	ctx := context.Background()
	d := newDB(t)
	venue(t, d, 1, "Saffron Lane Cafe", nil)
	venue(t, d, 2, "Second Venue", nil)
	for _, s := range []string{"queued", "printing", "failed", "done", "cancelled"} {
		job(t, d, 1, s, "")
	}
	job(t, d, 1, "dead", "Could not reach the printer")
	job(t, d, 2, "queued", "")
	// A test page waiting is left to print: twice is a slip of paper.
	exec(t, d, `INSERT INTO print_jobs (venue_id, kind, label, payload, state, next_attempt_at, created_at, updated_at)
		VALUES (1, 'test', 'Test page', x'1b40', 'queued', ?, ?, ?)`, at, at, at)

	got, err := NewSeries(ctx, d, at, backup)
	if err != nil {
		t.Fatal(err)
	}
	held := map[string]int64{}
	for _, r := range got {
		held[r.Venue] = r.HeldJobs
	}
	if held["Saffron Lane Cafe"] != 3 || held["Second Venue"] != 1 {
		t.Errorf("held %v", held)
	}
	rows, err := d.Writer().QueryContext(ctx, `SELECT label, state, last_error, maybe_printed FROM print_jobs WHERE venue_id = 1 ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	want := map[string][3]any{
		"Ticket queued":    {"dead", printjob.HeldByRestore, int64(1)},
		"Ticket printing":  {"dead", printjob.HeldByRestore, int64(1)},
		"Ticket failed":    {"dead", printjob.HeldByRestore, int64(1)},
		"Ticket done":      {"done", "", int64(0)},
		"Ticket cancelled": {"cancelled", "", int64(0)},
		"Ticket dead":      {"dead", "Could not reach the printer", int64(0)},
		"Test page":        {"queued", "", int64(0)},
	}
	for rows.Next() {
		var label, state, reason string
		var maybe int64
		if err := rows.Scan(&label, &state, &reason, &maybe); err != nil {
			t.Fatal(err)
		}
		if w := want[label]; w[0] != state || w[1] != reason || w[2] != maybe {
			t.Errorf("%s: %s, %q, %d; want %v", label, state, reason, maybe, w)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if v, err := d.Queries().PrintVersion(ctx, 1); err != nil || v < 1 {
		t.Errorf("the tills were not told: version %d, %v", v, err)
	}
}

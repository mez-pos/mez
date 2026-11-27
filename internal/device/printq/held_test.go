package printq

import (
	"bytes"
	"context"
	"testing"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/device/escpos"
	"github.com/mez-pos/mez/internal/domain/printjob"
)

// TestAJobHeldByARestoreWaitsForAPerson (EO-16, ADR-692): a ticket the
// backup held as not printed is held by the restore. The queue never sends
// it by itself, nor does it hold back the printer's later jobs; a person's
// Retry prints it headed REPEAT, as one that may have printed already.
func TestAJobHeldByARestoreWaitsForAPerson(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	id, data, _ := f.ticket(t, "T4")
	var n int64
	err := f.db.WriteTx(ctx, func(q *gen.Queries) error {
		var err error
		n, err = q.HoldPrintJobsFromBefore(ctx, gen.HoldPrintJobsFromBeforeParams{
			Reason: printjob.HeldByRestore, Now: f.clock.Now(), VenueID: 1,
		})
		return err
	})
	if err != nil || n != 1 {
		t.Fatalf("held %d, %v", n, err)
	}
	f.pass(t)
	if got := f.fake.sent("bar"); len(got) != 0 {
		t.Fatalf("a held job printed by itself: %d sends", len(got))
	}
	if j := f.job(t, id); j.State != string(printjob.Dead) || j.LastError != printjob.HeldByRestore || j.MaybePrinted != 1 {
		t.Fatalf("the held job: %+v", j)
	}

	// A ticket sent after the restore prints at once, the held one left.
	_, later, _ := f.ticket(t, "T5")
	f.pass(t)
	if got := f.fake.sent("bar"); len(got) != 1 || !bytes.Equal(got[0], later) {
		t.Fatalf("the ticket after the restore: %d sends", len(got))
	}

	if err := f.q.Retry(ctx, 1, id); err != nil {
		t.Fatal(err)
	}
	f.pass(t)
	got := f.fake.sent("bar")
	if len(got) != 2 || !bytes.Equal(got[1], joined(escpos.RepeatBanner(true, 48), data)) {
		t.Fatalf("a held ticket printed by a person is not headed REPEAT, its own bytes after")
	}
	if j := f.job(t, id); j.State != string(printjob.Done) || j.LastError != "" {
		t.Errorf("printed: %+v", j)
	}
}

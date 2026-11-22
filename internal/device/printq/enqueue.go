package printq

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/printjob"
)

// Job is something to print.
type Job struct {
	VenueID   int64
	PrinterID int64 // 0: the venue has no printer for this; the job is kept dead
	Kind      printjob.Kind
	Label     string // what staff read on the queue
	Payload   []byte // the ESC/POS bytes, from escpos
	OrderID   int64  // with EventSeq, what caused it; 0 when no order did
	EventSeq  int64
	Station   string // a kitchen ticket's station, so a retry can find its printer
	// Fail keeps the job dead from the start with this reason: something that
	// could not be laid out is still on the queue for a person, never lost.
	Fail string
	// HeadEnd is where a kitchen ticket's head ends in Payload
	// (escpos.KitchenTicket.LayoutMarked): printed well after it was queued,
	// it says so there (ADR-591). 0 for any other job.
	HeadEnd int
}

// NoPrinter is the error a job with no printer is kept with.
const NoPrinter = "no printer is set up for this; set one up and retry"

// ErrInvalidJob means a job that could never print: no bytes, an unknown
// kind, no label.
var ErrInvalidJob = errors.New("printq: invalid job")

// EnqueueTx writes a job inside a transaction the caller holds, so a job is
// written with the event that causes it or not at all (Task 5b). It returns
// the job's id. Call Wake once the transaction commits.
func EnqueueTx(ctx context.Context, tx *gen.Queries, j Job, now time.Time) (int64, error) {
	if err := j.check(); err != nil {
		return 0, err
	}
	now = now.UTC()
	params := gen.CreatePrintJobParams{
		VenueID: j.VenueID, Kind: string(j.Kind), Label: j.Label, Payload: j.Payload,
		State: string(printjob.Queued), NextAttemptAt: now, CreatedAt: now, UpdatedAt: now,
	}
	if j.PrinterID != 0 {
		params.PrinterID = sql.NullInt64{Int64: j.PrinterID, Valid: true}
	} else {
		params.State, params.LastError = string(printjob.Dead), NoPrinter
	}
	if j.Fail != "" {
		params.State, params.LastError = string(printjob.Dead), j.Fail
	}
	if j.OrderID != 0 {
		params.OrderID = sql.NullInt64{Int64: j.OrderID, Valid: true}
		params.EventSeq = sql.NullInt64{Int64: j.EventSeq, Valid: true}
	}
	params.Station = j.Station
	if j.HeadEnd > 0 {
		params.HeadEnd = sql.NullInt64{Int64: int64(j.HeadEnd), Valid: true}
	}
	id, err := tx.CreatePrintJob(ctx, params)
	if err != nil {
		return 0, fmt.Errorf("printq: queueing %q: %w", j.Label, err)
	}
	if err := tx.BumpPrintVersion(ctx, j.VenueID); err != nil {
		return 0, fmt.Errorf("printq: %w", err)
	}
	return id, nil
}

// Enqueue writes a job in a transaction of its own and wakes the worker:
// for a job no event causes, such as a test page.
func (q *Queue) Enqueue(ctx context.Context, j Job) (int64, error) {
	var id int64
	err := q.db.WriteTx(ctx, func(tx *gen.Queries) error {
		var err error
		id, err = EnqueueTx(ctx, tx, j, q.clock.Now())
		return err
	})
	if err != nil {
		return 0, err
	}
	q.Wake()
	q.changed(j.VenueID)
	return id, nil
}

// EnqueueTestPage writes a test page as Enqueue does, and in the same
// transaction lets go of its printer's earlier test pages not printed
// (Superseded): the new one stands for them, and is never left without
// them and without itself (SET-38).
func (q *Queue) EnqueueTestPage(ctx context.Context, j Job) (int64, error) {
	if j.Kind != printjob.Test {
		return 0, fmt.Errorf("%w: a test page of kind %q", ErrInvalidJob, j.Kind)
	}
	var id int64
	err := q.db.WriteTx(ctx, func(tx *gen.Queries) error {
		now := q.clock.Now()
		if err := Superseded(ctx, tx, j.VenueID, j.PrinterID, now.UTC()); err != nil {
			return err
		}
		var err error
		id, err = EnqueueTx(ctx, tx, j, now)
		return err
	})
	if err != nil {
		return 0, err
	}
	q.Wake()
	q.changed(j.VenueID)
	return id, nil
}

func (j Job) check() error {
	switch {
	case len(j.Payload) == 0:
		return fmt.Errorf("%w: nothing to print", ErrInvalidJob)
	case strings.TrimSpace(j.Label) == "":
		return fmt.Errorf("%w: no label", ErrInvalidJob)
	case j.VenueID == 0:
		return fmt.Errorf("%w: no venue", ErrInvalidJob)
	case (j.OrderID == 0) != (j.EventSeq == 0):
		return fmt.Errorf("%w: an order needs the event that caused the job", ErrInvalidJob)
	case j.HeadEnd < 0 || j.HeadEnd > len(j.Payload):
		return fmt.Errorf("%w: a head ending at %d of %d bytes", ErrInvalidJob, j.HeadEnd, len(j.Payload))
	}
	for _, k := range printjob.Kinds() {
		if k == j.Kind {
			return nil
		}
	}
	return fmt.Errorf("%w: kind %q", ErrInvalidJob, j.Kind)
}

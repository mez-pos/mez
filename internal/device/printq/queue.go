// Package printq is the durable print queue (phase 07, Task 5, ADR-080):
// jobs in SQLite, a worker that sends each to its printer, and the retries,
// backoff and dead letters printjob decides.
//
// A job survives anything short of losing the database: a printer that is
// off, a jam, a restart mid-send. What it prints is fixed when it is queued,
// as ESC/POS bytes, so a retry at 21:10 prints what 19:40 would have.
package printq

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"time"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/printjob"
)

// Clock is where the queue gets the time. Tests fix it.
type Clock interface{ Now() time.Time }

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

// Options configure a Queue. DB is required.
type Options struct {
	DB  *db.DB
	Log *slog.Logger
	// Clock defaults to the system clock.
	Clock Clock
	// Transports send bytes, by printers.transport. Defaults to TCP and, on
	// Windows, the spooler.
	Transports map[string]Transport
	// Poll is how often the worker looks for due jobs when nothing wakes
	// it: the backoff's resolution. Defaults to one second.
	Poll time.Duration
	// SendTimeout bounds one send. Defaults to fifteen seconds.
	SendTimeout time.Duration
	// OnChange is told a venue's jobs moved, after the change commits: the
	// stream's nudge (hub.Notify). Optional.
	OnChange func(venueID int64)
}

// Queue is the print queue and its worker. Start it once; Close stops it
// and waits for sends in flight.
type Queue struct {
	db          *db.DB
	log         *slog.Logger
	clock       Clock
	transports  map[string]Transport
	poll        time.Duration
	sendTimeout time.Duration
	onChange    func(venueID int64)

	wake     chan struct{}
	cancel   context.CancelFunc
	loopDone chan struct{}
	sends    sync.WaitGroup
	mu       sync.Mutex
	started  bool
	closed   bool
	// inFlight is every job this process is sending now, and its printer,
	// so that the sweep for stuck jobs (ADR-376) never requeues one that is
	// still going, and a printer is not asked whether it answers while it
	// prints (ADR-590).
	inFlight map[int64]int64
	// silent is each printer whose last send it did not answer, by id: it
	// is asked every probeEvery whether it answers now (ADR-590). Kept in
	// memory: after a restart a printer's jobs keep their backoff until a
	// send fails at its door again.
	silent map[int64]silentPrinter
	// broughtForward is each printer whose jobs were made due because it
	// answered: if that try fails at its door too, the job waits out its
	// own backoff before the printer is asked again.
	broughtForward map[int64]bool
	// zones is each venue time zone read, by name, for a late ticket's
	// times (ADR-591).
	zones map[string]*time.Location
	// printed is whether each printer took its last send this run, by id:
	// health's word of the printers (ADR-702, standing.go), under wordsMu
	// and not mu, so health never waits on the database.
	wordsMu sync.Mutex
	printed map[int64]bool
}

// stuckAfter is how long a job may sit in printing before the sweep takes
// it back: longer than any send, the spooler's 45 seconds included, so a
// slow printer is never printed on twice by it.
const stuckAfter = 2 * time.Minute

// probeEvery is how often a printer that did not answer is asked whether it
// answers now, and probeTimeout how long it is given to: a printer switched
// back on prints its waiting tickets within a few seconds, not at the end
// of a backoff that can reach five minutes (EK-7, ADR-590).
const (
	probeEvery   = 3 * time.Second
	probeTimeout = 2 * time.Second
)

// New builds a queue. It does not start the worker.
func New(o Options) (*Queue, error) {
	if o.DB == nil {
		return nil, errors.New("printq: no database")
	}
	q := &Queue{
		db: o.DB, log: o.Log, clock: o.Clock, transports: o.Transports, inFlight: map[int64]int64{},
		poll: o.Poll, sendTimeout: o.SendTimeout, onChange: o.OnChange, wake: make(chan struct{}, 1),
		silent: map[int64]silentPrinter{}, broughtForward: map[int64]bool{}, zones: map[string]*time.Location{},
		printed: map[int64]bool{},
	}
	if q.log == nil {
		q.log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if q.clock == nil {
		q.clock = systemClock{}
	}
	if q.transports == nil {
		q.transports = DefaultTransports()
	}
	if q.poll <= 0 {
		q.poll = time.Second
	}
	if q.sendTimeout <= 0 {
		q.sendTimeout = 15 * time.Second
	}
	return q, nil
}

// Start puts back any job a crash left printing, then runs the worker until
// Close.
func (q *Queue) Start(ctx context.Context) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.started || q.closed {
		return errors.New("printq: already started or closed")
	}
	n, err := q.requeueStale(ctx)
	if err != nil {
		return err
	}
	if n > 0 {
		q.log.Warn("print jobs requeued after a stop mid-send", "jobs", n)
	}
	loopCtx, cancel := context.WithCancel(context.Background())
	q.cancel, q.loopDone, q.started = cancel, make(chan struct{}), true
	go q.loop(loopCtx)
	return nil
}

// Close stops the worker and waits for sends in flight, or for ctx. A send
// cut short leaves its job printing, which the next Start puts back.
func (q *Queue) Close(ctx context.Context) error {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return nil
	}
	q.closed = true
	started := q.started
	q.mu.Unlock()
	if !started {
		return nil
	}
	q.cancel()
	done := make(chan struct{})
	go func() {
		<-q.loopDone
		q.sends.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("printq: closing: %w", ctx.Err())
	}
}

// Wake asks the worker to look for due jobs now rather than at its next
// poll: after an enqueue, so a receipt prints as the guest pays.
func (q *Queue) Wake() {
	select {
	case q.wake <- struct{}{}:
	default: // a wake is already pending
	}
}

func (q *Queue) loop(ctx context.Context) {
	defer close(q.loopDone)
	ticker := time.NewTicker(q.poll)
	defer ticker.Stop()
	var lastSaid time.Time
	for {
		if err := q.requeueStuck(ctx); err != nil && ctx.Err() == nil {
			q.log.Warn("print queue: looking for stuck jobs", "error", err)
		}
		if err := q.dispatch(ctx); err != nil && ctx.Err() == nil {
			// Once a minute and not once a second: a database that stays
			// unreadable says the same thing at every poll.
			if now := q.clock.Now(); now.Sub(lastSaid) >= time.Minute {
				q.log.Error("print queue: reading due jobs", "error", err)
				lastSaid = now
			}
		}
		q.probe(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-q.wake:
		}
	}
}

// dispatch claims every due job, at most one per printer, and sends each in
// its own goroutine: one jammed printer does not hold up another.
func (q *Queue) dispatch(ctx context.Context) error {
	due, err := q.db.Queries().DuePrintJobs(ctx, q.clock.Now().UTC())
	if err != nil {
		return err
	}
	for _, job := range due {
		claimed, err := q.claim(ctx, job)
		if err != nil {
			return err
		}
		if !claimed {
			continue
		}
		q.sends.Add(1)
		q.flying(job.ID, job.PrinterID.Int64, true)
		go func() {
			defer q.sends.Done()
			defer q.flying(job.ID, job.PrinterID.Int64, false)
			q.send(ctx, job)
		}()
	}
	return nil
}

func (q *Queue) claim(ctx context.Context, job gen.DuePrintJobsRow) (bool, error) {
	if _, err := printjob.Transition(printjob.State(job.State), printjob.Printing); err != nil {
		return false, err
	}
	var n int64
	err := q.db.WriteTx(ctx, func(tx *gen.Queries) error {
		var err error
		n, err = tx.ClaimPrintJob(ctx, gen.ClaimPrintJobParams{Now: q.clock.Now().UTC(), ID: job.ID, FromState: job.State})
		if err != nil || n != 1 {
			return err
		}
		return tx.BumpPrintVersion(ctx, job.VenueID)
	})
	if err != nil {
		return false, fmt.Errorf("claiming print job %d: %w", job.ID, err)
	}
	if n == 1 {
		q.changed(job.VenueID)
	}
	return n == 1, nil
}

// changed tells OnChange a venue's jobs moved.
func (q *Queue) changed(venueID int64) {
	if q.onChange != nil {
		q.onChange(venueID)
	}
}

// send makes one attempt and records how it went.
// finishWithRetries records a send's outcome, trying again on a writer that
// is busy: a job left printing because its outcome was not written blocks
// every later job for its printer until the next start, so a moment's wait
// is worth more than the moment.
func (q *Queue) finishWithRetries(ctx context.Context, venueID, jobID int64, out printjob.Outcome) (printjob.State, error) {
	var err error
	for attempt := 0; attempt < finishAttempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return "", err
			case <-time.After(finishPause):
			}
		}
		var recorded printjob.State
		if recorded, err = q.finish(ctx, venueID, jobID, out); err == nil {
			return recorded, nil
		}
	}
	return "", err
}

// finishAttempts and finishPause are how often, and how far apart, a send's
// outcome is tried to be recorded.
const (
	finishAttempts = 3
	finishPause    = 700 * time.Millisecond
)

func (q *Queue) send(ctx context.Context, job gen.DuePrintJobsRow) {
	attempt := int(job.Attempts) + 1 // claiming counted it
	err := q.transmit(ctx, job)
	if err != nil && ctx.Err() != nil {
		return // cut short by shutdown: the job stays printing, and Start puts it back
	}
	// Recorded even if shutdown began after the bytes went: a printed job
	// left printing would print again on the next start.
	record, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	out := printjob.After(attempt, err, q.clock.Now().UTC())
	if err != nil {
		out.Error = Reason(err) // the detail goes to the log below, not to the screens
	}
	recorded, ferr := q.finishWithRetries(record, job.VenueID, job.ID, out)
	if ferr != nil {
		// Left printing, which nothing puts back until the next start: the
		// printer stops until then. Said at Error, which reaches the event
		// log, since someone must restart mez to mend it.
		q.log.Error("print queue: recording a send failed; this printer's jobs wait for a restart", "job_id", job.ID, "printer", job.PrinterName, "error", ferr)
		if job.PrinterID.Valid {
			// Whatever the bytes did, the printer prints nothing more until then.
			q.said(job.PrinterID.Int64, job.PrinterActive, false)
		}
		return
	}
	// Once recorded, so a printer asked and answering finds its job failed and waiting.
	q.heard(job, err, out, recorded)
	q.changed(job.VenueID)
	attrs := []any{"job_id", job.ID, "venue_id", job.VenueID, "printer", job.PrinterName, "kind", job.Kind, "attempt", attempt}
	switch recorded {
	case printjob.Cancelled:
		q.log.Info("test page not printed, let go for the newer one", append(attrs, "error", err)...)
		// The newer test page waits behind this one no more.
		q.Wake()
	case printjob.Failed:
		q.log.Warn("print job failed, will retry", append(attrs, "error", err, "retry_at", out.Next)...)
	case printjob.Dead:
		q.log.Error("print job dead, needs a person", append(attrs, "error", err)...)
	default:
		q.log.Info("printed", attrs...)
		// The printer's next job may be waiting behind this one.
		q.Wake()
	}
}

func (q *Queue) transmit(ctx context.Context, job gen.DuePrintJobsRow) error {
	if !job.PrinterActive {
		return shown(permanent{RetiredReason(job.PrinterName)})
	}
	t, ok := q.transports[job.Transport]
	if !ok {
		return shown(fmt.Errorf("no %q transport in this build: %w", job.Transport, printjob.ErrPermanent))
	}
	sendCtx, cancel := context.WithTimeout(ctx, q.sendTimeout)
	defer cancel()
	return t.Send(sendCtx, job.Address, q.printable(job))
}

// finish records a send's outcome, and returns the state the job is left
// in: the outcome's, or Cancelled for a test page that failed with a newer
// one for its printer waiting, let go in the same transaction so that its
// retries do not hold the newer one back (SET-38, LetGoSupersededTest).
func (q *Queue) finish(ctx context.Context, venueID, id int64, out printjob.Outcome) (printjob.State, error) {
	if _, err := printjob.Transition(printjob.Printing, out.State); err != nil {
		return "", err
	}
	now := q.clock.Now().UTC()
	params := gen.FinishPrintJobParams{State: string(out.State), NextAttemptAt: now, LastError: out.Error, Now: now, ID: id}
	if out.State == printjob.Failed {
		params.NextAttemptAt = out.Next
	}
	if out.State == printjob.Done {
		params.DoneAt = sql.NullTime{Time: now, Valid: true}
	}
	recorded := out.State
	err := q.db.WriteTx(ctx, func(tx *gen.Queries) error {
		recorded = out.State
		n, err := tx.FinishPrintJob(ctx, params)
		if err == nil && n != 1 {
			err = fmt.Errorf("print job %d was no longer printing", id)
		}
		if err != nil {
			return err
		}
		if out.State == printjob.Failed {
			let, err := tx.LetGoSupersededTest(ctx, gen.LetGoSupersededTestParams{Reason: LetGoSuperseded, Now: now, ID: id})
			if err != nil {
				return fmt.Errorf("letting go of test page %d: %w", id, err)
			}
			if let == 1 {
				recorded = printjob.Cancelled
			}
		}
		return tx.BumpPrintVersion(ctx, venueID)
	})
	if err != nil {
		return "", err
	}
	return recorded, nil
}

// flying marks a job as being sent to its printer by this process, or not
// any more.
func (q *Queue) flying(id, printer int64, on bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if on {
		q.inFlight[id] = printer
	} else {
		delete(q.inFlight, id)
	}
}

// requeueStuck puts back any job marked printing for longer than any send
// takes that this process is not sending (ADR-376): a send whose outcome
// could not be recorded, or one from a process that died without the start
// having run since. Left, it would hold every later job for its printer
// until a restart. Each is said once, at Warn.
func (q *Queue) requeueStuck(ctx context.Context) error {
	before := q.clock.Now().UTC().Add(-stuckAfter)
	stuck, err := q.db.Queries().StuckPrintingJobs(ctx, before)
	if err != nil {
		return fmt.Errorf("printq: reading stuck jobs: %w", err)
	}
	for _, job := range stuck {
		q.mu.Lock()
		_, live := q.inFlight[job.ID]
		q.mu.Unlock()
		if live {
			continue
		}
		var n int64
		err := q.db.WriteTx(ctx, func(tx *gen.Queries) error {
			var err error
			n, err = tx.RequeueStuckPrintJob(ctx, gen.RequeueStuckPrintJobParams{Now: q.clock.Now().UTC(), ID: job.ID})
			if err != nil || n == 0 {
				return err
			}
			return tx.BumpPrintVersion(ctx, job.VenueID)
		})
		if err != nil {
			return fmt.Errorf("printq: requeueing stuck job %d: %w", job.ID, err)
		}
		if n == 1 {
			q.log.Warn("print job was stuck in printing and is queued again", "job_id", job.ID, "venue_id", job.VenueID)
			q.changed(job.VenueID)
		}
	}
	return nil
}

func (q *Queue) requeueStale(ctx context.Context) (int64, error) {
	var n int64
	err := q.db.WriteTx(ctx, func(tx *gen.Queries) error {
		var err error
		n, err = tx.RequeueStalePrintJobs(ctx, q.clock.Now().UTC())
		if err != nil || n == 0 {
			return err
		}
		return tx.BumpAllPrintVersions(ctx)
	})
	if err != nil {
		return 0, fmt.Errorf("printq: requeueing jobs left printing: %w", err)
	}
	return n, nil
}

package printq

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/printjob"
)

// A printer switched back on (EK-7, ADR-590). A send that a printer did not
// answer leaves its job failed for a backoff that doubles to five minutes,
// so a kitchen printer back after a few minutes' outage printed its tickets
// a minute or more later. Now a printer that did not answer is asked every
// probeEvery whether it answers, a connection opened and closed with
// nothing sent, and once it does its jobs are due at once.

// silentPrinter is a printer whose last send it did not answer, and where
// it is asked.
type silentPrinter struct {
	venueID   int64
	name      string
	transport string
	address   string
	askedAt   time.Time // zero until asked
	asking    bool      // a probe of it is out now
	// quietUntil is the job's own next try, where a try brought forward
	// for its answering failed at its door again: it is not asked before.
	quietUntil time.Time
}

// heard notes what a send said of its printer, once its outcome is
// recorded. One that printed, that took the connection and failed after,
// or whose job is over (dead, let go) is not asked: it answered, or there
// is nothing to bring forward. One that did not answer is asked from now
// on, if its transport can ask; but where the try was one brought forward
// for its answering, not before the job's own next try, so a printer that
// answers and will not print spends at most one try more per wait, not
// its ten in seconds.
func (q *Queue) heard(job gen.DuePrintJobsRow, err error, out printjob.Outcome, recorded printjob.State) {
	if !job.PrinterID.Valid {
		return
	}
	id := job.PrinterID.Int64
	q.mu.Lock()
	defer q.mu.Unlock()
	q.said(id, job.PrinterActive, err == nil)
	forwarded := q.broughtForward[id]
	delete(q.broughtForward, id)
	if recorded != printjob.Failed || !notAnswered(err) {
		delete(q.silent, id)
		return
	}
	if _, ok := q.transports[job.Transport].(Prober); !ok {
		return
	}
	s := q.silent[id] // keeps when it was last asked, and an asking that is out
	s.venueID, s.name, s.transport, s.address = job.VenueID, job.PrinterName, job.Transport, job.Address
	s.quietUntil = time.Time{}
	if forwarded {
		s.quietUntil = out.Next
	}
	q.silent[id] = s
}

// probe asks each printer that did not answer, once probeEvery has passed
// since it was last asked, no asking of it is out, it is not quiet, and no
// send to it is in flight (a printer that takes one connection at a time
// is not asked while it prints). Each is asked in its own goroutine, so a
// printer that does not answer for probeTimeout holds up no other; Close
// waits for them as it does for sends. It runs on the worker's loop.
func (q *Queue) probe(ctx context.Context) {
	now := q.clock.Now()
	q.mu.Lock()
	sending := map[int64]bool{}
	for _, printer := range q.inFlight {
		sending[printer] = true
	}
	ask := map[int64]silentPrinter{}
	for id, s := range q.silent {
		if s.asking || sending[id] || now.Before(s.quietUntil) || (!s.askedAt.IsZero() && now.Sub(s.askedAt) < probeEvery) {
			continue
		}
		s.asking, s.askedAt = true, now
		q.silent[id] = s
		ask[id] = s
	}
	q.mu.Unlock()
	for id, s := range ask {
		q.sends.Add(1)
		go func() {
			defer q.sends.Done()
			q.ask(ctx, id, s)
		}()
	}
}

// ask asks one printer whether it answers, if it still has a job waiting
// out a backoff, and if it does, brings its jobs forward and wakes the
// worker. A printer with none left (its jobs printed by a retry, given up
// on, let go, or its printer retired) is asked no more.
func (q *Queue) ask(ctx context.Context, id int64, s silentPrinter) {
	waiting, err := q.db.Queries().FailedPrintJobsFor(ctx, sql.NullInt64{Int64: id, Valid: true})
	if err == nil && waiting == 0 {
		q.forget(id)
		return
	}
	if err == nil {
		err = fmt.Errorf("printq: no way to ask over %q", s.transport)
		if p, ok := q.transports[s.transport].(Prober); ok {
			askCtx, cancel := context.WithTimeout(ctx, probeTimeout)
			err = p.Probe(askCtx, s.address)
			cancel()
		}
	}
	if err != nil || ctx.Err() != nil {
		q.mu.Lock()
		if cur, still := q.silent[id]; still {
			cur.asking = false
			q.silent[id] = cur
		}
		q.mu.Unlock()
		return // still silent, or not read: asked again in probeEvery
	}
	// It answers: no longer silent, and its jobs about to be brought
	// forward, said under one lock before the write, so a try that fails at
	// its door between the two is heard as the try brought forward.
	q.mu.Lock()
	delete(q.silent, id)
	q.broughtForward[id] = true
	q.mu.Unlock()
	n, err := q.bringForward(ctx, id, s.venueID)
	if err != nil || n == 0 {
		q.mu.Lock()
		delete(q.broughtForward, id)
		if _, again := q.silent[id]; err != nil && !again {
			s.asking = false
			q.silent[id] = s // asked again in probeEvery
		}
		q.mu.Unlock()
		if err != nil {
			q.log.Warn("print queue: a printer answers, and its jobs could not be brought forward", "printer", s.name, "error", err)
		}
		return
	}
	q.log.Info("printer answers again; its jobs are tried now", "printer", s.name, "venue_id", s.venueID, "jobs", n)
	q.changed(s.venueID)
	q.Wake()
}

// forget asks a printer no more.
func (q *Queue) forget(id int64) {
	q.mu.Lock()
	defer q.mu.Unlock()
	delete(q.silent, id)
	delete(q.broughtForward, id)
}

// bringForward makes a printer's jobs waiting out a backoff due now.
func (q *Queue) bringForward(ctx context.Context, printerID, venueID int64) (int64, error) {
	var n int64
	err := q.db.WriteTx(ctx, func(tx *gen.Queries) error {
		var err error
		n, err = tx.BringForwardPrintJobs(ctx, gen.BringForwardPrintJobsParams{
			Now: q.clock.Now().UTC(), PrinterID: sql.NullInt64{Int64: printerID, Valid: true},
		})
		if err != nil || n == 0 {
			return err
		}
		return tx.BumpPrintVersion(ctx, venueID)
	})
	if err != nil {
		return 0, fmt.Errorf("printq: bringing printer %d's jobs forward: %w", printerID, err)
	}
	return n, nil
}

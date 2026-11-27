// Package printjob is the life of a print job (phase 07, Task 5): the states
// a job moves through, how long to wait before trying a printer again, and
// when to stop trying. It is pure: the queue in internal/device/printq does
// the IO and asks this package what happens next.
//
// Printers jam mid-service, and a receipt that never printed is an invoice
// the guest never got. So a job is never dropped: it is done, still being
// tried, dead, waiting in plain view for a person to retry it, or
// cancelled, which only a person, or the retirement of a test page's
// printer, does (ADR-508).
package printjob

import (
	"errors"
	"time"

	"github.com/mez-pos/mez/internal/domain/fsm"
)

// State is where a job is. The string is what print_jobs.state stores.
type State string

// The job states.
const (
	Queued   State = "queued"   // waiting for its printer
	Printing State = "printing" // being sent now
	Done     State = "done"     // the printer took every byte
	Failed   State = "failed"   // the last send failed; it will be tried again
	Dead     State = "dead"     // no more automatic tries; a person must retry or cancel it
	// Cancelled is a job let go: a person said it need not print, or it was
	// a test page of a printer since retired or moved. It is not printed and
	// asks nobody for anything, so no screen counts it as not printed; it
	// can still be retried while it is listed (ADR-508).
	Cancelled State = "cancelled"
)

var machine = fsm.Must("print job",
	[]State{Queued, Printing, Done, Failed, Dead, Cancelled},
	map[State][]State{
		Queued:    {Printing, Dead, Cancelled},         // dead at once: no printer to send it to
		Printing:  {Done, Failed, Dead},                // the outcome of one send; it is at the printer, so not cancelled
		Failed:    {Printing, Queued, Dead, Cancelled}, // retried by the queue, by a person, given up, or let go
		Dead:      {Queued, Cancelled},                 // a person's retry, or a person letting it go
		Cancelled: {Queued},                            // a person's retry after all
	})

// HeldByRestore is the reason a job is kept with, dead, when the venue was
// restored from its backup before it had printed (Phase 20 Task 42b, EO-16,
// ADR-692). The backup may have been written before the job's send was
// recorded: the dead server may have printed it, and a ticket printed twice
// is a dish cooked twice. So it waits for a person, who prints it again
// (headed REPEAT, as one that may have printed) or lets it go.
const HeldByRestore = "from before the restore: it may have printed before the failure"

// Machine is the job state machine, for tests and for anything that must
// enumerate the states.
func Machine() fsm.Machine[State] { return machine }

// Transition checks a move between states.
func Transition(from, to State) (State, error) { return machine.Transition(from, to) }

// Kind is what a job prints. The string is what print_jobs.kind stores.
type Kind string

// The kinds of job.
const (
	Receipt Kind = "receipt"
	Kitchen Kind = "kitchen"
	ZReport Kind = "z_report"
	Test    Kind = "test"
)

// Kinds is every kind.
func Kinds() []Kind { return []Kind{Receipt, Kitchen, ZReport, Test} }

// The retry schedule: 2s, 4s, 8s ... doubling to a five-minute cap, and ten
// tries in all. The nine waits add up to 13.5 minutes: long enough to
// clear a jam or swap a roll mid-service, short enough that a printer that
// is truly gone leaves its jobs dead on screen before the next table's bill.
const (
	firstWait   = 2 * time.Second
	maxWait     = 5 * time.Minute
	MaxAttempts = 10
)

// Backoff is how long to wait after the attempt-th failed send, counting
// from 1.
func Backoff(attempt int) time.Duration {
	if attempt < 1 {
		return firstWait
	}
	wait := firstWait
	for i := 1; i < attempt && wait < maxWait; i++ {
		wait *= 2
	}
	return min(wait, maxWait)
}

// ErrPermanent marks a send that no retry can fix: a transport this build
// does not have, a printer retired from the venue. The job goes dead at
// once instead of spending its tries.
var ErrPermanent = errors.New("will not succeed on a retry")

// Outcome is what follows one send.
type Outcome struct {
	State State
	Next  time.Time // when to try again; zero unless Failed
	Error string    // the reason, kept on the job for the screen; empty if Done
}

// After decides what follows the attempt-th send, finished at now with
// err. It never returns Printing or Queued.
func After(attempt int, err error, now time.Time) Outcome {
	switch {
	case err == nil:
		return Outcome{State: Done}
	case errors.Is(err, ErrPermanent) || attempt >= MaxAttempts:
		return Outcome{State: Dead, Error: err.Error()}
	default:
		return Outcome{State: Failed, Next: now.Add(Backoff(attempt)), Error: err.Error()}
	}
}

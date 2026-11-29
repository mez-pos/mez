package printq

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/device/escpos"
	"github.com/mez-pos/mez/internal/domain/printjob"
)

// The refusals of a person's retry or cancel. The API maps them to codes.
var (
	ErrJobNotFound    = errors.New("no such print job at this venue")
	ErrJobState       = errors.New("the print job is not in a state that allows that")
	ErrStillNoPrinter = errors.New(NoPrinter)
	// ErrPrinterRetired refuses a retry of a test page whose printer is
	// retired: a test page is for that printer, and nothing else can print
	// it in its place.
	ErrPrinterRetired = errors.New("its printer is retired")
)

// The reasons a job is let go with when its printer is retired or moved,
// or a newer test page is sent, which the queue screen shows as they are.
const (
	LetGoRetired    = "the printer was retired"
	LetGoMoved      = "the printer's address changed"
	LetGoSuperseded = "a newer test page was sent"
)

// ShownFor is how long a printed job stays on the queue screen: long enough
// to see the bill that just went through, short enough that the list is
// about now.
const ShownFor = 2 * time.Hour

// maxShown bounds the list. A venue with more unfinished jobs than this has
// a printer problem the list will not fix.
const maxShown = 200

// JobView is a job as staff see it on the queue: no payload.
type JobView = gen.PrintJobsForVenueRow

// Jobs lists a venue's queue: every job not printed or let go, and the
// printed and cancelled ones from the last ShownFor, newest first.
func (q *Queue) Jobs(ctx context.Context, venueID int64) ([]JobView, error) {
	jobs, err := q.db.Queries().PrintJobsForVenue(ctx, gen.PrintJobsForVenueParams{
		VenueID: venueID, Since: q.clock.Now().UTC().Add(-ShownFor), MaxJobs: maxShown,
	})
	if err != nil {
		return nil, fmt.Errorf("printq: listing the jobs of venue %d: %w", venueID, err)
	}
	return jobs, nil
}

// HasReceiptPrinter reports whether the venue has a receipt printer in
// service: receipts, credit notes and Z-reports go to it, so a screen can
// say whether one is printing or there is nothing to print it on.
func (q *Queue) HasReceiptPrinter(ctx context.Context, venueID int64) (bool, error) {
	r, err := RouteFor(ctx, q.db.Queries(), venueID, printjob.Receipt, "")
	if err != nil {
		return false, err
	}
	return r.PrinterID != 0, nil
}

// Version is the venue's print version: it moves on every change to the
// venue's jobs, which is how the stream knows to tell the tills.
func (q *Queue) Version(ctx context.Context, venueID int64) (int64, error) {
	v, err := q.db.Queries().PrintVersion(ctx, venueID)
	if err != nil {
		return 0, fmt.Errorf("printq: print version of venue %d: %w", venueID, err)
	}
	return v, nil
}

// Retry puts a failed, dead or cancelled job back in the queue with its
// tries restored. A job that had no printer, or whose printer has been
// retired since, takes the one set up for it now: the receipt printer for a
// receipt, its station's for a kitchen ticket. Sent again to a retired
// printer it would only die again (SET-14). A test page is its printer's
// alone, so one whose printer is retired is refused.
func (q *Queue) Retry(ctx context.Context, venueID, jobID int64) error {
	err := q.db.WriteTx(ctx, func(tx *gen.Queries) error {
		job, err := venueJob(ctx, tx, venueID, jobID)
		if err != nil {
			return err
		}
		if _, err := printjob.Transition(printjob.State(job.State), printjob.Queued); err != nil {
			return fmt.Errorf("%w: it is %s", ErrJobState, job.State)
		}
		printer := job.PrinterID
		if printer.Valid {
			p, err := tx.PrinterByID(ctx, printer.Int64)
			if err != nil {
				return fmt.Errorf("printq: reading printer %d: %w", printer.Int64, err)
			}
			if !p.Active {
				if printjob.Kind(job.Kind) == printjob.Test {
					return fmt.Errorf("%w: %s", ErrPrinterRetired, p.Name)
				}
				printer = sql.NullInt64{}
			}
		}
		if !printer.Valid {
			id, err := printerFor(ctx, tx, venueID, printjob.Kind(job.Kind), job.Station)
			if err != nil {
				return err
			}
			printer = sql.NullInt64{Int64: id, Valid: true}
		}
		now := q.clock.Now().UTC()
		n, err := tx.RetryPrintJob(ctx, gen.RetryPrintJobParams{PrinterID: printer, Now: now, ID: jobID, VenueID: venueID})
		if err != nil {
			return err
		}
		if n != 1 {
			return fmt.Errorf("%w: it moved on", ErrJobState)
		}
		return tx.BumpPrintVersion(ctx, venueID)
	})
	if err != nil {
		return err
	}
	q.Wake()
	q.changed(venueID)
	return nil
}

// Cancel lets go of a job that has not printed: one waiting its turn, one
// failing, or one given up on, which is how a person clears "Not printed"
// for a job that need not print (ADR-508). It is kept, cancelled, with who
// let it go, and can be retried while it is listed.
func (q *Queue) Cancel(ctx context.Context, venueID, jobID int64, by string) error {
	// The printer, where nothing of it is left to print once this goes:
	// a word that it failed then stands for nothing (ADR-702).
	var idle sql.NullInt64
	err := q.db.WriteTx(ctx, func(tx *gen.Queries) error {
		idle = sql.NullInt64{}
		job, err := venueJob(ctx, tx, venueID, jobID)
		if err != nil {
			return err
		}
		// Not one printing: it is already at the printer.
		if _, err := printjob.Transition(printjob.State(job.State), printjob.Cancelled); err != nil {
			return fmt.Errorf("%w: it is %s", ErrJobState, job.State)
		}
		n, err := tx.CancelPrintJob(ctx, gen.CancelPrintJobParams{
			Reason: "cancelled by " + by, Now: q.clock.Now().UTC(), ID: jobID, VenueID: venueID,
		})
		if err != nil {
			return err
		}
		if n != 1 {
			return fmt.Errorf("%w: it moved on", ErrJobState)
		}
		if job.PrinterID.Valid {
			left, err := tx.UnprintedPrintJobsFor(ctx, job.PrinterID)
			if err != nil {
				return fmt.Errorf("counting what printer %d has left to print: %w", job.PrinterID.Int64, err)
			}
			if left == 0 {
				idle = job.PrinterID
			}
		}
		return tx.BumpPrintVersion(ctx, venueID)
	})
	if err != nil {
		return err
	}
	if idle.Valid {
		q.settled(idle.Int64)
	}
	q.changed(venueID)
	return nil
}

// Retired is what retiring a printer does to its jobs, in the caller's
// transaction (ADR-508). Its test pages not printed are let go: they tested
// that printer, and a page nobody needs must not stay "Not printed" on every
// till (SET-14). What else waits for it goes dead at once, in plain view, as
// the worker would have made it at its next try; a person's retry prints it
// on the printer set up for it now. It moves the venue's print version;
// tell the tills with Notify once the transaction commits.
func Retired(ctx context.Context, tx *gen.Queries, venueID, printerID int64, name string, now time.Time) error {
	if _, err := tx.LetGoPrinterTests(ctx, gen.LetGoPrinterTestsParams{
		Reason: LetGoRetired, Now: now, PrinterID: sql.NullInt64{Int64: printerID, Valid: true}, VenueID: venueID,
	}); err != nil {
		return fmt.Errorf("printq: letting go of printer %d's test pages: %w", printerID, err)
	}
	if _, err := tx.StopRetiredPrinterJobs(ctx, gen.StopRetiredPrinterJobsParams{
		Reason: RetiredReason(name), Now: now, PrinterID: sql.NullInt64{Int64: printerID, Valid: true}, VenueID: venueID,
	}); err != nil {
		return fmt.Errorf("printq: stopping printer %d's jobs: %w", printerID, err)
	}
	return tx.BumpPrintVersion(ctx, venueID)
}

// Moved is what giving a printer another address does to its jobs, in the
// caller's transaction: its test pages not printed are let go, since they
// were for where it was, and one still failing would otherwise hold back
// the next test page behind its wait (the setup wizard trying address after
// address, SET-23). Receipts and tickets stay: they print at the new address,
// at once, not at the end of a backoff the old address earned them
// (ADR-590). Tell the tills with Notify once the transaction commits.
func Moved(ctx context.Context, tx *gen.Queries, venueID, printerID int64, now time.Time) error {
	printer := sql.NullInt64{Int64: printerID, Valid: true}
	if _, err := tx.LetGoPrinterTests(ctx, gen.LetGoPrinterTestsParams{
		Reason: LetGoMoved, Now: now, PrinterID: printer, VenueID: venueID,
	}); err != nil {
		return fmt.Errorf("printq: letting go of printer %d's test pages: %w", printerID, err)
	}
	if _, err := tx.BringForwardPrintJobs(ctx, gen.BringForwardPrintJobsParams{Now: now.UTC(), PrinterID: printer}); err != nil {
		return fmt.Errorf("printq: bringing printer %d's jobs forward: %w", printerID, err)
	}
	return tx.BumpPrintVersion(ctx, venueID)
}

// Superseded is what sending a printer another test page does to the ones
// before it, in the caller's transaction: those not printed are let go. The
// new one stands for them, and one still failing would otherwise hold it
// back behind its wait, so a second try at an address that did not answer
// was told "No answer yet" where the first was told "Not printed" (SET-38).
// A test page being sent goes on. Receipts and tickets are not test pages.
func Superseded(ctx context.Context, tx *gen.Queries, venueID, printerID int64, now time.Time) error {
	n, err := tx.LetGoPrinterTests(ctx, gen.LetGoPrinterTestsParams{
		Reason: LetGoSuperseded, Now: now, PrinterID: sql.NullInt64{Int64: printerID, Valid: true}, VenueID: venueID,
	})
	if err != nil {
		return fmt.Errorf("printq: letting go of printer %d's earlier test pages: %w", printerID, err)
	}
	if n == 0 {
		return nil
	}
	return tx.BumpPrintVersion(ctx, venueID)
}

// Notify tells the tills a venue's jobs moved, after a change made outside
// the queue (Retired, Moved) has committed, and wakes the worker: a job let
// go may have been holding back its printer's next one.
func (q *Queue) Notify(venueID int64) {
	q.Wake()
	q.changed(venueID)
}

func venueJob(ctx context.Context, tx *gen.Queries, venueID, jobID int64) (gen.PrintJobByIDRow, error) {
	job, err := tx.PrintJobByID(ctx, jobID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && job.VenueID != venueID) {
		return gen.PrintJobByIDRow{}, fmt.Errorf("%w: %d", ErrJobNotFound, jobID)
	}
	if err != nil {
		return gen.PrintJobByIDRow{}, fmt.Errorf("printq: reading job %d: %w", jobID, err)
	}
	return job, nil
}

// Route is where a job prints, and on what paper.
type Route struct {
	PrinterID int64 // 0: none set up
	PaperMM   int64
	Columns   int64 // the characters its line holds; 0 is the paper's usual
}

// Paper is the line a job is laid out for: the printer's, or 80mm at 48
// columns for a job with no printer, which is kept dead and never prints.
// A pairing no printer prints (one written by hand, not through the
// printers service) is laid out at the paper's usual width.
func (r Route) Paper() escpos.Paper {
	if p, ok := escpos.PaperOf(r.PaperMM, r.Columns); ok {
		return p
	}
	if p, ok := escpos.PaperOf(r.PaperMM, 0); ok {
		return p
	}
	return escpos.Paper80
}

// RouteFor finds the printer for a kind of job at a venue: the receipt
// printer for receipts and Z-reports, the station's printer for a kitchen
// ticket. None set up is a zero Route, not an error: the job is kept dead.
func RouteFor(ctx context.Context, tx *gen.Queries, venueID int64, kind printjob.Kind, station string) (Route, error) {
	var (
		row gen.ReceiptPrinterRow
		err error
	)
	switch kind {
	case printjob.Kitchen:
		var s gen.StationPrinterRow
		s, err = tx.StationPrinter(ctx, gen.StationPrinterParams{VenueID: venueID, Code: station})
		row = gen.ReceiptPrinterRow(s)
	default:
		row, err = tx.ReceiptPrinter(ctx, venueID)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return Route{PaperMM: 80}, nil
	}
	if err != nil {
		return Route{}, fmt.Errorf("printq: finding the printer for a %s: %w", kind, err)
	}
	return Route{PrinterID: row.ID, PaperMM: row.PaperMm, Columns: row.LineColumns}, nil
}

func printerFor(ctx context.Context, tx *gen.Queries, venueID int64, kind printjob.Kind, station string) (int64, error) {
	r, err := RouteFor(ctx, tx, venueID, kind, station)
	if err != nil {
		return 0, err
	}
	if r.PrinterID == 0 {
		return 0, ErrStillNoPrinter
	}
	return r.PrinterID, nil
}

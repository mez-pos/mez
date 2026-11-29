package printq

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/printjob"
)

var start = time.Date(2026, 9, 25, 13, 0, 0, 0, time.UTC)

// clock is a time the test moves by hand.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.now }
func (c *clock) add(d time.Duration) { c.mu.Lock(); defer c.mu.Unlock(); c.now = c.now.Add(d) }

// printers is a fake transport: it records what each address was sent and
// fails an address while told to. Asked whether an address answers, it says
// what a send there would, unless told otherwise (answers).
type printers struct {
	mu      sync.Mutex
	got     map[string][]string // address to the labels, in print order
	failing map[string]error
	byBytes map[string]string // payload to its label
	answers map[string]error  // what a probe of an address says, where it is not what a send would
	probes  map[string]int    // how often each address was asked
	raw     map[string][][]byte
	during  func() // run inside each send that goes, where set
}

// sent is the bytes each send to address carried, in order.
func (p *printers) sent(address string) [][]byte {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([][]byte(nil), p.raw[address]...)
}

func (p *printers) Probe(_ context.Context, address string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.probes == nil {
		p.probes = map[string]int{}
	}
	p.probes[address]++
	if err, ok := p.answers[address]; ok {
		return err
	}
	return p.failing[address]
}

// answer has a probe of address say err, whatever a send there says.
func (p *printers) answer(address string, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.answers == nil {
		p.answers = map[string]error{}
	}
	p.answers[address] = err
}

func (p *printers) asked(address string) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.probes[address]
}

// off is what a send to a printer with no power says: the dial refused.
func off(address string) error {
	return fmt.Errorf("escpos: connecting to the printer at %s: %w", address,
		&net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")})
}

func (p *printers) Send(_ context.Context, address string, data []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.failing[address]; err != nil {
		return err
	}
	if p.during != nil {
		p.during()
	}
	p.got[address] = append(p.got[address], p.byBytes[string(data)])
	if p.raw == nil {
		p.raw = map[string][][]byte{}
	}
	p.raw[address] = append(p.raw[address], bytes.Clone(data))
	return nil
}

func (p *printers) fail(address string, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.failing[address] = err
}

func (p *printers) printed(address string) []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.got[address]...)
}

type fixture struct {
	q     *Queue
	db    *db.DB
	clock *clock
	fake  *printers
}

// newFixture is a queue over a fresh database with one venue and two TCP
// printers, "bar" (id 1) and "kitchen" (id 2), and one spooler printer (3).
func newFixture(t *testing.T) *fixture {
	t.Helper()
	ctx := context.Background()
	d, err := db.Open(ctx, db.Options{Path: filepath.Join(t.TempDir(), db.FileName)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close(context.Background()) })
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	err = d.WriteTx(ctx, func(q *gen.Queries) error {
		if _, err := q.CreateVenue(ctx, gen.CreateVenueParams{
			PublicID: "ven_PRINT001", Name: "Filter Coffee House", Currency: "INR", Timezone: "Asia/Kolkata",
			FinancialYearStartMonth: 4, TaxProfile: "none", CashRoundingStepMinor: 1, CreatedAt: start, UpdatedAt: start,
		}); err != nil {
			return err
		}
		for _, p := range []struct{ name, transport, addr string }{
			{"Bar", TCP, "bar"}, {"Kitchen", TCP, "kitchen"}, {"USB", Windows, "EPSON TM-T82"},
		} {
			if _, err := q.CreatePrinter(ctx, gen.CreatePrinterParams{
				VenueID: 1, Name: p.name, Transport: p.transport, Address: p.addr, PaperMm: 80, LineColumns: 48, CreatedAt: start, UpdatedAt: start,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	c := &clock{now: start}
	fake := &printers{got: map[string][]string{}, failing: map[string]error{}, byBytes: map[string]string{}}
	q, err := New(Options{DB: d, Clock: c, Transports: map[string]Transport{TCP: fake, Windows: fake}})
	if err != nil {
		t.Fatal(err)
	}
	return &fixture{q: q, db: d, clock: c, fake: fake}
}

// add queues a job whose bytes are its label.
func (f *fixture) add(t *testing.T, printerID int64, label string) int64 {
	t.Helper()
	f.fake.mu.Lock()
	f.fake.byBytes[label] = label
	f.fake.mu.Unlock()
	id, err := f.q.Enqueue(context.Background(), Job{VenueID: 1, PrinterID: printerID, Kind: printjob.Receipt, Label: label, Payload: []byte(label)})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// pass runs the worker once and waits for every send it started.
func (f *fixture) pass(t *testing.T) {
	t.Helper()
	if err := f.q.dispatch(context.Background()); err != nil {
		t.Fatal(err)
	}
	f.q.sends.Wait()
}

func (f *fixture) job(t *testing.T, id int64) gen.PrintJobByIDRow {
	t.Helper()
	j, err := f.db.Queries().PrintJobByID(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func TestPrints(t *testing.T) {
	f := newFixture(t)
	id := f.add(t, 1, "Receipt 1")
	f.pass(t)
	j := f.job(t, id)
	if j.State != "done" || j.Attempts != 1 || !j.DoneAt.Valid || j.LastError != "" {
		t.Errorf("job = %+v", j)
	}
	if got := f.fake.printed("bar"); len(got) != 1 || got[0] != "Receipt 1" {
		t.Errorf("bar printed %v", got)
	}
	f.pass(t)
	if got := f.fake.printed("bar"); len(got) != 1 {
		t.Errorf("a done job printed again: %v", got)
	}
}

// TestRetriesWithBackoff: a printer that is off keeps its job, tried again
// on the schedule, until it comes back.
func TestRetriesWithBackoff(t *testing.T) {
	f := newFixture(t)
	f.fake.fail("bar", errors.New("connection refused"))
	id := f.add(t, 1, "Receipt 1")

	f.pass(t)
	j := f.job(t, id)
	if j.State != "failed" || j.Attempts != 1 || j.LastError != Unreachable || !j.NextAttemptAt.Equal(start.Add(2*time.Second)) {
		t.Fatalf("after one failure: %+v", j)
	}
	// Not due yet: nothing is tried.
	f.clock.add(time.Second)
	f.pass(t)
	if j := f.job(t, id); j.Attempts != 1 {
		t.Fatalf("tried before its backoff: %d attempts", j.Attempts)
	}
	f.clock.add(time.Second)
	f.pass(t)
	if j := f.job(t, id); j.State != "failed" || j.Attempts != 2 || !j.NextAttemptAt.Equal(start.Add(2*time.Second+4*time.Second)) {
		t.Fatalf("after two failures: %+v", j)
	}

	f.fake.fail("bar", nil) // the paper is back in
	f.clock.add(4 * time.Second)
	f.pass(t)
	if j := f.job(t, id); j.State != "done" || j.Attempts != 3 {
		t.Errorf("after the printer came back: %+v", j)
	}
}

// probe asks the printers that could not be reached whether they answer,
// and waits for the asking and what it set going.
func (f *fixture) probe(t *testing.T) {
	t.Helper()
	f.q.probe(context.Background())
	f.q.sends.Wait()
}

// failUntil fails a job against a printer that is off until its backoff
// is long: tries tries, the clock moved past each wait.
func (f *fixture) failUntil(t *testing.T, id int64, tries int) gen.PrintJobByIDRow {
	t.Helper()
	for range tries {
		f.pass(t)
		j := f.job(t, id)
		if j.State != "failed" {
			t.Fatalf("a job for a printer that is off is %s", j.State)
		}
		if int(j.Attempts) == tries {
			return j
		}
		f.clock.add(j.NextAttemptAt.Sub(f.clock.Now()))
	}
	return f.job(t, id)
}

// TestAPrinterBackIsTriedAtOnce (EK-7, ADR-590): a printer that could not
// be reached is asked every few seconds whether it answers; while it does
// not, its job keeps its backoff, and once it does, the job is tried at
// the next pass, not a minute later.
func TestAPrinterBackIsTriedAtOnce(t *testing.T) {
	f := newFixture(t)
	f.fake.fail("bar", off("bar"))
	id := f.add(t, 1, "KOT 1")
	j := f.failUntil(t, id, 6) // its next try is 64 seconds away
	next := j.NextAttemptAt

	// Still off: asked, and nothing moves.
	f.clock.add(probeEvery)
	f.probe(t)
	if f.fake.asked("bar") != 1 || !f.job(t, id).NextAttemptAt.Equal(next) {
		t.Fatalf("asked %d times; next try %v, want %v", f.fake.asked("bar"), f.job(t, id).NextAttemptAt, next)
	}
	// Asked again only once probeEvery has passed.
	f.probe(t)
	if n := f.fake.asked("bar"); n != 1 {
		t.Fatalf("asked %d times within %v", n, probeEvery)
	}

	f.fake.fail("bar", nil) // switched on
	f.clock.add(probeEvery)
	f.probe(t)
	if got := f.job(t, id).NextAttemptAt; !got.Equal(f.clock.Now()) {
		t.Fatalf("once it answers the next try is %v, want now (%v)", got, f.clock.Now())
	}
	f.pass(t)
	if j := f.job(t, id); j.State != "done" || j.Attempts != 7 {
		t.Errorf("after it answered: %+v", j)
	}
	if got := f.fake.printed("bar"); len(got) != 1 || got[0] != "KOT 1" {
		t.Errorf("bar printed %v", got)
	}
}

// TestASilentPrinterIsAskedNoMore: a printer is asked only while it has a
// job waiting: not once a try at its own time printed, not once a person
// let its job go; and a printer given another address has its jobs tried
// there at once (ADR-590).
func TestASilentPrinterIsAskedNoMore(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.fake.fail("bar", off("bar"))
	printed := f.add(t, 1, "KOT 1")
	j := f.failUntil(t, printed, 2)
	f.fake.fail("bar", nil) // back, and tried at its own time before anyone asked
	f.clock.add(j.NextAttemptAt.Sub(f.clock.Now()))
	f.pass(t)
	f.clock.add(probeEvery)
	f.probe(t)
	if f.job(t, printed).State != "done" || f.fake.asked("bar") != 0 {
		t.Fatalf("printed at its own time: %s, asked %d times", f.job(t, printed).State, f.fake.asked("bar"))
	}

	f.fake.fail("bar", off("bar"))
	letGo := f.add(t, 1, "KOT 2")
	f.pass(t)
	if err := f.q.Cancel(ctx, 1, letGo, "Meera"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		f.clock.add(probeEvery)
		f.probe(t)
	}
	if n := f.fake.asked("bar"); n != 0 {
		t.Errorf("a printer whose job was let go was asked %d times", n)
	}

	// A wrong address mended: the ticket is due at once, at the new one.
	moved := f.add(t, 2, "KOT 3")
	f.fake.fail("kitchen", off("kitchen"))
	f.failUntil(t, moved, 4)
	err := f.db.WriteTx(ctx, func(tx *gen.Queries) error { return Moved(ctx, tx, 1, 2, f.clock.Now()) })
	if err != nil {
		t.Fatal(err)
	}
	if got := f.job(t, moved); got.State != "failed" || !got.NextAttemptAt.Equal(f.clock.Now()) {
		t.Errorf("a printer given another address: %s, next try %v, want now", got.State, got.NextAttemptAt)
	}
}

// TestAPrinterThatAnswersAndStillFailsKeepsItsSchedule: one try is brought
// forward when it answers; if that fails at the door again, the job waits
// out its own backoff before the printer is asked again, so a printer that
// answers and will not print does not spend its tries in seconds. A
// failure once the bytes went (paper out) is not asked about at all: an
// answer says nothing new of it.
func TestAPrinterThatAnswersAndStillFailsKeepsItsSchedule(t *testing.T) {
	f := newFixture(t)
	f.fake.fail("bar", off("bar"))
	f.fake.answer("bar", nil) // it answers, and refuses every send
	id := f.add(t, 1, "KOT 1")
	f.failUntil(t, id, 5)

	f.clock.add(probeEvery)
	f.probe(t)
	f.pass(t) // the try brought forward, which fails
	j := f.job(t, id)
	if j.State != "failed" || j.Attempts != 6 {
		t.Fatalf("the try brought forward: %+v", j)
	}
	asked := f.fake.asked("bar")
	for range 3 {
		f.clock.add(probeEvery)
		f.probe(t)
		f.pass(t)
	}
	if got := f.job(t, id); got.Attempts != 6 || f.fake.asked("bar") != asked {
		t.Errorf("after a failed try brought forward: %d tries, asked %d times more", got.Attempts, f.fake.asked("bar")-asked)
	}
	// At its own time it is tried, fails at the door, and is asked about again.
	f.clock.add(j.NextAttemptAt.Sub(f.clock.Now()))
	f.pass(t)
	f.clock.add(probeEvery)
	f.probe(t)
	if f.fake.asked("bar") != asked+1 {
		t.Errorf("after its own try failed the printer was asked %d times more, want 1", f.fake.asked("bar")-asked)
	}

	// Paper out: the bytes went and the send failed after. Never asked.
	f.fake.fail("kitchen", errors.New("escpos: sending to the printer at kitchen: broken pipe"))
	k := f.add(t, 2, "KOT 2")
	f.pass(t)
	f.clock.add(probeEvery)
	f.probe(t)
	if f.fake.asked("kitchen") != 0 || f.job(t, k).State != "failed" {
		t.Errorf("a printer that took the connection was asked whether it answers")
	}
}

// TestGoesDead: tries run out, or no retry can help; either way the job
// stays, dead, with its reason.
func TestGoesDead(t *testing.T) {
	f := newFixture(t)
	f.fake.fail("bar", errors.New("paper out"))
	id := f.add(t, 1, "Receipt 1")
	for range printjob.MaxAttempts {
		f.pass(t)
		f.clock.add(10 * time.Minute)
	}
	if j := f.job(t, id); j.State != "dead" || j.Attempts != printjob.MaxAttempts || j.LastError != Unreachable {
		t.Errorf("after every try: %+v", j)
	}
	f.pass(t)
	if j := f.job(t, id); j.Attempts != printjob.MaxAttempts {
		t.Error("a dead job was tried again")
	}

	f.fake.fail("kitchen", fmt.Errorf("no such printer: %w", printjob.ErrPermanent))
	perm := f.add(t, 2, "Ticket 1")
	f.pass(t)
	if j := f.job(t, perm); j.State != "dead" || j.Attempts != 1 {
		t.Errorf("a permanent error: %+v", j)
	}
}

// TestOnePrinterAtATimeInOrder: a printer's jobs go in order, and a job
// failing on one printer holds back only that printer.
func TestOnePrinterAtATimeInOrder(t *testing.T) {
	f := newFixture(t)
	f.fake.fail("bar", errors.New("cover open"))
	first := f.add(t, 1, "Bar 1")
	second := f.add(t, 1, "Bar 2")
	kitchen := f.add(t, 2, "Kitchen 1")

	f.pass(t)
	if j := f.job(t, second); j.State != "queued" || j.Attempts != 0 {
		t.Errorf("a later bar job went past a failed one: %+v", j)
	}
	if j := f.job(t, kitchen); j.State != "done" {
		t.Errorf("the kitchen waited on the bar: %+v", j)
	}

	f.fake.fail("bar", nil)
	f.clock.add(2 * time.Second)
	f.pass(t) // the first bar job
	f.pass(t) // then the second
	if got := f.fake.printed("bar"); len(got) != 2 || got[0] != "Bar 1" || got[1] != "Bar 2" {
		t.Errorf("bar printed %v, want Bar 1 then Bar 2", got)
	}
	if f.job(t, first).State != "done" || f.job(t, second).State != "done" {
		t.Error("not every bar job is done")
	}
}

func TestRetiredPrinterAndMissingTransport(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if _, err := f.db.Writer().ExecContext(ctx, `UPDATE printers SET active = 0 WHERE id = 2`); err != nil {
		t.Fatal(err)
	}
	retired := f.add(t, 2, "Ticket 1")
	f.pass(t)
	if j := f.job(t, retired); j.State != "dead" || j.LastError != `printer "Kitchen" has been retired` {
		t.Errorf("a retired printer's job: %+v", j)
	}

	delete(f.q.transports, Windows)
	usb := f.add(t, 3, "Receipt 1")
	f.pass(t)
	if j := f.job(t, usb); j.State != "dead" || j.Attempts != 1 {
		t.Errorf("a transport this build lacks: %+v", j)
	}
}

// TestNoPrinter: a job with nowhere to go is kept, dead, never dropped.
func TestNoPrinter(t *testing.T) {
	f := newFixture(t)
	id := f.add(t, 0, "Receipt 1")
	f.pass(t)
	if j := f.job(t, id); j.State != "dead" || j.LastError != NoPrinter || j.Attempts != 0 || j.PrinterID.Valid {
		t.Errorf("job = %+v", j)
	}
}

// TestCrashRecovery: a job left printing by a stop goes back to the queue
// on the next start, and prints.
func TestCrashRecovery(t *testing.T) {
	f := newFixture(t)
	id := f.add(t, 1, "Receipt 1")
	due, err := f.db.Queries().DuePrintJobs(context.Background(), start)
	if err != nil || len(due) != 1 {
		t.Fatal(due, err)
	}
	if ok, err := f.q.claim(context.Background(), due[0]); !ok || err != nil {
		t.Fatal(ok, err)
	}
	// The process dies here, mid-send.

	q2, err := New(Options{DB: f.db, Clock: f.clock, Transports: map[string]Transport{TCP: f.fake}})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := q2.requeueStale(context.Background()); n != 1 || err != nil {
		t.Fatalf("requeued %d, %v", n, err)
	}
	if j := f.job(t, id); j.State != "queued" || j.LastError == "" {
		t.Fatalf("after the restart: %+v", j)
	}
	f.q = q2
	f.pass(t)
	if j := f.job(t, id); j.State != "done" || j.Attempts != 2 {
		t.Errorf("after printing: %+v", j)
	}
}

// TestRunningQueue: the worker started for real prints a job it is woken
// for, and Close waits for it.
func TestRunningQueue(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if err := f.q.Start(ctx); err != nil {
		t.Fatal(err)
	}
	if err := f.q.Start(ctx); err == nil {
		t.Error("started twice")
	}
	id := f.add(t, 1, "Receipt 1")
	deadline := time.Now().Add(5 * time.Second)
	for f.job(t, id).State != "done" {
		if time.Now().After(deadline) {
			t.Fatal("the running queue never printed the job")
		}
		time.Sleep(10 * time.Millisecond)
	}
	closeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := f.q.Close(closeCtx); err != nil {
		t.Fatal(err)
	}
	if err := f.q.Close(closeCtx); err != nil {
		t.Errorf("a second Close: %v", err)
	}
}

func TestInvalidJobs(t *testing.T) {
	f := newFixture(t)
	base := Job{VenueID: 1, PrinterID: 1, Kind: printjob.Kitchen, Label: "Ticket", Payload: []byte("x")}
	tests := []struct {
		name string
		edit func(*Job)
	}{
		{"no bytes", func(j *Job) { j.Payload = nil }},
		{"no label", func(j *Job) { j.Label = " " }},
		{"no venue", func(j *Job) { j.VenueID = 0 }},
		{"an unknown kind", func(j *Job) { j.Kind = "label" }},
		{"an order without its event", func(j *Job) { j.OrderID = 5 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := base
			tt.edit(&j)
			if _, err := f.q.Enqueue(context.Background(), j); !errors.Is(err, ErrInvalidJob) {
				t.Errorf("err = %v, want ErrInvalidJob", err)
			}
		})
	}
	if _, err := New(Options{}); err == nil {
		t.Error("a queue with no database")
	}
}

// TestRetryCancelAndList: a person's retry and cancel, the list staff see,
// and the version that tells the tills.
func TestRetryCancelAndList(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	var changed []int64
	f.q.onChange = func(v int64) { changed = append(changed, v) }
	version := func() int64 {
		v, err := f.q.Version(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	if version() != 0 {
		t.Fatal("a venue with no jobs has a version")
	}

	f.fake.fail("bar", errors.New("paper out"))
	stuck := f.add(t, 1, "Receipt 1")
	waiting := f.add(t, 1, "Receipt 2")
	v1 := version()
	f.pass(t)
	if version() <= v1 || len(changed) < 3 {
		t.Errorf("a send moved the version %d to %d, told %v", v1, version(), changed)
	}

	// A cancel lets a waiting job go, and says who: it is not "Not printed"
	// (ADR-508).
	if err := f.q.Cancel(ctx, 1, waiting, "Asha"); err != nil {
		t.Fatal(err)
	}
	if j := f.job(t, waiting); j.State != "cancelled" || j.LastError != "cancelled by Asha" {
		t.Errorf("cancelled job = %+v", j)
	}
	if err := f.q.Cancel(ctx, 1, waiting, "Asha"); !errors.Is(err, ErrJobState) {
		t.Errorf("a second cancel: %v", err)
	}

	// A retry restores the tries of a job that failed.
	f.fake.fail("bar", nil)
	if err := f.q.Retry(ctx, 1, stuck); err != nil {
		t.Fatal(err)
	}
	if j := f.job(t, stuck); j.State != "queued" || j.Attempts != 0 || j.LastError != "" {
		t.Errorf("retried job = %+v", j)
	}
	f.pass(t)
	if err := f.q.Retry(ctx, 1, stuck); !errors.Is(err, ErrJobState) {
		t.Errorf("a retry of a printed job: %v", err)
	}
	if err := f.q.Retry(ctx, 2, waiting); !errors.Is(err, ErrJobNotFound) {
		t.Errorf("another venue's job: %v", err)
	}
	if err := f.q.Retry(ctx, 1, 999); !errors.Is(err, ErrJobNotFound) {
		t.Errorf("no such job: %v", err)
	}

	list, err := f.q.Jobs(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].ID != waiting || list[1].ID != stuck || list[1].PrinterName != "Bar" {
		t.Errorf("list = %+v", list)
	}
	// A printed job and a cancelled one leave the list once they are old
	// news; one given up on stays until a person sees to it.
	gaveUp := f.add(t, 0, "Receipt 3")
	f.pass(t)
	f.clock.add(ShownFor + time.Minute)
	if list, _ := f.q.Jobs(ctx, 1); len(list) != 1 || list[0].ID != gaveUp {
		t.Errorf("list later = %+v", list)
	}
}

// TestCancelAndRetryAfterGivingUp (ADR-508): a job given up on can be let
// go by a person, which is how "Not printed" is cleared for one that need
// not print, and a job let go can be retried after all. One printing cannot
// be cancelled: it is at the printer.
func TestCancelAndRetryAfterGivingUp(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	dead := f.add(t, 0, "Receipt 1")
	f.pass(t)
	if err := f.q.Cancel(ctx, 1, dead, "Asha"); err != nil {
		t.Fatal(err)
	}
	if j := f.job(t, dead); j.State != "cancelled" || j.LastError != "cancelled by Asha" {
		t.Errorf("a dead job let go: %+v", j)
	}
	if err := f.q.Retry(ctx, 1, dead); !errors.Is(err, ErrStillNoPrinter) {
		t.Errorf("a retry with still no printer: %v", err)
	}
	if _, err := f.db.Writer().ExecContext(ctx, `UPDATE printers SET is_receipt = 1 WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	if err := f.q.Retry(ctx, 1, dead); err != nil {
		t.Fatal(err)
	}
	if j := f.job(t, dead); j.State != "queued" || j.PrinterID.Int64 != 1 || j.LastError != "" {
		t.Errorf("a cancelled job retried: %+v", j)
	}
	if _, err := f.db.Writer().ExecContext(ctx, `UPDATE print_jobs SET state = 'printing' WHERE id = ?`, dead); err != nil {
		t.Fatal(err)
	}
	if err := f.q.Cancel(ctx, 1, dead, "Asha"); !errors.Is(err, ErrJobState) {
		t.Errorf("a cancel of a job printing: %v", err)
	}
}

// addKind queues a job of a kind, its bytes its label.
func (f *fixture) addKind(t *testing.T, printerID int64, kind printjob.Kind, label string) int64 {
	t.Helper()
	f.fake.mu.Lock()
	f.fake.byBytes[label] = label
	f.fake.mu.Unlock()
	id, err := f.q.Enqueue(context.Background(), Job{VenueID: 1, PrinterID: printerID, Kind: kind, Label: label, Payload: []byte(label)})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// TestRetiredAndMoved (ADR-508, SET-14): retiring a printer lets its test
// pages go and stops the rest at once, in plain view; a retry of those takes
// the printer set up for them now, and a test page of a retired printer
// cannot be retried. Moving a printer lets its test pages go, so a failing
// one no longer holds back the next.
func TestRetiredAndMoved(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.fake.fail("kitchen", errors.New("connection refused"))
	failingTest := f.addKind(t, 2, printjob.Test, "Test page 1")
	f.pass(t)
	deadTest := f.addKind(t, 2, printjob.Test, "Test page 2")
	if _, err := f.db.Writer().ExecContext(ctx, `UPDATE print_jobs SET state = 'dead' WHERE id = ?`, deadTest); err != nil {
		t.Fatal(err)
	}
	receipt := f.add(t, 2, "Receipt 1")
	printed := f.addKind(t, 1, printjob.Test, "Test page, Bar")
	f.pass(t)

	v := func() int64 { n, _ := f.q.Version(ctx, 1); return n }
	before := v()
	err := f.db.WriteTx(ctx, func(tx *gen.Queries) error {
		if _, err := tx.SetPrinterActive(ctx, gen.SetPrinterActiveParams{Active: false, Now: start, ID: 2, VenueID: 1}); err != nil {
			return err
		}
		return Retired(ctx, tx, 1, 2, "Kitchen", start)
	})
	if err != nil {
		t.Fatal(err)
	}
	if v() <= before {
		t.Error("retiring did not move the print version")
	}
	for _, id := range []int64{failingTest, deadTest} {
		if j := f.job(t, id); j.State != "cancelled" || j.LastError != LetGoRetired {
			t.Errorf("a retired printer's test page: %+v", j)
		}
	}
	if j := f.job(t, receipt); j.State != "dead" || j.LastError != `printer "Kitchen" has been retired` {
		t.Errorf("a retired printer's receipt: %+v", j)
	}
	if j := f.job(t, printed); j.State != "done" {
		t.Errorf("another printer's printed page: %+v", j)
	}
	if err := f.q.Retry(ctx, 1, failingTest); !errors.Is(err, ErrPrinterRetired) {
		t.Errorf("a retry of a retired printer's test page: %v", err)
	}
	// The receipt goes to the receipt printer set up now, not the retired one.
	if _, err := f.db.Writer().ExecContext(ctx, `UPDATE printers SET is_receipt = 1 WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	if err := f.q.Retry(ctx, 1, receipt); err != nil {
		t.Fatal(err)
	}
	f.pass(t)
	if j := f.job(t, receipt); j.State != "done" || j.PrinterID.Int64 != 1 {
		t.Errorf("a retried receipt of a retired printer: %+v", j)
	}

	// Moved: the bar's failing test page is let go; its failing receipt stays.
	f.fake.fail("bar", errors.New("connection refused"))
	oldTest := f.addKind(t, 1, printjob.Test, "Test page 3")
	f.pass(t)
	waiting := f.add(t, 1, "Receipt 2")
	err = f.db.WriteTx(ctx, func(tx *gen.Queries) error { return Moved(ctx, tx, 1, 1, start) })
	if err != nil {
		t.Fatal(err)
	}
	if j := f.job(t, oldTest); j.State != "cancelled" || j.LastError != LetGoMoved {
		t.Errorf("a moved printer's test page: %+v", j)
	}
	if j := f.job(t, waiting); j.State != "queued" {
		t.Errorf("a moved printer's receipt: %+v", j)
	}
	// The failing page let go no longer holds the bar back: its receipt
	// prints at once, and the next test page after it, one a pass.
	f.fake.fail("bar", nil)
	newTest := f.addKind(t, 1, printjob.Test, "Test page 4")
	f.pass(t)
	if j := f.job(t, waiting); j.State != "done" {
		t.Errorf("the receipt behind the test page let go: %+v", j)
	}
	f.pass(t)
	if j := f.job(t, newTest); j.State != "done" {
		t.Errorf("the next test page: %+v", j)
	}
}

// TestAStuckJobGoesBackToTheQueue (ADR-376): a job marked printing for
// longer than any send takes, with no send of this process behind it, is
// queued again on the next pass, so one lost outcome does not stop its
// printer until a restart. One still being sent is left alone, and one
// marked printing only a moment ago as well.
func TestAStuckJobGoesBackToTheQueue(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	stuck := f.add(t, 1, "stuck")
	fresh := f.add(t, 2, "fresh")
	live := f.add(t, 2, "live")
	long := f.clock.Now().Add(-stuckAfter - time.Minute)
	for _, c := range []struct {
		id int64
		at time.Time
	}{{stuck, long}, {fresh, f.clock.Now()}, {live, long}} {
		if _, err := f.db.Writer().ExecContext(ctx, `UPDATE print_jobs SET state = 'printing', updated_at = ? WHERE id = ?`, c.at, c.id); err != nil {
			t.Fatal(err)
		}
	}
	f.q.flying(live, 2, true)
	defer f.q.flying(live, 2, false)

	if err := f.q.requeueStuck(ctx); err != nil {
		t.Fatal(err)
	}
	if got := f.job(t, stuck); got.State != "queued" {
		t.Errorf("the stuck job is %s, want queued", got.State)
	}
	if got := f.job(t, fresh); got.State != "printing" {
		t.Errorf("a job printing for a moment is %s, want printing", got.State)
	}
	if got := f.job(t, live); got.State != "printing" {
		t.Errorf("a job this process is sending is %s, want printing", got.State)
	}
}

// TestAFailedTestPageGivesWayToANewerOne (SET-38): a test page that failed,
// tried again by the queue while a newer test page for its printer waits, is
// let go when that try fails too, so its backoff does not hold the newer one
// back: the newer one is tried on the next pass. A receipt is never let go
// so: it waits, failing, ahead of what comes after it.
func TestAFailedTestPageGivesWayToANewerOne(t *testing.T) {
	f := newFixture(t)
	f.fake.fail("bar", errors.New("connection refused"))
	older := f.addKind(t, 1, printjob.Test, "Test page 1")
	f.pass(t)
	if j := f.job(t, older); j.State != "failed" {
		t.Fatalf("the first test page after one try: %+v", j)
	}
	newer := f.addKind(t, 1, printjob.Test, "Test page 2")
	f.clock.add(2 * time.Second)
	f.pass(t)
	if j := f.job(t, older); j.State != "cancelled" || j.LastError != LetGoSuperseded {
		t.Errorf("the first test page, failing again with a newer one waiting: %+v", j)
	}
	f.fake.fail("bar", nil)
	f.pass(t)
	if j := f.job(t, newer); j.State != "done" {
		t.Errorf("the newer test page: %+v", j)
	}

	// A receipt failing with a test page behind it stays, and holds it back.
	f.fake.fail("kitchen", errors.New("connection refused"))
	receipt := f.add(t, 2, "Receipt 1")
	f.pass(t)
	test := f.addKind(t, 2, printjob.Test, "Test page 3")
	f.clock.add(2 * time.Second)
	f.pass(t)
	if j := f.job(t, receipt); j.State != "failed" {
		t.Errorf("a failing receipt with a test page behind it: %+v", j)
	}
	if j := f.job(t, test); j.State != "queued" {
		t.Errorf("the test page behind a failing receipt: %+v", j)
	}
}

// TestATestPageLetsTheEarlierOnesGo (SET-38): a test page sent stands for its
// printer's earlier ones not printed, queued, failed or dead, which are let
// go in the same transaction it is written in; one being sent goes on, and a
// receipt, or another printer's test page, is no business of it.
func TestATestPageLetsTheEarlierOnesGo(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.fake.fail("bar", errors.New("connection refused"))
	failed := f.addKind(t, 1, printjob.Test, "Test page 1")
	f.pass(t)
	queued := f.addKind(t, 1, printjob.Test, "Test page 2")
	receipt := f.add(t, 1, "Receipt 1")
	other := f.addKind(t, 2, printjob.Test, "Test page 3")
	newer, err := f.q.EnqueueTestPage(ctx, Job{VenueID: 1, PrinterID: 1, Kind: printjob.Test, Label: "Test page 4", Payload: []byte("Test page 4")})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{failed, queued} {
		if j := f.job(t, id); j.State != "cancelled" || j.LastError != LetGoSuperseded {
			t.Errorf("an earlier test page %d: %+v", id, j)
		}
	}
	for id, want := range map[int64]string{receipt: "queued", other: "queued", newer: "queued"} {
		if j := f.job(t, id); j.State != want {
			t.Errorf("job %d: %s, want %s", id, j.State, want)
		}
	}
	if _, err := f.q.EnqueueTestPage(ctx, Job{VenueID: 1, PrinterID: 1, Kind: printjob.Receipt, Label: "Receipt 2", Payload: []byte("x")}); !errors.Is(err, ErrInvalidJob) {
		t.Errorf("a receipt as a test page: %v", err)
	}
}

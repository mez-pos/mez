package printq

import (
	"context"
	"testing"
	"time"
)

// TestThePrintersLastWord (EO-11, ADR-702): what health says of the printers,
// read from the queue's memory as sends say it. Nothing sent yet is unknown;
// a print is ok; a printer that does not answer is failing until it prints
// again, whatever the others say; a retired printer's job says nothing of a
// printer in service, and a printer forgotten says nothing until sent to.
func TestThePrintersLastWord(t *testing.T) {
	f := newFixture(t)
	want := func(what string, standing Standing) {
		t.Helper()
		if got := f.q.Standing(); got != standing {
			t.Errorf("%s: %s, want %s", what, got, standing)
		}
	}
	want("nothing sent since starting", StandingUnknown)

	f.add(t, 1, "Receipt 1")
	f.pass(t)
	want("the bar printed", StandingOK)

	f.fake.fail("kitchen", off("kitchen"))
	f.add(t, 2, "Ticket 1")
	f.pass(t)
	want("the kitchen did not answer", StandingFailing)
	f.add(t, 1, "Receipt 2")
	f.pass(t)
	want("the bar printed again, the kitchen still not", StandingFailing)

	f.fake.fail("kitchen", nil)
	f.clock.add(time.Minute)
	f.pass(t)
	want("the kitchen printed its ticket on the retry", StandingOK)

	// The kitchen off again and retired: its job goes dead for that, and
	// says nothing of a printer still in service.
	f.fake.fail("kitchen", off("kitchen"))
	f.add(t, 2, "Ticket 2")
	f.pass(t)
	want("the kitchen off again", StandingFailing)
	if _, err := f.db.Writer().ExecContext(context.Background(), `UPDATE printers SET active = 0 WHERE id = 2`); err != nil {
		t.Fatal(err)
	}
	f.clock.add(time.Minute)
	f.pass(t)
	want("the kitchen's job dead for its retirement", StandingOK)

	// Failing where it was, and given another address: it says nothing now.
	f.fake.fail("bar", off("bar"))
	f.add(t, 1, "Receipt 3")
	f.pass(t)
	want("the bar off", StandingFailing)
	f.q.Forget(1)
	want("the bar forgotten, nothing else sent to", StandingUnknown)
}

// TestAPrinterLetGoOfSaysNothing (ADR-702): a printer off whose jobs a person
// lets go is failing while one of them is left, and says nothing once the
// last goes, nothing of it waiting; one that took its last job keeps its word.
func TestAPrinterLetGoOfSaysNothing(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.add(t, 1, "Receipt 1")
	f.pass(t)
	f.fake.fail("kitchen", off("kitchen"))
	first, second := f.add(t, 2, "Ticket 1"), f.add(t, 2, "Ticket 2")
	f.pass(t)
	if got := f.q.Standing(); got != StandingFailing {
		t.Fatalf("the kitchen off: %s", got)
	}
	if err := f.q.Cancel(ctx, 1, first, "Priya"); err != nil {
		t.Fatal(err)
	}
	if got := f.q.Standing(); got != StandingFailing {
		t.Errorf("one of its two let go: %s, want failing for the other", got)
	}
	if err := f.q.Cancel(ctx, 1, second, "Priya"); err != nil {
		t.Fatal(err)
	}
	if got := f.q.Standing(); got != StandingOK {
		t.Errorf("both let go: %s, want the bar's word alone, ok", got)
	}
	// A job let go on a printer that took its last keeps that word.
	waiting := f.add(t, 1, "Receipt 2")
	if err := f.q.Cancel(ctx, 1, waiting, "Priya"); err != nil {
		t.Fatal(err)
	}
	if got := f.q.Standing(); got != StandingOK {
		t.Errorf("a waiting receipt let go: %s, want ok still", got)
	}
}

// TestASendNotRecordedIsFailing (ADR-702): a send whose outcome cannot be
// written leaves its job printing, and the printer printing nothing more
// until a restart: whatever the bytes did, its word is failing.
func TestASendNotRecordedIsFailing(t *testing.T) {
	f := newFixture(t)
	f.add(t, 1, "Receipt 1")
	f.pass(t)
	if got := f.q.Standing(); got != StandingOK {
		t.Fatalf("the bar printed: %s", got)
	}
	id := f.add(t, 1, "Receipt 2")
	// Taken back from printing while it is sent, so its outcome finds
	// nothing to write to.
	f.fake.during = func() {
		if _, err := f.db.Writer().ExecContext(context.Background(), `UPDATE print_jobs SET state = 'queued' WHERE id = ?`, id); err != nil {
			t.Error(err)
		}
	}
	f.pass(t)
	if got := f.q.Standing(); got != StandingFailing {
		t.Errorf("a send not recorded: %s, want failing", got)
	}
}

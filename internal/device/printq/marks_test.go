package printq

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/device/escpos"
	"github.com/mez-pos/mez/internal/domain/printjob"
)

// ticket queues a kitchen ticket for the bar laid out for real, with where
// its head ends, and returns its id, its bytes and that place.
func (f *fixture) ticket(t *testing.T, table string) (int64, []byte, int) {
	t.Helper()
	k := escpos.KitchenTicket{
		Station: "Bar", OrderRef: "#0061", Table: table, Service: "Dine in", Covers: 2,
		At: f.clock.Now(), By: "Kabir", Lines: []escpos.KitchenLine{{Qty: 2, Name: "Masala chai"}},
	}
	data, end, err := k.LayoutMarked(escpos.Paper80) // the fixture's printers are 48 columns
	if err != nil {
		t.Fatal(err)
	}
	id, err := f.q.Enqueue(context.Background(), Job{
		VenueID: 1, PrinterID: 1, Kind: printjob.Kitchen, Label: "Bar ticket, " + table, Payload: data, Station: "bar", HeadEnd: end,
	})
	if err != nil {
		t.Fatal(err)
	}
	return id, data, end
}

func joined(parts ...[]byte) []byte { return bytes.Join(parts, nil) }

// stopMidSend claims a job as a send would, then puts it back as a start
// does after the server stopped mid-send.
func (f *fixture) stopMidSend(t *testing.T, id int64) {
	t.Helper()
	ctx := context.Background()
	due, err := f.db.Queries().DuePrintJobs(ctx, f.clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range due {
		if d.ID != id {
			continue
		}
		if ok, err := f.q.claim(ctx, d); !ok || err != nil {
			t.Fatal(ok, err)
		}
		if _, err := f.q.requeueStale(ctx); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Fatalf("job %d is not due", id)
}

// TestAZoneNotKnownIsUTC: a venue's zone the zone database does not know,
// or none, gives its late line in UTC rather than no ticket.
func TestAZoneNotKnownIsUTC(t *testing.T) {
	f := newFixture(t)
	for _, name := range []string{"Nowhere/Land", ""} {
		if got := f.q.zone(name); got != time.UTC {
			t.Errorf("zone(%q) = %v, want UTC", name, got)
		}
	}
	if got := f.q.zone("Asia/Kolkata"); got.String() != "Asia/Kolkata" {
		t.Errorf("zone(Asia/Kolkata) = %v", got)
	}
}

// TestALateTicketSaysSo (EK-7, ADR-591): a kitchen ticket printed
// lateAfter or more after it was queued says so under its head, when it
// was sent and when it printed in the venue's zone; one printed sooner, and
// a receipt however late, print as they were queued.
func TestALateTicketSaysSo(t *testing.T) {
	f := newFixture(t)
	ist, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	// Printed at once: as queued.
	_, onTime, _ := f.ticket(t, "T4")
	f.pass(t)
	if got := f.fake.sent("bar"); len(got) != 1 || !bytes.Equal(got[0], onTime) {
		t.Fatalf("a ticket printed at once was changed")
	}

	// Off, and back a second short of lateAfter: as queued.
	f.fake.fail("bar", off("bar"))
	_, nearly, _ := f.ticket(t, "T7")
	f.pass(t)
	f.clock.add(lateAfter - time.Second)
	f.fake.fail("bar", nil)
	f.pass(t)
	if got := f.fake.sent("bar"); len(got) != 2 || !bytes.Equal(got[1], nearly) {
		t.Fatalf("a ticket a second short of late was changed")
	}

	// Off until lateAfter to the second: its head, the late line, and the rest.
	f.fake.fail("bar", off("bar"))
	late, data, end := f.ticket(t, "T9")
	sent := f.clock.Now()
	f.pass(t)
	f.clock.add(lateAfter)
	f.fake.fail("bar", nil)
	f.pass(t)
	if j := f.job(t, late); j.State != "done" {
		t.Fatalf("the late ticket: %+v", j)
	}
	got := f.fake.sent("bar")
	want := joined(data[:end], escpos.LateMark(sent.In(ist), f.clock.Now().In(ist), 48), data[end:])
	if !bytes.Equal(got[len(got)-1], want) {
		t.Errorf("a late ticket is not its head, the late line, and the rest")
	}

	// A receipt has no head's end: late, it prints as it was queued.
	f.fake.fail("bar", off("bar"))
	f.add(t, 1, "Receipt late")
	f.pass(t)
	f.clock.add(lateAfter + time.Minute)
	f.fake.fail("bar", nil)
	f.pass(t)
	got = f.fake.sent("bar")
	if string(got[len(got)-1]) != "Receipt late" {
		t.Errorf("a late receipt was changed: %q", got[len(got)-1])
	}
}

// TestARepeatIsHeadedRepeat (EK-7, ADR-591): a job put back after the
// server stopped mid-send, or after a send swept as stuck, may have printed
// already: it prints again headed REPEAT, a kitchen ticket asked to be made
// once; a job retried after a plain failure is not.
func TestARepeatIsHeadedRepeat(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	id, data, _ := f.ticket(t, "T7")
	due, err := f.db.Queries().DuePrintJobs(ctx, f.clock.Now())
	if err != nil || len(due) != 1 {
		t.Fatal(due, err)
	}
	if ok, err := f.q.claim(ctx, due[0]); !ok || err != nil {
		t.Fatal(ok, err)
	}
	// The server stops here, mid-send, and starts again.
	q2, err := New(Options{DB: f.db, Clock: f.clock, Transports: map[string]Transport{TCP: f.fake, Windows: f.fake}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q2.requeueStale(ctx); err != nil {
		t.Fatal(err)
	}
	if j := f.job(t, id); j.MaybePrinted != 1 {
		t.Fatalf("a job put back after a stop is not marked: %+v", j)
	}
	f.q = q2
	f.pass(t)
	got := f.fake.sent("bar")
	if len(got) != 1 || !bytes.Equal(got[0], joined(escpos.RepeatBanner(true, 48), data)) {
		t.Fatalf("a ticket put back after a stop is not headed REPEAT, its own bytes after")
	}

	// A receipt swept as stuck: REPEAT, nothing asked to be made.
	stuck := f.add(t, 2, "Receipt stuck")
	if _, err := f.db.Writer().ExecContext(ctx, `UPDATE print_jobs SET state = 'printing', updated_at = ? WHERE id = ?`,
		f.clock.Now().Add(-stuckAfter-time.Minute), stuck); err != nil {
		t.Fatal(err)
	}
	if err := f.q.requeueStuck(ctx); err != nil {
		t.Fatal(err)
	}
	f.pass(t)
	if got := f.fake.sent("kitchen"); len(got) != 1 || !bytes.Equal(got[0], joined(escpos.RepeatBanner(false, 48), []byte("Receipt stuck"))) {
		t.Errorf("a receipt swept as stuck is not headed REPEAT")
	}

	// A drawer's kick put back after a stop opens the drawer again and prints
	// nothing: no banner with no cut under it.
	kick, err := escpos.DrawerKick()
	if err != nil {
		t.Fatal(err)
	}
	drawer, err := f.q.Enqueue(ctx, Job{VenueID: 1, PrinterID: 2, Kind: printjob.Receipt, Label: "Drawer", Payload: kick})
	if err != nil {
		t.Fatal(err)
	}
	f.stopMidSend(t, drawer)
	f.pass(t)
	if got := f.fake.sent("kitchen"); !bytes.Equal(got[len(got)-1], kick) {
		t.Errorf("a drawer's kick put back after a stop was changed")
	}

	// Put back after a stop, then off for minutes and retried by a person:
	// still REPEAT, for its bytes may have gone the first time, and late too.
	f.fake.fail("bar", off("bar"))
	again, data2, end2 := f.ticket(t, "T9")
	sent := f.clock.Now()
	f.stopMidSend(t, again)
	f.pass(t) // fails: the printer is off
	f.clock.add(lateAfter + time.Minute)
	if err := f.q.Retry(ctx, 1, again); err != nil {
		t.Fatal(err)
	}
	f.fake.fail("bar", nil)
	f.pass(t)
	if j := f.job(t, again); j.State != "done" || j.MaybePrinted != 1 {
		t.Fatalf("a repeat retried by a person: %s, maybe printed %d", j.State, j.MaybePrinted)
	}
	ist, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	want := joined(escpos.RepeatBanner(true, 48), data2[:end2], escpos.LateMark(sent.In(ist), f.clock.Now().In(ist), 48), data2[end2:])
	if got := f.fake.sent("bar"); !bytes.Equal(got[len(got)-1], want) {
		t.Errorf("a late repeat is not REPEAT, its head, the late line and the rest")
	}

	// A failure is not a repeat: nothing went.
	f.fake.fail("bar", off("bar"))
	plain := f.add(t, 1, "Receipt failed once")
	f.pass(t)
	f.fake.fail("bar", nil)
	f.clock.add(time.Minute)
	f.pass(t)
	if j := f.job(t, plain); j.MaybePrinted != 0 {
		t.Errorf("a job that failed and printed is marked as a repeat")
	}
	got = f.fake.sent("bar")
	if string(got[len(got)-1]) != "Receipt failed once" {
		t.Errorf("a job retried after a failure was changed: %q", got[len(got)-1])
	}
}

package reports

import (
	"context"
	"errors"
	"testing"
	"time"

	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// Summed behind a close on the 8th, the week's seven days are stored; again,
// none, since all stand; after a bill of the 1st is written to, the 1st
// alone; after the timezone changes, all seven (Phase 20 Task 14d, ADR-567).
func TestSumBehindSumsTheDaysThatNeedIt(t *testing.T) {
	f := newFixture(t)
	first, invoice := f.aWeek(t)
	ctx := context.Background()
	closeAt := ist(8, 22, 0)
	if n, err := f.s.SumBehind(ctx, 1, closeAt); err != nil || n != len(week) {
		t.Fatalf("summed %d, %v; want the week's %d days", n, err, len(week))
	}
	if n := daysTaken(t, f, week[0], week[6]); n != len(week) {
		t.Errorf("%d days taken, want %d", n, len(week))
	}
	everyRange(t, f)
	if n, err := f.s.SumBehind(ctx, 1, closeAt); err != nil || n != 0 {
		t.Errorf("summed again %d, %v; want none", n, err)
	}

	*f.now = ist(8, 11, 0)
	m := svcorder.Meta{VenueID: 1, ActorID: f.priya, DeviceID: 1}
	if _, err := f.orders.Reprint(ctx, m, first, svcorder.ReprintInvoice{InvoiceSeq: invoice, Reason: "for the accounts", AuthorisedBy: f.priya}); err != nil {
		t.Fatal(err)
	}
	// The reprint is on the 8th, so the 1st's bill now runs to the 8th and
	// is no longer the 1st's: the 1st is summed again, without it.
	if n, err := f.s.SumBehind(ctx, 1, closeAt); err != nil || n != 1 {
		t.Errorf("after a bill of the 1st was written to: summed %d, %v; want 1", n, err)
	}
	everyRange(t, f)

	if _, err := f.db.Writer().ExecContext(ctx, `UPDATE venues SET timezone = 'Asia/Dubai' WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	if n, err := f.s.SumBehind(ctx, 1, closeAt); err != nil || n != len(week) {
		t.Errorf("after the timezone changed: summed %d, %v; want all %d", n, err, len(week))
	}
}

// The days to sum run from the first trading day, or a year back, to the
// day before the close's, the newest first; a venue that never traded has
// none, and a close on its first day has none either.
func TestTheDaysBehindACloseAreAYearAtMost(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	fr, err := frameOf(ctx, f.db.Queries(), 1)
	if err != nil {
		t.Fatal(err)
	}
	stamp, err := fr.stamp("")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		first, today string
		n            int
		newest, last string
	}{
		{"2026-10-01", "2026-10-08", 7, "2026-10-07", "2026-10-01"},
		{"2026-10-01", "2027-10-20", 366, "2027-10-19", "2026-10-19"},
		{"2026-10-01", "2026-10-01", 0, "", ""},
		{"", "2026-10-08", 0, "", ""},
	} {
		need, err := f.s.daysToSum(ctx, 1, fr, stamp, tt.first, tt.today)
		if err != nil {
			t.Fatal(err)
		}
		if len(need) != tt.n || (tt.n > 0 && (need[0] != tt.newest || need[len(need)-1] != tt.last)) {
			t.Errorf("first %q, today %s: %d days, want %d from %s back to %s", tt.first, tt.today, len(need), tt.n, tt.newest, tt.last)
		}
	}
}

func TestSumBehindStopsWhenAsked(t *testing.T) {
	f := newFixture(t)
	f.aWeek(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if n, err := f.s.SumBehind(ctx, 1, ist(8, 22, 0)); !errors.Is(err, context.Canceled) || n != 0 {
		t.Errorf("summed %d, %v; want none and the context's word", n, err)
	}
}

// Behind sums on its own goroutine when told of a close, and stops when
// closed.
func TestBehindSumsAfterACloseOnItsOwn(t *testing.T) {
	f := newFixture(t)
	f.aWeek(t)
	b, err := NewBehind(f.s, nil)
	if err != nil {
		t.Fatal(err)
	}
	b.Ask(1, ist(8, 22, 0)) // before Start: kept for the first round
	if err := b.Start(); err != nil {
		t.Fatal(err)
	}
	if err := b.Start(); err == nil {
		t.Error("started twice")
	}
	deadline := time.Now().Add(20 * time.Second)
	for daysTaken(t, f, week[0], week[6]) != len(week) {
		if time.Now().After(deadline) {
			t.Fatal("the week was not summed behind the close")
		}
		time.Sleep(20 * time.Millisecond)
	}
	b.Ask(1, ist(8, 23, 0))
	if err := b.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := NewBehind(nil, nil); err == nil {
		t.Error("a Behind was made with no reports")
	}
	never, err := NewBehind(f.s, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := never.Close(context.Background()); err != nil {
		t.Errorf("closing one never started: %v", err)
	}
}

// A day that cannot be summed (here an order whose event does not read) is
// passed over: the six others are stored, and the error is said.
func TestSumBehindPassesOverADayThatFails(t *testing.T) {
	f := newFixture(t)
	f.aWeek(t)
	ctx := context.Background()
	at := ist(3, 12, 0)
	res, err := f.db.Writer().ExecContext(ctx, `INSERT INTO orders (public_id, venue_id, channel, status, last_seq, opened_at, updated_at, trading_day)
		VALUES ('ord_BAD00001', 1, 'counter', 'open', 1, ?, ?, '2026-10-03')`, at, at)
	if err != nil {
		t.Fatal(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Writer().ExecContext(ctx, `INSERT INTO order_events (order_id, seq, type, payload, at) VALUES (?, 1, 'order.opened', '{"channel": 5}', ?)`, id, at); err != nil {
		t.Fatal(err)
	}
	n, err := f.s.SumBehind(ctx, 1, ist(8, 22, 0))
	if err == nil || n != len(week)-1 {
		t.Errorf("summed %d, %v; want the six days that read, and the 3rd's error", n, err)
	}
	var stored int
	if err := f.db.Reader().QueryRowContext(ctx, `SELECT count(*) FROM report_days WHERE trading_day != '2026-10-03'`).Scan(&stored); err != nil || stored != len(week)-1 {
		t.Errorf("%d days stored, %v; want six", stored, err)
	}
}

// A panic in the summing is an error said, never the server's end.
func TestBehindSaysAPanicAsAnError(t *testing.T) {
	b, err := NewBehind(&Service{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.sumBehind(context.Background(), 1, ist(8, 22, 0)); err == nil {
		t.Error("summing with no database came back with nothing said")
	}
}

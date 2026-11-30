package order

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/db/grow"
	"github.com/mez-pos/mez/internal/domain/order"
)

// TestMeasureKitchenAndClose measures what grew with a venue's history in
// the second audit's soak (RO-1, RO-2, ADR-707) and what Task 59 found
// beside it (ADR-708): each station's board, a Start and a Ready with the
// board each answers with, a table's bill closed, a counter sale paid,
// which closes it, the till's orders list and the back office's Needs
// attention; and what Task 60 found (ADR-709): the live stream's position,
// read as a device connects, and its reads as the venue's stream moves,
// one round's events and none new. On a copy of a venue's
// database as it is, then on one with a year grown before it (grow.Year),
// each many times, the median and the worst said. It is a measurement, not
// a check: skipped unless MEZ_MEASURE_ORDER_DB names a venue's database,
// and never failed by what it finds. A soak's venue is the one to give it:
//
//	make sim-build
//	node build/dev/sim/soak.mjs --bin bin/mez-sim.exe --dir D:\tmp\soak
//	MEZ_MEASURE_ORDER_DB=D:\tmp\soak\venue\mez.db go test ./internal/service/order -run TestMeasureKitchenAndClose -v -count=1 -timeout 60m
//
// MEZ_MEASURE_ORDER_DAYS (365) and MEZ_MEASURE_ORDER_PER_DAY (220, the
// soak's) size the year; MEZ_MEASURE_ORDER_GROWN keeps the grown database
// at that path and measures it again next time (each run adds its own
// sales to it, each served from the pass as it is made ready). A kept
// year is migrated by the build that measures it, and an older build then
// refuses it: to compare two builds, grow it with the older. Keep it on
// the disk a venue's database would be on; a hard disk's sync is most of
// a write. The copies' events lie together, order by order, where a real
// year's are interleaved, so a real year reads no faster than this.
func TestMeasureKitchenAndClose(t *testing.T) {
	src := os.Getenv("MEZ_MEASURE_ORDER_DB")
	if src == "" {
		t.Skip("a measurement: set MEZ_MEASURE_ORDER_DB to a venue's mez.db")
	}
	days := measureEnv(t, "MEZ_MEASURE_ORDER_DAYS", 365)
	perDay := measureEnv(t, "MEZ_MEASURE_ORDER_PER_DAY", 220)
	ctx := context.Background()

	month := filepath.Join(t.TempDir(), db.FileName)
	if err := grow.Copy(ctx, src, month); err != nil {
		t.Fatal(err)
	}
	measureVenue(t, "as given", month)

	grown := os.Getenv("MEZ_MEASURE_ORDER_GROWN")
	if grown == "" {
		grown = filepath.Join(t.TempDir(), "grown-"+db.FileName)
	}
	if _, err := os.Stat(grown); errors.Is(err, fs.ErrNotExist) {
		start := time.Now()
		if err := grow.Year(ctx, src, grown, days, perDay); err != nil {
			t.Fatal(err)
		}
		t.Logf("grown %d days of %d orders in %s", days, perDay, time.Since(start).Round(time.Second))
	} else if err != nil {
		t.Fatal(err)
	}
	measureVenue(t, "a year before", grown)
}

// measureRuns is how many times each is timed, after measureWarm untimed.
const (
	measureRuns = 40
	measureWarm = 5
)

func measureVenue(t *testing.T, label, path string) {
	t.Helper()
	ctx := context.Background()
	d, err := db.Open(ctx, db.Options{Path: path})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = d.Close(ctx) }()
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	v := measuredVenue(t, d)
	s, err := New(Options{DB: d, Clock: laterClock{v.now}, Prints: &waker{}})
	if err != nil {
		t.Fatal(err)
	}
	var tickets, movements int64
	r := d.Reader()
	if err := r.QueryRowContext(ctx, `SELECT COUNT(*) FROM station_tickets WHERE venue_id = ?`, v.id).Scan(&tickets); err != nil {
		t.Fatal(err)
	}
	if err := r.QueryRowContext(ctx, `SELECT COUNT(*) FROM stock_movements WHERE venue_id = ?`, v.id).Scan(&movements); err != nil {
		t.Fatal(err)
	}
	t.Logf("--- %s: %d kitchen tickets, %d stock movements, at %s", label, tickets, movements, v.now.Format(time.DateTime))

	// A run's own keys, so a database measured before (a grown year kept)
	// answers none of this run's commands from what it recorded.
	run := strconv.FormatInt(time.Now().UnixNano(), 36)
	took := map[string][]time.Duration{}
	timed := func(i int, name string, f func() error) {
		start := time.Now()
		if err := f(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if i >= measureWarm {
			took[name] = append(took[name], time.Since(start))
		}
	}
	for i := range measureRuns + measureWarm {
		// Where the stream is, as a device reads it when it connects; the
		// round's events below are read from here, as a device on the
		// stream through the round would read them.
		var at int64
		timed(i, "the stream's position", func() error {
			var err error
			at, err = d.VenueLastEventID(ctx, v.id)
			return err
		})
		for _, st := range v.stations {
			timed(i, "board "+st, func() error { _, err := s.Board(ctx, v.id, st); return err })
		}
		// The till's Orders screen and the back office's Needs attention
		// (Task 60, ADR-708): each reads the day, each projected order on
		// the list included, so a day's size is in both times.
		timed(i, "the till's orders list", func() error { _, err := s.DayOrders(ctx, v.id); return err })
		timed(i, "needs attention", func() error { _, err := s.Waiting(ctx, v.id); return err })
		m := Meta{VenueID: v.id, ActorID: v.staff, DeviceID: v.device}
		key := func(what string) Meta { m.IdempotencyKey = fmt.Sprintf("measure-%s-%d-%s", run, i, what); return m }

		// A table's bill: rung, sent, started and readied at the board's
		// station, paid by card, then closed by its own command.
		table := v.tables[i%len(v.tables)]
		opened := measureStep(t, "open")(s.Open(ctx, key("open"), OpenOrder{Channel: order.ChannelCounter, Service: order.ServiceDineIn, TableID: table, Covers: 2}))
		measureStep(t, "line")(s.AddLine(ctx, key("line"), opened.OrderID, v.line))
		sent := measureStep(t, "send")(s.Send(ctx, key("send"), opened.OrderID))
		seq := int64(0)
		for _, tk := range sent.State.Tickets {
			if tk.Station == v.line.Station {
				seq = tk.Seq
			}
		}
		if seq == 0 {
			t.Fatalf("no ticket at %q", v.line.Station)
		}
		timed(i, "start, with the board", func() error {
			if _, err := s.Start(ctx, key("start"), opened.OrderID, BumpTicket{TicketSeq: seq}); err != nil {
				return err
			}
			_, err := s.Board(ctx, v.id, v.line.Station)
			return err
		})
		var readied Result
		timed(i, "ready, with the board", func() error {
			var err error
			if readied, err = s.Bump(ctx, key("ready"), opened.OrderID, BumpTicket{TicketSeq: seq}); err != nil {
				return err
			}
			_, err = s.Board(ctx, v.id, v.line.Station)
			return err
		})
		// Served, as a Pass would, so the board measured next is not one
		// ticket longer for every one before it on a clock that stands.
		measureStep(t, "serve")(s.Serve(ctx, key("serve"), opened.OrderID, ServeTickets{TicketSeqs: []int64{seq}}))
		paid := measureStep(t, "pay")(s.TenderPayment(ctx, key("pay"), opened.OrderID, TenderPayment{Method: order.PaymentCard, Amount: readied.State.Totals.BalanceDue}))
		if paid.State.Status == order.StatusClosed {
			t.Fatal("a table's payment closed its bill; the close is not measured")
		}
		timed(i, "a table's close", func() error { _, err := s.Close(ctx, key("close"), opened.OrderID); return err })

		// A counter sale, its payment closing it.
		sale := measureStep(t, "open")(s.Open(ctx, key("sale"), OpenOrder{Channel: order.ChannelCounter, Service: order.ServiceTakeaway, Covers: 1}))
		added := measureStep(t, "line")(s.AddLine(ctx, key("sale-line"), sale.OrderID, v.line))
		var sold Result
		timed(i, "a counter sale's pay", func() error {
			var err error
			sold, err = s.TenderPayment(ctx, key("sale-pay"), sale.OrderID, TenderPayment{Method: order.PaymentCard, Amount: added.State.Totals.BalanceDue})
			if err == nil && sold.State.Status != order.StatusClosed {
				err = fmt.Errorf("the counter sale is %s, not closed", sold.State.Status)
			}
			return err
		})
		// Its tickets made and served too, for the same reason.
		var made []int64
		for _, tk := range sold.State.Tickets {
			measureStep(t, "sale ready")(s.Bump(ctx, key(fmt.Sprintf("sale-ready-%d", tk.Seq)), sale.OrderID, BumpTicket{TicketSeq: tk.Seq}))
			made = append(made, tk.Seq)
		}
		if len(made) > 0 {
			measureStep(t, "sale serve")(s.Serve(ctx, key("sale-serve"), sale.OrderID, ServeTickets{TicketSeqs: made}))
		}

		// The round's events, read as the hub reads them for a device
		// (a batch, from the device's position), then the read a device
		// woken with nothing new makes.
		var round []db.StreamEvent
		timed(i, "the stream, a round", func() error {
			var err error
			if round, err = d.VenueEventsAfter(ctx, v.id, at, 0); err == nil && len(round) == 0 {
				err = errors.New("none of the round's events")
			}
			return err
		})
		timed(i, "the stream, none new", func() error {
			none, err := d.VenueEventsAfter(ctx, v.id, round[len(round)-1].ID, 0)
			if err == nil && len(none) > 0 {
				err = fmt.Errorf("%d events after the round's last", len(none))
			}
			return err
		})
	}
	names := make([]string, 0, len(took))
	for n := range took {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		ds := took[n]
		slices.Sort(ds)
		t.Logf("%-24s median %6.2f ms, worst %6.2f ms", n, ms(ds[len(ds)/2]), ms(ds[len(ds)-1]))
	}
}

func measureStep(t *testing.T, name string) func(Result, error) Result {
	t.Helper()
	return func(r Result, err error) Result {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return r
	}
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// measured is what a measurement needs of the venue it was given.
type measured struct {
	id, staff, device int64
	now               time.Time
	stations          []string
	tables            []int64
	line              AddLine
}

// measuredVenue finds the venue, a minute after its last ticket was sent,
// with a shift open (one is opened if none is), its prep stations, its
// tables, and a line its kitchen made, taken from an order it rang.
func measuredVenue(t *testing.T, d *db.DB) measured {
	t.Helper()
	ctx := context.Background()
	r := d.Reader()
	var v measured
	var last string
	if err := r.QueryRowContext(ctx, `SELECT id FROM venues ORDER BY id LIMIT 1`).Scan(&v.id); err != nil {
		t.Fatalf("the venue: %v", err)
	}
	if err := r.QueryRowContext(ctx, `SELECT MAX(sent_at) FROM station_tickets WHERE venue_id = ?`, v.id).Scan(&last); err != nil {
		t.Fatalf("the last ticket: %v", err)
	}
	at, err := time.Parse("2006-01-02 15:04:05.999999999-07:00", last)
	if err != nil {
		t.Fatalf("the last ticket's time %q: %v", last, err)
	}
	v.now = at.Add(time.Minute).UTC()
	if err := r.QueryRowContext(ctx, `SELECT id FROM staff WHERE venue_id = ? ORDER BY id LIMIT 1`, v.id).Scan(&v.staff); err != nil {
		t.Fatalf("a member of staff: %v", err)
	}
	if err := r.QueryRowContext(ctx, `SELECT id FROM devices WHERE venue_id = ? ORDER BY id LIMIT 1`, v.id).Scan(&v.device); err != nil {
		t.Fatalf("a device: %v", err)
	}
	v.stations = measureColumn[string](t, d, "the prep stations", `SELECT code FROM stations WHERE venue_id = ? AND kind = 'prep' AND active = 1 ORDER BY code`, v.id)
	v.tables = measureColumn[int64](t, d, "the tables", `SELECT id FROM tables WHERE venue_id = ? ORDER BY id`, v.id)
	if len(v.stations) == 0 || len(v.tables) == 0 {
		t.Fatalf("the venue has %d prep stations and %d tables", len(v.stations), len(v.tables))
	}
	var payload string
	err = r.QueryRowContext(ctx, `SELECT e.payload FROM order_events e JOIN orders o ON o.id = e.order_id
		WHERE o.venue_id = ? AND e.type = ? AND e.payload LIKE ? ORDER BY e.id DESC LIMIT 1`,
		v.id, order.TypeLineAdded, `%"station":"`+v.stations[0]+`"%`).Scan(&payload)
	if err != nil {
		t.Fatalf("a line made at %q: %v", v.stations[0], err)
	}
	if err := json.Unmarshal([]byte(payload), &v.line); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Queries().OpenShiftForVenue(ctx, v.id); err != nil {
		err := d.WriteTx(ctx, func(q *gen.Queries) error {
			_, err := q.CreateShift(ctx, gen.CreateShiftParams{
				PublicID: "shf_MEASURE" + strconv.FormatInt(v.now.Unix(), 36), VenueID: v.id,
				TradingDay: v.now.Format(time.DateOnly), OpenedBy: v.staff, OpenedAt: v.now,
			})
			return err
		})
		if err != nil {
			t.Fatalf("opening a shift: %v", err)
		}
	}
	return v
}

func measureColumn[T any](t *testing.T, d *db.DB, what, query string, args ...any) []T {
	t.Helper()
	rows, err := d.Reader().QueryContext(context.Background(), query, args...)
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	defer rows.Close()
	var out []T
	for rows.Next() {
		var v T
		if err := rows.Scan(&v); err != nil {
			t.Fatal(err)
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func measureEnv(t *testing.T, name string, def int) int {
	t.Helper()
	v := os.Getenv(name)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		t.Fatalf("%s=%q is not a count", name, v)
	}
	return n
}

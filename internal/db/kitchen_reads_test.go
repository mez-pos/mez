package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
)

// recorder is a gen.DBTX that runs nothing: it keeps the SQL a generated
// query would send and its arguments, so a test can ask SQLite how it
// would run exactly that.
type recorder struct {
	query string
	args  []any
}

var errRecorded = errors.New("recorded, not run")

func (r *recorder) ExecContext(_ context.Context, query string, args ...any) (sql.Result, error) {
	r.query, r.args = query, args
	return nil, errRecorded
}

func (r *recorder) PrepareContext(context.Context, string) (*sql.Stmt, error) {
	return nil, errRecorded
}

func (r *recorder) QueryContext(_ context.Context, query string, args ...any) (*sql.Rows, error) {
	r.query, r.args = query, args
	return nil, errRecorded
}

// QueryRowContext is never reached by the queries below, which are each
// :many; a *sql.Row cannot be made to carry an error from outside.
func (r *recorder) QueryRowContext(context.Context, string, ...any) *sql.Row {
	panic("recorder: a :one query is not planned here")
}

// planOf is how the server's own SQLite would run the query that run
// sends: the detail of each step of EXPLAIN QUERY PLAN.
func planOf(t *testing.T, d *DB, run func(context.Context, *gen.Queries) error) []string {
	t.Helper()
	ctx := context.Background()
	rec := &recorder{}
	if err := run(ctx, gen.New(rec)); !errors.Is(err, errRecorded) {
		t.Fatalf("the query ran or failed: %v", err)
	}
	rows, err := d.Reader().QueryContext(ctx, "EXPLAIN QUERY PLAN "+rec.query, rec.args...)
	if err != nil {
		t.Fatalf("planning %s: %v", rec.query, err)
	}
	defer rows.Close()
	var plan []string
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatal(err)
		}
		plan = append(plan, detail)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return plan
}

// TestTheKitchenAndACloseReadNoHistory (RO-1, RO-2, ADR-707): a station's
// board, the expo's, a station's day, the open orders and a close's stock
// are each searched by what bounds them (the ticket's state, when it went
// on the pass or was sent, the order, or an index holding only the orders
// not closed), never by the venue, or the venue and the station, alone,
// which reads every row the venue ever made. The plans are SQLite's own,
// for the SQL sqlc generated; with no statistics in the database they do
// not depend on what it holds. A plan that changes fails here, to be
// looked at: a new SQLite, a new index or a query written another way.
func TestTheKitchenAndACloseReadNoHistory(t *testing.T) {
	d := migratedDB(t)
	since := sql.NullTime{Time: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC), Valid: true}
	tests := []struct {
		name string
		run  func(context.Context, *gen.Queries) error
		want []string
	}{
		{
			name: "a station's board: in the kitchen by state, on the pass by when it went there",
			run: func(ctx context.Context, q *gen.Queries) error {
				_, err := q.StationBoard(ctx, gen.StationBoardParams{VenueID: 1, Station: "kitchen", ReadySince: since, MaxTickets: 100})
				return err
			},
			want: []string{
				"SEARCH st USING INDEX station_tickets_board (venue_id=? AND station=? AND status=?)",
				"SEARCH st USING INDEX station_tickets_pass (venue_id=? AND status=? AND ready_at>?)",
				"USE TEMP B-TREE FOR ORDER BY", // the board's few, the two halves as one
			},
		},
		{
			name: "the expo's board: both by the pass's index",
			run: func(ctx context.Context, q *gen.Queries) error {
				_, err := q.ExpoOrders(ctx, gen.ExpoOrdersParams{VenueID: 1, ReadySince: since, MaxOrders: 100})
				return err
			},
			want: []string{
				"SEARCH st USING INDEX station_tickets_pass (venue_id=? AND status=?)",
				"SEARCH st USING INDEX station_tickets_pass (venue_id=? AND status=? AND ready_at>?)",
				"SCAN t", // the two halves' rows, grouped by order
				"USE TEMP B-TREE FOR GROUP BY",
				"USE TEMP B-TREE FOR ORDER BY",
			},
		},
		{
			name: "a station's day: by when each was sent",
			run: func(ctx context.Context, q *gen.Queries) error {
				_, err := q.StationDay(ctx, gen.StationDayParams{VenueID: 1, Station: "kitchen", Since: since.Time, MaxTickets: 2000})
				return err
			},
			// In the order it is added up in, with no sort.
			want: []string{"SEARCH st USING INDEX station_tickets_sent (venue_id=? AND station=? AND sent_at>?)"},
		},
		{
			name: "the open orders: an index of them alone",
			run: func(ctx context.Context, q *gen.Queries) error {
				_, err := q.UnclosedOrdersForVenue(ctx, gen.UnclosedOrdersForVenueParams{VenueID: 1, Limit: 200})
				return err
			},
			// Newest first, from the index's end, with no sort.
			want: []string{"SEARCH orders USING INDEX orders_unclosed (venue_id=?)"},
		},
		{
			name: "a close's stock: by the order",
			run: func(ctx context.Context, q *gen.Queries) error {
				_, err := q.SoldForOrder(ctx, gen.SoldForOrderParams{VenueID: 1, OrderID: 7})
				return err
			},
			want: []string{
				"SEARCH stock_movements USING INDEX stock_movements_order (venue_id=? AND order_id=?)",
				"USE TEMP B-TREE FOR GROUP BY", // the order's few movements
			},
		},
		{
			name: "a close's dish units: by the order",
			run: func(ctx context.Context, q *gen.Queries) error {
				_, err := q.DishUnitsForOrder(ctx, gen.DishUnitsForOrderParams{VenueID: 1, OrderID: 7})
				return err
			},
			want: []string{
				"SEARCH stock_dish_sales USING INDEX stock_dish_sales_order (venue_id=? AND order_id=?)",
				"USE TEMP B-TREE FOR GROUP BY",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			plan := planOf(t, d, tc.run)
			var got []string
			for _, step := range plan {
				// A row found by its key is one row, not history.
				if strings.HasSuffix(step, "USING INTEGER PRIMARY KEY (rowid=?)") {
					continue
				}
				// What is read, and whether it is sorted after: an index
				// that gives the order a query asks for needs no sort.
				if strings.HasPrefix(step, "SEARCH ") || strings.HasPrefix(step, "SCAN ") || strings.HasPrefix(step, "USE TEMP B-TREE") {
					got = append(got, step)
				}
			}
			slices.Sort(got)
			want := slices.Sorted(slices.Values(tc.want))
			if !slices.Equal(got, want) {
				t.Errorf("searched by\n  %s\nwant\n  %s\nthe whole plan:\n  %s",
					strings.Join(got, "\n  "), strings.Join(want, "\n  "), strings.Join(plan, "\n  "))
			}
		})
	}
}

// TestTheBoardsInTwoReads (RO-1, ADR-707): a station's board, read in two
// halves, still comes out as one list in the order the tickets were sent,
// capped across both; the expo's still names each order once, by its
// ticket sent longest ago. A ticket in the kitchen stays for good; one on
// the pass stays until the recall window has passed; a served one is on
// neither; another station's is on the expo's alone.
func TestTheBoardsInTwoReads(t *testing.T) {
	d := migratedDB(t)
	ctx := context.Background()
	seedTradingVenue(t, d)
	taxes := gstCafe()
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	window := now.Add(-30 * time.Minute)
	ids := map[string]int64{}
	for _, name := range []string{"A", "B", "C", "D", "E", "F"} {
		ids[name] = openTestOrder(t, d, "ord_BOARD"+name, taxes)
	}
	tickets := []struct {
		order, station, status string
		seq                    int64
		sent, ready            time.Duration // before now; ready 0 is none
	}{
		{"A", "kitchen", "fired", 1, 10 * time.Minute, 0},
		{"A", "kitchen", "ready", 2, 25 * time.Minute, 1 * time.Minute},
		{"B", "kitchen", "ready", 1, 20 * time.Minute, 5 * time.Minute},
		{"C", "kitchen", "ready", 1, 90 * time.Minute, 60 * time.Minute}, // off the pass
		{"D", "kitchen", "collected", 1, 15 * time.Minute, 2 * time.Minute},
		{"E", "bar", "fired", 1, 40 * time.Minute, 0},
		{"F", "kitchen", "fired", 1, 5 * time.Minute, 0},
		{"F", "kitchen", "fired", 2, 5 * time.Minute, 0}, // the same instant: by its seq
	}
	q := gen.New(d.Writer())
	for _, tk := range tickets {
		p := gen.UpsertStationTicketParams{
			OrderID: ids[tk.order], TicketSeq: tk.seq, VenueID: 1, Station: tk.station,
			Status: tk.status, SentAt: now.Add(-tk.sent),
		}
		if tk.ready != 0 {
			p.ReadyAt = sql.NullTime{Time: now.Add(-tk.ready), Valid: true}
		}
		if err := q.UpsertStationTicket(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	name := func(id int64) string {
		for n, v := range ids {
			if v == id {
				return n
			}
		}
		return fmt.Sprint(id)
	}

	board := func(limit int64) []string {
		rows, err := d.Queries().StationBoard(ctx, gen.StationBoardParams{
			VenueID: 1, Station: "kitchen", ReadySince: sql.NullTime{Time: window, Valid: true}, MaxTickets: limit,
		})
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, r := range rows {
			out = append(out, fmt.Sprintf("%s%d %s", name(r.OrderID), r.TicketSeq, r.Status))
		}
		return out
	}
	if got, want := board(100), []string{"A2 ready", "B1 ready", "A1 fired", "F1 fired", "F2 fired"}; !slices.Equal(got, want) {
		t.Errorf("the kitchen's board = %q, want %q", got, want)
	}
	if got, want := board(3), []string{"A2 ready", "B1 ready", "A1 fired"}; !slices.Equal(got, want) {
		t.Errorf("the kitchen's board, three = %q, want %q", got, want)
	}

	expo := func(limit int64) []string {
		rows, err := d.Queries().ExpoOrders(ctx, gen.ExpoOrdersParams{VenueID: 1, ReadySince: sql.NullTime{Time: window, Valid: true}, MaxOrders: limit})
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, r := range rows {
			out = append(out, name(r.OrderID)+" "+r.PublicID)
		}
		return out
	}
	if got, want := expo(100), []string{"E ord_BOARDE", "A ord_BOARDA", "B ord_BOARDB", "F ord_BOARDF"}; !slices.Equal(got, want) {
		t.Errorf("the expo's board = %q, want %q", got, want)
	}
	if got, want := expo(2), []string{"E ord_BOARDE", "A ord_BOARDA"}; !slices.Equal(got, want) {
		t.Errorf("the expo's board, two = %q, want %q", got, want)
	}
}

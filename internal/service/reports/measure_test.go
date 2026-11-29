package reports

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/grow"
	"github.com/mez-pos/mez/internal/domain/report"
)

// TestMeasureRangeReports measures the range reports over a year of trade
// (EO-9, ADR-563). It is a measurement, not a check: skipped unless
// MEZ_MEASURE_REPORTS_DB names a venue's database, and never failed by what
// it finds. The venue's closed bills, a simulation's, are copied onto the
// days before its first, so many a day, each at the time of day it was
// rung, and the reports are read over the last 30, 90 and 365 of those days
// (or fewer, when fewer were grown), each three times, the best and the
// worst said:
//
//	node build/dev/sim/sim.mjs --until days --keep --dir D:\tmp\venue
//	MEZ_MEASURE_REPORTS_DB=D:\tmp\venue\venue\mez.db go test ./internal/service/reports -run TestMeasureRangeReports -v -count=1 -timeout 30m
//
// MEZ_MEASURE_REPORTS_DAYS (365) and MEZ_MEASURE_REPORTS_PER_DAY (220, the
// audit's soak) size the year; MEZ_MEASURE_REPORTS_GROWN keeps the grown
// database at that path and reads it again next time; and
// MEZ_MEASURE_REPORTS_PROFILE writes a CPU profile of one year's read. The
// copies' events lie together, order by order, where a real year's are
// interleaved, so a real year reads no faster than this. With
// MEZ_MEASURE_REPORTS_SUM set, every grown day is summed and stored first
// (SumBehind, ADR-567), so the reads take the stored days.
func TestMeasureRangeReports(t *testing.T) {
	src := os.Getenv("MEZ_MEASURE_REPORTS_DB")
	if src == "" {
		t.Skip("a measurement: set MEZ_MEASURE_REPORTS_DB to a venue's mez.db")
	}
	days := envInt(t, "MEZ_MEASURE_REPORTS_DAYS", 365)
	perDay := envInt(t, "MEZ_MEASURE_REPORTS_PER_DAY", 220)
	ctx := context.Background()

	grown := os.Getenv("MEZ_MEASURE_REPORTS_GROWN")
	if grown == "" {
		grown = filepath.Join(t.TempDir(), db.FileName)
	}
	if _, err := os.Stat(grown); os.IsNotExist(err) {
		start := time.Now()
		if err := grow.Year(ctx, src, grown, days, perDay); err != nil {
			t.Fatal(err)
		}
		t.Logf("grown %d days of %d orders in %s", days, perDay, time.Since(start).Round(time.Second))
	}
	d, err := db.Open(ctx, db.Options{Path: grown})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close(context.Background()) })
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	s, err := New(d)
	if err != nil {
		t.Fatal(err)
	}
	venueID, first, err := venueAndFirstDay(ctx, d.Reader())
	if err != nil {
		t.Fatal(err)
	}
	last := dayAdd(t, first, -1)
	if os.Getenv("MEZ_MEASURE_REPORTS_SUM") != "" {
		sumGrown(t, s, venueID, d.Reader(), last)
	}

	grownDays, err := daysGrown(ctx, d.Reader())
	if err != nil {
		t.Fatal(err)
	}
	for _, span := range []int{30, 90, 365} {
		span = min(span, grownDays)
		from := dayAdd(t, last, -(span - 1))
		for _, every := range []report.Every{report.Day, report.Week, report.Month} {
			qy := Query{From: from, To: last, Every: every}
			took, res := timeSales(t, s, venueID, qy, 3)
			t.Logf("sales %3d days by %-5s: %s (invoices %d)", span, every, took, res.Totals.Invoices.Count)
		}
	}
	year := Query{From: dayAdd(t, last, -(min(365, grownDays) - 1)), To: last, Every: report.Month}
	measurePieces(t, s, venueID, year)
	start := time.Now()
	if _, err := s.Items(ctx, venueID, year); err != nil {
		t.Fatal(err)
	}
	t.Logf("items 365 days: %s", time.Since(start).Round(time.Millisecond))

	if path := os.Getenv("MEZ_MEASURE_REPORTS_PROFILE"); path != "" {
		profileSales(t, s, venueID, year, path)
	}
}

// sumGrown throws away whatever days were stored and sums the grown days
// again as a close after an upgrade does (SumBehind, its pauses and all),
// up to last.
func sumGrown(t *testing.T, s *Service, venueID int64, r *sql.DB, last string) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.db.Writer().ExecContext(ctx, `DELETE FROM report_days`); err != nil {
		t.Fatal(err)
	}
	n, err := daysGrown(ctx, r)
	if err != nil {
		t.Fatal(err)
	}
	firstShiftOn(t, s, dayAdd(t, last, -(n-1)))
	next, err := time.ParseInLocation(time.DateOnly, dayAdd(t, last, 1), time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	n, err = s.SumBehind(ctx, venueID, next.Add(12*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("summed %d days behind a close in %s, its waits included", n, time.Since(start).Round(time.Millisecond))
}

// firstShiftOn gives the grown year a first shift, on day: a venue's
// trading begins with its first shift, and the copies brought none of
// their own. It copies the venue's first, once.
func firstShiftOn(t *testing.T, s *Service, day string) {
	t.Helper()
	ctx := context.Background()
	rows, err := s.db.Reader().QueryContext(ctx, `SELECT name FROM pragma_table_info('shifts')`)
	if err != nil {
		t.Fatal(err)
	}
	var cols, vals []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			t.Fatal(err)
		}
		switch c {
		case "id":
			continue
		case "public_id":
			vals = append(vals, "public_id || '-year'")
		case "trading_day":
			vals = append(vals, "?1")
		default:
			vals = append(vals, c)
		}
		cols = append(cols, c)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	_, err = s.db.Writer().ExecContext(ctx, `INSERT INTO shifts (`+strings.Join(cols, ", ")+`) SELECT `+strings.Join(vals, ", ")+
		` FROM shifts WHERE NOT EXISTS (SELECT 1 FROM shifts WHERE trading_day = ?1) ORDER BY id LIMIT 1`, day)
	if err != nil {
		t.Fatal(err)
	}
}

// timeSales reads a range n times and gives the fastest and the slowest.
func timeSales(t *testing.T, s *Service, venueID int64, qy Query, n int) (string, Sales) {
	t.Helper()
	var took []time.Duration
	var res Sales
	for range n {
		start := time.Now()
		r, err := s.Sales(context.Background(), venueID, qy)
		if err != nil {
			t.Fatal(err)
		}
		took = append(took, time.Since(start))
		res = r
	}
	slices.Sort(took)
	return fmt.Sprintf("best %s, worst %s", took[0].Round(time.Millisecond), took[len(took)-1].Round(time.Millisecond)), res
}

// measurePieces times the read and the adding up of a range apart, with
// what the read allocates and what it holds once the garbage is collected.
func measurePieces(t *testing.T, s *Service, venueID int64, qy Query) {
	t.Helper()
	ctx := context.Background()
	q := s.db.Queries()
	f, err := frameOf(ctx, q, venueID)
	if err != nil {
		t.Fatal(err)
	}
	rg := f.rangeOf(qy.From, qy.To, qy.Every)
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	start := time.Now()
	orders, err := rangeOrders(ctx, q, venueID, rg)
	if err != nil {
		t.Fatal(err)
	}
	read := time.Since(start)
	runtime.GC()
	runtime.ReadMemStats(&after)
	events := 0
	for _, o := range orders {
		events += len(o)
	}
	start = time.Now()
	if _, err := f.build(rg, orders); err != nil {
		t.Fatal(err)
	}
	t.Logf("year by month: read %d orders, %d events in %s (allocated %d MB, holding %d MB); added up in %s",
		len(orders), events, read.Round(time.Millisecond), (after.TotalAlloc-before.TotalAlloc)>>20,
		(int64(after.HeapAlloc)-int64(before.HeapAlloc))>>20, time.Since(start).Round(time.Millisecond))
	runtime.KeepAlive(orders)
}

func profileSales(t *testing.T, s *Service, venueID int64, qy Query, path string) {
	t.Helper()
	out, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if err := pprof.StartCPUProfile(out); err != nil {
		t.Fatal(err)
	}
	defer pprof.StopCPUProfile()
	for range 3 {
		if _, err := s.Sales(context.Background(), venueID, qy); err != nil {
			t.Fatal(err)
		}
	}
}

func envInt(t *testing.T, name string, def int) int {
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

func dayAdd(t *testing.T, day string, n int) string {
	t.Helper()
	d, err := time.Parse(time.DateOnly, day)
	if err != nil {
		t.Fatal(err)
	}
	return d.AddDate(0, 0, n).Format(time.DateOnly)
}

// venueAndFirstDay is the venue and its first day of closed bills, the day
// grow.Year grew the year before.
func venueAndFirstDay(ctx context.Context, r *sql.DB) (int64, string, error) {
	var id int64
	var first string
	err := r.QueryRowContext(ctx, `SELECT v.id, MIN(o.trading_day) FROM venues v JOIN orders o ON o.venue_id = v.id
		WHERE o.status = 'closed' AND o.trading_day != '' AND o.public_id NOT LIKE '%-year-%'
		GROUP BY v.id ORDER BY v.id LIMIT 1`).Scan(&id, &first)
	if err != nil {
		return 0, "", fmt.Errorf("the venue and its first day: %w", err)
	}
	return id, first, nil
}

// daysGrown is how many trading days the copies cover.
func daysGrown(ctx context.Context, r *sql.DB) (int, error) {
	var n int
	err := r.QueryRowContext(ctx, `SELECT COUNT(DISTINCT trading_day) FROM orders WHERE public_id LIKE '%-year-%'`).Scan(&n)
	if err != nil || n == 0 {
		return 0, fmt.Errorf("the days grown (%d): %w", n, err)
	}
	return n, nil
}

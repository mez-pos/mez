package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestMeasureSync measures what synchronous=FULL costs a commit against
// NORMAL on the disk MEZ_MEASURE_SYNC_DIR is on (ADR-562). It is a
// measurement, not a check: skipped unless that is set, and never failed by
// what it finds. Each commit is shaped as a payment is: an event, an
// invoice's row, a payment's row and a counter moved, in one transaction.
// Each setting is measured with a cashier's pause between commits and in a
// burst with none:
//
//	MEZ_MEASURE_SYNC_DIR=D:\tmp go test ./internal/db -run TestMeasureSync -v -count=1
func TestMeasureSync(t *testing.T) {
	dir := os.Getenv("MEZ_MEASURE_SYNC_DIR")
	if dir == "" {
		t.Skip("a measurement: set MEZ_MEASURE_SYNC_DIR to a folder on the disk to measure")
	}
	work, err := os.MkdirTemp(dir, "mez-sync-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(work) })

	const commits = 200
	for _, sync := range []string{"NORMAL", "FULL"} {
		for _, pause := range []time.Duration{50 * time.Millisecond, 0} {
			took := measureCommits(t, filepath.Join(work, fmt.Sprintf("%s-%d.db", sync, pause.Milliseconds())), sync, commits, pause)
			t.Logf("%-6s pause %3dms: %s", sync, pause.Milliseconds(), percentiles(took))
		}
	}
}

func measureCommits(t *testing.T, path, sync string, n int, pause time.Duration) []time.Duration {
	t.Helper()
	ctx := context.Background()
	w, err := sql.Open(driverName, writeDSNSync(path, sync))
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	w.SetMaxOpenConns(1)
	for _, ddl := range []string{
		`CREATE TABLE events (id INTEGER PRIMARY KEY, order_id INTEGER NOT NULL, seq INTEGER NOT NULL, payload TEXT NOT NULL)`,
		`CREATE TABLE invoices (id INTEGER PRIMARY KEY, number TEXT NOT NULL UNIQUE, total INTEGER NOT NULL)`,
		`CREATE TABLE payments (id INTEGER PRIMARY KEY, order_id INTEGER NOT NULL, amount INTEGER NOT NULL)`,
		`CREATE TABLE counters (name TEXT PRIMARY KEY, next INTEGER NOT NULL)`,
		`INSERT INTO counters VALUES ('invoice', 1)`,
	} {
		if _, err := w.ExecContext(ctx, ddl); err != nil {
			t.Fatal(err)
		}
	}
	payload := strings.Repeat("x", 600)
	took := make([]time.Duration, 0, n)
	for i := range n {
		if pause > 0 {
			time.Sleep(pause)
		}
		start := time.Now()
		tx, err := w.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		stmts := []struct {
			q    string
			args []any
		}{
			{`INSERT INTO events (order_id, seq, payload) VALUES (?, ?, ?)`, []any{i, 1, payload}},
			{`INSERT INTO invoices (number, total) VALUES (?, ?)`, []any{fmt.Sprintf("INV/%06d", i), 19950}},
			{`INSERT INTO payments (order_id, amount) VALUES (?, ?)`, []any{i, 19950}},
			{`UPDATE counters SET next = next + 1 WHERE name = 'invoice'`, nil},
		}
		for _, s := range stmts {
			if _, err := tx.ExecContext(ctx, s.q, s.args...); err != nil {
				_ = tx.Rollback()
				t.Fatal(err)
			}
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		took = append(took, time.Since(start))
	}
	return took
}

// percentiles says a run as p50, p95, p99 and the worst, in milliseconds.
func percentiles(took []time.Duration) string {
	s := slices.Clone(took)
	slices.Sort(s)
	at := func(p float64) float64 {
		i := int(p*float64(len(s))+0.999999) - 1
		return float64(s[max(0, min(len(s)-1, i))].Microseconds()) / 1000
	}
	return fmt.Sprintf("p50 %.1f, p95 %.1f, p99 %.1f, worst %.1f ms", at(0.50), at(0.95), at(0.99), at(1))
}

package main

import (
	"context"
	"net"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/domain/printjob"
	"github.com/mez-pos/mez/internal/restore"
)

// TestAStartHoldsBeforeItPrints (EO-16, ADR-692): a venue brought back
// whose backup has a ticket being sent when it was written, its printer
// answering. The start that finishes the restore holds the ticket before
// the print queue starts: the printer is never reached, and the ticket
// waits, held, for a person. A start that put the queue first would send
// it at once and fail this test.
func TestAStartHoldsBeforeItPrints(t *testing.T) {
	dataDir, _, _ := backedUpVenue(t)
	printer, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer printer.Close()
	var reached atomic.Int64
	go func() {
		for {
			c, err := printer.Accept()
			if err != nil {
				return
			}
			reached.Add(1)
			_ = c.Close()
		}
	}()

	ctx := context.Background()
	d, err := db.Open(ctx, db.Options{Path: filepath.Join(dataDir, db.FileName)})
	if err != nil {
		t.Fatal(err)
	}
	const at = "2026-11-20 11:58:00+00:00"
	if _, err := d.Writer().ExecContext(ctx, `INSERT INTO printers (venue_id, name, transport, address, created_at, updated_at)
		VALUES (1, 'Kitchen printer', 'tcp', ?, ?, ?)`, printer.Addr().String(), at, at); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Writer().ExecContext(ctx, `INSERT INTO print_jobs (venue_id, printer_id, kind, label, payload, state, attempts, next_attempt_at, created_at, updated_at)
		VALUES (1, (SELECT max(id) FROM printers), 'kitchen', 'Kitchen ticket #0042', x'1b40', 'printing', 1, ?, ?, ?)`, at, at, at); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if err := restore.OweSeries(dataDir, restore.SeriesOwed{Generation: "5f2c9a1b3d4e6f70", Written: time.Now().Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}

	stop := serving(t, dataDir)
	time.Sleep(2 * time.Second) // the queue's first pass, and a backoff's first retry
	stop()
	if n := reached.Load(); n != 0 {
		t.Errorf("the printer was reached %d times after the restore", n)
	}
	d, err = db.Open(ctx, db.Options{Path: filepath.Join(dataDir, db.FileName)})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close(ctx)
	var state, reason string
	if err := d.Reader().QueryRow(`SELECT state, last_error FROM print_jobs WHERE label = 'Kitchen ticket #0042'`).Scan(&state, &reason); err != nil ||
		state != string(printjob.Dead) || reason != printjob.HeldByRestore {
		t.Errorf("the ticket after the start: %s, %q, %v", state, reason, err)
	}
}

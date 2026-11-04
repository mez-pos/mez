package db

import (
	"context"
	"testing"
)

// printerColumnsVersion is 00066_printer_line_columns.sql (ADR-458).
const printerColumnsVersion = 66

// TestThePrinterColumnsMigrationKeepsEachWidth: every printer from before
// keeps the line it printed: 48 characters on 80mm, 32 on 58mm. A new one
// may be 42, a width no printer has is refused, and down and up again
// gives each its width back.
func TestThePrinterColumnsMigrationKeepsEachWidth(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	p, err := d.migrationProvider()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.UpTo(ctx, printerColumnsVersion-1); err != nil {
		t.Fatalf("UpTo %d: %v", printerColumnsVersion-1, err)
	}
	w := d.Writer()
	exec := func(query string, args ...any) error {
		t.Helper()
		_, err := w.ExecContext(ctx, query, args...)
		return err
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	const at = "2026-11-04 12:00:00+00:00"
	must(exec(`INSERT INTO venues (id, public_id, name, legal_name, currency, timezone, financial_year_start_month,
		tax_profile, tax_registration_id, cash_rounding_step_minor, created_at, updated_at)
		VALUES (7, 'ven_TESTTEST', 'Corner Cafe', 'Corner Cafe', 'INR', 'Asia/Kolkata', 4, 'none', '', 1, ?, ?)`, at, at))
	must(exec(`INSERT INTO printers (id, venue_id, name, transport, address, paper_mm, created_at, updated_at)
		VALUES (1, 7, 'Counter', 'tcp', '192.168.1.50', 80, ?, ?), (2, 7, 'Bar', 'tcp', '192.168.1.51', 58, ?, ?)`, at, at, at, at))

	widths := func(stage string) {
		t.Helper()
		var counter, bar int
		if err := w.QueryRowContext(ctx, `SELECT (SELECT line_columns FROM printers WHERE id = 1), (SELECT line_columns FROM printers WHERE id = 2)`).Scan(&counter, &bar); err != nil {
			t.Fatalf("%s: %v", stage, err)
		}
		if counter != 48 || bar != 32 {
			t.Errorf("%s: the 80mm printer at %d and the 58mm at %d, want 48 and 32", stage, counter, bar)
		}
	}

	if _, err := p.UpTo(ctx, printerColumnsVersion); err != nil {
		t.Fatalf("UpTo %d: %v", printerColumnsVersion, err)
	}
	widths("up")
	must(exec(`INSERT INTO printers (id, venue_id, name, transport, address, paper_mm, line_columns, created_at, updated_at)
		VALUES (3, 7, 'Kitchen', 'tcp', '192.168.1.52', 80, 42, ?, ?)`, at, at))
	if err := exec(`UPDATE printers SET line_columns = 40 WHERE id = 3`); err == nil {
		t.Error("a line of 40 characters was kept")
	}

	if _, err := p.DownTo(ctx, printerColumnsVersion-1); err != nil {
		t.Fatalf("DownTo %d: %v", printerColumnsVersion-1, err)
	}
	if _, err := p.UpTo(ctx, printerColumnsVersion); err != nil {
		t.Fatalf("UpTo %d again: %v", printerColumnsVersion, err)
	}
	widths("down and up")
}

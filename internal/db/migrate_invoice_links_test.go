package db

import (
	"context"
	"testing"

	"github.com/mez-pos/mez/internal/domain/invoice"
)

// invoiceLinksVersion is 00067_invoice_links.sql (ADR-460).
const invoiceLinksVersion = 67

// TestTheInvoiceLinksMigrationGivesEveryInvoiceOne: invoices issued before
// 00067 each get an e-bill link of their own, of a link's shape; the guard
// that refuses any edit of the register is back after the backfill; down
// and up again gives them links again.
func TestTheInvoiceLinksMigrationGivesEveryInvoiceOne(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	p, err := d.migrationProvider()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.UpTo(ctx, invoiceLinksVersion-1); err != nil {
		t.Fatalf("UpTo %d: %v", invoiceLinksVersion-1, err)
	}
	w := d.Writer()
	exec := func(query string, args ...any) error {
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
	must(exec(`INSERT INTO orders (id, public_id, venue_id, channel, status, last_seq, opened_at, updated_at)
		VALUES (1, 'ord_AAAAAAAA', 7, 'counter', 'closed', 3, ?, ?), (2, 'ord_BBBBBBBB', 7, 'counter', 'closed', 3, ?, ?)`, at, at, at, at))
	must(exec(`INSERT INTO invoice_series (venue_id, series, fy_start, last_seq) VALUES (7, 'INV', 2026, 2)`))
	must(exec(`INSERT INTO invoices (venue_id, order_id, series, fy_start, seq, invoice_no, issued_at)
		VALUES (7, 1, 'INV', 2026, 1, 'INV/26-27/000001', ?), (7, 2, 'INV', 2026, 2, 'INV/26-27/000002', ?)`, at, at))

	links := func(stage string) {
		t.Helper()
		rows, err := w.QueryContext(ctx, `SELECT link FROM invoices ORDER BY id`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var got []string
		for rows.Next() {
			var link string
			if err := rows.Scan(&link); err != nil {
				t.Fatalf("%s: %v", stage, err)
			}
			got = append(got, link)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("%s: %v", stage, err)
		}
		if len(got) != 2 || got[0] == got[1] || !invoice.ValidLink(got[0]) || !invoice.ValidLink(got[1]) {
			t.Errorf("%s: links %q, want two different links", stage, got)
		}
	}

	if _, err := p.UpTo(ctx, invoiceLinksVersion); err != nil {
		t.Fatalf("UpTo %d: %v", invoiceLinksVersion, err)
	}
	links("up")
	if err := exec(`UPDATE invoices SET invoice_no = 'INV/26-27/000009' WHERE id = 1`); err == nil {
		t.Error("an invoice was edited after the backfill: the guard is not back")
	}
	if err := exec(`UPDATE invoices SET link = 'not a link' WHERE id = 1`); err == nil {
		t.Error("a link was changed")
	}

	if _, err := p.DownTo(ctx, invoiceLinksVersion-1); err != nil {
		t.Fatalf("DownTo %d: %v", invoiceLinksVersion-1, err)
	}
	if _, err := p.UpTo(ctx, invoiceLinksVersion); err != nil {
		t.Fatalf("UpTo %d again: %v", invoiceLinksVersion, err)
	}
	links("down and up")
}

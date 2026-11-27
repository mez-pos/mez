package db

import (
	"context"
	"testing"
)

// includesTaxVersion is migration 00085: a tax class can say its prices
// include tax (ADR-684).
const includesTaxVersion = 85

// Migration 00085 leaves every class there is as it prices: a class from
// before reads that its prices do not include tax. The column holds only
// 0 or 1, and going down takes it away, leaving the class.
func TestATaxClassFromBeforeDoesNotIncludeTax(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	p, err := d.migrationProvider()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.UpTo(ctx, includesTaxVersion-1); err != nil {
		t.Fatalf("UpTo %d: %v", includesTaxVersion-1, err)
	}
	const at = "'2026-11-27 10:00:00+00:00'"
	exec := func(stmt string) error {
		_, err := d.Writer().ExecContext(ctx, stmt)
		return err
	}
	if err := exec(`INSERT INTO venues (id, public_id, name, currency, timezone, created_at, updated_at)
		VALUES (51, 'ven_MRPCLASS1', 'Venue', 'INR', 'Asia/Kolkata', ` + at + `, ` + at + `)`); err != nil {
		t.Fatalf("seeding a venue: %v", err)
	}
	if err := exec(`INSERT INTO tax_classes (id, venue_id, name, rate, exempt, created_at, updated_at)
		VALUES (7, 51, 'Packaged goods', 18000, 0, ` + at + `, ` + at + `)`); err != nil {
		t.Fatalf("a class from before: %v", err)
	}

	if _, err := p.UpTo(ctx, includesTaxVersion); err != nil {
		t.Fatalf("UpTo %d: %v", includesTaxVersion, err)
	}
	var includes bool
	if err := d.Writer().QueryRowContext(ctx, `SELECT includes_tax FROM tax_classes WHERE id = 7`).Scan(&includes); err != nil || includes {
		t.Errorf("a class from before reads %v, %v; want its prices as they were, tax added", includes, err)
	}
	if err := exec(`UPDATE tax_classes SET includes_tax = 1 WHERE id = 7`); err != nil {
		t.Errorf("a class made so: %v", err)
	}
	if err := exec(`UPDATE tax_classes SET includes_tax = 2 WHERE id = 7`); err == nil {
		t.Error("the database took 2 for whether a class's prices include tax")
	}

	if _, err := p.DownTo(ctx, includesTaxVersion-1); err != nil {
		t.Fatalf("DownTo %d: %v", includesTaxVersion-1, err)
	}
	var columns, classes int
	if err := d.Writer().QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info('tax_classes') WHERE name = 'includes_tax'`).Scan(&columns); err != nil || columns != 0 {
		t.Errorf("after going down the column is there %d times, %v", columns, err)
	}
	if err := d.Writer().QueryRowContext(ctx, `SELECT COUNT(*) FROM tax_classes WHERE id = 7 AND rate = 18000`).Scan(&classes); err != nil || classes != 1 {
		t.Errorf("after going down the class is there %d times, %v", classes, err)
	}
}

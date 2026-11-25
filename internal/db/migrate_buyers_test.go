package db

import (
	"context"
	"testing"
)

// Migration 00082 adds the buyers the till remembers (ADR-642): one row to
// a registration at a venue, a name that is never empty, an address that
// is a list, a time in UTC. The schema holds each, whoever writes the row.
func TestTheBuyersTable(t *testing.T) {
	ctx := context.Background()
	d := migratedDB(t)
	const at = "'2026-11-25 10:00:00+00:00'"
	exec := func(stmt string) error {
		_, err := d.Writer().ExecContext(ctx, stmt)
		return err
	}
	if err := exec(`INSERT INTO venues (id, public_id, name, currency, timezone, created_at, updated_at)
		VALUES (41, 'ven_BUYERS001', 'Venue', 'INR', 'Asia/Kolkata', ` + at + `, ` + at + `)`); err != nil {
		t.Fatalf("seeding a venue: %v", err)
	}
	row := func(venue, registration, name, address, when string) string {
		return `INSERT INTO buyers (venue_id, registration, name, address, invoiced_at) VALUES (` +
			venue + `, '` + registration + `', '` + name + `', '` + address + `', ` + when + `)`
	}
	if err := exec(row("41", "27AAACB1234C1ZF", "Acme Foods Pvt Ltd", `["14 MG Road","Pune 411001"]`, at)); err != nil {
		t.Fatalf("a buyer as the service writes one: %v", err)
	}
	if err := exec(`INSERT INTO buyers (venue_id, registration, name, invoiced_at) VALUES (41, '29AABCZ1234C1ZX', 'Zenith', ` + at + `)`); err != nil {
		t.Fatalf("a buyer with no address given: %v", err)
	}
	var address string
	if err := d.Writer().QueryRowContext(ctx, `SELECT address FROM buyers WHERE registration = '29AABCZ1234C1ZX'`).Scan(&address); err != nil || address != "[]" {
		t.Errorf("an address not given is %q, %v; want an empty list", address, err)
	}

	refused := []struct {
		name string
		stmt string
	}{
		{"a second row to one number at a venue", row("41", "27AAACB1234C1ZF", "Someone Else", "[]", at)},
		{"no number", row("41", "", "Acme", "[]", at)},
		{"no name", row("41", "27AAACB1234C1ZA", "", "[]", at)},
		{"an address that is not a list", row("41", "27AAACB1234C1ZB", "Acme", `"14 MG Road"`, at)},
		{"an address that is not JSON", row("41", "27AAACB1234C1ZC", "Acme", `14 MG Road`, at)},
		{"a time with no zone", row("41", "27AAACB1234C1ZD", "Acme", "[]", "'2026-11-25 10:00:00'")},
		{"a venue that is not there", row("999", "27AAACB1234C1ZE", "Acme", "[]", at)},
	}
	for _, tt := range refused {
		t.Run(tt.name, func(t *testing.T) {
			if err := exec(tt.stmt); err == nil {
				t.Errorf("the database took %s", tt.name)
			}
		})
	}

	// The same number at another venue is another row: a buyer is the venue's own.
	if err := exec(`INSERT INTO venues (id, public_id, name, currency, timezone, created_at, updated_at)
		VALUES (42, 'ven_BUYERS002', 'Other', 'INR', 'Asia/Kolkata', ` + at + `, ` + at + `)`); err != nil {
		t.Fatal(err)
	}
	if err := exec(row("42", "27AAACB1234C1ZF", "Acme Foods Pvt Ltd", "[]", at)); err != nil {
		t.Errorf("one number at two venues: %v", err)
	}

	// A venue's remembered buyers go with it, and no other venue's do.
	if err := exec(`DELETE FROM venues WHERE id = 42`); err != nil {
		t.Fatalf("deleting a venue that remembers a buyer: %v", err)
	}
	var left int
	if err := d.Writer().QueryRowContext(ctx, `SELECT COUNT(*) FROM buyers WHERE venue_id = 41`).Scan(&left); err != nil || left != 2 {
		t.Errorf("after venue 42 went, venue 41 remembers %d buyers, %v; want its two", left, err)
	}
	if err := d.Writer().QueryRowContext(ctx, `SELECT COUNT(*) FROM buyers WHERE venue_id = 42`).Scan(&left); err != nil || left != 0 {
		t.Errorf("venue 42's buyers after it went: %d, %v", left, err)
	}
}

// Going down, the table goes: an older mez has no use for it.
func TestTheBuyersMigrationGoesDown(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	provider, err := d.migrationProvider()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(ctx, 82); err != nil {
		t.Fatalf("migrating to 82: %v", err)
	}
	if _, err := provider.DownTo(ctx, 81); err != nil {
		t.Fatalf("migrating down to 81: %v", err)
	}
	var n int
	if err := d.Writer().QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'buyers'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("after going down there are %d buyers tables, %v", n, err)
	}
}

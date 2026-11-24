package db

import (
	"context"
	"testing"

	"github.com/mez-pos/mez/internal/db/gen"
)

// Migration 00078 keeps on hand beside the ledger, gives a stock item the
// owner's "sold out when none is left" and the menu a count of changes to
// what has run out (ADR-618). The items there already come through with
// on hand as their ledger sums it and the choice off; every movement after
// is added by the trigger; the menu as sold starts at the menu's version;
// and going down takes all three away and leaves the ledger.
func TestTheStockRunOutMigration(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	provider, err := d.migrationProvider()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(ctx, 77); err != nil {
		t.Fatalf("migrating to 77: %v", err)
	}
	const at = "'2026-11-24 04:00:00+00:00'"
	exec := func(stmt string) error {
		_, err := d.Writer().ExecContext(ctx, stmt)
		return err
	}
	for _, stmt := range []string{
		`INSERT INTO venues (id, public_id, name, currency, timezone, created_at, updated_at)
		 VALUES (1, 'ven_STOCKRUN1', 'Venue', 'INR', 'Asia/Kolkata', ` + at + `, ` + at + `)`,
		`INSERT INTO roles (id, venue_id, name, permissions, created_at) VALUES (1, 1, 'owner', '[]', ` + at + `)`,
		`INSERT INTO staff (id, public_id, venue_id, role_id, name, pin_hash, created_at, updated_at)
		 VALUES (1, 'stf_A1B2C3D4', 1, 1, 'Asha', 'argon2id$fake', ` + at + `, ` + at + `)`,
		`INSERT INTO menu_versions (venue_id, version) VALUES (1, 7)`,
		`INSERT INTO stock_items (id, venue_id, name, unit, created_at, updated_at) VALUES (1, 1, 'Brownie', 'each', ` + at + `, ` + at + `)`,
		`INSERT INTO stock_items (id, venue_id, name, unit, created_at, updated_at) VALUES (2, 1, 'Milk', 'ml', ` + at + `, ` + at + `)`,
		`INSERT INTO stock_items (id, venue_id, name, unit, created_at, updated_at) VALUES (3, 1, 'Ice', 'g', ` + at + `, ` + at + `)`,
		// Ten brownies in, fifteen sold: five more than came in.
		`INSERT INTO stock_movements (venue_id, stock_item_id, kind, delta, staff_id, created_at) VALUES (1, 1, 'received', 10000, 1, ` + at + `)`,
		`INSERT INTO stock_movements (venue_id, stock_item_id, kind, delta, staff_id, created_at) VALUES (1, 1, 'sold', -15000, 1, ` + at + `)`,
		`INSERT INTO stock_movements (venue_id, stock_item_id, kind, delta, staff_id, created_at) VALUES (1, 2, 'received', 4000000, 1, ` + at + `)`,
		`INSERT INTO stock_movements (venue_id, stock_item_id, kind, delta, reason, staff_id, created_at) VALUES (1, 2, 'wasted', -250000, 'spilled', 1, ` + at + `)`,
	} {
		if err := exec(stmt); err != nil {
			t.Fatalf("seeding: %v\n%s", err, stmt)
		}
	}

	if _, err := provider.UpTo(ctx, 78); err != nil {
		t.Fatalf("migrating to 78: %v", err)
	}
	onHand := func(id int64) int64 {
		t.Helper()
		var n int64
		if err := d.Writer().QueryRowContext(ctx, `SELECT on_hand FROM stock_items WHERE id = ?`, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for _, c := range []struct {
		id   int64
		want int64
	}{{1, -5000}, {2, 3750000}, {3, 0}} {
		if got := onHand(c.id); got != c.want {
			t.Errorf("item %d from before: on hand %d, want its ledger's %d", c.id, got, c.want)
		}
	}
	var choice bool
	if err := d.Writer().QueryRowContext(ctx, `SELECT sold_out_at_zero FROM stock_items WHERE id = 1`).Scan(&choice); err != nil || choice {
		t.Errorf("an item from before sells out at zero: %v, %v", choice, err)
	}
	q := gen.New(d.Writer())
	if v, err := q.SoldMenuVersion(ctx, 1); err != nil || v != 7 {
		t.Errorf("the menu as sold after the migration: %d, %v; want the menu's 7", v, err)
	}

	// A movement written after is added to on hand by the database itself.
	if err := exec(`INSERT INTO stock_movements (venue_id, stock_item_id, kind, delta, staff_id, created_at) VALUES (1, 1, 'received', 12000, 1, ` + at + `)`); err != nil {
		t.Fatal(err)
	}
	if got := onHand(1); got != 7000 {
		t.Errorf("after twelve more brownies: on hand %d, want 7000", got)
	}
	if drift, err := q.StockLedgerDrift(ctx, 1); err != nil || len(drift) != 0 {
		t.Errorf("on hand apart from the ledger: %+v, %v", drift, err)
	}
	if err := q.BumpStockVersion(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if v, _ := q.SoldMenuVersion(ctx, 1); v != 8 {
		t.Errorf("the menu as sold after a change to what has run out: %d, want 8", v)
	}
	if v, _ := q.MenuVersion(ctx, 1); v != 7 {
		t.Errorf("the menu as edited moved with the stock: %d, want 7", v)
	}

	for _, c := range []struct {
		set string
		ok  bool
	}{
		{"sold_out_at_zero = 1", true},
		{"sold_out_at_zero = 2", false},
		{"on_hand = 12.5", false},
	} {
		err := exec(`UPDATE stock_items SET ` + c.set + ` WHERE id = 3`)
		if (err == nil) != c.ok {
			t.Errorf("SET %s: err = %v, want ok %v", c.set, err, c.ok)
		}
	}
	if err := exec(`UPDATE menu_versions SET stock = -1 WHERE venue_id = 1`); err == nil {
		t.Error("the menu's stock count went below zero")
	}

	if _, err := provider.DownTo(ctx, 77); err != nil {
		t.Fatalf("migrating down to 77: %v", err)
	}
	if err := exec(`UPDATE stock_items SET on_hand = 0 WHERE id = 1`); err == nil {
		t.Error("on_hand is still there after going down")
	}
	if err := exec(`INSERT INTO stock_movements (venue_id, stock_item_id, kind, delta, staff_id, created_at) VALUES (1, 1, 'received', 1000, 1, ` + at + `)`); err != nil {
		t.Errorf("a movement after going down, with the trigger gone: %v", err)
	}
	var moves int64
	if err := d.Writer().QueryRowContext(ctx, `SELECT COUNT(*) FROM stock_movements`).Scan(&moves); err != nil || moves != 6 {
		t.Errorf("the ledger after going down: %d rows, %v; want 6", moves, err)
	}
}

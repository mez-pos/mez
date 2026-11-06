package db

import (
	"context"
	"testing"
)

// Migration 00069 (Phase 19 Task 18c2, ADR-481) rebuilds tip_pools to allow
// the rule kept: the pools already recorded come through whole, a pool is
// still never changed, and the way back stops on a kept pool.
func TestTheTipRuleKeptMigration(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	provider, err := d.migrationProvider()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(ctx, 68); err != nil {
		t.Fatalf("migrating to 68: %v", err)
	}
	exec := func(query string, args ...any) error {
		_, err := d.Writer().ExecContext(ctx, query, args...)
		return err
	}
	if err := exec(`INSERT INTO venues (id, public_id, name, currency, timezone, created_at, updated_at)
		VALUES (1, 'ven_OLDVENUE1', 'Venue', 'INR', 'Asia/Kolkata', '2026-10-01 00:00:00+00:00', '2026-10-01 00:00:00+00:00')`); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int{1, 2, 3} {
		if err := exec(`INSERT INTO shifts (id, public_id, venue_id, status, trading_day, opened_by, opened_at, closed_by, closed_at)
			VALUES (?, ?, 1, 'closed', '2026-10-01', 1, '2026-10-01 08:00:00+00:00', 1, '2026-10-01 20:00:00+00:00')`, id, "shf_OLD000"+string(rune('0'+id))); err != nil {
			t.Fatalf("shift %d: %v", id, err)
		}
	}
	for _, p := range []struct {
		shift int
		rule  string
		total int
	}{{1, "even", 7000}, {2, "hours", 4500}} {
		if err := exec(`INSERT INTO tip_pools (shift_id, rule, total, body, pooled_by, pooled_at) VALUES (?, ?, ?, '{"members":[]}', 2, '2026-10-01 21:00:00+00:00')`,
			p.shift, p.rule, p.total); err != nil {
			t.Fatalf("pool %d: %v", p.shift, err)
		}
	}
	if err := exec(`INSERT INTO tip_pools (shift_id, rule, total, body, pooled_by, pooled_at) VALUES (3, 'kept', 0, '{}', 2, '2026-10-01 21:00:00+00:00')`); err == nil {
		t.Fatal("a kept pool before 69 was taken")
	}

	if _, err := provider.UpTo(ctx, 69); err != nil {
		t.Fatalf("migrating to 69: %v", err)
	}
	var n, sum int
	if err := d.Writer().QueryRowContext(ctx, `SELECT count(*), sum(total) FROM tip_pools WHERE rule IN ('even', 'hours')`).Scan(&n, &sum); err != nil {
		t.Fatal(err)
	}
	if n != 2 || sum != 11500 {
		t.Errorf("after 69: %d pools of %d in all, want the two of 115.00", n, sum)
	}
	if err := exec(`INSERT INTO tip_pools (shift_id, rule, total, body, pooled_by, pooled_at) VALUES (3, 'kept', 2000, '{}', 2, '2026-10-01 21:00:00+00:00')`); err != nil {
		t.Errorf("a kept pool after 69: %v", err)
	}
	if err := exec(`INSERT INTO tip_pools (shift_id, rule, total, body, pooled_by, pooled_at) VALUES (99, 'coin_toss', 0, '{}', 2, '2026-10-01 21:00:00+00:00')`); err == nil {
		t.Error("a rule that is none of the four was taken")
	}
	if err := exec(`UPDATE tip_pools SET total = 1 WHERE shift_id = 1`); err == nil {
		t.Error("a pool was changed after 69: its trigger is gone")
	}
	if err := exec(`DELETE FROM tip_pools WHERE shift_id = 1`); err == nil {
		t.Error("a pool was deleted after 69: its trigger is gone")
	}

	// The way back stops on the kept pool, and passes once there is none.
	if _, err := provider.DownTo(ctx, 68); err == nil {
		t.Fatal("back to 68 with a kept pool recorded: want it refused")
	}
	if err := exec(`DROP TRIGGER tip_pools_no_delete`); err != nil {
		t.Fatal(err)
	}
	if err := exec(`DELETE FROM tip_pools WHERE rule = 'kept'`); err != nil {
		t.Fatal(err)
	}
	if err := exec(`CREATE TRIGGER tip_pools_no_delete BEFORE DELETE ON tip_pools BEGIN SELECT RAISE(ABORT, 'a tip pool is recorded once and never changed'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(ctx, 68); err != nil {
		t.Fatalf("back to 68 with no kept pool: %v", err)
	}
	if err := d.Writer().QueryRowContext(ctx, `SELECT count(*) FROM tip_pools`).Scan(&n); err != nil || n != 2 {
		t.Errorf("after the way back: %d pools (%v), want the two", n, err)
	}
}

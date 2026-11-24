package db

import (
	"context"
	"testing"
)

// eggVersion is 00079_diet_egg.sql (Phase 20 Task 33, ADR-623).
const eggVersion = 79

// TestTheEggMigrationKeepsEveryMark: widening the mark's CHECK to take egg
// keeps every item and its mark, and taking it out again keeps every item,
// an egg dish as non-veg (as FSSAI counts it), never as veg or no mark.
func TestTheEggMigrationKeepsEveryMark(t *testing.T) {
	d := menuDB(t)
	ctx := context.Background()
	if _, err := d.CreateMenu(ctx, 1, smallMenu(), menuNow); err != nil {
		t.Fatal(err)
	}
	w := d.Writer()
	for id, mark := range map[int]string{1: "egg", 2: "veg", 3: "vegan"} {
		if _, err := w.ExecContext(ctx, `UPDATE items SET diet = ?, description = 'kept' WHERE id = ?`, mark, id); err != nil {
			t.Fatalf("item %d as %s: %v", id, mark, err)
		}
	}

	p, err := d.migrationProvider()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.DownTo(ctx, eggVersion-1); err != nil {
		t.Fatalf("Down: %v", err)
	}
	wantMarks(t, d, "after down", map[int]string{1: "non_veg", 2: "veg", 3: "vegan"})
	if _, err := w.ExecContext(ctx, `UPDATE items SET diet = 'egg' WHERE id = 2`); err == nil {
		t.Error("the table before this one took an egg mark")
	}

	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("Up again: %v", err)
	}
	wantMarks(t, d, "up again", map[int]string{1: "non_veg", 2: "veg", 3: "vegan"})
	if _, err := w.ExecContext(ctx, `UPDATE items SET diet = 'egg' WHERE id = 2`); err != nil {
		t.Errorf("up again refused an egg mark: %v", err)
	}
	if _, err := w.ExecContext(ctx, `UPDATE items SET diet = 'keto' WHERE id = 2`); err == nil {
		t.Error("up again took a mark that does not exist")
	}
	var notNull int
	if err := w.QueryRowContext(ctx, `SELECT "notnull" FROM pragma_table_info('items') WHERE name = 'diet'`).Scan(&notNull); err != nil || notNull != 1 {
		t.Errorf("the mark's column may be null (%v)", err)
	}
}

// wantMarks checks every item is still there, with its description, and
// carries the mark given.
func wantMarks(t *testing.T, d *DB, when string, want map[int]string) {
	t.Helper()
	rows, err := d.Writer().QueryContext(context.Background(), `SELECT id, diet, description FROM items ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	got := map[int]string{}
	for rows.Next() {
		var id int
		var diet, description string
		if err := rows.Scan(&id, &diet, &description); err != nil {
			t.Fatal(err)
		}
		if description != "kept" {
			t.Errorf("%s: item %d lost its description: %q", when, id, description)
		}
		got[id] = diet
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Errorf("%s: %d items, want %d", when, len(got), len(want))
	}
	for id, mark := range want {
		if got[id] != mark {
			t.Errorf("%s: item %d is %q, want %q", when, id, got[id], mark)
		}
	}
}

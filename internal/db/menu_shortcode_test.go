package db

import (
	"context"
	"strings"
	"testing"
)

// shortcodeVersion is 00060_item_shortcodes.sql (Phase 19 Task 8).
const shortcodeVersion = 60

// TestItemShortcodesAreConstrained: a spec's shortcode reaches the till's
// menu, and the table refuses what the editor would: a code that is not
// lowercase letters and digits, only digits, too long, or another item's at
// the venue. A retired item does not hold its code, and cannot come back over
// one taken since.
func TestItemShortcodesAreConstrained(t *testing.T) {
	d := menuDB(t)
	ctx := context.Background()
	spec := smallMenu()
	spec.Categories[0].Items[0].Shortcode = "fw" // Flat white, item 1
	if _, err := d.CreateMenu(ctx, 1, spec, menuNow); err != nil {
		t.Fatalf("CreateMenu: %v", err)
	}
	m, err := d.Menu(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if m.Items[0].Shortcode != "fw" || m.Items[1].Shortcode != "" {
		t.Errorf("the till reads %q and %q, want fw and none", m.Items[0].Shortcode, m.Items[1].Shortcode)
	}

	exec := func(query string) error {
		_, err := d.Writer().ExecContext(ctx, query)
		return err
	}
	for _, tt := range []struct{ name, code string }{
		{"upper case", "FW"},
		{"only digits", "12"},
		{"too long", "abcdefghi"},
		{"a symbol", "f-w"},
		{"a space", "f w"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := exec(`UPDATE items SET shortcode = '` + tt.code + `' WHERE id = 2`); err == nil {
				t.Errorf("the table accepted %q", tt.code)
			}
		})
	}
	if err := exec(`UPDATE items SET shortcode = 'abcdefg8' WHERE id = 3`); err != nil {
		t.Errorf("the longest code was refused: %v", err)
	}

	if err := exec(`UPDATE items SET shortcode = 'fw' WHERE id = 2`); err == nil {
		t.Error("two items at one venue were given fw")
	}
	if err := exec(`UPDATE items SET active = 0 WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	if err := exec(`UPDATE items SET shortcode = 'fw' WHERE id = 2`); err != nil {
		t.Errorf("a retired item held its code: %v", err)
	}
	if err := exec(`UPDATE items SET active = 1 WHERE id = 1`); err == nil {
		t.Error("a retired item came back over a code taken since")
	}

	insertVenue(t, d, 2)
	there := smallMenu()
	there.Categories[0].Items[0].Shortcode = "fw"
	if _, err := d.CreateMenu(ctx, 2, there, menuNow); err != nil {
		t.Errorf("another venue could not use fw: %v", err)
	}
}

// TestTheShortcodeMigrationKeepsEveryItem: 00060 gives every item no code,
// and going down drops the column and its index and keeps every item; up
// again works.
func TestTheShortcodeMigrationKeepsEveryItem(t *testing.T) {
	d := menuDB(t)
	ctx := context.Background()
	if _, err := d.CreateMenu(ctx, 1, smallMenu(), menuNow); err != nil {
		t.Fatal(err)
	}
	w := d.Writer()
	var none int
	if err := w.QueryRowContext(ctx, `SELECT count(*) FROM items WHERE shortcode = ''`).Scan(&none); err != nil || none != 3 {
		t.Errorf("%d of 3 items have no code (%v)", none, err)
	}
	if _, err := w.ExecContext(ctx, `UPDATE items SET shortcode = 'fw' WHERE id = 1`); err != nil {
		t.Fatal(err)
	}

	p, err := d.migrationProvider()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.DownTo(ctx, shortcodeVersion-1); err != nil {
		t.Fatalf("Down: %v", err)
	}
	var items int
	if err := w.QueryRowContext(ctx, `SELECT count(*) FROM items`).Scan(&items); err != nil || items != 3 {
		t.Errorf("down kept %d of 3 items (%v)", items, err)
	}
	var columns string
	if err := w.QueryRowContext(ctx, `SELECT group_concat(name) FROM pragma_table_info('items')`).Scan(&columns); err != nil || strings.Contains(columns, "shortcode") {
		t.Errorf("down left the column: %s (%v)", columns, err)
	}
	var index int
	if err := w.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_schema WHERE name = 'items_shortcode'`).Scan(&index); err != nil || index != 0 {
		t.Errorf("down left the index (%v)", err)
	}

	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("Up again: %v", err)
	}
	if err := w.QueryRowContext(ctx, `SELECT count(*) FROM items WHERE shortcode = ''`).Scan(&none); err != nil || none != 3 {
		t.Errorf("up again: %d of 3 items have no code (%v)", none, err)
	}
}

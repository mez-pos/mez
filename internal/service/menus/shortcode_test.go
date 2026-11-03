package menus

import (
	"context"
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/domain/menu"
)

// TestAShortcodeIsCheckedAndKeptLowercase: what the editor saves is the code
// trimmed and lowercase; one that is too long, has anything but letters and
// digits, or is only digits is refused on the shortcode field (Phase 19
// Task 8).
func TestAShortcodeIsCheckedAndKeptLowercase(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	cat := w.category(t, plain, "Coffee")
	tests := []struct {
		name, code, want string
		refused          bool
	}{
		{"letters", "fc", "fc", false},
		{"upper case is kept lowercase", "CAP", "cap", false},
		{"trimmed", "  md ", "md", false},
		{"letters and digits", "c2", "c2", false},
		{"the longest", "abcdefgh", "abcdefgh", false},
		{"none", "", "", false},
		{"too long", "abcdefghi", "", true},
		{"a symbol", "f-c", "", true},
		{"a space inside", "f c", "", true},
		{"only digits", "12", "", true},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := w.item(plain, cat, "Dish "+string(rune('a'+i)), 10000, "")
			in.Shortcode = tt.code
			id, err := w.s.CreateItem(ctx, plain, in)
			if tt.refused {
				var invalid *Invalid
				if !errors.As(err, &invalid) || invalid.Field != "shortcode" || invalid.Message != menu.ShortcodeRule {
					t.Errorf("err = %v, want the shortcode rule on the shortcode field", err)
				}
				if errors.Is(err, ErrShortcodeTaken) {
					t.Errorf("a malformed code is not a taken one: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("refused: %v", err)
			}
			if got := findItem(w.editor(t, plain), id).Shortcode; got != tt.want {
				t.Errorf("kept %q, want %q", got, tt.want)
			}
		})
	}
}

// TestAShortcodeReachesTheTillAndCanBeCleared: the till's menu carries the
// code, saving one moves the menu version so an open till reloads, and a save
// with none clears it.
func TestAShortcodeReachesTheTillAndCanBeCleared(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	cat := w.category(t, plain, "Coffee")
	in := w.item(plain, cat, "Filter coffee", 6000, "")
	id := w.create(t, plain, in)

	before := w.version(t, plain)
	in.Shortcode = "FC"
	if err := w.s.UpdateItem(ctx, plain, id, in); err != nil {
		t.Fatal(err)
	}
	if got := w.version(t, plain); got != before+1 {
		t.Errorf("version = %d, want %d: a shortcode is a menu edit", got, before+1)
	}
	if got := tillItem(t, w, id).Shortcode; got != "fc" {
		t.Errorf("the till reads %q, want fc", got)
	}

	in.Shortcode = ""
	if err := w.s.UpdateItem(ctx, plain, id, in); err != nil {
		t.Fatal(err)
	}
	if got := findItem(w.editor(t, plain), id).Shortcode; got != "" {
		t.Errorf("after a save with none: %q", got)
	}
	if got := tillItem(t, w, id).Shortcode; got != "" {
		t.Errorf("the till still reads %q", got)
	}
}

// TestAShortcodeIsOneItemsAtAVenue: a code another item has is refused with
// that item's name, whatever its case; the item that has it keeps it on every
// save; another venue may use it; a retired item does not hold it, and comes
// back only once its code is free again.
func TestAShortcodeIsOneItemsAtAVenue(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	cat := w.category(t, plain, "Coffee")
	coffee := w.item(plain, cat, "Filter coffee", 6000, "")
	coffee.Shortcode = "fc"
	coffeeID := w.create(t, plain, coffee)

	taken := func(t *testing.T, err error, want string) {
		t.Helper()
		var invalid *Invalid
		if !errors.Is(err, ErrShortcodeTaken) || !errors.As(err, &invalid) || invalid.Field != "shortcode" || invalid.Message != want {
			t.Errorf("err = %v, want ErrShortcodeTaken saying %q", err, want)
		}
	}

	t.Run("another item is refused, naming the dish", func(t *testing.T) {
		before := w.version(t, plain)
		cold := w.item(plain, cat, "Cold coffee", 22000, "")
		cold.Shortcode = "FC"
		_, err := w.s.CreateItem(ctx, plain, cold)
		taken(t, err, "fc is Filter coffee's shortcode.")
		if got := w.version(t, plain); got != before {
			t.Errorf("a refused save moved the version to %d", got)
		}

		cold.Shortcode = "cc"
		coldID := w.create(t, plain, cold)
		cold.Shortcode = "fc"
		taken(t, w.s.UpdateItem(ctx, plain, coldID, cold), "fc is Filter coffee's shortcode.")
	})

	t.Run("the item that has it keeps it", func(t *testing.T) {
		coffee.Price.Minor = 6500
		if err := w.s.UpdateItem(ctx, plain, coffeeID, coffee); err != nil {
			t.Errorf("saving the item with its own code: %v", err)
		}
	})

	t.Run("another venue may use it", func(t *testing.T) {
		there := w.item(gst, w.elseCat, "Filter kaapi", 6000, "996331")
		there.Shortcode = "fc"
		if _, err := w.s.CreateItem(ctx, gst, there); err != nil {
			t.Errorf("venue %d refused fc: %v", gst, err)
		}
	})

	t.Run("a retired item does not hold it", func(t *testing.T) {
		if err := w.s.SetItemActive(ctx, plain, coffeeID, false); err != nil {
			t.Fatal(err)
		}
		kaapi := w.item(plain, cat, "Filter kaapi", 6000, "")
		kaapi.Shortcode = "fc"
		kaapiID := w.create(t, plain, kaapi)

		// The retired item kept its code, so it cannot come back over the new one.
		if got := findItem(w.editor(t, plain), coffeeID).Shortcode; got != "fc" {
			t.Errorf("the retired item's code = %q, want fc kept", got)
		}
		taken(t, w.s.SetItemActive(ctx, plain, coffeeID, true),
			"fc is Filter kaapi's shortcode now. Give this item another, or none, before bringing it back.")
		// Nor be given it again while retired: it would only be refused later.
		taken(t, w.s.UpdateItem(ctx, plain, coffeeID, coffee), "fc is Filter kaapi's shortcode.")

		// Once the new dish lets it go, the old one comes back with it.
		kaapi.Shortcode = ""
		if err := w.s.UpdateItem(ctx, plain, kaapiID, kaapi); err != nil {
			t.Fatal(err)
		}
		if err := w.s.SetItemActive(ctx, plain, coffeeID, true); err != nil {
			t.Fatalf("bringing it back once its code is free: %v", err)
		}
		if got := tillItem(t, w, coffeeID).Shortcode; got != "fc" {
			t.Errorf("back on the till with %q, want fc", got)
		}
	})

	t.Run("an item with none comes back whatever else is taken", func(t *testing.T) {
		tea := w.create(t, plain, w.item(plain, cat, "Masala chai", 7000, ""))
		if err := w.s.SetItemActive(ctx, plain, tea, false); err != nil {
			t.Fatal(err)
		}
		if err := w.s.SetItemActive(ctx, plain, tea, true); err != nil {
			t.Errorf("bringing back an item with no code: %v", err)
		}
	})
}

func tillItem(t *testing.T, w *world, id int64) menu.Item {
	t.Helper()
	m, err := w.d.Menu(context.Background(), plain)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range m.Items {
		if it.ID == id {
			return it
		}
	}
	t.Fatalf("item %d is not on the till", id)
	return menu.Item{}
}

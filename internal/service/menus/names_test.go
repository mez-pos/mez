package menus

import (
	"context"
	"errors"
	"testing"
)

// nameRefused checks err is the refusal of a name in use, on the name field,
// in words that name the other.
func nameRefused(t *testing.T, err error, want string) {
	t.Helper()
	var invalid *Invalid
	if !errors.Is(err, ErrNameInUse) || !errors.As(err, &invalid) || invalid.Field != "name" {
		t.Fatalf("err = %v, want ErrNameInUse on the name field", err)
	}
	if invalid.Message != want {
		t.Errorf("message = %q,\n want %q", invalid.Message, want)
	}
}

// TestACategoryOfANameInUseIsAsked: a second category whose name reads as
// one in use is refused unless the owner keeps both; a retired one's name
// is free, and a rename is asked only when the name changes (Task 29c1).
func TestACategoryOfANameInUseIsAsked(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	coffee := w.category(t, plain, "Coffee")
	tea := w.category(t, plain, "Tea")

	const words = "There is already a category called Coffee. On the till the two would read the same."
	_, err := w.s.CreateCategory(ctx, plain, CategoryInput{Name: "  coffee "})
	nameRefused(t, err, words)
	err = w.s.RenameCategory(ctx, plain, tea, CategoryInput{Name: "COFFEE"})
	nameRefused(t, err, words)
	if got := categoryNames(w.editor(t, plain)); len(got) != 2 {
		t.Fatalf("categories = %v, want the two, nothing saved", got)
	}

	// Kept: the owner said so.
	second, err := w.s.CreateCategory(ctx, plain, CategoryInput{Name: "Coffee", SameName: true})
	if err != nil {
		t.Fatalf("kept: %v", err)
	}
	// Each saved again under its own name is not asked again.
	for _, id := range []int64{coffee, second} {
		if err := w.s.RenameCategory(ctx, plain, id, CategoryInput{Name: "Coffee"}); err != nil {
			t.Errorf("category %d renamed to its own name: %v", id, err)
		}
	}
	// A name in another case is its own still.
	if err := w.s.RenameCategory(ctx, plain, tea, CategoryInput{Name: "TEA"}); err != nil {
		t.Errorf("Tea as TEA: %v", err)
	}

	// A retired category's name is free.
	if err := w.s.SetCategoryActive(ctx, plain, tea, false); err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.CreateCategory(ctx, plain, CategoryInput{Name: "Tea"}); err != nil {
		t.Errorf("a retired one's name: %v", err)
	}
	// Another venue's names are not this one's.
	if _, err := w.s.CreateCategory(ctx, gst, CategoryInput{Name: "Coffee"}); err != nil {
		t.Errorf("another venue's: %v", err)
	}
}

// TestAnItemOfANameInUseIsAsked: an item whose name reads as another's in
// use, in any category, is refused unless the owner keeps both, the words
// naming the other's category; its own name kept through an edit is not
// asked again (Task 29c1).
func TestAnItemOfANameInUseIsAsked(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	hot := w.category(t, plain, "Hot coffee")
	iced := w.category(t, plain, "Iced coffee")
	latte := w.create(t, plain, w.item(plain, hot, "Latte", 18000, ""))
	mocha := w.create(t, plain, w.item(plain, iced, "Mocha", 20000, ""))

	const words = "Hot coffee already has an item called Latte. Tickets and bills print the name alone, so the two would read the same."
	_, err := w.s.CreateItem(ctx, plain, w.item(plain, iced, "latte", 19000, ""))
	nameRefused(t, err, words)
	_, err = w.s.CreateItem(ctx, plain, w.item(plain, hot, "Latte", 19000, ""))
	nameRefused(t, err, words)
	err = w.s.UpdateItem(ctx, plain, mocha, w.item(plain, iced, "Latte", 20000, ""))
	nameRefused(t, err, words)
	if got := findItem(w.editor(t, plain), mocha).Name; got != "Mocha" {
		t.Fatalf("Mocha is now %q: a refused edit saved", got)
	}

	// Kept: the owner said so.
	icedLatte := w.create(t, plain, func() ItemInput {
		in := w.item(plain, iced, "Latte", 19000, "")
		in.SameName = true
		return in
	}())
	// Either, edited with its name as it was, is not asked again.
	for _, id := range []int64{latte, icedLatte} {
		if err := w.s.UpdateItem(ctx, plain, id, w.item(plain, iced, "Latte", 21000, "")); err != nil {
			t.Errorf("item %d edited, its name kept: %v", id, err)
		}
	}

	// A retired item's name is free.
	if err := w.s.SetItemActive(ctx, plain, mocha, false); err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.CreateItem(ctx, plain, w.item(plain, hot, "Mocha", 20000, "")); err != nil {
		t.Errorf("a retired one's name: %v", err)
	}
}

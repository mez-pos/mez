package menus

import (
	"context"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
)

// A menu write that would first let a dish be rung below zero is refused,
// naming the dish and the choices (ADR-546, EB-5, Phase 20 Task 4b).

// sandwichWorld is venue 1 with a 220 sandwich offering "Swap the side"
// (No fries at -20, Salad instead) and a 40 chai offering nothing.
type sandwichWorld struct {
	*world
	sandwich, chai, side int64
}

func newSandwichWorld(t *testing.T) sandwichWorld {
	t.Helper()
	w := newWorld(t)
	ctx := context.Background()
	cat := w.category(t, plain, "Sandwiches")
	sw := sandwichWorld{world: w}
	sw.sandwich = w.create(t, plain, w.item(plain, cat, "Paneer Tikka Sandwich", 22000, ""))
	sw.chai = w.create(t, plain, w.item(plain, cat, "Cutting chai", 4000, ""))
	var err error
	if sw.side, err = w.s.CreateGroup(ctx, plain, sideInput()); err != nil {
		t.Fatal(err)
	}
	if err := w.s.SetItemGroups(ctx, plain, sw.sandwich, []int64{sw.side}); err != nil {
		t.Fatal(err)
	}
	w.nudged = nil
	return sw
}

func sideInput(more ...ModifierInput) GroupInput {
	return GroupInput{Name: "Swap the side", MinSelect: 0, MaxSelect: 1, Modifiers: append([]ModifierInput{
		choice("No fries", -2000, false), choice("Salad instead", 0, false),
	}, more...)}
}

// sideWith is the saved group with more choices on the end, its own kept by id.
func (sw sandwichWorld) sideWith(t *testing.T, more ...ModifierInput) GroupInput {
	t.Helper()
	g := sw.group(t, plain, sw.side)
	in := GroupInput{Name: g.Name, MinSelect: g.MinSelect, MaxSelect: g.MaxSelect}
	for _, m := range g.Modifiers {
		in.Modifiers = append(in.Modifiers, ModifierInput{ID: m.ID, Name: m.Name, Price: m.Price, IsDefault: m.IsDefault, Kind: m.Kind})
	}
	in.Modifiers = append(in.Modifiers, more...)
	return in
}

// refused checks a write was refused on field, naming the dish, and that
// nothing was written and nobody told.
func (sw sandwichWorld) refused(t *testing.T, err error, field, says string, before int64) {
	t.Helper()
	if err == nil {
		t.Fatal("the write went through")
	}
	if fieldOf(err) != field {
		t.Errorf("refused on %q (%v), want %q", fieldOf(err), err, field)
	}
	if !strings.Contains(err.Error(), says) {
		t.Errorf("refusal %q does not say %q", err, says)
	}
	if v := sw.version(t, plain); v != before {
		t.Errorf("the menu moved from version %d to %d", before, v)
	}
	if len(sw.nudged) != 0 {
		t.Errorf("a refused edit told the stream: %v", sw.nudged)
	}
}

func TestAWriteThatTakesADishBelowZeroIsRefused(t *testing.T) {
	ctx := context.Background()
	half := choice("Half portion", -25000, false)
	tests := []struct {
		name  string
		write func(t *testing.T, sw sandwichWorld) error
		field string
		says  string
	}{
		{"a choice priced below the dish", func(t *testing.T, sw sandwichWorld) error {
			return sw.s.UpdateGroup(ctx, plain, sw.side, sw.sideWith(t, half))
		}, "modifiers", "Paneer Tikka Sandwich with Half portion would come to -30.00"},
		// EB-5: a removal at -500 picked to start.
		{"a removal at -500 picked to start", func(t *testing.T, sw sandwichWorld) error {
			in := sw.sideWith(t)
			in.MaxSelect = 2
			in.Modifiers = append(in.Modifiers, ModifierInput{Name: "No paneer", Price: money.Amount{Minor: -50000, Currency: "INR"}, IsDefault: true, Kind: order.ModifierRemoval})
			return sw.s.UpdateGroup(ctx, plain, sw.side, in)
		}, "modifiers", "Paneer Tikka Sandwich with No paneer and No fries would come to -300.00"},
		{"the dish priced below its choices", func(t *testing.T, sw sandwichWorld) error {
			in := sw.item(plain, sw.editor(t, plain).Items[0].CategoryID, "Paneer Tikka Sandwich", 1500, "")
			return sw.s.UpdateItem(ctx, plain, sw.sandwich, in)
		}, "price", "Paneer Tikka Sandwich with No fries would come to -5.00"},
		{"a dish offered a group that takes it below", func(t *testing.T, sw sandwichWorld) error {
			return sw.s.SetItemGroups(ctx, plain, sw.chai, []int64{sw.side})
		}, "ids", "Cutting chai with No fries would come to -"},
		{"a menu file with a new dish that offers the group", func(t *testing.T, sw sandwichWorld) error {
			_, err := sw.s.ImportMenu(ctx, plain, []byte("Category,Name,Price,Choices\nSandwiches,Kids sandwich,15,Swap the side\n"))
			return err
		}, "file", "Kids sandwich with No fries would come to -5.00"},
		{"a price file that lowers the dish", func(t *testing.T, sw sandwichWorld) error {
			_, err := sw.s.ApplyPrices(ctx, plain, []byte("Category,Name,Price\nSandwiches,Paneer Tikka Sandwich,10\n"), sw.version(t, plain))
			return err
		}, "file", "Paneer Tikka Sandwich with No fries would come to -10.00"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sw := newSandwichWorld(t)
			if tt.name == "a dish offered a group that takes it below" {
				// The chai at 15, below what No fries takes off.
				in := sw.item(plain, sw.editor(t, plain).Items[0].CategoryID, "Cutting chai", 1500, "")
				if err := sw.s.UpdateItem(ctx, plain, sw.chai, in); err != nil {
					t.Fatal(err)
				}
				sw.nudged = nil
			}
			before := sw.version(t, plain)
			sw.refused(t, tt.write(t, sw), tt.field, tt.says, before)
		})
	}
}

// TestSomethingBroughtBackBelowZeroIsRefused: a group or a dish that would
// come back able to be rung below zero stays retired, and says why.
func TestSomethingBroughtBackBelowZeroIsRefused(t *testing.T) {
	ctx := context.Background()

	t.Run("a group", func(t *testing.T) {
		sw := newSandwichWorld(t)
		if err := sw.s.SetGroupActive(ctx, plain, sw.side, false); err != nil {
			t.Fatal(err)
		}
		// Retired, it is on no dish's sheet: priced below the dish, it is saved.
		if err := sw.s.UpdateGroup(ctx, plain, sw.side, sw.sideWith(t, choice("Half portion", -25000, false))); err != nil {
			t.Fatalf("a retired group's choices: %v", err)
		}
		sw.nudged = nil
		sw.refused(t, sw.s.SetGroupActive(ctx, plain, sw.side, true), "", "Paneer Tikka Sandwich with Half portion", sw.version(t, plain))
	})

	t.Run("a category", func(t *testing.T) {
		sw := newSandwichWorld(t)
		cat := sw.editor(t, plain).Items[0].CategoryID
		if err := sw.s.SetCategoryActive(ctx, plain, cat, false); err != nil {
			t.Fatal(err)
		}
		// Its dishes are off the till with it: a choice that takes the
		// sandwich below zero is saved meanwhile.
		if err := sw.s.UpdateGroup(ctx, plain, sw.side, sw.sideWith(t, choice("Half portion", -25000, false))); err != nil {
			t.Fatalf("a group offered only in a retired category: %v", err)
		}
		sw.nudged = nil
		sw.refused(t, sw.s.SetCategoryActive(ctx, plain, cat, true), "", "Paneer Tikka Sandwich with Half portion would come to -30.00", sw.version(t, plain))
	})

	t.Run("a dish", func(t *testing.T) {
		sw := newSandwichWorld(t)
		if err := sw.s.SetItemActive(ctx, plain, sw.sandwich, false); err != nil {
			t.Fatal(err)
		}
		in := sw.item(plain, sw.editor(t, plain).Items[0].CategoryID, "Paneer Tikka Sandwich", 1000, "")
		if err := sw.s.UpdateItem(ctx, plain, sw.sandwich, in); err != nil {
			t.Fatalf("a retired dish's price: %v", err)
		}
		sw.nudged = nil
		sw.refused(t, sw.s.SetItemActive(ctx, plain, sw.sandwich, true), "", "Paneer Tikka Sandwich with No fries would come to -10.00", sw.version(t, plain))
	})
}

// TestADishAtExactlyNothingIsSaved: exactly nothing is a line (ADR-546).
func TestADishAtExactlyNothingIsSaved(t *testing.T) {
	sw := newSandwichWorld(t)
	if err := sw.s.UpdateGroup(context.Background(), plain, sw.side, sw.sideWith(t, choice("Half portion", -22000, false))); err != nil {
		t.Fatalf("a sandwich that can come to 0.00: %v", err)
	}
}

// TestAMenuAlreadyBelowZeroCanStillBeEdited: a dish saved below zero before
// this rule does not stop other edits, nor one that brings it nearer zero;
// one that takes it further below is refused.
func TestAMenuAlreadyBelowZeroCanStillBeEdited(t *testing.T) {
	ctx := context.Background()
	sw := newSandwichWorld(t)
	if _, err := sw.d.Writer().ExecContext(ctx, `UPDATE modifiers SET price = -30000 WHERE name = 'No fries'`); err != nil {
		t.Fatal(err)
	}
	if _, err := sw.s.CreateCategory(ctx, plain, CategoryInput{Name: "Drinks"}); err != nil {
		t.Errorf("another edit on a menu with a dish below zero: %v", err)
	}
	g := sw.sideWith(t)
	g.Name = "Swap your side"
	if err := sw.s.UpdateGroup(ctx, plain, sw.side, g); err != nil {
		t.Errorf("renaming the group, the dish no further below: %v", err)
	}
	g = sw.sideWith(t)
	g.Modifiers[0].Price.Minor = -25000
	if err := sw.s.UpdateGroup(ctx, plain, sw.side, g); err != nil {
		t.Errorf("bringing it nearer zero: %v", err)
	}
	g = sw.sideWith(t)
	g.Modifiers[0].Price.Minor = -26000
	sw.nudged = nil
	sw.refused(t, sw.s.UpdateGroup(ctx, plain, sw.side, g), "modifiers", "would come to -40.00", sw.version(t, plain))
}

// TestDroppingTheGroupThatTakesADishBelowIsSaved: the way out of a dish
// already below zero is open: the group it offers taken off it.
func TestDroppingTheGroupThatTakesADishBelowIsSaved(t *testing.T) {
	ctx := context.Background()
	sw := newSandwichWorld(t)
	if _, err := sw.d.Writer().ExecContext(ctx, `UPDATE modifiers SET price = -30000 WHERE name = 'No fries'`); err != nil {
		t.Fatal(err)
	}
	if err := sw.s.SetItemGroups(ctx, plain, sw.sandwich, nil); err != nil {
		t.Errorf("taking the group off the dish: %v", err)
	}
}

// TestAMenuTheTillCannotReadCanStillBeMended: a row written by hand that the
// menu read refuses stops the till; the editor's edits run as before the
// check, so it can be put right (a review's MEDIUM).
func TestAMenuTheTillCannotReadCanStillBeMended(t *testing.T) {
	ctx := context.Background()
	sw := newSandwichWorld(t)
	if _, err := sw.d.Writer().ExecContext(ctx, `UPDATE modifiers SET price = -9223372036854775808 WHERE name = 'No fries'`); err != nil {
		t.Fatal(err)
	}
	if _, err := sw.d.Menu(ctx, plain); err == nil {
		t.Fatal("the menu read takes a price money cannot hold")
	}
	g := sw.sideWith(t)
	g.Modifiers[0].Price.Minor = -2000
	if err := sw.s.UpdateGroup(ctx, plain, sw.side, g); err != nil {
		t.Fatalf("mending the price: %v", err)
	}
	if _, err := sw.d.Menu(ctx, plain); err != nil {
		t.Errorf("the menu after mending it: %v", err)
	}
}

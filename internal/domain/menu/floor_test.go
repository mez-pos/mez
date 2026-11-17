package menu

import (
	"math"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
)

// sandwiches is a menu with a sandwich that can swap its side and leave
// things out, a toast that needs its bread, and a chai that can leave
// things out too: prices in paise.
func sandwiches(sandwich, chai, half int64) Menu {
	return Menu{
		Version: 1, Currency: "INR",
		Items: []Item{
			{ID: 1, Name: "Paneer Tikka Sandwich", Price: inr(sandwich), Groups: []int64{20, 21}},
			{ID: 2, Name: "Toast", Price: inr(5000), Groups: []int64{22, 99}},
			{ID: 3, Name: "Cutting chai", Price: inr(chai), Groups: []int64{21}},
		},
		Groups: []ModifierGroup{
			{ID: 20, Name: "Swap the side", MinSelect: 0, MaxSelect: 1, Modifiers: []Modifier{
				{ID: 200, Name: "No fries", Price: inr(-2000)},
				{ID: 201, Name: "Salad instead", Price: inr(0)},
				{ID: 202, Name: "Half portion", Price: inr(half)},
			}},
			{ID: 21, Name: "Leave out", MinSelect: 0, MaxSelect: 3, Modifiers: []Modifier{
				{ID: 210, Name: "No onion", Price: inr(0), Kind: order.ModifierRemoval},
				{ID: 211, Name: "No cheese", Price: inr(-3000), Kind: order.ModifierRemoval},
				{ID: 212, Name: "No paneer", Price: inr(-6000), Kind: order.ModifierRemoval},
			}},
			{ID: 22, Name: "Bread", MinSelect: 1, MaxSelect: 1, Modifiers: []Modifier{
				{ID: 220, Name: "Brown", Price: inr(1000)},
				{ID: 221, Name: "White", Price: inr(0), IsDefault: true},
			}},
		},
	}
}

func names(mods []Modifier) []string {
	out := make([]string, len(mods))
	for i, m := range mods {
		out[i] = m.Name
	}
	return out
}

func TestTheFloorIsTheLeastTheBoundsAllow(t *testing.T) {
	m := sandwiches(22000, 800, -25000)
	required := Menu{Currency: "INR",
		Items: []Item{{ID: 9, Name: "Thali", Price: inr(1000), Groups: []int64{30}}},
		Groups: []ModifierGroup{{ID: 30, Name: "Two of", MinSelect: 2, MaxSelect: 2, Modifiers: []Modifier{
			{ID: 300, Name: "Rice", Price: inr(500)}, {ID: 301, Name: "Less dal", Price: inr(-100)},
			{ID: 302, Name: "No papad", Price: inr(-200)}, {ID: 303, Name: "No curd", Price: inr(-300)},
		}}},
	}
	tests := []struct {
		name  string
		m     Menu
		item  int
		least int64
		off   []string
	}{
		// One side at most, the one that takes most off; every removal below zero.
		{"one of a pick-one, all of a pick-any", m, 0, 22000 - 25000 - 6000 - 3000, []string{"Half portion", "No paneer", "No cheese"}},
		// A required choice is the cheapest, even at nothing; a group the menu no longer has offers nothing.
		{"the cheapest required choice", m, 1, 5000, []string{}},
		{"a small dish, the same removals", m, 2, 800 - 6000 - 3000, []string{"No paneer", "No cheese"}},
		// Two must be taken: the two that take most off, not three.
		{"as many as must be taken, no more", required, 0, 1000 - 300 - 200, []string{"No curd", "No papad"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := tt.m.Floor(tt.m.Items[tt.item])
			if f.Least != inr(tt.least) {
				t.Errorf("least = %d, want %d", f.Least.Minor, tt.least)
			}
			if got := names(f.Off); len(got) != len(tt.off) || (len(got) > 0 && !equalStrings(got, tt.off)) {
				t.Errorf("off = %v, want %v", got, tt.off)
			}
		})
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestNewlyBelowZero(t *testing.T) {
	withNewDish := sandwiches(22000, 10000, -2000)
	withNewDish.Items = append(withNewDish.Items, Item{ID: 4, Name: "Kids toast", Price: inr(2000), Groups: []int64{21}})
	tests := []struct {
		name   string
		before Menu
		after  Menu
		want   string // the dish refused, or "" for none
	}{
		{"nothing changed, all above zero", sandwiches(22000, 10000, -2000), sandwiches(22000, 10000, -2000), ""},
		{"a choice priced to take a dish below", sandwiches(22000, 10000, -2000), sandwiches(22000, 10000, -25000), "Paneer Tikka Sandwich"},
		{"a dish priced below its choices", sandwiches(22000, 10000, -2000), sandwiches(22000, 800, -2000), "Cutting chai"},
		{"a dish new to the menu that is", sandwiches(22000, 10000, -2000), withNewDish, "Kids toast"},
		{"one already below, no further", sandwiches(22000, 800, -25000), sandwiches(22000, 800, -25000), ""},
		{"one already below, less far", sandwiches(22000, 800, -25000), sandwiches(22000, 900, -24000), ""},
		{"one already below, further", sandwiches(22000, 800, -25000), sandwiches(22000, 800, -26000), "Paneer Tikka Sandwich"},
		{"the first in menu order", sandwiches(22000, 10000, -2000), sandwiches(22000, 800, -25000), "Paneer Tikka Sandwich"},
		{"a dish taken off the menu", sandwiches(22000, 800, -2000), Menu{Currency: "INR"}, ""},
		// One write mends the sandwich and breaks the chai: the chai is named.
		{"one mended and another broken", sandwiches(22000, 10000, -25000), sandwiches(22000, 800, -2000), "Cutting chai"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, ok := NewlyBelowZero(tt.before, tt.after)
			if got := map[bool]string{true: f.Item.Name, false: ""}[ok]; got != tt.want {
				t.Errorf("refused %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTheRefusalNamesTheDishAndTheChoices(t *testing.T) {
	m := sandwiches(22000, 2500, -25000)
	tests := []struct {
		item int
		want string
	}{
		{0, "Paneer Tikka Sandwich with Half portion, No paneer and No cheese would come to -120.00, less than nothing, and could not be sold. Price the choices nearer zero, or the dish higher."},
		{2, "Cutting chai with No paneer and No cheese would come to -65.00, less than nothing, and could not be sold. Price the choices nearer zero, or the dish higher."},
	}
	for _, tt := range tests {
		f := m.Floor(m.Items[tt.item])
		if got := f.Refusal(); got != tt.want {
			t.Errorf("refusal\n got: %s\nwant: %s", got, tt.want)
		}
	}
	one := Floor{Item: Item{Name: "Masala chai"}, Least: inr(-50), Off: []Modifier{{Name: "No sugar"}}}
	if got := one.Refusal(); got != "Masala chai with No sugar would come to -0.50, less than nothing, and could not be sold. Price the choice nearer zero, or the dish higher." {
		t.Errorf("one choice: %s", got)
	}
}

// TestAFloorPastWhatAnAmountHolds: the sum is exact and held to what an
// amount can hold, so an absurd price neither stops the check nor turns a
// dish's sign (a review's MEDIUM: an overflow failed every later edit).
func TestAFloorPastWhatAnAmountHolds(t *testing.T) {
	huge := int64(math.MaxInt64 - 1)
	dish := func(price int64, prices ...int64) Menu {
		g := ModifierGroup{ID: 40, Name: "All of", MinSelect: int64(len(prices)), MaxSelect: int64(len(prices))}
		for i, p := range prices {
			g.Modifiers = append(g.Modifiers, Modifier{ID: 400 + int64(i), Name: "Choice", Price: inr(p)})
		}
		return Menu{Currency: "INR", Items: []Item{{ID: 1, Name: "Dish", Price: inr(price), Groups: []int64{40}}}, Groups: []ModifierGroup{g}}
	}
	tests := []struct {
		name  string
		m     Menu
		least int64
	}{
		{"above what it holds", dish(huge, huge), math.MaxInt64},
		{"below what it holds", dish(0, -huge, -huge), -math.MaxInt64},
		{"past it on the way, back within it", dish(huge, huge, -huge), huge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if f := tt.m.Floor(tt.m.Items[0]); f.Least.Minor != tt.least {
				t.Errorf("least = %d, want %d", f.Least.Minor, tt.least)
			}
		})
	}
	// Far below zero is a refusal, and far above it is none.
	if _, ok := NewlyBelowZero(Menu{Currency: "INR"}, dish(0, -huge, -huge)); !ok {
		t.Error("a dish far below zero was not refused")
	}
	if _, ok := NewlyBelowZero(Menu{Currency: "INR"}, dish(huge, huge)); ok {
		t.Error("a dish far above zero was refused")
	}
}

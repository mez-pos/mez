package menu

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

var ringAt = time.Date(2026, 10, 5, 6, 0, 0, 0, time.UTC)

func inr(minor int64) money.Amount { return money.Amount{Minor: minor, Currency: "INR"} }

// cafe is a menu with a coffee that needs a milk and may take up to two
// extras, a brownie with no choices, and a soup that is sold out until
// tomorrow.
func cafe() Menu {
	tomorrow := ringAt.Add(18 * time.Hour)
	return Menu{
		Version: 3, Currency: "INR",
		Items: []Item{
			{ID: 1, Name: "Flat white", Price: inr(18000), HSN: "996331", TaxRate: tax.RateFromBP(500), Station: "bar", Course: 1, Groups: []int64{10, 11}},
			{ID: 2, Name: "Brownie", Price: inr(12000), Station: "kitchen", TaxExempt: true},
			{ID: 3, Name: "Soup", Price: inr(9000), Station: "kitchen", SoldOutUntil: &tomorrow},
		},
		Groups: []ModifierGroup{
			{ID: 11, Name: "Extras", MinSelect: 0, MaxSelect: 2, Modifiers: []Modifier{
				{ID: 110, Name: "Extra shot", Price: inr(5000)},
				{ID: 111, Name: "Vanilla", Price: inr(3000)},
				{ID: 112, Name: "Less milk", Price: inr(-1000)},
			}},
			{ID: 10, Name: "Milk", MinSelect: 1, MaxSelect: 1, Modifiers: []Modifier{
				{ID: 100, Name: "Dairy", IsDefault: true, Price: inr(0)},
				{ID: 101, Name: "Oat", Price: inr(4000)},
			}},
			{ID: 12, Name: "Another dish's", MinSelect: 0, MaxSelect: 1, Modifiers: []Modifier{{ID: 120, Name: "Cream", Price: inr(2000)}}},
			{ID: 13, Name: "Leave out", MinSelect: 0, MaxSelect: 3, Modifiers: []Modifier{
				{ID: 130, Name: "No sugar", Price: inr(0), Kind: order.ModifierRemoval},
				{ID: 131, Name: "Nut allergy", Price: inr(0), Kind: order.ModifierAllergy},
				{ID: 132, Name: "Cinnamon", Price: inr(0), Kind: order.ModifierChoice},
			}},
		},
	}
}

func TestRing(t *testing.T) {
	// Asked for extras first and out of order: the line has the item's
	// groups in its own order, and each group's choices in the menu's.
	got, err := cafe().Ring(Pick{ItemID: 1, ModifierIDs: []int64{111, 110, 101}, Qty: 2}, ringAt)
	if err != nil {
		t.Fatal(err)
	}
	want := order.LineAdded{
		ItemID: 1, Name: "Flat white", Qty: 2, UnitPrice: inr(18000),
		Modifiers: []order.Modifier{
			{ModifierID: 101, Name: "Oat", Price: inr(4000)},
			{ModifierID: 110, Name: "Extra shot", Price: inr(5000)},
			{ModifierID: 111, Name: "Vanilla", Price: inr(3000)},
		},
		Course: 1, Station: "bar", TaxRate: tax.RateFromBP(500), HSN: "996331",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}

	value, err := LineValue(got)
	if err != nil {
		t.Fatal(err)
	}
	if value != inr(60000) {
		t.Errorf("two at 180 + 40 + 50 + 30 come to %v, want 600.00", value)
	}
}

// A removal and an allergy keep their kind on the line; a plain choice keeps
// none, as a line rung before kinds existed (ADR-445).
func TestRingKeepsKinds(t *testing.T) {
	m := cafe()
	m.Items[0].Groups = append(m.Items[0].Groups, 13)
	got, err := m.Ring(Pick{ItemID: 1, ModifierIDs: []int64{100, 130, 131, 132}, Qty: 1}, ringAt)
	if err != nil {
		t.Fatal(err)
	}
	want := []order.Modifier{
		{ModifierID: 100, Name: "Dairy", Price: inr(0)},
		{ModifierID: 130, Name: "No sugar", Price: inr(0), Kind: order.ModifierRemoval},
		{ModifierID: 131, Name: "Nut allergy", Price: inr(0), Kind: order.ModifierAllergy},
		{ModifierID: 132, Name: "Cinnamon", Price: inr(0)},
	}
	if !reflect.DeepEqual(got.Modifiers, want) {
		t.Errorf("got  %+v\nwant %+v", got.Modifiers, want)
	}
}

func TestRingWithNoChoices(t *testing.T) {
	got, err := cafe().Ring(Pick{ItemID: 2, Qty: 1}, ringAt)
	if err != nil {
		t.Fatal(err)
	}
	// An empty list and not none: it is what a till sends, and what the
	// event stores.
	if got.Modifiers == nil || len(got.Modifiers) != 0 {
		t.Errorf("modifiers = %#v, want an empty list", got.Modifiers)
	}
	if !got.TaxExempt || got.Station != "kitchen" || got.Course != 0 {
		t.Errorf("line = %+v", got)
	}
}

// A line copies its class's word that the price includes tax, as it copies
// the rate (ADR-683): goods at a printed MRP keep it whatever the class
// says later.
func TestRingCopiesAPriceThatIncludesTax(t *testing.T) {
	m := cafe()
	m.Items = append(m.Items, Item{ID: 4, Name: "Water 1l", Price: inr(2000), HSN: "2201", TaxRate: tax.RateFromBP(1800), PriceIncludesTax: true, Station: "bar"})
	got, err := m.Ring(Pick{ItemID: 4, Qty: 1}, ringAt)
	if err != nil {
		t.Fatal(err)
	}
	if !got.PriceIncludesTax || got.TaxRate != tax.RateFromBP(1800) || got.HSN != "2201" {
		t.Errorf("line = %+v, want 18%% inside its price under 2201", got)
	}
	if plain, err := m.Ring(Pick{ItemID: 2, Qty: 1}, ringAt); err != nil || plain.PriceIncludesTax {
		t.Errorf("a dish's line = %+v, %v: its price is as the venue prices", plain, err)
	}
}

func TestRingANegativeChoice(t *testing.T) {
	got, err := cafe().Ring(Pick{ItemID: 1, ModifierIDs: []int64{100, 112}, Qty: 3}, ringAt)
	if err != nil {
		t.Fatal(err)
	}
	value, err := LineValue(got)
	if err != nil {
		t.Fatal(err)
	}
	if value != inr(51000) {
		t.Errorf("three at 180 + 0 - 10 come to %v, want 510.00", value)
	}
}

func TestRingRefuses(t *testing.T) {
	tests := []struct {
		name string
		pick Pick
		want error
		item string
	}{
		{"a dish the menu does not have", Pick{ItemID: 99, Qty: 1}, ErrNoSuchItem, ""},
		{"a sold-out dish", Pick{ItemID: 3, Qty: 1}, ErrSoldOut, "Soup"},
		{"none of it", Pick{ItemID: 2, Qty: 0}, ErrPickQty, "Brownie"},
		{"a negative count", Pick{ItemID: 2, Qty: -1}, ErrPickQty, "Brownie"},
		{"more than the cart allows", Pick{ItemID: 2, Qty: MaxPickQty + 1}, ErrPickQty, "Brownie"},
		{"a required group left empty", Pick{ItemID: 1, Qty: 1}, ErrChoices, "Flat white"},
		{"two of a choose-one", Pick{ItemID: 1, ModifierIDs: []int64{100, 101}, Qty: 1}, ErrChoices, "Flat white"},
		{"more than a group allows", Pick{ItemID: 1, ModifierIDs: []int64{100, 110, 111, 112}, Qty: 1}, ErrChoices, "Flat white"},
		{"the same choice twice", Pick{ItemID: 1, ModifierIDs: []int64{100, 110, 110}, Qty: 1}, ErrChoices, "Flat white"},
		{"a choice from another dish's group", Pick{ItemID: 1, ModifierIDs: []int64{100, 120}, Qty: 1}, ErrChoices, "Flat white"},
		{"a choice on a dish with none", Pick{ItemID: 2, ModifierIDs: []int64{100}, Qty: 1}, ErrChoices, "Brownie"},
		{"a choice that does not exist", Pick{ItemID: 1, ModifierIDs: []int64{100, 999}, Qty: 1}, ErrChoices, "Flat white"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := cafe().Ring(tt.pick, ringAt)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			var pe *PickError
			if !errors.As(err, &pe) || pe.Item != tt.item || pe.ItemID != tt.pick.ItemID {
				t.Errorf("refused as %+v, want it to name %q", pe, tt.item)
			}
		})
	}
}

// TestRingRefusesALineBelowZero: a choice may take money off, the line may
// not come below nothing (ADR-546), whatever the count.
func TestRingRefusesALineBelowZero(t *testing.T) {
	withChai := func(price int64) Menu {
		m := cafe()
		m.Items = append(m.Items, Item{ID: 4, Name: "Cutting chai", Price: inr(price), Station: "bar", Groups: []int64{11}})
		return m
	}
	tests := []struct {
		name  string
		price int64
		qty   int64
		want  error
	}{
		{"a paisa above what it takes off", 1001, 1, nil},
		{"exactly what it takes off", 1000, 3, nil},
		{"a paisa below", 999, 1, ErrBelowZero},
		{"more of them is still below", 800, 5, ErrBelowZero},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := withChai(tt.price).Ring(Pick{ItemID: 4, ModifierIDs: []int64{112}, Qty: tt.qty}, ringAt)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if tt.want != nil {
				var pe *PickError
				if !errors.As(err, &pe) || pe.Item != "Cutting chai" {
					t.Errorf("refused as %+v, want it to name the dish", pe)
				}
				return
			}
			if got.Qty != tt.qty {
				t.Errorf("qty = %d, want %d", got.Qty, tt.qty)
			}
			if v, err := LineValue(got); err != nil || v.Minor != (tt.price-1000)*tt.qty {
				t.Errorf("value = %v, %v, want %d", v, err, (tt.price-1000)*tt.qty)
			}
		})
	}
}

// TestRingChoicesLeavesTheSignToTheLine: a line already on a bill keeps its
// own price, so its choices are rung without the menu's sign check, and the
// dish's bounds still hold.
func TestRingChoicesLeavesTheSignToTheLine(t *testing.T) {
	m := cafe()
	m.Items = append(m.Items, Item{ID: 4, Name: "Cutting chai", Price: inr(800), Station: "bar", Groups: []int64{11}})
	if _, err := m.Ring(Pick{ItemID: 4, ModifierIDs: []int64{112}, Qty: 1}, ringAt); !errors.Is(err, ErrBelowZero) {
		t.Fatalf("Ring: err = %v, want ErrBelowZero", err)
	}
	got, err := m.RingChoices(Pick{ItemID: 4, ModifierIDs: []int64{112}, Qty: 1}, ringAt)
	if err != nil {
		t.Fatal(err)
	}
	if want := []order.Modifier{{ModifierID: 112, Name: "Less milk", Price: inr(-1000)}}; !reflect.DeepEqual(got, want) {
		t.Errorf("choices = %+v, want %+v", got, want)
	}
	if _, err := m.RingChoices(Pick{ItemID: 4, ModifierIDs: []int64{110, 111, 112}, Qty: 1}, ringAt); !errors.Is(err, ErrChoices) {
		t.Errorf("three where two are allowed: err = %v, want ErrChoices", err)
	}
}

func TestRingOnceSoldOutIsOver(t *testing.T) {
	m := cafe()
	if _, err := m.Ring(Pick{ItemID: 3, Qty: 1}, *m.Items[2].SoldOutUntil); err != nil {
		t.Errorf("at the moment it is back on sale: %v", err)
	}
}

func TestLineValueRefusesOverflow(t *testing.T) {
	_, err := LineValue(order.LineAdded{Qty: 20, UnitPrice: inr(1 << 62)})
	if !errors.Is(err, money.ErrOverflow) {
		t.Errorf("err = %v, want an overflow", err)
	}
}

// TestRingCopiesTheDishsPacking: a line carries its dish's packing as the
// menu has it, whatever it is rung onto: the order prices it or does not
// (ADR-627). A dish with none rings a line with none, which writes no key.
func TestRingCopiesTheDishsPacking(t *testing.T) {
	m := cafe()
	m.Items[1].Packing = inr(1000)
	got, err := m.Ring(Pick{ItemID: 2, Qty: 3}, ringAt)
	if err != nil {
		t.Fatal(err)
	}
	if got.Packing != inr(1000) || got.UnitPrice != inr(12000) {
		t.Errorf("packing %+v, unit price %+v; want 10.00 beside 120.00", got.Packing, got.UnitPrice)
	}
	// What a line comes to before it is on an order is the dish and its
	// choices: the order adds the packing where the food leaves.
	if v, err := LineValue(got); err != nil || v != inr(36000) {
		t.Errorf("LineValue = %+v, %v", v, err)
	}

	plain, err := cafe().Ring(Pick{ItemID: 2, Qty: 1}, ringAt)
	if err != nil {
		t.Fatal(err)
	}
	// Unset, not zero in the venue's currency: what a stored line reads back as.
	if plain.Packing != (money.Amount{}) {
		t.Errorf("a dish with no packing rings %+v", plain.Packing)
	}
	m.Items[1].Packing = inr(0)
	if zero, err := m.Ring(Pick{ItemID: 2, Qty: 1}, ringAt); err != nil || zero.Packing != (money.Amount{}) {
		t.Errorf("a dish with a packing of zero rings %+v, %v", zero.Packing, err)
	}
}

// TestLineValueAway: food that leaves is valued with its packing, for each
// one; a line with none is valued as LineValue values it (ADR-631).
func TestLineValueAway(t *testing.T) {
	m := cafe()
	m.Items[0].Packing = inr(1000)
	// Two flat whites at 180.00 with oat at 40.00, 10.00 each to pack.
	packed, err := m.Ring(Pick{ItemID: 1, ModifierIDs: []int64{101}, Qty: 2}, ringAt)
	if err != nil {
		t.Fatal(err)
	}
	if v, err := LineValue(packed); err != nil || v != inr(44000) {
		t.Errorf("LineValue = %+v, %v, want 440.00", v, err)
	}
	if v, err := LineValueAway(packed); err != nil || v != inr(46000) {
		t.Errorf("LineValueAway = %+v, %v, want 460.00", v, err)
	}
	plain, err := cafe().Ring(Pick{ItemID: 1, ModifierIDs: []int64{101}, Qty: 2}, ringAt)
	if err != nil {
		t.Fatal(err)
	}
	if v, err := LineValueAway(plain); err != nil || v != inr(44000) {
		t.Errorf("with no packing, LineValueAway = %+v, %v, want 440.00", v, err)
	}
}

package menu

import (
	"errors"
	"reflect"
	"testing"
)

func TestWithStockMarks(t *testing.T) {
	short := Shortages{
		Items: map[int64][]RunOut{
			1: {{Name: "Coffee beans"}},
			2: {{Name: "Brownie", SellsOut: true}, {Name: "Cocoa"}},
		},
		Modifiers: map[int64][]RunOut{101: {{Name: "Oat milk", SellsOut: true}}, 110: {{Name: "Coffee beans"}}},
	}
	m := cafe().WithStock(short)

	tests := []struct {
		name   string
		got    any
		want   any
		holder string
	}{
		{"a dish short of what does not sell it out", m.Items[0].RunOut, []string{"Coffee beans"}, "Flat white"},
		{"it still sells", m.Items[0].SoldOutByStock, false, "Flat white"},
		{"a dish short of what sells it out", m.Items[1].SoldOutByStock, true, "Brownie"},
		{"every name it is short of", m.Items[1].RunOut, []string{"Brownie", "Cocoa"}, "Brownie"},
		{"a dish short of nothing", m.Items[2].RunOut, []string(nil), "Soup"},
		{"a choice that sells out", m.Groups[1].Modifiers[1].SoldOutByStock, true, "Oat"},
		{"its name", m.Groups[1].Modifiers[1].RunOut, []string{"Oat milk"}, "Oat"},
		{"a choice short of what does not sell it out", m.Groups[0].Modifiers[0].SoldOutByStock, false, "Extra shot"},
		{"a choice short of nothing", m.Groups[1].Modifiers[0].RunOut, []string(nil), "Dairy"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !reflect.DeepEqual(tt.got, tt.want) {
				t.Errorf("%s: got %v, want %v", tt.holder, tt.got, tt.want)
			}
		})
	}
}

func TestWithStockLeavesTheMenuItWasGiven(t *testing.T) {
	m := cafe()
	_ = m.WithStock(Shortages{
		Items:     map[int64][]RunOut{2: {{Name: "Brownie", SellsOut: true}}},
		Modifiers: map[int64][]RunOut{101: {{Name: "Oat milk", SellsOut: true}}},
	})
	if m.Items[1].SoldOutByStock || m.Items[1].RunOut != nil || m.Groups[1].Modifiers[1].SoldOutByStock {
		t.Errorf("the menu handed in was marked: %+v, %+v", m.Items[1], m.Groups[1].Modifiers[1])
	}
}

func TestWithStockNothingShort(t *testing.T) {
	m := cafe()
	if got := m.WithStock(Shortages{}); !reflect.DeepEqual(got, m) {
		t.Errorf("a menu with nothing run out changed:\n got %+v\nwant %+v", got, m)
	}
}

func TestADishWhoseNeededGroupHasRunOut(t *testing.T) {
	tests := []struct {
		name string
		mods map[int64][]RunOut
		want bool
	}{
		{"one milk of two sold out", map[int64][]RunOut{101: {{Name: "Oat milk", SellsOut: true}}}, false},
		{"both milks sold out", map[int64][]RunOut{100: {{Name: "Milk", SellsOut: true}}, 101: {{Name: "Oat milk", SellsOut: true}}}, true},
		{"both milks short, neither selling out", map[int64][]RunOut{100: {{Name: "Milk"}}, 101: {{Name: "Oat milk"}}}, false},
		{"every extra sold out: none is needed", map[int64][]RunOut{
			110: {{Name: "Coffee beans", SellsOut: true}}, 111: {{Name: "Vanilla", SellsOut: true}}, 112: {{Name: "Milk", SellsOut: true}},
		}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := cafe().WithStock(Shortages{Modifiers: tt.mods})
			if got := m.Items[0].SoldOutByStock; got != tt.want {
				t.Errorf("Flat white sold out by its stock = %v, want %v", got, tt.want)
			}
			_, err := m.Ring(Pick{ItemID: 1, ModifierIDs: []int64{100}, Qty: 1}, ringAt)
			if tt.want != errors.Is(err, ErrSoldOut) {
				t.Errorf("ringing it: %v", err)
			}
		})
	}
}

func TestRingWhatHasRunOut(t *testing.T) {
	m := cafe().WithStock(Shortages{
		Items:     map[int64][]RunOut{1: {{Name: "Coffee beans"}}, 2: {{Name: "Brownie", SellsOut: true}}},
		Modifiers: map[int64][]RunOut{101: {{Name: "Oat milk", SellsOut: true}}, 110: {{Name: "Coffee beans"}}},
	})
	tests := []struct {
		name   string
		pick   Pick
		want   error
		choice string
	}{
		{"short, but not set to sell out", Pick{ItemID: 1, ModifierIDs: []int64{100, 110}, Qty: 1}, nil, ""},
		{"sold out by its stock", Pick{ItemID: 2, Qty: 1}, ErrSoldOut, ""},
		{"a choice sold out by its stock", Pick{ItemID: 1, ModifierIDs: []int64{101}, Qty: 1}, ErrChoiceSoldOut, "Oat"},
		{"the dish with another choice", Pick{ItemID: 1, ModifierIDs: []int64{100}, Qty: 1}, nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := m.Ring(tt.pick, ringAt)
			if !errors.Is(err, tt.want) || (tt.want == nil && err != nil) {
				t.Fatalf("Ring = %v, want %v", err, tt.want)
			}
			var pick *PickError
			if tt.want != nil && (!errors.As(err, &pick) || pick.Choice != tt.choice || pick.Item == "") {
				t.Errorf("the refusal names %+v, want the choice %q and its dish", pick, tt.choice)
			}
		})
	}
}

func TestItemSoldOut(t *testing.T) {
	later, earlier := ringAt.Add(1), ringAt.Add(-1)
	tests := []struct {
		name string
		item Item
		want bool
	}{
		{"on sale", Item{}, false},
		{"by hand, until later", Item{SoldOutUntil: &later}, true},
		{"by hand, until a time gone", Item{SoldOutUntil: &earlier}, false},
		{"by its stock", Item{SoldOutByStock: true}, true},
		{"by its stock, and by hand until a time gone", Item{SoldOutByStock: true, SoldOutUntil: &earlier}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.item.SoldOut(ringAt); got != tt.want {
				t.Errorf("SoldOut = %v", got)
			}
		})
	}
}

func TestForLine(t *testing.T) {
	m := cafe().WithStock(Shortages{
		Items:     map[int64][]RunOut{1: {{Name: "Coffee beans", SellsOut: true}}},
		Modifiers: map[int64][]RunOut{101: {{Name: "Oat milk", SellsOut: true}}, 110: {{Name: "Coffee beans", SellsOut: true}}},
	})
	tests := []struct {
		name string
		menu Menu
		item int64
		to   []int64
		want error
	}{
		{"a line of oat keeps it, and takes another choice", m.ForLine(1, []int64{101}), 1, []int64{101, 111}, nil},
		{"a line of dairy cannot change to oat", m.ForLine(1, []int64{100}), 1, []int64{101}, ErrChoiceSoldOut},
		{"nor take an extra shot that has run out", m.ForLine(1, []int64{100}), 1, []int64{100, 110}, ErrChoiceSoldOut},
		{"a dish sold out by hand, already on the bill", cafe().ForLine(3, nil), 3, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.menu.RingChoices(Pick{ItemID: tt.item, ModifierIDs: tt.to, Qty: 1}, ringAt)
			if !errors.Is(err, tt.want) || (tt.want == nil && err != nil) {
				t.Errorf("RingChoices = %v, want %v", err, tt.want)
			}
		})
	}
	if !m.Items[0].SoldOutByStock || !m.Groups[1].Modifiers[1].SoldOutByStock {
		t.Error("ForLine marked the menu it was given on sale")
	}
}

package menu

// What has run out (Phase 20 Task 32a, ADR-618, EC-8). A stock item with
// none left is named on every dish and choice whose own recipe uses it, so
// a till can say so; one the owner set to sell out by itself makes them
// sold out, refused at the ring until the stock is back. The ledger is the
// stock service's: the menu is only told what has run out.

// RunOut is a stock item with none left, as a recipe uses it.
type RunOut struct {
	Name string
	// SellsOut is the owner's choice for the stock item: while none is
	// left, the dishes and choices that use it are sold out.
	SellsOut bool
}

// Shortages is what has run out, by the dish and by the choice whose own
// recipe uses it, each list in the order the names are to be shown.
type Shortages struct {
	Items     map[int64][]RunOut
	Modifiers map[int64][]RunOut
}

// WithStock is the menu with what has run out marked on it. Each dish and
// choice names the stock of its own recipe that has none left, and is sold
// out by its stock when any of that stock sells out. A dish is sold out by
// its stock too when a group it needs has fewer choices left on sale than
// must be picked: no line of it could be rung. The menu handed in is not
// changed.
func (m Menu) WithStock(s Shortages) Menu {
	out := m
	out.Groups = make([]ModifierGroup, len(m.Groups))
	for i, g := range m.Groups {
		mods := make([]Modifier, len(g.Modifiers))
		for j, md := range g.Modifiers {
			md.RunOut, md.SoldOutByStock = marks(s.Modifiers[md.ID])
			mods[j] = md
		}
		g.Modifiers = mods
		out.Groups[i] = g
	}
	out.Items = make([]Item, len(m.Items))
	for i, it := range m.Items {
		it.RunOut, it.SoldOutByStock = marks(s.Items[it.ID])
		it.SoldOutByStock = it.SoldOutByStock || out.needsMoreThanIsLeft(it)
		out.Items[i] = it
	}
	return out
}

// ForLine is the menu a line already on a bill is changed against: its
// dish on sale whatever its marks, as it was when it was rung, and the
// choices it already has on sale too, so a line of almond milk can still
// change its size once the almond milk has sold out. A choice it does not
// have yet is held to its marks. The menu handed in is not changed.
func (m Menu) ForLine(itemID int64, has []int64) Menu {
	kept := make(map[int64]bool, len(has))
	for _, id := range has {
		kept[id] = true
	}
	out := m
	out.Items = make([]Item, len(m.Items))
	for i, it := range m.Items {
		if it.ID == itemID {
			it.SoldOutUntil, it.SoldOutByStock = nil, false
		}
		out.Items[i] = it
	}
	out.Groups = make([]ModifierGroup, len(m.Groups))
	for i, g := range m.Groups {
		mods := make([]Modifier, len(g.Modifiers))
		for j, md := range g.Modifiers {
			if kept[md.ID] {
				md.SoldOutByStock = false
			}
			mods[j] = md
		}
		g.Modifiers = mods
		out.Groups[i] = g
	}
	return out
}

// marks is a dish's or a choice's names of what has run out, and whether
// any of it sells the dish or choice out.
func marks(runOut []RunOut) ([]string, bool) {
	if len(runOut) == 0 {
		return nil, false
	}
	names := make([]string, len(runOut))
	sells := false
	for i, r := range runOut {
		names[i] = r.Name
		sells = sells || r.SellsOut
	}
	return names, sells
}

// needsMoreThanIsLeft reports whether a group the dish offers must have
// more choices picked than it has left on sale.
func (m Menu) needsMoreThanIsLeft(it Item) bool {
	for _, id := range it.Groups {
		g, ok := m.group(id)
		if !ok || g.MinSelect <= 0 {
			continue
		}
		var left int64
		for _, md := range g.Modifiers {
			if !md.SoldOutByStock {
				left++
			}
		}
		if left < g.MinSelect {
			return true
		}
	}
	return false
}

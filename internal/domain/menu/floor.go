package menu

import (
	"fmt"
	"math"
	"math/big"
	"slices"
	"strings"

	"github.com/mez-pos/mez/internal/domain/money"
)

// A choice may take money off a dish; the dish may not be rung below zero
// (ADR-546). The till refuses such a line when it is rung, and the back
// office refuses the menu write that would first let one be (EB-5, Task 4b):
// a saved group, a dish's price, the groups a dish offers, an import, or
// something brought back.

// Floor is the least one of a dish can be rung at, its groups' bounds kept,
// and the choices that take it there.
type Floor struct {
	Item  Item
	Least money.Amount
	// Off is the choices below zero in that least line, in the dish's group
	// order: what a refusal names. A required choice that costs nothing or
	// more is in Least and not named.
	Off []Modifier
}

// Floor works out a dish's floor: from each group it offers, the cheapest
// choices the group must take, then any more below zero it may take, up to
// its most. A group the menu no longer has offers nothing, as on the till.
// The sum is exact whatever the prices: a floor past what an amount can
// hold is held to the most or the least one can, so its sign is always
// right and one absurd price cannot stop every other edit.
func (m Menu) Floor(it Item) Floor {
	out := Floor{Item: it}
	least := big.NewInt(it.Price.Minor)
	for _, groupID := range it.Groups {
		g, ok := m.group(groupID)
		if !ok {
			continue
		}
		cheapest := slices.Clone(g.Modifiers)
		slices.SortStableFunc(cheapest, func(a, b Modifier) int {
			switch {
			case a.Price.Minor < b.Price.Minor:
				return -1
			case a.Price.Minor > b.Price.Minor:
				return 1
			}
			return 0
		})
		for i, mod := range cheapest {
			if int64(i) >= g.MaxSelect || (int64(i) >= g.MinSelect && mod.Price.Minor >= 0) {
				break
			}
			least.Add(least, big.NewInt(mod.Price.Minor))
			if mod.Price.Minor < 0 {
				out.Off = append(out.Off, mod)
			}
		}
	}
	out.Least = money.Amount{Minor: held(least), Currency: it.Price.Currency}
	return out
}

// held is n as minor units, held within what an amount can hold (never
// math.MinInt64, which money cannot negate).
func held(n *big.Int) int64 {
	switch {
	case n.IsInt64() && n.Int64() != math.MinInt64:
		return n.Int64()
	case n.Sign() < 0:
		return -math.MaxInt64
	}
	return math.MaxInt64
}

// NewlyBelowZero is the first dish, in menu order, that after can be rung
// below zero where before it could not, or not as far: a dish new to the
// menu or back on it, one that before could not go below zero, and one that
// now goes further below. A dish already below zero and no further is left,
// so a menu holding one (saved before this rule) can still be edited
// elsewhere. ok is false when there is none.
func NewlyBelowZero(before, after Menu) (Floor, bool) {
	for _, it := range after.Items {
		now := after.Floor(it)
		if now.Least.Minor >= 0 {
			continue
		}
		if was, had := before.item(it.ID); had {
			if then := before.Floor(was); then.Least.Minor < 0 && now.Least.Minor >= then.Least.Minor {
				continue
			}
		}
		return now, true
	}
	return Floor{}, false
}

// Refusal is what the back office says of a floor below zero: the dish, the
// choices that take it there, what it would come to, and what to change.
func (f Floor) Refusal() string {
	names := make([]string, len(f.Off))
	for i, mod := range f.Off {
		names[i] = mod.Name
	}
	which := "the choice"
	if len(names) > 1 {
		which = "the choices"
	}
	with := ""
	if len(names) > 0 {
		with = " with " + andList(names)
	}
	return fmt.Sprintf("%s%s would come to %s, less than nothing, and could not be sold. Price %s nearer zero, or the dish higher.",
		f.Item.Name, with, plain(f.Least), which)
}

// andList is "A", "A and B", "A, B and C".
func andList(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// plain is an amount as a figure, "-30.00", without its code: the editor's
// words name no currency.
func plain(a money.Amount) string {
	return strings.TrimSuffix(a.String(), " "+a.Currency)
}

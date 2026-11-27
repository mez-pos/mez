package menu

import (
	"errors"
	"fmt"
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
)

// Ringing up from the menu (phase 11, Task 4a, ADR-210; ADR-256). Nothing
// that asks for a line is trusted with money: not a guest's phone, and not a
// till either, which is worked by the least privileged staff. Each says which
// dish, which choices and how many, and the server works out the name, the
// prices, the station and the tax facts from the menu as it stands. The API
// rings every till line through Ring before the order service sees it.

// MaxPickQty is the most of one dish a pick may ask for. It is the guest
// cart's own bound (ADR-208): more than this is a conversation with staff.
const MaxPickQty = 20

// Pick is what someone chose from the menu: a dish, the choices made on it,
// and how many. It carries no name and no price.
type Pick struct {
	ItemID      int64   `json:"item_id"`
	ModifierIDs []int64 `json:"modifier_ids"`
	Qty         int64   `json:"qty"`
}

// Why a pick cannot be rung up.
var (
	// ErrNoSuchItem is a dish the menu does not have: never there, or taken
	// off since the phone read it.
	ErrNoSuchItem = errors.New("the menu has no such item")
	// ErrSoldOut is a dish that cannot be ordered: sold out by hand until its
	// next trading day (ADR-109), or by its stock until that is back
	// (ADR-618).
	ErrSoldOut = errors.New("the item is sold out")
	// ErrChoiceSoldOut is a choice sold out by its stock (ADR-618): the dish
	// can still be had with another.
	ErrChoiceSoldOut = errors.New("the choice has run out")
	// ErrChoices is choices that do not fit the dish: one it does not offer,
	// one given twice, or a group left short of or over its bounds.
	ErrChoices = errors.New("the choices do not fit the item")
	// ErrPickQty is a count below one or above MaxPickQty.
	ErrPickQty = errors.New("the quantity is out of range")
	// ErrBelowZero is choices that take the dish below nothing: a choice may
	// take money off, the line may not come below zero (ADR-546).
	ErrBelowZero = errors.New("the choices take the item below zero")
)

// PickError is a pick that was refused, and the dish it was for. Item is
// empty when the menu has no such dish. Choice is the choice that refused
// it, for a choice that has run out.
type PickError struct {
	ItemID int64
	Item   string
	Choice string
	Err    error
}

func (e *PickError) Error() string {
	if e.Item == "" {
		return fmt.Sprintf("item %d: %v", e.ItemID, e.Err)
	}
	return fmt.Sprintf("%s: %v", e.Item, e.Err)
}

func (e *PickError) Unwrap() error { return e.Err }

// Ring turns a pick into the line a till would have sent for it: the name,
// the price, each choice and the tax facts, copied from the menu as it is at
// now. The choices come out in group order and then the menu's, whatever
// order they were asked in, so the same choice is always the same line. A
// choice may take money off; a line that comes below zero for one is refused
// (ErrBelowZero, ADR-546), and the count cannot change the sign.
func (m Menu) Ring(p Pick, now time.Time) (order.LineAdded, error) {
	line, err := m.pick(p, now)
	if err != nil {
		return order.LineAdded{}, err
	}
	one := line
	one.Qty = 1
	each, err := LineValue(one)
	if err != nil {
		return order.LineAdded{}, &PickError{ItemID: line.ItemID, Item: line.Name, Err: err}
	}
	if each.Minor < 0 {
		return order.LineAdded{}, &PickError{ItemID: line.ItemID, Item: line.Name, Err: ErrBelowZero}
	}
	return line, nil
}

// RingChoices is Ring for the choices of a line already on a bill: each as
// the menu names and prices it now, the dish's bounds and sale checked as
// Ring checks them. Whether the line then comes below zero is the
// projection's to say, against the line's own price: a dish whose price fell
// since it was rung may take a choice its new price could not carry, and one
// whose price rose may not take one its new price could (ADR-546).
func (m Menu) RingChoices(p Pick, now time.Time) ([]order.Modifier, error) {
	line, err := m.pick(p, now)
	if err != nil {
		return nil, err
	}
	return line.Modifiers, nil
}

// pick is Ring without the line's sign: the line as the menu has it.
func (m Menu) pick(p Pick, now time.Time) (order.LineAdded, error) {
	item, ok := m.item(p.ItemID)
	if !ok {
		return order.LineAdded{}, &PickError{ItemID: p.ItemID, Err: ErrNoSuchItem}
	}
	refuse := func(err error) (order.LineAdded, error) {
		return order.LineAdded{}, &PickError{ItemID: item.ID, Item: item.Name, Err: err}
	}
	if p.Qty < 1 || p.Qty > MaxPickQty {
		return refuse(ErrPickQty)
	}
	if item.SoldOut(now) {
		return refuse(ErrSoldOut)
	}

	asked := make(map[int64]bool, len(p.ModifierIDs))
	for _, id := range p.ModifierIDs {
		if asked[id] {
			return refuse(ErrChoices)
		}
		asked[id] = true
	}
	modifiers := []order.Modifier{}
	for _, groupID := range item.Groups {
		group, ok := m.group(groupID)
		if !ok {
			continue
		}
		var chosen int64
		for _, mod := range group.Modifiers {
			if !asked[mod.ID] {
				continue
			}
			if mod.SoldOutByStock {
				return order.LineAdded{}, &PickError{ItemID: item.ID, Item: item.Name, Choice: mod.Name, Err: ErrChoiceSoldOut}
			}
			chosen++
			delete(asked, mod.ID)
			// Its kind as a line keeps it: a removal or an allergy, nothing for a plain choice (ADR-445).
			modifiers = append(modifiers, order.Modifier{ModifierID: mod.ID, Name: mod.Name, Price: mod.Price, Kind: mod.Kind.OnLine()})
		}
		if chosen < group.MinSelect || chosen > group.MaxSelect {
			return refuse(ErrChoices)
		}
	}
	// Whatever is left was asked for and is in none of the dish's groups.
	if len(asked) > 0 {
		return refuse(ErrChoices)
	}

	line := order.LineAdded{
		ItemID: item.ID, Name: item.Name, Qty: p.Qty, UnitPrice: item.Price, Modifiers: modifiers,
		Course: item.Course, Station: item.Station,
		TaxRate: item.TaxRate, HSN: item.HSN, TaxExempt: item.TaxExempt,
		PriceIncludesTax: item.PriceIncludesTax,
	}
	// The dish's packing, whatever the order's service: the order prices it
	// or does not (ADR-627). A dish with none leaves the line's unset, as a
	// stored line reads back, so a line is the same before and after it is
	// written.
	if item.Packing.Minor > 0 {
		line.Packing = item.Packing
	}
	return line, nil
}

// LineValueAway is LineValue for food that leaves the venue: the dish, its
// choices and its packing, times how many, which is what a takeaway or a
// delivery prices the line at (ADR-627). It is for a line not yet on an
// order, to show a guest; an order's own figure is the projection's.
func LineValueAway(l order.LineAdded) (money.Amount, error) {
	value, err := LineValue(l)
	if err != nil || l.Packing.Minor <= 0 {
		return value, err
	}
	packing, err := l.Packing.Times(l.Qty)
	if err != nil {
		return money.Amount{}, err
	}
	return value.Add(packing)
}

// LineValue is what a line comes to before discounts and tax: the dish and
// its choices, times how many.
func LineValue(l order.LineAdded) (money.Amount, error) {
	prices := make([]money.Amount, 0, len(l.Modifiers)+1)
	prices = append(prices, l.UnitPrice)
	for _, mod := range l.Modifiers {
		prices = append(prices, mod.Price)
	}
	each, err := money.Sum(l.UnitPrice.Currency, prices...)
	if err != nil {
		return money.Amount{}, err
	}
	return each.Times(l.Qty)
}

func (m Menu) item(id int64) (Item, bool) {
	for _, it := range m.Items {
		if it.ID == id {
			return it, true
		}
	}
	return Item{}, false
}

func (m Menu) group(id int64) (ModifierGroup, bool) {
	for _, g := range m.Groups {
		if g.ID == id {
			return g, true
		}
	}
	return ModifierGroup{}, false
}

// Package menu is what a venue sells, as a terminal reads it.
//
// It is data, not storage: internal/db builds it and internal/api sends it,
// and neither has to know about the other to agree on its shape.
package menu

import (
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// SettingTillPhotos is the settings key behind Menu.TillPhotos: "true" draws
// the photos, unset (the default) leaves them off.
const SettingTillPhotos = "till.show_photos"

// SettingTillQuickNotes is the settings key behind Menu.TillQuickNotes: a
// JSON list of strings. No row is DefaultQuickNotes; "[]" is no chips.
const SettingTillQuickNotes = "till.quick_notes"

// Menu is everything a terminal sells, as one document at one version.
//
// Items carry the facts a line snapshots, already resolved: the station's
// code, the course's number, the tax class's rate. A terminal rings an item
// up from what is here, with no second lookup, and what it sends is what
// order.LineAdded records.
type Menu struct {
	Version  int64
	Currency string
	// TillPhotos is whether the till draws a dish's photo on its tile, the
	// venue's "Show photos on the till" (ADR-430). Off, a tile is its name and
	// its price, and more of the menu fits. It travels with the menu, and a
	// change to it bumps the menu's version, so an open till redraws at once.
	TillPhotos bool
	// TillQuickNotes are the chips the till's item dialog offers above the
	// kitchen note, in order (Phase 19 Task 7). Never nil: the defaults when
	// the venue has not chosen, empty when it chose none. Like TillPhotos,
	// a change to them bumps the version.
	TillQuickNotes []string
	// What the till does after a payment (Phase 19 Task 9b), also bumping
	// the version when changed: whether exact cash completes a payment in
	// one tap, when the receipt prints, and the paid panel's countdown to
	// the next order in seconds, 0 for off.
	TillFastCash         bool
	TillReceipt          TillReceipt
	TillNextOrderSeconds int

	Stations   []Station
	Courses    []Course
	Categories []Category
	Items      []Item
	Groups     []ModifierGroup
}

// Station is where items are made.
type Station struct {
	ID   int64
	Code string
	Name string
	// Kind is prep or expo (ADR-453): an expo makes nothing, and a display
	// chosen for one shows the Expo's board.
	Kind string
}

// Course is a numbered course.
type Course struct {
	ID     int64
	Number int64
	Name   string
}

// Category is a tab on the register, in the order it shows.
type Category struct {
	ID   int64
	Name string
}

// Diet is the mark on an item's card: vegetarian, non-vegetarian, egg (no
// meat or fish, but egg: ADR-623) or vegan. A dish is one of them: one with
// meat and egg is non-veg, and a vegan dish is a vegetarian one marked so.
// DietNone is no mark, which is what an item has until someone says
// (ADR-147). Gluten free is a flag of its own, not a fifth mark.
type Diet string

// The marks. The strings are what is stored and sent.
const (
	DietNone   Diet = ""
	DietVeg    Diet = "veg"
	DietNonVeg Diet = "non_veg"
	DietEgg    Diet = "egg"
	DietVegan  Diet = "vegan"
)

// Valid reports whether d is one of the marks, or none.
func (d Diet) Valid() bool {
	switch d {
	case DietNone, DietVeg, DietNonVeg, DietEgg, DietVegan:
		return true
	}
	return false
}

// Item is one thing on sale.
type Item struct {
	ID         int64
	CategoryID int64
	Name       string
	Price      money.Amount
	// Packing is what the dish's packing costs, for one: none unless the
	// owner set it. A line copies it, and it is in the line's price while
	// the order is takeaway or delivery (ADR-627).
	Packing   money.Amount
	HSN       string
	TaxRate   tax.Rate
	TaxExempt bool
	// PriceIncludesTax is its tax class's word that the price holds its tax
	// on a bill that adds tax on top: goods at a printed MRP (ADR-683). A
	// line copies it.
	PriceIncludesTax bool
	Station          string // the station's code
	Course           int64  // the course's number
	Groups           []int64
	// SoldOutUntil is when a sold-out item is back on sale: the start of the
	// next trading day. Nil is on sale. The terminal compares it with its own
	// clock, so the item comes back with no edit to the menu (ADR-109).
	SoldOutUntil *time.Time
	// Photo is the stored photo's name, or empty (ADR-110).
	Photo string
	// What the card shows (ADR-147): one line of description, a dietary mark,
	// whether it is gluten free, and whether it is among the venue's popular
	// items. All of it optional.
	Description string
	Diet        Diet
	GlutenFree  bool
	Popular     bool
	// Shortcode is what a cashier types in the till's search to ring it up,
	// "fc" in "2 fc", or empty for none (Phase 19 Task 8). Lowercase, and no
	// other item on the menu has it.
	Shortcode string
	// RunOut is the stock the dish's own recipe uses that has none left
	// (ADR-618), by name, in name order; nil when none has. The dish still
	// sells, unless it is SoldOutByStock.
	RunOut []string
	// SoldOutByStock is a dish that cannot be rung up until its stock is
	// back (ADR-618): one it runs out of is set to sell it out, or a group
	// it needs has fewer choices left on sale than must be picked. Unlike
	// SoldOutUntil it ends when the ledger says so, not at a time.
	SoldOutByStock bool
}

// SoldOut reports whether the dish cannot be rung up at now: sold out by
// hand until a time still to come (ADR-109), or by its stock (ADR-618).
func (it Item) SoldOut(now time.Time) bool {
	return it.SoldOutByStock || (it.SoldOutUntil != nil && now.Before(*it.SoldOutUntil))
}

// ModifierGroup is a set of choices with bounds on how many to pick.
type ModifierGroup struct {
	ID        int64
	Name      string
	MinSelect int64
	MaxSelect int64
	Modifiers []Modifier
}

// Modifier is one choice. Price is per unit of the line, and may be
// negative. Kind is what it does to the dish: a choice, a removal or an
// allergy (ADR-445).
type Modifier struct {
	ID        int64
	Name      string
	Price     money.Amount
	IsDefault bool
	Kind      order.ModifierKind
	// RunOut and SoldOutByStock are an Item's (ADR-618), for the choice's
	// own recipe: the stock it uses that has none left, and whether one of
	// them is set to sell the choice out. A choice sold out by its stock
	// cannot be picked; the dish is still sold with another.
	RunOut         []string
	SoldOutByStock bool
}

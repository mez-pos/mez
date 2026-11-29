package api

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/menu"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// Menus is what the API needs to read a venue's menu. *db.DB implements it.
type Menus interface {
	Menu(ctx context.Context, venueID int64) (menu.Menu, error)
	MenuVersion(ctx context.Context, venueID int64) (int64, error)
}

// WithMenus mounts the menu endpoint. It needs WithDevices: the menu is
// read by a paired device, and without one the route is not mounted.
func WithMenus(m Menus) Option {
	return func(s *Server) { s.menus = m }
}

// mountMenu routes /api/v1/menu.
//
// Any paired device of the venue may read it, with or without a staff
// member signed in: a kitchen display needs the stations before anyone
// has touched it, and nothing on a menu is private.
func (s *Server) mountMenu(mux *http.ServeMux) {
	if s.devices == nil || s.menus == nil {
		return
	}
	mux.Handle("GET /api/v1/menu", s.requireDevice(http.HandlerFunc(s.readMenu)))
	mux.HandleFunc("/api/v1/menu", s.methodNotAllowed)
}

// readMenu answers with the whole menu, or 304 when the caller already has
// this version. The ETag is the version, so asking "has it changed" costs
// one indexed read rather than the menu.
func (s *Server) readMenu(w http.ResponseWriter, r *http.Request) {
	venueID := Meta(r).VenueID
	if inm := r.Header.Get("If-None-Match"); inm != "" {
		version, err := s.menus.MenuVersion(r.Context(), venueID)
		if err != nil {
			s.menuFailed(w, r, err)
			return
		}
		if inm == menuETag(version) {
			w.Header().Set("ETag", menuETag(version))
			// As the answer it stands for says: no-store here would have a
			// browser drop the copy it just kept.
			w.Header().Set("Cache-Control", "no-cache")
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}
	m, err := s.menus.Menu(r.Context(), venueID)
	if err != nil {
		s.menuFailed(w, r, err)
		return
	}
	w.Header().Set("ETag", menuETag(m.Version))
	// The browser may keep it, but must ask before using it: the realtime
	// stream is what says a menu changed, and a stale one sells at old prices.
	w.Header().Set("Cache-Control", "no-cache")
	writeJSON(w, s.log, http.StatusOK, toMenuResponse(m))
}

func (s *Server) menuFailed(w http.ResponseWriter, r *http.Request, err error) {
	s.internalError(w, r, "reading the menu failed", err, "venue_id", Meta(r).VenueID)
}

func menuETag(version int64) string {
	return `"menu-` + strconv.FormatInt(version, 10) + `"`
}

// menuResponse is the venue's menu, whole. A terminal caches it by
// version and rings items up from it.
type menuResponse struct {
	Version  int64  `json:"version"`
	Currency string `json:"currency"`
	// TillPhotos is the venue's "Show photos on the till" (ADR-430): whether
	// a tile draws its dish's photo. Changing it moves the version.
	TillPhotos bool `json:"till_photos"`
	// TillQuickNotes are the item dialog's chips above the kitchen note, in
	// order (Phase 19 Task 7): the defaults until the venue edits them, empty
	// when it wants none. Changing them moves the version.
	TillQuickNotes []string `json:"till_quick_notes"`
	// What the till does after a payment (Phase 19 Task 9b), always sent
	// with the defaults until the venue chooses: "Fast Cash" (exact cash
	// completes the payment in one tap), when the receipt prints, and the
	// paid panel's countdown to the next order in seconds, 0 for off.
	// Changing any of them moves the version.
	TillFastCash         bool             `json:"till_fast_cash"`
	TillReceipt          menu.TillReceipt `json:"till_receipt"`
	TillNextOrderSeconds int              `json:"till_next_order_seconds"`

	Stations       []stationResponse       `json:"stations"`
	Courses        []courseResponse        `json:"courses"`
	Categories     []categoryResponse      `json:"categories"`
	Items          []menuItemResponse      `json:"items"`
	ModifierGroups []modifierGroupResponse `json:"modifier_groups"`
}

type stationResponse struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
	// Kind is prep or expo (ADR-453): a display chosen for an expo shows
	// the Expo's board, and no item is made at one.
	Kind kitchen.StationKind `json:"kind"`
}

type courseResponse struct {
	ID     int64  `json:"id"`
	Number int64  `json:"number"`
	Name   string `json:"name"`
}

type categoryResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// menuItemResponse is one item, carrying what a line snapshots when it is
// rung up: station is a station's code, course a course's number.
type menuItemResponse struct {
	ID         int64        `json:"id"`
	CategoryID int64        `json:"category_id"`
	Name       string       `json:"name"`
	Price      money.Amount `json:"price"`
	Station    string       `json:"station"`
	Course     int64        `json:"course"`
	TaxRate    tax.Rate     `json:"tax_rate"`
	HSN        string       `json:"hsn,omitempty"`
	TaxExempt  bool         `json:"tax_exempt,omitempty"`
	// PriceIncludesTax: its price holds its tax on a bill that adds tax on
	// top, goods at a printed MRP (ADR-684). Absent when not.
	PriceIncludesTax bool    `json:"price_includes_tax,omitempty"`
	ModifierGroups   []int64 `json:"modifier_groups"`
	// Packing is what its packing costs, for one: in its price on a
	// takeaway or a delivery, never dine-in (ADR-627). Absent when none.
	Packing money.Amount `json:"packing,omitzero"`
	// SoldOutUntil is set while the item is sold out: until then the
	// register shows it sold out and will not ring it up (ADR-109).
	SoldOutUntil *time.Time `json:"sold_out_until,omitempty"`
	// Photo is a stored photo's name, served at /api/v1/menu/photos/{name}.
	Photo string `json:"photo,omitempty"`
	// What the card shows (ADR-147). Left out of the JSON when there is
	// nothing to show, so an item that says none reads as before.
	Description string    `json:"description,omitempty"`
	Diet        menu.Diet `json:"diet,omitempty"`
	GlutenFree  bool      `json:"gluten_free,omitempty"`
	Popular     bool      `json:"popular,omitempty"`
	// Shortcode is what a cashier types in the search to ring it up, "fc"
	// in "2 fc" (Phase 19 Task 8): lowercase, one item's at the venue, and
	// always sent, "" for none.
	Shortcode string `json:"shortcode"`
	// RunOut names the stock the dish's own recipe uses that has none left
	// (ADR-618), in name order; left out when none has. The dish still
	// sells, unless SoldOutByStock.
	RunOut []string `json:"run_out,omitempty"`
	// SoldOutByStock is a dish the register will not ring up until its
	// stock is back: one it ran out of is set to sell it out, or a group it
	// needs has too few choices left (ADR-618). No time ends it.
	SoldOutByStock bool `json:"sold_out_by_stock,omitempty"`
}

// modifierGroupResponse is a group of choices. A group with min_select
// above zero is required.
type modifierGroupResponse struct {
	ID        int64              `json:"id"`
	Name      string             `json:"name"`
	MinSelect int64              `json:"min_select"`
	MaxSelect int64              `json:"max_select"`
	Modifiers []modifierResponse `json:"modifiers"`
}

// modifierResponse is one choice. price is per unit of the line and may be
// negative. kind is a choice, a removal or an allergy (ADR-445).
type modifierResponse struct {
	ID        int64              `json:"id"`
	Name      string             `json:"name"`
	Price     money.Amount       `json:"price"`
	IsDefault bool               `json:"is_default"`
	Kind      order.ModifierKind `json:"kind"`
	// RunOut and SoldOutByStock are an item's, for the choice's own recipe
	// (ADR-618): a choice sold out by its stock cannot be picked, and the
	// dish is still sold with another.
	RunOut         []string `json:"run_out,omitempty"`
	SoldOutByStock bool     `json:"sold_out_by_stock,omitempty"`
}

func toMenuResponse(m menu.Menu) menuResponse {
	// Never null, so a till has no third case to read. The menu read fills
	// it; a menu built without one (a test's) offers no chips.
	notes := m.TillQuickNotes
	if notes == nil {
		notes = []string{}
	}
	// A menu built without a receipt choice (a test's) prints, as a venue
	// that never chose does.
	receipt := m.TillReceipt
	if receipt == "" {
		receipt = menu.TillReceiptPrint
	}
	out := menuResponse{
		Version: m.Version, Currency: m.Currency, TillPhotos: m.TillPhotos, TillQuickNotes: notes,
		TillFastCash: m.TillFastCash, TillReceipt: receipt, TillNextOrderSeconds: m.TillNextOrderSeconds,
		Stations:       make([]stationResponse, len(m.Stations)),
		Courses:        make([]courseResponse, len(m.Courses)),
		Categories:     make([]categoryResponse, len(m.Categories)),
		Items:          make([]menuItemResponse, len(m.Items)),
		ModifierGroups: make([]modifierGroupResponse, len(m.Groups)),
	}
	for i, st := range m.Stations {
		out.Stations[i] = stationResponse{ID: st.ID, Code: st.Code, Name: st.Name, Kind: kitchen.StationKind(st.Kind)}
	}
	for i, c := range m.Courses {
		out.Courses[i] = courseResponse{ID: c.ID, Number: c.Number, Name: c.Name}
	}
	for i, c := range m.Categories {
		out.Categories[i] = categoryResponse{ID: c.ID, Name: c.Name}
	}
	for i, it := range m.Items {
		groups := it.Groups
		if groups == nil {
			groups = []int64{}
		}
		out.Items[i] = menuItemResponse{
			ID: it.ID, CategoryID: it.CategoryID, Name: it.Name, Price: it.Price, Packing: it.Packing,
			Station: it.Station, Course: it.Course, TaxRate: it.TaxRate, HSN: it.HSN,
			TaxExempt: it.TaxExempt, PriceIncludesTax: it.PriceIncludesTax,
			ModifierGroups: groups, SoldOutUntil: it.SoldOutUntil, Photo: it.Photo,
			Description: it.Description, Diet: it.Diet, GlutenFree: it.GlutenFree, Popular: it.Popular,
			Shortcode: it.Shortcode, RunOut: it.RunOut, SoldOutByStock: it.SoldOutByStock,
		}
	}
	for i, g := range m.Groups {
		mods := make([]modifierResponse, len(g.Modifiers))
		for j, md := range g.Modifiers {
			mods[j] = modifierResponse{
				ID: md.ID, Name: md.Name, Price: md.Price, IsDefault: md.IsDefault, Kind: md.Kind,
				RunOut: md.RunOut, SoldOutByStock: md.SoldOutByStock,
			}
		}
		out.ModifierGroups[i] = modifierGroupResponse{
			ID: g.ID, Name: g.Name, MinSelect: g.MinSelect, MaxSelect: g.MaxSelect, Modifiers: mods,
		}
	}
	return out
}

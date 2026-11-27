package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/menu"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// ErrVenueNotFound is a menu asked for a venue that does not exist.
var ErrVenueNotFound = errors.New("db: venue not found")

// MenuVersion is the version of the menu the tills sell from, for a cheap
// "has it changed": its edits and what has run out (ADR-618).
func (d *DB) MenuVersion(ctx context.Context, venueID int64) (int64, error) {
	v, err := d.Queries().SoldMenuVersion(ctx, venueID)
	if err != nil {
		return 0, fmt.Errorf("db: menu version of venue %d: %w", venueID, err)
	}
	return v, nil
}

// Menu reads the venue's menu. Every read is in one read-only transaction,
// so the version returned is the version of the rows returned: a menu
// edited halfway through the read cannot come back as the old number over
// half the new rows.
func (d *DB) Menu(ctx context.Context, venueID int64) (menu.Menu, error) {
	tx, err := d.read.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return menu.Menu{}, fmt.Errorf("db: starting the menu read: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	m, err := readMenu(ctx, gen.New(tx), venueID)
	if err != nil {
		return menu.Menu{}, err
	}
	if err := tx.Commit(); err != nil {
		return menu.Menu{}, fmt.Errorf("db: finishing the menu read: %w", err)
	}
	return m, nil
}

// MenuIn reads the venue's menu inside a transaction already open, as the
// till would read it once that transaction commits: a menu edit reads it
// before and after its own write (ADR-546), so it sees what it wrote.
func MenuIn(ctx context.Context, q *gen.Queries, venueID int64) (menu.Menu, error) {
	return readMenu(ctx, q, venueID)
}

// menuRows is every row the menu is built from.
type menuRows struct {
	stations   []gen.ActiveStationsRow
	courses    []gen.CoursesForVenueRow
	taxClasses []gen.TaxClassesForVenueRow
	categories []gen.ActiveCategoriesRow
	items      []gen.ActiveItemsRow
	groups     []gen.ActiveModifierGroupsRow
	modifiers  []gen.ActiveModifiersRow
	links      []gen.ItemModifierGroupsForVenueRow
}

func readMenu(ctx context.Context, q *gen.Queries, venueID int64) (menu.Menu, error) {
	venue, err := q.VenueByID(ctx, venueID)
	if errors.Is(err, sql.ErrNoRows) {
		return menu.Menu{}, fmt.Errorf("%w: %d", ErrVenueNotFound, venueID)
	}
	if err != nil {
		return menu.Menu{}, fmt.Errorf("db: venue %d: %w", venueID, err)
	}
	// The version of the menu as sold, edits and stock together (ADR-618):
	// what has run out is read below, in the same snapshot.
	version, err := q.SoldMenuVersion(ctx, venueID)
	if err != nil {
		return menu.Menu{}, fmt.Errorf("db: menu version of venue %d: %w", venueID, err)
	}
	rows, err := readMenuRows(ctx, q, venueID)
	if err != nil {
		return menu.Menu{}, fmt.Errorf("db: menu of venue %d: %w", venueID, err)
	}
	m, err := assembleMenu(version, venue.Currency, rows)
	if err != nil {
		return menu.Menu{}, err
	}
	short, err := shortages(ctx, q, venueID)
	if err != nil {
		return menu.Menu{}, err
	}
	m = m.WithStock(short)
	if m.TillPhotos, err = tillPhotos(ctx, q, venueID); err != nil {
		return menu.Menu{}, err
	}
	if m.TillQuickNotes, err = tillQuickNotes(ctx, q, venueID); err != nil {
		return menu.Menu{}, err
	}
	if err := tillAfterPayment(ctx, q, venueID, &m); err != nil {
		return menu.Menu{}, err
	}
	return m, nil
}

// shortages is what has run out, by the dish and the choice whose own
// recipe uses it (ADR-618): two reads of the recipes against the on hand
// the ledger's trigger keeps, so the menu read on every ring sums nothing.
func shortages(ctx context.Context, q *gen.Queries, venueID int64) (menu.Shortages, error) {
	items, err := q.RunOutForItems(ctx, venueID)
	if err != nil {
		return menu.Shortages{}, fmt.Errorf("db: what the dishes of venue %d have run out of: %w", venueID, err)
	}
	mods, err := q.RunOutForModifiers(ctx, venueID)
	if err != nil {
		return menu.Shortages{}, fmt.Errorf("db: what the choices of venue %d have run out of: %w", venueID, err)
	}
	out := menu.Shortages{Items: map[int64][]menu.RunOut{}, Modifiers: map[int64][]menu.RunOut{}}
	for _, r := range items {
		out.Items[r.ItemID] = append(out.Items[r.ItemID], menu.RunOut{Name: r.Name, SellsOut: r.SoldOutAtZero})
	}
	for _, r := range mods {
		out.Modifiers[r.ModifierID] = append(out.Modifiers[r.ModifierID], menu.RunOut{Name: r.Name, SellsOut: r.SoldOutAtZero})
	}
	return out, nil
}

// tillAfterPayment reads what the till does after a payment (Phase 19 Task
// 9b) into m, in the menu's snapshot as tillPhotos reads its flag: no row is
// each one's default.
func tillAfterPayment(ctx context.Context, q *gen.Queries, venueID int64, m *menu.Menu) error {
	read := func(key string) (string, error) {
		row, err := q.Setting(ctx, gen.SettingParams{VenueID: venueID, Key: key})
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		if err != nil {
			return "", fmt.Errorf("db: %s of venue %d: %w", key, venueID, err)
		}
		return row.Value, nil
	}
	fast, err := read(menu.SettingTillFastCash)
	if err != nil {
		return err
	}
	receipt, err := read(menu.SettingTillReceipt)
	if err != nil {
		return err
	}
	seconds, err := read(menu.SettingTillNextOrderSeconds)
	if err != nil {
		return err
	}
	m.TillFastCash = menu.FastCashOf(fast)
	m.TillReceipt = menu.TillReceiptOf(receipt)
	m.TillNextOrderSeconds = menu.NextOrderSecondsOf(seconds)
	return nil
}

// tillQuickNotes reads the item dialog's quick notes in the menu's snapshot,
// as tillPhotos reads its flag: no row is the defaults, never nil.
func tillQuickNotes(ctx context.Context, q *gen.Queries, venueID int64) ([]string, error) {
	row, err := q.Setting(ctx, gen.SettingParams{VenueID: venueID, Key: menu.SettingTillQuickNotes})
	if errors.Is(err, sql.ErrNoRows) {
		return menu.DefaultQuickNotes(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("db: %s of venue %d: %w", menu.SettingTillQuickNotes, venueID, err)
	}
	return menu.QuickNotesOf(row.Value), nil
}

// tillPhotos reads "Show photos on the till" in the menu's own snapshot: a
// change to it bumps the menu's version in the same transaction (ADR-430),
// so the version and the flag a till is handed always agree.
func tillPhotos(ctx context.Context, q *gen.Queries, venueID int64) (bool, error) {
	row, err := q.Setting(ctx, gen.SettingParams{VenueID: venueID, Key: menu.SettingTillPhotos})
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("db: %s of venue %d: %w", menu.SettingTillPhotos, venueID, err)
	}
	return row.Value == "true", nil
}

func readMenuRows(ctx context.Context, q *gen.Queries, venueID int64) (menuRows, error) {
	var r menuRows
	var err error
	if r.stations, err = q.ActiveStations(ctx, venueID); err != nil {
		return r, fmt.Errorf("stations: %w", err)
	}
	if r.courses, err = q.CoursesForVenue(ctx, venueID); err != nil {
		return r, fmt.Errorf("courses: %w", err)
	}
	if r.taxClasses, err = q.TaxClassesForVenue(ctx, venueID); err != nil {
		return r, fmt.Errorf("tax classes: %w", err)
	}
	if r.categories, err = q.ActiveCategories(ctx, venueID); err != nil {
		return r, fmt.Errorf("categories: %w", err)
	}
	if r.items, err = q.ActiveItems(ctx, venueID); err != nil {
		return r, fmt.Errorf("items: %w", err)
	}
	if r.groups, err = q.ActiveModifierGroups(ctx, venueID); err != nil {
		return r, fmt.Errorf("modifier groups: %w", err)
	}
	if r.modifiers, err = q.ActiveModifiers(ctx, venueID); err != nil {
		return r, fmt.Errorf("modifiers: %w", err)
	}
	if r.links, err = q.ItemModifierGroupsForVenue(ctx, venueID); err != nil {
		return r, fmt.Errorf("item modifier groups: %w", err)
	}
	return r, nil
}

// assembleMenu nests the rows. An item whose station has been retired is
// left off the menu, because a line rung up for it would go to a station
// no screen is watching; the same goes for a link to a retired group.
func assembleMenu(version int64, currency string, r menuRows) (menu.Menu, error) {
	m := menu.Menu{
		Version: version, Currency: currency,
		Stations: make([]menu.Station, 0, len(r.stations)), Courses: make([]menu.Course, 0, len(r.courses)),
		Categories: make([]menu.Category, 0, len(r.categories)), Items: make([]menu.Item, 0, len(r.items)),
		Groups: make([]menu.ModifierGroup, 0, len(r.groups)),
	}
	stations := make(map[int64]string, len(r.stations))
	for _, s := range r.stations {
		stations[s.ID] = s.Code
		m.Stations = append(m.Stations, menu.Station{ID: s.ID, Code: s.Code, Name: s.Name, Kind: s.Kind})
	}
	courses := make(map[int64]int64, len(r.courses))
	for _, c := range r.courses {
		courses[c.ID] = c.Number
		m.Courses = append(m.Courses, menu.Course{ID: c.ID, Number: c.Number, Name: c.Name})
	}
	classes := make(map[int64]gen.TaxClassesForVenueRow, len(r.taxClasses))
	for _, t := range r.taxClasses {
		classes[t.ID] = t
	}
	for _, c := range r.categories {
		m.Categories = append(m.Categories, menu.Category{ID: c.ID, Name: c.Name})
	}

	groups, err := assembleGroups(currency, r.groups, r.modifiers)
	if err != nil {
		return menu.Menu{}, err
	}
	links := make(map[int64][]int64)
	for _, l := range r.links {
		if _, live := groups.index[l.GroupID]; live {
			links[l.ItemID] = append(links[l.ItemID], l.GroupID)
		}
	}
	m.Groups = groups.list

	for _, row := range r.items {
		station, ok := stations[row.StationID]
		if !ok {
			continue
		}
		item, err := assembleItem(currency, row, station, courses, classes)
		if err != nil {
			return menu.Menu{}, err
		}
		item.Groups = links[row.ID]
		if item.Groups == nil {
			item.Groups = []int64{}
		}
		if row.SoldOutUntil.Valid {
			until := row.SoldOutUntil.Time.UTC()
			item.SoldOutUntil = &until
		}
		item.Photo = row.Photo
		m.Items = append(m.Items, item)
	}
	return m, nil
}

func assembleItem(currency string, row gen.ActiveItemsRow, station string,
	courses map[int64]int64, classes map[int64]gen.TaxClassesForVenueRow) (menu.Item, error) {
	course, ok := courses[row.CourseID]
	if !ok {
		return menu.Item{}, fmt.Errorf("db: item %d names course %d, which the menu does not have", row.ID, row.CourseID)
	}
	class, ok := classes[row.TaxClassID]
	if !ok {
		return menu.Item{}, fmt.Errorf("db: item %d names tax class %d, which the menu does not have", row.ID, row.TaxClassID)
	}
	price, err := money.New(row.Price, currency)
	if err != nil {
		return menu.Item{}, fmt.Errorf("db: price of item %d: %w", row.ID, err)
	}
	packing, err := money.New(row.Packing, currency)
	if err != nil {
		return menu.Item{}, fmt.Errorf("db: packing of item %d: %w", row.ID, err)
	}
	return menu.Item{
		ID: row.ID, CategoryID: row.CategoryID, Name: row.Name, Price: price, Packing: packing, HSN: row.Hsn,
		TaxRate: tax.Rate(class.Rate), TaxExempt: class.Exempt, PriceIncludesTax: class.IncludesTax,
		Station: station, Course: course,
		Description: row.Description, Diet: menu.Diet(row.Diet), GlutenFree: row.GlutenFree, Popular: row.Popular,
		Shortcode: row.Shortcode,
	}, nil
}

type assembledGroups struct {
	list  []menu.ModifierGroup
	index map[int64]int
}

func assembleGroups(currency string, groups []gen.ActiveModifierGroupsRow, mods []gen.ActiveModifiersRow) (assembledGroups, error) {
	out := assembledGroups{list: make([]menu.ModifierGroup, 0, len(groups)), index: make(map[int64]int, len(groups))}
	for _, g := range groups {
		out.index[g.ID] = len(out.list)
		out.list = append(out.list, menu.ModifierGroup{
			ID: g.ID, Name: g.Name, MinSelect: g.MinSelect, MaxSelect: g.MaxSelect, Modifiers: []menu.Modifier{},
		})
	}
	for _, row := range mods {
		i, ok := out.index[row.GroupID]
		if !ok {
			continue // a live modifier in a retired group
		}
		price, err := money.New(row.Price, currency)
		if err != nil {
			return assembledGroups{}, fmt.Errorf("db: price of modifier %d: %w", row.ID, err)
		}
		out.list[i].Modifiers = append(out.list[i].Modifiers, menu.Modifier{
			ID: row.ID, Name: row.Name, Price: price, IsDefault: row.IsDefault, Kind: order.ModifierKind(row.Kind),
		})
	}
	return out, nil
}

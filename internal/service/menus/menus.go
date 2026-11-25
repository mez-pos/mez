// Package menus is the back office's menu editor (phase 10, Task 2,
// ADR-106): categories and items, created, changed, retired, brought back
// and put in order.
//
// Every write goes through db.DB.EditMenu, which bumps the menu version in
// the same transaction, and then nudges the stream, so every terminal reads
// the new menu. A line already rung up keeps what it copied
// (docs/02-domain.md, "Prices and the snapshot rule"): nothing here reaches
// an open ticket.
package menus

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/menu"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/shift"
	"github.com/mez-pos/mez/internal/domain/tax"
	svcorder "github.com/mez-pos/mez/internal/service/order"
	svcshift "github.com/mez-pos/mez/internal/service/shift"
)

// The refusals. The API maps them to codes; Invalid carries the field.
var (
	ErrCategoryNotFound = errors.New("no such category at this venue")
	ErrItemNotFound     = errors.New("no such item at this venue")
	// ErrStaleOrder is an ordering that is not exactly the rows there are:
	// the menu changed since the editor read it.
	ErrStaleOrder = errors.New("the order does not name exactly the rows there are")
	// ErrShortcodeTaken is a shortcode another item on the menu has. It comes
	// wrapped with an Invalid that names that item.
	ErrShortcodeTaken = errors.New("another item has that shortcode")
	// ErrNameInUse is a category or item name that reads as one another in
	// use has, sent without the owner's word to keep both (ADR-606). It
	// comes wrapped with an Invalid that names the other.
	ErrNameInUse = errors.New("another in use has that name")
)

// Invalid is an edit that cannot be saved, and the field it is about.
type Invalid struct {
	Field   string
	Message string
}

func (e *Invalid) Error() string { return e.Field + ": " + e.Message }

// MaxNameLength is the longest category or item name, in characters: the
// same limit as a modifier group's, which fits a register tile and a
// ticket line.
const MaxNameLength = menu.MaxNameLength

// Clock is where the service gets the time.
type Clock interface{ Now() time.Time }

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

// Options configures a Service.
type Options struct {
	DB    *db.DB
	Clock Clock
	// OnChange is told the venue after every committed edit: the hub's
	// Notify, so connected devices learn the menu's new version at once.
	OnChange func(venueID int64)
	// Photos is where item photos are kept. Without it, a photo cannot be
	// set, and none is served.
	Photos *PhotoStore
	// Unsent is how many dishes on open orders still wait to go to a station,
	// by its code: the orders service's UnsentAt. A station with any is not
	// retired (BO-56, ADR-534). Without it, nothing is asked.
	Unsent func(ctx context.Context, venueID int64, station string) (int, error)
}

// Service is the menu editor.
type Service struct {
	db       *db.DB
	clock    Clock
	onChange func(venueID int64)
	photos   *PhotoStore
	unsent   func(ctx context.Context, venueID int64, station string) (int, error)
}

// New returns a Service.
func New(o Options) (*Service, error) {
	if o.DB == nil {
		return nil, errors.New("menus: a database is required")
	}
	if o.Clock == nil {
		o.Clock = systemClock{}
	}
	if o.OnChange == nil {
		o.OnChange = func(int64) {}
	}
	return &Service{db: o.DB, clock: o.Clock, onChange: o.OnChange, photos: o.Photos, unsent: o.Unsent}, nil
}

// CategoryInput is a category as the editor sends it.
type CategoryInput struct {
	Name string `json:"name"`
	// SameName is the owner's word that this category may have a name
	// another in use has (ADR-606). Asked for, never kept.
	SameName bool `json:"same_name,omitempty"`
}

// ItemInput is an item as the editor sends it. The ids are the venue's
// category, tax class, station and course.
type ItemInput struct {
	CategoryID int64        `json:"category_id"`
	Name       string       `json:"name"`
	Price      money.Amount `json:"price"`
	HSN        string       `json:"hsn"`
	TaxClassID int64        `json:"tax_class_id"`
	StationID  int64        `json:"station_id"`
	CourseID   int64        `json:"course_id"`
	// Packing is what the dish's packing costs, for one (ADR-627). A save is
	// the whole item: left out, or zero, the dish has none.
	Packing money.Amount `json:"packing,omitzero"`

	// What the card shows (ADR-147). A save is the whole item, so a field
	// left out is cleared.
	Description string    `json:"description"`
	Diet        menu.Diet `json:"diet"`
	GlutenFree  bool      `json:"gluten_free"`
	Popular     bool      `json:"popular"`
	// Shortcode is typed in the till's search to ring it up (Phase 19 Task
	// 8). Kept lowercase; "" is none, and clears one the item had.
	Shortcode string `json:"shortcode"`

	// SameName is the owner's word that this item may have a name another
	// in use has (ADR-606). Asked for, never kept: unlike the fields above,
	// leaving it out clears nothing.
	SameName bool `json:"same_name,omitempty"`
}

// CreateCategory adds a category at the end of the list.
func (s *Service) CreateCategory(ctx context.Context, venueID int64, in CategoryInput) (int64, error) {
	name, err := cleanName(in.Name)
	if err != nil {
		return 0, err
	}
	now := s.now()
	var id int64
	err = s.edit(ctx, venueID, func(q *gen.Queries) error {
		if err := categoryNameFree(ctx, q, venueID, 0, name, in.SameName); err != nil {
			return err
		}
		next, err := q.NextCategorySort(ctx, venueID)
		if err != nil {
			return fmt.Errorf("menus: next category place: %w", err)
		}
		id, err = q.CreateCategory(ctx, gen.CreateCategoryParams{
			VenueID: venueID, Name: name, SortOrder: next, CreatedAt: now, UpdatedAt: now,
		})
		return err
	})
	return id, err
}

// RenameCategory changes a category's name.
func (s *Service) RenameCategory(ctx context.Context, venueID, id int64, in CategoryInput) error {
	name, err := cleanName(in.Name)
	if err != nil {
		return err
	}
	return s.edit(ctx, venueID, func(q *gen.Queries) error {
		if err := categoryNameFree(ctx, q, venueID, id, name, in.SameName); err != nil {
			return err
		}
		n, err := q.RenameCategory(ctx, gen.RenameCategoryParams{Name: name, Now: s.now(), VenueID: venueID, ID: id})
		return oneRow(n, err, ErrCategoryNotFound)
	})
}

// SetCategoryActive retires a category, taking every item in it off the
// till with it, or brings it back with the items it had.
func (s *Service) SetCategoryActive(ctx context.Context, venueID, id int64, active bool) error {
	return s.edit(ctx, venueID, func(q *gen.Queries) error {
		n, err := q.SetCategoryActive(ctx, gen.SetCategoryActiveParams{Active: active, Now: s.now(), VenueID: venueID, ID: id})
		return oneRow(n, err, ErrCategoryNotFound)
	})
}

// OrderCategories puts the categories in the order given. ids must name
// every category the venue has, retired ones included, once each.
func (s *Service) OrderCategories(ctx context.Context, venueID int64, ids []int64) error {
	return s.edit(ctx, venueID, func(q *gen.Queries) error {
		have, err := q.CategoryIDs(ctx, venueID)
		if err != nil {
			return fmt.Errorf("menus: reading categories: %w", err)
		}
		now := s.now()
		return resort(have, ids, ErrCategoryNotFound, func(id, sort int64) (int64, error) {
			return q.SetCategorySort(ctx, gen.SetCategorySortParams{SortOrder: sort, Now: now, VenueID: venueID, ID: id})
		})
	})
}

// CreateItem adds an item at the end of its category.
func (s *Service) CreateItem(ctx context.Context, venueID int64, in ItemInput) (int64, error) {
	var id int64
	err := s.edit(ctx, venueID, func(q *gen.Queries) error {
		item, err := s.checkItem(ctx, q, venueID, in)
		if err != nil {
			return err
		}
		if err := itemNameFree(ctx, q, venueID, 0, item.Name, in.SameName); err != nil {
			return err
		}
		if err := shortcodeFree(ctx, q, venueID, 0, item.Shortcode); err != nil {
			return err
		}
		next, err := q.NextItemSort(ctx, gen.NextItemSortParams{VenueID: venueID, CategoryID: item.CategoryID})
		if err != nil {
			return fmt.Errorf("menus: next item place: %w", err)
		}
		now := s.now()
		id, err = q.CreateItem(ctx, gen.CreateItemParams{
			VenueID: venueID, CategoryID: item.CategoryID, Name: item.Name, Price: item.Price.Minor, Hsn: item.HSN,
			TaxClassID: item.TaxClassID, StationID: item.StationID, CourseID: item.CourseID, SortOrder: next,
			CreatedAt: now, UpdatedAt: now,
			Description: item.Description, Diet: string(item.Diet), GlutenFree: item.GlutenFree, Popular: item.Popular,
			Shortcode: item.Shortcode, Packing: item.Packing.Minor,
		})
		return err
	})
	return id, err
}

// cleanPacking is a dish's packing as it is kept: none (left out, or zero)
// or an amount above zero in the venue's currency.
func cleanPacking(a money.Amount, currency string) (money.Amount, error) {
	none := money.Amount{Currency: currency}
	if a.IsZero() {
		return none, nil
	}
	if a.Currency != currency {
		return none, &Invalid{"packing", fmt.Sprintf("Prices at this venue are in %s.", currency)}
	}
	packing, err := money.New(a.Minor, a.Currency)
	if err != nil || packing.Minor < 0 {
		return none, &Invalid{"packing", "Give a packing price of zero or more, or leave it empty."}
	}
	return packing, nil
}

// UpdateItem changes an item. The next line rung up copies the change;
// every line already on a ticket keeps what it copied. An item moved to
// another category goes to the end of it.
func (s *Service) UpdateItem(ctx context.Context, venueID, id int64, in ItemInput) error {
	return s.editAt(ctx, venueID, "price", func(q *gen.Queries) error {
		current, err := q.ItemForEdit(ctx, gen.ItemForEditParams{VenueID: venueID, ID: id})
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: %d", ErrItemNotFound, id)
		}
		if err != nil {
			return fmt.Errorf("menus: reading item %d: %w", id, err)
		}
		item, err := s.checkItem(ctx, q, venueID, in)
		if err != nil {
			return err
		}
		if err := itemNameFree(ctx, q, venueID, id, item.Name, in.SameName); err != nil {
			return err
		}
		if err := shortcodeFree(ctx, q, venueID, id, item.Shortcode); err != nil {
			return err
		}
		sort := current.SortOrder
		if item.CategoryID != current.CategoryID {
			if sort, err = q.NextItemSort(ctx, gen.NextItemSortParams{VenueID: venueID, CategoryID: item.CategoryID}); err != nil {
				return fmt.Errorf("menus: next item place: %w", err)
			}
		}
		n, err := q.UpdateItem(ctx, gen.UpdateItemParams{
			CategoryID: item.CategoryID, Name: item.Name, Price: item.Price.Minor, Hsn: item.HSN,
			TaxClassID: item.TaxClassID, StationID: item.StationID, CourseID: item.CourseID, SortOrder: sort,
			Now: s.now(), VenueID: venueID, ID: id,
			Description: item.Description, Diet: string(item.Diet), GlutenFree: item.GlutenFree, Popular: item.Popular,
			Shortcode: item.Shortcode, Packing: item.Packing.Minor,
		})
		return oneRow(n, err, ErrItemNotFound)
	})
}

// SetItemActive retires an item or brings it back. An item brought back
// into a retired category stays off the till until the category is back.
func (s *Service) SetItemActive(ctx context.Context, venueID, id int64, active bool) error {
	return s.edit(ctx, venueID, func(q *gen.Queries) error {
		if active {
			// An item cannot come back charging a class that is retired.
			ok, err := q.ItemTaxClassActive(ctx, gen.ItemTaxClassActiveParams{VenueID: venueID, ID: id})
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("menus: reading item %d's tax class: %w", id, err)
			}
			if err == nil && !ok {
				return &Invalid{"tax_class_id", "This item's tax class is retired. Bring the class back, or edit the item to use another."}
			}
			// Nor onto a station or course that is retired: the menu read
			// fails on a course it does not have.
			live, err := q.ItemStationCourseActive(ctx, gen.ItemStationCourseActiveParams{VenueID: venueID, ID: id})
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("menus: reading item %d's station and course: %w", id, err)
			}
			if err == nil && !live.StationActive {
				return &Invalid{"station_id", "This item's station is retired. Bring the station back, or edit the item to use another."}
			}
			if err == nil && !live.CourseActive {
				return &Invalid{"course_id", "This item's course is retired. Bring the course back, or edit the item to use another."}
			}
			if err := shortcodeStillFree(ctx, q, venueID, id); err != nil {
				return err
			}
		}
		n, err := q.SetItemActive(ctx, gen.SetItemActiveParams{Active: active, Now: s.now(), VenueID: venueID, ID: id})
		return oneRow(n, err, ErrItemNotFound)
	})
}

// SetItemSoldOut marks an item sold out until the next trading day starts
// in the venue's timezone, or puts it back on sale now. It returns when it
// comes back, or nil. Retiring is separate: a sold-out item stays on the
// menu, shown as sold out, and returns by itself (ADR-109).
func (s *Service) SetItemSoldOut(ctx context.Context, venueID, id int64, soldOut bool) (*time.Time, error) {
	var until *time.Time
	err := s.edit(ctx, venueID, func(q *gen.Queries) error {
		at := sql.NullTime{}
		if soldOut {
			venue, err := q.VenueByID(ctx, venueID)
			if err != nil {
				return fmt.Errorf("menus: reading venue %d: %w", venueID, err)
			}
			loc, err := time.LoadLocation(venue.Timezone)
			if err != nil {
				return fmt.Errorf("menus: venue %d timezone %q: %w", venueID, venue.Timezone, err)
			}
			dayStart, err := svcshift.DayStart(ctx, q, venueID)
			if err != nil {
				return fmt.Errorf("menus: %w", err)
			}
			next, err := shift.NextDayStart(s.now(), loc, dayStart)
			if err != nil {
				return fmt.Errorf("menus: the next trading day: %w", err)
			}
			next = next.UTC()
			at, until = sql.NullTime{Time: next, Valid: true}, &next
		}
		n, err := q.SetItemSoldOut(ctx, gen.SetItemSoldOutParams{Until: at, Now: s.now(), VenueID: venueID, ID: id})
		return oneRow(n, err, ErrItemNotFound)
	})
	if err != nil {
		return nil, err
	}
	return until, nil
}

// OrderItems puts a category's items in the order given. ids must name
// every item in the category, retired ones included, once each.
func (s *Service) OrderItems(ctx context.Context, venueID, categoryID int64, ids []int64) error {
	return s.edit(ctx, venueID, func(q *gen.Queries) error {
		if _, err := s.category(ctx, q, venueID, categoryID); err != nil {
			return err
		}
		have, err := q.ItemIDsInCategory(ctx, gen.ItemIDsInCategoryParams{VenueID: venueID, CategoryID: categoryID})
		if err != nil {
			return fmt.Errorf("menus: reading items: %w", err)
		}
		now := s.now()
		return resort(have, ids, ErrItemNotFound, func(id, sort int64) (int64, error) {
			return q.SetItemSort(ctx, gen.SetItemSortParams{SortOrder: sort, Now: now, VenueID: venueID, ID: id})
		})
	})
}

// edit runs fn as one menu edit and, once it has committed, tells the
// stream. A failed edit tells nobody. It is editAt with a dish taken below
// zero said at the top of the form.
func (s *Service) edit(ctx context.Context, venueID int64, fn func(q *gen.Queries) error) error {
	return s.editAt(ctx, venueID, "", fn)
}

// editAt is edit, refusing a write that leaves a dish that can be rung below
// zero, the least its groups' bounds allow, where it could not be before or
// not as far (ADR-546, EB-5): a group's choices, a dish's price, the groups
// it offers, an import, or something brought back. The menu is read before
// and after fn in the same transaction, as the till would read it, so what
// fn wrote is seen and a menu already holding such a dish is not stopped
// from other edits. field is where the editor shows the refusal: a group's
// "modifiers", a dish's "price" or "ids", an import's "file", or "" for the
// top of the form.
//
// A menu the till cannot read (a row written by hand that the read refuses)
// sells nothing, so no dish on it can be rung below zero: there the edit
// runs as it did before this check, so the editor can still mend it.
func (s *Service) editAt(ctx context.Context, venueID int64, field string, fn func(q *gen.Queries) error) error {
	_, err := s.db.EditMenu(ctx, venueID, func(q *gen.Queries) error {
		before, err := db.MenuIn(ctx, q, venueID)
		if err != nil {
			return fn(q)
		}
		if err := fn(q); err != nil {
			return err
		}
		after, err := db.MenuIn(ctx, q, venueID)
		if err != nil {
			return fmt.Errorf("menus: the menu after the edit: %w", err)
		}
		if f, below := menu.NewlyBelowZero(before, after); below {
			return &Invalid{field, f.Refusal()}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.onChange(venueID)
	return nil
}

func (s *Service) now() time.Time { return s.clock.Now().UTC() }

// checkItem cleans an item and checks everything it names belongs to the
// venue and can be used. An HSN is required where the venue's tax profile
// prints one on every line; elsewhere it may stay, if well formed, so a
// menu written for GST (the demo menu, or a venue that changed profile)
// can still be edited (ADR-108).
func (s *Service) checkItem(ctx context.Context, q *gen.Queries, venueID int64, in ItemInput) (ItemInput, error) {
	name, err := cleanName(in.Name)
	if err != nil {
		return ItemInput{}, err
	}
	in.Name = name

	venue, err := q.VenueByID(ctx, venueID)
	if err != nil {
		return ItemInput{}, fmt.Errorf("menus: reading venue %d: %w", venueID, err)
	}
	if in.Price.Currency != venue.Currency {
		return ItemInput{}, &Invalid{"price", fmt.Sprintf("Prices at this venue are in %s.", venue.Currency)}
	}
	price, err := money.New(in.Price.Minor, in.Price.Currency)
	if err != nil || price.Minor < 0 {
		return ItemInput{}, &Invalid{"price", "Give a price of zero or more."}
	}
	in.Price = price
	if in.Packing, err = cleanPacking(in.Packing, venue.Currency); err != nil {
		return ItemInput{}, err
	}
	if err := cleanCard(&in); err != nil {
		return ItemInput{}, err
	}
	code, ok := menu.CleanShortcode(in.Shortcode)
	if !ok {
		return ItemInput{}, &Invalid{"shortcode", menu.ShortcodeRule}
	}
	in.Shortcode = code

	taxes, err := svcorder.VenueTaxes(ctx, q, venueID)
	if err != nil {
		return ItemInput{}, fmt.Errorf("menus: reading the venue's tax profile: %w", err)
	}
	in.HSN = strings.TrimSpace(in.HSN)
	switch needs := tax.NeedsHSN(taxes.Profile); {
	case needs && !tax.ValidHSN(in.HSN):
		return ItemInput{}, &Invalid{"hsn", "Every item needs an HSN or SAC code of 4, 6 or 8 digits: invoices show it."}
	case !needs && in.HSN != "" && !tax.ValidHSN(in.HSN):
		return ItemInput{}, &Invalid{"hsn", "An HSN or SAC code is 4, 6 or 8 digits. It is not needed here; you can leave it empty."}
	}

	return in, s.checkRefs(ctx, q, venueID, in)
}

// MaxDescriptionLength is the longest an item's description may be, in
// characters: one line on a card. The import reads a file by the same limit.
const MaxDescriptionLength = menu.MaxDescriptionLength

// isLineBreak is a control character or a Unicode line or paragraph
// separator. Format characters are left alone: the zero-width joiners that
// Devanagari and Malayalam need are among them.
func isLineBreak(r rune) bool {
	return unicode.IsControl(r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r)
}

// cleanCard checks what an item's card shows. The description is trimmed and
// held to one line; the mark is one the menu knows.
func cleanCard(in *ItemInput) error {
	in.Description = strings.TrimSpace(in.Description)
	switch {
	case utf8.RuneCountInString(in.Description) > MaxDescriptionLength:
		return &Invalid{"description", fmt.Sprintf("Keep the description to %d characters: it is one line on the item's card.", MaxDescriptionLength)}
	case strings.ContainsFunc(in.Description, isLineBreak):
		return &Invalid{"description", "The description is one line: take out the line breaks."}
	case !in.Diet.Valid():
		return &Invalid{"diet", "Choose veg, non-veg, egg, vegan, or no mark."}
	}
	return nil
}

// shortcodeFree refuses a shortcode another item not retired has: the till
// would not know which to ring up. self is the item being saved, 0 for a new
// one. It runs in the save's transaction, so nothing can take the code
// between the check and the write.
func shortcodeFree(ctx context.Context, q *gen.Queries, venueID, self int64, code string) error {
	other, err := shortcodeHolder(ctx, q, venueID, self, code)
	if err != nil || other == "" {
		return err
	}
	return shortcodeTaken(fmt.Sprintf("%s is %s's shortcode.", code, other))
}

// shortcodeStillFree is shortcodeFree for an item coming back: a retired item
// keeps its code but does not hold it, so another may have taken it since.
func shortcodeStillFree(ctx context.Context, q *gen.Queries, venueID, id int64) error {
	item, err := q.ItemForEdit(ctx, gen.ItemForEditParams{VenueID: venueID, ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return nil // the write that follows answers ErrItemNotFound
	}
	if err != nil {
		return fmt.Errorf("menus: reading item %d: %w", id, err)
	}
	other, err := shortcodeHolder(ctx, q, venueID, id, item.Shortcode)
	if err != nil || other == "" {
		return err
	}
	return shortcodeTaken(fmt.Sprintf(
		"%s is %s's shortcode now. Give this item another, or none, before bringing it back.", item.Shortcode, other))
}

// shortcodeHolder is the name of the item not retired, other than self, that
// has code; "" when none does, or code is none.
func shortcodeHolder(ctx context.Context, q *gen.Queries, venueID, self int64, code string) (string, error) {
	if code == "" {
		return "", nil
	}
	other, err := q.ItemWithShortcode(ctx, gen.ItemWithShortcodeParams{VenueID: venueID, Shortcode: code, ID: self})
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("menus: checking shortcode %q: %w", code, err)
	}
	return other.Name, nil
}

func shortcodeTaken(message string) error {
	return fmt.Errorf("%w: %w", ErrShortcodeTaken, &Invalid{"shortcode", message})
}

// checkRefs checks the category, tax class, station and course an item
// names. Each failure is about the field that named it.
func (s *Service) checkRefs(ctx context.Context, q *gen.Queries, venueID int64, in ItemInput) error {
	cat, err := s.category(ctx, q, venueID, in.CategoryID)
	if errors.Is(err, ErrCategoryNotFound) {
		return &Invalid{"category_id", "Choose a category."}
	}
	if err != nil {
		return err
	}
	if !cat.Active {
		return &Invalid{"category_id", "That category is retired. Bring it back first."}
	}

	class, err := q.TaxClassForEdit(ctx, gen.TaxClassForEditParams{VenueID: venueID, ID: in.TaxClassID})
	if err != nil {
		return refError(err, "tax_class_id", "Choose a tax class.")
	}
	if !class.Active {
		return &Invalid{"tax_class_id", "That tax class is retired. Choose another."}
	}
	station, err := q.StationForEdit(ctx, gen.StationForEditParams{VenueID: venueID, ID: in.StationID})
	if err != nil {
		return refError(err, "station_id", "Choose where it is made.")
	}
	if !station.Active {
		return &Invalid{"station_id", "That station is retired. Choose another."}
	}
	if !kitchen.StationKind(station.Kind).Makes() {
		return &Invalid{"station_id", "An expo makes nothing. Choose where it is made."}
	}
	course, err := q.CourseForEdit(ctx, gen.CourseForEditParams{VenueID: venueID, ID: in.CourseID})
	if err != nil {
		return refError(err, "course_id", "Choose a course.")
	}
	if !course.Active {
		return &Invalid{"course_id", "That course is retired. Choose another."}
	}
	return nil
}

func (s *Service) category(ctx context.Context, q *gen.Queries, venueID, id int64) (gen.CategoryForEditRow, error) {
	c, err := q.CategoryForEdit(ctx, gen.CategoryForEditParams{VenueID: venueID, ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return c, fmt.Errorf("%w: %d", ErrCategoryNotFound, id)
	}
	if err != nil {
		return c, fmt.Errorf("menus: reading category %d: %w", id, err)
	}
	return c, nil
}

// refError is a lookup of something an item names: not there is the
// field's fault, anything else is the database's.
func refError(err error, field, message string) error {
	if errors.Is(err, sql.ErrNoRows) {
		return &Invalid{field, message}
	}
	return fmt.Errorf("menus: checking %s: %w", field, err)
}

// oneRow turns an update's row count into a result: none changed means the
// id is not this venue's.
func oneRow(n int64, err error, notFound error) error {
	if err != nil {
		return err
	}
	if n != 1 {
		return notFound
	}
	return nil
}

// cleanName trims a name and checks its length.
func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return "", &Invalid{"name", "Give it a name."}
	case utf8.RuneCountInString(name) > MaxNameLength:
		return "", &Invalid{"name", fmt.Sprintf("Keep the name to %d characters.", MaxNameLength)}
	}
	return name, nil
}

// samePermutation reports whether want names exactly the ids in have, each
// once. have is distinct (a table's ids), so equal sorted lists leave no
// room for a repeat in want.
// resort gives each of ids its place in the list as its sort order, once ids
// is checked to name exactly the rows in have. set writes one row and
// answers how many it touched; none is notFound.
func resort(have, ids []int64, notFound error, set func(id, sort int64) (int64, error)) error {
	if !samePermutation(have, ids) {
		return ErrStaleOrder
	}
	for i, id := range ids {
		n, err := set(id, int64(i))
		if err := oneRow(n, err, notFound); err != nil {
			return err
		}
	}
	return nil
}

func samePermutation(have, want []int64) bool {
	a, b := slices.Clone(have), slices.Clone(want)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

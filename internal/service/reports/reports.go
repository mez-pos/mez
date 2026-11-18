// Package reports reads the range reports (phase 10, Task 5a, ADR-118):
// a range of trading days added up from the order events, through the
// Z-report's builder, with the venue's timezone, taxes, menu and staff.
// A day summed and stored (SumDay) stands in for its orders while they
// stand as it holds them (ADR-563 to ADR-566).
package reports

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/export"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/report"
	"github.com/mez-pos/mez/internal/domain/shift"
	"github.com/mez-pos/mez/internal/domain/zreport"
	svcorder "github.com/mez-pos/mez/internal/service/order"
	svcshift "github.com/mez-pos/mez/internal/service/shift"
	svcstock "github.com/mez-pos/mez/internal/service/stock"
)

// ErrBadRange is a range the reports cannot be read over.
var ErrBadRange = report.ErrBadRange

// ErrNoSheet is a report the range does not have as a table.
var ErrNoSheet = report.ErrNoSheet

// Service reads the reports.
type Service struct {
	db  *db.DB
	now func() time.Time
}

// New returns a Service.
func New(d *db.DB) (*Service, error) {
	if d == nil {
		return nil, errors.New("reports: a database is required")
	}
	return &Service{db: d, now: time.Now}, nil
}

// Query is what the owner asks for: trading days From to To inclusive,
// like "2026-10-01", and how sales over time are cut.
type Query struct {
	From  string       `json:"from"`
	To    string       `json:"to"`
	Every report.Every `json:"every"`
}

// Sales is a range's reports, with the staff they mention named.
type Sales struct {
	report.Result
	// Names are the staff the report mentions, by ID, as they are named now.
	Names map[int64]string `json:"names"`
	// Roles are the role each of them holds now, by the same ID. Someone no
	// longer on record has none.
	Roles map[int64]string `json:"roles"`
}

// Sales reads a range's reports.
func (s *Service) Sales(ctx context.Context, venueID int64, qy Query) (Sales, error) {
	q := s.db.Queries()
	f, err := frameOf(ctx, q, venueID)
	if err != nil {
		return Sales{}, err
	}
	if qy.Every == "" {
		qy.Every = report.Day
	}
	rg := f.rangeOf(qy.From, qy.To, qy.Every)
	in, err := s.rangeInput(ctx, venueID, f, rg)
	if err != nil {
		return Sales{}, err
	}
	res, err := report.Build(in)
	if err != nil {
		return Sales{}, fmt.Errorf("reports: %s to %s: %w", qy.From, qy.To, err)
	}
	staff, err := staffOf(ctx, q, venueID)
	if err != nil {
		return Sales{}, err
	}
	return named(res, staff), nil
}

// Items is what each item sold over a range and what it cost to make.
type Items struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Currency string `json:"currency"`
	// Items are the report's items, the largest sales first.
	Items []report.ItemMargin `json:"items"`
	// KeptFrom is the trading day the stock ledger first kept the dish on a
	// sale, or "" when it never has: before it no dish has a cost.
	KeptFrom string `json:"kept_from,omitempty"`
	// Short says the range has sales from before then, so no cost in it is
	// taken as whole and no margin is given.
	Short bool `json:"short"`
}

// Items reads a range's items with their cost and margin (rebuild Task
// 16d3, ADR-189). The sales are the sales report's own; the cost is what the
// stock ledger moved for each dish, at the cost it had then. The two are
// read one after the other, not in one snapshot: an order closing between
// them shows as units that do not match, and so as no margin, until the
// next read.
func (s *Service) Items(ctx context.Context, venueID int64, qy Query) (Items, error) {
	sales, err := s.Sales(ctx, venueID, qy)
	if err != nil {
		return Items{}, err
	}
	q := s.db.Queries()
	v, err := q.VenueByID(ctx, venueID)
	if err != nil {
		return Items{}, fmt.Errorf("reports: reading venue %d: %w", venueID, err)
	}
	loc, err := time.LoadLocation(v.Timezone)
	if err != nil {
		return Items{}, fmt.Errorf("reports: venue timezone %q: %w", v.Timezone, err)
	}
	dayStart, err := svcshift.DayStart(ctx, q, venueID)
	if err != nil {
		return Items{}, fmt.Errorf("reports: %w", err)
	}
	costs, err := svcstock.CostByDish(ctx, q, svcstock.DishRange{
		VenueID: venueID, From: sales.From, To: sales.To, Loc: loc, DayStart: dayStart, Currency: v.Currency,
	})
	if errors.Is(err, svcstock.ErrBadRange) {
		// The sales report takes a longer range than the stock ledger is read over.
		return Items{}, fmt.Errorf("%w: %v", ErrBadRange, err)
	}
	if err != nil {
		return Items{}, fmt.Errorf("reports: %w", err)
	}
	byKey := make(map[string]report.DishCost, len(costs.Dishes))
	for id, c := range costs.Dishes {
		byKey[strconv.FormatInt(id, 10)] = report.DishCost{Cost: c.Cost, Movements: c.Movements, Uncosted: c.Uncosted, Units: c.Units, PutBack: c.PutBack}
	}
	short := costs.NoDish > 0
	return Items{
		From: sales.From, To: sales.To, Currency: v.Currency,
		Items: report.Margins(sales.Totals.ByItem, byKey, short), KeptFrom: costs.KeptFrom, Short: short,
	}, nil
}

// SalesTable is one of a range's reports as a table, for a CSV download
// (phase 10, Task 5b, ADR-119): the same figures Sales answers with.
func (s *Service) SalesTable(ctx context.Context, venueID int64, qy Query, sheet report.Sheet) (export.Table, error) {
	// Before the orders are read: a wrong name should not cost a year of them.
	if err := sheet.Check(); err != nil {
		return export.Table{}, err
	}
	res, err := s.Sales(ctx, venueID, qy)
	if err != nil {
		return export.Table{}, err
	}
	return res.Table(sheet)
}

// frame is what every report of a venue is read with: its money, its
// clock and its menu.
type frame struct {
	currency   string
	zone       string
	loc        *time.Location
	dayStart   time.Duration
	taxCode    string
	taxes      order.Taxes
	categories map[int64]zreport.Category
}

func frameOf(ctx context.Context, q *gen.Queries, venueID int64) (frame, error) {
	v, err := q.VenueByID(ctx, venueID)
	if err != nil {
		return frame{}, fmt.Errorf("reports: reading venue %d: %w", venueID, err)
	}
	loc, err := time.LoadLocation(v.Timezone)
	if err != nil {
		return frame{}, fmt.Errorf("reports: venue timezone %q: %w", v.Timezone, err)
	}
	dayStart, err := svcshift.DayStart(ctx, q, venueID)
	if err != nil {
		return frame{}, fmt.Errorf("reports: %w", err)
	}
	taxes, err := svcorder.VenueTaxes(ctx, q, venueID)
	if err != nil {
		return frame{}, fmt.Errorf("reports: %w", err)
	}
	categories, err := itemCategories(ctx, q, venueID)
	if err != nil {
		return frame{}, err
	}
	return frame{
		currency: v.Currency, zone: v.Timezone, loc: loc, dayStart: dayStart, taxCode: v.TaxProfile, taxes: taxes, categories: categories,
	}, nil
}

func (f frame) rangeOf(from, to string, every report.Every) report.Range {
	return report.Range{From: from, To: to, Every: every, Loc: f.loc, DayStart: f.dayStart}
}

func (f frame) build(rg report.Range, orders [][]shift.StampedEvent) (report.Result, error) {
	in := f.input(rg)
	in.Orders = orders
	return report.Build(in)
}

// input is a range's report.Input with no orders yet.
func (f frame) input(rg report.Range) report.Input {
	return report.Input{Range: rg, Currency: f.currency, Taxes: f.taxes, Categories: f.categories}
}

// rangeOrders is the whole streams of the orders touching a range's days.
func rangeOrders(ctx context.Context, q *gen.Queries, venueID int64, rg report.Range) ([][]shift.StampedEvent, error) {
	periods, err := rg.Periods()
	if err != nil {
		return nil, err
	}
	from, to, err := instants(rg, periods)
	if err != nil {
		return nil, err
	}
	orders, _, err := ordersTouching(ctx, q, venueID, from, to)
	return orders, err
}

// instants is the UTC span the range's trading days run over, to read the
// orders it touches. Events are placed by their trading day afterwards, so
// a span a little wide on a daylight-saving night costs nothing but reads.
func instants(rg report.Range, periods []report.Period) (time.Time, time.Time, error) {
	if len(periods) == 0 {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: no days", report.ErrBadRange)
	}
	first, err := time.ParseInLocation("2006-01-02", rg.From, rg.Loc)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: %v", report.ErrBadRange, err)
	}
	last, err := time.ParseInLocation("2006-01-02", rg.To, rg.Loc)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("%w: %v", report.ErrBadRange, err)
	}
	from := first.Add(rg.DayStart - time.Hour)
	to := last.AddDate(0, 0, 1).Add(rg.DayStart + time.Hour)
	return from.UTC(), to.UTC(), nil
}

// ordersTouching is the whole streams of the orders with any event between
// from and to, with their IDs.
func ordersTouching(ctx context.Context, q *gen.Queries, venueID int64, from, to time.Time) ([][]shift.StampedEvent, []int64, error) {
	rows, err := q.OrderEventsTouchingRange(ctx, gen.OrderEventsTouchingRangeParams{VenueID: venueID, FromAt: from, ToAt: to})
	if err != nil {
		return nil, nil, fmt.Errorf("reports: reading the orders: %w", err)
	}
	events := make([]eventRow, len(rows))
	for i, r := range rows {
		events[i] = eventRow(r)
	}
	return streams(events)
}

// eventRow is an order event as the queries read it.
type eventRow struct {
	OrderID  int64
	Seq      int64
	Type     string
	Payload  string
	ActorID  int64
	DeviceID int64
	At       time.Time
	ShiftID  int64
}

// streams is event rows, in order by order and seq, as each order's stream
// and its ID.
func streams(rows []eventRow) ([][]shift.StampedEvent, []int64, error) {
	orders := [][]shift.StampedEvent{}
	ids := []int64{}
	for _, r := range rows {
		p, err := order.DecodePayload(order.Type(r.Type), json.RawMessage(r.Payload))
		if err != nil {
			return nil, nil, fmt.Errorf("reports: order %d, seq %d: %w", r.OrderID, r.Seq, err)
		}
		if len(ids) == 0 || r.OrderID != ids[len(ids)-1] {
			orders = append(orders, nil)
			ids = append(ids, r.OrderID)
		}
		e := order.Event{Seq: r.Seq, Type: order.Type(r.Type), At: r.At.UTC(), ActorID: r.ActorID, DeviceID: r.DeviceID, Payload: p}
		orders[len(orders)-1] = append(orders[len(orders)-1], shift.StampedEvent{Event: e, ShiftID: r.ShiftID})
	}
	return orders, ids, nil
}

func itemCategories(ctx context.Context, q *gen.Queries, venueID int64) (map[int64]zreport.Category, error) {
	rows, err := q.ItemCategoriesForVenue(ctx, venueID)
	if err != nil {
		return nil, fmt.Errorf("reports: reading the menu's categories: %w", err)
	}
	out := make(map[int64]zreport.Category, len(rows))
	for _, r := range rows {
		out[r.ItemID] = zreport.Category{ID: r.CategoryID, Name: r.CategoryName}
	}
	return out, nil
}

// person is a staff member as a report shows them: their name and their role's.
type person struct {
	name, role string
}

// staffOf is everyone at the venue, inactive too, by ID.
func staffOf(ctx context.Context, q *gen.Queries, venueID int64) (map[int64]person, error) {
	rows, err := q.StaffForVenue(ctx, venueID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("reports: reading staff: %w", err)
	}
	out := make(map[int64]person, len(rows))
	for _, r := range rows {
		out[r.ID] = person{name: r.Name, role: r.RoleName}
	}
	return out, nil
}

// named puts names to the staff the report mentions: each staff group is
// named, and Names and Roles hold everyone it mentions: those who removed
// lines and those who took tips included.
func named(res report.Result, all map[int64]person) Sales {
	names, roles := map[int64]string{}, map[int64]string{}
	mention := func(id int64) string {
		p, ok := all[id]
		if !ok {
			p = person{name: "Someone no longer on record"}
		}
		names[id], roles[id] = p.name, p.role
		return p.name
	}
	byStaff := slices.Clone(res.Totals.ByStaff)
	for i, g := range byStaff {
		if id, err := strconv.ParseInt(g.Key, 10, 64); err == nil && id != 0 {
			byStaff[i].Name = mention(id)
		}
	}
	for _, r := range res.Totals.Removed {
		mention(r.StaffID)
	}
	for _, t := range res.Totals.TipsBy {
		mention(t.StaffID)
	}
	res.Totals.ByStaff = byStaff
	return Sales{Result: res, Names: names, Roles: roles}
}

package order

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// SettingDayStart is the venue setting for when the trading day begins, local
// time, written "04:00". Unset is shift.DefaultDayStart. The shift service
// owns what it means; the key lives here because that package imports this one.
const SettingDayStart = "shift.day_start"

// maxDayOrders caps the day's list: a very busy counter's whole day.
const maxDayOrders = 500

// DayStatus is what the orders list calls an order: one word a cashier
// filters by, where order.Status is the five states the machine moves through.
type DayStatus string

const (
	DayOpen     DayStatus = "open"     // not closed: open, held, being paid, reopened
	DayPaid     DayStatus = "paid"     // closed, and nothing given back; or settled and kept at its table
	DayRefunded DayStatus = "refunded" // closed, with a credit note against it
	DayVoided   DayStatus = "voided"   // closed with every line voided: nothing was sold
	DayJoined   DayStatus = "joined"   // ended by joining another party's bill: its dishes are sold there
)

// DayStatuses is every status, for the API's generated vocabulary.
func DayStatuses() []DayStatus {
	return []DayStatus{DayOpen, DayPaid, DayRefunded, DayVoided, DayJoined}
}

// DayStatusOf reads an order's place on the list from its projection.
//
// A ticket paid in full and kept open at its table, for the party's next
// round (ADR-372), is paid: "open" beside a settled bill told a cashier it
// was owed (ADR-383). An order to collect stays open until it is handed
// over (ADR-253), which is what puts it under To collect.
func DayStatusOf(st order.State) DayStatus {
	// Before voided, which it would read as: it has no line of its own
	// left, and nothing of it was voided by going (ADR-644, 12).
	if st.JoinedInto != nil {
		return DayJoined
	}
	if st.Status != order.StatusClosed {
		if paidInFull(st) && !toCollect(st) {
			return DayPaid
		}
		return DayOpen
	}
	if st.Totals.Credited.Minor > 0 {
		return DayRefunded
	}
	sold := false
	for _, l := range st.Lines {
		// A comped line was served; a voided one never was.
		if l.Status != order.LineStatusVoided {
			sold = true
			break
		}
	}
	if !sold {
		return DayVoided
	}
	return DayPaid
}

// paidInFull reports whether an open order's bill is settled: invoiced, with
// nothing owed.
func paidInFull(st order.State) bool {
	return st.Status == order.StatusSettling && st.Invoiced && st.Totals.BalanceDue.IsZero()
}

// toCollect reports whether an order is one to collect: no table, and not
// rung up at the counter, whose sales close when paid (ADR-383).
func toCollect(st order.State) bool {
	return st.TableID == 0 && st.Channel != order.ChannelCounter
}

// Day is the orders of one trading day, newest first, and what the day
// collected.
type Day struct {
	Day    string // the trading day, 2026-10-05
	Orders []Result
	// Collected is what the day took: its payments, less its voids and
	// refunds, each on the day it was made whichever order it was on, tips
	// apart (order.Collected). Not what the orders listed took in their
	// lives: a tab carried over a night paid some of it the day before
	// (RT-1, Phase 20 Task 62, ADR-713).
	Collected money.Amount
	// PickupCodes is what each order to collect is called out by (ADR-249),
	// by order id. An order that is not one is not in it. The code is the
	// round's and not the ticket's, so it is read beside the orders.
	PickupCodes map[int64]string
}

// DayOrders lists the venue's orders for the trading day it is now: every
// order opened or closed since the day began, and any still open from before
// it, each projected as a read of it would be.
func (s *Service) DayOrders(ctx context.Context, venueID int64) (Day, error) {
	q := s.db.Queries()
	v, err := loadVenue(ctx, q, venueID)
	if err != nil {
		return Day{}, err
	}
	dayStart, err := dayStartOf(ctx, q, venueID)
	if err != nil {
		return Day{}, err
	}
	at := s.clock.Now()
	day, err := shift.TradingDay(at, v.Location, dayStart)
	if err != nil {
		return Day{}, fmt.Errorf("the trading day of venue %d: %w", venueID, err)
	}
	since, err := shift.DayStartAt(at, v.Location, dayStart)
	if err != nil {
		return Day{}, fmt.Errorf("the trading day of venue %d: %w", venueID, err)
	}
	until, err := shift.NextDayStart(at, v.Location, dayStart)
	if err != nil {
		return Day{}, fmt.Errorf("the trading day of venue %d: %w", venueID, err)
	}
	// Timestamps are stored in UTC and compared as text.
	since, until = since.UTC(), until.UTC()
	rows, err := q.OrdersOfDay(ctx, gen.OrdersOfDayParams{VenueID: venueID, Since: since, Max: maxDayOrders})
	if err != nil {
		return Day{}, fmt.Errorf("listing the day's orders of venue %d: %w", venueID, err)
	}
	collected, err := collectedBetween(ctx, q, venueID, v.Currency, since, until)
	if err != nil {
		return Day{}, err
	}
	out := Day{Day: day, Orders: make([]Result, 0, len(rows)), Collected: collected}
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
		state, err := s.db.LoadOrder(ctx, r.ID, v.Taxes)
		if err != nil {
			return Day{}, err
		}
		out.Orders = append(out.Orders, Result{OrderID: r.ID, PublicID: r.PublicID, State: state})
	}
	out.PickupCodes = map[int64]string{}
	if len(ids) == 0 {
		return out, nil
	}
	// The codes of the orders listed, read by those orders (ADR-708).
	codes, err := q.PickupCodesOfOrders(ctx, gen.PickupCodesOfOrdersParams{VenueID: venueID, OrderIds: ids})
	if err != nil {
		return Day{}, fmt.Errorf("reading the day's pickup codes of venue %d: %w", venueID, err)
	}
	for _, c := range codes {
		out.PickupCodes[c.OrderID] = c.PickupCode
	}
	return out, nil
}

// collectedBetween is what the venue took from since until until: the
// payments, voids and refunds recorded between them, added up by
// order.Collected (Phase 20 Task 62, ADR-713).
func collectedBetween(ctx context.Context, q *gen.Queries, venueID int64, currency string, since, until time.Time) (money.Amount, error) {
	rows, err := q.TakingsBetween(ctx, gen.TakingsBetweenParams{VenueID: venueID, FromAt: since, ToAt: until})
	if err != nil {
		return money.Amount{}, fmt.Errorf("reading what venue %d took: %w", venueID, err)
	}
	takings := make([]order.Taking, len(rows))
	for i, r := range rows {
		p, err := order.DecodePayload(order.Type(r.Type), json.RawMessage(r.Payload))
		if err != nil {
			return money.Amount{}, fmt.Errorf("order %d, seq %d: %w", r.OrderID, r.Seq, err)
		}
		takings[i] = order.Taking{Payload: p}
		if r.Voided == "" {
			continue
		}
		v, err := order.DecodePayload(order.TypePaymentTendered, json.RawMessage(r.Voided))
		if err != nil {
			return money.Amount{}, fmt.Errorf("order %d, the payment seq %d voids: %w", r.OrderID, r.Seq, err)
		}
		if paid, ok := v.(order.PaymentTendered); ok {
			takings[i].Voided = &paid
		}
	}
	out, err := order.Collected(currency, takings)
	if err != nil {
		return money.Amount{}, fmt.Errorf("adding up what venue %d took: %w", venueID, err)
	}
	return out, nil
}

// dayStartOf is when the venue's trading day begins. A value that is not a
// time of day is ErrVenueConfig: a trading day cannot be guessed at.
func dayStartOf(ctx context.Context, q *gen.Queries, venueID int64) (d time.Duration, err error) {
	row, err := q.Setting(ctx, gen.SettingParams{VenueID: venueID, Key: SettingDayStart})
	if errors.Is(err, sql.ErrNoRows) {
		return shift.DefaultDayStart, nil
	}
	if err != nil {
		return 0, fmt.Errorf("reading %s: %w", SettingDayStart, err)
	}
	d, err = shift.ParseDayStart(strings.TrimSpace(row.Value))
	if err != nil {
		return 0, fmt.Errorf("%w: %s is %q, not a time of day like 04:00", ErrVenueConfig, SettingDayStart, row.Value)
	}
	return d, nil
}

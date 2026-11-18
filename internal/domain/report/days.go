package report

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
	"github.com/mez-pos/mez/internal/domain/zreport"
)

// DaySums is a trading day summed (Phase 20 Task 14c1, ADR-563): the figures of
// the orders whose every event is on it, as a range's totals count them;
// its invoices by the hour of the clock; and those orders, each at the
// last event it was summed at. A range takes a day in place of its orders
// while every one of them still stands at that event (Usable). A day holds
// no order that ran into another day: those are read live.
type DaySums struct {
	Day string `json:"day"`
	// Version is the zreport.SumsVersion it was summed under: a day of
	// another is not taken.
	Version int          `json:"version"`
	Sums    zreport.Sums `json:"sums"`
	// Hours are the day's invoices by the hour of the venue's clock they
	// were issued in, for the heatmap; only hours with one are kept.
	Hours map[int]zreport.SaleSums `json:"hours"`
	// Orders are the orders summed, by ID, each at its last event then.
	Orders []Held `json:"orders"`
}

// Held is an order a day holds, at the last event it was summed at.
type Held struct {
	ID  int64 `json:"id"`
	Seq int64 `json:"seq"`
}

// DayInput is what a day is summed from.
type DayInput struct {
	Day      string
	Loc      *time.Location
	DayStart time.Duration
	Currency string
	Taxes    order.Taxes
	// Orders are the whole streams of the orders with any event on the
	// day; the day keeps those wholly on it.
	Orders [][]shift.StampedEvent
	// IDs are Orders' IDs, one each, in its order.
	IDs []int64
}

// dayKey is a day's sums, and dayHourKey an hour of its clock's, as SumDay
// sums them (a range's own keys are in report.go; the two never meet).
const dayKey = "day"

func dayHourKey(hour int) string { return "h:" + strconv.Itoa(hour) }

// SumDay sums a trading day from the orders touching it: those whose every
// event is on it, every event counted as a range's totals count it, and
// each invoice in its hour.
func SumDay(in DayInput) (DaySums, error) {
	rg := Range{From: in.Day, To: in.Day, Every: Day, Loc: in.Loc, DayStart: in.DayStart}
	if err := rg.check(); err != nil {
		return DaySums{}, err
	}
	if len(in.IDs) != len(in.Orders) {
		return DaySums{}, fmt.Errorf("%w: %d IDs for %d orders", ErrBadDays, len(in.IDs), len(in.Orders))
	}
	var orders [][]shift.StampedEvent
	var ids []int64
	var held []Held
	for i, events := range in.Orders {
		if !wholly(events, in.Day, in.Loc, in.DayStart) {
			continue
		}
		orders = append(orders, events)
		ids = append(ids, in.IDs[i])
		held = append(held, Held{ID: in.IDs[i], Seq: events[len(events)-1].Event.Seq})
	}
	sums, err := zreport.SumEach(zreport.Input{Currency: in.Currency, Taxes: in.Taxes, Orders: orders, IDs: ids}, func(se shift.StampedEvent) []string {
		if _, ok := se.Event.Payload.(order.InvoiceIssued); ok {
			return []string{dayKey, dayHourKey(se.Event.At.In(in.Loc).Hour())}
		}
		return []string{dayKey}
	})
	if err != nil {
		return DaySums{}, fmt.Errorf("report: summing %s: %w", in.Day, err)
	}
	d := DaySums{Day: in.Day, Version: zreport.SumsVersion, Hours: map[int]zreport.SaleSums{}, Orders: held}
	if d.Orders == nil {
		d.Orders = []Held{}
	}
	if d.Sums, err = sumsUnder(sums, dayKey, in.Currency); err != nil {
		return DaySums{}, err
	}
	for h := range 24 {
		if s, ok := sums[dayHourKey(h)]; ok {
			d.Hours[h] = s.Sales
		}
	}
	return d, nil
}

// wholly says whether every event of an order is on the trading day.
func wholly(events []shift.StampedEvent, day string, loc *time.Location, dayStart time.Duration) bool {
	if len(events) == 0 {
		return false
	}
	for _, se := range events {
		d, err := shift.TradingDay(se.Event.At, loc, dayStart)
		if err != nil || d != day {
			return false
		}
	}
	return true
}

// Usable is the days a range can take in place of their orders: each a
// day of From to To, the first of its date given, summed under this
// SumsVersion, whole (its hours' bills its bills), and every order it
// holds read by the range (reading, each order at its last event) at the
// event it was summed at, once, and in no day taken before it. A day an
// order was written to since, or that the range no longer reads (last
// written before it, with the clock set back), is not usable: its orders
// are read live. A range cut at a moment takes none. Whether a day was
// summed under the venue as it stands is the caller's.
func Usable(rg Range, days []DaySums, reading map[int64]int64) []DaySums {
	if !rg.Until.IsZero() {
		return nil
	}
	taken := map[int64]bool{}
	seen := map[string]bool{}
	var out []DaySums
	for _, d := range days {
		if !rg.holds(d.Day) || seen[d.Day] || d.Version != zreport.SumsVersion || !whole(d) || !standing(d, reading, taken) {
			continue
		}
		seen[d.Day] = true
		for _, h := range d.Orders {
			taken[h.ID] = true
		}
		out = append(out, d)
	}
	return out
}

// standing says whether every order a day holds is read by the range at
// the event it was summed at, once, and in no day taken before.
func standing(d DaySums, reading map[int64]int64, taken map[int64]bool) bool {
	once := map[int64]bool{}
	for _, h := range d.Orders {
		seq, ok := reading[h.ID]
		if !ok || seq != h.Seq || taken[h.ID] || once[h.ID] {
			return false
		}
		once[h.ID] = true
	}
	return true
}

// whole says whether a day's hours hold its bills, as summing left them.
func whole(d DaySums) bool {
	var bills int64
	for _, h := range d.Hours {
		bills += h.Bills
	}
	return bills == d.Sums.Sales.Bills
}

// holds says whether day is one of the range's, written as a day is.
func (r Range) holds(day string) bool {
	d, err := time.Parse(dayFormat, day)
	return err == nil && d.Format(dayFormat) == day && day >= r.From && day <= r.To
}

// HeldBy is every order the days hold, for the caller to read the rest
// live.
func HeldBy(days []DaySums) map[int64]bool {
	out := map[int64]bool{}
	for _, d := range days {
		for _, h := range d.Orders {
			out[h.ID] = true
		}
	}
	return out
}

// sumsUnder is the sums under key, or the sums of nothing.
func sumsUnder(sums map[string]zreport.Sums, key, currency string) (zreport.Sums, error) {
	if s, ok := sums[key]; ok {
		return s, nil
	}
	return zreport.NewSums(currency)
}

// salesOnly is sums with nothing but sales, an hour of a day's.
func salesOnly(s zreport.SaleSums, currency string) (zreport.Sums, error) {
	out, err := zreport.NewSums(currency)
	if err != nil {
		return zreport.Sums{}, err
	}
	out.Sales = s
	return out, nil
}

// sortedHours is a day's hours in order, so a range adds them the same way
// each time.
func sortedHours(d DaySums) []int {
	hours := make([]int, 0, len(d.Hours))
	for h := range d.Hours {
		hours = append(hours, h)
	}
	slices.Sort(hours)
	return hours
}

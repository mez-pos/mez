package report

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
	"github.com/mez-pos/mez/internal/domain/zreport"
)

// trade is three weeks of orders, 28 September to 18 October 2026, told
// here in Kolkata, each with its ID, in the order of their IDs:
//
//   - 100, Wednesday 30 September: a cake, by card, before the month ends.
//   - 101, Monday 5th: two coffees, 10% off one, cash.
//   - 102, Monday 5th: QR table, a cake and a coffee split over card and
//     UPI, the UPI with a 10.00 tip.
//   - 103, Tuesday 6th: a coffee rung by mistake and removed, a coffee
//     comped, a cake voided by a manager, a cake paid by card.
//   - 104, Tuesday 6th 23:30 to Wednesday 01:10: Tuesday's trade all of it.
//   - 105, Thursday 8th 03:30 to 04:30: across the day start, so on two days.
//   - 106, Friday 9th: two coffees, cash; one credited and refunded a week
//     later, Friday 16th.
//   - 107, Saturday 10th: the coffee renamed "Coffee, filter", by card.
//   - 108, Sunday 11th to Monday 12th: a deposit on the card, the rest cash,
//     invoiced at 13:01, in the hour Monday 5th's QR table was.
//   - 109, Tuesday 13th at 10: a tipped card payment voided, cash with a
//     smaller tip; in the hour Tuesday 6th's 103 was.
//   - 110, Wednesday 14th: still open, a part paid by UPI.
//   - 111, Thursday 15th: cash, its invoice reprinted.
func trade(t *testing.T) ([][]shift.StampedEvent, []int64, map[string]*bill) {
	t.Helper()
	pay := func(b *bill, when time.Time, method order.PaymentMethod, amount, tip int64, by int64) int64 {
		return b.add(when, order.PaymentTendered{Method: method, Amount: inr(amount), Tip: inr(tip), TenderedBy: by})
	}
	bills := map[string]*bill{}

	z := newBill(t, ist(9, 30, 18, 0), order.ChannelCounter, 4)
	z.line(ist(9, 30, 18, 1), 7, "Cake", 1, 20000)
	pay(z, ist(9, 30, 18, 2), order.PaymentCard, 21000, 0, 4)
	z.invoice(ist(9, 30, 18, 3), "INV/26-27/000009")

	a := newBill(t, ist(10, 5, 9, 0), order.ChannelCounter, 3)
	coffee := a.line(ist(10, 5, 9, 1), 1, "Coffee", 2, 10000)
	a.add(ist(10, 5, 9, 2), order.DiscountApplied{Scope: order.ScopeLine, LineID: coffee, Kind: order.DiscountPercent, BasisPoints: 1000, Reason: "regular"})
	pay(a, ist(10, 5, 9, 4), order.PaymentCash, 18900, 0, 3)
	a.invoice(ist(10, 5, 9, 5), "INV/26-27/000010")
	bills["a"] = a

	b := newBill(t, ist(10, 5, 12, 0), order.ChannelQRTable, 5)
	b.line(ist(10, 5, 12, 1), 7, "Cake", 1, 20000)
	b.line(ist(10, 5, 12, 2), 1, "Coffee", 1, 10000)
	pay(b, ist(10, 5, 12, 50), order.PaymentCard, 15000, 0, 5)
	pay(b, ist(10, 5, 12, 55), order.PaymentUPI, 16500, 1000, 5)
	b.invoice(ist(10, 5, 13, 0), "INV/26-27/000011")
	bills["b"] = b

	c := newBill(t, ist(10, 6, 10, 0), order.ChannelCounter, 3)
	c.line(ist(10, 6, 10, 1), 7, "Cake", 1, 20000)
	mistake := c.line(ist(10, 6, 10, 2), 1, "Coffee", 1, 10000)
	comped := c.line(ist(10, 6, 10, 3), 1, "Coffee", 1, 10000)
	voided := c.line(ist(10, 6, 10, 4), 7, "Cake", 1, 20000)
	c.add(ist(10, 6, 10, 5), order.LineVoided{LineID: mistake, ReasonCode: order.ReasonEnteredInError, AuthorisedBy: 3})
	c.add(ist(10, 6, 10, 6), order.LineComped{LineID: comped, ReasonCode: "birthday", AuthorisedBy: 2})
	c.add(ist(10, 6, 10, 7), order.LineVoided{LineID: voided, ReasonCode: "guest_left", AuthorisedBy: 2})
	pay(c, ist(10, 6, 10, 9), order.PaymentCard, 21000, 0, 3)
	c.invoice(ist(10, 6, 10, 10), "INV/26-27/000012")
	bills["c"] = c

	d := newBill(t, ist(10, 6, 23, 30), order.ChannelCounter, 4)
	d.line(ist(10, 6, 23, 31), 7, "Cake", 1, 20000)
	pay(d, ist(10, 7, 1, 5), order.PaymentCash, 21000, 0, 4)
	d.invoice(ist(10, 7, 1, 10), "INV/26-27/000013")
	bills["d"] = d

	e := newBill(t, ist(10, 8, 3, 30), order.ChannelCounter, 4)
	e.line(ist(10, 8, 3, 31), 1, "Coffee", 1, 10000)
	pay(e, ist(10, 8, 4, 20), order.PaymentCash, 10500, 0, 4)
	e.invoice(ist(10, 8, 4, 30), "INV/26-27/000014")
	bills["e"] = e

	f := newBill(t, ist(10, 9, 11, 0), order.ChannelCounter, 3)
	two := f.line(ist(10, 9, 11, 1), 1, "Coffee", 2, 10000)
	paid := pay(f, ist(10, 9, 11, 4), order.PaymentCash, 21000, 0, 3)
	f.invoice(ist(10, 9, 11, 5), "INV/26-27/000015")
	bills["f"] = f

	g := newBill(t, ist(10, 10, 15, 0), order.ChannelCounter, 3)
	g.line(ist(10, 10, 15, 1), 1, "Coffee, filter", 1, 10000)
	pay(g, ist(10, 10, 15, 3), order.PaymentCard, 10500, 0, 3)
	g.invoice(ist(10, 10, 15, 4), "INV/26-27/000016")
	bills["g"] = g

	h := newBill(t, ist(10, 11, 19, 0), order.ChannelQRTable, 5)
	h.line(ist(10, 11, 19, 1), 7, "Cake", 1, 20000)
	h.line(ist(10, 11, 19, 2), 1, "Coffee", 1, 10000)
	pay(h, ist(10, 11, 20, 0), order.PaymentCard, 10000, 0, 5)
	pay(h, ist(10, 12, 12, 59), order.PaymentCash, 21500, 0, 5)
	h.invoice(ist(10, 12, 13, 1), "INV/26-27/000017")
	bills["h"] = h

	i := newBill(t, ist(10, 13, 10, 0), order.ChannelCounter, 3)
	i.line(ist(10, 13, 10, 1), 1, "Coffee", 1, 10000)
	tipped := pay(i, ist(10, 13, 10, 2), order.PaymentCard, 10500, 2000, 3)
	i.add(ist(10, 13, 10, 3), order.PaymentVoided{PaymentID: tipped, Reason: "wrong card", AuthorisedBy: 2})
	pay(i, ist(10, 13, 10, 4), order.PaymentCash, 10500, 500, 3)
	i.invoice(ist(10, 13, 10, 5), "INV/26-27/000018")
	bills["i"] = i

	j := newBill(t, ist(10, 14, 18, 0), order.ChannelQRTable, 5)
	j.line(ist(10, 14, 18, 1), 1, "Coffee", 2, 10000)
	pay(j, ist(10, 14, 18, 30), order.PaymentUPI, 5000, 0, 5)
	bills["j"] = j

	k := newBill(t, ist(10, 15, 8, 0), order.ChannelCounter, 3)
	k.line(ist(10, 15, 8, 1), 1, "Coffee", 1, 10000)
	pay(k, ist(10, 15, 8, 2), order.PaymentCash, 10500, 0, 3)
	k.invoice(ist(10, 15, 8, 3), "INV/26-27/000019")
	k.add(ist(10, 15, 8, 30), order.InvoiceReprinted{InvoiceNo: "INV/26-27/000019", Reason: "guest asked", AuthorisedBy: 2})
	bills["k"] = k

	// 106's coffee credited and refunded a week later.
	f.credit(ist(10, 16, 10, 0), two, 1)
	f.add(ist(10, 16, 10, 1), order.RefundIssued{Amount: inr(10500), AgainstPaymentID: paid, Reason: "cold"})

	orders := [][]shift.StampedEvent{z.events, a.events, b.events, c.events, d.events, e.events, f.events, g.events, h.events, i.events, j.events, k.events}
	ids := []int64{100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111}
	return orders, ids, bills
}

// weeks is the trading days trade is on, and a few either side.
var weeks = func() []string {
	var out []string
	for d := time.Date(2026, 9, 28, 0, 0, 0, 0, time.UTC); !d.After(time.Date(2026, 10, 18, 0, 0, 0, 0, time.UTC)); d = d.AddDate(0, 0, 1) {
		out = append(out, d.Format(dayFormat))
	}
	return out
}()

// sydney puts its clocks forward on Sunday 4 October 2026, in the weeks.
var sydney = mustZone("Australia/Sydney")

func dayInput(day string, loc *time.Location, orders [][]shift.StampedEvent, ids []int64) DayInput {
	return DayInput{Day: day, Loc: loc, DayStart: shift.DefaultDayStart, Currency: "INR", Taxes: gstCafe, Orders: orders, IDs: ids}
}

func weeksRange(from, to string, every Every, loc *time.Location) Range {
	return Range{From: from, To: to, Every: every, Loc: loc, DayStart: shift.DefaultDayStart}
}

// summed is every day of the weeks summed from orders on the clock of loc,
// each through JSON and back, as it would be stored.
func summed(t *testing.T, loc *time.Location, orders [][]shift.StampedEvent, ids []int64) []DaySums {
	t.Helper()
	var out []DaySums
	for _, day := range weeks {
		d, err := SumDay(dayInput(day, loc, orders, ids))
		if err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		var back DaySums
		if err := json.Unmarshal(b, &back); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(back, d) {
			t.Fatalf("%s does not come back from JSON as it went", day)
		}
		out = append(out, back)
	}
	return out
}

// lastEvents is each order at its last event, as a range reads them.
func lastEvents(orders [][]shift.StampedEvent, ids []int64) map[int64]int64 {
	out := map[int64]int64{}
	for i, o := range orders {
		out[ids[i]] = o[len(o)-1].Event.Seq
	}
	return out
}

// bothWays builds rg live from orders, and from the usable days plus the
// rest live, holds them equal in every figure, and says how many days it
// took.
func bothWays(t *testing.T, rg Range, orders [][]shift.StampedEvent, ids []int64, days []DaySums) (Result, int) {
	t.Helper()
	live, err := Build(Input{Range: rg, Currency: "INR", Taxes: gstCafe, Orders: orders, IDs: ids, Categories: menu})
	if err != nil {
		t.Fatal(err)
	}
	use := Usable(rg, days, lastEvents(orders, ids))
	held := HeldBy(use)
	var rest [][]shift.StampedEvent
	var restIDs []int64
	for i, o := range orders {
		if !held[ids[i]] {
			rest = append(rest, o)
			restIDs = append(restIDs, ids[i])
		}
	}
	fromDays, err := Build(Input{Range: rg, Currency: "INR", Taxes: gstCafe, Orders: rest, IDs: restIDs, Days: use, Categories: menu})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fromDays, live) {
		g, _ := json.Marshal(fromDays)
		w, _ := json.Marshal(live)
		t.Fatalf("%s to %s by %s in %s, from %d days:\n got %s\nwant %s", rg.From, rg.To, rg.Every, rg.Loc, len(use), g, w)
	}
	return live, len(use)
}

// Every range of the weeks, by day, week and month, is the same read from
// its days as read live (ADR-563, 7), in Kolkata and in Sydney, whose
// clocks go forward in them.
func TestARangeFromDaysIsTheRangeLive(t *testing.T) {
	orders, ids, _ := trade(t)
	for _, loc := range []*time.Location{kolkata, sydney} {
		days := summed(t, loc, orders, ids)
		ranges, taken := 0, 0
		for i, from := range weeks {
			for _, to := range weeks[i:] {
				for _, every := range Everys() {
					_, n := bothWays(t, weeksRange(from, to, every, loc), orders, ids, days)
					ranges++
					taken += n
				}
			}
		}
		whole, n := bothWays(t, weeksRange(weeks[0], weeks[len(weeks)-1], Month, loc), orders, ids, days)
		if n != len(weeks) {
			t.Errorf("%s: the weeks took %d days of %d", loc, n, len(weeks))
		}
		checkTrade(t, whole)
		t.Logf("%s: %d ranges, %d days taken", loc, ranges, taken)
	}
}

// checkTrade holds a range over all of trade to what it was made of.
func checkTrade(t *testing.T, whole Result) {
	t.Helper()
	if whole.Totals.Sales.Bills != 11 || whole.Totals.CreditNotes.Count != 1 || whole.Totals.Removed[0].Count != 1 ||
		whole.Totals.Voids.Count != 1 || whole.Totals.Comps.Count != 1 || whole.Totals.Reprints != 1 || whole.Totals.Tips.Minor != 1500 {
		t.Errorf("the weeks are not the trade they were made of: %+v", whole.Totals)
	}
	for _, g := range whole.Totals.ByItem {
		if g.Key == "1" && g.Name != "Coffee" {
			t.Errorf("the coffee is reported as %q, want the name on its first order", g.Name)
		}
	}
	if len(whole.Series) != 2 || whole.Series[1].Start != "2026-10-01" {
		t.Errorf("the weeks by month are %+v, want September's end and October", whole.Series)
	}
}

// A day holds only the orders wholly on it: one across the day start is
// on neither of its days, and one across midnight is its trading day's.
func TestADayHoldsOnlyOrdersWhollyOnIt(t *testing.T) {
	orders, ids, _ := trade(t)
	held := func(day string) []int64 {
		d, err := SumDay(dayInput(day, kolkata, orders, ids))
		if err != nil {
			t.Fatal(err)
		}
		var out []int64
		for _, h := range d.Orders {
			out = append(out, h.ID)
		}
		return out
	}
	for day, want := range map[string][]int64{
		"2026-10-05": {101, 102}, "2026-10-06": {103, 104}, "2026-10-07": nil, "2026-10-08": nil,
		"2026-10-09": nil, "2026-10-11": nil, "2026-10-12": nil, "2026-10-14": {110}, "2026-10-15": {111},
	} {
		if got := held(day); !reflect.DeepEqual(got, want) {
			t.Errorf("%s holds %v, want %v", day, got, want)
		}
	}
	d, err := SumDay(dayInput("2026-10-05", kolkata, orders, ids))
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Hours) != 2 || d.Hours[9].Bills != 1 || d.Hours[13].Bills != 1 {
		t.Errorf("Monday's hours are %+v, want one bill at 09 and one at 13", d.Hours)
	}
}

// An order written to after its day was summed spoils the day: the day is
// not taken, its orders are read live, and the range is what it is now.
func TestADayWrittenToSinceIsReadLive(t *testing.T) {
	orders, ids, bills := trade(t)
	days := summed(t, kolkata, orders, ids) // 111's reprint is in
	k := bills["k"]
	k.add(ist(10, 17, 11, 0), order.InvoiceReprinted{InvoiceNo: "INV/26-27/000019", Reason: "for the accounts", AuthorisedBy: 2})
	orders[11] = k.events
	rg := Range{From: "2026-10-15", To: "2026-10-17", Every: Day, Loc: kolkata, DayStart: shift.DefaultDayStart}
	if use := Usable(rg, days, lastEvents(orders, ids)); len(use) != 2 || use[0].Day == "2026-10-15" {
		t.Fatalf("usable %v: the 15th was written to and must be read live", dayNames(use))
	}
	if r, _ := bothWays(t, rg, orders, ids, days); r.Totals.Reprints != 2 {
		t.Errorf("reprints %d, want both", r.Totals.Reprints)
	}
}

// An order the range no longer reads (written again with the clock set
// back, so last written before the range) spoils its day too: the range
// counts what it reads, and nothing from a day that holds what it does not.
func TestADayHoldingAnOrderTheRangeDoesNotReadIsNotTaken(t *testing.T) {
	orders, ids, _ := trade(t)
	days := summed(t, kolkata, orders, ids)
	reading := lastEvents(orders, ids)
	delete(reading, 102)
	rg := Range{From: "2026-10-05", To: "2026-10-06", Every: Day, Loc: kolkata, DayStart: shift.DefaultDayStart}
	use := Usable(rg, days, reading)
	if names := dayNames(use); !reflect.DeepEqual(names, []string{"2026-10-06"}) {
		t.Fatalf("usable %v, want the 6th alone", names)
	}
	without := [][]shift.StampedEvent{}
	var withoutIDs []int64
	for i, o := range orders {
		if ids[i] != 102 {
			without = append(without, o)
			withoutIDs = append(withoutIDs, ids[i])
		}
	}
	bothWays(t, rg, without, withoutIDs, days)
}

func TestUsableTakesADayOnce(t *testing.T) {
	orders, ids, _ := trade(t)
	days := summed(t, kolkata, orders, ids)
	twice := append(append([]DaySums{}, days...), days[1])
	rg := weeksRange(weeks[0], weeks[len(weeks)-1], Week, kolkata)
	if got, want := len(Usable(rg, twice, lastEvents(orders, ids))), len(days); got != want {
		t.Errorf("%d days usable from %d and one twice, want %d", got, len(twice), want)
	}
	cut := rg
	cut.Until = ist(10, 10, 12, 0)
	if use := Usable(cut, days, lastEvents(orders, ids)); len(use) != 0 {
		t.Errorf("a range cut at a moment took %d days", len(use))
	}
	week := Range{From: "2026-10-05", To: "2026-10-06", Every: Week, Loc: kolkata, DayStart: shift.DefaultDayStart}
	if names := dayNames(Usable(week, days, lastEvents(orders, ids))); !reflect.DeepEqual(names, []string{"2026-10-05", "2026-10-06"}) {
		t.Errorf("a range of two days took %v", names)
	}
}

func TestBuildRefusesDaysItCannotTake(t *testing.T) {
	orders, ids, _ := trade(t)
	days := summed(t, kolkata, orders, ids)
	monday := days[7]
	rg := Range{From: "2026-10-05", To: "2026-10-06", Every: Day, Loc: kolkata, DayStart: shift.DefaultDayStart}
	cut := rg
	cut.Until = ist(10, 6, 12, 0)
	for name, in := range map[string]Input{
		"a day outside":           {Range: rg, Days: []DaySums{days[5]}},
		"a day twice":             {Range: rg, Days: []DaySums{monday, monday}},
		"an order held and given": {Range: rg, Days: []DaySums{monday}, Orders: orders[1:2], IDs: ids[1:2]},
		"live orders with no IDs": {Range: rg, Days: []DaySums{monday}, Orders: orders[3:4]},
		"a range cut at a moment": {Range: cut, Days: []DaySums{monday}},
	} {
		in.Currency, in.Taxes, in.Categories = "INR", gstCafe, menu
		if _, err := Build(in); !errors.Is(err, ErrBadDays) || errors.Is(err, ErrBadRange) {
			t.Errorf("%s: %v, want ErrBadDays and not a bad range", name, err)
		}
	}
	if _, err := SumDay(DayInput{Day: "2026-10-05", Loc: kolkata, Currency: "INR", Orders: orders[:1]}); err == nil {
		t.Error("a day was summed from orders with no IDs")
	}
	if _, err := SumDay(DayInput{Day: "5 October", Loc: kolkata, Currency: "INR"}); !errors.Is(err, ErrBadRange) {
		t.Errorf("a day that is not one: %v", err)
	}
	if _, err := SumDay(DayInput{Day: "2026-10-05", Loc: kolkata, Currency: "inr"}); err == nil {
		t.Error("a day was summed in a currency that is not one")
	}
	if _, err := salesOnly(monday.Hours[9], "inr"); err == nil {
		t.Error("an hour was made in a currency that is not one")
	}
}

func dayNames(days []DaySums) []string {
	out := []string{}
	for _, d := range days {
		out = append(out, d.Day)
	}
	return out
}

// A day that cannot stand is not taken, and its orders are read live: one
// of another sums version, one dated as no day is, one whose hours do not
// hold its bills, one listing an order twice, and one holding an order a
// day taken before it holds.
func TestUsableLeavesADayThatCannotStand(t *testing.T) {
	orders, ids, _ := trade(t)
	days := summed(t, kolkata, orders, ids)
	monday := days[7] // 5 October: 101 and 102
	rg := weeksRange("2026-10-04", "2026-10-06", Day, kolkata)
	reading := lastEvents(orders, ids)
	older := monday
	older.Version = zreport.SumsVersion - 1
	misdated := monday
	misdated.Day = "2026-10-05x"
	short := monday
	short.Hours = map[int]zreport.SaleSums{9: monday.Hours[9]}
	twice := monday
	twice.Orders = append(append([]Held{}, monday.Orders...), monday.Orders[0])
	sunday := monday
	sunday.Day = "2026-10-04"
	for name, bad := range map[string][]DaySums{
		"another version": {older}, "a date no day has": {misdated}, "hours short of its bills": {short},
		"an order twice": {twice}, "an order a day before holds": {sunday, monday},
	} {
		use := Usable(rg, bad, reading)
		if len(use) != len(bad)-1 {
			t.Errorf("%s: took %v", name, dayNames(use))
		}
	}
	for name, in := range map[string]Input{
		"a date no day has":     {Range: rg, Days: []DaySums{misdated}},
		"one order in two days": {Range: rg, Days: []DaySums{sunday, monday}},
	} {
		in.Currency, in.Taxes, in.Categories = "INR", gstCafe, menu
		if _, err := Build(in); !errors.Is(err, ErrBadDays) {
			t.Errorf("%s: %v, want ErrBadDays", name, err)
		}
	}
}

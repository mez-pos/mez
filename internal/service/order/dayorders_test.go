package order

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/order"
)

// movedClock is a clock the test sets.
type movedClock struct{ at time.Time }

func (c *movedClock) Now() time.Time { return c.at }

func TestDayStatusOf(t *testing.T) {
	line := func(s order.LineStatus) order.Line { return order.Line{Status: s} }
	tests := []struct {
		name string
		st   order.State
		want DayStatus
	}{
		{"open", order.State{Status: order.StatusOpen}, DayOpen},
		{"held", order.State{Status: order.StatusHeld}, DayOpen},
		{"reopened by a voided payment", order.State{Status: order.StatusReopened}, DayOpen},
		{"closed and kept", order.State{Status: order.StatusClosed, Lines: []order.Line{line(order.LineStatusActive)}}, DayPaid},
		{"closed, one line voided", order.State{Status: order.StatusClosed, Lines: []order.Line{line(order.LineStatusVoided), line(order.LineStatusActive)}}, DayPaid},
		{"closed, given away", order.State{Status: order.StatusClosed, Lines: []order.Line{line(order.LineStatusComped)}}, DayPaid},
		{"closed, every line voided", order.State{Status: order.StatusClosed, Lines: []order.Line{line(order.LineStatusVoided)}}, DayVoided},
		{"closed with nothing on it", order.State{Status: order.StatusClosed}, DayVoided},
		{
			"closed, part credited",
			order.State{Status: order.StatusClosed, Lines: []order.Line{line(order.LineStatusActive)}, Totals: order.Totals{Credited: inr(100)}},
			DayRefunded,
		},
		// ADR-383: a ticket paid in full that stays at its table for the
		// party's next round (ADR-372) reads as paid, not open.
		{
			"paid in full, still at its table",
			order.State{Status: order.StatusSettling, Channel: order.ChannelCounter, TableID: 4, Invoiced: true, Lines: []order.Line{line(order.LineStatusActive)}},
			DayPaid,
		},
		{
			"a guest's round paid from the phone, still at its table",
			order.State{Status: order.StatusSettling, Channel: order.ChannelQRTable, TableID: 4, Invoiced: true, Lines: []order.Line{line(order.LineStatusActive)}},
			DayPaid,
		},
		{
			"part paid at its table",
			order.State{Status: order.StatusSettling, Channel: order.ChannelCounter, TableID: 4, Lines: []order.Line{line(order.LineStatusActive)}, Totals: order.Totals{BalanceDue: inr(100)}},
			DayOpen,
		},
		{
			"an order to collect, paid and not yet handed over (ADR-253)",
			order.State{Status: order.StatusSettling, Channel: order.ChannelWeb, Invoiced: true, Lines: []order.Line{line(order.LineStatusActive)}},
			DayOpen,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DayStatusOf(tt.st); got != tt.want {
				t.Errorf("DayStatusOf = %s, want %s", got, tt.want)
			}
		})
	}
}

// TestDayOrders: the day's list is everything opened or closed since the
// trading day began and whatever is still open from before, newest first,
// with what it all collected.
func TestDayOrders(t *testing.T) {
	_, d, rec := newService(t)
	ctx := context.Background()
	// 18 September, 10:00 in Kolkata; the day began at 04:00.
	clock := &movedClock{at: now.Add(-24 * time.Hour)}
	s, err := New(Options{DB: d, Clock: clock, Publisher: rec})
	if err != nil {
		t.Fatal(err)
	}

	// Yesterday: a bill paid and closed, and a ticket left open.
	splitBill(t, s)
	leftOpen := open(t, s).OrderID

	// Last night, 01:30: still yesterday's trading day.
	clock.at = now.Add(-9 * time.Hour)
	splitBill(t, s)

	clock.at = now
	paid, _ := splitBill(t, s)
	clock.at = now.Add(time.Minute)
	credited, closed := splitBill(t, s)
	must(t)(s.Credit(ctx, cashier(""), credited, IssueCredit{
		Credit: order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 1}}}, Reason: "cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: closed.Tenders[0].ID, Amount: inr(12600)}},
	}))
	clock.at = now.Add(2 * time.Minute)
	openNow := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), openNow, coffee(1)))

	day, err := s.DayOrders(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if day.Day != "2026-09-18" {
		t.Errorf("day = %s", day.Day)
	}
	want := []struct {
		id     int64
		status DayStatus
	}{{openNow, DayOpen}, {credited, DayRefunded}, {paid, DayPaid}, {leftOpen, DayOpen}}
	if len(day.Orders) != len(want) {
		t.Fatalf("orders = %d, want %d", len(day.Orders), len(want))
	}
	for i, w := range want {
		got := day.Orders[i]
		if got.OrderID != w.id || DayStatusOf(got.State) != w.status {
			t.Errorf("order %d = %d %s, want %d %s", i, got.OrderID, DayStatusOf(got.State), w.id, w.status)
		}
	}
	// Two bills of 37,800, less the 12,600 given back.
	if day.Collected != inr(37800+37800-12600) {
		t.Errorf("collected = %d", day.Collected.Minor)
	}

	// Past 04:00 the next morning it is a new day: only what is still open.
	clock.at = now.Add(20 * time.Hour)
	next, err := s.DayOrders(ctx, 1)
	if err != nil || next.Day != "2026-09-19" || len(next.Orders) != 2 || !next.Collected.IsZero() {
		t.Errorf("the next day = %s, %d orders, %d collected, %v", next.Day, len(next.Orders), next.Collected.Minor, err)
	}

	if other, err := s.DayOrders(ctx, 2); err == nil && len(other.Orders) != 0 {
		t.Errorf("another venue's orders: %+v", other.Orders)
	}
}

// TestADaysCollectedIsTheDaysMoney (RT-1, Phase 20 Task 62, ADR-713): the
// day's "collected" counts each payment, void and refund on the day it was
// made, whichever order it was on, tips apart. In 41d's lab a tab paid ₹1,000
// on 16 Nov and still settling on 18 Nov was counted again on the 18th.
func TestADaysCollectedIsTheDaysMoney(t *testing.T) {
	s, d, rec := newService(t)
	ctx := context.Background()
	clock := &movedClock{at: now} // 18 September, 10:00 in Kolkata
	s, err := New(Options{DB: d, Clock: clock, Publisher: rec})
	if err != nil {
		t.Fatal(err)
	}
	addVenue(t, d, "ven_CAFE0002", map[string]string{SettingTaxStateCode: "29", SettingTaxPricing: "exclusive"})
	m := cashier("")
	pay := func(id int64, method order.PaymentMethod, minor, tip int64) Result {
		t.Helper()
		return must(t)(s.TenderPayment(ctx, m, id, TenderPayment{Method: method, Amount: inr(minor), Tip: inr(tip)}))
	}
	collected := func(venueID int64, day string) int64 {
		t.Helper()
		got, err := s.DayOrders(ctx, venueID)
		if err != nil || got.Day != day {
			t.Fatalf("venue %d's day = %s, %v; want %s", venueID, got.Day, err, day)
		}
		return got.Collected.Minor
	}

	// The 18th. A tab paid in part and carried over the night (three dosas,
	// ₹378.00); a bill paid in three and closed; one paid in cash with a
	// tip, which is the staff's and not the day's.
	tab := open(t, s).OrderID
	must(t)(s.AddLine(ctx, m, tab, dosa(3)))
	pay(tab, order.PaymentCard, 10000, 0)
	split, closed := splitBill(t, s)
	tipped := open(t, s).OrderID
	must(t)(s.AddLine(ctx, m, tipped, dosa(3)))
	tippedPaid := pay(tipped, order.PaymentCash, 37800, 2000)
	if got := collected(1, "2026-09-18"); got != 10000+37800+37800 {
		t.Errorf("the 18th collected %d", got)
	}

	// The 19th. The tab's rest paid: the day took ₹278.00 of it, not its
	// ₹378.00. The split bill, closed the day before and not on the day's
	// list, has a dosa given back: the day gave ₹126.00 back. A new tab is
	// paid ₹50.00 and carried open again.
	clock.at = now.Add(24 * time.Hour)
	if got := collected(1, "2026-09-19"); got != 0 {
		t.Errorf("the 19th before a sale collected %d: the tab's ₹100.00 was the 18th's", got)
	}
	tabPaid := pay(tab, order.PaymentCash, 27800, 0)
	splitCredited := must(t)(s.Credit(ctx, m, split, IssueCredit{
		Credit: order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 1}}}, Reason: "cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: closed.Tenders[0].ID, Amount: inr(12600)}},
	}))
	carried := open(t, s).OrderID
	must(t)(s.AddLine(ctx, m, carried, dosa(1)))
	card := pay(carried, order.PaymentCard, 5000, 0).State.Tenders[0].ID
	day, err := s.DayOrders(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range day.Orders {
		if o.OrderID == split {
			t.Errorf("the bill closed on the 18th is on the 19th's list")
		}
	}
	if got := day.Collected.Minor; got != 27800-12600+5000 {
		t.Errorf("the 19th collected %d", got)
	}

	// The 20th. The carried tab's card payment of the 19th is voided and
	// the bill paid in cash: the day gave the ₹50.00 back and took ₹126.00.
	// The other venue's sale is its own.
	clock.at = now.Add(48 * time.Hour)
	must(t)(s.VoidPayment(ctx, m, carried, VoidPayment{PaymentID: card, Reason: "wrong card", AuthorisedBy: 7}))
	carriedPaid := pay(carried, order.PaymentCash, 12600, 0)
	theirs := must(t)(s.Open(ctx, Meta{VenueID: 2, ActorID: 7, DeviceID: 3}, OpenOrder{Channel: order.ChannelCounter, TableID: 11, Covers: 2})).OrderID
	must(t)(s.AddLine(ctx, Meta{VenueID: 2, ActorID: 7, DeviceID: 3}, theirs, coffee(1)))
	must(t)(s.TenderPayment(ctx, Meta{VenueID: 2, ActorID: 7, DeviceID: 3}, theirs, TenderPayment{Method: order.PaymentCash, Amount: inr(4200), Tip: inr(0)}))
	if got := collected(1, "2026-09-20"); got != -5000+12600 {
		t.Errorf("the 20th collected %d", got)
	}
	if got := collected(2, "2026-09-20"); got != 4200 {
		t.Errorf("the other venue's 20th collected %d", got)
	}

	// The three days add up to what the four orders took in their lives.
	var lives int64
	for _, r := range []Result{tabPaid, splitCredited, tippedPaid, carriedPaid} {
		lives += r.State.Totals.NetPaid.Minor
	}
	if days := int64(10000+37800+37800) + (27800 - 12600 + 5000) + (-5000 + 12600); lives != days {
		t.Errorf("the orders took %d in their lives, the days %d", lives, days)
	}
}

// TestDayOrdersFollowsTheDayStart: a venue whose day starts at 11:00 still
// lists the night before at 10:00, and a setting that is no time is refused.
func TestDayOrdersFollowsTheDayStart(t *testing.T) {
	_, d, rec := newService(t)
	ctx := context.Background()
	clock := &movedClock{at: now.Add(-9 * time.Hour)} // 01:00 in Kolkata
	s, err := New(Options{DB: d, Clock: clock, Publisher: rec})
	if err != nil {
		t.Fatal(err)
	}
	lastNight, _ := splitBill(t, s)
	clock.at = now // 10:00

	set := func(value string) {
		t.Helper()
		err := d.WriteTx(ctx, func(q *gen.Queries) error {
			return q.SetSetting(ctx, gen.SetSettingParams{VenueID: 1, Key: SettingDayStart, Value: value, UpdatedAt: now})
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if day, err := s.DayOrders(ctx, 1); err != nil || len(day.Orders) != 0 {
		t.Fatalf("with the default start: %d orders, %v", len(day.Orders), err)
	}
	set("11:00")
	day, err := s.DayOrders(ctx, 1)
	if err != nil || day.Day != "2026-09-17" || len(day.Orders) != 1 || day.Orders[0].OrderID != lastNight {
		t.Errorf("with an 11:00 start: %s, %d orders, %v", day.Day, len(day.Orders), err)
	}
	set("teatime")
	if _, err := s.DayOrders(ctx, 1); !errors.Is(err, ErrVenueConfig) {
		t.Errorf("a day start that is no time: %v", err)
	}
}

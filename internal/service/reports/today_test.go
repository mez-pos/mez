package reports

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
)

// Two Thursdays a week apart: the first sells at noon, 1:30 PM and 7 PM;
// the second at 11 AM and 1:45 PM, and again at 2:30 PM, after the moment
// it is read at, 2 PM.
func (f fixture) twoThursdays(t *testing.T) {
	f.sell(t, ist(1, 12, 0), f.asha, order.ChannelCounter, "Dosa", 12000)
	f.sell(t, ist(1, 13, 30), f.priya, order.ChannelCounter, "Coffee", 5000)
	f.sell(t, ist(1, 19, 0), f.asha, order.ChannelCounter, "Tea", 3000)
	f.sell(t, ist(8, 11, 0), f.asha, order.ChannelCounter, "Dosa", 12000)
	f.sell(t, ist(8, 13, 45), f.priya, order.ChannelCounter, "Dosa", 12000)
	f.sell(t, ist(8, 14, 30), f.priya, order.ChannelCounter, "Coffee", 5000)
}

func TestTodaySoFarAgainstLastWeekAtThisTime(t *testing.T) {
	f := newFixture(t)
	f.twoThursdays(t)
	got, err := f.s.Today(context.Background(), 1, ist(8, 14, 0))
	if err != nil {
		t.Fatal(err)
	}
	if got.Day != "2026-10-08" || !got.At.Equal(ist(8, 14, 0)) || got.Currency != "INR" {
		t.Errorf("today is %s at %s in %s", got.Day, got.At, got.Currency)
	}
	// The 2:30 PM bill is after the moment read: not yet.
	if s := got.Sales; s.Bills != 2 || s.Total != inr(24000) {
		t.Errorf("today: %d bills, %s; want 2, 240.00", s.Bills, s.Total)
	}
	if len(got.ByItem) != 1 || got.ByItem[0].Name != "Dosa" || got.ByItem[0].Qty != 2 {
		t.Errorf("by item %+v, want two Dosas", got.ByItem)
	}
	if len(got.Payments) != 1 || got.Payments[0].Method != order.PaymentCash || got.Payments[0].Net != inr(24000) {
		t.Errorf("payments %+v, want 240.00 cash", got.Payments)
	}
	if len(got.Hours) != 2 {
		t.Errorf("today's hours %+v, want 11 and 1 PM", got.Hours)
	}

	b := got.Before
	if b.Day != "2026-10-01" || !b.At.Equal(ist(1, 14, 0)) || !b.Traded {
		t.Errorf("last week is %s at %s, traded %v; want Thursday the 1st at 2 PM, traded", b.Day, b.At, b.Traded)
	}
	// Up to 2 PM: noon and 1:30, not the evening's tea.
	if s := b.Sales; s.Bills != 2 || s.Total != inr(17000) {
		t.Errorf("last week to the time: %d bills, %s; want 2, 170.00", s.Bills, s.Total)
	}
	// The whole day's hours, the evening's too.
	if len(b.Hours) != 3 || b.Hours[2].Hour != 19 {
		t.Errorf("last week's hours %+v, want noon, 1 PM and 7 PM", b.Hours)
	}
}

// A Monday with no Monday before it: the venue's first trading day is the
// Thursday after. Nothing to compare with, said as such, and still a list
// where a list is due.
func TestNoSuchDayYet(t *testing.T) {
	f := newFixture(t)
	f.twoThursdays(t)
	got, err := f.s.Today(context.Background(), 1, ist(5, 10, 0))
	if err != nil {
		t.Fatal(err)
	}
	if got.Day != "2026-10-05" || got.Before.Day != "2026-09-28" || got.Before.Traded {
		t.Errorf("today %s, last week %s, traded %v; want the 5th, the 28th, not traded", got.Day, got.Before.Day, got.Before.Traded)
	}
	if got.Sales.Bills != 0 || got.Sales.Total.Currency != "INR" || got.Before.Sales.Total.Currency != "INR" {
		t.Errorf("an empty day's sales %+v and %+v, want none, in rupees", got.Sales, got.Before.Sales)
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"payments":[]`, `"by_item":[]`, `"hours":[]`} {
		if !strings.Contains(string(raw), field) {
			t.Errorf("%s not in %s", field, raw)
		}
	}
}

// The first trading day itself counts as traded: last week's day is the
// venue's first, and comparing with it is fair.
func TestTheFirstDayIsADay(t *testing.T) {
	f := newFixture(t)
	f.twoThursdays(t)
	got, err := f.s.Today(context.Background(), 1, ist(8, 9, 30))
	if err != nil {
		t.Fatal(err)
	}
	if !got.Before.Traded || got.Before.Sales.Bills != 0 {
		t.Errorf("before the first sale on the first day: traded %v, %d bills; want traded, none", got.Before.Traded, got.Before.Sales.Bills)
	}
}

// At 1:30 AM on Friday the trading day is still Thursday's, and last
// week's is cut at 1:30 AM on the Friday after it: both Thursdays whole,
// the 2:30 PM bill and the evening's tea included.
func TestAfterMidnightIsStillTheNightBefore(t *testing.T) {
	f := newFixture(t)
	f.twoThursdays(t)
	got, err := f.s.Today(context.Background(), 1, ist(9, 1, 30))
	if err != nil {
		t.Fatal(err)
	}
	if got.Day != "2026-10-08" || got.Before.Day != "2026-10-01" || !got.Before.At.Equal(ist(2, 1, 30)) {
		t.Errorf("today %s, last week %s at %s; want the 8th, the 1st at 1:30 AM on the 2nd", got.Day, got.Before.Day, got.Before.At)
	}
	if got.Sales.Bills != 3 || got.Before.Sales.Bills != 3 || got.Before.Sales.Total != inr(20000) {
		t.Errorf("%d bills today, %d last week (%s); want 3 and 3, 200.00", got.Sales.Bills, got.Before.Sales.Bills, got.Before.Sales.Total)
	}
}

// Today carries the shift (EB-6, ADR-612): the fixture's one shift, Priya's,
// open since nine on the 1st, and no close yet, said as null, not left out.
func TestTodaySaysTheShift(t *testing.T) {
	f := newFixture(t)
	got, err := f.s.Today(context.Background(), 1, ist(8, 14, 0))
	if err != nil {
		t.Fatal(err)
	}
	o := got.Shift.Open
	if o == nil || o.OpenedByName != "Priya" || o.TradingDay != "2026-10-01" || !o.OpenedAt.Equal(ist(1, 9, 0)) || o.Counted {
		t.Errorf("open = %+v, want Priya's of the 1st, since 9 AM", o)
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"shift":{"open":{`, `"last":null`} {
		if !strings.Contains(string(raw), field) {
			t.Errorf("%s not in %s", field, raw)
		}
	}
}

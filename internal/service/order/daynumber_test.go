package order

import (
	"context"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/order"
)

// TestOrdersAreNumberedByTheTradingDay: every order opens with the day's
// next number, counted on the venue's trading day (ADR-431, ADR-385): an
// order at 1 AM carries on the night before's count, and the first after
// the day starts is #1 again. The event the open answers with carries the
// number, and an open retried under its key is answered with the same one.
func TestOrdersAreNumberedByTheTradingDay(t *testing.T) {
	_, d, rec := newService(t)
	ctx := context.Background()
	clock := &movedClock{}
	s, err := New(Options{DB: d, Clock: clock, Publisher: rec})
	if err != nil {
		t.Fatal(err)
	}
	kolkata, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	takeaway := OpenOrder{Channel: order.ChannelCounter, Service: order.ServiceTakeaway}

	steps := []struct {
		name string
		at   time.Time
		key  string
		want int64
		day  string
	}{
		{"the first of the evening", time.Date(2026, 9, 18, 21, 0, 0, 0, kolkata), "k1", 1, "2026-09-18"},
		{"a minute to midnight", time.Date(2026, 9, 18, 23, 59, 0, 0, kolkata), "k2", 2, "2026-09-18"},
		{"1 AM, still the night before", time.Date(2026, 9, 19, 1, 0, 0, 0, kolkata), "k3", 3, "2026-09-18"},
		{"the day starts at 4 AM, and the count again", time.Date(2026, 9, 19, 4, 0, 0, 0, kolkata), "k4", 1, "2026-09-19"},
		{"the next", time.Date(2026, 9, 19, 9, 30, 0, 0, kolkata), "k5", 2, "2026-09-19"},
	}
	for _, st := range steps {
		clock.at = st.at
		res, err := s.Open(ctx, cashier(st.key), takeaway)
		if err != nil {
			t.Fatalf("%s: %v", st.name, err)
		}
		if res.State.Number != st.want || res.State.TradingDay != st.day {
			t.Errorf("%s: #%d on %q, want #%d on %q", st.name, res.State.Number, res.State.TradingDay, st.want, st.day)
		}
		opened, ok := res.Events[0].Payload.(order.OrderOpened)
		if !ok || opened.Number != st.want || opened.TradingDay != st.day {
			t.Errorf("%s: the event answered with is %+v", st.name, res.Events[0].Payload)
		}
	}

	t.Run("a retried open keeps its number", func(t *testing.T) {
		clock.at = time.Date(2026, 9, 19, 10, 0, 0, 0, kolkata)
		res, err := s.Open(ctx, cashier("k5"), takeaway)
		if err != nil {
			t.Fatal(err)
		}
		if res.State.Number != 2 || res.State.TradingDay != "2026-09-19" {
			t.Errorf("the retry is #%d on %q, want #2 on 2026-09-19", res.State.Number, res.State.TradingDay)
		}
	})
}

// TestTheNumberFollowsTheVenuesDayStart: a venue whose day starts at 11:00
// still counts 10 AM on the day before.
func TestTheNumberFollowsTheVenuesDayStart(t *testing.T) {
	_, d, rec := newService(t)
	ctx := context.Background()
	err := d.WriteTx(ctx, func(q *gen.Queries) error {
		return q.SetSetting(ctx, gen.SetSettingParams{VenueID: 1, Key: SettingDayStart, Value: "11:00", UpdatedAt: now})
	})
	if err != nil {
		t.Fatal(err)
	}
	kolkata, _ := time.LoadLocation("Asia/Kolkata")
	clock := &movedClock{at: time.Date(2026, 9, 19, 10, 0, 0, 0, kolkata)}
	s, err := New(Options{DB: d, Clock: clock, Publisher: rec})
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.Open(ctx, cashier("late"), OpenOrder{Channel: order.ChannelCounter, Service: order.ServiceTakeaway})
	if err != nil {
		t.Fatal(err)
	}
	if res.State.Number != 1 || res.State.TradingDay != "2026-09-18" {
		t.Errorf("#%d on %q, want #1 on 2026-09-18", res.State.Number, res.State.TradingDay)
	}
}

// TestABrokenDayStartStillSells: a day start that is not a time of day (one
// typed into the database by hand; a save refuses it) does not stop a sale.
// The order is numbered on the default 04:00 day, and the venue keeps
// selling.
func TestABrokenDayStartStillSells(t *testing.T) {
	_, d, rec := newService(t)
	ctx := context.Background()
	err := d.WriteTx(ctx, func(q *gen.Queries) error {
		return q.SetSetting(ctx, gen.SetSettingParams{VenueID: 1, Key: SettingDayStart, Value: "noon", UpdatedAt: now})
	})
	if err != nil {
		t.Fatal(err)
	}
	kolkata, _ := time.LoadLocation("Asia/Kolkata")
	clock := &movedClock{at: time.Date(2026, 9, 19, 1, 0, 0, 0, kolkata)}
	s, err := New(Options{DB: d, Clock: clock, Publisher: rec})
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.Open(ctx, cashier("broken"), OpenOrder{Channel: order.ChannelCounter, Service: order.ServiceTakeaway})
	if err != nil {
		t.Fatalf("a broken day start refused the sale: %v", err)
	}
	if res.State.Number != 1 || res.State.TradingDay != "2026-09-18" {
		t.Errorf("#%d on %q, want #1 on 04:00's day, 2026-09-18", res.State.Number, res.State.TradingDay)
	}
}

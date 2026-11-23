package order

import (
	"context"
	"database/sql"
	"testing"

	"github.com/mez-pos/mez/internal/db/gen"
)

// TestABoardSaysWhetherOrdersCome: a station's board and the expo's say
// the venue is taking orders while a shift is open, its opening count or
// not; not once its drawer is counted (the day is being closed); not once
// it is closed; and again once another opens (EK-8, ADR-594). Another
// venue's shift is its own. What an empty board says why it is empty by.
func TestABoardSaysWhetherOrdersCome(t *testing.T) {
	s, d, _ := newService(t)
	ctx := context.Background()
	addVenue(t, d, "ven_CAFE0002", map[string]string{SettingTaxStateCode: "29"})
	write := func(f func(q *gen.Queries) error) {
		t.Helper()
		if err := d.WriteTx(ctx, f); err != nil {
			t.Fatal(err)
		}
	}
	write(func(q *gen.Queries) error {
		_, err := q.CreateStation(ctx, gen.CreateStationParams{VenueID: 1, Code: "pass", Name: "Pass", WarnMinutes: 5, LateMinutes: 12, Kind: "expo", CreatedAt: now, UpdatedAt: now})
		return err
	})
	shiftOf := func(venueID int64) int64 {
		t.Helper()
		id, err := d.Queries().OpenShiftIDForVenue(ctx, venueID)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	count := func(shiftID int64, kind string) func(q *gen.Queries) error {
		return func(q *gen.Queries) error {
			return q.CreateDrawerCount(ctx, gen.CreateDrawerCountParams{ShiftID: shiftID, Kind: kind, Denominations: "[]", CountedBy: 1, CountedAt: now})
		}
	}
	first, other := shiftOf(1), shiftOf(2)

	steps := []struct {
		name  string
		do    func(q *gen.Queries) error
		venue ShiftState // venue 1's, on both its boards
		other ShiftState // venue 2's, on a station's board
	}{
		{name: "a shift open at each", venue: ShiftOpen, other: ShiftOpen},
		{name: "the other venue's drawer counted", do: count(other, "closing"), venue: ShiftOpen, other: ShiftCounted},
		{name: "an opening count", do: count(first, "opening"), venue: ShiftOpen, other: ShiftCounted},
		{name: "its closing count", do: count(first, "closing"), venue: ShiftCounted, other: ShiftCounted},
		{name: "the shift closed", do: func(q *gen.Queries) error {
			_, err := q.CloseShift(ctx, gen.CloseShiftParams{ID: first, ClosedBy: 1, ClosedAt: sql.NullTime{Time: now, Valid: true}})
			return err
		}, venue: ShiftNone, other: ShiftCounted},
		{name: "another opened", do: func(q *gen.Queries) error {
			_, err := q.CreateShift(ctx, gen.CreateShiftParams{PublicID: "shf_AGAIN001", VenueID: 1, TradingDay: "2026-09-18", OpenedBy: 1, OpenedAt: now})
			return err
		}, venue: ShiftOpen, other: ShiftCounted},
	}
	for _, step := range steps {
		if step.do != nil {
			write(step.do)
		}
		board, err := s.Board(ctx, 1, "kitchen")
		if err != nil {
			t.Fatal(err)
		}
		expo, err := s.Expo(ctx, 1, "pass")
		if err != nil {
			t.Fatal(err)
		}
		theirs, err := s.Board(ctx, 2, "kitchen")
		if err != nil {
			t.Fatal(err)
		}
		if board.Shift != step.venue || expo.Shift != step.venue || theirs.Shift != step.other {
			t.Errorf("%s: the station's board says %q, the expo's %q and the other venue's %q; want %q and %q",
				step.name, board.Shift, expo.Shift, theirs.Shift, step.venue, step.other)
		}
	}
}

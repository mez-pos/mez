package db

import (
	"context"
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/db/gen"
)

// TestAReadSeesOneMoment (EC-18, ADR-700): a write committed between two
// reads of one ReadTx is not seen by the second, and is seen by the next
// read once the first has finished.
func TestAReadSeesOneMoment(t *testing.T) {
	d := migratedDB(t)
	ctx := context.Background()
	var venue int64
	if err := d.WriteTx(ctx, func(q *gen.Queries) error {
		v, err := q.CreateVenue(ctx, newVenueParams())
		venue = v.ID
		return err
	}); err != nil {
		t.Fatal(err)
	}
	settings := func(q *gen.Queries) int {
		t.Helper()
		rows, err := q.SettingsForVenue(ctx, venue)
		if err != nil {
			t.Fatal(err)
		}
		return len(rows)
	}

	err := d.ReadTx(ctx, func(q *gen.Queries) error {
		before := settings(q)
		if err := d.WriteTx(ctx, func(w *gen.Queries) error {
			return w.SetSetting(ctx, gen.SetSettingParams{VenueID: venue, Key: "tax.pricing", Value: "inclusive", UpdatedAt: at})
		}); err != nil {
			t.Fatalf("writing while the read is open: %v", err)
		}
		if after := settings(q); after != before {
			t.Errorf("the read saw %d settings, then %d: a write between its reads came through", before, after)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n := settings(d.Queries()); n != 1 {
		t.Errorf("read afterwards: %d settings, want the one written", n)
	}
}

// TestAReadPassesItsErrorBack: fn's error is the read's, as it is, and the
// read pool is whole after it.
func TestAReadPassesItsErrorBack(t *testing.T) {
	d := migratedDB(t)
	ctx := context.Background()
	refused := errors.New("refused")
	if err := d.ReadTx(ctx, func(*gen.Queries) error { return refused }); err != refused {
		t.Errorf("ReadTx = %v, want fn's error as it is", err)
	}
	if err := d.ReadTx(ctx, func(q *gen.Queries) error {
		_, err := q.SettingsForVenue(ctx, 1)
		return err
	}); err != nil {
		t.Errorf("a read after a refused one: %v", err)
	}
}

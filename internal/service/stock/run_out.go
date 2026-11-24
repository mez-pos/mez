package stock

import (
	"context"
	"fmt"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/stock"
)

// What has run out, for the menu the tills sell from (Phase 20 Task 32a,
// ADR-618). The menu reads it from the on hand the ledger's trigger keeps;
// what is here moves the menu's version when it changes, in the same
// transaction as the write that changed it, so a till holding the menu
// before is told to read it again.

// bumpRunOut moves the version of the menu as sold, not the menu as edited:
// a price import's preview still holds (ADR-618).
func bumpRunOut(ctx context.Context, q *gen.Queries, venueID int64) error {
	if err := q.BumpStockVersion(ctx, venueID); err != nil {
		return fmt.Errorf("stock: moving the menu's version for what has run out at venue %d: %w", venueID, err)
	}
	return nil
}

// onHandOf is what is on hand of each item, read before movements of them
// are written.
func onHandOf(ctx context.Context, q *gen.Queries, venueID int64, ids []int64) (map[int64]stock.Qty, error) {
	out := make(map[int64]stock.Qty, len(ids))
	for _, id := range ids {
		if _, ok := out[id]; ok {
			continue
		}
		n, err := q.StockOnHand(ctx, gen.StockOnHandParams{VenueID: venueID, StockItemID: id})
		if err != nil {
			return nil, fmt.Errorf("stock: reading what is on hand of %d: %w", id, err)
		}
		out[id] = stock.Qty(n)
	}
	return out, nil
}

// anyTurned reports whether the changes, added to what was on hand, take
// any item to none left or bring one back.
func anyTurned(before, change map[int64]stock.Qty) bool {
	for id, d := range change {
		if stock.Turned(before[id], before[id]+d) {
			return true
		}
	}
	return false
}

// notify tells the venue's screens that something they show has moved.
func (s *Service) notify(venueID int64) {
	if s.onChange != nil {
		s.onChange(venueID)
	}
}

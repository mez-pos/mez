package order

import (
	"context"
	"time"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/domain/order"
)

// SetBuyer names who the bill is to, as typed (Phase 20 Task 36b2,
// ADR-633): a name, a tax registration where the order's profile has one
// for a buyer, an address a line to a line. A second replaces the first
// whole.
type SetBuyer order.Buyer

// SetBuyer puts a buyer on the bill. What was typed is made clean
// (order.CleanBuyer) and held to the profile the order is taxed under, and
// never that seller's own registration (order.CheckBuyer), before anything
// is written. The profile and the registration are the order's own where
// it carries the taxes it opened under (ADR-374): exactly what the fold
// holds it to, so the two never disagree, whatever the venue has changed
// since. An order from before it carried them is held to the venue as it
// is, which the fold cannot do (ADR-634, 5). The fold refuses it on hold,
// after a close and once the bill is invoiced. It moves no money, so it
// needs no approval.
func (s *Service) SetBuyer(ctx context.Context, meta Meta, orderID int64, cmd SetBuyer) (Result, error) {
	buyer := order.CleanBuyer(order.Buyer(cmd))
	return s.run(ctx, meta, orderID, "set_buyer", cmd, func(_ context.Context, tx *db.OrderTx, v venue, _ time.Time) ([]order.Payload, error) {
		profile, sellers := v.Seller.TaxProfile, v.Seller.Registration
		if taxes := tx.State.Taxes; taxes != nil {
			profile, sellers = taxes.Profile, taxes.Registration()
		}
		if err := order.CheckBuyer(buyer, profile, sellers); err != nil {
			return nil, err
		}
		return []order.Payload{order.BuyerSet(buyer)}, nil
	})
}

// ClearBuyer takes the buyer off the bill again. It is refused where
// nobody is named, and where SetBuyer is.
func (s *Service) ClearBuyer(ctx context.Context, meta Meta, orderID int64) (Result, error) {
	return s.run(ctx, meta, orderID, "clear_buyer", struct{}{}, one(order.BuyerCleared{}))
}

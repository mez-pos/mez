package db

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/order"
)

// RememberBuyer keeps the buyer an invoice was just issued to (ADR-642):
// the registration, with the name and address as on this invoice, over
// whatever the venue had for that registration. It runs in the transaction
// that issues the invoice, so a buyer is remembered with the invoice or
// not at all. The invoice's own event stays the record of who it was to;
// this is the index the till's "Bill to" reads.
//
// A buyer with no registration is not remembered, and is refused here: the
// table is keyed by it. An error here refuses the invoice with it, which is
// the price of writing the two together; the order has already held the
// buyer to its rules, so there is nothing left here for a sale to trip on.
// No error names the buyer or their number: errors reach the log.
func (o *OrderTx) RememberBuyer(ctx context.Context, buyer order.Buyer, at time.Time) error {
	if buyer.Registration == "" || buyer.Name == "" {
		return fmt.Errorf("db: a buyer is remembered by a registration and a name, and order %d's has not both", o.OrderID)
	}
	lines := buyer.Address
	if lines == nil {
		lines = []string{}
	}
	address, err := json.Marshal(lines)
	if err != nil {
		return fmt.Errorf("db: encoding the address of order %d's buyer: %w", o.OrderID, err)
	}
	err = o.q.RememberBuyer(ctx, gen.RememberBuyerParams{
		VenueID: o.VenueID, Registration: buyer.Registration, Name: buyer.Name, Address: string(address), InvoicedAt: at.UTC(),
	})
	if err != nil {
		return fmt.Errorf("db: remembering order %d's buyer: %w", o.OrderID, err)
	}
	return nil
}

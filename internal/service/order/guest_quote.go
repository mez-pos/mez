package order

import (
	"context"
	"fmt"

	"github.com/mez-pos/mez/internal/domain/menu"
	"github.com/mez-pos/mez/internal/domain/order"
)

// QuoteRound prices a guest's cart as placing it would, and places nothing
// (Phase 20 Task 26, EG-3, ADR-599): the dishes at the menu's prices, the
// tax the bill adds on top and what the table's bill rises by. It is the
// cart's "Tax" and "Total" before the guest orders, so a guest learns what
// they owe before the bill, not on it.
//
// It is order.RiseOf on the table's open ticket, the calculation a round
// paid first is asked by (holdRound) and the one the bill makes when the
// round reaches it: a venue's tax is reconciled on the whole bill, so a
// cart priced on its own can be a paisa or two from what it adds. A table
// with no ticket, or tableID 0 for an order to collect, is priced as a
// ticket of its own, as PlacePickup asks.
//
// A bill paid in full and invoiced gives way to a new one when the round
// is placed (rollSettledTicket, ADR-372), so the cart is priced as a ticket
// of its own there. A bill on hold, or invoiced with something still owed,
// takes no round, and the cart is refused as the round would be
// (ErrTableBusy): a price is never shown for an order the table cannot take.
//
// What the cart cannot be ordered with is refused as placing it would be:
// a dish gone or sold out, choices that no longer satisfy a group.
func (s *Service) QuoteRound(ctx context.Context, venueID, tableID int64, picks []menu.Pick) (order.Rise, error) {
	if venueID < 1 || tableID < 0 {
		return order.Rise{}, fmt.Errorf("%w: no venue, or a table of %d", ErrInvalidCommand, tableID)
	}
	if n := len(picks); n < 1 || n > MaxRoundLines {
		return order.Rise{}, fmt.Errorf("%w: a cart has 1 to %d lines, not %d", ErrInvalidCommand, MaxRoundLines, n)
	}
	v, err := loadVenue(ctx, s.db.Queries(), venueID)
	if err != nil {
		return order.Rise{}, err
	}
	m, err := s.db.Menu(ctx, venueID)
	if err != nil {
		return order.Rise{}, fmt.Errorf("reading the menu to price a guest's cart: %w", err)
	}
	at := s.clock.Now().UTC()
	draft, err := priceRound(m, v.Currency, PlaceRound{TableID: tableID, Picks: picks}, at)
	if err != nil {
		return order.Rise{}, err
	}
	prior, err := s.quotedTicket(ctx, venueID, tableID, v.Taxes)
	if err != nil {
		return order.Rise{}, err
	}
	rise, err := order.RiseOf(prior, draft.lines, v.Taxes, v.Currency, tableID, at)
	if err != nil {
		return order.Rise{}, busy(fmt.Errorf("pricing a guest's cart at table %d: %w", tableID, err))
	}
	return rise, nil
}

// quotedTicket is the stream of the ticket a round at the table would join:
// the one open there, or nil where there is none, no table, or a bill that
// is done and gives way to a new one.
func (s *Service) quotedTicket(ctx context.Context, venueID, tableID int64, taxes order.Taxes) ([]order.Event, error) {
	if tableID == 0 {
		return nil, nil
	}
	orderID, err := s.ticketOf(ctx, s.db.Queries(), venueID, tableID)
	if isNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	events, err := s.db.OrderEvents(ctx, orderID, 0)
	if err != nil {
		return nil, fmt.Errorf("reading the ticket at table %d to price a cart: %w", tableID, err)
	}
	st, err := order.Project(events, taxes)
	if err != nil {
		return nil, fmt.Errorf("reading the ticket at table %d to price a cart: %w", tableID, err)
	}
	if st.Status == order.StatusClosed || rollsForNextRound(st) {
		return nil, nil
	}
	return events, nil
}

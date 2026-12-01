package order

import (
	"context"
	"errors"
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
// The bill is read only for a phone that may read it: one whose session is
// bound to the ticket (ADR-262), or any phone where guests pay first, since
// a round placed there is asked this same figure (holdRound). Any other
// phone has the cart priced as a ticket of its own, whatever the bill
// holds or how it stands: a sticker's code says nothing of the party's
// bill. That price can be a discount or a paisa off what the bill will
// add, never a figure from the bill.
//
// Where the bill is read: one paid in full and invoiced gives way to a new
// one when the round is placed (rollSettledTicket, ADR-372), so the cart is
// priced as a ticket of its own; one on hold, or invoiced with something
// still owed, takes no round, and the cart is refused as the round would
// be (ErrTableBusy): a price is never shown for an order the table cannot
// take.
//
// What the cart cannot be ordered with is refused as placing it would be:
// a dish gone or sold out, choices that no longer satisfy a group.
func (s *Service) QuoteRound(ctx context.Context, venueID, tableID int64, picks []menu.Pick, session string) (order.Rise, error) {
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
	// The quote's figures are the projection's, below: this only rings the picks.
	draft, err := priceRound(m, v.Currency, PlaceRound{TableID: tableID, Picks: picks}, at, tableID == 0)
	if err != nil {
		return order.Rise{}, err
	}
	var prior []order.Event
	if readsBill, sitting, err := s.readsBill(ctx, v, tableID, session); err != nil {
		return order.Rise{}, err
	} else if readsBill {
		if prior, err = s.quotedTicket(ctx, venueID, tableID, sitting, v.Taxes); err != nil {
			return order.Rise{}, err
		}
	}
	rise, err := order.RiseOf(prior, draft.lines, v.Taxes, v.Currency, tableID, at)
	if err != nil {
		return order.Rise{}, busy(fmt.Errorf("pricing a guest's cart at table %d: %w", tableID, err))
	}
	return rise, nil
}

// readsBill is whether a cart is priced on the table's bill for this phone:
// where guests pay first, or with a session bound to the ticket open there.
// A session that is not good, or none, is a phone that may not read it.
//
// sitting is the bill the phone's session is bound to, 0 for none or for a
// session not good: the bill its round would join is that one (ADR-727, 3).
func (s *Service) readsBill(ctx context.Context, v venue, tableID int64, session string) (reads bool, sitting int64, err error) {
	if tableID == 0 {
		return false, 0, nil
	}
	if session != "" {
		held, err := s.GuestSession(ctx, v.ID, tableID, session)
		if err != nil && !errors.Is(err, ErrGuestSession) {
			return false, 0, err
		}
		sitting = held.OrderID
	}
	if s.paysFirst(v) {
		return true, sitting, nil
	}
	return sitting != 0, sitting, nil
}

// quotedTicket is the stream of the ticket a round at the table would join:
// the one open there, or nil where there is none, no table, or a bill that
// is done and gives way to a new one.
//
// sitting is the bill the phone's session is bound to, 0 for none: a round
// of its phone joins that one, whichever of the table's bills is the oldest.
func (s *Service) quotedTicket(ctx context.Context, venueID, tableID, sitting int64, taxes order.Taxes) ([]order.Event, error) {
	if tableID == 0 {
		return nil, nil
	}
	orderID, err := sitting, error(nil)
	if orderID == 0 {
		orderID, err = s.ticketOf(ctx, s.db.Queries(), venueID, tableID)
	}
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

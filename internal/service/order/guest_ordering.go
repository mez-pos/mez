package order

import (
	"context"
	"fmt"

	"github.com/mez-pos/mez/internal/domain/order"
)

// Whether a guest at a table can order now (Phase 19 Task 23b3b, GST-16,
// ADR-513), said on the landing before a cart is built: the same two things
// PlaceRound refuses a round for, read without placing one.

// NotOrdering is why a table takes no guest orders now; "" while it does.
type NotOrdering string

const (
	// OrderingClosed is the venue with no shift open: nobody is there to
	// accept an order (shift.ErrNoOpenShift).
	OrderingClosed NotOrdering = "closed"
	// OrderingSettling is the table's bill invoiced or on hold, which takes
	// no more lines, and not one this phone's order rolls into a new one:
	// still owed, or the phone is of no sitting there (ErrTableBusy,
	// ADR-372).
	OrderingSettling NotOrdering = "settling"
)

// TableOrdering says whether a phone at the table can order now, and if
// not, why. bound is whether the phone's session is the sitting's, bound to
// the ticket open there: only such a phone's order rolls a bill paid in full
// into a new one (ADR-372), so the same table may take one phone's order
// and not another's.
//
// sitting is the bill the phone's session is bound to, 0 for none: the bill
// whose state it is told is that one, whichever of the table's bills is the
// oldest (ADR-727, 3).
func (s *Service) TableOrdering(ctx context.Context, venueID, tableID, sitting int64) (NotOrdering, error) {
	bound := sitting != 0
	q := s.db.Queries()
	shiftOpen := true
	if _, err := q.OpenShiftIDForVenue(ctx, venueID); isNoRows(err) {
		shiftOpen = false
	} else if err != nil {
		return "", fmt.Errorf("reading venue %d's open shift: %w", venueID, err)
	}
	ticket, open, err := s.SittingTicket(ctx, venueID, tableID, sitting)
	if err != nil {
		return "", err
	}
	var state *order.State
	if open {
		state = &ticket.State
	}
	return orderingOf(shiftOpen, state, bound), nil
}

// orderingOf is TableOrdering's rule, writeRound's read without a round:
// closed with no shift open; open with no ticket, or one that takes lines;
// settling for one on hold, or invoiced, which takes no more, unless it is a
// bill paid in full and the phone is of its sitting, whose order rolls it
// into a new one. A phone of no sitting at an invoiced ticket would be
// refused there, or where guests pay later, when staff accept its order.
func orderingOf(shiftOpen bool, ticket *order.State, bound bool) NotOrdering {
	switch {
	case !shiftOpen:
		return OrderingClosed
	case ticket == nil:
		return ""
	case ticket.Status == order.StatusHeld:
		return OrderingSettling
	case !ticket.Invoiced:
		return ""
	case bound && rollsForNextRound(*ticket):
		return ""
	default:
		return OrderingSettling
	}
}

// rollsForNextRound says a ticket is a bill that is done: invoiced, paid to
// the minor unit, not on hold. The sitting's next round closes it and starts
// a fresh one (ADR-372). One rule for the round and for the landing.
func rollsForNextRound(st order.State) bool {
	return st.Invoiced && st.Totals.BalanceDue.IsZero() && st.Status != order.StatusHeld
}

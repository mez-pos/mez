package order

import (
	"context"
	"fmt"

	"github.com/mez-pos/mez/internal/db/gen"
)

// ShiftState is whether the venue is taking orders, for a kitchen board
// with nothing on it to say why (Phase 20 Task 25e, EK-8, ADR-594): a
// ticket is sent only while a shift is open and its drawer not counted
// (ADR-094, ADR-095), so with none the board waits for nothing.
type ShiftState string

const (
	// ShiftOpen is a shift open and taking orders.
	ShiftOpen ShiftState = "open"
	// ShiftCounted is a shift whose drawer is counted: the day is being
	// closed, and nothing more is sold or sent (ADR-095).
	ShiftCounted ShiftState = "counted"
	// ShiftNone is no shift open: nothing is sold or sent until the till
	// opens one.
	ShiftNone ShiftState = "none"
)

// ShiftStates lists every ShiftState, for the API's types.
func ShiftStates() []ShiftState { return []ShiftState{ShiftOpen, ShiftCounted, ShiftNone} }

// shiftStateOf reads whether venueID is taking orders, as the appending
// transaction decides it (db.shiftFor): a shift open and not counted takes
// them; one counted does not, nor does none. One statement, so a shift
// opened or counted while it reads is one state or the other, never a
// third.
func shiftStateOf(ctx context.Context, q *gen.Queries, venueID int64) (ShiftState, error) {
	counted, err := q.OpenShiftCounted(ctx, venueID)
	switch {
	case isNoRows(err):
		return ShiftNone, nil
	case err != nil:
		return "", fmt.Errorf("reading venue %d's open shift: %w", venueID, err)
	case counted != 0:
		return ShiftCounted, nil
	}
	return ShiftOpen, nil
}

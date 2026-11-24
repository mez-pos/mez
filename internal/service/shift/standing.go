package shift

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/money"
)

// Standing is the venue's shift as the back office's dashboard says it
// (Phase 20 Task 30e, EB-6, ADR-612): the one open now, if one is, and
// how the last one closed, as its Z-report has it.
type Standing struct {
	// Open is the shift open now; nil when none is.
	Open *OpenNow `json:"open"`
	// Last is the shift closed last; nil before the venue's first close.
	Last *LastClose `json:"last"`
}

// OpenNow is who opened the shift open now, and when. What its drawer
// holds is not here: the drawer is counted blind (ADR-095), and a figure
// of what it should hold, on a screen left open in the office, is one the
// person counting could read first.
type OpenNow struct {
	TradingDay   string    `json:"trading_day"`
	OpenedBy     int64     `json:"opened_by"`
	OpenedByName string    `json:"opened_by_name"`
	OpenedAt     time.Time `json:"opened_at"`
	// Counted is whether its drawer has had the closing count: it takes no
	// more orders and waits to be closed (ADR-095).
	Counted bool `json:"counted"`
}

// LastClose is the shift closed last, as its Z-report now stands: the
// latest correction, or the original. The names are the report's, as the
// staff were named when it was issued (a correction names them afresh).
type LastClose struct {
	ZReport int64 `json:"z_report"`
	// Corrects is the number of the report ZReport corrects, where it is a
	// correction: the slip printed at the close carries that one.
	Corrects     int64        `json:"corrects,omitempty"`
	TradingDay   string       `json:"trading_day"`
	ClosedBy     int64        `json:"closed_by"`
	ClosedByName string       `json:"closed_by_name"`
	ClosedAt     time.Time    `json:"closed_at"`
	Expected     money.Amount `json:"expected"`
	Counted      money.Amount `json:"counted"`
	// Variance is Counted less Expected: over is positive, short negative.
	Variance money.Amount `json:"variance"`
	// Reason is why the drawer was over or short, where someone said.
	Reason string `json:"reason,omitempty"`
}

// ReadStanding reads the venue's Standing through q. No shift open and
// none closed yet are how a venue starts, not errors: each is a nil part.
//
// The last close is read before the open shift, in two reads: a close
// between them reads as none open beside the close before it, and an open
// between them as the new shift beside the last close, so one shift is
// never both open and the last closed in the same answer.
func ReadStanding(ctx context.Context, q *gen.Queries, venueID int64) (Standing, error) {
	var st Standing
	row, err := q.LastClosedZReport(ctx, venueID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return Standing{}, fmt.Errorf("reading the last close: %w", err)
	default:
		z, err := decodeZ(row.ID, row.ShiftID, row.Body)
		if err != nil {
			return Standing{}, err
		}
		doc := z.Document
		st.Last = &LastClose{
			ZReport: doc.Number, Corrects: doc.Corrects, TradingDay: doc.Shift.TradingDay,
			ClosedBy: doc.Shift.ClosedBy, ClosedByName: nameOr(doc.Names[doc.Shift.ClosedBy], doc.Shift.ClosedBy),
			ClosedAt: doc.Shift.ClosedAt.UTC(),
			Expected: doc.Drawer.Expected, Counted: doc.Drawer.Counted, Variance: doc.Drawer.Variance,
			Reason: doc.Drawer.Reason,
		}
	}

	open, err := q.OpenShiftStanding(ctx, venueID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return Standing{}, fmt.Errorf("reading the open shift: %w", err)
	default:
		st.Open = &OpenNow{
			TradingDay: open.TradingDay, OpenedBy: open.OpenedBy, OpenedAt: open.OpenedAt.UTC(),
			OpenedByName: nameOr(open.OpenedByName, open.OpenedBy), Counted: open.Counted == 1,
		}
	}
	return st, nil
}

// nameOr is a staff member's name, or "Staff 12" where none is kept, as a
// Z-report names someone it has no name for.
func nameOr(name string, id int64) string {
	if name != "" {
		return name
	}
	return fmt.Sprintf("Staff %d", id)
}

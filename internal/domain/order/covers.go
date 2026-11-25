package order

import (
	"errors"
	"fmt"
)

// How many guests an order has, after it opened (Phase 20 Task 37b,
// ADR-644, 1). order.opened says how many sat down; a friend who arrives, a
// count keyed wrong at seating, and a table a round paid first opened with
// none are put right by order.covers_changed. It changes no price, no tax
// and nothing the kitchen makes.

// ErrCoversMismatch means an order.covers_changed claimed a From count the
// order does not have: another screen counted the table since this one was
// drawn.
var ErrCoversMismatch = errors.New("the guests were counted from a number the order does not have")

// MaxCovers is the most guests an order may be counted to. No party is this
// large; the bound is there so that a count sent by mistake, or on purpose,
// cannot run a shift's sum of guests past what an int64 holds. order.opened
// has no such bound (ADR-579, Cost), so From may be over it.
const MaxCovers = 9999

// CoversChanged changes how many guests the order has. From is the count
// the screen saw, so two people correcting one table do not each see their
// own number stand, and so the timeline reads without looking back. To is
// at least one, a table counted staying counted, and at most MaxCovers.
type CoversChanged struct {
	From int64 `json:"from"`
	To   int64 `json:"to"`
}

func (CoversChanged) EventType() Type { return TypeOrderCoversChanged }

// changeCovers counts the guests again. An order on hold or closed never
// gets here (step refuses both). One invoiced is refused too, a reopen or
// not: the Z-report read its guests with the invoice (zreport, sale), and a
// count changed after it would be on the screen and in no report.
func (p *projector) changeCovers(pl CoversChanged) error {
	if p.invoiced {
		return fmt.Errorf("%w: its guests were counted with the invoice", ErrOrderInvoiced)
	}
	if pl.From != p.s.Covers {
		return fmt.Errorf("%w: it has %d, event says %d", ErrCoversMismatch, p.s.Covers, pl.From)
	}
	if pl.To < 1 || pl.To > MaxCovers {
		return invalid("%d guests is not a count from 1 to %d", pl.To, MaxCovers)
	}
	if pl.To == pl.From {
		return invalid("the order already has %d guests", pl.To)
	}
	p.s.Covers = pl.To
	return nil
}

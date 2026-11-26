package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/order"
)

// DecidePair is a command over two orders: given both as they stand, the
// events to append to each. Like Decide it may run more than once, each time
// in a fresh transaction against fresh state, and must do nothing outside
// the two OrderTx it is given.
type DecidePair func(ctx context.Context, first, second *OrderTx) (onFirst, onSecond []order.Event, err error)

// Appended is one order of a pair after the command: its new state and the
// events it was given, numbered.
type Appended struct {
	State  order.State
	Events []order.Event
}

// PairError says which order of a pair refused: its read, the projection of
// its events, or anything written with them. A caller that tells its user
// "the other table's order is on hold" needs to know it was the other one.
// What the command itself refused (DecidePair's error) is not one.
type PairError struct {
	Second bool
	Err    error
}

func (e *PairError) Error() string {
	if e.Second {
		return "the second order: " + e.Err.Error()
	}
	return "the first order: " + e.Err.Error()
}

func (e *PairError) Unwrap() error { return e.Err }

// ErrSameOrder means AppendPair was asked to append to one order as both of
// a pair. Its two halves would each number their events from the same seq.
var ErrSameOrder = errors.New("db: a pair of orders must be two orders")

// AppendPair runs one command against two orders and appends what it decides
// to each, in one write transaction: both streams move, with their indexes,
// or neither does (ADR-644, 6: a party's dishes leave one bill and arrive on
// another, and must never be on both or on none).
//
// Both orders are read before the command decides, so it sees the two as
// they stand together. The first is then written whole, and the second: each
// as AppendOrder writes one (projection as the check, the shift, the orders
// row, the table and ticket indexes, the snapshot when due, the hook its
// OrderTx registered). A refusal on either rolls back both, and is a
// *PairError naming which. A seq conflict on either is retried from the read
// of both.
//
// An order the command decides nothing for is left as it is, and reported
// with no events.
func (d *DB) AppendPair(ctx context.Context, firstID, secondID int64, taxes order.Taxes, decide DecidePair) (Appended, Appended, error) {
	if firstID == secondID {
		return Appended{}, Appended{}, fmt.Errorf("%w: %d", ErrSameOrder, firstID)
	}
	var err error
	useSnapshot := true
	for range maxAppendAttempts {
		var first, second Appended
		err = d.Tx(ctx, func(tx *sql.Tx) error {
			var err error
			first, second, err = d.appendPairOnce(ctx, gen.New(tx), firstID, secondID, taxes, decide, useSnapshot)
			return err
		})
		switch {
		case err == nil:
			return first, second, nil
		case errors.Is(err, errStaleSnapshot):
			useSnapshot = false
		case !errors.Is(err, ErrSeqConflict):
			return Appended{}, Appended{}, err
		}
		d.log.Warn("appending to a pair of orders failed, retrying", "first_order_id", firstID, "second_order_id", secondID, "error", err)
	}
	return Appended{}, Appended{}, err
}

func (d *DB) appendPairOnce(ctx context.Context, q *gen.Queries, firstID, secondID int64, taxes order.Taxes, decide DecidePair, useSnapshot bool) (Appended, Appended, error) {
	none := func(second bool, err error) (Appended, Appended, error) {
		return Appended{}, Appended{}, &PairError{Second: second, Err: err}
	}
	a, err := d.readToAppend(ctx, q, firstID, taxes, useSnapshot)
	if err != nil {
		return none(false, err)
	}
	b, err := d.readToAppend(ctx, q, secondID, taxes, useSnapshot)
	if err != nil {
		return none(true, err)
	}
	onFirst, onSecond, err := decide(ctx, a.tx, b.tx)
	if err != nil {
		return Appended{}, Appended{}, err
	}
	var first, second Appended
	if first.State, first.Events, err = d.writeAppend(ctx, q, a, onFirst, taxes, useSnapshot); err != nil {
		return none(false, err)
	}
	if second.State, second.Events, err = d.writeAppend(ctx, q, b, onSecond, taxes, useSnapshot); err != nil {
		return none(true, err)
	}
	return first, second, nil
}

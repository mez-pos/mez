package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/invoice"
	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// SnapshotEvery is how many events apart an order's snapshot is retaken. A
// cafe order is ten to thirty events, so most never get one; a bar tab open
// all night does, and loading it replays at most this many.
const SnapshotEvery = 50

// maxAppendAttempts bounds the retry on a seq conflict. The stream is read
// inside the write transaction, so under one writer a conflict needs a second
// process on the same file; three attempts is generous for that.
const maxAppendAttempts = 3

var (
	// ErrOrderNotFound means no order has the ID asked for.
	ErrOrderNotFound = errors.New("db: no such order")

	// ErrSeqConflict means another writer appended to the order between
	// this command reading it and writing. AppendOrder retries it; it only
	// reaches a caller when every attempt conflicted.
	ErrSeqConflict = errors.New("db: the order was appended to by someone else first")

	// errStaleSnapshot means a command was refused on top of a snapshot that
	// a replay of the events disagrees with. AppendOrder retries from the
	// events, and the retry overwrites the snapshot.
	errStaleSnapshot = errors.New("db: the order snapshot disagrees with its events")

	// ErrPublicIDTaken means a new order drew a public ID already in use.
	// ADR-034: the caller draws another and tries again.
	ErrPublicIDTaken = errors.New("db: public id is already taken")
)

// NewOrder is an order about to be opened: its public ID, its venue and the
// order.opened event that starts its stream at seq 1.
type NewOrder struct {
	PublicID string
	VenueID  int64
	Opened   order.Event
	// TradingDay, if set, is the venue's trading day now, "2026-11-03": the
	// order takes the day's next number inside the opening transaction, and
	// its order.opened records the number and the day (ADR-431). Empty
	// opens an order with no number.
	TradingDay string

	// Within, if set, runs inside the opening transaction once the order and
	// its first event are written. An error from it rolls the order back.
	Within func(ctx context.Context, tx *OrderTx) error
	// Before, if set, runs first in the transaction, before the shift is
	// asked for: a replay of an open under its key is answered from the
	// key whether or not a shift is open now.
	Before func(ctx context.Context, q *gen.Queries) error
}

// OpenOrder writes a new order and its first event in one transaction and
// returns its ID and projection. The event is projected before anything is
// written, so an order.opened the domain refuses leaves no row behind; with
// a TradingDay, it is projected again once its number is taken.
func (d *DB) OpenOrder(ctx context.Context, n NewOrder, taxes order.Taxes) (int64, order.State, error) {
	opened, ok := n.Opened.Payload.(order.OrderOpened)
	if !ok {
		return 0, order.State{}, fmt.Errorf("db: an order must open with order.opened, not %T", n.Opened.Payload)
	}
	first := n.Opened
	first.Seq = 1
	state, err := order.Project([]order.Event{first}, taxes)
	if err != nil {
		return 0, order.State{}, err
	}

	var orderID int64
	err = d.WriteTx(ctx, func(q *gen.Queries) error {
		if n.Before != nil {
			if err := n.Before(ctx, q); err != nil {
				return err
			}
		}
		if n.TradingDay != "" {
			number, err := q.NextOrderNumber(ctx, gen.NextOrderNumberParams{VenueID: n.VenueID, TradingDay: n.TradingDay})
			if err != nil {
				return fmt.Errorf("taking venue %d's next order number on %s: %w", n.VenueID, n.TradingDay, err)
			}
			numbered := opened
			numbered.Number, numbered.TradingDay = number, n.TradingDay
			first.Payload = numbered
			if state, err = order.Project([]order.Event{first}, taxes); err != nil {
				return err
			}
		}
		shiftID, err := shiftFor(ctx, q, n.VenueID, []order.Event{first})
		if err != nil {
			return err
		}
		orderID, err = q.CreateOrder(ctx, gen.CreateOrderParams{
			ShiftID:    shiftID,
			PublicID:   n.PublicID,
			VenueID:    n.VenueID,
			Channel:    string(state.Channel),
			TableID:    state.TableID,
			Status:     string(state.Status),
			LastSeq:    state.LastSeq,
			OpenedAt:   state.OpenedAt,
			ClosedAt:   nullTime(state.ClosedAt),
			UpdatedAt:  state.UpdatedAt,
			DayNumber:  state.Number,
			TradingDay: state.TradingDay,
		})
		if IsUniqueViolation(err) && strings.Contains(err.Error(), "orders.public_id") {
			return fmt.Errorf("%w: %q", ErrPublicIDTaken, n.PublicID)
		}
		if err != nil {
			return fmt.Errorf("creating order %q: %w", n.PublicID, err)
		}
		if err := appendEvents(ctx, q, orderID, shiftID, []order.Event{first}); err != nil {
			return err
		}
		if err := syncTables(ctx, q, orderID, order.State{}, state); err != nil {
			return err
		}
		if n.Within == nil {
			return nil
		}
		return n.Within(ctx, &OrderTx{OrderID: orderID, VenueID: n.VenueID, PublicID: n.PublicID, State: state, q: q})
	})
	if err != nil {
		return 0, order.State{}, err
	}
	return orderID, state, nil
}

// OrderTx is what a command sees while it decides: the order as it stands,
// and the transaction its events will be appended in. Anything it writes
// through Queries, or numbers it takes from Invoices, commits with the
// events or not at all.
type OrderTx struct {
	OrderID  int64
	VenueID  int64
	PublicID string
	State    order.State

	q     *gen.Queries
	after AfterAppend
}

// AfterAppend runs once the decided events are appended and the order index
// moved, inside the same transaction: next is the new state, appended the
// events as numbered. An error rolls the whole append back. It is how a
// print job is written with the event that causes it (ADR-081).
type AfterAppend func(ctx context.Context, q *gen.Queries, next order.State, appended []order.Event) error

// OnAppended registers fn to run after the append. Decide may run more than
// once; the last registration of the attempt that commits is the one run.
func (o *OrderTx) OnAppended(fn AfterAppend) { o.after = fn }

// RecordCreditNote writes an issued credit note to the register against
// this order (ADR-083). Its credit_note.issued event is the record.
func (o *OrderTx) RecordCreditNote(ctx context.Context, in invoice.Issued, againstInvoiceNo string, total int64, at time.Time) error {
	if in.Key.VenueID != o.VenueID {
		return fmt.Errorf("db: credit note %s was allocated for venue %d, the order is at venue %d", in.InvoiceNo, in.Key.VenueID, o.VenueID)
	}
	_, err := o.q.CreateCreditNote(ctx, gen.CreateCreditNoteParams{
		VenueID: o.VenueID, OrderID: o.OrderID, Series: in.Key.Series, FyStart: int64(in.Key.FYStart), Seq: in.Seq,
		CreditNo: in.InvoiceNo, AgainstInvoiceNo: againstInvoiceNo, TotalMinor: total, IssuedAt: at.UTC(),
	})
	if err != nil {
		return fmt.Errorf("db: recording credit note %s: %w", in.InvoiceNo, err)
	}
	return nil
}

// Events is the order's stream after afterSeq, read inside the transaction.
func (o *OrderTx) Events(ctx context.Context, afterSeq int64) ([]order.Event, error) {
	return orderEvents(ctx, o.q, o.OrderID, afterSeq)
}

// Queries is the generated query set bound to the appending transaction.
func (o *OrderTx) Queries() *gen.Queries { return o.q }

// Invoices allocates invoice numbers inside the appending transaction, so a
// command that fails after allocating gives its number back.
func (o *OrderTx) Invoices() invoice.Allocator { return NewInvoiceAllocator(o.q) }

// RecordInvoice writes an issued number to the invoice register against this
// order. Its invoice.issued event is the record; this is the index over it.
func (o *OrderTx) RecordInvoice(ctx context.Context, in invoice.Issued, at time.Time) error {
	return recordInvoice(ctx, o.q, o.VenueID, o.OrderID, in, at)
}

// Decide is a command: given the order as it stands, the events to append.
// The events' Seq is ignored and assigned in order after State.LastSeq.
//
// Decide may run more than once if the append conflicts, each time in a fresh
// transaction against fresh state, so it must do nothing outside the OrderTx
// it is given: no printing, no hub publish, no card terminal. Those happen
// after AppendOrder returns.
type Decide func(ctx context.Context, tx *OrderTx) ([]order.Event, error)

// AppendOrder runs a command against an order and appends what it decides,
// in one write transaction: read the stream, decide, project the result,
// append the events, bring the orders row up to date and retake the snapshot
// when it is due.
//
// Projection is the check. If the events could not have happened, the
// *order.ProjectionError comes back and nothing is written. A seq conflict
// is retried from the read; any other error is returned as it is.
//
// It returns the new state and the events as appended, numbered. A Decide
// that returns no events appends nothing and returns the state unchanged.
func (d *DB) AppendOrder(ctx context.Context, orderID int64, taxes order.Taxes, decide Decide) (order.State, []order.Event, error) {
	var err error
	useSnapshot := true
	for range maxAppendAttempts {
		var (
			state    order.State
			appended []order.Event
		)
		err = d.Tx(ctx, func(tx *sql.Tx) error {
			var err error
			state, appended, err = d.appendOnce(ctx, gen.New(tx), orderID, taxes, decide, useSnapshot)
			return err
		})
		switch {
		case err == nil:
			return state, appended, nil
		case errors.Is(err, errStaleSnapshot):
			useSnapshot = false
		case !errors.Is(err, ErrSeqConflict):
			return order.State{}, nil, err
		}
		d.log.Warn("order append failed, retrying", "order_id", orderID, "error", err)
	}
	return order.State{}, nil, err
}

func (d *DB) appendOnce(ctx context.Context, q *gen.Queries, orderID int64, taxes order.Taxes, decide Decide, useSnapshot bool) (order.State, []order.Event, error) {
	a, err := d.readToAppend(ctx, q, orderID, taxes, useSnapshot)
	if err != nil {
		return order.State{}, nil, err
	}
	decided, err := decide(ctx, a.tx)
	if err != nil {
		return order.State{}, nil, err
	}
	return d.writeAppend(ctx, q, a, decided, taxes, useSnapshot)
}

// appending is an order read inside a write transaction, about to be
// appended to: what its command sees, and whether a snapshot was folded
// from, which decides who is blamed for a refusal.
type appending struct {
	tx           *OrderTx
	fromSnapshot bool
}

// readToAppend reads an order as a command is to see it. The orders row and
// the events must agree on where the stream ends.
func (d *DB) readToAppend(ctx context.Context, q *gen.Queries, orderID int64, taxes order.Taxes, useSnapshot bool) (appending, error) {
	row, err := q.OrderByID(ctx, orderID)
	if errors.Is(err, sql.ErrNoRows) {
		return appending{}, fmt.Errorf("%w: %d", ErrOrderNotFound, orderID)
	}
	if err != nil {
		return appending{}, fmt.Errorf("reading order %d: %w", orderID, err)
	}
	current, fromSnapshot, err := d.load(ctx, q, orderID, taxes, useSnapshot)
	if err != nil {
		return appending{}, err
	}
	if current.LastSeq != row.LastSeq {
		return appending{}, fmt.Errorf("order %d: the orders row is at seq %d but its events reach %d", orderID, row.LastSeq, current.LastSeq)
	}
	return appending{
		tx:           &OrderTx{OrderID: orderID, VenueID: row.VenueID, PublicID: row.PublicID, State: current, q: q},
		fromSnapshot: fromSnapshot,
	}, nil
}

// writeAppend appends what a command decided to the order it was read as:
// the events numbered after its last, projected first, then written with
// everything that follows them (the shift's cash, the orders row, the table
// and ticket indexes, the snapshot when due, the command's own hook).
// Nothing decided writes nothing.
func (d *DB) writeAppend(ctx context.Context, q *gen.Queries, a appending, decided []order.Event, taxes order.Taxes, useSnapshot bool) (order.State, []order.Event, error) {
	otx, orderID, current, fromSnapshot := a.tx, a.tx.OrderID, a.tx.State, a.fromSnapshot
	if len(decided) == 0 {
		return current, nil, nil
	}
	events := make([]order.Event, len(decided))
	for i, e := range decided {
		e.Seq = current.LastSeq + int64(i+1)
		events[i] = e
	}

	next, err := order.Resume(current, events, taxes)
	if err != nil {
		if fromSnapshot {
			return order.State{}, nil, d.blameSnapshot(ctx, q, orderID, taxes, current, err)
		}
		return order.State{}, nil, err
	}
	shiftID, err := shiftFor(ctx, q, otx.VenueID, events)
	if err != nil {
		return order.State{}, nil, err
	}
	if err := appendEvents(ctx, q, orderID, shiftID, events); err != nil {
		return order.State{}, nil, err
	}
	if err := recordShiftCash(ctx, q, shiftID, next, events); err != nil {
		return order.State{}, nil, err
	}
	moved, err := q.UpdateOrderIndex(ctx, gen.UpdateOrderIndexParams{
		TableID:   next.TableID,
		Status:    string(next.Status),
		LastSeq:   next.LastSeq,
		ClosedAt:  nullTime(next.ClosedAt),
		UpdatedAt: next.UpdatedAt,
		ID:        orderID,
		PrevSeq:   current.LastSeq,
	})
	if err != nil {
		return order.State{}, nil, fmt.Errorf("updating order %d: %w", orderID, err)
	}
	if moved != 1 {
		return order.State{}, nil, fmt.Errorf("%w: order %d is no longer at seq %d", ErrSeqConflict, orderID, current.LastSeq)
	}
	if err := syncTables(ctx, q, orderID, current, next); err != nil {
		return order.State{}, nil, err
	}
	if err := syncTickets(ctx, q, orderID, otx.VenueID, current, next); err != nil {
		return order.State{}, nil, err
	}
	crossed := current.LastSeq/SnapshotEvery != next.LastSeq/SnapshotEvery
	if crossed || (!useSnapshot && next.LastSeq >= SnapshotEvery) {
		if err := saveSnapshot(ctx, q, orderID, next, taxes); err != nil {
			return order.State{}, nil, err
		}
	}
	if otx.after != nil {
		if err := otx.after(ctx, q, next, events); err != nil {
			return order.State{}, nil, fmt.Errorf("order %d: after appending: %w", orderID, err)
		}
	}
	return next, events, nil
}

// LoadOrder is an order's current state: its snapshot, if one was taken
// under the same basis, and the events since.
//
// It reads without a transaction, which is safe because events are only
// ever appended: a snapshot and a tail read a moment apart still fold to a
// state the order was really in.
func (d *DB) LoadOrder(ctx context.Context, orderID int64, taxes order.Taxes) (order.State, error) {
	return d.loadState(ctx, d.Queries(), orderID, taxes, true)
}

// LoadOrderIn is LoadOrder read inside the caller's transaction: what a
// writer sees under its own lock, as a shift's close counting the orders
// it carries (ADR-384), or one read's moment, as the live floor's open
// orders (ADR-700).
func (d *DB) LoadOrderIn(ctx context.Context, q *gen.Queries, orderID int64, taxes order.Taxes) (order.State, error) {
	return d.loadState(ctx, q, orderID, taxes, true)
}

// RebuildOrder is an order's state from its events alone, ignoring any
// snapshot. It is the definition LoadOrder is an optimisation of.
func (d *DB) RebuildOrder(ctx context.Context, orderID int64, taxes order.Taxes) (order.State, error) {
	return d.loadState(ctx, d.Queries(), orderID, taxes, false)
}

// OrderEvents is an order's stream after afterSeq, in order. Zero reads it
// all.
func (d *DB) OrderEvents(ctx context.Context, orderID, afterSeq int64) ([]order.Event, error) {
	return orderEvents(ctx, d.Queries(), orderID, afterSeq)
}

func (d *DB) loadState(ctx context.Context, q *gen.Queries, orderID int64, taxes order.Taxes, useSnapshot bool) (order.State, error) {
	state, _, err := d.load(ctx, q, orderID, taxes, useSnapshot)
	return state, err
}

// load folds an order, from its snapshot when useSnapshot allows and one
// fits, and reports whether the snapshot was used.
func (d *DB) load(ctx context.Context, q *gen.Queries, orderID int64, taxes order.Taxes, useSnapshot bool) (order.State, bool, error) {
	var from order.State
	if useSnapshot {
		snap, err := snapshotFor(ctx, q, orderID, taxes)
		if err != nil {
			return order.State{}, false, err
		}
		from = snap
	}
	tail, err := orderEvents(ctx, q, orderID, from.LastSeq)
	if err != nil {
		return order.State{}, false, err
	}
	if from.LastSeq == 0 && len(tail) == 0 {
		return order.State{}, false, fmt.Errorf("%w: %d", ErrOrderNotFound, orderID)
	}
	state, err := order.Resume(from, tail, taxes)
	if err != nil && from.LastSeq > 0 {
		// The events are the truth. A snapshot the tail will not fold onto
		// is a bad snapshot, so the order is replayed without it, and the
		// replay's answer, success or failure, is the one returned.
		d.log.Warn("order snapshot did not fold, replaying from events",
			"order_id", orderID, "snapshot_seq", from.LastSeq, "error", err)
		return d.load(ctx, q, orderID, taxes, false)
	}
	return state, from.LastSeq > 0, err
}

// blameSnapshot decides whether a command refused on top of a snapshot was
// refused by the order or by the snapshot. It replays the events; if they
// agree with the snapshot the refusal stands, and if not the snapshot is at
// fault and the append is retried without it. This runs only on a refusal,
// so the replay costs nothing on the path that sells.
func (d *DB) blameSnapshot(ctx context.Context, q *gen.Queries, orderID int64, taxes order.Taxes, current order.State, refusal error) error {
	replayed, _, err := d.load(ctx, q, orderID, taxes, false)
	if err != nil {
		return err
	}
	if reflect.DeepEqual(replayed, current) {
		return refusal
	}
	d.log.Warn("order snapshot disagrees with its events, retrying from events",
		"order_id", orderID, "snapshot_seq", current.LastSeq, "refusal", refusal)
	return fmt.Errorf("%w: order %d", errStaleSnapshot, orderID)
}

// snapshotFor returns the order's snapshot if it was taken under the same
// basis, and a zero State otherwise.
func snapshotFor(ctx context.Context, q *gen.Queries, orderID int64, taxes order.Taxes) (order.State, error) {
	snap, err := q.OrderSnapshot(ctx, orderID)
	if errors.Is(err, sql.ErrNoRows) {
		return order.State{}, nil
	}
	if err != nil {
		return order.State{}, fmt.Errorf("reading the snapshot of order %d: %w", orderID, err)
	}
	basis, err := snapshotBasis(taxes)
	if err != nil {
		return order.State{}, err
	}
	if snap.Basis != basis {
		return order.State{}, nil
	}
	var state order.State
	if err := json.Unmarshal([]byte(snap.State), &state); err != nil || state.LastSeq != snap.Seq {
		return order.State{}, nil
	}
	return state, nil
}

func saveSnapshot(ctx context.Context, q *gen.Queries, orderID int64, state order.State, taxes order.Taxes) error {
	basis, err := snapshotBasis(taxes)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("encoding the snapshot of order %d: %w", orderID, err)
	}
	err = q.SaveOrderSnapshot(ctx, gen.SaveOrderSnapshotParams{
		OrderID: orderID, Seq: state.LastSeq, Basis: basis, State: string(raw),
	})
	if err != nil {
		return fmt.Errorf("saving the snapshot of order %d: %w", orderID, err)
	}
	return nil
}

// snapshotBasis names what a projection depends on besides its events: the
// projection's own rules and the venue's tax regime. A snapshot is only
// reused under the same basis, so a venue changing its GST registration, or
// a build changing the fold, never serves a state its events would not give.
func snapshotBasis(taxes order.Taxes) (string, error) {
	profile := "none"
	if taxes.Profile != nil {
		profile = taxes.Profile.Name()
	}
	venue, err := json.Marshal(taxes.Venue)
	if err != nil {
		return "", fmt.Errorf("encoding the tax context: %w", err)
	}
	return fmt.Sprintf("v%d|%s|%s", order.ProjectionVersion, profile, venue), nil
}

// shiftFor is the venue's open shift, which the events are recorded in, or
// 0 with none open. With none open, an event that needs a shift refuses
// the whole append with shift.ErrNoOpenShift (ADR-094); with one open whose
// drawer is counted, with shift.ErrDrawerCounted as well, so the till is
// told the day is being closed rather than that it never opened (EC-4,
// ADR-571). It is read in the appending transaction, so a shift cannot close
// between the check and the write: SQLite has one writer.
func shiftFor(ctx context.Context, q *gen.Queries, venueID int64, events []order.Event) (int64, error) {
	shiftID, err := q.OpenShiftIDForVenue(ctx, venueID)
	if err == nil {
		return shiftID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("reading venue %d's open shift: %w", venueID, err)
	}
	for _, e := range events {
		if !shift.NeedsShift(e.Type) {
			continue
		}
		switch _, err := q.OpenShiftForVenue(ctx, venueID); {
		case err == nil:
			return 0, fmt.Errorf("%w (%w): %s at venue %d", shift.ErrDrawerCounted, shift.ErrNoOpenShift, e.Type, venueID)
		case !errors.Is(err, sql.ErrNoRows):
			return 0, fmt.Errorf("reading venue %d's counted shift: %w", venueID, err)
		}
		return 0, fmt.Errorf("%w: %s at venue %d", shift.ErrNoOpenShift, e.Type, venueID)
	}
	return 0, nil
}

func appendEvents(ctx context.Context, q *gen.Queries, orderID, shiftID int64, events []order.Event) error {
	for _, e := range events {
		if e.Payload == nil {
			return fmt.Errorf("order %d: event at seq %d has no payload", orderID, e.Seq)
		}
		payload, err := json.Marshal(e.Payload)
		if err != nil {
			return fmt.Errorf("order %d: encoding %s at seq %d: %w", orderID, e.Type, e.Seq, err)
		}
		err = q.AppendOrderEvent(ctx, gen.AppendOrderEventParams{
			OrderID:  orderID,
			Seq:      e.Seq,
			Type:     string(e.Type),
			Payload:  string(payload),
			ActorID:  e.ActorID,
			DeviceID: e.DeviceID,
			At:       e.At.UTC(),
			ShiftID:  shiftID,
		})
		if IsUniqueViolation(err) {
			return fmt.Errorf("%w: order %d already has seq %d", ErrSeqConflict, orderID, e.Seq)
		}
		if err != nil {
			return fmt.Errorf("order %d: appending %s at seq %d: %w", orderID, e.Type, e.Seq, err)
		}
	}
	return nil
}

func orderEvents(ctx context.Context, q *gen.Queries, orderID, afterSeq int64) ([]order.Event, error) {
	rows, err := q.OrderEventsAfter(ctx, gen.OrderEventsAfterParams{OrderID: orderID, Seq: afterSeq})
	if err != nil {
		return nil, fmt.Errorf("reading the events of order %d: %w", orderID, err)
	}
	events := make([]order.Event, len(rows))
	for i, r := range rows {
		p, err := order.DecodePayload(order.Type(r.Type), json.RawMessage(r.Payload))
		if err != nil {
			return nil, fmt.Errorf("order %d, seq %d: %w", orderID, r.Seq, err)
		}
		events[i] = order.Event{
			Seq:      r.Seq,
			Type:     order.Type(r.Type),
			At:       r.At.UTC(),
			ActorID:  r.ActorID,
			DeviceID: r.DeviceID,
			Payload:  p,
		}
	}
	return events, nil
}

// nullTime maps the domain's zero time, meaning not yet, to NULL.
func nullTime(t time.Time) sql.NullTime {
	if t.IsZero() {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: t.UTC(), Valid: true}
}

// IsUniqueViolation reports whether err is SQLite refusing a duplicate key:
// the signal to redraw a public ID or code, or a writer that lost a race.
func IsUniqueViolation(err error) bool {
	var se *sqlite.Error
	if !errors.As(err, &se) {
		return false
	}
	return se.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE || se.Code() == sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY
}

// syncTables brings order_tables up to the projection: a row for every table
// the order sits at, with its closing time (ADR-088). It writes only when
// the tables or the closing moved, so a line or a payment touches nothing.
func syncTables(ctx context.Context, q *gen.Queries, orderID int64, prev, next order.State) error {
	if slices.Equal(prev.Tables(), next.Tables()) && prev.ClosedAt.Equal(next.ClosedAt) {
		return nil
	}
	if err := q.DeleteOrderTables(ctx, orderID); err != nil {
		return fmt.Errorf("order %d: clearing its tables: %w", orderID, err)
	}
	for _, t := range next.Tables() {
		err := q.AddOrderTable(ctx, gen.AddOrderTableParams{OrderID: orderID, TableID: t, ClosedAt: nullTime(next.ClosedAt)})
		if err != nil {
			return fmt.Errorf("order %d: writing table %d: %w", orderID, t, err)
		}
	}
	return nil
}

// indexed is a ticket's status as station_tickets keeps it.
func indexed(s kitchen.TicketStatus) kitchen.TicketStatus {
	if s == kitchen.TicketInProgress {
		return kitchen.TicketFired
	}
	return s
}

// syncTickets brings station_tickets up to the projection: a row for every
// ticket sent, with where it is at its station (ADR-090). Only tickets that
// are new or moved are written, and one the order no longer has is dropped:
// a ticket that went to another party's bill with its dishes (ADR-644) is
// that bill's row now, and left here it would be on the pass, in Done today
// and in its station's figures twice.
//
// The index knows three states, in the kitchen ("fired"), on the pass
// ("ready") and served from it ("collected", ADR-452): a ticket a cook has
// started is still in the kitchen (ADR-175). Which of the two in the
// kitchen it is, the board reads from the order.
func syncTickets(ctx context.Context, q *gen.Queries, orderID, venueID int64, prev, next order.State) error {
	before := make(map[int64]order.Ticket, len(prev.Tickets))
	for _, t := range prev.Tickets {
		before[t.Seq] = t
	}
	for _, t := range prev.Tickets {
		if slices.ContainsFunc(next.Tickets, func(n order.Ticket) bool { return n.Seq == t.Seq }) {
			continue
		}
		if err := q.DeleteStationTicket(ctx, gen.DeleteStationTicketParams{OrderID: orderID, TicketSeq: t.Seq}); err != nil {
			return fmt.Errorf("order %d: dropping ticket %d, which left it: %w", orderID, t.Seq, err)
		}
	}
	for _, t := range next.Tickets {
		status := indexed(t.Status)
		if b, ok := before[t.Seq]; ok && indexed(b.Status) == status && b.ReadyAt.Equal(t.ReadyAt) {
			continue
		}
		// Out of the kitchen with every dish voided: nothing was made, so it is
		// no ticket on the pass, in Done today or in the day's figures. In the
		// kitchen it stays, for the cook to see the cancel (KDS-43, ADR-533).
		// One voided once it was on the pass was made, and is kept as made.
		b, seen := before[t.Seq]
		if status != kitchen.TicketFired && next.NothingToMake(t) && (!seen || indexed(b.Status) == kitchen.TicketFired) {
			if err := q.DeleteStationTicket(ctx, gen.DeleteStationTicketParams{OrderID: orderID, TicketSeq: t.Seq}); err != nil {
				return fmt.Errorf("order %d: dropping ticket %d: %w", orderID, t.Seq, err)
			}
			continue
		}
		err := q.UpsertStationTicket(ctx, gen.UpsertStationTicketParams{
			OrderID: orderID, TicketSeq: t.Seq, VenueID: venueID, Station: t.Station,
			Status: string(status), SentAt: t.At, ReadyAt: nullTime(t.ReadyAt),
		})
		if err != nil {
			return fmt.Errorf("order %d: writing ticket %d: %w", orderID, t.Seq, err)
		}
	}
	return nil
}

// recordShiftCash adds what the events just appended did to the drawer to
// their shift's running cash figures (ADR-378): a cash tender takes its
// amount and tip, a void of a cash tender hands them back, a refund against
// one is refunded. The same counting as shift.CashFromOrders, done as the
// event is written, so reading a shift's cash need not replay the day. With
// no shift open nothing is recorded, as nothing is counted.
func recordShiftCash(ctx context.Context, q *gen.Queries, shiftID int64, next order.State, events []order.Event) error {
	if shiftID == 0 {
		return nil
	}
	var taken, voided, refunded int64
	for _, e := range events {
		switch p := e.Payload.(type) {
		case order.PaymentTendered:
			if p.Method == order.PaymentCash {
				taken += p.Amount.Minor + p.Tip.Minor
			}
		case order.PaymentVoided:
			if t, ok := tenderIn(next, p.PaymentID); ok && t.Method == order.PaymentCash {
				voided += t.Amount.Minor + t.Tip.Minor
			}
		case order.RefundIssued:
			if t, ok := tenderIn(next, p.AgainstPaymentID); ok && t.Method == order.PaymentCash {
				refunded += p.Amount.Minor
			}
		}
	}
	if taken == 0 && voided == 0 && refunded == 0 {
		return nil
	}
	err := q.AddShiftCash(ctx, gen.AddShiftCashParams{
		ShiftID: shiftID, Currency: next.Currency, TakenMinor: taken, VoidedMinor: voided, RefundedMinor: refunded,
		UpdatedAt: next.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("recording shift %d's cash: %w", shiftID, err)
	}
	return nil
}

// tenderIn finds a tender of the state by its id.
func tenderIn(st order.State, id int64) (order.Tender, bool) {
	for _, t := range st.Tenders {
		if t.ID == id {
			return t, true
		}
	}
	return order.Tender{}, false
}

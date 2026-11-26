package order

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/order"
)

// Two parties become one bill (Phase 20 Task 37d, ADR-644, 7, 9 and 13;
// ADR-648). The domain says what each order must be (order/join.go), what
// the two must be to each other and which events tell it (order/joining.go).
// This is the rest: the one transaction over both, what only the database
// shows, and the key that makes a retry the same join.

var (
	// ErrOtherOrder marks a refusal as being about the order that was to
	// join, and not the bill the command was sent to: "T7's order is put
	// aside", where the same refusal unmarked is "this bill is put aside".
	// It wraps the refusal, which errors.Is still finds.
	ErrOtherOrder = errors.New("the order that was to join")

	// ErrJoinPaying means a guest is paying the order that was to join
	// online, now: a payment page is open on it at a provider and the table
	// has not let it go (ADR-644, 9). Joined, the money would land on an
	// order that is over.
	ErrJoinPaying = errors.New("a guest is paying the order online")

	// ErrJoinSaidPaid means a guest at the order that was to join has said
	// they have paid and nobody has answered them (ADR-218). Money may be
	// in the venue's account for that bill alone: joined, the notice would
	// leave the staff's list with its order and the whole party be asked
	// for all of it. Staff look, then join (ADR-649, 3).
	ErrJoinSaidPaid = errors.New("a guest says the order is paid, and nobody has answered")
)

// JoinOrder names the order whose dishes come onto the bill the command is
// sent to, by its public id. That order ends.
type JoinOrder struct {
	Order string `json:"order"`
}

// JoinOrder joins another table's order to this bill: its dishes, tickets,
// tables, guests and notes come onto the bill, and it ends, in one
// transaction over both orders. The result is the bill's.
//
// A refusal about the order that was to join is marked ErrOtherOrder,
// whoever found it: this command, either pair check, or that order's fold.
func (s *Service) JoinOrder(ctx context.Context, meta Meta, orderID int64, cmd JoinOrder) (Result, error) {
	if err := meta.validate(); err != nil {
		return Result{}, err
	}
	cmd.Order = strings.TrimSpace(cmd.Order)
	if cmd.Order == "" {
		return Result{}, fmt.Errorf("%w: no order to join was named", ErrInvalidCommand)
	}
	v, err := loadVenue(ctx, s.db.Queries(), meta.VenueID)
	if err != nil {
		return Result{}, err
	}
	fp, err := fingerprint("join_order", orderID, cmd)
	if err != nil {
		return Result{}, err
	}
	goesID, err := s.Resolve(ctx, meta.VenueID, cmd.Order)
	if errors.Is(err, ErrOrderNotFound) {
		return Result{}, other(err)
	}
	if err != nil {
		return Result{}, err
	}
	if goesID == orderID {
		return Result{}, fmt.Errorf("%w: an order cannot join its own bill", ErrInvalidCommand)
	}

	var (
		prior  *priorResult
		bill   string
		went   string
		queued int
	)
	// The order that goes is written first: its tables are free of it by the
	// time the bill takes them.
	gone, stays, err := s.db.AppendPair(ctx, goesID, orderID, v.Taxes, func(ctx context.Context, goes, stay *db.OrderTx) ([]order.Event, []order.Event, error) {
		q := stay.Queries()
		inside, err := loadVenue(ctx, q, meta.VenueID)
		if err != nil {
			return nil, nil, err
		}
		v = inside
		// Decide can run more than once, so everything it sets is reset.
		prior, bill, went, queued = nil, stay.PublicID, goes.PublicID, 0
		at := s.clock.Now().UTC()
		if stay.VenueID != meta.VenueID {
			return nil, nil, fmt.Errorf("%w: %d", ErrOrderNotFound, orderID)
		}
		if goes.VenueID != meta.VenueID {
			return nil, nil, other(fmt.Errorf("%w: %q", ErrOrderNotFound, cmd.Order))
		}
		// The key before anything is judged: a retry of a join whose answer
		// was lost finds the order that went closed, and is answered from
		// its key all the same.
		if p, err := findPrior(ctx, q, meta, fp); err != nil || p != nil {
			prior = p
			return nil, nil, err
		}
		if err := order.CheckJoin(stay.State, goes.State); err != nil {
			return nil, nil, other(err)
		}
		if err := notPayingOnline(ctx, q, goes.OrderID); err != nil {
			return nil, nil, err
		}
		if err := nobodySaidPaid(ctx, q, goes.OrderID); err != nil {
			return nil, nil, err
		}
		j := order.Join(stay.State, goes.State,
			order.JoinRef{Order: stay.PublicID, Number: stay.State.Number},
			order.JoinRef{Order: goes.PublicID, Number: goes.State.Number})

		first := stay.State.LastSeq + 1
		if err := saveKey(ctx, q, meta, fp, stay.OrderID, first, first+int64(len(j.OnBill))-1, at); err != nil {
			return nil, nil, err
		}
		// What the bill's events print: a note that came with the order is
		// told to the stations holding the bill's own tickets, as any note
		// is. A carried ticket prints nothing here (ADR-647, 7).
		for _, tx := range []*db.OrderTx{goes, stay} {
			tx.OnAppended(func(ctx context.Context, q *gen.Queries, next order.State, appended []order.Event) error {
				n, err := s.plan(ctx, q, tx, v, next, appended, at)
				queued += n
				if err != nil || tx != goes {
					return err
				}
				// The phones of the party that went follow it to the bill, in
				// the transaction that ends their order (ADR-644, 15). A close
				// ends a sitting's sessions; this is no close.
				return followBill(ctx, q, goes.OrderID, stay.OrderID)
			})
		}
		return stamp([]order.Payload{j.OnGoes}, meta, at), stamp(j.OnBill, meta, at), nil
	})
	if err != nil {
		return Result{}, whose(err, orderID, cmd.Order)
	}
	if prior != nil {
		return s.replay(ctx, v, *prior)
	}
	if queued > 0 {
		s.prints.Wake()
	}
	// The order that went first, so a screen that held it hears it is over
	// before the bill it should turn to changes.
	s.publish(ctx, meta.VenueID, Result{OrderID: goesID, PublicID: went, State: gone.State, Events: gone.Events})
	res := Result{OrderID: orderID, PublicID: bill, State: stays.State, Events: stays.Events}
	s.publish(ctx, meta.VenueID, res)
	return res, nil
}

// followBill binds the guest sessions of an order that has joined a bill to
// that bill. A session is good while the ticket open at its table is the
// one it is bound to (GuestSession), and the ticket at the tables of the
// order that went is the bill now: unmoved, each phone would be a stranger
// at its own table, asked to be let in again in the middle of its meal.
//
// No "says paid" notice is open on the order that went: one stops the join
// (nobodySaidPaid).
func followBill(ctx context.Context, q *gen.Queries, goesID, billID int64) error {
	err := q.MoveGuestSessionsToOrder(ctx, gen.MoveGuestSessionsToOrderParams{
		ToOrder: sql.NullInt64{Int64: billID, Valid: true}, FromOrder: sql.NullInt64{Int64: goesID, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("moving order %d's guest sessions to order %d: %w", goesID, billID, err)
	}
	return nil
}

// nobodySaidPaid refuses the order that was to join while a guest's "I have
// paid" on it waits for staff.
func nobodySaidPaid(ctx context.Context, q *gen.Queries, orderID int64) error {
	_, err := q.OpenPaidNoticeForOrder(ctx, orderID)
	if isNoRows(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reading the paid notice of order %d: %w", orderID, err)
	}
	return other(ErrJoinSaidPaid)
}

// other marks a refusal as the order's that was to join.
func other(err error) error {
	return fmt.Errorf("%w: %w", ErrOtherOrder, err)
}

// whose turns what the store said of a pair into what the command says:
// an order it could not find is not found, and a refusal by the fold of the
// order that was to join (the first of the pair) is marked as that order's.
// Anything else the first order's write met, no shift open or a database
// that failed, is nobody's order's and is passed on as it is.
func whose(err error, billID int64, joining string) error {
	var pair *db.PairError
	if !errors.As(err, &pair) {
		return err
	}
	if errors.Is(pair.Err, db.ErrOrderNotFound) {
		if pair.Second {
			return fmt.Errorf("%w: %d", ErrOrderNotFound, billID)
		}
		return other(fmt.Errorf("%w: %q", ErrOrderNotFound, joining))
	}
	var refused *order.ProjectionError
	if !pair.Second && errors.As(pair.Err, &refused) {
		return other(pair.Err)
	}
	return pair.Err
}

// notPayingOnline refuses the order that was to join while a guest has a
// payment page open on it. It reads in the join's transaction, the one
// writer: a charge is saved in a transaction of its own against the order's
// seq as it read it (charges.ErrBillMoved), so none can be saved between
// this and the order ending, and none after.
func notPayingOnline(ctx context.Context, q *gen.Queries, orderID int64) error {
	n, err := q.OpenChargesOnOrder(ctx, sql.NullInt64{Int64: orderID, Valid: true})
	if err != nil {
		return fmt.Errorf("reading the payments on their way to order %d: %w", orderID, err)
	}
	if n > 0 {
		return other(ErrJoinPaying)
	}
	return nil
}

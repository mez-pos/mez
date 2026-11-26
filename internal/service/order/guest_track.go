package order

import (
	"context"
	"fmt"

	"github.com/mez-pos/mez/internal/domain/order"
)

// TrackRound reads a guest's round as it stands, and for one that was sent,
// how far it has come in the kitchen (phase 11, Task 5a, ADR-236).
//
// The progress is the order's own projection, read off the tickets the
// round's lines were sent on: it moves when a cook starts a ticket or bumps
// it, and at no other time. The lines are the round's own, found by where
// they begin on the ticket, so what a waiter or another guest at the table
// ordered has no part in it.
//
// A round is tracked by the table it was placed at. Asked from another table
// it is ErrRoundNotFound, as one that is not there is: a table's code says
// nothing of another table's orders. A round that is waiting, declined or
// unpaid has no progress, and neither has one sent before rounds knew their
// lines.
func (s *Service) TrackRound(ctx context.Context, venueID, tableID int64, publicID string) (Round, error) {
	row, err := s.db.Queries().GuestRoundByPublicID(ctx, publicID)
	if isNoRows(err) || (err == nil && (row.VenueID != venueID || row.TableID != tableID)) {
		return Round{}, fmt.Errorf("%w: %q at table %d", ErrRoundNotFound, publicID, tableID)
	}
	if err != nil {
		return Round{}, fmt.Errorf("reading round %q: %w", publicID, err)
	}
	round, err := heldRoundOf(row)
	if err != nil {
		return Round{}, err
	}
	if round.Status == RoundSent {
		round.Bill = row.OrderPublicID
		// A phone let in by this round with no session of its own is told
		// the one made for it, until it presents it (ADR-262).
		if round.Session, err = s.handedSession(ctx, row.ID); err != nil {
			return Round{}, err
		}
	}
	if round.Status != RoundSent {
		return round, nil
	}
	// The ticket may be closed by now: its events are still there to read,
	// a round that was ready stays ready, and a bill that was paid stays paid.
	res, err := s.Order(ctx, venueID, round.OrderID)
	if err != nil {
		return Round{}, fmt.Errorf("reading the ticket of round %q: %w", publicID, err)
	}
	var ids []int64
	if row.FirstSeq.Valid {
		ids = make([]int64, len(round.Lines))
		for i := range ids {
			ids[i] = row.FirstSeq.Int64 + int64(i)
		}
	}
	// The ticket may have joined another party's bill since (ADR-644): the
	// round's dishes are that bill's lines now, and it is that bill the
	// phone reads and pays.
	if res, ids, err = s.whereItWent(ctx, venueID, res, ids); err != nil {
		return Round{}, fmt.Errorf("following the ticket of round %q to its bill: %w", publicID, err)
	}
	round.Bill = res.PublicID
	round.BillPaid = billPaid(res.State.Totals)
	if row.FirstSeq.Valid {
		round.Progress = res.State.Progress(ids)
	}
	return round, nil
}

// maxJoinHops bounds how far a round is followed from bill to bill. A party
// joins another once or twice in a sitting; a chain longer than this is a
// fault in the data, and the round is read where the chain was left.
const maxJoinHops = 8

// whereItWent follows an order that joined another's bill to that bill, and
// one that joined on from there, with the ids of lines given as the bill
// names them: each carried line remembers the order and line it came from.
// A dish voided before a join stayed behind and has no line on the bill. An
// order that joined nothing is answered as it is.
func (s *Service) whereItWent(ctx context.Context, venueID int64, res Result, ids []int64) (Result, []int64, error) {
	for range maxJoinHops {
		if res.State.JoinedInto == nil {
			break
		}
		billID, err := s.Resolve(ctx, venueID, res.State.JoinedInto.Order)
		if err != nil {
			return Result{}, nil, err
		}
		bill, err := s.Order(ctx, venueID, billID)
		if err != nil {
			return Result{}, nil, err
		}
		var onBill []int64
		for _, id := range ids {
			for _, l := range bill.State.Lines {
				if l.CarriedFrom == (order.CarriedFrom{Order: res.PublicID, Line: id}) {
					onBill = append(onBill, l.ID)
					break
				}
			}
		}
		res, ids = bill, onBill
	}
	return res, ids, nil
}

// billPaid says a bill is paid: something is on it, and nothing is left. A
// ticket with nothing on it, every line voided, is not a bill paid.
func billPaid(t order.Totals) bool {
	return t.Total.Minor > 0 && t.BalanceDue.Minor <= 0
}

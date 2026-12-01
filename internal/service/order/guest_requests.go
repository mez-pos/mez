package order

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// A guest's request, answered (phase 11, Task 4b1, ADR-211). A round placed
// at a table with no ticket waits until a member of staff accepts or declines
// it. Each request is answered on its own: accepting one says someone is at
// the table, and it does not say every phone that asked is theirs.
//
// A request lasts as long as the shift it was made in. Nothing ends it at
// the close; one from a shift before is simply no longer listed, counted or
// acceptable.

var (
	// ErrRoundNotFound means no request with that id at the caller's venue.
	ErrRoundNotFound = errors.New("no such request")

	// ErrRoundDecided means the request was already answered the other way:
	// accepted when this would decline it, or declined when this would
	// accept it.
	ErrRoundDecided = errors.New("the request was already answered")

	// ErrRoundLapsed means the request was made in a shift that has closed.
	ErrRoundLapsed = errors.New("the request is from a shift that has closed")

	// ErrBillNotOpen means staff named a bill for a request that is not
	// open at its table now: closed, moved or joined away since the till
	// read it (ADR-727, 2). The till reads the request again.
	ErrBillNotOpen = errors.New("that bill is not open at the table")
)

// errRoundRaced unwinds an accept that found the request answered by
// someone else between the read and the write.
var errRoundRaced = errors.New("the request was answered by someone else first")

// Request is a round waiting for an answer, as staff see it. JoinsOpenTicket
// is true when the table has a ticket open: the phone is not of that party
// yet, and accepting it lets the phone onto the ticket (ADR-262). Joins is
// the bills open at the table it could join, the oldest first, so staff are
// told which (ADR-727); accepting joins the oldest.
type Request struct {
	Round
	TableName       string
	PlacedAt        time.Time
	JoinsOpenTicket bool
	Joins           []JoinableBill
}

// JoinableBill is a bill open at a table that a phone's request could join
// (ADR-727): which it is, the trading day it was opened on, whether that is
// before the venue's current one (a bill left open, which a close carries),
// and what it comes to.
type JoinableBill struct {
	PublicID   string
	Number     int64
	TradingDay string
	EarlierDay bool
	Total      money.Amount
	BalanceDue money.Amount
}

// AcceptRequest is a request answered yes (EC-11, ADR-579). Covers is how
// many are sitting down, asked of staff when the request opens the table's
// ticket: a table opened from a phone had none, so the Z-report's covers and
// anything per guest left it out, and guests are on order.opened alone, with
// nothing to change them after. For a request onto a ticket already open it
// is not used: the party's own count stands. Zero is a till from before,
// which never asked.
//
// Order and NewBill say which bill the request goes on (ADR-727, 2): Order
// is one of the bills open at its table, by its public id; NewBill is a bill
// of its own, opened at the table as a second party (ADR-578) with Covers
// as its guests. Neither is the table's ticket, the oldest open there, as
// before; both is refused.
type AcceptRequest struct {
	Covers  int64  `json:"covers,omitempty"`
	Order   string `json:"order,omitempty"`
	NewBill bool   `json:"new_bill,omitempty"`
}

// Decision is a request once answered. OrderPublicID is the ticket its
// lines went onto, empty for one declined. Replayed is true when it had
// been answered this way already and nothing was written.
type Decision struct {
	Round         Round
	OrderPublicID string
	Replayed      bool
}

// WaitingRounds is the requests the venue has still to answer, oldest
// first. With no shift open there are none.
func (s *Service) WaitingRounds(ctx context.Context, venueID int64) ([]Request, error) {
	q := s.db.Queries()
	since, err := takingRequestsSince(ctx, q, venueID)
	if errors.Is(err, shift.ErrNoOpenShift) {
		return []Request{}, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := q.WaitingGuestRounds(ctx, gen.WaitingGuestRoundsParams{VenueID: venueID, Since: since})
	if err != nil {
		return nil, fmt.Errorf("listing the requests of venue %d: %w", venueID, err)
	}
	out := make([]Request, len(rows))
	bills := map[int64][]JoinableBill{}
	today, unnamed := "", false
	for i, r := range rows {
		lines, notes, err := decodeRound(r.PublicID, r.Lines, r.Notes)
		if err != nil {
			return nil, err
		}
		out[i] = Request{
			Round: Round{
				PublicID: r.PublicID, Status: RoundWaiting, TableID: r.TableID, Lines: lines, Notes: notes,
				Subtotal: money.Amount{Minor: r.SubtotalMinor, Currency: r.Currency},
			},
			TableName: r.TableName, PlacedAt: r.CreatedAt.UTC(), JoinsOpenTicket: r.JoinsOpenTicket == 1,
		}
		if r.JoinsOpenTicket != 1 || unnamed {
			continue
		}
		if today == "" {
			if today, err = s.tradingDayNow(ctx, q, venueID); err != nil {
				// The requests are still answered: worded as before, naming no bill.
				s.log.Error("the venue's trading day could not be read; requests name no bill", "venue_id", venueID, "error", err)
				unnamed = true
				continue
			}
		}
		joins, read := bills[r.TableID]
		if !read {
			if joins, err = s.openBillsAt(ctx, q, venueID, r.TableID, today); err != nil {
				return nil, err
			}
			bills[r.TableID] = joins
		}
		out[i].Joins = joins
	}
	return out, nil
}

// openBillsAt is the bills open at a table that a request there could join,
// the oldest first, each as staff are told it (ADR-727). The first is the one
// Accept joins, so the list is whole or not given: a bill that will not
// project is said in the log and the table's bills are named not at all,
// the request then worded as before, rather than naming another as the one
// Accept takes. It is still answered.
func (s *Service) openBillsAt(ctx context.Context, q *gen.Queries, venueID, tableID int64, today string) ([]JoinableBill, error) {
	rows, err := q.OpenBillsAtTable(ctx, gen.OpenBillsAtTableParams{TableID: tableID, VenueID: venueID})
	if err != nil {
		return nil, fmt.Errorf("reading the bills open at table %d: %w", tableID, err)
	}
	out := make([]JoinableBill, 0, len(rows))
	for _, b := range rows {
		res, err := s.Order(ctx, venueID, b.ID)
		if err != nil {
			s.log.Error("a bill open at a table could not be read; its requests name no bill", "venue_id", venueID, "table_id", tableID, "order_id", b.ID, "error", err)
			return nil, nil
		}
		out = append(out, JoinableBill{
			PublicID: b.PublicID, Number: b.DayNumber, TradingDay: b.TradingDay,
			// A bill from before daily numbers has no day, and is older than any that has one.
			EarlierDay: b.TradingDay < today,
			Total:      res.State.Totals.Total, BalanceDue: res.State.Totals.BalanceDue,
		})
	}
	return out, nil
}

// tradingDayNow is the venue's trading day at this moment, "2026-11-17".
// A day start that cannot be read is the default's, as numbering an order
// takes it.
func (s *Service) tradingDayNow(ctx context.Context, q *gen.Queries, venueID int64) (string, error) {
	v, err := loadVenue(ctx, q, venueID)
	if err != nil {
		return "", err
	}
	dayStart, err := dayStartOf(ctx, q, venueID)
	if errors.Is(err, ErrVenueConfig) {
		dayStart, err = shift.DefaultDayStart, nil
	}
	if err != nil {
		return "", err
	}
	day, err := shift.TradingDay(s.clock.Now(), v.Location, dayStart)
	if err != nil {
		return "", fmt.Errorf("the trading day of venue %d: %w", venueID, err)
	}
	return day, nil
}

// AcceptRound puts a waiting request's lines on the table's ticket, opening
// one if there is none, and sends them to the kitchen. The lines are the
// ones priced when the guest asked, not rung up again.
//
// The ticket is opened and the lines appended in two commands. If the second
// never happens the table is left seated with an empty ticket and the request
// still waiting, and accepting it again finishes the job on that ticket.
//
// The events are the accepting staff member's: they are who let the order
// into the kitchen, and the timeline should name a person.
func (s *Service) AcceptRound(ctx context.Context, meta Meta, publicID string, how AcceptRequest) (Decision, error) {
	if how.Covers < 0 {
		return Decision{}, fmt.Errorf("%w: covers must not be negative", ErrInvalidCommand)
	}
	// One at a time: the look for the table's ticket and the opening of one
	// are two steps, and this process is the only writer there is.
	s.accepting.Lock()
	defer s.accepting.Unlock()

	staff, row, err := s.deciding(ctx, meta, publicID)
	if err != nil {
		return Decision{}, err
	}
	switch RoundStatus(row.Status) {
	case RoundSent:
		return decided(row, true)
	case RoundDeclined:
		return Decision{}, fmt.Errorf("%w: %s was declined", ErrRoundDecided, publicID)
	}
	since, err := takingRequestsSince(ctx, s.db.Queries(), meta.VenueID)
	if err != nil {
		return Decision{}, err
	}
	if row.CreatedAt.Before(since) {
		return Decision{}, fmt.Errorf("%w: %s", ErrRoundLapsed, publicID)
	}
	lines, notes, err := decodeRound(row.PublicID, row.Lines, row.Notes)
	if err != nil {
		return Decision{}, err
	}
	// Drawn now, and used only if the round's phone has no session the
	// ticket can bind (ADR-262).
	fresh, err := drawSession()
	if err != nil {
		return Decision{}, err
	}

	for range maxRoundAttempts {
		orderID, err := s.acceptedOnto(ctx, staff, row.TableID, publicID, how)
		if errors.Is(err, errTableChanged) {
			continue
		}
		if err != nil {
			return Decision{}, err
		}
		_, err = s.run(ctx, staff, orderID, "accept_round", publicID, func(ctx context.Context, tx *db.OrderTx, _ venue, at time.Time) ([]order.Payload, error) {
			if tx.State.Status == order.StatusClosed || !slices.Contains(tx.State.Tables(), row.TableID) {
				return nil, errTableChanged
			}
			n, err := tx.Queries().DecideGuestRound(ctx, gen.DecideGuestRoundParams{
				Status: string(RoundSent), OrderID: sql.NullInt64{Int64: tx.OrderID, Valid: true},
				DecidedAt: sql.NullTime{Time: at, Valid: true}, DecidedBy: sql.NullInt64{Int64: staff.ActorID, Valid: true},
				FirstSeq: sql.NullInt64{Int64: tx.State.LastSeq + 1, Valid: true},
				ID:       row.ID, VenueID: meta.VenueID,
			})
			if err != nil {
				return nil, fmt.Errorf("accepting request %s: %w", publicID, err)
			}
			if n != 1 {
				return nil, errRoundRaced
			}
			// Accepting the round lets its phone into the sitting.
			if err := seatSession(ctx, tx.Queries(), meta.VenueID, row.TableID, row.ID, row.SessionID, tx.OrderID, fresh, at); err != nil {
				return nil, err
			}
			if err := tx.Queries().BumpFloorVersion(ctx, meta.VenueID); err != nil {
				return nil, fmt.Errorf("accepting request %s: %w", publicID, err)
			}
			return roundPayloads(lines, notes, tx.State.LastSeq+1), nil
		})
		switch {
		case errors.Is(err, errTableChanged):
			continue
		case errors.Is(err, errRoundRaced):
			// Another till answered it. Accepted there is accepted here.
			again, rerr := s.round(ctx, meta.VenueID, publicID)
			if rerr != nil {
				return Decision{}, rerr
			}
			if RoundStatus(again.Status) == RoundSent {
				return decided(again, true)
			}
			return Decision{}, fmt.Errorf("%w: %s was declined", ErrRoundDecided, publicID)
		case err != nil:
			return Decision{}, busy(err)
		}
		s.onChange(meta.VenueID)
		after, err := s.round(ctx, meta.VenueID, publicID)
		if err != nil {
			return Decision{}, err
		}
		return decided(after, false)
	}
	return Decision{}, fmt.Errorf("accepting request %s: table %d kept changing", publicID, row.TableID)
}

// acceptedOnto is the bill staff put a request on (ADR-727, 2): the one they
// name, which must be open at the table now; a bill of its own, opened as a
// second party at the table under a key of the round's, so an accept tried
// again opens it once; or, naming neither, the table's ticket as before. A
// new bill at a table joined to a party's bill is refused as a second party
// there is (ADR-578).
func (s *Service) acceptedOnto(ctx context.Context, staff Meta, tableID int64, roundID string, how AcceptRequest) (int64, error) {
	switch {
	case how.NewBill && how.Order != "":
		return 0, fmt.Errorf("%w: a request goes on one bill: name one, or a new bill", ErrInvalidCommand)
	case how.Order != "":
		bills, err := s.db.Queries().OpenBillsAtTable(ctx, gen.OpenBillsAtTableParams{TableID: tableID, VenueID: staff.VenueID})
		if err != nil {
			return 0, fmt.Errorf("reading the bills open at table %d: %w", tableID, err)
		}
		for _, b := range bills {
			if b.PublicID == how.Order {
				return b.ID, nil
			}
		}
		return 0, fmt.Errorf("%w: %s at table %d", ErrBillNotOpen, how.Order, tableID)
	case how.NewBill:
		own := staff
		own.IdempotencyKey = NewBillKeyPrefix + roundID
		opened, err := s.Open(ctx, own, OpenOrder{Channel: order.ChannelQRTable, TableID: tableID, Covers: how.Covers, AnotherParty: true})
		if err != nil {
			return 0, err
		}
		return opened.OrderID, nil
	}
	return s.ticketAt(ctx, staff, tableID, how.Covers)
}

// ticketAt is the ticket open at a table, opened now if there is none: a
// guest's own, on the qr_table channel, by the staff member accepting, with
// the guests they counted (none when nobody was asked).
func (s *Service) ticketAt(ctx context.Context, staff Meta, tableID, covers int64) (int64, error) {
	orderID, err := s.db.Queries().UnclosedOrderAtTable(ctx, gen.UnclosedOrderAtTableParams{TableID: tableID, VenueID: staff.VenueID})
	if err == nil {
		return orderID, nil
	}
	if !isNoRows(err) {
		return 0, fmt.Errorf("reading the ticket at table %d: %w", tableID, err)
	}
	opened, err := s.Open(ctx, staff, OpenOrder{Channel: order.ChannelQRTable, TableID: tableID, Covers: covers})
	if errors.Is(err, ErrTableTaken) {
		// Seated at a till between the look and the open (EC-10, ADR-578):
		// the round goes onto that party's ticket, as it would have a moment
		// later, rather than onto a second one at the table. Gone again by
		// the look, the caller looks once more.
		orderID, err := s.ticketOf(ctx, s.db.Queries(), staff.VenueID, tableID)
		if isNoRows(err) {
			return 0, errTableChanged
		}
		return orderID, err
	}
	if err != nil {
		return 0, err
	}
	return opened.OrderID, nil
}

// DeclineRound turns a waiting request down. Nothing was ever an order, so
// nothing is voided: the request is marked, with who and when.
func (s *Service) DeclineRound(ctx context.Context, meta Meta, publicID string) (Decision, error) {
	staff, row, err := s.deciding(ctx, meta, publicID)
	if err != nil {
		return Decision{}, err
	}
	if RoundStatus(row.Status) == RoundDeclined {
		return decided(row, true)
	}
	at := s.clock.Now().UTC()
	var changed int64
	err = s.db.WriteTx(ctx, func(q *gen.Queries) error {
		n, err := q.DecideGuestRound(ctx, gen.DecideGuestRoundParams{
			Status:    string(RoundDeclined),
			DecidedAt: sql.NullTime{Time: at, Valid: true}, DecidedBy: sql.NullInt64{Int64: staff.ActorID, Valid: true},
			ID: row.ID, VenueID: meta.VenueID,
		})
		if err != nil {
			return fmt.Errorf("declining request %s: %w", publicID, err)
		}
		if changed = n; n != 1 {
			return nil
		}
		return q.BumpFloorVersion(ctx, meta.VenueID)
	})
	if err != nil {
		return Decision{}, err
	}
	after, err := s.round(ctx, meta.VenueID, publicID)
	if err != nil {
		return Decision{}, err
	}
	if RoundStatus(after.Status) != RoundDeclined {
		return Decision{}, fmt.Errorf("%w: %s was accepted", ErrRoundDecided, publicID)
	}
	if changed == 1 {
		s.onChange(meta.VenueID)
	}
	return decided(after, changed != 1)
}

// deciding checks who is answering and reads the request. Only a member of
// staff answers one: the answer names them.
func (s *Service) deciding(ctx context.Context, meta Meta, publicID string) (Meta, gen.GuestRoundByPublicIDRow, error) {
	if err := meta.validate(); err != nil {
		return Meta{}, gen.GuestRoundByPublicIDRow{}, err
	}
	if meta.ActorID < 1 {
		return Meta{}, gen.GuestRoundByPublicIDRow{}, fmt.Errorf("%w: a request is answered by a member of staff", ErrInvalidCommand)
	}
	row, err := s.round(ctx, meta.VenueID, publicID)
	// One click answers a request and may open a ticket and append to it,
	// so no one of those commands may carry the request's key.
	staff := meta
	staff.IdempotencyKey = ""
	return staff, row, err
}

// round reads a request, if it is at the caller's venue.
func (s *Service) round(ctx context.Context, venueID int64, publicID string) (gen.GuestRoundByPublicIDRow, error) {
	row, err := s.db.Queries().GuestRoundByPublicID(ctx, publicID)
	// A round waiting to be paid is not a request: there is nothing for
	// staff to accept or decline, and to them it is not there.
	if isNoRows(err) || (err == nil && (row.VenueID != venueID || row.Prepay == 1)) {
		return gen.GuestRoundByPublicIDRow{}, fmt.Errorf("%w: %q", ErrRoundNotFound, publicID)
	}
	if err != nil {
		return gen.GuestRoundByPublicIDRow{}, fmt.Errorf("reading request %q: %w", publicID, err)
	}
	return row, nil
}

func decided(row gen.GuestRoundByPublicIDRow, replayed bool) (Decision, error) {
	lines, notes, err := decodeRound(row.PublicID, row.Lines, row.Notes)
	if err != nil {
		return Decision{}, err
	}
	return Decision{
		Round: Round{
			PublicID: row.PublicID, Status: RoundStatus(row.Status), TableID: row.TableID, OrderID: row.OrderID.Int64,
			Lines: lines, Notes: notes, Subtotal: money.Amount{Minor: row.SubtotalMinor, Currency: row.Currency},
		},
		OrderPublicID: row.OrderPublicID, Replayed: replayed,
	}, nil
}

// decodeRound is a stored round's lines and what the guest wrote on them.
func decodeRound(publicID, encoded, notes string) ([]order.LineAdded, RoundNotes, error) {
	var lines []order.LineAdded
	if err := json.Unmarshal([]byte(encoded), &lines); err != nil {
		return nil, RoundNotes{}, fmt.Errorf("decoding round %s: %w", publicID, err)
	}
	n, err := decodeNotes(publicID, notes, len(lines))
	if err != nil {
		return nil, RoundNotes{}, err
	}
	return lines, n, nil
}

package order

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/device/printq"
	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/printjob"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// The kitchen's side of an order (phase 08, Task 4, ADR-090): a station's
// tickets on the display, bumped to the pass and recalled.

// RecallWindow is how long a bumped ticket stays on the board to be
// recalled. After it, a bump is final as far as the display is concerned.
const RecallWindow = 30 * time.Minute

// maxBoard caps a station's board: a station with more tickets than this in
// the kitchen at once has a problem a longer list will not solve.
const maxBoard = 100

// maxDayTickets caps the tickets a station's day is added up from.
const maxDayTickets = 2000

// maxComing is how many held courses a board lists: the next five (D10).
const maxComing = 5

// BumpTicket names a ticket on an order: the seq of its ticket.sent.
type BumpTicket struct {
	TicketSeq int64 `json:"ticket_seq"`
}

// Bump puts a ticket on the pass: ready.
func (s *Service) Bump(ctx context.Context, meta Meta, orderID int64, cmd BumpTicket) (Result, error) {
	return s.run(ctx, meta, orderID, "bump", cmd, func(_ context.Context, tx *db.OrderTx, _ venue, _ time.Time) ([]order.Payload, error) {
		station, err := stationOfTicket(tx.State, cmd.TicketSeq)
		if err != nil {
			return nil, err
		}
		return []order.Payload{order.TicketBumped{TicketSeq: cmd.TicketSeq, Station: station}}, nil
	})
}

// ClearTicket takes a ticket whose every dish was voided off its station's
// board: to the pass and off it in the one command, so the pass never shows
// a runner a ticket with nothing on it (KDS-43, ADR-533). The board keeps it,
// calm, until a cook clears it, so the cancel is seen before it goes. One with
// a dish still to make is refused: Ready is its move.
func (s *Service) ClearTicket(ctx context.Context, meta Meta, orderID int64, cmd BumpTicket) (Result, error) {
	return s.run(ctx, meta, orderID, "clear", cmd, func(_ context.Context, tx *db.OrderTx, _ venue, _ time.Time) ([]order.Payload, error) {
		i := slices.IndexFunc(tx.State.Tickets, func(t order.Ticket) bool { return t.Seq == cmd.TicketSeq })
		if i < 0 {
			return nil, fmt.Errorf("%w: ticket %d", ErrInvalidCommand, cmd.TicketSeq)
		}
		t := tx.State.Tickets[i]
		if !tx.State.NothingToMake(t) {
			return nil, fmt.Errorf("%w: ticket %d still has a dish to make", ErrInvalidCommand, t.Seq)
		}
		var out []order.Payload
		if t.Status != kitchen.TicketReady {
			out = append(out, order.TicketBumped{TicketSeq: t.Seq, Station: t.Station})
		}
		return append(out, order.TicketServed{TicketSeq: t.Seq, Station: t.Station, Served: true}), nil
	})
}

// Start marks a ticket as picked up by a cook: in progress (ADR-175).
func (s *Service) Start(ctx context.Context, meta Meta, orderID int64, cmd BumpTicket) (Result, error) {
	return s.run(ctx, meta, orderID, "start", cmd, func(_ context.Context, tx *db.OrderTx, _ venue, _ time.Time) ([]order.Payload, error) {
		station, err := stationOfTicket(tx.State, cmd.TicketSeq)
		if err != nil {
			return nil, err
		}
		return []order.Payload{order.TicketStarted{TicketSeq: cmd.TicketSeq, Station: station}}, nil
	})
}

// ReprintTicket prints a sent ticket again at its station on asking (Phase
// 19 Task 16a3, ADR-467), headed REPRINT so it is not made twice. It is
// only paper: where the station has no printer, working from its display,
// it is refused and nothing is recorded, as a bill is (PrintBill). Each
// press is another copy; a replay of one press prints nothing more.
func (s *Service) ReprintTicket(ctx context.Context, meta Meta, orderID int64, cmd BumpTicket) (Result, error) {
	return s.run(ctx, meta, orderID, "reprint_ticket", cmd, func(ctx context.Context, tx *db.OrderTx, _ venue, _ time.Time) ([]order.Payload, error) {
		station, err := stationOfTicket(tx.State, cmd.TicketSeq)
		if err != nil {
			return nil, err
		}
		route, err := printq.RouteFor(ctx, tx.Queries(), meta.VenueID, printjob.Kitchen, station)
		if err != nil {
			return nil, err
		}
		if route.PrinterID == 0 {
			return nil, printq.ErrStillNoPrinter
		}
		return []order.Payload{order.TicketReprinted{TicketSeq: cmd.TicketSeq, Station: station}}, nil
	})
}

// LineDone marks one dish on a ticket made, or not after all (ADR-449).
type LineDone struct {
	Unit      int64 `json:"unit,omitempty"`
	TicketSeq int64 `json:"ticket_seq"`
	LineID    int64 `json:"line_id"`
	Done      bool  `json:"done"`
}

// MarkLine says one dish on a ticket is made ahead of the ticket, or takes
// that back: the waiter sees it Ready, and the board marks it done. At a
// station that readies its tickets with their dishes (ADR-451), the last
// dish puts the ticket on the pass in the same command: one transaction,
// so no screen sees every dish done on a ticket still being made.
func (s *Service) MarkLine(ctx context.Context, meta Meta, orderID int64, cmd LineDone) (Result, error) {
	return s.run(ctx, meta, orderID, "line_done", cmd, func(ctx context.Context, tx *db.OrderTx, _ venue, _ time.Time) ([]order.Payload, error) {
		station, err := stationOfTicket(tx.State, cmd.TicketSeq)
		if err != nil {
			return nil, err
		}
		out := []order.Payload{order.TicketLineDone{TicketSeq: cmd.TicketSeq, Station: station, LineID: cmd.LineID, Done: cmd.Done, Unit: cmd.Unit}}
		if cmd.Unit != 0 {
			for _, l := range tx.State.Lines {
				if l.ID == cmd.LineID && int64(len(l.DoneUnits))+1 != l.Qty {
					return out, nil
				}
			}
		}
		if !cmd.Done || !tx.State.LastDish(cmd.TicketSeq, cmd.LineID) {
			return out, nil
		}
		set, err := stationSettings(ctx, tx.Queries(), tx.VenueID, station)
		if err != nil {
			return nil, err
		}
		if set.ReadyWhenDone {
			out = append(out, order.TicketBumped{TicketSeq: cmd.TicketSeq, Station: station})
		}
		return out, nil
	})
}

// ServeTickets names the tickets a Served takes from the pass, or its Undo
// puts back (ADR-452): the expo serves a table, every station's tickets at
// once, and names them, so a ticket bumped a second before the tap, which
// the expo has not seen, is not served unseen; an Undo puts back what its
// Served took, and no more.
type ServeTickets struct {
	TicketSeqs []int64 `json:"ticket_seqs"`
}

// Serve takes an order's tickets from the pass to the guest, every station's
// in one command: the pass is cleared everywhere at once (ADR-452).
func (s *Service) Serve(ctx context.Context, meta Meta, orderID int64, cmd ServeTickets) (Result, error) {
	return s.run(ctx, meta, orderID, "serve", cmd, func(_ context.Context, tx *db.OrderTx, _ venue, _ time.Time) ([]order.Payload, error) {
		if len(cmd.TicketSeqs) == 0 {
			return nil, fmt.Errorf("%w: name the tickets to serve", ErrInvalidCommand)
		}
		return served(tx.State, cmd.TicketSeqs, true)
	})
}

// Unserve puts served tickets back on the pass: a Served tapped by mistake.
func (s *Service) Unserve(ctx context.Context, meta Meta, orderID int64, cmd ServeTickets) (Result, error) {
	return s.run(ctx, meta, orderID, "unserve", cmd, func(_ context.Context, tx *db.OrderTx, _ venue, _ time.Time) ([]order.Payload, error) {
		if len(cmd.TicketSeqs) == 0 {
			return nil, fmt.Errorf("%w: name the tickets to put back on the pass", ErrInvalidCommand)
		}
		return served(tx.State, cmd.TicketSeqs, false)
	})
}

// served is a ticket.served for each ticket named, once each, at its station.
func served(s order.State, seqs []int64, yes bool) ([]order.Payload, error) {
	out := make([]order.Payload, 0, len(seqs))
	seen := make(map[int64]bool, len(seqs))
	for _, seq := range seqs {
		if seen[seq] {
			return nil, fmt.Errorf("%w: ticket %d is named twice", ErrInvalidCommand, seq)
		}
		seen[seq] = true
		station, err := stationOfTicket(s, seq)
		if err != nil {
			return nil, err
		}
		out = append(out, order.TicketServed{TicketSeq: seq, Station: station, Served: yes})
	}
	return out, nil
}

// Recall puts a bumped ticket back in the kitchen to be made again: new,
// its dishes to make (EK-9, ADR-597). The pass's Recall, Done today's and
// a keyboard's Backspace are this.
func (s *Service) Recall(ctx context.Context, meta Meta, orderID int64, cmd BumpTicket) (Result, error) {
	return s.recall(ctx, meta, orderID, cmd, "recall", true)
}

// UndoReady puts a ticket just marked ready back in the kitchen as it was,
// its dishes done or not as before: the board's Undo for a Ready in its
// first seconds, which then starts it again if it had been started.
func (s *Service) UndoReady(ctx context.Context, meta Meta, orderID int64, cmd BumpTicket) (Result, error) {
	return s.recall(ctx, meta, orderID, cmd, "undo_ready", false)
}

func (s *Service) recall(ctx context.Context, meta Meta, orderID int64, cmd BumpTicket, name string, remake bool) (Result, error) {
	return s.run(ctx, meta, orderID, name, cmd, func(_ context.Context, tx *db.OrderTx, _ venue, _ time.Time) ([]order.Payload, error) {
		station, err := stationOfTicket(tx.State, cmd.TicketSeq)
		if err != nil {
			return nil, err
		}
		return []order.Payload{order.TicketRecalled{TicketSeq: cmd.TicketSeq, Station: station, Remake: remake}}, nil
	})
}

func stationOfTicket(s order.State, seq int64) (string, error) {
	for _, t := range s.Tickets {
		if t.Seq == seq {
			return t.Station, nil
		}
	}
	return "", fmt.Errorf("%w: %d", order.ErrTicketNotFound, seq)
}

// BoardTicket is one ticket on a station's board, with the order it is
// from, projected, for its lines, notes, table and covers.
type BoardTicket struct {
	OrderID  int64
	PublicID string
	Ticket   order.Ticket
	Order    order.State
}

// Board is a station's display: its tickets in the kitchen, oldest first,
// then those bumped within the recall window, and the venue's table names.
type Board struct {
	Tickets []BoardTicket
	Tables  map[int64]string
	// Staff names whoever sent a ticket, by id: everyone who has worked at
	// the venue, so a ticket names its sender whether or not they still
	// work there (ADR-446).
	Staff map[int64]string
	// WarnAfter and LateAfter are the station's (ADR-447): its tickets are
	// Waiting, then Late, this long after they were sent.
	WarnAfter time.Duration
	LateAfter time.Duration
	// Flow is how the station's tickets move (ADR-451): Ready alone on a
	// new one, and a ticket readied with its last dish.
	Flow kitchen.Flow
	// Day is the station's trading day so far (ADR-178).
	Day BoardDay
	// Coming is what the station will be sent when later courses are fired:
	// the first few, from the orders open longest (ADR-181). ComingMore is
	// how many more there are behind them.
	Coming     []ComingCourse
	ComingMore int64
	// Shift is whether the venue is taking orders: with none, nothing comes
	// (EK-8, ADR-594).
	Shift ShiftState
}

// ComingCourse is one course of an open order that a station has not been
// sent yet: the mains behind the starters that have gone.
type ComingCourse struct {
	PublicID string
	Order    order.State
	Course   int64
	LineIDs  []int64
}

// BoardDay is a station's figures for the trading day: how many tickets it
// was sent, how many are still in the kitchen and how many went on the pass,
// and how long from sent to ready, on average and at worst.
type BoardDay struct {
	kitchen.DayStats
	// SlowestDish names the slowest ticket by its first dish, with how many
	// more dishes were on it. Nil until a ticket is ready.
	SlowestDish *SlowDish
}

// SlowDish is the day's slowest ticket as a cook would name it.
type SlowDish struct {
	Name string
	More int64 // the other dishes on the same ticket
	Took time.Duration
}

// stationSettings is a station's minutes and flow, by its code: its code's
// defaults for a station the venue does not have, so a board left on one
// still times.
func stationSettings(ctx context.Context, q *gen.Queries, venueID int64, station string) (kitchen.Settings, error) {
	set, _, err := stationOf(ctx, q, venueID, station)
	return set, err
}

// stationOf is a station's settings and its kind, by its code; found is
// false for a code the venue does not have, whose settings are its code's.
func stationOf(ctx context.Context, q *gen.Queries, venueID int64, station string) (set kitchen.Settings, kind kitchen.StationKind, err error) {
	row, err := q.StationSettingsByCode(ctx, gen.StationSettingsByCodeParams{VenueID: venueID, Code: station})
	if errors.Is(err, sql.ErrNoRows) {
		return kitchen.DefaultSettings(station), "", nil
	}
	if err != nil {
		return kitchen.Settings{}, "", fmt.Errorf("reading the %q station's settings: %w", station, err)
	}
	return kitchen.Settings{
		Timing: kitchen.Timing{WarnMinutes: row.WarnMinutes, LateMinutes: row.LateMinutes},
		Flow:   kitchen.Flow{SkipPreparing: row.SkipPreparing, ReadyWhenDone: row.ReadyWhenDone},
	}, kitchen.StationKind(row.Kind), nil
}

// Board reads a station's tickets for its display.
func (s *Service) Board(ctx context.Context, venueID int64, station string) (Board, error) {
	v, err := loadVenue(ctx, s.db.Queries(), venueID)
	if err != nil {
		return Board{}, err
	}
	q := s.db.Queries()
	since := s.clock.Now().UTC().Add(-RecallWindow)
	rows, err := q.StationBoard(ctx, gen.StationBoardParams{
		VenueID: venueID, Station: station, ReadySince: sql.NullTime{Time: since, Valid: true}, MaxTickets: maxBoard,
	})
	if err != nil {
		return Board{}, fmt.Errorf("reading the %q board: %w", station, err)
	}
	set, err := stationSettings(ctx, q, venueID, station)
	if err != nil {
		return Board{}, err
	}
	out := Board{
		Tickets:   make([]BoardTicket, 0, len(rows)),
		WarnAfter: time.Duration(set.WarnMinutes) * time.Minute, LateAfter: time.Duration(set.LateMinutes) * time.Minute,
		Flow: set.Flow,
	}
	if out.Tables, out.Staff, err = names(ctx, q, venueID); err != nil {
		return Board{}, err
	}
	if out.Shift, err = shiftStateOf(ctx, q, venueID); err != nil {
		return Board{}, err
	}
	if out.Day.DayStats, err = s.stationDay(ctx, q, v, venueID, station); err != nil {
		return Board{}, err
	}
	orders := map[int64]order.State{}
	for _, r := range rows {
		state, ok := orders[r.OrderID]
		if !ok {
			if state, err = s.db.LoadOrder(ctx, r.OrderID, v.Taxes); err != nil {
				return Board{}, err
			}
			orders[r.OrderID] = state
		}
		for _, t := range state.Tickets {
			if t.Seq == r.TicketSeq {
				out.Tickets = append(out.Tickets, BoardTicket{OrderID: r.OrderID, PublicID: r.PublicID, Ticket: t, Order: state})
			}
		}
	}
	if err := s.coming(ctx, q, v, venueID, station, orders, &out); err != nil {
		return Board{}, err
	}
	if slow := out.Day.Slowest; slow != nil {
		state, ok := orders[slow.OrderID]
		if !ok {
			if state, err = s.db.LoadOrder(ctx, slow.OrderID, v.Taxes); err != nil {
				return Board{}, err
			}
		}
		out.Day.SlowestDish = slowDish(state, *slow)
	}
	return out, nil
}

// coming fills the board with what the station's open orders hold back for
// it. Every open order is projected to find out, as the open orders list
// does: a venue has tens of them, not thousands, and the snapshot makes each
// a short read.
func (s *Service) coming(ctx context.Context, q *gen.Queries, v venue, venueID int64, station string, orders map[int64]order.State, out *Board) error {
	rows, err := q.UnclosedOrdersForVenue(ctx, gen.UnclosedOrdersForVenueParams{VenueID: venueID, Limit: maxOpenTickets})
	if err != nil {
		return fmt.Errorf("listing the open orders of venue %d: %w", venueID, err)
	}
	for _, r := range oldestFirst(rows) {
		state, ok := orders[r.ID]
		if !ok {
			if state, err = s.db.LoadOrder(ctx, r.ID, v.Taxes); err != nil {
				// One order that will not project must not blank every
				// station's board: it is said and left out, as the open
				// orders list leaves it out.
				s.log.Error("an open order could not be read and is left off the board", "venue_id", venueID, "order_id", r.ID, "error", err)
				continue
			}
			orders[r.ID] = state
		}
		for _, held := range order.Held(state, station) {
			if len(out.Coming) == maxComing {
				out.ComingMore++
				continue
			}
			out.Coming = append(out.Coming, ComingCourse{PublicID: r.PublicID, Order: state, Course: held.Course, LineIDs: held.LineIDs})
		}
	}
	return nil
}

// stationDay adds up the tickets a station was sent since the trading day
// began, from the ticket index alone.
func (s *Service) stationDay(ctx context.Context, q *gen.Queries, v venue, venueID int64, station string) (kitchen.DayStats, error) {
	dayStart, err := dayStartOf(ctx, q, venueID)
	if err != nil {
		return kitchen.DayStats{}, err
	}
	since, err := shift.DayStartAt(s.clock.Now(), v.Location, dayStart)
	if err != nil {
		return kitchen.DayStats{}, fmt.Errorf("the trading day of venue %d: %w", venueID, err)
	}
	// Timestamps are stored in UTC and compared as text.
	rows, err := q.StationDay(ctx, gen.StationDayParams{VenueID: venueID, Station: station, Since: since.UTC(), MaxTickets: maxDayTickets})
	if err != nil {
		return kitchen.DayStats{}, fmt.Errorf("reading the %q station's day: %w", station, err)
	}
	tickets := make([]kitchen.DayTicket, len(rows))
	for i, r := range rows {
		tickets[i] = kitchen.DayTicket{OrderID: r.OrderID, Seq: r.TicketSeq, SentAt: r.SentAt}
		if r.ReadyAt.Valid {
			tickets[i].ReadyAt = r.ReadyAt.Time
		}
	}
	return kitchen.Stats(tickets), nil
}

// slowDish names a ticket by the first dish on it that was not voided. A
// ticket whose every dish was voided is named by its first.
func slowDish(state order.State, slow kitchen.SlowTicket) *SlowDish {
	out := &SlowDish{Took: slow.Took}
	for _, t := range state.Tickets {
		if t.Seq != slow.Seq {
			continue
		}
		var first string
		for _, l := range state.Lines {
			if !slices.Contains(t.LineIDs, l.ID) {
				continue
			}
			if first == "" {
				first = l.Name
			}
			if l.Status == order.LineStatusVoided {
				continue
			}
			if out.Name == "" {
				out.Name = l.Name
			} else {
				out.More++
			}
		}
		if out.Name == "" {
			out.Name = first
		}
	}
	return out
}

package order

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/mez-pos/mez/internal/domain/fsm"
	"github.com/mez-pos/mez/internal/domain/kitchen"
)

// A ticket at its station (phase 08, Task 4, ADR-090). A ticket.sent puts
// it in the kitchen, fired: new on the board. A cook who picks it up starts
// it, and it is in progress (ADR-175); a display with no such step bumps it
// straight from fired. The display bumps it to ready when it goes on the
// pass, and recalls it if the bump was a mistake. All three are order events, so a display that dropped off catches up from the stream
// like any other device. The kitchen works after the bill: a cafe that is
// paid at the counter still makes the coffee, so neither is refused on a
// closed or held order.

// ErrTicketNotFound means a bump or recall names a ticket the order does
// not have at that station.
var ErrTicketNotFound = errors.New("no such ticket at that station")

// TicketBumped moves a ticket to ready: it is on the pass.
type TicketBumped struct {
	TicketSeq int64  `json:"ticket_seq"`
	Station   string `json:"station"`
}

// TicketRecalled moves a bumped ticket back into the kitchen, new. With
// Remake it is sent back to be made again (Phase 20 Task 25f3, EK-9,
// ADR-597): its dishes not done, as it was sent, so the card does not say
// NEW over a dish DONE. Without it its dishes come back as they were: a
// Ready undone in its first seconds (the board's Undo, which starts it again
// if it had been started), and every recall written before Remake was.
type TicketRecalled struct {
	TicketSeq int64  `json:"ticket_seq"`
	Station   string `json:"station"`
	Remake    bool   `json:"remake,omitempty"`
}

// TicketStarted moves a fired ticket to in progress: a cook has it.
type TicketStarted struct {
	TicketSeq int64  `json:"ticket_seq"`
	Station   string `json:"station"`
}

// TicketLineDone says one dish on a ticket is made, ahead of the ticket
// (ADR-449): a cook taps it on the board, and the order screen and the
// waiter see it Ready. Done false takes it back: a tap by mistake, as an
// event of its own, never an edit of the first.
//
// Unit is the one portion it says that of, counted from 1, on a line of
// several: a cook ticks each plate as it is made (ADR-742). Zero is the
// whole line, which is what every event before portions was.
type TicketLineDone struct {
	TicketSeq int64  `json:"ticket_seq"`
	Station   string `json:"station"`
	LineID    int64  `json:"line_id"`
	Unit      int64  `json:"unit,omitempty"`
	Done      bool   `json:"done"`
}

// TicketServed takes a ticket off the pass to the guest (Phase 19 Task
// 14b2a, ADR-452): the expo's Served, which clears it from every pass.
// Served false puts it back on the pass: a Served tapped by mistake, as an
// event of its own.
type TicketServed struct {
	TicketSeq int64  `json:"ticket_seq"`
	Station   string `json:"station"`
	Served    bool   `json:"served"`
}

// TicketReprinted prints a sent ticket again on asking (Phase 19 Task 16a3,
// ADR-467): a ticket lost, splashed or torn. The copy is headed REPRINT, so
// the station does not make it twice; who asked is the event's actor. It
// changes nothing to make, and the kitchen may ask for one after the bill,
// as it finishes what it was sent.
type TicketReprinted struct {
	TicketSeq int64  `json:"ticket_seq"`
	Station   string `json:"station"`
}

func (TicketBumped) EventType() Type    { return TypeTicketBumped }
func (TicketRecalled) EventType() Type  { return TypeTicketRecalled }
func (TicketStarted) EventType() Type   { return TypeTicketStarted }
func (TicketLineDone) EventType() Type  { return TypeTicketLineDone }
func (TicketServed) EventType() Type    { return TypeTicketServed }
func (TicketReprinted) EventType() Type { return TypeTicketReprinted }

// kitchenEvent reports the events a closed or held order still takes: the
// kitchen finishing what it was sent.
func kitchenEvent(t Type) bool {
	return t == TypeTicketBumped || t == TypeTicketRecalled || t == TypeTicketStarted || t == TypeTicketLineDone ||
		t == TypeTicketServed || t == TypeTicketReprinted
}

// lineDone marks a dish made, or not (ADR-449). The line is on the ticket,
// at its station, and not voided; the ticket is still being made, new or
// in progress (on the pass the whole ticket is ready); and the line is not
// already as asked, which is a second screen's tap landing after the first:
// refused as a move already made, as a bump twice is.
func (p *projector) lineDone(e Event, pl TicketLineDone) error {
	t, err := p.ticket(pl.TicketSeq, pl.Station)
	if err != nil {
		return err
	}
	if !slices.Contains(t.LineIDs, pl.LineID) {
		return fmt.Errorf("%w: line %d is not on ticket %d", ErrLineNotFound, pl.LineID, t.Seq)
	}
	l, err := p.line(pl.LineID)
	if err != nil {
		return err
	}
	if l.Status == LineStatusVoided {
		return fmt.Errorf("%w: line %d is voided", ErrLineNotActive, l.ID)
	}
	if t.Status != kitchen.TicketFired && t.Status != kitchen.TicketInProgress {
		return fmt.Errorf("%w: ticket %d is %s, not in the kitchen", fsm.ErrInvalidTransition, t.Seq, t.Status)
	}
	if pl.Unit != 0 {
		return l.markPortion(pl.Unit, pl.Done, e.At)
	}
	if l.Done == pl.Done {
		return fmt.Errorf("%w: line %d is already %s", fsm.ErrInvalidTransition, l.ID, doneWord(pl.Done))
	}
	l.setDone(pl.Done, nil, e.At)
	return nil
}

// markPortion marks one portion of a line made, or not (ADR-742). The line
// is done when every portion is, and stops being when one is taken back.
func (l *Line) markPortion(unit int64, done bool, at time.Time) error {
	if unit < 1 || unit > l.Qty {
		return fmt.Errorf("%w: line %d has %d to make, and no portion %d", ErrLineNotFound, l.ID, l.Qty, unit)
	}
	if l.portionDone(unit) == done {
		return fmt.Errorf("%w: portion %d of line %d is already %s", fsm.ErrInvalidTransition, unit, l.ID, doneWord(done))
	}
	var units []int64
	for u := int64(1); u <= l.Qty; u++ {
		if (u == unit && done) || (u != unit && l.portionDone(u)) {
			units = append(units, u)
		}
	}
	l.setDone(int64(len(units)) == l.Qty, units, at)
	return nil
}

// portionDone reports whether one portion of a line is made: by a tap of
// its own, or with the whole line, which names no portions.
func (l Line) portionDone(unit int64) bool {
	return l.Done || slices.Contains(l.DoneUnits, unit)
}

func (l *Line) setDone(done bool, units []int64, at time.Time) {
	l.Done, l.DoneUnits, l.DoneAt = done, units, time.Time{}
	if done {
		l.DoneAt = at.UTC()
	}
}

func doneWord(done bool) string {
	if done {
		return "done"
	}
	return "not done"
}

// LastDish reports whether marking lineID done finishes ticket seq
// (ADR-451): lineID is a dish on it still to be made, the ticket is in the
// kitchen, and every other dish on it is done or voided. unit is the portion
// marked, which finishes its line only as the last of its portions
// (ADR-742), or 0 for the whole line. A station that readies its tickets
// with their dishes bumps the ticket in the same command as that tap.
func (s State) LastDish(seq, lineID, unit int64) bool {
	i := slices.IndexFunc(s.Tickets, func(t Ticket) bool { return t.Seq == seq })
	if i < 0 {
		return false
	}
	t := s.Tickets[i]
	if (t.Status != kitchen.TicketFired && t.Status != kitchen.TicketInProgress) || !slices.Contains(t.LineIDs, lineID) {
		return false
	}
	for _, l := range s.Lines {
		if !slices.Contains(t.LineIDs, l.ID) {
			continue
		}
		switch {
		case l.ID == lineID:
			if l.Done || l.Status == LineStatusVoided {
				return false
			}
			if unit != 0 && (l.portionDone(unit) || int64(len(l.DoneUnits))+1 != l.Qty) {
				return false
			}
		case !l.Done && l.Status != LineStatusVoided:
			return false
		}
	}
	return true
}

func (p *projector) start(e Event, pl TicketStarted) error {
	t, err := p.ticket(pl.TicketSeq, pl.Station)
	if err != nil {
		return err
	}
	if t.Status, err = kitchen.Transition(t.Status, kitchen.TicketInProgress); err != nil {
		return err
	}
	t.StartedAt = e.At.UTC()
	return nil
}

func (p *projector) bump(e Event, pl TicketBumped) error {
	t, err := p.ticket(pl.TicketSeq, pl.Station)
	if err != nil {
		return err
	}
	// The machine lets a ticket into ready from collected too, for a Served
	// undone (ADR-452); a bump is the kitchen's, from the kitchen only. A
	// second screen's bump after the expo served it is refused, not a serve
	// undone by the back door.
	if t.Status == kitchen.TicketCollected {
		return fmt.Errorf("%w: ticket %d is served", fsm.ErrInvalidTransition, t.Seq)
	}
	if t.Status, err = kitchen.Transition(t.Status, kitchen.TicketReady); err != nil {
		return err
	}
	t.ReadyAt = e.At.UTC()
	return nil
}

// serve takes a ticket on the pass to the guest, or a served one back to
// the pass (ADR-452). It keeps when it went on the pass either way: Served
// is the guest's, not the kitchen's, and a station's times stay its own.
// Each way says where it starts: served from the pass alone, and back only
// what was served. The machine also lets a ticket into ready from the
// kitchen (a bump), which is no undo of a serve.
func (p *projector) serve(e Event, pl TicketServed) error {
	t, err := p.ticket(pl.TicketSeq, pl.Station)
	if err != nil {
		return err
	}
	from, to := kitchen.TicketReady, kitchen.TicketCollected
	if !pl.Served {
		from, to = kitchen.TicketCollected, kitchen.TicketReady
	}
	if t.Status != from {
		return fmt.Errorf("%w: ticket %d is %s, not %s", fsm.ErrInvalidTransition, t.Seq, t.Status, from)
	}
	if t.Status, err = kitchen.Transition(t.Status, to); err != nil {
		return err
	}
	t.ServedAt = time.Time{}
	if pl.Served {
		t.ServedAt = e.At.UTC()
	}
	return nil
}

// NothingToMake reports whether every dish on a ticket was voided after it
// was sent: nothing to make. The board shows it calm until a cook clears it,
// and nothing counts it as made: not the pass, Done today, the day's figures
// or the expo (KDS-43, ADR-533). A ticket naming a line the order does not
// have, or none, is not one.
func (s State) NothingToMake(t Ticket) bool {
	if len(t.LineIDs) == 0 {
		return false
	}
	for _, id := range t.LineIDs {
		i := slices.IndexFunc(s.Lines, func(l Line) bool { return l.ID == id })
		if i < 0 || s.Lines[i].Status != LineStatusVoided {
			return false
		}
	}
	return true
}

// OnThePass is the order's tickets on the pass, ready to be served, by seq.
func (s State) OnThePass() []int64 {
	var out []int64
	for _, t := range s.Tickets {
		if t.Status == kitchen.TicketReady {
			out = append(out, t.Seq)
		}
	}
	return out
}

func (p *projector) recall(pl TicketRecalled) error {
	t, err := p.ticket(pl.TicketSeq, pl.Station)
	if err != nil {
		return err
	}
	if t.Status, err = kitchen.Transition(t.Status, kitchen.TicketFired); err != nil {
		return err
	}
	// Back as new: whoever takes it up again starts it again.
	t.ReadyAt, t.StartedAt = time.Time{}, time.Time{}
	if !pl.Remake {
		return nil
	}
	// Made again: each of its dishes is to make, as when it was sent. A line is on one ticket only.
	for _, id := range t.LineIDs {
		if l, err := p.line(id); err == nil {
			l.Done, l.DoneAt, l.DoneUnits = false, time.Time{}, nil
		}
	}
	return nil
}

func (p *projector) ticket(seq int64, station string) (*Ticket, error) {
	for i := range p.s.Tickets {
		if t := &p.s.Tickets[i]; t.Seq == seq {
			if t.Station != station {
				return nil, fmt.Errorf("%w: ticket %d is %q's, not %q's", ErrTicketNotFound, seq, t.Station, station)
			}
			return t, nil
		}
	}
	return nil, fmt.Errorf("%w: %d", ErrTicketNotFound, seq)
}

// TicketRound is which send to its station a ticket is for its order: 1 for
// the order's first ticket there, 2 for the next. A later send is an add-on
// or a later course, and the board says so rather than show what looks like
// the same table twice (KDS-12, ADR-392).
func (s State) TicketRound(t Ticket) int {
	round := 1
	for _, other := range s.Tickets {
		if other.Station == t.Station && other.Seq < t.Seq {
			round++
		}
	}
	return round
}

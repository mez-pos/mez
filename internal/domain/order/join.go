package order

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/domain/kitchen"
)

// Two parties become one bill (Phase 20 Task 37c, ADR-644, 6 to 10 and 12;
// ADR-647). The order that goes says order.joined_into: its dishes and the
// tickets they are on leave it, and it ends owing nothing, with no bill. The
// bill that stays says order.took_in, then a line.carried for each dish, as
// it was rung up, and a ticket.carried for each ticket, where it stood. The
// tables, the guests and the notes follow by the events they always had.
//
// The service writes both streams in one transaction. Here each order checks
// only that its own story adds up: what the other order is, and whether the
// two may be joined at all (their taxes, their buyers), is not the order's
// to know.

// The refusals of this file.
var (
	// ErrOrderJoined means an event arrived for an order that has joined
	// another's bill: it is over, and what was asked belongs on that bill.
	ErrOrderJoined = errors.New("the order has joined another order's bill")
	// ErrJoinPaid means an order with a payment on it was to join another's
	// bill. Money taken is against this bill: it is finished on its own, or
	// the payment is taken back first.
	ErrJoinPaid = errors.New("something is paid on the order")
	// ErrJoinDiscount means an order with a discount in force was to join
	// another's bill. The discount was given over this party's dishes: it
	// is taken off, and given again on the one bill.
	ErrJoinDiscount = errors.New("the order has a discount")
	// ErrNotTakenIn means a dish or a ticket was carried onto a bill from an
	// order the bill has not taken in.
	ErrNotTakenIn = errors.New("the bill has not taken that order in")
)

// JoinRef names the other order of a join, as people name it: its public id
// and its daily number, none on an order from before numbers.
type JoinRef struct {
	Order  string `json:"order"`
	Number int64  `json:"number,omitempty"`
}

// OrderJoinedInto ends the order: every dish of it not voided goes to the
// bill named, with the tickets it is on.
type OrderJoinedInto JoinRef

// OrderTookIn says the bill takes the order named in: its dishes and tickets
// follow as line.carried and ticket.carried.
type OrderTookIn JoinRef

// CarriedComp is why a carried dish is given away and who allowed it, as
// its line.comped said on the order it came from. The comp is that one:
// nothing counts it a second time.
type CarriedComp struct {
	ReasonCode   string `json:"reason_code"`
	AuthorisedBy int64  `json:"authorised_by"`
}

// LineCarried puts a dish from an order taken in onto the bill: what its
// line.added held, at the price it was rung up at, never today's menu's.
type LineCarried struct {
	LineAdded
	FromOrder string `json:"from_order"`
	FromLine  int64  `json:"from_line"`
	// Comp is set for a dish that was comped where it came from.
	Comp *CarriedComp `json:"comp,omitempty"`
	// DoneAt is when its station marked it made ahead of its ticket
	// (ADR-449); zero for a dish not marked.
	DoneAt time.Time `json:"done_at,omitzero"`
	// DoneUnits is which of its portions its station had marked made
	// (ADR-742): a plate ticked at its old table is still ticked here.
	DoneUnits []int64 `json:"done_units,omitempty"`
	// CourseFired is true for a dish whose course was fired where it came
	// from (ADR-648): it is fired here too, whatever courses the bill has
	// fired, so a dish its table was told is coming is not held back by
	// the join. The bill's own courses are not fired by it.
	CourseFired bool `json:"course_fired,omitempty"`
}

// TicketCarried puts a ticket from an order taken in onto the bill, where it
// stood: sent when it was sent, started, on the pass or served as it was.
// Nothing is sent or printed by it.
type TicketCarried struct {
	Station string `json:"station"`
	// LineIDs are the bill's own lines, each a line.carried from FromOrder.
	LineIDs   []int64 `json:"line_ids"`
	FromOrder string  `json:"from_order"`
	// FromSeq is the ticket's seq on the order it came from, for the history.
	FromSeq   int64                `json:"from_seq"`
	SentAt    time.Time            `json:"sent_at"`
	SentBy    int64                `json:"sent_by,omitempty"`
	Status    kitchen.TicketStatus `json:"status"`
	StartedAt time.Time            `json:"started_at,omitzero"`
	ReadyAt   time.Time            `json:"ready_at,omitzero"`
	ServedAt  time.Time            `json:"served_at,omitzero"`
}

func (OrderJoinedInto) EventType() Type { return TypeOrderJoinedInto }
func (OrderTookIn) EventType() Type     { return TypeOrderTookIn }
func (LineCarried) EventType() Type     { return TypeLineCarried }
func (TicketCarried) EventType() Type   { return TypeTicketCarried }

// CarriedFrom is where a line of the bill came from: the order taken in and
// its line there. Zero for a line rung up on the bill.
type CarriedFrom struct {
	Order string
	Line  int64
}

// LineEver finds a line the order has or had: one of its Lines, or one that
// left when it joined another's bill (Moved). It is for a reader of the
// order's history (who comped this dish, what was it worth), which names a
// line by the id its event gave it, long after the line may have gone.
func (s State) LineEver(id int64) (Line, bool) {
	for _, lines := range [][]Line{s.Lines, s.Moved} {
		if i := slices.IndexFunc(lines, func(l Line) bool { return l.ID == id }); i >= 0 {
			return lines[i], true
		}
	}
	return Line{}, false
}

// JoinedError is the refusal of anything that would make a joined order a
// bill again, with the bill it went to (ADR-644, 13): a till or a tablet
// that still had the order in front is told where its dishes are, and
// brings that bill forward. It is ErrOrderJoined, and ErrOrderClosed too,
// which the order is, so a reader that knows only "closed" still says
// something true.
type JoinedError struct {
	Into JoinRef
}

func (e *JoinedError) Error() string {
	return fmt.Sprintf("%v: its dishes are on %s", ErrOrderJoined, e.Into.Order)
}

// Unwrap makes the refusal both of its sentinels to errors.Is.
func (e *JoinedError) Unwrap() []error { return []error{ErrOrderJoined, ErrOrderClosed} }

// JoinedRefusal is the refusal a joined order answers with, and nil for an
// order that has joined nothing: for a reader that judges an order from its
// state, where the fold would from an event.
func (s State) JoinedRefusal() error {
	if s.JoinedInto == nil {
		return nil
	}
	return refusedAsJoined(*s.JoinedInto)
}

func refusedAsJoined(into JoinRef) error {
	return &JoinedError{Into: into}
}

func checkJoinRef(r JoinRef) error {
	if strings.TrimSpace(r.Order) == "" {
		return invalid("no order named")
	}
	if r.Number < 0 {
		return invalid("order number %d is below nothing", r.Number)
	}
	return nil
}

// joinInto ends the order by sending its dishes to another's bill. An order
// on hold or closed never gets here (step refuses both).
func (p *projector) joinInto(e Event, pl OrderJoinedInto) error {
	ref := JoinRef(pl)
	if err := checkJoinRef(ref); err != nil {
		return err
	}
	if err := p.mayJoin(); err != nil {
		return err
	}
	p.leave()
	p.s.JoinedInto = &ref

	p.closed = true
	p.reopened = false
	p.s.ClosedBy = e.ActorID
	p.s.ClosedAt = e.At.UTC()
	return nil
}

// mayJoin refuses an order that cannot join another's bill: one with no
// table (the join is of tables), one invoiced, one with a payment that
// stands, one with a discount in force. A payment taken back, a discount
// taken off again, and a discount on a dish since voided do not count.
func (p *projector) mayJoin() error {
	if p.s.TableID == 0 {
		return fmt.Errorf("%w: only an order at a table joins another's bill", ErrNoTable)
	}
	if p.invoiced {
		return fmt.Errorf("%w: it is a bill of its own", ErrOrderInvoiced)
	}
	for _, t := range p.s.Tenders {
		if t.Status != PaymentStatusVoided {
			return fmt.Errorf("%w: payment %d", ErrJoinPaid, t.ID)
		}
	}
	goes := func(id int64) bool {
		l, err := p.line(id)
		return err == nil && l.Status != LineStatusVoided
	}
	for _, d := range p.s.Discounts {
		if !d.Removed && (d.Scope != ScopeLine || goes(d.LineID)) {
			return fmt.Errorf("%w: the one applied at seq %d", ErrJoinDiscount, d.Seq)
		}
	}
	return nil
}

// leave takes every dish not voided off the order, each as it stood, with
// the tickets it is on: active dishes, and comped ones, which are still
// made. A voided dish stays with its void, and a ticket whose every dish
// was voided has nothing to carry and stays for the cook to see.
//
// What left is kept in Moved and not as a third status on Lines, where
// every reader of "not voided" (the routing, the pass, the stock, the
// kitchen's tickets) would have to learn that such a line is not here to
// make or to sell (ADR-647, 2). The order's notes and its discounts taken
// off stay as they are, for its history: LineEver finds the line each names.
func (p *projector) leave() {
	var kept, moved []Line
	left := map[int64]bool{}
	for _, l := range p.s.Lines {
		if l.Status == LineStatusVoided {
			kept = append(kept, l)
			continue
		}
		moved = append(moved, l)
		left[l.ID] = true
	}
	p.s.Lines, p.s.Moved = kept, moved
	p.s.Tickets = slices.DeleteFunc(p.s.Tickets, func(t Ticket) bool {
		return slices.ContainsFunc(t.LineIDs, func(id int64) bool { return left[id] })
	})
	if len(p.s.Tickets) == 0 {
		p.s.Tickets = nil
	}
}

// takeIn says the bill takes another order in. The bill is at a table, and
// takes each order once. One invoiced is refused before this (changesBill).
func (p *projector) takeIn(pl OrderTookIn) error {
	ref := JoinRef(pl)
	if err := checkJoinRef(ref); err != nil {
		return err
	}
	if p.s.TableID == 0 {
		return fmt.Errorf("%w: only a table's bill takes another order in", ErrNoTable)
	}
	if p.tookIn(ref.Order) {
		return invalid("order %s is taken in already", ref.Order)
	}
	p.s.TookIn = append(p.s.TookIn, ref)
	return nil
}

func (p *projector) tookIn(order string) bool {
	return order != "" && slices.ContainsFunc(p.s.TookIn, func(r JoinRef) bool { return r.Order == order })
}

// carryLine adds a dish from an order taken in. It is held to what a line
// rung up is held to (addLine), and names the line it was, once.
func (p *projector) carryLine(e Event, pl LineCarried) error {
	if !p.tookIn(pl.FromOrder) {
		return fmt.Errorf("%w: %q", ErrNotTakenIn, pl.FromOrder)
	}
	if pl.FromLine < 1 {
		return invalid("line %d of %s is no line", pl.FromLine, pl.FromOrder)
	}
	from := CarriedFrom{Order: pl.FromOrder, Line: pl.FromLine}
	if slices.ContainsFunc(p.s.Lines, func(l Line) bool { return l.CarriedFrom == from }) {
		return invalid("line %d of %s is carried already", pl.FromLine, pl.FromOrder)
	}
	if pl.Comp != nil {
		if err := needReason(pl.Comp.ReasonCode, pl.Comp.AuthorisedBy); err != nil {
			return err
		}
	}
	if err := p.addLine(e, pl.LineAdded); err != nil {
		return err
	}
	l := &p.s.Lines[len(p.s.Lines)-1]
	l.CarriedFrom = from
	if pl.Comp != nil {
		l.Status = LineStatusComped
		l.ReasonCode = pl.Comp.ReasonCode
		l.AuthorisedBy = pl.Comp.AuthorisedBy
	}
	for i, u := range pl.DoneUnits {
		if u < 1 || u > l.Qty || slices.Contains(pl.DoneUnits[:i], u) {
			return invalid("line %d of %s has portions %v made of %d", pl.FromLine, pl.FromOrder, pl.DoneUnits, l.Qty)
		}
	}
	l.DoneUnits = slices.Sorted(slices.Values(pl.DoneUnits))
	if !pl.DoneAt.IsZero() {
		l.Done = true
		l.DoneAt = pl.DoneAt.UTC()
	}
	if pl.CourseFired {
		l.CourseFired = true
	}
	return nil
}

// carryTicket puts a ticket of an order taken in on the bill, where it stood.
// Its dishes are the bill's carried lines from that order, at its station,
// on no ticket yet. One still to go, in the kitchen or on the pass, is
// marked changed by this event: it goes to another table's party now, as
// after a move (ADR-589). One served is carried quietly.
func (p *projector) carryTicket(e Event, pl TicketCarried) error {
	if !p.tookIn(pl.FromOrder) {
		return fmt.Errorf("%w: %q", ErrNotTakenIn, pl.FromOrder)
	}
	if pl.Station == "" || len(pl.LineIDs) == 0 {
		return invalid("a ticket needs a station and at least one line")
	}
	if pl.FromSeq < 1 {
		return invalid("ticket %d of %s is no ticket", pl.FromSeq, pl.FromOrder)
	}
	if err := checkCarriedTimes(pl); err != nil {
		return err
	}
	lines := make([]*Line, 0, len(pl.LineIDs))
	for i, id := range pl.LineIDs {
		if slices.Contains(pl.LineIDs[:i], id) {
			return invalid("line %d is on the ticket twice", id)
		}
		l, err := p.line(id)
		if err != nil {
			return err
		}
		if l.CarriedFrom.Order != pl.FromOrder {
			return invalid("line %d was not carried from %s", id, pl.FromOrder)
		}
		if l.Status == LineStatusVoided {
			return fmt.Errorf("%w: line %d is voided", ErrLineNotActive, id)
		}
		if l.Station != pl.Station {
			return invalid("line %d belongs to station %q, not %q", id, l.Station, pl.Station)
		}
		if l.Sent {
			return invalid("line %d is on a ticket already", id)
		}
		lines = append(lines, l)
	}
	for _, l := range lines {
		l.Sent = true
	}
	t := Ticket{
		Seq: e.Seq, Station: pl.Station, LineIDs: slices.Clone(pl.LineIDs), At: pl.SentAt.UTC(), Status: pl.Status, SentBy: pl.SentBy,
		StartedAt: utcOrZero(pl.StartedAt), ReadyAt: utcOrZero(pl.ReadyAt), ServedAt: utcOrZero(pl.ServedAt),
	}
	if pl.Status != kitchen.TicketCollected {
		t.ChangedSeq = e.Seq
	}
	p.s.Tickets = append(p.s.Tickets, t)
	return nil
}

// checkCarriedTimes holds a carried ticket's times to its state: the times a
// ticket folded on this order would have there, and no others. One just
// sent has only the time it was sent; one a cook has, the time it was
// started; one on the pass, the time it got there (and when it was started,
// if it was); one served, the time it reached the pass and the time it
// went. A later event reads them: a Served undone puts the ticket back on
// the pass, where it is listed by the time it got there.
//
// Their order is not judged. Each was written from the clock of its own
// event on the order it came from, and a venue's clock set back between two
// of them must not leave a party that can never be joined.
func checkCarriedTimes(pl TicketCarried) error {
	started, ready, served := !pl.StartedAt.IsZero(), !pl.ReadyAt.IsZero(), !pl.ServedAt.IsZero()
	if pl.SentAt.IsZero() {
		return invalid("a carried ticket needs the time it was sent")
	}
	switch pl.Status {
	case kitchen.TicketFired:
		if started || ready || served {
			return invalid("a ticket just sent was not started, readied or served")
		}
	case kitchen.TicketInProgress:
		if !started || ready || served {
			return invalid("a ticket a cook has needs the time it was started, and no other")
		}
	case kitchen.TicketReady:
		if !ready || served {
			return invalid("a ticket on the pass needs the time it got there, and none it was served")
		}
	case kitchen.TicketCollected:
		if !ready || !served {
			return invalid("a ticket served needs the time it reached the pass and the time it went")
		}
	default:
		return invalid("%q is no state a sent ticket is in", pl.Status)
	}
	return nil
}

// utcOrZero keeps no time as no time: the zero time moved to UTC is still
// zero, but says so less plainly to a reader comparing states.
func utcOrZero(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	return t.UTC()
}

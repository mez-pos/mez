package order

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// Project folds an order's events into its current state.
//
// It is pure: no clock, no database, and the same events always give the same
// State. It is also strict. Each event is checked against the state before
// it, and the first one that could not have happened stops the fold with a
// *ProjectionError naming it. A service appending an event projects the
// stream with the candidate on the end; if that fails, the event is refused
// and nothing is written.
//
// taxes is the venue's tax regime. Tax is recomputed after every event, so an
// event that makes the bill untaxable (a GST line with no HSN) fails at its
// own seq. Taxes{} is an untaxed venue.
//
// The rules are in docs/02-domain.md, ADR-046 and ADR-050.
func Project(events []Event, taxes Taxes) (State, error) {
	if len(events) == 0 {
		return State{}, ErrNotOpened
	}
	p := projector{taxes: taxes}
	for i, e := range events {
		if err := p.step(int64(i+1), e); err != nil {
			return State{}, &ProjectionError{Seq: e.Seq, Type: e.Type, Err: err}
		}
	}
	return p.s, nil
}

// Taxes is how a venue is taxed: a profile and the venue's side of the
// calculation. The zero value, with no profile, is an untaxed venue. It is an
// argument and not a lookup so that Project stays pure.
type Taxes struct {
	Profile tax.TaxProfile
	Venue   tax.VenueContext
}

// projector is the fold's working state. It is private to one Project call,
// which is what makes mutating it in place safe.
type projector struct {
	taxes    Taxes
	s        State
	opened   bool
	closed   bool
	reopened bool // reopened since the last close
	held     bool // parked by order.held, until order.resumed
	invoiced bool // an invoice has been issued; a reopen does not undo it (ADR-083)
}

// step checks and applies one event, then brings the totals up to date so
// the next event is checked against them.
func (p *projector) step(wantSeq int64, e Event) error {
	if e.Seq != wantSeq {
		return fmt.Errorf("%w: got seq %d, want %d", ErrSeqGap, e.Seq, wantSeq)
	}
	if e.Payload == nil {
		return invalid("event has no payload")
	}
	if e.Type != e.Payload.EventType() {
		return invalid("type %q carries a %q payload", e.Type, e.Payload.EventType())
	}
	if _, isOpen := e.Payload.(OrderOpened); !p.opened && !isOpen {
		return ErrNotOpened
	}
	// An order that joined another's bill says so, and where it went: what
	// was asked belongs there (ADR-644, 13). It takes nothing a closed order
	// takes but its kitchen's events on a ticket it still holds: not a
	// reopen, having no bill to correct, and not a note, which would be
	// said of dishes that are cooking for another bill and reach nobody
	// (ADR-649, 2).
	if p.closed && p.s.JoinedInto != nil && !kitchenEvent(e.Type) {
		return refusedAsJoined(*p.s.JoinedInto)
	}
	if p.closed && !afterClose(e.Type) && !kitchenEvent(e.Type) {
		return ErrOrderClosed
	}
	if p.held && e.Type != TypeOrderResumed && e.Type != TypeNoteAdded && e.Type != TypeInvoiceReprinted && !kitchenEvent(e.Type) {
		return ErrOrderHeld
	}
	if p.invoiced && changesBill(e.Type) {
		return fmt.Errorf("%w: %s", ErrOrderInvoiced, e.Type)
	}
	if err := p.apply(e); err != nil {
		return err
	}
	p.s.LastSeq = e.Seq
	p.s.UpdatedAt = e.At.UTC()
	return p.recompute()
}

// apply dispatches an event to its handler.
func (p *projector) apply(e Event) error {
	switch pl := e.Payload.(type) {
	case OrderOpened:
		return p.open(e, pl)
	case LineAdded:
		return p.addLine(e, pl)
	case LineQtyChanged:
		return p.changeQty(pl)
	case LineModified:
		return p.modifyLine(pl)
	case LineVoided:
		if err := p.endLine(pl.LineID, LineStatusVoided, pl.ReasonCode, pl.AuthorisedBy); err != nil {
			return err
		}
		p.ticketsChanged(e.Seq, kitchenChange(pl, p.voided))
		return nil
	case LineComped:
		return p.endLine(pl.LineID, LineStatusComped, pl.ReasonCode, pl.AuthorisedBy)
	case DiscountApplied:
		return p.discount(e, pl)
	case DiscountRemoved:
		return p.removeDiscount(pl)
	case NoteAdded:
		return p.note(e, pl)
	case CourseFired:
		return p.fireCourse(pl)
	case TicketSent:
		return p.sendTicket(e, pl)
	case TicketLineDone:
		return p.lineDone(e, pl)
	case PaymentTendered:
		return p.tender(e, pl)
	case PaymentVoided:
		return p.voidPayment(pl)
	case InvoiceIssued:
		return p.invoice(e, pl)
	case InvoiceReprinted:
		return p.reprint(pl)
	case BillPrinted:
		return p.printBill(pl)
	case ReceiptPrinted:
		return p.printReceipt(pl)
	case CreditNoteIssued:
		return p.credit(e, pl)
	case RefundIssued:
		return p.refund(e, pl)
	case OrderClosed:
		return p.close(e, pl)
	case OrderReopened:
		return p.reopen(pl)
	case OrderHeld:
		p.held = true // the status check refuses a hold from anything but open
		return nil
	case OrderResumed:
		if !p.held {
			return ErrOrderNotHeld
		}
		p.held = false
		return nil
	case OrderTableChanged:
		if err := p.changeTable(pl); err != nil {
			return err
		}
		p.ticketsChanged(e.Seq, kitchenChange(pl, p.voided))
		return nil
	case TablesJoined:
		return p.joinTables(pl)
	case TablesParted:
		return p.partTables(pl)
	case CoversChanged:
		return p.changeCovers(pl)
	case OrderJoinedInto:
		return p.joinInto(e, pl)
	case OrderTookIn:
		return p.takeIn(pl)
	case LineCarried:
		return p.carryLine(e, pl)
	case TicketCarried:
		return p.carryTicket(e, pl)
	case TicketStarted:
		return p.start(e, pl)
	case TicketBumped:
		return p.bump(e, pl)
	case TicketRecalled:
		return p.recall(pl)
	case TicketServed:
		return p.serve(e, pl)
	case BuyerSet:
		return p.setBuyer(pl)
	case BuyerCleared:
		return p.clearBuyer()
	case TicketReprinted:
		// Paper only: the ticket is there, at its station, and nothing about
		// it changes. Who asked is the event's actor.
		_, err := p.ticket(pl.TicketSeq, pl.Station)
		return err
	default:
		return invalid("no projection for %T", e.Payload)
	}
}

func (p *projector) open(e Event, pl OrderOpened) error {
	if p.opened {
		return ErrAlreadyOpened
	}
	if !validChannel(pl.Channel) {
		return invalid("unknown channel %q", pl.Channel)
	}
	if _, err := money.New(0, pl.Currency); err != nil {
		return invalid("currency: %v", err)
	}
	if pl.Covers < 0 || pl.TableID < 0 {
		return invalid("covers and table must not be negative")
	}
	service := pl.Service
	switch {
	case service == "":
		service = DefaultService(pl.TableID)
	case !validService(service):
		return invalid("unknown service type %q", pl.Service)
	case service != ServiceDineIn && pl.TableID != 0:
		return invalid("a %s order has no table", service)
	}
	// The taxes the order opened under are the order's from here on
	// (ADR-374); without them, the venue's as handed to Project.
	if pl.Taxes != nil {
		taxes, err := pl.Taxes.Taxes()
		if err != nil {
			return err
		}
		p.taxes = taxes
	}
	if p.taxes.Profile != nil && p.taxes.Venue.Currency != pl.Currency {
		return fmt.Errorf("%w: the venue is taxed in %q, the order is in %q", ErrTaxConfig, p.taxes.Venue.Currency, pl.Currency)
	}
	if err := checkNumber(pl.Number, pl.TradingDay); err != nil {
		return err
	}
	if pl.CashRoundingRule != "" && !pl.CashRoundingRule.Valid() {
		return invalid("cash rounding rule %q is none of half_up and half_even", pl.CashRoundingRule)
	}
	p.opened = true
	p.s = State{
		Channel:    pl.Channel,
		Currency:   pl.Currency,
		Service:    service,
		TableID:    pl.TableID,
		Covers:     pl.Covers,
		Number:     pl.Number,
		TradingDay: pl.TradingDay,
		OpenedBy:   pl.OpenedBy,
		OpenedAt:   e.At.UTC(),
		Taxes:      pl.Taxes.clone(),

		CashRoundingStep: pl.CashRoundingStep,
		CashRoundingRule: pl.CashRoundingRule,
	}
	return nil
}

// checkNumber refuses a daily number that could not have been given out
// (ADR-431): a number and its day come together or not at all, the number
// is positive and the day a real date. An order from before numbers has
// neither.
func checkNumber(number int64, day string) error {
	switch {
	case number == 0 && day == "":
		return nil
	case number < 1:
		return invalid("daily number %d is not positive", number)
	case day == "":
		return invalid("daily number %d has no trading day", number)
	}
	if _, err := time.Parse(time.DateOnly, day); err != nil {
		return invalid("trading day %q is not a date", day)
	}
	return nil
}

func (p *projector) addLine(e Event, pl LineAdded) error {
	if pl.Qty < 1 {
		return invalid("quantity %d is not positive", pl.Qty)
	}
	if strings.TrimSpace(pl.Name) == "" {
		return invalid("line has no name snapshot")
	}
	if pl.Course < 0 {
		return invalid("course %d is negative", pl.Course)
	}
	if err := pl.TaxRate.Validate(); err != nil {
		return invalid("tax rate: %v", err)
	}
	if err := p.checkPrice("unit price", pl.UnitPrice); err != nil {
		return err
	}
	for _, m := range pl.Modifiers {
		if err := p.checkModifier(m); err != nil {
			return err
		}
	}
	if err := checkNotBelowZero(e.Seq, pl.UnitPrice, pl.Modifiers); err != nil {
		return err
	}
	packing := p.zero()
	if !pl.Packing.IsZero() {
		if err := p.checkPrice("packing", pl.Packing); err != nil {
			return err
		}
		packing = pl.Packing
	}
	p.s.Lines = append(p.s.Lines, Line{
		ID:               e.Seq,
		ItemID:           pl.ItemID,
		Name:             pl.Name,
		Qty:              pl.Qty,
		UnitPrice:        pl.UnitPrice,
		Modifiers:        slices.Clone(pl.Modifiers),
		Course:           pl.Course,
		Station:          pl.Station,
		TaxRate:          pl.TaxRate,
		HSN:              pl.HSN,
		TaxExempt:        pl.TaxExempt,
		PriceIncludesTax: pl.PriceIncludesTax,
		Packing:          packing,
		Status:           LineStatusActive,
		CourseFired:      slices.Contains(p.s.FiredCourses, pl.Course),
	})
	return nil
}

// changeQty changes a line's quantity while the kitchen has not seen it.
// After that, a lower quantity would be a void with no approval, and a
// higher one would be charged but never sent: a void, or a new line, says
// what happened instead (ADR-073).
func (p *projector) changeQty(pl LineQtyChanged) error {
	l, err := p.activeLine(pl.LineID)
	if err != nil {
		return err
	}
	if l.Sent || l.CourseFired {
		return fmt.Errorf("%w: line %d", ErrLineInKitchen, l.ID)
	}
	if pl.From != l.Qty {
		return fmt.Errorf("%w: line %d has %d, event says %d", ErrQtyMismatch, l.ID, l.Qty, pl.From)
	}
	if pl.To < 1 || pl.To == pl.From {
		return invalid("quantity %d to %d is not a change to a positive quantity", pl.From, pl.To)
	}
	l.Qty = pl.To
	return nil
}

// modifyLine replaces the modifiers of a line the kitchen has not seen.
func (p *projector) modifyLine(pl LineModified) error {
	l, err := p.activeLine(pl.LineID)
	if err != nil {
		return err
	}
	if l.Sent || l.CourseFired {
		return fmt.Errorf("%w: line %d", ErrLineInKitchen, l.ID)
	}
	if !sameModifiers(pl.From, l.Modifiers) {
		return fmt.Errorf("%w: line %d", ErrModifiersMismatch, l.ID)
	}
	if sameModifiers(pl.To, pl.From) {
		return invalid("line %d: modifiers are unchanged", l.ID)
	}
	for _, m := range pl.To {
		if strings.TrimSpace(m.Name) == "" {
			return invalid("line %d: a modifier has no name snapshot", l.ID)
		}
		if err := p.checkModifier(m); err != nil {
			return err
		}
	}
	if err := checkNotBelowZero(l.ID, l.UnitPrice, pl.To); err != nil {
		return err
	}
	l.Modifiers = slices.Clone(pl.To)
	return nil
}

// checkModifier checks a modifier's currency and its kind (ADR-445). A plain
// choice keeps no kind on a line (OnLine), so a line rung today reads as one
// rung before kinds existed, and an echo of its choices matches. Its price
// may be below zero, a choice that takes money off; what the line comes to
// is checkNotBelowZero's (ADR-546).
func (p *projector) checkModifier(m Modifier) error {
	if !m.Kind.Valid() {
		return invalid("modifier %s: kind %q is none of choice, removal or allergy", m.Name, m.Kind)
	}
	if m.Kind == ModifierChoice {
		return invalid("modifier %s: a plain choice keeps no kind on a line", m.Name)
	}
	if m.Price.Currency != p.s.Currency {
		return invalid("modifier %s is in %q, the order is in %q", m.Name, m.Price.Currency, p.s.Currency)
	}
	return nil
}

// checkNotBelowZero refuses a line whose dish and choices come to less than
// nothing for one (ADR-546). Exactly nothing is a line, a dish given with its
// choices; below it, the line would take money and tax off the rest of the
// bill with nobody's approval. The quantity cannot change the sign, so one is
// checked. Every amount is in the order's currency by now.
func checkNotBelowZero(lineID int64, unit money.Amount, mods []Modifier) error {
	each := unit
	for _, m := range mods {
		var err error
		if each, err = each.Add(m.Price); err != nil {
			return fmt.Errorf("pricing line %d: %w", lineID, err) // as lineFigures says it
		}
	}
	if each.Minor < 0 {
		return fmt.Errorf("%w: line %d comes to %d for one", ErrLineBelowZero, lineID, each.Minor)
	}
	return nil
}

// sameModifiers compares two modifier lists in order. Order is part of the
// snapshot: it is how the ticket and the invoice print them.
func sameModifiers(a, b []Modifier) bool {
	return slices.Equal(a, b)
}

// endLine voids or comps a line. Both need a reason and an authoriser, and
// both are final: a voided line cannot be comped, or the reverse.
func (p *projector) endLine(lineID int64, to LineStatus, reason string, authorisedBy int64) error {
	l, err := p.activeLine(lineID)
	if err != nil {
		return err
	}
	if err := needReason(reason, authorisedBy); err != nil {
		return err
	}
	l.Status = to
	l.ReasonCode = reason
	l.AuthorisedBy = authorisedBy
	return nil
}

func (p *projector) discount(e Event, pl DiscountApplied) error {
	if err := p.checkScope(pl.Scope, pl.LineID, true); err != nil {
		return err
	}
	if strings.TrimSpace(pl.Reason) == "" {
		return invalid("discount has no reason")
	}
	d := Discount{
		Seq: e.Seq, Scope: pl.Scope, LineID: pl.LineID, Kind: pl.Kind,
		BasisPoints: pl.BasisPoints, Reason: pl.Reason, ActorID: e.ActorID, AuthorisedBy: pl.AuthorisedBy,
	}
	switch pl.Kind {
	case DiscountPercent:
		if pl.BasisPoints < 1 || pl.BasisPoints > 10000 || pl.Amount != nil {
			return invalid("a percentage discount needs 1 to 10000 basis points and no amount")
		}
	case DiscountAmount:
		if pl.Amount == nil || pl.BasisPoints != 0 {
			return invalid("an amount discount needs an amount and no basis points")
		}
		if err := p.checkPositive("discount", *pl.Amount); err != nil {
			return err
		}
		amount := *pl.Amount
		d.Amount = &amount
	default:
		return invalid("unknown discount kind %q", pl.Kind)
	}
	p.s.Discounts = append(p.s.Discounts, d)
	return nil
}

// removeDiscount marks the discount at pl.Seq removed (ADR-373). It must be
// a discount of this order, not removed already, and the order must still
// take changes to what was sold, as applying one needs.
func (p *projector) removeDiscount(pl DiscountRemoved) error {
	for i := range p.s.Discounts {
		d := &p.s.Discounts[i]
		if d.Seq != pl.Seq {
			continue
		}
		if d.Removed {
			return invalid("the discount at seq %d was removed already", pl.Seq)
		}
		if err := p.checkScope(d.Scope, d.LineID, false); err != nil {
			return err
		}
		d.Removed = true
		return nil
	}
	return invalid("no discount at seq %d", pl.Seq)
}

func (p *projector) note(e Event, pl NoteAdded) error {
	if err := p.checkScope(pl.Scope, pl.LineID, false); err != nil {
		return err
	}
	if strings.TrimSpace(pl.Text) == "" {
		return invalid("note is empty")
	}
	p.s.Notes = append(p.s.Notes, Note{Seq: e.Seq, Scope: pl.Scope, LineID: pl.LineID, Text: pl.Text})
	p.ticketsChanged(e.Seq, kitchenChange(pl, p.voided))
	return nil
}

// voided reports whether line id is voided.
func (p *projector) voided(id int64) bool {
	for i := range p.s.Lines {
		if p.s.Lines[i].ID == id {
			return p.s.Lines[i].Status == LineStatusVoided
		}
	}
	return false
}

// ticketsChanged marks the tickets already sent that touches picks
// (kitchenChange: those with a line voided or noted, every one for the
// order's note, those not served for a move) as changed by event seq
// (ADR-446, ADR-589). Nil marks none. A line not sent yet is on no ticket,
// so a change before a send marks nothing: the ticket goes out with it.
func (p *projector) ticketsChanged(seq int64, touches func(Ticket) bool) {
	if touches == nil {
		return
	}
	for i := range p.s.Tickets {
		if touches(p.s.Tickets[i]) {
			p.s.Tickets[i].ChangedSeq = seq
		}
	}
}

func (p *projector) fireCourse(pl CourseFired) error {
	if pl.Course < 1 {
		return invalid("course %d is not positive", pl.Course)
	}
	if slices.Contains(p.s.FiredCourses, pl.Course) {
		return fmt.Errorf("%w: course %d", ErrCourseAlreadyFired, pl.Course)
	}
	p.s.FiredCourses = append(p.s.FiredCourses, pl.Course)
	for i := range p.s.Lines {
		if p.s.Lines[i].Course == pl.Course {
			p.s.Lines[i].CourseFired = true
		}
	}
	return nil
}

func (p *projector) sendTicket(e Event, pl TicketSent) error {
	if pl.Station == "" || len(pl.LineIDs) == 0 {
		return invalid("a ticket needs a station and at least one line")
	}
	lines := make([]*Line, 0, len(pl.LineIDs))
	for _, id := range pl.LineIDs {
		l, err := p.line(id)
		if err != nil {
			return err
		}
		// A comped line is still made, so it can go to the kitchen: the
		// birthday dessert is comped before it is sent. A voided one is not.
		if l.Status == LineStatusVoided {
			return fmt.Errorf("%w: line %d is voided", ErrLineNotActive, id)
		}
		if l.Station != pl.Station {
			return invalid("line %d belongs to station %q, not %q", id, l.Station, pl.Station)
		}
		lines = append(lines, l)
	}
	for _, l := range lines {
		l.Sent = true
	}
	p.s.Tickets = append(p.s.Tickets, Ticket{
		Seq: e.Seq, Station: pl.Station, LineIDs: slices.Clone(pl.LineIDs), At: e.At.UTC(), Status: kitchen.TicketFired, SentBy: e.ActorID,
	})
	return nil
}

// validChannel reports whether c is one of the channels of docs/02-domain.md.
func validChannel(c Channel) bool {
	switch c {
	case ChannelCounter, ChannelQRTable, ChannelWeb, ChannelKiosk, ChannelAggregator:
		return true
	}
	return false
}

// needReason checks the two fields every void, comp and reopen carries.
func needReason(reason string, authorisedBy int64) error {
	if strings.TrimSpace(reason) == "" {
		return invalid("no reason given")
	}
	if authorisedBy == 0 {
		return invalid("not authorised by anyone")
	}
	return nil
}

// changesBill reports the events that change what the guest owes for what,
// or who the bill is to. None may follow an invoice, a reopen or not: the
// invoice already says what was sold and to whom (ADR-633), and a sale must
// never close bigger or smaller than its invoice. Payments, refunds, notes
// and the kitchen's events do not change the bill.
func changesBill(t Type) bool {
	switch t {
	case TypeLineAdded, TypeLineQtyChanged, TypeLineModified, TypeLineVoided, TypeLineComped, TypeDiscountApplied, TypeDiscountRemoved,
		TypeBuyerSet, TypeBuyerCleared,
		// Another order's dishes on the bill are dishes on the bill (ADR-644, 10).
		TypeOrderTookIn, TypeLineCarried:
		return true
	}
	return false
}

// afterClose reports the events a closed order still takes: a note, a
// reopen, a reprint or a receipt asked for after the payment (a counter sale
// closes as it is paid), and a credit note with the refunds that pay it out
// (ADR-083). None of them changes what was sold.
func afterClose(t Type) bool {
	switch t {
	case TypeOrderReopened, TypeNoteAdded, TypeInvoiceReprinted, TypeReceiptPrinted, TypeCreditNoteIssued, TypeRefundIssued:
		return true
	}
	return false
}

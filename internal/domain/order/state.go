package order

import (
	"time"

	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// Status is where an order is in its life, derived from its events.
type Status string

// The order statuses of docs/02-domain.md. Project produces every one but
// StatusHeld, which has no event yet; the order machine in transitions.go
// already allows it, so adding the event is all it will take.
const (
	StatusOpen     Status = "open"     // taking lines, nothing tendered
	StatusHeld     Status = "held"     // parked: kept aside, not being worked
	StatusSettling Status = "settling" // at least one live tender
	StatusClosed   Status = "closed"   // settled at a zero balance
	StatusReopened Status = "reopened" // closed once, open again for a correction
)

// LineStatus says whether a line still counts toward the bill.
type LineStatus string

// A line starts active and may end voided or comped, never both.
const (
	LineStatusActive LineStatus = "active"
	LineStatusVoided LineStatus = "voided" // taken off the bill: never made, or made in error
	LineStatusComped LineStatus = "comped" // given away: made and served, not charged
)

// PaymentStatus is where a tender is. A payment.tendered is captured when it
// is recorded, so Project never produces PaymentStatusPending: pending is the
// card terminal's state before any event exists, and belongs to phase 07.
type PaymentStatus string

// A tender is captured until it is voided or refunded in full.
const (
	PaymentStatusPending  PaymentStatus = "pending"
	PaymentStatusCaptured PaymentStatus = "captured"
	PaymentStatusVoided   PaymentStatus = "voided"
	PaymentStatusRefunded PaymentStatus = "refunded"
)

// State is an order as its events add up to. Project builds a fresh one on
// every call, and nothing in it aliases the events it came from.
type State struct {
	Channel  Channel
	Currency string
	// Service is how the order is served (ADR-146). Seating a takeaway at a
	// table makes it dine-in, so it never disagrees with the table.
	Service ServiceType
	TableID int64
	// Joined are the tables joined to TableID for one party (ADR-088), in
	// the order they were joined. Nil when the party is at one table.
	Joined []int64
	Covers int64
	// Number is the order's daily number, and TradingDay the day it counts
	// in (ADR-431): what the till, the kitchen and the guest call it. Zero
	// and empty on an order opened before numbers existed.
	Number     int64
	TradingDay string
	OpenedBy   int64
	OpenedAt   time.Time
	ClosedBy   int64     // 0 while the order is not closed
	ClosedAt   time.Time // zero while the order is not closed
	Status     Status

	LastSeq   int64     // the seq of the last event projected
	UpdatedAt time.Time // the time of the last event projected
	Reopens   int64     // how many times the order has been reopened

	// BillsPrinted is how many bills were printed before payment (ADR-434):
	// paper the guest was handed, which a void after it should be read
	// against.
	BillsPrinted int64

	// Invoiced is true once an invoice has been issued, and stays true
	// through a reopen, which corrects payments and never what was sold. It
	// is what refuses a second invoice.issued and any change to the bill,
	// and what Resume needs to carry a projection on.
	Invoiced bool

	// Taxes is how the order is taxed, as its order.opened recorded
	// (ADR-374), so that a projection carried on from this State uses them
	// and not the venue's of the moment. Nil on an order opened before it
	// was recorded.
	Taxes *TaxSnapshot
	// CashRoundingStep is the venue's cash rounding as the order opened
	// (ADR-377); zero or one is none.
	CashRoundingStep int64
	// CashRoundingRule is how an exact half step was settled as the order
	// opened (ADR-548); empty is half to even, as every order opened before
	// it was rung.
	CashRoundingRule money.Rule

	Lines        []Line     // in the order they were added
	Discounts    []Discount // line and order discounts, in the order applied
	Notes        []Note
	FiredCourses []int64 // in the order they were fired
	Tickets      []Ticket
	Tenders      []Tender // every tender, voided ones included
	Refunds      []Refund
	Invoices     []Invoice // every invoice issued; a bill has one (ADR-083)
	Credits      []Credit  // credit notes against the invoice, in order

	// JoinedInto is the bill this order's dishes went to when it joined
	// another party's (ADR-644, 6): nil for every other order. An order
	// that has it is closed, owes nothing and has no bill of its own.
	JoinedInto *JoinRef
	// Moved is the lines that left with that join, each as it stood then:
	// what it was, what it was worth here, whether it was comped and by
	// whom. They are not on this order: nothing sells, makes or stocks from
	// them, and no total counts them. Lines holds only what was voided
	// here before. LineEver finds either.
	Moved []Line
	// TookIn is the orders this bill has taken in, in the order it took
	// them: each one's dishes are among its Lines, marked CarriedFrom.
	TookIn []JoinRef

	// Buyer is who the bill is to (ADR-633): nil while nobody is named.
	// Set and cleared by its own events until the invoice, which keeps it;
	// from then on it is the invoice's, and does not change.
	Buyer *Buyer

	// RoundingStands is true once a credit note that says the bill's cash
	// rounding (CreditNoteIssued.BillRounding) stands on the bill, and
	// RoundingAtCredit is that rounding (ADR-544). From then on it is the
	// bill's rounding: it is not worked out again from what the credits
	// leave, so what is owed back is what the credit notes credit, against
	// the bill as it was paid. False and zero on a bill credited before.
	RoundingStands   bool
	RoundingAtCredit money.Amount

	Totals Totals

	// TaxDetail is the tax profile's full result for the bill as it stands:
	// every line's components and the rate-wise summary. It is what
	// invoice.issued stores as its tax_snapshot. Zero for an untaxed venue.
	TaxDetail tax.TaxResult
}

// Line is one line of the bill, with the price snapshot it was added at.
type Line struct {
	ID        int64 // the seq of its line.added
	ItemID    int64
	Name      string
	Qty       int64
	UnitPrice money.Amount
	Modifiers []Modifier
	Course    int64
	Station   string
	TaxRate   tax.Rate
	HSN       string
	TaxExempt bool
	// PriceIncludesTax is the line's price holding its tax on a bill that
	// adds tax on top (ADR-683), as it was added.
	PriceIncludesTax bool
	// Packing is the dish's packing for one, as the line was added, whatever
	// the service (ADR-627). PackingCharged is what of it is in Gross: Qty
	// times Packing while the order is takeaway or delivery, nothing while
	// it is dine-in. UnitPrice never has it.
	Packing        money.Amount
	PackingCharged money.Amount

	// CarriedFrom is the order and line this line was carried from when the
	// bill took that order in (ADR-644); zero for a line rung up here.
	CarriedFrom CarriedFrom

	Status       LineStatus
	ReasonCode   string // why it was voided or comped
	AuthorisedBy int64  // who voided or comped it
	CourseFired  bool   // its course has been fired
	Sent         bool   // it has gone to its station on a ticket
	// Done is the station's word that this dish is made, ahead of its
	// ticket (ADR-449): a cook taps it on the board. DoneAt is when.
	Done   bool
	DoneAt time.Time
	// DoneUnits is which of its portions are made, counted from 1, in order
	// (ADR-742). Every one of them is Done; a line marked done whole, as each
	// was before portions, is Done and names none.
	DoneUnits []int64

	// Gross is Qty × (UnitPrice + every modifier's Price, and Packing on
	// food that leaves), whatever the line's status, so a void or comp can
	// report what it was worth.
	Gross money.Amount
	// Discount is the sum of the line's own discounts. Zero unless active.
	Discount money.Amount
	// Net is what the line contributes to the bill before order discounts:
	// Gross less Discount while active, zero once voided or comped.
	Net money.Amount
	// OrderDiscount is the line's share of the order discounts, spread over
	// active lines in proportion to Net. Tax is charged on Net less this.
	OrderDiscount money.Amount
	// Tax is the tax on the line, from the venue's tax profile. Zero when
	// the venue is untaxed or the line is not active.
	Tax money.Amount
	// Due is what the guest pays for the line: Net less OrderDiscount, plus
	// Tax when the venue prices exclusive and the line's price does not
	// hold its tax already (ADR-683). The Due of the active lines sums to
	// Totals.Total exactly, which is what splitting a bill by item needs.
	Due money.Amount
}

// PackingEach is the packing in the line's price for one, as the bill
// stands: the line's packing on a takeaway or a delivery, nothing on
// dine-in (ADR-627). A unit is rung at UnitPrice, its choices and this.
// With none it is unset, which is what an invoice's line reads back as.
func (l Line) PackingEach() money.Amount {
	if l.PackingCharged.Minor > 0 {
		return l.Packing
	}
	return money.Amount{}
}

// Discount is a discount as applied, with the value it currently takes off.
// A percentage discount's Value follows the line or order it applies to, so a
// quantity change after a 10% discount keeps it at 10%.
type Discount struct {
	Seq         int64
	Scope       Scope
	LineID      int64
	Kind        DiscountKind
	BasisPoints int32
	Amount      *money.Amount
	Reason      string
	ActorID     int64
	// AuthorisedBy is who let it through; zero when not recorded (ADR-117).
	AuthorisedBy int64
	Value        money.Amount // zero when its line is no longer active, or once removed
	// Removed is true once a discount.removed named it (ADR-373): it stays
	// listed, for the history, and takes nothing off.
	Removed bool
}

// Note is free text on a line or the order.
type Note struct {
	Seq    int64
	Scope  Scope
	LineID int64
	Text   string
}

// Ticket is one send of lines to a station.
type Ticket struct {
	Seq     int64
	Station string
	LineIDs []int64
	At      time.Time
	// Status is where it is at the station: fired when sent, in progress
	// once a cook starts it (ADR-175), ready once bumped (ADR-090). StartedAt
	// and ReadyAt are when, zero otherwise; a ticket bumped without being
	// started has no StartedAt.
	Status    kitchen.TicketStatus
	StartedAt time.Time
	ReadyAt   time.Time
	// ServedAt is when the expo took it from the pass to the guest
	// (ADR-452): zero until it is served, and again once a Served is undone.
	ServedAt time.Time
	// SentBy is who sent it: the ticket.sent event's actor, 0 for a guest's
	// order sent from a table's phone (Phase 19 Task 13b2, ADR-446).
	SentBy int64
	// ChangedSeq is the last event since it was sent that changed what its
	// station makes or where it goes: one of its lines voided or noted, the
	// order noted, or, before it was served, the party moved to another
	// table (ADR-589). Zero for a ticket nothing has changed. Its quantities
	// and choices cannot change once sent (ErrLineInKitchen), so these are
	// all there is.
	ChangedSeq int64
}

// Tender is one payment.tendered and what has happened to it since.
type Tender struct {
	ID         int64 // the seq of its payment.tendered
	Method     PaymentMethod
	Amount     money.Amount
	Tip        money.Amount
	Reference  string
	TenderedBy int64
	// AuthorisedBy approved its tip over the venue's ceiling (ADR-261); zero
	// when the tip needed nobody.
	AuthorisedBy int64
	// Received is the cash handed over (ADR-624); zero when the payment
	// does not say, which a card, UPI or an older payment never does.
	Received   money.Amount
	Status     PaymentStatus
	Refunded   money.Amount // refunded against it so far
	VoidReason string
}

// Change is the cash handed back on a payment: what was handed over, less
// what it paid of the bill and its tip (ADR-624). Zero when nothing was
// handed back, and when the payment does not say what was handed over.
// The projection took Received only at Amount and Tip or more, so it is
// never below zero.
func (t Tender) Change() money.Amount {
	if t.Received.IsZero() {
		return money.Amount{Currency: t.Amount.Currency}
	}
	return money.Amount{Minor: t.Received.Minor - t.Amount.Minor - t.Tip.Minor, Currency: t.Amount.Currency}
}

// Refund is money given back against a tender.
type Refund struct {
	Seq              int64
	Amount           money.Amount
	AgainstPaymentID int64
	Reason           string
	AuthorisedBy     int64 // zero when not recorded (ADR-117)
}

// Invoice is an invoice issued for the order.
type Invoice struct {
	Seq       int64
	InvoiceNo string
	Series    string
	Reprints  int // copies printed since, each an invoice.reprinted
	// ReceiptPrinted is true once its original receipt has printed: with
	// the payment, unless the invoice was issued with NoReceipt, or on the
	// cashier's ask after it (receipt.printed, Phase 19 Task 9b).
	ReceiptPrinted bool
	// Buyer is who the invoice was issued to, from its price snapshot
	// (ADR-633): nil for an invoice to nobody named, and for one with no
	// snapshot. A credit note against the invoice must name the same.
	Buyer *Buyer
	// IssuedAt is when the invoice was issued, its own event's time: the
	// date a credit note against it gives (Phase 20 Task 64, CGST Rule 53
	// (1A)(g)), as its receipt printed it.
	IssuedAt time.Time
	// Rounding is the cash round-off the invoice printed (ADR-459): its
	// price snapshot's (ADR-482), or where that has none, the bill's as it
	// stood at issue, as zreport.InvoiceRounding reads it (Phase 20 Task
	// 65b). What a payment taken again rounds is beside it.
	Rounding money.Amount
}

// RoundingPaidAgain is the cash rounding a settled bill has beyond the
// round-off its invoice printed (Invoice.Rounding): what
// its payments came to over the invoice's TOTAL once a payment on it was
// voided after the invoice and the bill paid again in cash rounded anew
// (Phase 20 Task 65a), the invoice's round-off standing (ADR-550, 5). Zero
// while the bill owes anything or has no invoice, and on every bill paid
// once, whose snapshot took the bill's rounding. A bill owed back by a
// credit note whose rounding stands (ADR-544) keeps it: the rounding is the
// bill's as that note found it, and a refund still to give does not undo
// what the payments came to (Phase 20 Task 65b); one owed back by a note
// from before has none, its rounding worked out again from what is left.
func (s State) RoundingPaidAgain() money.Amount {
	zero := money.Amount{Currency: s.Currency}
	due := s.Totals.BalanceDue.Minor
	if !s.Invoiced || len(s.Invoices) == 0 || due > 0 || (due < 0 && !s.RoundingStands) {
		return zero
	}
	printed := s.Invoices[len(s.Invoices)-1].Rounding
	return money.Amount{Minor: s.Totals.Rounding.Minor - printed.Minor, Currency: s.Currency}
}

// InvoiceIssuedAt is when the bill's invoice numbered no was issued, as its
// own event says; zero where the bill has no invoice by that number.
func (s State) InvoiceIssuedAt(no string) time.Time {
	for _, in := range s.Invoices {
		if in.InvoiceNo == no {
			return in.IssuedAt
		}
	}
	return time.Time{}
}

// Totals are the money of the order, all in its currency.
//
//	Gross          sum of Gross over active lines, as priced
//	LineDiscounts  sum of line discounts over active lines
//	OrderDiscounts order-scope discounts, taken off Gross - LineDiscounts
//	Subtotal       Gross - LineDiscounts - OrderDiscounts, as priced: it
//	               includes tax when the venue prices inclusive, and
//	               the tax inside the price of an MRP line (ADR-683)
//	Taxable        the bill's value excluding tax
//	Tax            the tax on it, from the venue's tax profile
//	Total          Taxable + Tax: what the guest owes. Under inclusive
//	               pricing this equals Subtotal; under exclusive pricing
//	               it is Subtotal + the tax of the lines whose prices do
//	               not include it (ADR-683); untaxed, Subtotal
//	Paid           tenders that are not voided
//	Refunded       refunds issued
//	NetPaid        Paid - Refunded: what the venue has kept
//	Credited       what the credit notes take off the invoiced Total, as
//	               they print it: with the round-off the note that took a
//	               rounded bill to nothing booked back (ADR-695)
//	BalanceDue     Total - Credited - NetPaid; negative when the venue owes
//	               the guest
//	Tips           tips on tenders that are not voided, never in Paid
//	Voided, Comped the Gross of voided and comped lines, for reporting
//	Packing        the packing inside Gross: the active lines' packing as
//	               priced, before any discount. A memo, added to nothing
type Totals struct {
	Gross          money.Amount
	LineDiscounts  money.Amount
	OrderDiscounts money.Amount
	Subtotal       money.Amount
	Taxable        money.Amount
	Tax            money.Amount
	Total          money.Amount
	Paid           money.Amount
	Refunded       money.Amount
	NetPaid        money.Amount
	Credited       money.Amount
	BalanceDue     money.Amount
	// CashDue is the balance as cash settles it: rounded to the order's cash
	// rounding step, half to even (ADR-377). The same as BalanceDue with no
	// rounding, or with nothing owed.
	CashDue money.Amount
	// Rounding is what cash rounding added to or took off the bill once a
	// cash tender settled it: positive when the guest paid over the total.
	// Zero until then, and zero on a bill settled by card or UPI.
	Rounding money.Amount
	Tips     money.Amount
	Voided   money.Amount
	Comped   money.Amount
	// Packing is how much of Gross is packing (ADR-627): what a takeaway or
	// delivery order's active lines carry, as priced, before discounts. It
	// is inside Gross already and is added to nothing.
	Packing money.Amount
}

package order

import (
	"encoding/json"
	"fmt"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// Channel is where an order came from. It affects routing, prepayment and
// reporting, never the shape of the order.
type Channel string

// The channels of docs/02-domain.md.
const (
	ChannelCounter    Channel = "counter"
	ChannelQRTable    Channel = "qr_table"
	ChannelWeb        Channel = "web"
	ChannelKiosk      Channel = "kiosk"
	ChannelAggregator Channel = "aggregator"
)

// ServiceType is how an order is served to the guest: at a table, to take
// away, or delivered (ADR-146). Channel is where the order came from and this
// is where it goes, so a counter order may be any of the three.
type ServiceType string

// The service types. Takeaway and delivery have no table; dine-in may have
// one, or still be waiting for it to be picked.
const (
	ServiceDineIn   ServiceType = "dine_in"
	ServiceTakeaway ServiceType = "takeaway"
	ServiceDelivery ServiceType = "delivery"
)

// DefaultService is what an order opened without a service type is: dine-in
// when it has a table and takeaway when it has none. It is how orders opened
// before the field existed read, and what the service writes when a client
// leaves it out.
func DefaultService(tableID int64) ServiceType {
	if tableID != 0 {
		return ServiceDineIn
	}
	return ServiceTakeaway
}

func validService(s ServiceType) bool {
	switch s {
	case ServiceDineIn, ServiceTakeaway, ServiceDelivery:
		return true
	}
	return false
}

// Scope says whether a discount or note applies to one line or the whole
// order.
type Scope string

// The two scopes. A line-scoped event names its line in LineID.
const (
	ScopeLine  Scope = "line"
	ScopeOrder Scope = "order"
)

// DiscountKind says how a discount's value is expressed.
type DiscountKind string

// A percentage discount is in basis points; an amount discount is money.
const (
	DiscountPercent DiscountKind = "pct"
	DiscountAmount  DiscountKind = "amount"
)

// PaymentMethod is how a tender was paid.
type PaymentMethod string

// The tender methods a venue can take.
const (
	PaymentCash  PaymentMethod = "cash"
	PaymentCard  PaymentMethod = "card"
	PaymentUPI   PaymentMethod = "upi"
	PaymentOther PaymentMethod = "other"
)

// OrderOpened starts an order. It is always the event at seq 1.
//
// Currency fixes the currency of everything that follows: every price,
// discount, tender and refund on the order must be in it. It is set at open,
// from the venue, so that an order with no lines still has totals.
type OrderOpened struct {
	Channel  Channel `json:"channel"`
	Currency string  `json:"currency"`
	// Service is how it is served. Empty on an order opened before the field
	// existed: it reads as DefaultService of the table, and the event on disk
	// is not touched.
	Service  ServiceType `json:"service,omitempty"`
	TableID  int64       `json:"table_id,omitempty"` // 0 for an order with no table
	Covers   int64       `json:"covers"`
	OpenedBy int64       `json:"opened_by"`
	// Taxes is how the venue was taxed as the order opened (ADR-374): the
	// order is projected under these for the rest of its life. Nil on an
	// order opened before the field existed, which is projected under the
	// venue's taxes as they are now.
	Taxes *TaxSnapshot `json:"taxes,omitempty"`
	// CashRoundingStep is the venue's cash rounding as the order opened, in
	// minor units (ADR-377): 50 settles cash to the nearest fifty paise. Zero
	// or one is no rounding. It rides with the order as the taxes do.
	CashRoundingStep int64 `json:"cash_rounding_step,omitempty"`
	// CashRoundingRule is how the venue settled cash exactly half a step
	// between two (ADR-548): half up, 136.50 asking for 137, or half to
	// even. Empty on an order opened before the rule was the venue's, which
	// keeps half to even as it was rung. It rides with the order as the step
	// does.
	CashRoundingRule money.Rule `json:"cash_rounding_rule,omitempty"`
	// Number is the order's daily number, "#0142" wherever a screen or a
	// ticket names it (Phase 19 Task 5, ADR-431): one more than the last the
	// venue gave out on TradingDay, taken in the transaction that opens the
	// order. Zero on an order opened before numbers existed, which a screen
	// names by its table or its time instead.
	Number int64 `json:"number,omitempty"`
	// TradingDay is the venue's trading day the number belongs to,
	// "2026-11-03" (ADR-385): an order at 1 AM is the night before's. Empty
	// exactly when Number is zero.
	TradingDay string `json:"trading_day,omitempty"`
}

// Modifier is one modifier on a line, snapshotted when the line was added.
// Price is per unit of the line and may be zero. Kind is what it does to the
// dish, empty for a plain choice: so is every modifier on a line rung before
// kinds existed, and the event on disk is never touched (ADR-445).
type Modifier struct {
	ModifierID int64        `json:"modifier_id"`
	Name       string       `json:"name"`
	Price      money.Amount `json:"price"`
	Kind       ModifierKind `json:"kind,omitempty"`
}

// ModifierKind is what a modifier does to its dish (Phase 19 Task 13b1,
// ADR-445). A choice is how it is made ("Extra chutney", "Oat milk"); a
// removal takes something out of it ("No onion"); an allergy says what must
// not touch it ("Nut allergy"). The kitchen draws and prints a removal and an
// allergy apart, from this and never from the words.
type ModifierKind string

const (
	ModifierChoice  ModifierKind = "choice"
	ModifierRemoval ModifierKind = "removal"
	ModifierAllergy ModifierKind = "allergy"
)

// Valid reports whether k is one of the three. Empty is a choice, as a line
// keeps it.
func (k ModifierKind) Valid() bool {
	switch k {
	case "", ModifierChoice, ModifierRemoval, ModifierAllergy:
		return true
	}
	return false
}

// OnLine is k as a line keeps it: empty for a choice, so a line rung today
// with plain choices reads as one rung before kinds existed.
func (k ModifierKind) OnLine() ModifierKind {
	if k == ModifierChoice {
		return ""
	}
	return k
}

// Alert reports whether the kitchen must not miss it: a removal or an
// allergy.
func (k ModifierKind) Alert() bool {
	return k == ModifierRemoval || k == ModifierAllergy
}

// LineAdded adds a line. Its line ID is the event's Seq.
//
// Name, UnitPrice, every modifier and the tax facts are copies taken at the
// moment the line was added, not references to the menu: a price or a tax
// rate changed at 7pm does not touch a ticket opened at 6pm. See "Prices and
// the snapshot rule".
type LineAdded struct {
	ItemID    int64        `json:"item_id"`
	Name      string       `json:"name"`
	Qty       int64        `json:"qty"`
	UnitPrice money.Amount `json:"unit_price"`
	Modifiers []Modifier   `json:"modifiers"`
	Course    int64        `json:"course"`
	Station   string       `json:"station"`

	TaxRate   tax.Rate `json:"tax_rate"`             // GST and VAT; US sales tax takes the venue's jurisdiction
	HSN       string   `json:"hsn,omitempty"`        // GST: the item's HSN or SAC code
	TaxExempt bool     `json:"tax_exempt,omitempty"` // no tax, whatever the rate
	// PriceIncludesTax is a price that holds its tax on a bill that adds
	// tax on top: goods at a printed MRP, as their tax class had it when
	// the line was added (ADR-683). False on every line from before.
	PriceIncludesTax bool `json:"price_includes_tax,omitempty"`

	// Packing is what the dish's packing costs, for one, as the menu had it
	// when the line was added (ADR-627): carried whatever the service, and
	// in the price only while the order is takeaway or delivery. None on a
	// dish with none, and on every line from before.
	Packing money.Amount `json:"packing,omitzero"`
}

// LineQtyChanged changes a line's quantity. From is recorded so the timeline
// reads without replaying the order.
type LineQtyChanged struct {
	LineID int64 `json:"line_id"`
	From   int64 `json:"from"`
	To     int64 `json:"to"`
}

// LineModified replaces a line's modifiers: oat milk instead of dairy on a
// coffee not yet made. From is what the line had, so a terminal looking at a
// stale ticket is refused and the timeline reads without replaying.
//
// It is only for a line the kitchen has not seen: not sent, its course not
// fired. After that the item may already be made, and changing it is a void
// and a new line, which needs a manager and leaves both on the bill. ADR-071.
type LineModified struct {
	LineID int64      `json:"line_id"`
	From   []Modifier `json:"from"`
	To     []Modifier `json:"to"`
}

// ReasonEnteredInError is the reason code of a line taken off because it
// was rung up by mistake, with no manager (ADR-073). The Z-report counts
// these apart from a manager's voids.
const ReasonEnteredInError = "entered_in_error"

// LineVoided removes a line from the bill. The line stays in the stream
// forever; a void is visible to an audit and to the owner.
type LineVoided struct {
	LineID       int64  `json:"line_id"`
	ReasonCode   string `json:"reason_code"`
	AuthorisedBy int64  `json:"authorised_by"`
	// Station is where the line was sent, when it had been: the station's
	// display hears its void at once rather than at its next read (KDS-13,
	// ADR-392). Set by the service from the order, never by the till; empty
	// on a line never sent and on voids from before it.
	Station string `json:"station,omitempty"`
}

// LineComped gives a line away. Unlike a void, the item was made and served,
// so it still counts for stock and for the kitchen.
type LineComped struct {
	LineID       int64  `json:"line_id"`
	ReasonCode   string `json:"reason_code"`
	AuthorisedBy int64  `json:"authorised_by"`
}

// DiscountApplied takes money off a line or the order.
//
// Exactly one of BasisPoints and Amount is meaningful, chosen by Kind:
// BasisPoints for DiscountPercent (1000 = 10.00%), Amount for DiscountAmount.
// Amount is a pointer so that "no amount" is absent from the JSON rather than
// a zero Amount with no currency.
type DiscountApplied struct {
	Scope       Scope         `json:"scope"`
	LineID      int64         `json:"line_id,omitempty"` // set when Scope is ScopeLine
	Kind        DiscountKind  `json:"kind"`
	BasisPoints int32         `json:"basis_points,omitempty"`
	Amount      *money.Amount `json:"amount,omitempty"`
	Reason      string        `json:"reason"`
	// AuthorisedBy is the staff member whose permission or PIN let it
	// through (ADR-117). Zero on a discount recorded before it was kept.
	AuthorisedBy int64 `json:"authorised_by,omitempty"`
}

// DiscountRemoved takes a discount off again (ADR-373): the one applied at
// Seq. The discount stays in the stream and in the order's history; from
// here on it takes nothing off. Without it a discount larger than what was
// left trapped the order: a line under it could not be voided or comped,
// and the only way out was to pay. Like giving one, taking one off is a
// manager's: AuthorisedBy is who let it through.
type DiscountRemoved struct {
	Seq    int64  `json:"seq"`
	Reason string `json:"reason,omitempty"`
	// AuthorisedBy is the staff member whose permission or PIN let it
	// through (ADR-117).
	AuthorisedBy int64 `json:"authorised_by,omitempty"`
}

// NoteAdded attaches free text to a line or the order: "no onions", "birthday
// at table 4".
type NoteAdded struct {
	Scope  Scope  `json:"scope"`
	LineID int64  `json:"line_id,omitempty"` // set when Scope is ScopeLine
	Text   string `json:"text"`
}

// CourseFired tells the kitchen to start a course.
type CourseFired struct {
	Course int64 `json:"course"`
}

// TicketSent sends lines to a station's display or printer.
type TicketSent struct {
	Station string  `json:"station"`
	LineIDs []int64 `json:"line_ids"`
}

// PaymentTendered records money taken. Its payment ID is the event's Seq.
//
// Tip is separate from Amount and never folded into it: Amount settles the
// bill, Tip is owed to staff. A tender with no tip carries a zero Tip in the
// order's currency.
//
// Received is the cash the guest handed over, whole (ADR-624): at least
// Amount and Tip, the rest being the change, which is never stored but
// worked out from the three. Only cash has it. Absent on a card or UPI
// payment, on every payment from before it, and from a till that did not
// say, and then nothing is known of the notes: such a payment prints as
// it always did. It moves no total, the drawer's included: what stays in
// the drawer is Amount and Tip, whatever was handed over.
type PaymentTendered struct {
	Method     PaymentMethod `json:"method"`
	Amount     money.Amount  `json:"amount"`
	Tip        money.Amount  `json:"tip"`
	Reference  string        `json:"reference,omitempty"` // card slip, UPI ref
	TenderedBy int64         `json:"tendered_by"`
	// AuthorisedBy is the manager who let through a tip over the venue's
	// ceiling (ADR-261); absent when the tip needed nobody. The service
	// enforces the ceiling: the projection does not know the venue's rules.
	AuthorisedBy int64        `json:"authorised_by,omitempty"`
	Received     money.Amount `json:"received,omitzero"`
}

// PaymentVoided cancels a tender before the order closed, such as a card
// charged twice by mistake.
type PaymentVoided struct {
	PaymentID    int64  `json:"payment_id"`
	Reason       string `json:"reason"`
	AuthorisedBy int64  `json:"authorised_by"`
}

// InvoiceIssued records the invoice number allocated to the order.
//
// TaxSnapshot is everything the tax profile used to compute the invoice: the
// State.TaxDetail at the moment of issue, a tax.TaxResult as JSON. It is held
// raw so the invoice keeps exactly what was printed, whatever later builds
// make of the type.
//
// Prices is the rest of the printed invoice as it stood at issue: who sold,
// each line as billed, and the totals. A reprint renders from it, never from
// today's menu, venue or projection. Invoices issued before it existed
// (phase 07, Task 3) have none.
//
// NoReceipt is true when the venue prints a receipt only when asked (Phase
// 19 Task 9b): none printed with the payment, and a receipt.printed may
// print the original once. Absent, as on every invoice before it, the
// receipt printed with the payment.
type InvoiceIssued struct {
	InvoiceNo   string          `json:"invoice_no"`
	Series      string          `json:"series"`
	TaxSnapshot json.RawMessage `json:"tax_snapshot"`
	Prices      *InvoicePrices  `json:"prices,omitempty"`
	NoReceipt   bool            `json:"no_receipt,omitempty"`
}

// ReceiptPrinted is the original receipt of an invoice issued with
// NoReceipt, printed because the cashier asked on the paid panel (Phase 19
// Task 9b). It prints once; after it, paper is a copy (invoice.reprinted).
// It changes no money and allocates nothing.
type ReceiptPrinted struct {
	InvoiceNo string `json:"invoice_no"`
}

// BillPrinted is the bill printed before payment, for the guest to read at
// the table or the counter (Phase 19 Task 6c, ADR-434). It carries what the
// paper says, so the record is the bill as the guest saw it. It has no
// number: the invoice is numbered at settlement (ADR-078), and this is "BILL
// - NOT A TAX INVOICE". It changes nothing the guest owes.
type BillPrinted struct {
	// Prices is the bill as printed: the venue, every active line and the
	// totals, as an invoice's snapshot is built. Its total is the order's.
	Prices InvoicePrices `json:"prices"`
	// TaxSnapshot is the tax worked out for the bill, for its rate-wise
	// summary, as invoice.issued carries it.
	TaxSnapshot json.RawMessage `json:"tax_snapshot,omitempty"`
}

// InvoicePrices is the price snapshot on an invoice.
type InvoicePrices struct {
	Seller InvoiceSeller `json:"seller"`
	Lines  []InvoiceLine `json:"lines"`
	// The bill's totals at issue, as Totals names them.
	Gross          money.Amount `json:"gross"`
	LineDiscounts  money.Amount `json:"line_discounts"`
	OrderDiscounts money.Amount `json:"order_discounts"`
	Subtotal       money.Amount `json:"subtotal"`
	Taxable        money.Amount `json:"taxable"`
	// Exempt is what the bill's exempt lines were worth, excluding tax, as
	// it was issued (ADR-696): inside Taxable, and printed apart as
	// "Exempt value", the "Taxable value" being the rest (TaxedValue).
	// Absent where there was none, and on every snapshot from before.
	Exempt money.Amount `json:"exempt,omitzero"`
	Tax    money.Amount `json:"tax"`
	Total  money.Amount `json:"total"`
	// Rounding is what cash rounding added to or took off the total as the
	// bill was settled in cash (ADR-377); zero otherwise. Total plus
	// Rounding is what was paid.
	Rounding money.Amount `json:"rounding,omitempty"`
	// Buyer is who the document is to, as the order named them when it was
	// issued (ADR-633): nil where it named nobody, and on every document
	// from before. The projection refuses one that is not the order's.
	Buyer *Buyer `json:"buyer,omitempty"`
}

// RoundedTotal is the total as the bill was settled: the invoice's total
// with its cash rounding (ADR-377), what a receipt's TOTAL prints under its
// round-off line (Phase 19 Task 15c). Nothing rounded, it is the total; a
// snapshot keeps a zero rounding with no currency, so zero is not added.
func (p InvoicePrices) RoundedTotal() (money.Amount, error) {
	if p.Rounding.IsZero() {
		return p.Total, nil
	}
	sum, err := p.Total.Add(p.Rounding)
	if err != nil {
		return money.Amount{}, fmt.Errorf("the total %s with its rounding: %w", p.Total, err)
	}
	return sum, nil
}

// InvoiceSeller is the venue as the invoice names it, at issue.
type InvoiceSeller struct {
	Name         string `json:"name"`
	LegalName    string `json:"legal_name"`
	TaxProfile   string `json:"tax_profile"`
	Registration string `json:"registration,omitempty"` // GSTIN, VAT number
	StateCode    string `json:"state_code,omitempty"`   // GST place of supply
	// FSSAI is the venue's food licence number as the document was issued
	// (Phase 19 Task 15a): empty for a venue without one, and for anything
	// issued before the venue gave it, which a reprint keeps.
	FSSAI string `json:"fssai,omitempty"`
	// Address, Phone and Email are where the venue is and how it is
	// reached, as the document was issued (Phase 20 Task 28a): the address
	// a line to a printed line. Absent for a venue that had given none, and
	// for anything issued before it did, which a reprint keeps.
	Address []string `json:"address,omitempty"`
	Phone   string   `json:"phone,omitempty"`
	Email   string   `json:"email,omitempty"`
}

// InvoiceLine is one active line of the bill as it was invoiced.
type InvoiceLine struct {
	LineID    int64        `json:"line_id"`
	Name      string       `json:"name"`
	Qty       int64        `json:"qty"`
	UnitPrice money.Amount `json:"unit_price"`
	Modifiers []Modifier   `json:"modifiers,omitempty"`
	// Packing is the packing in the line's price, for one: on a takeaway or
	// a delivery whose dish has one (ADR-627). A unit was sold at UnitPrice,
	// its choices and this. None on dine-in and on every invoice before.
	Packing       money.Amount `json:"packing,omitzero"`
	HSN           string       `json:"hsn,omitempty"`
	Gross         money.Amount `json:"gross"`
	Discount      money.Amount `json:"discount"`
	OrderDiscount money.Amount `json:"order_discount"`
	Tax           money.Amount `json:"tax"`
	Due           money.Amount `json:"due"`
	// PriceIncludesTax: the line's price held its tax on a bill that added
	// tax to the others, goods at a printed MRP (ADR-683): the engine's own
	// mark, so never on a bill whose prices all hold their tax, nor under
	// US sales tax. The paper says so under the line (ADR-685).
	PriceIncludesTax bool `json:"price_includes_tax,omitempty"`
}

// InvoiceReprinted records a copy of an issued invoice printed again. It
// allocates nothing: the copy carries the original number. It needs a
// reason and whoever allowed it, and it may follow a close, so a reprint of
// last week's bill is on that bill's own timeline.
type InvoiceReprinted struct {
	InvoiceNo    string `json:"invoice_no"`
	Reason       string `json:"reason"`
	AuthorisedBy int64  `json:"authorised_by"`
}

// RefundIssued returns money against a captured payment.
type RefundIssued struct {
	Amount           money.Amount `json:"amount"`
	AgainstPaymentID int64        `json:"against_payment_id"`
	Reason           string       `json:"reason"`
	// AuthorisedBy is who let it through (ADR-117); zero on an older refund.
	AuthorisedBy int64 `json:"authorised_by,omitempty"`
}

// OrderClosed settles the order.
type OrderClosed struct {
	ClosedBy int64 `json:"closed_by"`
}

// OrderReopened reopens a closed order. It needs a reason and a manager,
// because it is how a settled bill gets changed.
type OrderReopened struct {
	Reason       string `json:"reason"`
	AuthorisedBy int64  `json:"authorised_by"`
}

// OrderHeld parks an open order: the guest has stepped away, the table is
// waiting on someone. A held order takes nothing but notes until it is
// resumed, so nobody adds to a ticket they did not mean to (ADR-074). Only
// an open order can be held; one with money on it is being settled.
type OrderHeld struct{}

// OrderResumed takes an order off hold.
type OrderResumed struct{}

// EventType implementations: each payload names its own type.

func (OrderOpened) EventType() Type      { return TypeOrderOpened }
func (LineAdded) EventType() Type        { return TypeLineAdded }
func (LineQtyChanged) EventType() Type   { return TypeLineQtyChanged }
func (LineModified) EventType() Type     { return TypeLineModified }
func (LineVoided) EventType() Type       { return TypeLineVoided }
func (LineComped) EventType() Type       { return TypeLineComped }
func (DiscountApplied) EventType() Type  { return TypeDiscountApplied }
func (DiscountRemoved) EventType() Type  { return TypeDiscountRemoved }
func (NoteAdded) EventType() Type        { return TypeNoteAdded }
func (CourseFired) EventType() Type      { return TypeCourseFired }
func (TicketSent) EventType() Type       { return TypeTicketSent }
func (PaymentTendered) EventType() Type  { return TypePaymentTendered }
func (PaymentVoided) EventType() Type    { return TypePaymentVoided }
func (InvoiceIssued) EventType() Type    { return TypeInvoiceIssued }
func (RefundIssued) EventType() Type     { return TypeRefundIssued }
func (OrderClosed) EventType() Type      { return TypeOrderClosed }
func (OrderReopened) EventType() Type    { return TypeOrderReopened }
func (OrderHeld) EventType() Type        { return TypeOrderHeld }
func (OrderResumed) EventType() Type     { return TypeOrderResumed }
func (InvoiceReprinted) EventType() Type { return TypeInvoiceReprinted }
func (BillPrinted) EventType() Type      { return TypeBillPrinted }
func (ReceiptPrinted) EventType() Type   { return TypeReceiptPrinted }
func (CreditNoteIssued) EventType() Type { return TypeCreditNoteIssued }
func (BuyerSet) EventType() Type         { return TypeBuyerSet }
func (BuyerCleared) EventType() Type     { return TypeBuyerCleared }

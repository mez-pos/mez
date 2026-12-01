// Package zreport works out a shift's Z-report (phase 09, Task 3a) from the
// order events recorded in it. It only adds up: every figure is taken from
// the projection or an event's payload, never recomputed from prices, so the
// report says what the invoices and payments said.
//
// What belongs to the shift is decided by where each event was stamped
// (ADR-094):
//
//   - a sale is an invoice issued in the shift, measured as the bill stood
//     at that moment;
//   - a credit note, void, comp, payment, payment void or refund belongs to
//     the shift it was recorded in, whichever shift the bill was opened or
//     invoiced in.
//
// Build is pure; storing, numbering and printing it is internal/service.
// Under it, SumEach adds the events up into Sums, a value that adds, and
// Finish makes Sums the report: the sums of some orders added to the sums
// of the others finish to the report of them all (ADR-563).
package zreport

import (
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// Report is a shift's figures. Every money field is in the venue's currency.
type Report struct {
	Currency string `json:"currency"`

	// Sales are the bills invoiced in the shift, as invoiced.
	Sales    Sales    `json:"sales"`
	Invoices Invoices `json:"invoices"`

	ByCategory []Group `json:"by_category"`
	ByItem     []Group `json:"by_item"`
	ByChannel  []Group `json:"by_channel"`
	// ByService is the bills by how they were served: dine-in, takeaway or
	// delivery (ADR-146). A report issued before it was counted has none.
	ByService []Group `json:"by_service"`
	ByStaff   []Group `json:"by_staff"` // by who opened the bill

	Discounts Tally `json:"discounts"` // on the bills invoiced
	// Packing is how much of the sales' gross was packing: what takeaway
	// and delivery bills had in their dishes' prices, as priced, before any
	// discount, and how many bills had any (ADR-632). It is inside Gross
	// and every row already, and is added to nothing. A report issued
	// before it was counted has none.
	Packing     Tally        `json:"packing"`
	Comps       Tally        `json:"comps"`        // lines given away, at their gross
	Voids       Tally        `json:"voids"`        // lines a manager took off, at their gross
	Removed     []StaffTally `json:"removed"`      // lines rung up by mistake, by who removed them
	CreditNotes Tally        `json:"credit_notes"` // sales reversed, tax included
	Refunds     Tally        `json:"refunds"`      // money handed back
	Reprints    int64        `json:"reprints"`     // invoice copies printed

	// Taxes is the tax invoiced less the tax credited, per component and rate.
	Taxes []TaxLine `json:"taxes"`

	Payments []Payment    `json:"payments"` // by method, net of voids and refunds; tips apart
	Tips     money.Amount `json:"tips"`     // owed to staff; never in sales or payments
	// TipsBy is Tips by who took the payment, the most first; Count is their
	// payments that carried a tip. A report issued before it was counted
	// has none.
	TipsBy []StaffTally `json:"tips_by"`
	// TipsApproved is the tips in Tips that were over the venue's ceiling
	// and let through by a manager (ADR-261). A report issued before it was
	// counted has none.
	TipsApproved Tally `json:"tips_approved"`

	Balance Balance `json:"balance"`
}

// Sales is a set of bills as invoiced. Gross less Discounts is Net; Net is
// Taxable plus any tax priced into it; Total is what the guests owed.
type Sales struct {
	Bills     int64        `json:"bills"`
	Gross     money.Amount `json:"gross"`
	Discounts money.Amount `json:"discounts"`
	Net       money.Amount `json:"net"`
	Taxable   money.Amount `json:"taxable"`
	Tax       money.Amount `json:"tax"`
	Total     money.Amount `json:"total"`
	// NetOfCredits is Total less the credit notes issued in the shift.
	NetOfCredits money.Amount `json:"net_of_credits"`
	// Covers is the guests on those bills, as each was counted when its
	// invoice was issued: at seating, or again since (order.covers_changed,
	// ADR-644). A takeaway or a party nobody counted adds none.
	Covers int64 `json:"covers"`
}

// Invoices is the run of invoice numbers issued in the shift: the first and
// the last issued, by when. A shift a restore fell in, or whose prefix was
// changed, has numbers of two series, and the text of a number says nothing
// of which came first (ADR-691). FirstAt and LastAt are absent on a report
// issued before they were kept.
type Invoices struct {
	Count   int64     `json:"count"`
	First   string    `json:"first,omitempty"`
	Last    string    `json:"last,omitempty"`
	FirstAt time.Time `json:"first_at,omitzero"`
	LastAt  time.Time `json:"last_at,omitzero"`
}

// Group is sales under one heading: a category, an item, a channel, a way
// of serving, a staff member. Qty is units for a category or item and bills otherwise.
type Group struct {
	Key       string       `json:"key"`
	Name      string       `json:"name"`
	Qty       int64        `json:"qty"`
	Gross     money.Amount `json:"gross"`
	Discounts money.Amount `json:"discounts"`
	Net       money.Amount `json:"net"`
	Tax       money.Amount `json:"tax"`
	Total     money.Amount `json:"total"`
}

// Tally is how many of something, and what they came to.
type Tally struct {
	Count  int64        `json:"count"`
	Amount money.Amount `json:"amount"`
}

// StaffTally is a tally for one staff member.
type StaffTally struct {
	StaffID int64 `json:"staff_id"`
	Tally
}

// TaxLine is one tax component at one rate over the shift.
type TaxLine struct {
	Name    string       `json:"name"`
	Rate    tax.Rate     `json:"rate"`
	Taxable money.Amount `json:"taxable"`
	Amount  money.Amount `json:"amount"`
}

// Payment is one method over the shift.
type Payment struct {
	Method   order.PaymentMethod `json:"method"`
	Count    int64               `json:"count"` // tenders taken
	Taken    money.Amount        `json:"taken"`
	Voided   money.Amount        `json:"voided"`
	Refunded money.Amount        `json:"refunded"`
	Net      money.Amount        `json:"net"` // taken less voided and refunded
}

// Balance sets what was paid against what was sold. Difference is zero on a
// day whose bills were all paid and invoiced within it, with no cash
// rounding; Parts says where any other difference came from.
type Balance struct {
	Payments   money.Amount `json:"payments"`   // every method's net
	Sales      money.Amount `json:"sales"`      // Sales.NetOfCredits
	Difference money.Amount `json:"difference"` // Payments less Sales
	// Parts is the Difference by where it came from (EC-6, ADR-549). Nil on
	// a report issued before it was counted, which says only the
	// Difference.
	Parts *Parts `json:"parts,omitempty"`
}

// Parts is a report's Difference, line by line: Rounding plus TakenOnOpen,
// less TakenEarlier, plus Other, is the Difference to the paisa.
type Parts struct {
	// Rounding is the cash rounding on the bills invoiced in the report, as
	// each invoice printed it (ADR-550): what cash added (above zero) or
	// took off; and what a bill's payments taken again after its invoice
	// moved of it (RoundingMoved, Phase 20 Task 65b), as the copy for that
	// payment printed it. The sales file's round-off and the Tally Round off
	// say it.
	Rounding money.Amount `json:"rounding"`
	// TakenOnOpen is the money taken in the report on bills not invoiced
	// by its end: a deposit on a table still open, a share of a split.
	TakenOnOpen money.Amount `json:"taken_on_open"`
	// TakenEarlier is the money taken before the report on the bills
	// invoiced in it, and not voided since: sold here, paid for there.
	TakenEarlier money.Amount `json:"taken_earlier"`
	// Other is what is left: money taken, refunded or still owed on bills
	// invoiced before the report or reopened in it. Zero on a day with
	// none of those.
	Other money.Amount `json:"other"`
}

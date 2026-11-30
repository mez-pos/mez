package escpos

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// CreditNote is the guest's copy of a credit note (ADR-083), laid out from
// the note's own snapshot: what was credited against which invoice, the
// tax on it, and where the money went back.
type CreditNote struct {
	CreditNo         string
	AgainstInvoiceNo string
	// AgainstInvoiceAt is when that invoice was issued, in the venue's zone:
	// its date is printed with its number (CGST Rule 53 (1A)(g)). Zero
	// prints the number alone.
	AgainstInvoiceAt time.Time
	IssuedAt         time.Time // in the venue's zone
	OrderRef         string
	Seller           order.InvoiceSeller
	// Buyer is who the credit note is to, its invoice's buyer (ADR-633, 5);
	// nil where the invoice named nobody.
	Buyer   *order.Buyer
	Reason  string
	Lines   []order.CreditLine
	Taxable money.Amount
	Tax     money.Amount
	Total   money.Amount
	// Exempt is what the note credits of exempt lines, excluding tax: said
	// apart above the Taxable value, which is the rest (ADR-696).
	Exempt     money.Amount
	Components []tax.ComponentTotal
	// RoundOff is the bill's cash rounding the note books back (ADR-695),
	// on the note that takes a rounded bill to nothing: it prints as the
	// invoice's did, and the CREDIT under it is what went back. Zero on
	// every other note.
	RoundOff money.Amount
	Refunds  []CreditRefund
	Kick     bool // cash went back: open the drawer as it prints
	// Header and Footer are the venue's own lines (Template), as on a receipt:
	// the barcode and the optional parts of a receipt are not theirs to hide
	// here, a credit note having no choices or order reference of its own.
	Header []string
	Footer []string
	// Logo is the venue's logo above its name, as on a receipt (ADR-468).
	Logo *Bitmap
}

// againstLines names the note's invoice by its number and the date it was
// issued, as its receipt dated it (dateLayout's day): "Against invoice
// INV/26-27/000042 of 16/11/2026" on a line where it fits, and where it
// does not the date on a line of its own under the number, "of 16/11/2026",
// so it is never broken between "of" and the date. A zero date names the
// number alone, as every note did before.
func againstLines(no string, at time.Time, w int) []string {
	parts := []string{"Against invoice " + no}
	if !at.IsZero() {
		parts = append(parts, "of "+at.Format(paperDate))
	}
	if one := strings.Join(parts, " "); len(Printable(one)) <= w {
		return []string{Printable(one)}
	}
	var lines []string
	for _, p := range parts {
		lines = append(lines, wrap(p, w)...)
	}
	return lines
}

// paperDate is a date as the paper prints one: the day of dateLayout.
const paperDate = "02/01/2006"

// CreditRefund is money back against one payment.
type CreditRefund struct {
	Method    order.PaymentMethod
	Reference string
	Amount    money.Amount
}

// Layout lays the credit note out for p and ends it with a partial cut.
func (c CreditNote) Layout(p Paper) ([]byte, error) {
	w := p.Columns
	b := New()
	if c.Kick {
		b.KickDrawer(DrawerPin2, 2)
	}
	logo(b, c.Logo, p)
	b.Align(Center)
	seller(b, c.Seller, w)
	for _, l := range textLines(c.Header, w) {
		b.Line(l)
	}
	b.Feed(1).Bold(true).Size(1, 2).Line("CREDIT NOTE").Size(1, 1).Bold(false).Align(Left)
	numberAndDate(b, c.CreditNo, c.IssuedAt, w)
	for _, l := range againstLines(c.AgainstInvoiceNo, c.AgainstInvoiceAt, w) {
		b.Line(l)
	}
	if c.Seller.StateCode != "" {
		b.Line("Place of supply  " + c.Seller.StateCode)
	}
	if c.OrderRef != "" {
		b.Line(c.OrderRef)
	}
	billedTo(b, c.Buyer, c.Seller.TaxProfile, w)
	for _, l := range wrap("Reason: "+c.Reason, w) {
		b.Line(l)
	}

	b.Line(rule('-', w))
	// The bill's column model without its rate: a credited line is not a
	// count at a price (a discount's share, a part of a line), and its
	// snapshot carries none (Phase 19 Task 15b1).
	items := make([]item, len(c.Lines))
	for i, l := range c.Lines {
		// Whole units say how many; a share of an amount says it is part.
		items[i] = item{name: l.Name + " (part)", amount: amountText(l.Amount, false)}
		if l.Qty > 0 {
			items[i].qty, items[i].name = strconv.FormatInt(l.Qty, 10), l.Name
		}
		// What is given back held its tax, as its invoice said (ADR-685).
		if l.PriceIncludesTax {
			items[i].notes = []string{priceIncludesTax}
		}
	}
	cols := columnsFor(p, items, false)
	cols.header(b)
	for _, it := range items {
		cols.row(b, it)
	}
	b.Line(rule('-', w))
	if len(c.Components) > 0 {
		if !c.Exempt.IsZero() {
			total(b, "Exempt value", c.Exempt, w)
		}
		total(b, "Taxable value", money.Amount{Minor: c.Taxable.Minor - c.Exempt.Minor, Currency: c.Taxable.Currency}, w)
		for _, comp := range c.Components {
			total(b, fmt.Sprintf("%s %s", comp.Name, rateText(comp.Rate)), comp.Amount, w)
		}
	}
	// The round-off booked back, with its sign as the invoice printed it,
	// then the CREDIT as refunded, so the paper adds up to the refunds under
	// it (ADR-695), as the invoice adds up to its tenders (ADR-459).
	credit := c.Total
	if !c.RoundOff.IsZero() {
		total(b, "Round off", c.RoundOff, w)
		credit = money.Amount{Minor: c.Total.Minor + c.RoundOff.Minor, Currency: c.Total.Currency}
	}
	b.Line(rule('=', w)).Bold(true).Size(1, 2)
	for _, s := range columns("CREDIT", amountText(credit, true), w) {
		b.Line(s)
	}
	b.Size(1, 1).Bold(false).Line(rule('=', w))
	for _, r := range c.Refunds {
		label := "Refunded to " + methodWord(r.Method)
		if r.Reference != "" {
			label += " " + r.Reference
		}
		total(b, label, r.Amount, w)
	}
	b.Feed(1).Align(Center).Barcode(Printable(c.CreditNo), 60)
	for _, l := range textLines(c.Footer, w) {
		b.Line(l)
	}
	b.Align(Left).Feed(2)
	return b.Cut(true).Bytes()
}

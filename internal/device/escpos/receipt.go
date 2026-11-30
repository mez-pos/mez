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

// Receipt is a customer's copy of an invoice, from the invoice's own
// snapshots (ADR-078): nothing here is recomputed, only laid out.
//
// A Receipt with no InvoiceNo is a bill printed before payment. It has no
// number, because numbers come with the settling payment, and it says in
// capitals that it is not a tax invoice (under the GST composition scheme,
// not a bill of supply).
type Receipt struct {
	InvoiceNo string
	IssuedAt  time.Time // in the venue's zone; the layout prints it as given
	OrderRef  string    // the order's daily number, "#0142" (ADR-431); empty for one from before numbers
	Table     int64     // 0 for a counter sale
	Prices    order.InvoicePrices
	Taxes     []tax.ComponentTotal // the rate-wise summary from the tax snapshot
	Tenders   []order.Tender       // voided ones are left off
	Due       money.Amount         // a bill's balance after its payments so far; printed only on a bill with one (ADR-434)
	Copy      bool                 // a reprint: marked DUPLICATE, same number
	// PaidAgain is when the bill was paid again, a payment on it voided
	// after its invoice and the balance taken again (ADR-084, Phase 20
	// Task 65a): this paper is a copy of the invoice (Copy) for the
	// payments as they now stand, and says above them when they were
	// taken. Zero on every other receipt.
	PaidAgain time.Time
	// PaidRounding is the cash rounding of the payment taken again, beyond
	// the round-off the invoice printed, which stands (ADR-550, 5): said
	// under the payments, so they add up to the TOTAL above with it. Zero
	// where none, and on every other receipt.
	PaidRounding money.Amount
	Template     Template // what the venue adds, and which optional parts print
	Kick         bool     // open the cash drawer as the receipt starts: cash was taken
	// PayLink is the bill's one QR (Phase 19 Task 15c): a upi://pay link
	// for what is due, read by the guest's phone. Empty prints none, and an
	// invoice, which is paid, never prints it.
	PayLink string
	// EBill is the invoice's one QR (Phase 19 Task 15d2a): where its
	// e-bill opens on a guest's phone, in place of the number's barcode.
	// Empty (no address guests reach from outside) prints the barcode; a
	// bill before payment never prints it.
	EBill string
	// Logo is the venue's logo, printed above its name (Phase 19 Task 16b1,
	// ADR-468); nil prints none.
	Logo *Bitmap
}

// Layout lays the receipt out for p and ends it with a partial cut.
func (r Receipt) Layout(p Paper) ([]byte, error) {
	w := p.Columns
	b := New()
	if r.Kick {
		// First, so the drawer opens while the receipt prints, not after.
		b.KickDrawer(DrawerPin2, 2)
	}
	logo(b, r.Logo, p)
	r.header(b, w)

	b.Line(rule('-', w))
	items := r.items()
	cols := columnsFor(p, items, true)
	cols.header(b)
	for i, l := range r.Prices.Lines {
		cols.row(b, items[i])
		if !l.Discount.IsZero() {
			total(b, cols.indent()+"Discount", negate(l.Discount), w)
		}
	}
	b.Line(rule('-', w))

	p2 := r.Prices
	if !p2.LineDiscounts.IsZero() || !p2.OrderDiscounts.IsZero() {
		total(b, "Items", p2.Gross, w)
		if !p2.LineDiscounts.IsZero() {
			total(b, "Line discounts", negate(p2.LineDiscounts), w)
		}
		if !p2.OrderDiscounts.IsZero() {
			total(b, "Order discount", negate(p2.OrderDiscounts), w)
		}
	}
	// Taxable value, each tax, then the total: how a tax invoice reads
	// under either pricing. What exempt lines were worth is said apart,
	// above it, so the taxable value is the value each tax below it was
	// charged on (ADR-696).
	if len(r.Taxes) > 0 {
		if !p2.Exempt.IsZero() {
			total(b, "Exempt value", p2.Exempt, w)
		}
		total(b, "Taxable value", p2.TaxedValue(), w)
		for _, c := range r.Taxes {
			total(b, fmt.Sprintf("%s %s", c.Name, rateText(c.Rate)), c.Amount, w)
		}
	} else {
		total(b, "Subtotal", p2.Subtotal, w)
	}
	// A bill settled in cash at a venue that rounds (ADR-377): the rounding,
	// then the TOTAL as paid, so the paper adds up to the tender under it.
	grand, err := p2.RoundedTotal()
	if err != nil {
		return nil, fmt.Errorf("escpos: %w", err)
	}
	if !p2.Rounding.IsZero() {
		total(b, "Round off", p2.Rounding, w)
	}
	b.Line(rule('=', w))
	// The total at double height only: double width would halve the line and
	// push a large total's digits onto a second line.
	b.Bold(true).Size(1, 2)
	for _, s := range columns("TOTAL", amountText(grand, true), w) {
		b.Line(s)
	}
	b.Size(1, 1).Bold(false)
	b.Line(rule('=', w))

	r.payments(b, w)
	r.footer(b, p)
	return b.Cut(true).Bytes()
}

// logo prints the venue's logo in the middle of the line, above its name
// (Phase 19 Task 16b1, ADR-468), with a line's space under it. Nothing
// where there is none.
func logo(b *Builder, m *Bitmap, p Paper) {
	if m == nil {
		return
	}
	b.Raster(m.Centred(p.Dots)).Feed(1)
}

func (r Receipt) header(b *Builder, w int) {
	s := r.Prices.Seller
	b.Align(Center)
	seller(b, s, w)
	for _, l := range textLines(r.Template.Header, w) {
		b.Line(l)
	}
	b.Feed(1)

	b.Bold(true)
	switch {
	case r.InvoiceNo == "":
		b.Line("BILL - NOT A " + notA(s.TaxProfile))
	case r.Copy:
		b.Line(title(s.TaxProfile) + " - DUPLICATE")
	default:
		b.Line(title(s.TaxProfile))
	}
	b.Bold(false)
	// At the top of every bill of supply, in the rule's words (CGST Rule
	// 5(1)(g), ADR-401).
	if r.InvoiceNo != "" && s.TaxProfile == tax.CodeGSTComposition {
		for _, l := range wrap(tax.CompositionDeclaration, w) {
			b.Line(l)
		}
	}
	b.Align(Left)

	numberAndDate(b, r.InvoiceNo, r.IssuedAt, w)
	if s.StateCode != "" {
		b.Line("Place of supply  " + s.StateCode)
	}
	ref := r.OrderRef
	if r.Template.HideOrderRef {
		ref = ""
	}
	if r.Table > 0 {
		ref = strings.TrimRight(fmt.Sprintf("Table %d  %s", r.Table, ref), " ")
	}
	if ref != "" {
		b.Line(ref)
	}
	billedTo(b, r.Prices.Buyer, s.TaxProfile, w)
}

// billedTo prints who a document is to (ADR-633, 6), under its number, its
// place of supply and its order: "Billed to" and the name, wrapped at its
// spaces where it is longer than the line; the registration under the word
// the seller's profile has for one, on a line of its own so the number is
// never broken across two; then the address, a line to a line. Nothing for
// a document to nobody named, which every one from before is.
//
// A name in a script the printer has no letters for prints as "?" marks,
// as a dish's name does (Printable): the number under it still says who
// the buyer is, and the screens show the name as it was typed.
func billedTo(b *Builder, buyer *order.Buyer, profile string, w int) {
	if buyer == nil {
		return
	}
	for _, l := range wrap("Billed to "+buyer.Name, w) {
		b.Line(l)
	}
	if buyer.Registration != "" {
		// A registration is fifteen characters at most, and with the
		// longest word for one ("VAT No.") 23 columns: it fits the
		// narrowest paper, 32, whole.
		b.Line(Printable(registrationLabel(profile) + " " + buyer.Registration))
	}
	for _, line := range buyer.Address {
		for _, l := range wrap(line, w) {
			b.Line(l)
		}
	}
}

func (r Receipt) payments(b *Builder, w int) {
	if !r.PaidAgain.IsZero() {
		b.Line(Printable("Paid again " + r.PaidAgain.Format(dateLayout)))
	}
	paid := false
	for _, t := range r.Tenders {
		if t.Status == order.PaymentStatusVoided {
			continue
		}
		paid = true
		label := "Paid " + methodWord(t.Method)
		if t.Reference != "" {
			label += " " + t.Reference
		}
		total(b, label, t.Amount, w)
		if !t.Tip.IsZero() {
			total(b, "  Tip, apart from the bill", t.Tip, w)
		}
		// The notes handed over and what they left (ADR-624), under the
		// payment they paid, so the paper answers "I gave you a 500". Only
		// where change was given: exact cash, and a payment that does not
		// say what was handed over, print as they always did.
		if change := t.Change(); change.Minor > 0 {
			total(b, "  Cash received", t.Received, w)
			total(b, "  Change", change, w)
		}
	}
	// The bill paid again rounded its cash again; the TOTAL above is the
	// invoice's as printed.
	if !r.PaidRounding.IsZero() {
		total(b, "Round off on this payment", r.PaidRounding, w)
	}
	// A part-paid table's bill says what is left: the TOTAL above is the
	// whole order (ADR-434).
	if paid && r.InvoiceNo == "" {
		b.Bold(true)
		total(b, "Balance due", r.Due, w)
		b.Bold(false)
	}
}

func (r Receipt) footer(b *Builder, p Paper) {
	w := p.Columns
	b.Feed(1).Align(Center)
	if r.InvoiceNo == "" {
		// A link too long for the roll prints no QR: the bill still asks
		// to be paid at the counter.
		if module, fits := qrModule(p, r.PayLink); r.PayLink != "" && fits {
			b.Line("Scan to pay by UPI")
			b.QR(r.PayLink, module, QRMedium).Feed(1)
		}
		for _, l := range wrap("Pay at the counter to receive your "+strings.ToLower(notA(r.Prices.Seller.TaxProfile))+".", w) {
			b.Line(l)
		}
	} else if !r.Template.HideBarcode {
		// The one code at the foot: the e-bill, where guests reach the
		// venue from outside; else the number as a barcode, so a refund or
		// a reprint can scan the guest's copy instead of typing it.
		if module, fits := qrModule(p, r.EBill); r.EBill != "" && fits {
			for _, l := range wrap("Scan to keep this bill on your phone", w) {
				b.Line(l)
			}
			b.QR(r.EBill, module, QRMedium).Feed(1)
		} else {
			b.Barcode(Printable(r.InvoiceNo), 60)
		}
	}
	for _, l := range textLines(r.Template.Footer, w) {
		b.Line(l)
	}
	b.Align(Left).Feed(2)
}

// priceIncludesTax is said under a line whose price held its tax on a bill
// that added tax to the others: goods at a printed MRP (ADR-685).
const priceIncludesTax = "Price includes tax"

// items are the bill's lines in the column model: each line's count, name,
// rate and amount, and under it its choices (unless the venue hides them),
// its HSN, which a guest reads second, and whether its price held its tax.
func (r Receipt) items() []item {
	out := make([]item, len(r.Prices.Lines))
	for i, l := range r.Prices.Lines {
		it := item{qty: strconv.FormatInt(l.Qty, 10), name: l.Name, rate: rateOf(l), amount: amountText(l.Gross, false)}
		if len(l.Modifiers) > 0 && !r.Template.HideModifiers {
			names := make([]string, len(l.Modifiers))
			for j, m := range l.Modifiers {
				names[j] = m.Name
			}
			it.notes = append(it.notes, strings.Join(names, ", "))
		}
		if l.HSN != "" {
			it.notes = append(it.notes, "HSN/SAC "+l.HSN)
		}
		// Goods at a printed MRP on a bill that adds tax to the rest: the
		// amount beside it is what was paid, its tax inside (ADR-685).
		if l.PriceIncludesTax {
			it.notes = append(it.notes, priceIncludesTax)
		}
		out[i] = it
	}
	return out
}

// rateOf is a line's price for one, its choices' prices in it, and its
// packing on food that left (ADR-627), as the line
// was priced: so the quantity times the rate is the amount beside it. It is
// read from the snapshot's own figures; one whose figures do not multiply
// out to its amount prints no rate rather than one that does not add up.
func rateOf(l order.InvoiceLine) string {
	unit := l.UnitPrice
	for _, m := range l.Modifiers {
		if m.Price.IsZero() {
			continue // a removal or a free choice: nothing to add
		}
		var err error
		if unit, err = unit.Add(m.Price); err != nil {
			return ""
		}
	}
	if !l.Packing.IsZero() {
		var err error
		if unit, err = unit.Add(l.Packing); err != nil {
			return ""
		}
	}
	if gross, err := unit.Times(l.Qty); err != nil || gross != l.Gross {
		return ""
	}
	return amountText(unit, false)
}

// dateLayout is how a document's date and time print.
const dateLayout = "02/01/2006 15:04"

// numberAndDate is a document's number and when it was issued, on one line
// with the date flush right, or where the paper is too narrow for both, on
// two lines with their labels. A bill has no number: its date has the label.
func numberAndDate(b *Builder, no string, at time.Time, w int) {
	date := ""
	if !at.IsZero() {
		date = at.Format(dateLayout)
	}
	switch {
	case no == "" && date == "":
	case no == "":
		b.Line("Date " + date)
	case date == "":
		b.Line("No. " + no)
	case len("No. ")+len(Printable(no))+1+len(date) <= w:
		b.Line(Printable("No. "+no) + pad(date, w-len(Printable("No. "+no))))
	default:
		// A long number wraps under itself, after its label.
		for i, l := range wrap(no, w-len("No.  ")) {
			label := "     "
			if i == 0 {
				label = "No.  "
			}
			b.Line(label + l)
		}
		b.Line("Date " + date)
	}
}

// seller is who issues a receipt or a credit note, from the document's own
// snapshot: the legal name large, the trading name under it when it differs,
// where the venue is and how it is reached (Phase 20 Task 28a), the tax
// registration, and the FSSAI licence number (Phase 19 Task 15a), which is a
// food licence and prints under any tax profile. An address line or an
// email too long for the paper wraps under itself. Lines are centred by the
// caller.
func seller(b *Builder, s order.InvoiceSeller, w int) {
	b.Bold(true).Size(1, 2)
	for _, l := range wrap(s.LegalName, w) {
		b.Line(l)
	}
	b.Size(1, 1).Bold(false)
	if s.Name != "" && s.Name != s.LegalName {
		b.Line(s.Name)
	}
	for _, line := range s.Address {
		for _, l := range wrap(line, w) {
			b.Line(l)
		}
	}
	if s.Phone != "" {
		for _, l := range wrap("Phone "+s.Phone, w) {
			b.Line(l)
		}
	}
	if s.Email != "" {
		for _, l := range wrap(s.Email, w) {
			b.Line(l)
		}
	}
	if s.Registration != "" {
		b.Line(registrationLabel(s.TaxProfile) + " " + s.Registration)
	}
	if s.FSSAI != "" {
		b.Line("FSSAI " + s.FSSAI)
	}
}

// title is what the document is called under the venue's tax profile, the
// same words as the on-screen preview.
func title(profile string) string {
	switch profile {
	case tax.CodeGST:
		return "TAX INVOICE"
	case tax.CodeGSTComposition:
		return "BILL OF SUPPLY"
	case tax.CodeVAT:
		return "VAT RECEIPT"
	}
	return "INVOICE"
}

// notA is what a bill printed before payment says it is not: the document
// that payment issues. Every profile but the composition scheme says a tax
// invoice, as it always has.
func notA(profile string) string {
	if profile == tax.CodeGSTComposition {
		return "BILL OF SUPPLY"
	}
	return "TAX INVOICE"
}

// registrationLabel is what the seller's tax number is called under its
// profile, on a receipt and a credit note alike.
func registrationLabel(profile string) string {
	return tax.SellerRegistrationLabel(profile)
}

func methodWord(m order.PaymentMethod) string {
	switch m {
	case order.PaymentCash:
		return "Cash"
	case order.PaymentCard:
		return "Card"
	case order.PaymentUPI:
		return "UPI"
	}
	return "Other"
}

// total is a label and an amount on one line, the amount flush right.
func total(b *Builder, label string, a money.Amount, w int) {
	for _, s := range columns(label, amountText(a, false), w) {
		b.Line(s)
	}
}

func negate(a money.Amount) money.Amount { return money.Amount{Minor: -a.Minor, Currency: a.Currency} }

// rateText is a tax.Rate, thousandths of a percent, as "2.5%": by string,
// never through a float.
func rateText(r tax.Rate) string {
	whole := int64(r) / 1000
	rest := strings.TrimRight(fmt.Sprintf("%03d", abs(int64(r)%1000)), "0")
	if rest == "" {
		return fmt.Sprintf("%d%%", whole)
	}
	return fmt.Sprintf("%d.%s%%", whole, rest)
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

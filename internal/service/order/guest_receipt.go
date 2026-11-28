package order

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/invoice"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// ErrReceiptNotFound means there is no receipt to give for what was asked: no
// such bill, one that was never at the table asked from, one not yet settled,
// or one too old to give out. They are one answer, so that asking tells a
// stranger nothing of which.
var ErrReceiptNotFound = errors.New("no receipt for that bill at this table")

// ReceiptLife is how long after its invoice a bill's receipt is given to a
// guest. Long enough for someone claiming a meal back at the end of the
// month; after it the venue has the invoice, and a guest asks the venue.
const ReceiptLife = 45 * 24 * time.Hour

// Receipt is a settled bill as a guest keeps it (phase 11, Task 5d, ADR-240):
// the invoice the counter would print, with the till's parts taken out.
//
// Everything in it but the payments is read from the invoice's own snapshot,
// as a reprint is (ADR-078): it is what was billed, whatever the menu or the
// venue's details have become since.
type Receipt struct {
	// Bill is the bill's own id: what a receipt is asked for by.
	Bill      string
	InvoiceNo string
	IssuedAt  time.Time
	TimeZone  string
	Seller    order.InvoiceSeller
	// Buyer is who the invoice was issued to (ADR-633), a copy of its
	// snapshot's; nil for an invoice to nobody.
	Buyer *order.Buyer
	Lines []order.InvoiceLine
	// Items is what the lines come to, as priced; Discounts everything
	// taken off them.
	Items     money.Amount
	Discounts money.Amount
	// Taxable is what the tax was worked out on, as the invoice has it: the
	// tax invoice's "Taxable value" (GST-27), its exempt lines left out
	// since ADR-696, and Exempt what they were worth, zero where there were
	// none and on an invoice from before.
	Taxable money.Amount
	Exempt  money.Amount
	Taxes   []tax.ComponentTotal
	// TaxIncluded says the prices already hold the tax.
	TaxIncluded bool
	// Rounding is the cash rounding the bill was settled with (ADR-377),
	// zero in the total's currency where there was none, and Total the
	// total as paid, with it: the printed receipt's round-off and TOTAL
	// (Phase 19 Task 15c).
	Rounding money.Amount
	Total    money.Amount
	// Payments is what was paid and how, never by whom or with what card.
	Payments []ReceiptPayment
	// Credited is what credit notes have since taken off the total, and
	// Refunded what was given back.
	Credited money.Amount
	Refunded money.Amount
}

// ReceiptPayment is one payment on a receipt: a method and an amount.
type ReceiptPayment struct {
	Method order.PaymentMethod
	Amount money.Amount
}

// Receipt reads a settled bill for a guest, by the bill's own id and the
// table they ask from. The bill must have been at that table: a table's code
// reads its own bills and no other's.
//
// A bill has a receipt once it is invoiced, which is when the payment that
// settles it lands, whether or not staff have closed it yet.
func (s *Service) Receipt(ctx context.Context, venueID, tableID int64, bill string) (Receipt, error) {
	notFound := func(why string) (Receipt, error) {
		return Receipt{}, fmt.Errorf("%w: %q from table %d: %s", ErrReceiptNotFound, bill, tableID, why)
	}
	row, err := s.db.Queries().OrderByPublicID(ctx, bill)
	if isNoRows(err) || (err == nil && row.VenueID != venueID) {
		return notFound("no such bill")
	}
	if err != nil {
		return Receipt{}, fmt.Errorf("reading bill %q: %w", bill, err)
	}
	res, err := s.Order(ctx, venueID, row.ID)
	if err != nil {
		return Receipt{}, err
	}
	st := res.State
	if !slices.Contains(st.Tables(), tableID) {
		return notFound("it was not at that table")
	}
	if !st.Invoiced || len(st.Invoices) == 0 {
		return notFound("it is not settled")
	}
	return s.receiptOf(ctx, venueID, res, st.Invoices[len(st.Invoices)-1].Seq, notFound)
}

// ReceiptByLink reads the receipt an invoice's e-bill link opens (Phase 19
// Task 15d1): with no table code, so a counter sale's as a table's. The
// link is the guest's only credential, as a table's code is; one of the
// wrong shape is not looked up, and every refusal reads alike.
func (s *Service) ReceiptByLink(ctx context.Context, link string) (Receipt, error) {
	// The link is a credential: never in an error, which a log may keep.
	notFound := func(why string) (Receipt, error) {
		return Receipt{}, fmt.Errorf("%w: by an e-bill link: %s", ErrReceiptNotFound, why)
	}
	if !invoice.ValidLink(link) {
		return notFound("not a link")
	}
	row, err := s.db.Queries().InvoiceByLink(ctx, sql.NullString{String: link, Valid: true})
	if isNoRows(err) {
		return notFound("no such invoice")
	}
	if err != nil {
		return Receipt{}, fmt.Errorf("reading the invoice of an e-bill link: %w", err)
	}
	res, err := s.Order(ctx, row.VenueID, row.OrderID)
	if err != nil {
		return Receipt{}, err
	}
	// As the table's way in: a bill has a receipt while it is invoiced.
	if !res.State.Invoiced {
		return notFound("it is not settled")
	}
	for _, inv := range res.State.Invoices {
		if inv.InvoiceNo == row.InvoiceNo {
			return s.receiptOf(ctx, row.VenueID, res, inv.Seq, notFound)
		}
	}
	return notFound("its order has no such invoice")
}

// receiptOf is the receipt of the invoice at seq on the order in res: from
// its own snapshot, within ReceiptLife of its issue.
func (s *Service) receiptOf(ctx context.Context, venueID int64, res Result, seq int64, notFound func(why string) (Receipt, error)) (Receipt, error) {
	st := res.State
	inv, err := s.Invoice(ctx, venueID, res.OrderID, seq)
	if err != nil {
		return Receipt{}, err
	}
	if inv.Prices == nil {
		return notFound("its invoice kept no prices")
	}
	if s.clock.Now().Sub(inv.IssuedAt) > ReceiptLife {
		return notFound("it is too old")
	}
	discounts, err := inv.Prices.LineDiscounts.Add(inv.Prices.OrderDiscounts)
	if err != nil {
		return Receipt{}, fmt.Errorf("adding up the discounts of %s: %w", inv.InvoiceNo, err)
	}
	total, err := inv.Prices.RoundedTotal()
	if err != nil {
		return Receipt{}, fmt.Errorf("the total of %s: %w", inv.InvoiceNo, err)
	}
	rounding := inv.Prices.Rounding
	if rounding.IsZero() {
		rounding = money.Amount{Currency: total.Currency}
	}
	out := Receipt{
		Bill: res.PublicID, InvoiceNo: inv.InvoiceNo, IssuedAt: inv.IssuedAt, TimeZone: inv.TimeZone,
		Seller: inv.Prices.Seller, Buyer: inv.Prices.Buyer.Clone(), Lines: inv.Prices.Lines,
		Items: inv.Prices.Gross, Discounts: discounts, Taxable: inv.Prices.TaxedValue(), Exempt: inv.Prices.Exempt,
		Taxes: inv.Tax.Components, TaxIncluded: inv.Tax.Pricing == tax.Inclusive,
		Rounding: rounding, Total: total,
		Credited: st.Totals.Credited, Refunded: st.Totals.Refunded,
	}
	for _, t := range inv.Tenders {
		// A voided payment was never the guest's; one refunded since was,
		// and Refunded says what came back.
		if t.Status == order.PaymentStatusVoided || t.Status == order.PaymentStatusPending {
			continue
		}
		out.Payments = append(out.Payments, ReceiptPayment{Method: t.Method, Amount: t.Amount})
	}
	return out, nil
}

// EBillLink is the e-bill link of an issued invoice, by its number, or ""
// for one the register has none for (Phase 19 Task 15d1).
func (s *Service) EBillLink(ctx context.Context, venueID int64, invoiceNo string) (string, error) {
	link, err := s.db.Queries().InvoiceLink(ctx, gen.InvoiceLinkParams{VenueID: venueID, InvoiceNo: invoiceNo})
	if isNoRows(err) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("reading the e-bill link of %s: %w", invoiceNo, err)
	}
	return link.String, nil
}

package order

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/device/printq"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/printjob"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// ErrInvoiceNotIssued means an invoice was asked for that the order does not
// have: a number from another order, or none issued yet.
var ErrInvoiceNotIssued = errors.New("no such invoice on this order")

// pricesOf is the price snapshot for an invoice issued now: the venue as it
// is, every active line as billed, and who the bill is to, where the order
// names a buyer (ADR-633). Voided and comped lines are left out; they are
// on the timeline, not on the bill.
func pricesOf(st order.State, seller order.InvoiceSeller) *order.InvoicePrices {
	p := &order.InvoicePrices{
		Seller: sellerAsTaxed(seller, st.Taxes), Lines: []order.InvoiceLine{},
		Gross: st.Totals.Gross, LineDiscounts: st.Totals.LineDiscounts, OrderDiscounts: st.Totals.OrderDiscounts,
		Subtotal: st.Totals.Subtotal, Taxable: st.Totals.Taxable, Tax: st.Totals.Tax, Total: st.Totals.Total,
		Buyer: st.Buyer.Clone(),
	}
	// A bill already settled in rounded cash says so, whichever command
	// issues its invoice (ADR-482); unrounded, the snapshot keeps a zero
	// rounding as it always has.
	if !st.Totals.Rounding.IsZero() {
		p.Rounding = st.Totals.Rounding
	}
	// What its exempt lines are worth, printed apart from the taxable value
	// (ADR-696); none where it has none.
	if exempt := st.ExemptValue(); !exempt.IsZero() {
		p.Exempt = exempt
	}
	// Which lines' prices held their tax, as the engine marked them: only
	// on a bill that added tax to the others (ADR-683).
	inside := map[int64]bool{}
	for _, lt := range st.TaxDetail.Lines {
		if lt.IncludesTax {
			inside[lt.LineID] = true
		}
	}
	for _, l := range st.Lines {
		if l.Status != order.LineStatusActive {
			continue
		}
		p.Lines = append(p.Lines, order.InvoiceLine{
			LineID: l.ID, Name: l.Name, Qty: l.Qty, UnitPrice: l.UnitPrice, Modifiers: l.Modifiers, HSN: l.HSN,
			Packing: l.PackingEach(),
			Gross:   l.Gross, Discount: l.Discount, OrderDiscount: l.OrderDiscount, Tax: l.Tax, Due: l.Due,
			PriceIncludesTax: inside[l.ID],
		})
	}
	return p
}

// sellerAsTaxed is the seller under the scheme the order was taxed under
// (ADR-401). An order carries the taxes it opened under (ADR-374), so a
// ticket opened under the composition scheme and paid after the venue moved
// to GST, or the other way round, is titled as it was taxed: its profile,
// its registration and its place of supply come from the order, not from the
// venue as it is now. An order opened before it carried taxes has none, and
// is named as the venue is.
func sellerAsTaxed(seller order.InvoiceSeller, taxes *order.TaxSnapshot) order.InvoiceSeller {
	if taxes == nil || taxes.Profile == seller.TaxProfile {
		return seller
	}
	seller.TaxProfile = taxes.Profile
	seller.StateCode = taxes.StateCode
	switch {
	case taxes.GSTIN != "":
		seller.Registration = taxes.GSTIN
	case taxes.VATNumber != "":
		seller.Registration = taxes.VATNumber
	}
	return seller
}

// IssuedInvoice is an invoice as it was issued, read back from its event:
// what a preview shows and a reprint prints. Nothing in it is recomputed.
type IssuedInvoice struct {
	Seq       int64
	InvoiceNo string
	Series    string
	IssuedAt  time.Time
	TimeZone  string
	Tax       tax.TaxResult
	Prices    *order.InvoicePrices // nil for invoices issued before prices were kept
	Reprints  int
	Tenders   []order.Tender // the payments on the order now, voided ones included
	// PaidRounding is the cash rounding of a bill paid again beyond the
	// round-off the invoice printed (State.RoundingPaidAgain, Phase 20 Task
	// 65a): its copy prints it as "Round off on this payment". Zero on a
	// bill paid once, and while it owes anything.
	PaidRounding money.Amount
}

// printedRounding is the round-off an invoice printed: its price snapshot's
// (ADR-482), zero for one issued before prices were kept.
func printedRounding(issued order.InvoiceIssued, currency string) money.Amount {
	if issued.Prices == nil {
		return money.Amount{Currency: currency}
	}
	return issued.Prices.Rounding
}

// Invoice reads one of an order's invoices by the seq of its
// invoice.issued: an invoice number holds slashes, which a path cannot.
func (s *Service) Invoice(ctx context.Context, venueID, orderID, seq int64) (IssuedInvoice, error) {
	h, err := s.OrderHistory(ctx, venueID, orderID)
	if err != nil {
		return IssuedInvoice{}, err
	}
	res, err := s.Order(ctx, venueID, orderID)
	if err != nil {
		return IssuedInvoice{}, err
	}
	for _, e := range h.Events {
		issued, ok := e.Payload.(order.InvoiceIssued)
		if !ok || e.Seq != seq {
			continue
		}
		out := IssuedInvoice{
			Seq: e.Seq, InvoiceNo: issued.InvoiceNo, Series: issued.Series, IssuedAt: e.At.UTC(),
			TimeZone: h.TimeZone, Prices: issued.Prices, Tenders: res.State.Tenders,
			PaidRounding: res.State.RoundingPaidAgain(printedRounding(issued, res.State.Currency)),
		}
		if err := json.Unmarshal(issued.TaxSnapshot, &out.Tax); err != nil {
			return IssuedInvoice{}, fmt.Errorf("reading the tax snapshot of %s: %w", issued.InvoiceNo, err)
		}
		for _, inv := range res.State.Invoices {
			if inv.InvoiceNo == issued.InvoiceNo {
				out.Reprints = inv.Reprints
			}
		}
		return out, nil
	}
	return IssuedInvoice{}, fmt.Errorf("%w: seq %d", ErrInvoiceNotIssued, seq)
}

// ReprintInvoice asks for a copy of an issued invoice, named by the seq of
// its invoice.issued. The caller checks the authoriser's permission.
type ReprintInvoice struct {
	InvoiceSeq   int64  `json:"invoice_seq"`
	Reason       string `json:"reason"`
	AuthorisedBy int64  `json:"authorised_by"`
}

// Reprint records a copy of an invoice. It allocates nothing: the copy
// carries the original number, and printing it is the print queue's job
// (phase 07, Task 5).
func (s *Service) Reprint(ctx context.Context, meta Meta, orderID int64, cmd ReprintInvoice) (Result, error) {
	return s.run(ctx, meta, orderID, "reprint_invoice", cmd, func(_ context.Context, tx *db.OrderTx, _ venue, _ time.Time) ([]order.Payload, error) {
		for _, inv := range tx.State.Invoices {
			if inv.Seq == cmd.InvoiceSeq {
				return []order.Payload{order.InvoiceReprinted{
					InvoiceNo: inv.InvoiceNo, Reason: cmd.Reason, AuthorisedBy: cmd.AuthorisedBy,
				}}, nil
			}
		}
		return nil, fmt.Errorf("%w: seq %d", order.ErrInvoiceNotFound, cmd.InvoiceSeq)
	})
}

// printReceipt is PrintReceipt's command, for the idempotency fingerprint: a
// key reused for another invoice is refused, not answered with this one.
type printReceipt struct {
	InvoiceSeq int64 `json:"invoice_seq"`
}

// PrintReceipt prints the original receipt of an invoice issued with none,
// named by the seq of its invoice.issued: the paid panel's Print receipt at
// a venue that prints one only when asked (Phase 19 Task 9b). It appends
// receipt.printed, which the printing plan lays out in the same transaction:
// not a copy, and no drawer kick. It prints once; after it, paper is a
// reprint. A receipt is only paper: with no receipt printer it is refused
// and nothing is recorded, as a bill is (ADR-434).
func (s *Service) PrintReceipt(ctx context.Context, meta Meta, orderID, invoiceSeq int64) (Result, error) {
	cmd := printReceipt{InvoiceSeq: invoiceSeq}
	return s.run(ctx, meta, orderID, "print_receipt", cmd, func(ctx context.Context, tx *db.OrderTx, _ venue, _ time.Time) ([]order.Payload, error) {
		i := slices.IndexFunc(tx.State.Invoices, func(inv order.Invoice) bool { return inv.Seq == invoiceSeq })
		if i < 0 {
			return nil, fmt.Errorf("%w: seq %d", order.ErrInvoiceNotFound, invoiceSeq)
		}
		inv := tx.State.Invoices[i]
		// Said before the printer: a receipt that printed is a copy wherever
		// it would print.
		if inv.ReceiptPrinted {
			return nil, fmt.Errorf("%w: %s", order.ErrReceiptPrinted, inv.InvoiceNo)
		}
		route, err := printq.RouteFor(ctx, tx.Queries(), meta.VenueID, printjob.Receipt, "")
		if err != nil {
			return nil, err
		}
		if route.PrinterID == 0 {
			return nil, printq.ErrStillNoPrinter
		}
		return []order.Payload{order.ReceiptPrinted{InvoiceNo: inv.InvoiceNo}}, nil
	})
}

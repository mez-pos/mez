package api

import (
	"net/http"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/domain/invoice"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/qr"
	"github.com/mez-pos/mez/internal/domain/tax"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// The invoice error codes (phase 07, Task 3).
const (
	CodeInvoiceNotFound ErrorCode = "invoice_not_found" // an invoice this order was never issued
	CodeOrderInvoiced   ErrorCode = "order_invoiced"    // the bill changed after its invoice
	// CodeNoEBill: the venue has no address a guest's phone reaches from
	// outside, or the invoice no link, so there is no e-bill to show.
	CodeNoEBill ErrorCode = "no_ebill"
)

// eBillResponse is an invoice's e-bill for the till to show its guest
// (Phase 19 Task 15d2b): the address the paper's QR holds, and that QR as
// SVG, drawn here as the guest's UPI QR is, so the till carries no QR code
// of its own.
type eBillResponse struct {
	URL string `json:"url"`
	SVG string `json:"svg"`
}

// issuedInvoiceResponse is an invoice as it was issued (phase 07, Task 3):
// the seller, lines and totals from its price snapshot and the tax from its
// tax snapshot, never recomputed. Prices is absent on an invoice issued
// before snapshots kept them. Tenders are the order's payments now.
type issuedInvoiceResponse struct {
	Seq       int64                `json:"seq"`
	InvoiceNo string               `json:"invoice_no"`
	Series    string               `json:"series"`
	IssuedAt  time.Time            `json:"issued_at"`
	TimeZone  string               `json:"time_zone"`
	Tax       *taxResponse         `json:"tax,omitempty"`
	Prices    *order.InvoicePrices `json:"prices,omitempty"`
	// TaxableValue is the invoice's "Taxable value" as it prints it: the
	// value its tax was charged on, its exempt lines (Prices.Exempt, said
	// apart above it) left out (ADR-696). Absent with Prices.
	TaxableValue *money.Amount `json:"taxable_value,omitempty"`
	// BuyerRegistrationLabel is what the number of the buyer in Prices is
	// called on this invoice ("GSTIN", "VAT No."), by the profile it was
	// issued under; absent where it names no buyer's number (Phase 20
	// Task 36c2).
	BuyerRegistrationLabel string           `json:"buyer_registration_label,omitempty"`
	Reprints               int              `json:"reprints"`
	Tenders                []tenderResponse `json:"tenders"`
	// PaidRounding is the cash rounding of a bill paid again beyond the
	// round-off the invoice printed: its copy's "Round off on this payment"
	// (Phase 20 Task 65a). Absent on a bill paid once, and while it owes
	// anything.
	PaidRounding money.Amount `json:"paid_rounding,omitzero"`
}

// buyerLabelOn is what a document calls its buyer's tax registration: the
// tax package's word for the profile its seller was under when it was
// issued, as the paper prints it (ADR-636). No word where the document
// names no buyer or the buyer has no number, so a screen draws the label
// it is sent and never works one out from a profile's code.
func buyerLabelOn(buyer *order.Buyer, sellerProfile string) string {
	if buyer == nil || buyer.Registration == "" {
		return ""
	}
	return tax.BuyerRegistrationLabel(sellerProfile)
}

// reprintRequest names nothing but why and who allowed it: the invoice is
// in the path, and the copy carries its number.
type reprintRequest struct {
	Override
	Reason string `json:"reason"`
}

// readInvoice answers one of an order's invoices, for the preview.
func (s *Server) readInvoice(w http.ResponseWriter, r *http.Request) {
	orderID, ok := s.resolveOrder(w, r)
	if !ok {
		return
	}
	seq, ok := s.pathID(w, r, "seq")
	if !ok {
		return
	}
	inv, err := s.orders.Invoice(r.Context(), Meta(r).VenueID, orderID, seq)
	if err != nil {
		s.writeOrderError(w, r, err)
		return
	}
	out := issuedInvoiceResponse{
		Seq: inv.Seq, InvoiceNo: inv.InvoiceNo, Series: inv.Series, IssuedAt: inv.IssuedAt,
		TimeZone: inv.TimeZone, Tax: toTaxResponse(inv.Tax), Prices: inv.Prices,
		Reprints: inv.Reprints, Tenders: toTenderResponses(inv.Tenders), PaidRounding: inv.PaidRounding,
	}
	if inv.Prices != nil {
		out.BuyerRegistrationLabel = buyerLabelOn(inv.Prices.Buyer, inv.Prices.Seller.TaxProfile)
		taxed := inv.Prices.TaxedValue()
		out.TaxableValue = &taxed
	}
	writeJSON(w, s.log, http.StatusOK, out)
}

// readEBill answers an invoice's e-bill, its address and its QR, for Send
// the e-bill on the paid panel:
//
//	GET /api/v1/orders/{id}/invoices/{seq}/ebill
//
// 404 no_ebill where guests cannot reach the venue from outside: the till
// offers no Send the e-bill then (venue's ebills), so this is a race with
// an unpairing, said in words the cashier can act on.
func (s *Server) readEBill(w http.ResponseWriter, r *http.Request) {
	orderID, ok := s.resolveOrder(w, r)
	if !ok {
		return
	}
	seq, ok := s.pathID(w, r, "seq")
	if !ok {
		return
	}
	inv, err := s.orders.Invoice(r.Context(), Meta(r).VenueID, orderID, seq)
	if err != nil {
		s.writeOrderError(w, r, err)
		return
	}
	link, err := s.orders.EBillLink(r.Context(), Meta(r).VenueID, inv.InvoiceNo)
	if err != nil {
		s.internalError(w, r, "reading an invoice's e-bill link failed", err, "venue_id", Meta(r).VenueID)
		return
	}
	address := invoice.EBillAddress(s.guestApp(), link)
	switch {
	case s.guestApp() == "":
		writeError(w, s.log, http.StatusNotFound, CodeNoEBill, "This venue has no address a guest's phone reaches from outside, so there is no e-bill to show. Print the receipt instead.")
		return
	case address == "":
		writeError(w, s.log, http.StatusNotFound, CodeNoEBill, "This bill has no e-bill. Print the receipt instead.")
		return
	}
	code, err := qr.Encode([]byte(address))
	if err != nil {
		s.internalError(w, r, "drawing an e-bill as a QR failed", err, "venue_id", Meta(r).VenueID)
		return
	}
	// The address is the guest's credential to the receipt: never cached.
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, s.log, http.StatusOK, eBillResponse{URL: address, SVG: code.SVG(qrQuiet)})
}

// reprintInvoice logs a copy of an invoice. The caller only has to be working
// the register; the authoriser needs invoice.reprint and their PIN.
func (s *Server) reprintInvoice(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		var req reprintRequest
		seq, ok := s.pathID(w, r, "seq")
		if !ok || !s.decode(w, r, &req) {
			return svcorder.Result{}, errAnswered
		}
		by, ok := s.authorise(w, r, req.Override, auth.PermInvoiceReprint)
		if !ok {
			return svcorder.Result{}, errAnswered
		}
		return s.orders.Reprint(r.Context(), meta, orderID, svcorder.ReprintInvoice{
			InvoiceSeq: seq, Reason: req.Reason, AuthorisedBy: by.ID,
		})
	})
}

// printReceipt prints the original receipt of an invoice issued with none
// (Phase 19 Task 9b): the paid panel's Print receipt, at a venue that prints
// one only when asked. It takes no body. Whoever works the order may ask, as
// for the bill before payment; a second ask is a copy, a reprint above.
func (s *Server) printReceipt(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		seq, ok := s.pathID(w, r, "seq")
		if !ok {
			return svcorder.Result{}, errAnswered
		}
		return s.orders.PrintReceipt(r.Context(), meta, orderID, seq)
	})
}

package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// A guest's receipt (phase 11, Task 5d, ADR-240):
//
//	GET /order/api/t/{code}/receipts/{bill}
//
// The bill once it is settled, as the invoice the counter issued has it: the
// same number, the seller, the lines and the tax, read from the invoice's
// own snapshot. A guest asks by two things, the table's code and the bill's
// own id, which the phone was given while the bill was open. The table's
// code alone means another bill at the next sitting.

// CodeReceiptNotFound: no receipt for that bill at this table.
const CodeReceiptNotFound ErrorCode = "receipt_not_found"

// guestReceiptSellerResponse is the venue as the invoice named it.
type guestReceiptSellerResponse struct {
	Name      string `json:"name"`
	LegalName string `json:"legal_name,omitempty"`
	// Registration is the seller's tax number: a GSTIN, a VAT number.
	Registration string `json:"registration,omitempty"`
	// TaxProfile is the profile the invoice was issued under ("gst_in",
	// "gst_in_composition", "vat_uk"), so the receipt calls the number what
	// it is (GST-15) and the document what it is (ADR-401).
	TaxProfile string `json:"tax_profile,omitempty"`
	// FSSAI is the venue's food licence number as the invoice carried it;
	// absent when it carried none (Phase 19 Task 15a).
	FSSAI string `json:"fssai,omitempty"`
	// Address, Phone and Email are where the venue is and how it is
	// reached as the invoice carried them (Phase 20 Task 28a): the address
	// a line to a line; each absent when it carried none.
	Address []string `json:"address,omitempty"`
	Phone   string   `json:"phone,omitempty"`
	Email   string   `json:"email,omitempty"`
}

// guestReceiptLineResponse is one line as it was billed.
type guestReceiptLineResponse struct {
	Name    string   `json:"name"`
	Qty     int64    `json:"qty"`
	Choices []string `json:"choices"`
	// Amount is the dish and its choices, times how many, before discounts.
	Amount money.Amount `json:"amount"`
	HSN    string       `json:"hsn,omitempty"`
	// PriceIncludesTax: its price held its tax on a bill that added tax to
	// the others, goods at a printed MRP (ADR-685). Absent when not.
	PriceIncludesTax bool `json:"price_includes_tax,omitempty"`
}

// guestReceiptPaymentResponse is one payment: how, and how much.
type guestReceiptPaymentResponse struct {
	Method order.PaymentMethod `json:"method"`
	Amount money.Amount        `json:"amount"`
}

// guestReceiptResponse is a settled bill as a guest keeps it. It has no id
// of a member of staff, a device or a table, no payment's reference, and
// nothing of any other bill.
type guestReceiptResponse struct {
	Bill      string `json:"bill"`
	InvoiceNo string `json:"invoice_no"`
	// IssuedAt is when the invoice was issued, and TimeZone the venue's, to
	// say it in.
	IssuedAt time.Time                  `json:"issued_at"`
	TimeZone string                     `json:"time_zone"`
	Seller   guestReceiptSellerResponse `json:"seller"`
	// Buyer is who the invoice was issued to, as it named them (ADR-633):
	// absent for an invoice to nobody. BuyerRegistrationLabel is what their
	// number is called on it ("GSTIN", "VAT No."), absent where they have
	// none: the phone works no word out (Phase 20 Task 36c2).
	Buyer                  *order.Buyer               `json:"buyer,omitempty"`
	BuyerRegistrationLabel string                     `json:"buyer_registration_label,omitempty"`
	Lines                  []guestReceiptLineResponse `json:"lines"`
	// Items, Discounts, Taxes, TaxIncluded and Total read as on the bill:
	// Rounding is its cash rounding (zero for none), and Total the total
	// as paid, with it, as the printed receipt's TOTAL (Phase 19 Task 15c).
	Items     money.Amount `json:"items"`
	Discounts money.Amount `json:"discounts"`
	// Taxable is the invoice's taxable value, what its tax was worked out
	// on: a tax invoice says it before the taxes (GST-27, ADR-512). Exempt
	// is what its exempt lines were worth, said apart above it (ADR-696):
	// absent where there were none, and on an invoice from before.
	Taxable     money.Amount                  `json:"taxable"`
	Exempt      *money.Amount                 `json:"exempt,omitempty"`
	Taxes       []guestBillTaxResponse        `json:"taxes"`
	TaxIncluded bool                          `json:"tax_included"`
	Rounding    money.Amount                  `json:"rounding"`
	Total       money.Amount                  `json:"total"`
	Payments    []guestReceiptPaymentResponse `json:"payments"`
	// Credited is what the venue has since taken off the total by a credit
	// note, and Refunded what it has given back. Both are usually nothing.
	Credited money.Amount `json:"credited"`
	Refunded money.Amount `json:"refunded"`
}

// guestReceipt asks for no session (ADR-262): a receipt is read for weeks
// after its sitting, long after the sitting's sessions ended, and the bill's
// id, told only to the sitting's own phones, already names the one bill.
func (s *Server) guestReceipt(w http.ResponseWriter, r *http.Request) {
	table, ok := s.guestTableFor(w, r)
	if !ok {
		return
	}
	// A credit note or a refund can still change it: never from a cache.
	w.Header().Set("Cache-Control", "no-store")
	receipt, err := s.guestOrders.Receipt(r.Context(), table.VenueID, table.TableID, r.PathValue("bill"))
	if errors.Is(err, svcorder.ErrReceiptNotFound) {
		writeError(w, s.log, http.StatusNotFound, CodeReceiptNotFound, "There is no receipt for that bill here. Ask a member of staff for a copy.")
		return
	}
	if err != nil {
		s.internalError(w, r, "reading a guest's receipt failed", err, "venue_id", table.VenueID)
		return
	}
	writeJSON(w, s.log, http.StatusOK, toGuestReceiptResponse(receipt))
}

// guestReceiptByLink is the receipt an invoice's e-bill link opens, for a
// guest with no table code (Phase 19 Task 15d1):
//
//	GET /order/api/r/{link}
//
// The link is the credential, as a table's code is, so a wrong one and an
// expired one read alike, and the route is held to the guests' rate.
func (s *Server) guestReceiptByLink(w http.ResponseWriter, r *http.Request) {
	// A credit note or a refund can still change it: never from a cache.
	w.Header().Set("Cache-Control", "no-store")
	receipt, err := s.guestOrders.ReceiptByLink(r.Context(), r.PathValue("link"))
	if errors.Is(err, svcorder.ErrReceiptNotFound) {
		writeError(w, s.log, http.StatusNotFound, CodeReceiptNotFound, "There is no receipt at this address, or it is more than 45 days old. Ask the venue for a copy.")
		return
	}
	if err != nil {
		s.internalError(w, r, "reading a receipt by its e-bill link failed", err)
		return
	}
	writeJSON(w, s.log, http.StatusOK, toGuestReceiptResponse(receipt))
}

func toGuestReceiptResponse(rc svcorder.Receipt) guestReceiptResponse {
	out := guestReceiptResponse{
		Bill: rc.Bill, InvoiceNo: rc.InvoiceNo, IssuedAt: rc.IssuedAt.UTC(), TimeZone: rc.TimeZone,
		Seller: guestReceiptSellerResponse{
			Name: rc.Seller.Name, LegalName: rc.Seller.LegalName, Registration: rc.Seller.Registration, TaxProfile: rc.Seller.TaxProfile,
			FSSAI: rc.Seller.FSSAI, Address: rc.Seller.Address, Phone: rc.Seller.Phone, Email: rc.Seller.Email,
		},
		Buyer: rc.Buyer.Clone(), BuyerRegistrationLabel: buyerLabelOn(rc.Buyer, rc.Seller.TaxProfile),
		Lines: make([]guestReceiptLineResponse, len(rc.Lines)), Taxes: make([]guestBillTaxResponse, len(rc.Taxes)),
		Items: rc.Items, Discounts: rc.Discounts, Taxable: rc.Taxable, TaxIncluded: rc.TaxIncluded, Rounding: rc.Rounding, Total: rc.Total,
		Payments: make([]guestReceiptPaymentResponse, len(rc.Payments)),
		Credited: rc.Credited, Refunded: rc.Refunded,
	}
	if !rc.Exempt.IsZero() {
		exempt := rc.Exempt
		out.Exempt = &exempt
	}
	for i, l := range rc.Lines {
		choices := make([]string, len(l.Modifiers))
		for j, m := range l.Modifiers {
			choices[j] = m.Name
		}
		out.Lines[i] = guestReceiptLineResponse{
			Name: l.Name, Qty: l.Qty, Choices: choices, Amount: l.Gross, HSN: l.HSN, PriceIncludesTax: l.PriceIncludesTax,
		}
	}
	for i, c := range rc.Taxes {
		out.Taxes[i] = guestBillTaxResponse{Name: c.Name, Rate: tax.Rate(c.Rate), Amount: c.Amount}
	}
	for i, p := range rc.Payments {
		out.Payments[i] = guestReceiptPaymentResponse(p)
	}
	return out
}

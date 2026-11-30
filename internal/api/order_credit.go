package api

import (
	"net/http"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// The credit note error codes (phase 07, Task 6a, ADR-083).
const (
	CodeNotInvoiced     ErrorCode = "not_invoiced"
	CodeOverCredit      ErrorCode = "over_credit"
	CodeRefundsMismatch ErrorCode = "refunds_mismatch"
	// CodeCreditOverPaid: a part credit for more than was paid for a bill
	// rounded down in cash (ADR-544); the whole bill goes through, its
	// round-off booked back (ADR-695).
	CodeCreditOverPaid ErrorCode = "credit_over_paid"
)

// creditPreviewRequest is what to credit, for the figures before approval.
type creditPreviewRequest = order.CreditRequest

// creditRequest issues a credit note: what it credits, the payments the
// money goes back to, why, and the manager who allowed it.
type creditRequest struct {
	Override
	Credit  order.CreditRequest   `json:"credit"`
	Refunds []svcorder.RefundPart `json:"refunds"`
	Reason  string                `json:"reason"`
}

// creditPlanResponse is a credit note's figures before it has a number.
type creditPlanResponse struct {
	Lines      []order.CreditLine   `json:"lines"`
	Taxable    money.Amount         `json:"taxable"`
	Tax        money.Amount         `json:"tax"`
	Total      money.Amount         `json:"total"`
	Components []tax.ComponentTotal `json:"components"`
	// RoundOff is the bill's cash rounding the note books back, on the
	// credit that takes a rounded bill to nothing (ADR-695); zero on any
	// other. Refund is what goes back: Total with it, the note's TOTAL as
	// printed, what the refunds must come to.
	RoundOff money.Amount `json:"round_off"`
	Refund   money.Amount `json:"refund"`
}

// creditResponse is a credit note on the order.
type creditResponse struct {
	Seq              int64  `json:"seq"`
	CreditNo         string `json:"credit_no"`
	AgainstInvoiceNo string `json:"against_invoice_no"`
	// AgainstInvoiceAt is when that invoice was issued, as the note keeps
	// it, or its invoice's on a note from before (Phase 20 Task 64);
	// absent only where neither has one.
	AgainstInvoiceAt time.Time    `json:"against_invoice_at,omitzero"`
	Reason           string       `json:"reason"`
	Taxable          money.Amount `json:"taxable"`
	Tax              money.Amount `json:"tax"`
	Total            money.Amount `json:"total"`
	// RoundOff is the round-off the note booked back (ADR-695), zero where
	// none; Refund is its TOTAL as printed, what it gave back.
	RoundOff money.Amount `json:"round_off"`
	Refund   money.Amount `json:"refund"`
	// Buyer is who the credit note is to: who its invoice was issued to
	// (ADR-633, 5). Absent where the invoice named nobody.
	Buyer *order.Buyer `json:"buyer,omitempty"`
}

func (s *Server) previewCredit(w http.ResponseWriter, r *http.Request) {
	var req creditPreviewRequest
	if !s.decode(w, r, &req) {
		return
	}
	orderID, ok := s.resolveOrder(w, r)
	if !ok {
		return
	}
	p, err := s.orders.PlanCredit(r.Context(), Meta(r).VenueID, orderID, req)
	if err != nil {
		s.writeOrderError(w, r, err)
		return
	}
	out := creditPlanResponse{Lines: p.Lines, Taxable: p.Taxable, Tax: p.Tax, Total: p.Total, Components: p.Components, RoundOff: p.RoundOff, Refund: p.RoundedTotal()}
	if out.Components == nil {
		out.Components = []tax.ComponentTotal{}
	}
	writeJSON(w, s.log, http.StatusOK, out)
}

// issueCredit needs only a signed-in cashier to ask; the authoriser needs
// refund.give and their PIN, as a plain refund does.
func (s *Server) issueCredit(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		var req creditRequest
		if !s.decode(w, r, &req) {
			return svcorder.Result{}, errAnswered
		}
		by, ok := s.authorise(w, r, req.Override, auth.PermRefundGive)
		if !ok {
			return svcorder.Result{}, errAnswered
		}
		return s.orders.Credit(r.Context(), meta, orderID, svcorder.IssueCredit{
			Credit: req.Credit, Refunds: req.Refunds, Reason: req.Reason, AuthorisedBy: by.ID,
		})
	})
}

// toCreditResponses is the order's credit notes, each naming the buyer of
// the invoice it is against: the fold takes a credit note only where it
// names exactly that buyer (ADR-634, 7), so the invoice's is the note's.
func toCreditResponses(credits []order.Credit, invoices []order.Invoice) []creditResponse {
	out := make([]creditResponse, len(credits))
	for i, c := range credits {
		out[i] = creditResponse{
			Seq: c.Seq, CreditNo: c.CreditNo, AgainstInvoiceNo: c.AgainstInvoiceNo, AgainstInvoiceAt: c.AgainstInvoiceAt.UTC(), Reason: c.Reason,
			Taxable: c.Taxable, Tax: c.Tax, Total: c.Total, RoundOff: c.RoundOff, Refund: c.RoundedTotal(),
		}
		for _, in := range invoices {
			if in.InvoiceNo == c.AgainstInvoiceNo {
				out[i].Buyer = in.Buyer.Clone()
			}
		}
	}
	return out
}

// pastBillResponse is a closed bill on the till's past bills list.
type pastBillResponse struct {
	ID        string       `json:"id"`
	InvoiceNo string       `json:"invoice_no,omitempty"`
	TableID   int64        `json:"table_id,omitempty"`
	Covers    int64        `json:"covers"`
	ClosedAt  time.Time    `json:"closed_at"`
	Total     money.Amount `json:"total"`
	// Rounding is the bill's cash rounding (ADR-377), zero if none: the row
	// shows the total with it, what was paid (ADR-464).
	Rounding money.Amount `json:"rounding"`
	Credited money.Amount `json:"credited"`
}

type pastBillsResponse struct {
	Bills []pastBillResponse `json:"bills"`
}

// listPastBills answers the latest closed bills, or those a number finds.
func (s *Server) listPastBills(w http.ResponseWriter, r *http.Request) {
	bills, err := s.orders.PastBills(r.Context(), Meta(r).VenueID, r.URL.Query().Get("q"))
	if err != nil {
		s.writeOrderError(w, r, err)
		return
	}
	out := pastBillsResponse{Bills: make([]pastBillResponse, len(bills))}
	for i, b := range bills {
		st := b.State
		out.Bills[i] = pastBillResponse{
			ID: b.PublicID, TableID: st.TableID, Covers: st.Covers, ClosedAt: st.ClosedAt.UTC(),
			Total: st.Totals.Total, Rounding: st.Totals.Rounding, Credited: st.Totals.Credited,
		}
		if n := len(st.Invoices); n > 0 {
			out.Bills[i].InvoiceNo = st.Invoices[n-1].InvoiceNo
		}
	}
	writeJSON(w, s.log, http.StatusOK, out)
}

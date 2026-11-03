package api

import (
	"net/http"

	"github.com/mez-pos/mez/internal/domain/money"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// The split error codes (phase 07, Task 2).
const (
	CodeSplitInvalid       ErrorCode = "split_invalid"
	CodeSplitOverAllocated ErrorCode = "split_over_allocated"
	CodeSplitUnassigned    ErrorCode = "split_unassigned"
	CodeSplitMismatch      ErrorCode = "split_mismatch"
	CodeSplitAfterPayment  ErrorCode = "split_after_payment"
)

type splitRequest = svcorder.SplitRequest

// splitResponse is how a bill divides: one share per payer, whose amounts
// sum to Total exactly (payment.Split.Check). Total is the balance for an
// even or amount split, the whole bill for one by item or guest.
type splitResponse struct {
	Kind   svcorder.SplitKind `json:"kind"`
	Total  money.Amount       `json:"total"`
	Shares []shareResponse    `json:"shares"`
}

// shareResponse is one payer's part. Payer is 0-based; by guest, payer i is
// seat i+1. Lines are the lines it covers, whole or in part, each with what
// this share pays of it, so a guest's card can say its part of a shared
// line: they sum to Amount. Empty for an even or amount split.
type shareResponse struct {
	Payer  int                 `json:"payer"`
	Amount money.Amount        `json:"amount"`
	Lines  []shareLineResponse `json:"lines"`
}

// shareLineResponse is what a share pays of one line.
type shareLineResponse struct {
	LineID int64        `json:"line_id"`
	Amount money.Amount `json:"amount"`
}

// splitOrder answers how a bill divides. It records nothing, so it takes
// no idempotency key: each share is paid by its own tender.
func (s *Server) splitOrder(w http.ResponseWriter, r *http.Request) {
	var req splitRequest
	if !s.decode(w, r, &req) {
		return
	}
	orderID, ok := s.resolveOrder(w, r)
	if !ok {
		return
	}
	sp, err := s.orders.Split(r.Context(), Meta(r).VenueID, orderID, req)
	if err != nil {
		s.writeOrderError(w, r, err)
		return
	}
	res := splitResponse{Kind: req.Kind, Total: sp.Total, Shares: make([]shareResponse, len(sp.Shares))}
	for i, sh := range sp.Shares {
		lines := make([]shareLineResponse, len(sh.Lines))
		for j, l := range sh.Lines {
			lines[j] = shareLineResponse{LineID: l.LineID, Amount: l.Amount}
		}
		res.Shares[i] = shareResponse{Payer: sh.Payer, Amount: sh.Amount, Lines: lines}
	}
	writeJSON(w, s.log, http.StatusOK, res)
}

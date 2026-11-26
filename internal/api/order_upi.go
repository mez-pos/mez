package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/payment"
	"github.com/mez-pos/mez/internal/domain/qr"
)

// The venue's UPI code on the till, with the amount (Phase 20 Task 38a,
// ADR-656):
//
//	GET /api/v1/orders/{id}/upi-code?amount=12600&tip=1000
//
// amount is what this payment takes of the bill and tip what is on top of
// it, both in minor units, as the payment that follows will carry them. The
// answer is a upi://pay link for the two together and that link drawn as a
// QR, for the till to turn to its guest.
//
// It records nothing, and the code moves no money and tells the till
// nothing (ADR-215): the payment is the one the cashier records with Mark
// as paid, having seen it arrive. So this is a read, and safe to ask twice.

// CodeNoUPICode: the venue has given no UPI address, or the bill is not in
// rupees, so there is no code to show. The till then waits as it always
// has, on the venue's own printed code.
const CodeNoUPICode ErrorCode = "no_upi_code"

// upiCodeResponse is one payment's UPI code. Amount is what the guest pays:
// the bill's part and the tip together. Address and Payee are whose account
// it pays, for the till to show under the code so a guest can check the
// name their app shows.
type upiCodeResponse struct {
	Link    string       `json:"link"`
	SVG     string       `json:"svg"`
	Address string       `json:"address"`
	Payee   string       `json:"payee"`
	Amount  money.Amount `json:"amount"`
}

func (s *Server) readUPICode(w http.ResponseWriter, r *http.Request) {
	orderID, ok := s.resolveOrder(w, r)
	if !ok {
		return
	}
	amount, ok := s.queryMinor(w, r, "amount", true)
	if !ok {
		return
	}
	tip, ok := s.queryMinor(w, r, "tip", false)
	if !ok {
		return
	}
	code, err := s.orders.UPICode(r.Context(), Meta(r).VenueID, orderID, amount, tip)
	switch {
	case errors.Is(err, payment.ErrNoUPIAddress):
		writeError(w, s.log, http.StatusNotFound, CodeNoUPICode, "This venue has no UPI address a code can be made from, so there is none to show here. The guest scans the venue's own code.")
		return
	case errors.Is(err, payment.ErrUPICurrency):
		writeError(w, s.log, http.StatusNotFound, CodeNoUPICode, "UPI pays in rupees only, so there is no code to show for this bill.")
		return
	case errors.Is(err, payment.ErrUPIOverBalance):
		// Part of the bill was paid on another device since the till keyed
		// its amount: a payment of it would be refused as this is.
		writeFieldError(w, s.log, http.StatusConflict, CodeOverTender, "The bill owes less than this now. Go back and collect what is left.", "amount")
		return
	case errors.Is(err, payment.ErrUPIAmount):
		writeFieldError(w, s.log, http.StatusBadRequest, CodeInvalidRequest, "amount is what the payment takes of the bill, in minor units: 1 or more.", "amount")
		return
	// Past an int64 is the tip's doing: the amount was held to the bill
	// before the two were added.
	case errors.Is(err, payment.ErrUPITip), errors.Is(err, money.ErrOverflow):
		writeFieldError(w, s.log, http.StatusBadRequest, CodeInvalidRequest, "tip is what is paid on top of the bill, in minor units: 0 or more.", "tip")
		return
	case err != nil:
		s.writeOrderError(w, r, err)
		return
	}
	drawn, err := qr.Encode([]byte(code.Link))
	if err != nil {
		// A link is a few hundred bytes at the very most; a code holds two
		// thousand.
		s.internalError(w, r, "drawing a till's UPI link as a QR failed", err, "venue_id", Meta(r).VenueID)
		return
	}
	// For a balance that moves with every payment: never from a cache.
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, s.log, http.StatusOK, upiCodeResponse{
		Link: code.Link, SVG: drawn.SVG(qrQuiet), Address: code.Account.Address, Payee: code.Account.Payee, Amount: code.Amount,
	})
}

// queryMinor reads a sum of money from the address, as whole minor units in
// digits and nothing else: no sign, no point, no exponent, so "1e3" and
// "12.5" are refused, never rounded. One not given is 0 unless it is
// required.
func (s *Server) queryMinor(w http.ResponseWriter, r *http.Request, name string, required bool) (int64, bool) {
	raw := r.URL.Query().Get(name)
	if raw == "" && !required {
		return 0, true
	}
	minor, err := strconv.ParseUint(raw, 10, 63)
	if err != nil {
		writeFieldError(w, s.log, http.StatusBadRequest, CodeInvalidRequest, name+" is a sum in minor units, in digits: 12600 for 126.00.", name)
		return 0, false
	}
	return int64(minor), true
}

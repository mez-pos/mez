package api

import (
	"net/http"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// The buyers the till remembers (Phase 20 Task 36f1, ADR-633, 11; ADR-642):
// who invoices to registered buyers were issued to, offered to whoever
// keys the start of a number or a name on "Bill to", and forgotten by
// someone who keeps the venue's settings.

// buyersResponse is the buyers whose number or name starts with what was
// typed, the most lately invoiced first: a few at most, and none for less
// than two characters, so the list is never everyone the venue has sold
// to. Each is as last invoiced: a name, the number, the address.
type buyersResponse struct {
	Buyers []order.Buyer `json:"buyers"`
}

// forgetBuyerRequest names the buyer by their number, as kept or as keyed.
type forgetBuyerRequest struct {
	Registration string `json:"registration"`
}

// forgetBuyerResponse says whether there was one to forget: asking twice
// is not an error.
type forgetBuyerResponse struct {
	Forgotten bool `json:"forgotten"`
}

// listBuyers answers "Bill to" as a number or a name is typed:
//
//	GET /api/v1/buyers?q=27aaacb
//
// Under order.edit, as naming a buyer on a bill is.
func (s *Server) listBuyers(w http.ResponseWriter, r *http.Request) {
	buyers, err := s.orders.Buyers(r.Context(), Meta(r).VenueID, r.URL.Query().Get("q"))
	if err != nil {
		s.internalError(w, r, "reading the remembered buyers failed", err, "venue_id", Meta(r).VenueID)
		return
	}
	out := buyersResponse{Buyers: make([]order.Buyer, len(buyers))}
	copy(out.Buyers, buyers)
	// What a venue's buyers are is not for a cache between the till and here.
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, s.log, http.StatusOK, out)
}

// forgetBuyer takes a buyer out of what the till offers:
//
//	POST /api/v1/buyers/forget  {"registration"}
//
// Under settings.edit: it is the venue's record that is tidied, not a
// bill. The invoices issued to the buyer are untouched, and the next
// invoice to that number remembers it again.
func (s *Server) forgetBuyer(w http.ResponseWriter, r *http.Request) {
	var req forgetBuyerRequest
	if !s.decode(w, r, &req) {
		return
	}
	if tax.CleanBuyerRegistration(req.Registration) == "" {
		writeFieldError(w, s.log, http.StatusUnprocessableEntity, CodeBuyerRegistrationInvalid, "Give the number of the buyer to forget.", "registration")
		return
	}
	meta := Meta(r)
	forgotten, err := s.orders.ForgetBuyer(r.Context(), meta.VenueID, req.Registration)
	if err != nil {
		s.internalError(w, r, "forgetting a buyer failed", err, "venue_id", meta.VenueID)
		return
	}
	if forgotten {
		// Who did it, never whom: the number is a person's or a business's.
		s.log.Info("a remembered buyer was forgotten", "venue_id", meta.VenueID, "staff_id", meta.ActorID)
	}
	writeJSON(w, s.log, http.StatusOK, forgetBuyerResponse{Forgotten: forgotten})
}

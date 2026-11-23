package api

import (
	"net/http"

	"github.com/mez-pos/mez/internal/domain/menu"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
)

// A guest's cart priced before it is placed (Phase 20 Task 26, EG-3,
// ADR-599):
//
//	POST /order/api/t/{code}/quote   at a table: what its bill rises by
//	POST /order/api/p/{code}/quote   to collect: what the order will ask
//
// The body is the cart as an order sends it, ids and counts. Nothing is
// placed, kept or told to anyone: it is the venue's own arithmetic, by the
// projection that will bill the dishes, so the cart can say what the tax is
// and what will be owed before the guest orders. It is a POST for its body,
// counted against a limit of its own (countedAsQuote): the phone asks once
// its cart has been still for a moment.

// guestQuoteResponse is a cart priced as placing it would price it. Dishes
// less Discount and with Tax is Total, to the paisa.
type guestQuoteResponse struct {
	// Dishes is the cart at the menu's prices.
	Dishes money.Amount `json:"dishes"`
	// Discount is what a discount already on the table's bill takes off
	// the dishes, told only to a phone that may read the bill. Zero almost
	// always, and to collect.
	Discount money.Amount `json:"discount"`
	// Tax is what the bill adds on top of the prices: zero where they hold
	// it or the venue charges none.
	Tax money.Amount `json:"tax"`
	// Total is what the table's bill rises by when the order reaches it, or
	// what an order to collect asks to be paid.
	Total money.Amount `json:"total"`
}

func toGuestQuoteResponse(r order.Rise) guestQuoteResponse {
	return guestQuoteResponse{Dishes: r.Dishes, Discount: r.Discount, Tax: r.Tax, Total: r.Total}
}

func (s *Server) guestQuote(w http.ResponseWriter, r *http.Request) {
	table, ok := s.guestTableFor(w, r)
	if !ok {
		return
	}
	// The phone's session, if any: with one bound to the table's bill the
	// cart is priced on it, and without, as a bill of its own (ADR-262).
	s.writeGuestQuote(w, r, table.VenueID, table.TableID, r.Header.Get(HeaderGuestSession))
}

func (s *Server) guestQuotePickup(w http.ResponseWriter, r *http.Request) {
	venue, ok := s.pickupOrderingFor(w, r)
	if !ok {
		return
	}
	s.writeGuestQuote(w, r, venue.VenueID, 0, "")
}

// writeGuestQuote reads the cart and answers it priced, or refused in the
// words placing it would be refused in: a dish gone, choices changed.
func (s *Server) writeGuestQuote(w http.ResponseWriter, r *http.Request, venueID, tableID int64, session string) {
	var req guestOrderRequest
	if !s.decode(w, r, &req) {
		return
	}
	picks := make([]menu.Pick, len(req.Lines))
	for i, l := range req.Lines {
		picks[i] = menu.Pick{ItemID: l.ItemID, ModifierIDs: l.ModifierIDs, Qty: l.Qty}
	}
	rise, err := s.guestOrders.QuoteRound(r.Context(), venueID, tableID, picks, session)
	if err != nil {
		s.writeGuestOrderError(w, r, err)
		return
	}
	// The menu and the table's bill move: never from a cache.
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, s.log, http.StatusOK, toGuestQuoteResponse(rise))
}

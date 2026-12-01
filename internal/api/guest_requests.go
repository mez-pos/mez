package api

import (
	"context"
	"net/http"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/domain/money"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// Guests' requests, as staff answer them (phase 11, Task 4b1, ADR-211):
//
//	GET  /api/v1/guest-requests               what is waiting, oldest first
//	POST /api/v1/guest-requests/{id}/accept   onto the table's ticket and to the kitchen
//	POST /api/v1/guest-requests/{id}/decline  turned down
//
// This is the staff API: a guest cannot reach it. A terminal reads the list
// again when the stream says floor_changed, which a request arriving or being
// answered moves.

// What answering a request is refused with.
const (
	CodeRequestNotFound ErrorCode = "request_not_found"
	CodeRequestDecided  ErrorCode = "request_decided"
	CodeRequestLapsed   ErrorCode = "request_lapsed"
	// CodeBillNotOpen is a bill named for a request that is not open at its
	// table now (ADR-727, 2): the till reads the requests again.
	CodeBillNotOpen ErrorCode = "bill_not_open"
)

// GuestRequests is what the API needs to answer guests' requests.
type GuestRequests interface {
	WaitingRounds(ctx context.Context, venueID int64) ([]svcorder.Request, error)
	AcceptRound(ctx context.Context, meta svcorder.Meta, publicID string, how svcorder.AcceptRequest) (svcorder.Decision, error)
	DeclineRound(ctx context.Context, meta svcorder.Meta, publicID string) (svcorder.Decision, error)
	PaidNotices(ctx context.Context, venueID int64) ([]svcorder.PaidNotice, error)
	SeePaidNotice(ctx context.Context, meta svcorder.Meta, publicID string) error
	TaxAdded(ctx context.Context, venueID int64) (bool, error)
}

// WithGuestRequests lets staff see and answer guests' requests.
func WithGuestRequests(g GuestRequests) Option {
	return func(s *Server) { s.guestRequests = g }
}

func (s *Server) mountGuestRequests(mux *http.ServeMux) {
	if s.devices == nil || s.staff == nil || s.guestRequests == nil {
		return
	}
	// Accepting a request opens a ticket and adds to it, so it asks what
	// opening one at the till asks.
	handle := func(pattern string, h http.HandlerFunc) {
		mux.Handle(pattern, s.requireDevice(s.requireStaff(s.requirePermission(auth.PermOrderOpen, h))))
	}
	handle("GET /api/v1/guest-requests", s.listGuestRequests)
	mux.HandleFunc("/api/v1/guest-requests", s.methodNotAllowed)
	handle("POST /api/v1/guest-requests/{id}/accept", s.acceptGuestRequest)
	handle("POST /api/v1/guest-requests/{id}/decline", s.decideGuestRequest(func(g GuestRequests) decideRound { return g.DeclineRound }))
}

// acceptRequest is an accept's optional body: the guests counted (EC-11).
type acceptRequest = svcorder.AcceptRequest

type decideRound func(ctx context.Context, meta svcorder.Meta, publicID string) (svcorder.Decision, error)

// guestRequestResponse is one request waiting for an answer.
type guestRequestResponse struct {
	ID        string                   `json:"id"`
	TableID   int64                    `json:"table_id"`
	TableName string                   `json:"table_name"`
	PlacedAt  time.Time                `json:"placed_at"`
	Lines     []guestRoundLineResponse `json:"lines"`
	// Note is what the guest wrote on the order for the kitchen, read
	// before it is accepted; each line carries its own (ADR-600).
	Note string `json:"note,omitempty"`
	// Subtotal is what the lines come to at the menu's prices: before tax
	// where the venue adds it (the list's TaxAdded), and with the tax in it
	// where the prices hold it. The ticket works the bill out once accepted.
	Subtotal money.Amount `json:"subtotal"`
	// JoinsOpenTicket is true when the table has a ticket open already: a
	// phone not yet of that party asks to join it (ADR-262). Accepted, its
	// lines go onto that ticket and the phone may order straight through.
	JoinsOpenTicket bool `json:"joins_open_ticket,omitempty"`
	// Joins is the bills open at the table that the request could join, the
	// oldest first, so staff are told which (ADR-727): an earlier day's bill,
	// which a close carries, is no new party's. Accepting joins the oldest.
	Joins []joinableBillResponse `json:"joins,omitempty"`
}

// joinableBillResponse is a bill open at a request's table: its id and daily
// number, the trading day it was opened on and whether that is before the
// venue's current one, what it comes to and what is still owed on it.
type joinableBillResponse struct {
	OrderID    string       `json:"order_id"`
	Number     int64        `json:"number"`
	TradingDay string       `json:"trading_day"`
	EarlierDay bool         `json:"earlier_day,omitempty"`
	Total      money.Amount `json:"total"`
	BalanceDue money.Amount `json:"balance_due"`
}

// guestRequestsResponse is GET /api/v1/guest-requests: what guests have
// asked for and nobody has answered, and who says they have paid and nobody
// has looked (ADR-218). Two lists, since one is answered and the other is
// checked against the venue's own phone.
type guestRequestsResponse struct {
	Requests []guestRequestResponse `json:"requests"`
	Paid     []paidNoticeResponse   `json:"paid"`
	// Unapplied is money a payment gateway took that no bill could, and
	// nobody has dealt with (ADR-223). Empty at a venue with no gateway.
	Unapplied []unappliedChargeResponse `json:"unapplied"`
	// TaxAdded is whether the venue's bills add tax to its prices, so
	// whether a request's subtotal is before tax (ADR-386, TILL-18).
	TaxAdded bool `json:"tax_added"`
}

// guestDecisionResponse is a request once answered. OrderID is the ticket
// an accepted one went onto.
type guestDecisionResponse struct {
	ID      string               `json:"id"`
	Status  svcorder.RoundStatus `json:"status"`
	TableID int64                `json:"table_id"`
	OrderID string               `json:"order_id,omitempty"`
}

func (s *Server) listGuestRequests(w http.ResponseWriter, r *http.Request) {
	waiting, err := s.guestRequests.WaitingRounds(r.Context(), Meta(r).VenueID)
	if err != nil {
		s.writeOrderError(w, r, err)
		return
	}
	out := guestRequestsResponse{Requests: make([]guestRequestResponse, len(waiting))}
	for i, req := range waiting {
		round, err := toGuestRoundResponse(req.Round, false)
		if err != nil {
			s.writeOrderError(w, r, err)
			return
		}
		out.Requests[i] = guestRequestResponse{
			ID: req.PublicID, TableID: req.TableID, TableName: req.TableName, PlacedAt: req.PlacedAt,
			Lines: round.Lines, Note: round.Note, Subtotal: round.Subtotal, JoinsOpenTicket: req.JoinsOpenTicket,
			Joins: toJoinableBills(req.Joins),
		}
	}
	notices, err := s.guestRequests.PaidNotices(r.Context(), Meta(r).VenueID)
	if err != nil {
		s.writeOrderError(w, r, err)
		return
	}
	out.Paid = toPaidNoticeResponses(notices)
	out.TaxAdded, err = s.guestRequests.TaxAdded(r.Context(), Meta(r).VenueID)
	if err != nil {
		s.writeOrderError(w, r, err)
		return
	}
	out.Unapplied = []unappliedChargeResponse{}
	if s.charges != nil {
		waiting, err := s.charges.Waiting(r.Context(), Meta(r).VenueID)
		if err != nil {
			s.writeOrderError(w, r, err)
			return
		}
		out.Unapplied = toUnappliedResponses(waiting)
	}
	writeJSON(w, s.log, http.StatusOK, out)
}

// acceptGuestRequest takes the guests counted, for a request that opens the
// table's ticket (EC-11, ADR-579). Its body is optional: a till from before
// sends none, and accepts as it did.
func (s *Server) acceptGuestRequest(w http.ResponseWriter, r *http.Request) {
	var how acceptRequest
	if r.ContentLength != 0 && !s.decode(w, r, &how) {
		return
	}
	s.decideGuestRequest(func(g GuestRequests) decideRound {
		return func(ctx context.Context, meta svcorder.Meta, publicID string) (svcorder.Decision, error) {
			return g.AcceptRound(ctx, meta, publicID, how)
		}
	})(w, r)
}

func (s *Server) decideGuestRequest(pick func(GuestRequests) decideRound) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		got, err := pick(s.guestRequests)(r.Context(), Meta(r), r.PathValue("id"))
		if err != nil {
			s.writeOrderError(w, r, err)
			return
		}
		writeJSON(w, s.log, http.StatusOK, guestDecisionResponse{
			ID: got.Round.PublicID, Status: got.Round.Status, TableID: got.Round.TableID, OrderID: got.OrderPublicID,
		})
	}
}

// toJoinableBills is the bills a request could join, as the till is told
// them; none for a request at a table with no bill open.
func toJoinableBills(bills []svcorder.JoinableBill) []joinableBillResponse {
	if len(bills) == 0 {
		return nil
	}
	out := make([]joinableBillResponse, len(bills))
	for i, b := range bills {
		out[i] = joinableBillResponse{
			OrderID: b.PublicID, Number: b.Number, TradingDay: b.TradingDay, EarlierDay: b.EarlierDay,
			Total: b.Total, BalanceDue: b.BalanceDue,
		}
	}
	return out
}

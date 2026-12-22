package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/domain/menu"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/payment"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// Orders is what the API needs from the order service.
// *service/order.Service is the implementation.
type Orders interface {
	Resolve(ctx context.Context, venueID int64, publicID string) (int64, error)
	Order(ctx context.Context, venueID, orderID int64) (svcorder.Result, error)
	OpenOrders(ctx context.Context, venueID int64) (svcorder.OpenTickets, error)
	OrderHistory(ctx context.Context, venueID, orderID int64) (svcorder.History, error)
	Split(ctx context.Context, venueID, orderID int64, req svcorder.SplitRequest) (payment.Split, error)
	Invoice(ctx context.Context, venueID, orderID, seq int64) (svcorder.IssuedInvoice, error)
	// EBillLink is an issued invoice's e-bill link, "" for none (Phase 19
	// Task 15d1).
	EBillLink(ctx context.Context, venueID int64, invoiceNo string) (string, error)
	// UPICode is the venue's UPI code for one payment on an order: amount
	// of the bill and tip on top, in minor units (Phase 20 Task 38a).
	UPICode(ctx context.Context, venueID, orderID, amount, tip int64) (svcorder.UPICode, error)
	Reprint(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.ReprintInvoice) (svcorder.Result, error)
	PlanCredit(ctx context.Context, venueID, orderID int64, req order.CreditRequest) (order.CreditPlan, error)
	PastBills(ctx context.Context, venueID int64, query string) ([]svcorder.Result, error)
	DayOrders(ctx context.Context, venueID int64) (svcorder.Day, error)
	Waiting(ctx context.Context, venueID int64) (svcorder.Waits, error)
	Credit(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.IssueCredit) (svcorder.Result, error)
	Hold(ctx context.Context, meta svcorder.Meta, orderID int64) (svcorder.Result, error)
	PrintBill(ctx context.Context, meta svcorder.Meta, orderID int64) (svcorder.Result, error)
	ReprintTicket(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.BumpTicket) (svcorder.Result, error)
	PrintReceipt(ctx context.Context, meta svcorder.Meta, orderID, invoiceSeq int64) (svcorder.Result, error)
	MoveTable(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.MoveTable) (svcorder.Result, error)
	JoinTables(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.JoinTables) (svcorder.Result, error)
	PartTables(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.PartTables) (svcorder.Result, error)
	ChangeCovers(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.ChangeCovers) (svcorder.Result, error)
	JoinOrder(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.JoinOrder) (svcorder.Result, error)
	Resume(ctx context.Context, meta svcorder.Meta, orderID int64) (svcorder.Result, error)

	Open(ctx context.Context, meta svcorder.Meta, cmd svcorder.OpenOrder) (svcorder.Result, error)
	AddLine(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.AddLine) (svcorder.Result, error)
	ChangeQty(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.ChangeQty) (svcorder.Result, error)
	ModifyLine(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.ModifyLine) (svcorder.Result, error)
	VoidLine(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.VoidLine) (svcorder.Result, error)
	RemoveLine(ctx context.Context, meta svcorder.Meta, orderID, lineID int64) (svcorder.Result, error)
	CompLine(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.CompLine) (svcorder.Result, error)
	ApplyDiscount(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.ApplyDiscount) (svcorder.Result, error)
	RemoveDiscount(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.RemoveDiscount) (svcorder.Result, error)
	AddNote(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.AddNote) (svcorder.Result, error)
	// Who the bill is to (ADR-633).
	SetBuyer(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.SetBuyer) (svcorder.Result, error)
	ClearBuyer(ctx context.Context, meta svcorder.Meta, orderID int64) (svcorder.Result, error)
	Buyers(ctx context.Context, venueID int64, query string) ([]order.Buyer, error)
	ForgetBuyer(ctx context.Context, venueID int64, registration string) (bool, error)
	FireCourse(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.FireCourse) (svcorder.Result, error)
	Send(ctx context.Context, meta svcorder.Meta, orderID int64) (svcorder.Result, error)
	// The kitchen display's commands and read (ADR-090).
	Kitchen
	SendTicket(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.SendTicket) (svcorder.Result, error)
	TenderPayment(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.TenderPayment) (svcorder.Result, error)
	VoidPayment(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.VoidPayment) (svcorder.Result, error)
	Refund(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.Refund) (svcorder.Result, error)
	IssueInvoice(ctx context.Context, meta svcorder.Meta, orderID int64) (svcorder.Result, error)
	Close(ctx context.Context, meta svcorder.Meta, orderID int64) (svcorder.Result, error)
	CloseSending(ctx context.Context, meta svcorder.Meta, orderID int64) (svcorder.Result, error)
	Reopen(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.Reopen) (svcorder.Result, error)
}

// WithOrders mounts the order endpoints. They need WithDevices and
// WithStaff: every one of them is a signed-in staff member on a paired
// device, and without those the routes are not mounted at all.
func WithOrders(o Orders) Option {
	return func(s *Server) { s.orders = o }
}

// mountOrders routes /api/v1/orders.
//
// Every route is the same shape: the permission it needs, then a handler
// that decodes, calls one service method and encodes. The overrides are on
// the five actions a cashier must not do alone.
func (s *Server) mountOrders(mux *http.ServeMux) {
	if s.devices == nil || s.staff == nil || s.orders == nil {
		return
	}
	post := func(pattern string, p auth.Permission, h http.HandlerFunc) {
		mux.Handle("POST "+pattern, s.requireDevice(s.requireStaff(s.requirePermission(p, h))))
		mux.HandleFunc(pattern, s.methodNotAllowed)
	}

	// The literal path wins over {id}: an order's id is never "closed".
	mux.Handle("GET /api/v1/orders/closed", s.requireDevice(s.requireStaff(
		s.requirePermission(auth.PermOrderOpen, http.HandlerFunc(s.listPastBills)))))
	// As is "today": the orders list of the trading day (rebuild Task 10a).
	mux.Handle("GET /api/v1/orders/today", s.requireDevice(s.requireStaff(
		s.requirePermission(auth.PermOrderOpen, http.HandlerFunc(s.listDayOrders)))))
	// As is "waiting": the orders with a ticket late in the kitchen (ADR-473).
	mux.Handle("GET /api/v1/orders/waiting", s.requireDevice(s.requireStaff(
		s.requirePermission(auth.PermOrderOpen, http.HandlerFunc(s.listWaiting)))))
	mux.Handle("GET /api/v1/orders/{id}", s.requireDevice(s.requireStaff(
		s.requirePermission(auth.PermOrderOpen, http.HandlerFunc(s.readOrder)))))
	mux.Handle("POST /api/v1/orders", s.requireDevice(s.requireStaff(
		s.requirePermission(auth.PermOrderOpen, http.HandlerFunc(s.openOrder)))))
	mux.Handle("GET /api/v1/orders", s.requireDevice(s.requireStaff(
		s.requirePermission(auth.PermOrderOpen, http.HandlerFunc(s.listOpenOrders)))))
	mux.HandleFunc("/api/v1/orders", s.methodNotAllowed)
	mux.HandleFunc("/api/v1/orders/{id}", s.methodNotAllowed)
	mux.Handle("GET /api/v1/orders/{id}/events", s.requireDevice(s.requireStaff(
		s.requirePermission(auth.PermOrderOpen, http.HandlerFunc(s.orderHistory)))))
	mux.HandleFunc("/api/v1/orders/{id}/events", s.methodNotAllowed)
	mux.Handle("GET /api/v1/orders/{id}/invoices/{seq}", s.requireDevice(s.requireStaff(
		s.requirePermission(auth.PermPaymentTake, http.HandlerFunc(s.readInvoice)))))
	mux.HandleFunc("/api/v1/orders/{id}/invoices/{seq}", s.methodNotAllowed)
	mux.Handle("GET /api/v1/orders/{id}/invoices/{seq}/ebill", s.requireDevice(s.requireStaff(
		s.requirePermission(auth.PermPaymentTake, http.HandlerFunc(s.readEBill)))))
	mux.HandleFunc("/api/v1/orders/{id}/invoices/{seq}/ebill", s.methodNotAllowed)
	mux.Handle("GET /api/v1/orders/{id}/upi-code", s.requireDevice(s.requireStaff(
		s.requirePermission(auth.PermPaymentTake, http.HandlerFunc(s.readUPICode)))))
	mux.HandleFunc("/api/v1/orders/{id}/upi-code", s.methodNotAllowed)

	// What the cashier at the till may do on their own. The two that put a
	// price on the bill take it from the menu, never from the till
	// (ADR-256), so without a menu to read they are not mounted at all.
	if s.menus != nil {
		post("/api/v1/orders/{id}/lines", auth.PermOrderOpen, s.addLine)
		post("/api/v1/orders/{id}/lines/{line}/modifiers", auth.PermOrderEdit, s.modifyLine)
	}
	post("/api/v1/orders/{id}/lines/{line}/qty", auth.PermOrderEdit, s.changeQty)
	post("/api/v1/orders/{id}/lines/{line}/remove", auth.PermOrderEdit, s.removeLine)
	post("/api/v1/orders/{id}/notes", auth.PermOrderEdit, s.addNote)
	post("/api/v1/orders/{id}/hold", auth.PermOrderEdit, s.holdOrder)
	// Who the bill is to, named or taken off again (ADR-633): no money
	// moves, so whoever works the order may, as they may note it.
	post("/api/v1/orders/{id}/buyer", auth.PermOrderEdit, s.setBuyer)
	post("/api/v1/orders/{id}/buyer/remove", auth.PermOrderEdit, s.clearBuyer)
	// The buyers the till remembers (ADR-642): read by whoever may name a
	// buyer on a bill, forgotten by whoever keeps the venue's settings.
	mux.Handle("GET /api/v1/buyers", s.requireDevice(s.requireStaff(
		s.requirePermission(auth.PermOrderEdit, http.HandlerFunc(s.listBuyers)))))
	mux.HandleFunc("/api/v1/buyers", s.methodNotAllowed)
	post("/api/v1/buyers/forget", auth.PermSettingsEdit, s.forgetBuyer)
	// Where the party sits (ADR-088).
	post("/api/v1/orders/{id}/table", auth.PermOrderEdit, s.moveTable)
	post("/api/v1/orders/{id}/tables/join", auth.PermOrderEdit, s.joinTables)
	post("/api/v1/orders/{id}/tables/part", auth.PermOrderEdit, s.partTables)
	// How many guests it has, counted again (ADR-644).
	post("/api/v1/orders/{id}/covers", auth.PermOrderEdit, s.changeCovers)
	// Another table's order onto this bill (ADR-644, 13): whoever may join
	// a free table to a party may join a seated one. Nobody is asked: no
	// money leaves, and both orders' histories name who did it.
	post("/api/v1/orders/{id}/join", auth.PermOrderEdit, s.joinOrder)
	post("/api/v1/orders/{id}/resume", auth.PermOrderEdit, s.resumeOrder)
	post("/api/v1/orders/{id}/courses/{course}/fire", auth.PermOrderEdit, s.fireCourse)
	post("/api/v1/orders/{id}/tickets", auth.PermOrderEdit, s.sendTicket)
	// The till's Send: what is waiting, each station its own (ADR-089).
	post("/api/v1/orders/{id}/send", auth.PermOrderEdit, s.sendOrder)
	// The bill before payment, on the receipt printer (ADR-434): whoever
	// works the order brings it to the table, as they send it to the kitchen.
	post("/api/v1/orders/{id}/bill", auth.PermOrderEdit, s.printBill)
	// A sent ticket printed again, headed REPRINT (ADR-467): whoever works
	// the order asks, as they sent it.
	post("/api/v1/orders/{id}/tickets/{seq}/reprint", auth.PermOrderEdit, s.reprintTicket)
	// The receipt after payment, at a venue that prints one only when asked
	// (Phase 19 Task 9b): the bill's permission, as it is the same paper.
	post("/api/v1/orders/{id}/invoices/{seq}/receipt", auth.PermOrderEdit, s.printReceipt)
	post("/api/v1/orders/{id}/split", auth.PermPaymentTake, s.splitOrder)
	post("/api/v1/orders/{id}/payments", auth.PermPaymentTake, s.tenderPayment)
	post("/api/v1/orders/{id}/invoice", auth.PermPaymentTake, s.issueInvoice)
	post("/api/v1/orders/{id}/close", auth.PermPaymentTake, s.closeOrder)

	// What takes a manager. These ask only that the caller is working the
	// register: the permission that matters is the authoriser's, checked
	// against their PIN inside the handler. Requiring it of the caller too
	// would mean a cashier could never void, manager or no manager, which
	// is the opposite of what an override is for.
	post("/api/v1/orders/{id}/lines/{line}/void", auth.PermOrderOpen, s.voidLine)
	post("/api/v1/orders/{id}/lines/{line}/comp", auth.PermOrderOpen, s.compLine)
	post("/api/v1/orders/{id}/discounts", auth.PermOrderOpen, s.applyDiscount)
	post("/api/v1/orders/{id}/discounts/{seq}/remove", auth.PermOrderOpen, s.removeDiscount)
	post("/api/v1/orders/{id}/payments/{payment}/void", auth.PermOrderOpen, s.voidPayment)
	post("/api/v1/orders/{id}/refunds", auth.PermOrderOpen, s.refund)
	post("/api/v1/orders/{id}/reopen", auth.PermOrderOpen, s.reopenOrder)
	post("/api/v1/orders/{id}/invoices/{seq}/reprint", auth.PermOrderOpen, s.reprintInvoice)
	// A credit note's figures before approval, and the credit note itself,
	// with its refunds (ADR-083). Issuing needs a manager's refund.give.
	post("/api/v1/orders/{id}/credit-notes/preview", auth.PermOrderOpen, s.previewCredit)
	post("/api/v1/orders/{id}/credit-notes", auth.PermOrderOpen, s.issueCredit)
}

// The request bodies. Those that are exactly a service command are that
// command; the rest add the manager's override, or take an ID from the path
// rather than the body.
type (
	openOrderRequest  = svcorder.OpenOrder
	addLineRequest    = svcorder.AddLine
	addNoteRequest    = svcorder.AddNote
	sendTicketRequest = svcorder.SendTicket
)

// tenderRequest is a payment. A tip over the venue's ceiling carries a
// manager's override (ADR-261); with none, both fields are left out or empty.
// It is not the service's command: the command's authoriser is a staff id
// the API sets from a checked PIN, never one a body names.
type tenderRequest struct {
	Method       order.PaymentMethod `json:"method"`
	Amount       money.Amount        `json:"amount"`
	Tip          money.Amount        `json:"tip"`
	Reference    string              `json:"reference,omitempty"`
	AuthorisedBy string              `json:"authorised_by,omitempty"`
	PIN          string              `json:"pin,omitempty"`
	// Received is the cash handed over, for cash only (ADR-624): at least
	// the amount and the tip. A till from before sends none.
	Received money.Amount `json:"received,omitzero"`
}

type changeQtyRequest struct {
	From int64 `json:"from"`
	To   int64 `json:"to"`
}

// modifyLineRequest replaces a line's modifiers. From is what the terminal
// believes the line has; a stale one is refused with modifiers_mismatch.
// Only the ids in To are read: the names and prices come from the menu.
type modifyLineRequest struct {
	From []order.Modifier `json:"from"`
	To   []order.Modifier `json:"to"`
}

type voidLineRequest struct {
	Override
	ReasonCode string `json:"reason_code"`
}

type discountRequest struct {
	Override
	Scope       order.Scope        `json:"scope"`
	LineID      int64              `json:"line_id,omitempty"`
	Kind        order.DiscountKind `json:"kind"`
	BasisPoints int32              `json:"basis_points,omitempty"`
	Amount      *amount            `json:"amount,omitempty"`
	Reason      string             `json:"reason"`
}

// removeDiscountRequest is the body of POST /orders/{id}/discounts/{seq}/remove:
// why the discount goes, and the manager's approval (ADR-373).
type removeDiscountRequest struct {
	Override
	Reason string `json:"reason,omitempty"`
}

// amount mirrors money.Amount for a request body, so a discount can leave
// it out entirely.
type amount struct {
	Minor    int64  `json:"minor"`
	Currency string `json:"currency"`
}

type voidPaymentRequest struct {
	Override
	Reason string `json:"reason"`
}

type refundRequest struct {
	Override
	Amount           amount `json:"amount"`
	AgainstPaymentID int64  `json:"against_payment_id"`
	Reason           string `json:"reason"`
}

type reopenRequest struct {
	Override
	Reason string `json:"reason"`
}

// readOrder is an order as it stands.
func (s *Server) readOrder(w http.ResponseWriter, r *http.Request) {
	orderID, ok := s.resolveOrder(w, r)
	if !ok {
		return
	}
	res, err := s.orders.Order(r.Context(), Meta(r).VenueID, orderID)
	if err != nil {
		s.writeOrderError(w, r, err)
		return
	}
	writeJSON(w, s.log, http.StatusOK, toOrderResponse(res, s.now()))
}

// listOpenOrders answers with every ticket not yet closed, for the till's
// ticket list, and how long one may run before it shows as late.
func (s *Server) listOpenOrders(w http.ResponseWriter, r *http.Request) {
	open, err := s.orders.OpenOrders(r.Context(), Meta(r).VenueID)
	if err != nil {
		s.writeOrderError(w, r, err)
		return
	}
	writeJSON(w, s.log, http.StatusOK, toOpenTicketsResponse(open))
}

// orderHistory answers with an order's events and the names they mention,
// for the till's timeline. Read-only; the events are the record.
func (s *Server) orderHistory(w http.ResponseWriter, r *http.Request) {
	orderID, ok := s.resolveOrder(w, r)
	if !ok {
		return
	}
	h, err := s.orders.OrderHistory(r.Context(), Meta(r).VenueID, orderID)
	if err != nil {
		s.writeOrderError(w, r, err)
		return
	}
	writeJSON(w, s.log, http.StatusOK, toHistoryResponse(h))
}

// holdOrder and resumeOrder take no body (ADR-074).
func (s *Server) holdOrder(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		return s.orders.Hold(r.Context(), meta, orderID)
	})
}

func (s *Server) printBill(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		return s.orders.PrintBill(r.Context(), meta, orderID)
	})
}

func (s *Server) reprintTicket(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		seq, ok := s.pathID(w, r, "seq")
		if !ok {
			return svcorder.Result{}, errAnswered
		}
		return s.orders.ReprintTicket(r.Context(), meta, orderID, svcorder.BumpTicket{TicketSeq: seq})
	})
}

func (s *Server) resumeOrder(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		return s.orders.Resume(r.Context(), meta, orderID)
	})
}

func (s *Server) openOrder(w http.ResponseWriter, r *http.Request) {
	var req openOrderRequest
	if !s.decode(w, r, &req) {
		return
	}
	res, err := s.orders.Open(r.Context(), Meta(r), req)
	s.writeCommand(w, r, res, err, http.StatusCreated)
}

// addLine rings up a line. The till says which item, which choices, how
// many and the course; the name, the prices, the station and the tax facts
// are the menu's as it stands now, whatever the body says (ADR-256).
func (s *Server) addLine(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		var req addLineRequest
		if !s.decode(w, r, &req) {
			return svcorder.Result{}, errAnswered
		}
		line, ok := s.priceLine(w, r, req)
		if !ok {
			return svcorder.Result{}, errAnswered
		}
		return s.orders.AddLine(r.Context(), meta, orderID, line)
	})
}

func (s *Server) changeQty(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		var req changeQtyRequest
		lineID, ok := s.pathID(w, r, "line")
		if !ok || !s.decode(w, r, &req) || !s.qtyAllowed(w, req.To, "to") {
			return svcorder.Result{}, errAnswered
		}
		return s.orders.ChangeQty(r.Context(), meta, orderID, svcorder.ChangeQty{
			LineID: lineID, From: req.From, To: req.To,
		})
	})
}

func (s *Server) modifyLine(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		var req modifyLineRequest
		lineID, ok := s.pathID(w, r, "line")
		if !ok || !s.decode(w, r, &req) {
			return svcorder.Result{}, errAnswered
		}
		to, err := s.priceChoices(r, orderID, lineID, req.To)
		if err != nil {
			s.writePickError(w, r, err, "to")
			return svcorder.Result{}, errAnswered
		}
		return s.orders.ModifyLine(r.Context(), meta, orderID, svcorder.ModifyLine{
			LineID: lineID, From: req.From, To: to,
		})
	})
}

// maxTillQty is the most of one item a till may put on one line. The
// guest's bound, menu.MaxPickQty, is a conversation with staff; a till is
// staff, so this is only a guard against a slip on the keypad. Rung or
// changed, since the kitchen's card draws a row for each (ADR-742).
const maxTillQty = 999

// qtyAllowed reports whether a line may hold qty, and answers when it may
// not, at the field that said it.
func (s *Server) qtyAllowed(w http.ResponseWriter, qty int64, field string) bool {
	if qty <= maxTillQty {
		return true
	}
	writeFieldError(w, s.log, http.StatusBadRequest, CodeInvalidRequest,
		fmt.Sprintf("A line can hold at most %d of one item. Ring the rest on another line.", maxTillQty), field)
	return false
}

// priceLine rings the till's line from the menu: the item and the choices
// the till asked for, at the menu's prices and tax facts. How many and the
// course stay the till's. A price that differs from the menu's is not an
// error, only a till that has not yet reloaded a changed menu: the menu's
// price is the one charged.
func (s *Server) priceLine(w http.ResponseWriter, r *http.Request, req addLineRequest) (svcorder.AddLine, bool) {
	if !s.qtyAllowed(w, req.Qty, "qty") {
		return svcorder.AddLine{}, false
	}
	m, err := s.menus.Menu(r.Context(), Meta(r).VenueID)
	if err != nil {
		s.menuFailed(w, r, err)
		return svcorder.AddLine{}, false
	}
	// Rung as one, because Ring holds a pick to the guest's bound; the
	// quantity goes back on below, for the projection to check.
	rung, err := m.Ring(menu.Pick{ItemID: req.ItemID, ModifierIDs: modifierIDs(req.Modifiers), Qty: 1}, s.now())
	if err != nil {
		s.writePickError(w, r, err, "item_id")
		return svcorder.AddLine{}, false
	}
	if req.UnitPrice != rung.UnitPrice || req.TaxRate != rung.TaxRate || req.TaxExempt != rung.TaxExempt ||
		req.PriceIncludesTax != rung.PriceIncludesTax {
		s.log.Debug("a till's line was priced from the menu, not as sent",
			"request_id", RequestID(r.Context()), "venue_id", Meta(r).VenueID, "item_id", rung.ItemID,
			"sent_minor", req.UnitPrice.Minor, "menu_minor", rung.UnitPrice.Minor)
	}
	rung.Qty = req.Qty
	rung.Course = req.Course
	return svcorder.AddLine(rung), true
}

// priceChoices rings the choices a line is to have, for the item already on
// it, and answers them with the menu's names and prices. A dish that sold
// out since it was rung is on the bill already, so its choices can still
// change, and so can a line whose choice has since run out (ADR-618); a new
// choice that has run out cannot be put on it. One taken off the menu
// cannot change, and has to be voided instead.
func (s *Server) priceChoices(r *http.Request, orderID, lineID int64, to []order.Modifier) ([]order.Modifier, error) {
	venueID := Meta(r).VenueID
	current, err := s.orders.Order(r.Context(), venueID, orderID)
	if err != nil {
		return nil, err
	}
	line, ok := lineOf(current.State, lineID)
	if !ok {
		return nil, fmt.Errorf("line %d: %w", lineID, order.ErrLineNotFound)
	}
	m, err := s.menus.Menu(r.Context(), venueID)
	if err != nil {
		return nil, fmt.Errorf("reading the menu: %w", err)
	}
	// The choices only: the line keeps the price it was rung at, and the
	// projection holds it to that, not the menu's now (ADR-546).
	return m.ForLine(line.ItemID, modifierIDs(line.Modifiers)).RingChoices(
		menu.Pick{ItemID: line.ItemID, ModifierIDs: modifierIDs(to), Qty: 1}, s.now())
}

// lineOf is a line on the order, by its id.
func lineOf(st order.State, lineID int64) (order.Line, bool) {
	for _, l := range st.Lines {
		if l.ID == lineID {
			return l, true
		}
	}
	return order.Line{}, false
}

// modifierIDs are the ids of the choices a till sent. Their names and
// prices are not read.
func modifierIDs(mods []order.Modifier) []int64 {
	ids := make([]int64, len(mods))
	for i, mod := range mods {
		ids[i] = mod.ModifierID
	}
	return ids
}

// writePickError answers a line the menu cannot ring, in words a cashier
// can act on. Anything that is not the menu's refusal is the order path's.
func (s *Server) writePickError(w http.ResponseWriter, r *http.Request, err error, field string) {
	var pick *menu.PickError
	if !errors.As(err, &pick) {
		s.writeOrderError(w, r, err)
		return
	}
	item := "That item"
	if pick.Item != "" {
		item = pick.Item
	}
	switch {
	case errors.Is(err, menu.ErrNoSuchItem):
		writeFieldError(w, s.log, http.StatusUnprocessableEntity, CodeDishUnavailable,
			"That item is no longer on the menu. Reload the menu and try again.", "item_id")
	case errors.Is(err, menu.ErrSoldOut):
		writeFieldError(w, s.log, http.StatusConflict, CodeDishUnavailable,
			item+" is sold out. Reload the menu to see what is on sale.", "item_id")
	case errors.Is(err, menu.ErrChoiceSoldOut):
		// The dish is on sale with another choice (ADR-618).
		writeFieldError(w, s.log, http.StatusConflict, CodeChoicesInvalid,
			pick.Choice+" has run out, so it cannot go on "+item+". Choose another.", field)
	case errors.Is(err, menu.ErrChoices):
		writeFieldError(w, s.log, http.StatusUnprocessableEntity, CodeChoicesInvalid,
			"The choices for "+item+" do not match the menu. Reload the menu and choose again.", field)
	case errors.Is(err, menu.ErrBelowZero):
		writeFieldError(w, s.log, http.StatusUnprocessableEntity, CodeLineBelowZero,
			"These choices take "+item+" below nothing. Choose others.", field)
	default:
		writeFieldError(w, s.log, http.StatusBadRequest, CodeInvalidRequest, pick.Error(), field)
	}
}

// removeLine takes off a line rung up by mistake, before anything has
// happened to it, with no manager (ADR-073). It takes no body.
func (s *Server) removeLine(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		lineID, ok := s.pathID(w, r, "line")
		if !ok {
			return svcorder.Result{}, errAnswered
		}
		return s.orders.RemoveLine(r.Context(), meta, orderID, lineID)
	})
}

func (s *Server) voidLine(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		var req voidLineRequest
		lineID, ok := s.pathID(w, r, "line")
		if !ok || !s.decode(w, r, &req) {
			return svcorder.Result{}, errAnswered
		}
		by, ok := s.authorise(w, r, req.Override, auth.PermLineVoid)
		if !ok {
			return svcorder.Result{}, errAnswered
		}
		return s.orders.VoidLine(r.Context(), meta, orderID, svcorder.VoidLine{
			LineID: lineID, ReasonCode: req.ReasonCode, AuthorisedBy: by.ID,
		})
	})
}

func (s *Server) compLine(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		var req voidLineRequest
		lineID, ok := s.pathID(w, r, "line")
		if !ok || !s.decode(w, r, &req) {
			return svcorder.Result{}, errAnswered
		}
		by, ok := s.authorise(w, r, req.Override, auth.PermLineComp)
		if !ok {
			return svcorder.Result{}, errAnswered
		}
		return s.orders.CompLine(r.Context(), meta, orderID, svcorder.CompLine{
			LineID: lineID, ReasonCode: req.ReasonCode, AuthorisedBy: by.ID,
		})
	})
}

func (s *Server) applyDiscount(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		var req discountRequest
		if !s.decode(w, r, &req) {
			return svcorder.Result{}, errAnswered
		}
		by, ok := s.authorise(w, r, req.Override, auth.PermDiscountGive)
		if !ok {
			return svcorder.Result{}, errAnswered
		}
		cmd := svcorder.ApplyDiscount{
			Scope: req.Scope, LineID: req.LineID, Kind: req.Kind,
			BasisPoints: req.BasisPoints, Reason: req.Reason, AuthorisedBy: by.ID,
		}
		if req.Amount != nil {
			value := toMoney(*req.Amount)
			cmd.Amount = &value
		}
		return s.orders.ApplyDiscount(r.Context(), meta, orderID, cmd)
	})
}

func (s *Server) removeDiscount(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		seq, ok := s.pathID(w, r, "seq")
		if !ok {
			return svcorder.Result{}, errAnswered
		}
		var req removeDiscountRequest
		if !s.decode(w, r, &req) {
			return svcorder.Result{}, errAnswered
		}
		// Taking a discount off is the same permission as giving one.
		by, ok := s.authorise(w, r, req.Override, auth.PermDiscountGive)
		if !ok {
			return svcorder.Result{}, errAnswered
		}
		return s.orders.RemoveDiscount(r.Context(), meta, orderID, svcorder.RemoveDiscount{Seq: seq, Reason: req.Reason, AuthorisedBy: by.ID})
	})
}

func (s *Server) addNote(w http.ResponseWriter, r *http.Request) {
	bodyCommand(s, w, r, s.orders.AddNote)
}

// setBuyer names who the bill is to, as typed: the service makes it clean
// and holds it to the order's tax profile (ADR-633).
//
//	POST /api/v1/orders/{id}/buyer  {"name", "registration", "address": []}
func (s *Server) setBuyer(w http.ResponseWriter, r *http.Request) {
	bodyCommand(s, w, r, s.orders.SetBuyer)
}

// clearBuyer takes the buyer off the bill again.
//
//	POST /api/v1/orders/{id}/buyer/remove
func (s *Server) clearBuyer(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		return s.orders.ClearBuyer(r.Context(), meta, orderID)
	})
}

type (
	moveTableRequest  = svcorder.MoveTable
	joinTablesRequest = svcorder.JoinTables
	partTablesRequest = svcorder.PartTables
)

func (s *Server) moveTable(w http.ResponseWriter, r *http.Request) {
	bodyCommand(s, w, r, s.orders.MoveTable)
}

func (s *Server) joinTables(w http.ResponseWriter, r *http.Request) {
	bodyCommand(s, w, r, s.orders.JoinTables)
}

func (s *Server) partTables(w http.ResponseWriter, r *http.Request) {
	bodyCommand(s, w, r, s.orders.PartTables)
}

// joinOrderRequest names the order that comes onto the bill, by its id.
type joinOrderRequest = svcorder.JoinOrder

// joinOrder joins another table's order to this bill (ADR-644, 13): its
// dishes, tickets, tables, guests and notes come onto the bill, and it
// ends. The answer is the bill.
//
//	POST /api/v1/orders/{id}/join
func (s *Server) joinOrder(w http.ResponseWriter, r *http.Request) {
	bodyCommand(s, w, r, s.orders.JoinOrder)
}

// changeCoversRequest is the count the screen saw and the count now.
type changeCoversRequest = svcorder.ChangeCovers

// changeCovers counts an order's guests again (ADR-644).
//
//	POST /api/v1/orders/{id}/covers
func (s *Server) changeCovers(w http.ResponseWriter, r *http.Request) {
	bodyCommand(s, w, r, s.orders.ChangeCovers)
}

func (s *Server) sendOrder(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		return s.orders.Send(r.Context(), meta, orderID)
	})
}

func (s *Server) fireCourse(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		course, ok := s.pathID(w, r, "course")
		if !ok {
			return svcorder.Result{}, errAnswered
		}
		return s.orders.FireCourse(r.Context(), meta, orderID, svcorder.FireCourse{Course: course})
	})
}

func (s *Server) sendTicket(w http.ResponseWriter, r *http.Request) {
	bodyCommand(s, w, r, s.orders.SendTicket)
}

// tenderPayment records a payment. An override, when one is sent, is
// checked whatever the tip: a PIN that is wrong is refused, not ignored.
func (s *Server) tenderPayment(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		var req tenderRequest
		if !s.decode(w, r, &req) {
			return svcorder.Result{}, errAnswered
		}
		cmd := svcorder.TenderPayment{Method: req.Method, Amount: req.Amount, Tip: req.Tip, Reference: req.Reference, Received: req.Received}
		if req.AuthorisedBy != "" || req.PIN != "" {
			by, ok := s.authorise(w, r, Override{AuthorisedBy: req.AuthorisedBy, PIN: req.PIN}, auth.PermTipApprove)
			if !ok {
				return svcorder.Result{}, errAnswered
			}
			cmd.AuthorisedBy = by.ID
		}
		return s.orders.TenderPayment(r.Context(), meta, orderID, cmd)
	})
}

func (s *Server) voidPayment(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		var req voidPaymentRequest
		paymentID, ok := s.pathID(w, r, "payment")
		if !ok || !s.decode(w, r, &req) {
			return svcorder.Result{}, errAnswered
		}
		by, ok := s.authorise(w, r, req.Override, auth.PermPaymentVoid)
		if !ok {
			return svcorder.Result{}, errAnswered
		}
		return s.orders.VoidPayment(r.Context(), meta, orderID, svcorder.VoidPayment{
			PaymentID: paymentID, Reason: req.Reason, AuthorisedBy: by.ID,
		})
	})
}

func (s *Server) refund(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		var req refundRequest
		if !s.decode(w, r, &req) {
			return svcorder.Result{}, errAnswered
		}
		by, ok := s.authorise(w, r, req.Override, auth.PermRefundGive)
		if !ok {
			return svcorder.Result{}, errAnswered
		}
		return s.orders.Refund(r.Context(), meta, orderID, svcorder.Refund{
			Amount: toMoney(req.Amount), AgainstPaymentID: req.AgainstPaymentID, Reason: req.Reason, AuthorisedBy: by.ID,
		})
	})
}

func (s *Server) issueInvoice(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		return s.orders.IssueInvoice(r.Context(), meta, orderID)
	})
}

// closeRequest is a close's optional body. send_waiting closes a table's
// ticket after sending what waits for a course nobody fired; without it that
// close is refused, so the till can ask (TILL-52, ADR-533). A till from
// before sends no body, which is a plain close.
type closeRequest struct {
	SendWaiting bool `json:"send_waiting"`
}

func (s *Server) closeOrder(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		var req closeRequest
		if r.ContentLength != 0 && !s.decode(w, r, &req) {
			return svcorder.Result{}, errAnswered
		}
		if req.SendWaiting {
			return s.orders.CloseSending(r.Context(), meta, orderID)
		}
		return s.orders.Close(r.Context(), meta, orderID)
	})
}

func (s *Server) reopenOrder(w http.ResponseWriter, r *http.Request) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		var req reopenRequest
		if !s.decode(w, r, &req) {
			return svcorder.Result{}, errAnswered
		}
		by, ok := s.authorise(w, r, req.Override, auth.PermOrderReopen)
		if !ok {
			return svcorder.Result{}, errAnswered
		}
		return s.orders.Reopen(r.Context(), meta, orderID, svcorder.Reopen{
			Reason: req.Reason, AuthorisedBy: by.ID,
		})
	})
}

// errAnswered means a handler has already written the response. It never
// reaches a client: command checks for it and returns.
var errAnswered = errors.New("api: the client has been answered")

// command is the shape every mutating order endpoint shares: resolve the
// order from its public ID, run one service call, and encode the result.
func (s *Server) command(w http.ResponseWriter, r *http.Request, run func(orderID int64, meta svcorder.Meta) (svcorder.Result, error)) {
	orderID, ok := s.resolveOrder(w, r)
	if !ok {
		return
	}
	res, err := run(orderID, Meta(r))
	if errors.Is(err, errAnswered) {
		return
	}
	s.writeCommand(w, r, res, err, http.StatusOK)
}

// bodyCommand is command for an endpoint whose one input is its JSON body,
// handed to the service as decoded. Go has no generic methods, hence the
// function taking the server.
func bodyCommand[T any](s *Server, w http.ResponseWriter, r *http.Request,
	call func(context.Context, svcorder.Meta, int64, T) (svcorder.Result, error)) {
	s.command(w, r, func(orderID int64, meta svcorder.Meta) (svcorder.Result, error) {
		var req T
		if !s.decode(w, r, &req) {
			return svcorder.Result{}, errAnswered
		}
		return call(r.Context(), meta, orderID, req)
	})
}

// writeCommand encodes a service result, or maps its error.
func (s *Server) writeCommand(w http.ResponseWriter, r *http.Request, res svcorder.Result, err error, status int) {
	if err != nil {
		s.writeOrderError(w, r, err)
		return
	}
	// A replayed command created nothing this time, whatever it created the
	// first time, so it answers 200 rather than 201.
	if res.Replayed {
		status = http.StatusOK
	}
	writeJSON(w, s.log, status, toCommandResponse(res, s.now()))
}

// resolveOrder turns the {id} in the path into the order's internal ID, at
// the caller's venue.
func (s *Server) resolveOrder(w http.ResponseWriter, r *http.Request) (int64, bool) {
	orderID, err := s.orders.Resolve(r.Context(), Meta(r).VenueID, r.PathValue("id"))
	if err != nil {
		s.writeOrderError(w, r, err)
		return 0, false
	}
	return orderID, true
}

// pathID reads a positive integer out of the path.
func (s *Server) pathID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id < 1 {
		writeFieldError(w, s.log, http.StatusBadRequest, CodeInvalidRequest,
			"that is not a "+name+" id", name)
		return 0, false
	}
	return id, true
}

// decode reads a JSON body, answering the client itself if it cannot.
func (s *Server) decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := decodeJSON(w, r, dst); err != nil {
		writeError(w, s.log, http.StatusBadRequest, CodeInvalidRequest, err.Error())
		return false
	}
	return true
}

func toMoney(a amount) money.Amount {
	return money.Amount{Minor: a.Minor, Currency: a.Currency}
}

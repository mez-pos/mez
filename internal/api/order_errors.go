package api

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/mez-pos/mez/internal/device/printq"
	"github.com/mez-pos/mez/internal/domain/fsm"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/payment"
	"github.com/mez-pos/mez/internal/domain/shift"
	"github.com/mez-pos/mez/internal/domain/tax"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// The order error codes. A client switches on these, so they change only
// with the API version.
const (
	CodeOrderNotFound      ErrorCode = "order_not_found"
	CodeLineNotFound       ErrorCode = "line_not_found"
	CodeLineNotActive      ErrorCode = "line_not_active"
	CodePaymentNotFound    ErrorCode = "payment_not_found"
	CodePaymentNotCaptured ErrorCode = "payment_not_captured"
	CodeOrderClosed        ErrorCode = "order_closed"
	CodeOrderNotClosed     ErrorCode = "order_not_closed"
	CodeQtyMismatch        ErrorCode = "qty_mismatch"
	CodeModifiersMismatch  ErrorCode = "modifiers_mismatch"
	CodeLineBelowZero      ErrorCode = "line_below_zero"
	CodeLineInKitchen      ErrorCode = "line_in_kitchen"
	CodeNeedsApproval      ErrorCode = "needs_approval"
	CodeTipNeedsApproval   ErrorCode = "tip_needs_approval"
	CodeOrderHeld          ErrorCode = "order_held"
	// Who the bill is to (ADR-633): each thing wrong with a buyer is a
	// code of its own, so the till's sheet puts it under the right box.
	CodeBuyerNameInvalid          ErrorCode = "buyer_name_invalid"
	CodeBuyerAddressInvalid       ErrorCode = "buyer_address_invalid"
	CodeBuyerRegistrationInvalid  ErrorCode = "buyer_registration_invalid"
	CodeBuyerRegistrationNotTaken ErrorCode = "buyer_registration_not_taken"
	CodeBuyerIsSeller             ErrorCode = "buyer_is_seller"
	CodeInvalidBuyer              ErrorCode = "invalid_buyer"
	CodeNoBuyer                   ErrorCode = "no_buyer"
	CodeOrderNotHeld              ErrorCode = "order_not_held"
	CodeBalanceDue                ErrorCode = "balance_due"
	CodeOverTender                ErrorCode = "over_tender"
	CodeOverRefund                ErrorCode = "over_refund"
	CodeDiscountTooLarge          ErrorCode = "discount_too_large"
	CodeAlreadyInvoiced           ErrorCode = "already_invoiced"
	CodeCourseAlreadyFired        ErrorCode = "course_already_fired"
	CodeNothingToSend             ErrorCode = "nothing_to_send"
	CodeLinesWaiting              ErrorCode = "lines_waiting"
	CodeNothingToBill             ErrorCode = "nothing_to_bill"
	CodeReceiptPrinted            ErrorCode = "receipt_printed"
	CodeReceiptNotPrinted         ErrorCode = "receipt_not_printed"
	CodeInvalidTransition         ErrorCode = "invalid_transition"
	CodeInvalidPayload            ErrorCode = "invalid_payload"
	CodeCurrencyMismatch          ErrorCode = "currency_mismatch"
	CodeIdempotencyKeyReused      ErrorCode = "idempotency_key_reused"
	CodeVenueNotConfigured        ErrorCode = "venue_not_configured"

	// Where the party sits (ADR-088).
	CodeTableTaken     ErrorCode = "table_taken"
	CodeTableMoved     ErrorCode = "table_moved"
	CodeTableAlreadyAt ErrorCode = "table_already_at"
	CodeTableNotJoined ErrorCode = "table_not_joined"
	CodeNoTable        ErrorCode = "no_table"
	// A delivery is not seated at a table (ADR-146).
	CodeServiceNoTable ErrorCode = "service_no_table"
	// The guests were counted on another screen since this one was drawn
	// (ADR-644).
	CodeCoversMismatch ErrorCode = "covers_mismatch"

	// Two parties, one bill (ADR-644, 9 and 13; ADR-650). An order that has
	// joined another's bill refuses what is sent to it, with the bill it
	// went to in the body.
	CodeOrderJoined ErrorCode = "order_joined"
	// Why an order may not join another's bill: each is said of the order
	// that was to join, never of the bill the request was sent to.
	CodeJoinPaid     ErrorCode = "join_paid"      // something is paid on it
	CodeJoinDiscount ErrorCode = "join_discount"  // it has a discount in force
	CodeJoinBuyer    ErrorCode = "join_buyer"     // it names a buyer the bill does not
	CodeJoinTaxes    ErrorCode = "join_taxes"     // the two opened under different taxes
	CodeJoinPaying   ErrorCode = "join_paying"    // a guest has a payment page open on it
	CodeJoinSaidPaid ErrorCode = "join_said_paid" // a guest says it is paid, unanswered
	// The refusals a bill has for itself, said of the order that was to
	// join instead: "T7's order is put aside", not "this order".
	CodeJoinOrderNotFound ErrorCode = "join_order_not_found"
	CodeJoinOrderJoined   ErrorCode = "join_order_joined" // it joined a bill already: that bill is in the body
	CodeJoinOrderClosed   ErrorCode = "join_order_closed"
	CodeJoinOrderHeld     ErrorCode = "join_order_held"
	CodeJoinOrderInvoiced ErrorCode = "join_order_invoiced"
	CodeJoinOrderNoTable  ErrorCode = "join_order_no_table"

	// The kitchen display (ADR-090).
	CodeTicketNotFound ErrorCode = "ticket_not_found"
)

// orderErrors maps every refusal the order path can produce to a status and
// a code. It is a list rather than a map because the first match wins and
// the specific errors have to come before the general ones: a currency
// mismatch is also an invalid payload, and the client wants to be told
// which.
//
// Anything not here is a bug rather than a refusal, and becomes a 500 with
// the detail in the log. That is the line this table exists to draw: a
// cashier who does something the domain forbids gets a code their terminal
// can act on, never an internal error.
var orderErrors = []struct {
	err    error
	status int
	code   ErrorCode
}{
	// The service's own refusals.
	{svcorder.ErrOrderNotFound, http.StatusNotFound, CodeOrderNotFound},
	// The day is being closed: the drawer is counted and nothing more is
	// sold on this shift (ADR-095, EC-4). Before ErrNoOpenShift, which it
	// wraps for the guest's paths.
	{shift.ErrDrawerCounted, http.StatusConflict, CodeDrawerCounted},
	// The till is shut: nothing is sold until a shift opens (ADR-094).
	{shift.ErrNoOpenShift, http.StatusConflict, CodeNoOpenShift},
	{svcorder.ErrNoSuchTable, http.StatusUnprocessableEntity, CodeTableNotFound},
	{svcorder.ErrTableTaken, http.StatusConflict, CodeTableTaken},
	{svcorder.ErrIdempotencyKeyReused, http.StatusConflict, CodeIdempotencyKeyReused},
	{svcorder.ErrVenueConfig, http.StatusConflict, CodeVenueNotConfigured},
	{svcorder.ErrNothingToSend, http.StatusConflict, CodeNothingToSend},
	// A table's dessert never fired: the till asks, then closes sending it (TILL-52, ADR-533).
	{svcorder.ErrLinesWaiting, http.StatusConflict, CodeLinesWaiting},
	{svcorder.ErrNeedsApproval, http.StatusConflict, CodeNeedsApproval},
	// A tip over the venue's ceiling with no manager (ADR-261): a 403, as a
	// permission the cashier does not hold is, and the till asks for one.
	{svcorder.ErrTipNeedsApproval, http.StatusForbidden, CodeTipNeedsApproval},
	{svcorder.ErrInvoiceNotIssued, http.StatusNotFound, CodeInvoiceNotFound},
	{svcorder.ErrRefundsMismatch, http.StatusUnprocessableEntity, CodeRefundsMismatch},
	{svcorder.ErrInvalidCommand, http.StatusBadRequest, CodeInvalidRequest},

	// Answering a guest's request (guest_requests.go).
	{svcorder.ErrRoundNotFound, http.StatusNotFound, CodeRequestNotFound},
	{svcorder.ErrRoundDecided, http.StatusConflict, CodeRequestDecided},
	{svcorder.ErrRoundLapsed, http.StatusConflict, CodeRequestLapsed},
	{svcorder.ErrBillNotOpen, http.StatusConflict, CodeBillNotOpen},
	{svcorder.ErrTableBusy, http.StatusConflict, CodeTableNotOrdering},
	{svcorder.ErrNoticeNotFound, http.StatusNotFound, CodeNoticeNotFound},

	// How a bill divides (order_split.go).
	{svcorder.ErrSplitAfterPayment, http.StatusConflict, CodeSplitAfterPayment},
	{payment.ErrOverAllocated, http.StatusUnprocessableEntity, CodeSplitOverAllocated},
	{payment.ErrUnassigned, http.StatusUnprocessableEntity, CodeSplitUnassigned},
	{payment.ErrMismatch, http.StatusConflict, CodeSplitMismatch},
	{payment.ErrInvalidSplit, http.StatusUnprocessableEntity, CodeSplitInvalid},

	// Two parties, one bill (ADR-644). An order that joined another's bill
	// is closed too, so its row is before ErrOrderClosed's.
	{order.ErrOrderJoined, http.StatusConflict, CodeOrderJoined},
	{order.ErrJoinPaid, http.StatusConflict, CodeJoinPaid},
	{order.ErrJoinDiscount, http.StatusConflict, CodeJoinDiscount},
	{order.ErrJoinBuyer, http.StatusConflict, CodeJoinBuyer},
	{order.ErrJoinTaxes, http.StatusConflict, CodeJoinTaxes},
	{svcorder.ErrJoinPaying, http.StatusConflict, CodeJoinPaying},
	{svcorder.ErrJoinSaidPaid, http.StatusConflict, CodeJoinSaidPaid},
	// A dish or a ticket carried from an order the bill never took in: no
	// request can ask for it, the server builds a join's events itself.
	{order.ErrNotTakenIn, http.StatusUnprocessableEntity, CodeInvalidPayload},

	// What the order itself refuses.
	{order.ErrTicketNotFound, http.StatusNotFound, CodeTicketNotFound},
	{svcorder.ErrNotExpo, http.StatusNotFound, CodeNotFound},
	{order.ErrTableMismatch, http.StatusConflict, CodeTableMoved},
	{order.ErrTableAlreadyAt, http.StatusConflict, CodeTableAlreadyAt},
	{order.ErrTableNotJoined, http.StatusConflict, CodeTableNotJoined},
	{order.ErrNoTable, http.StatusConflict, CodeNoTable},
	{order.ErrServiceNoTable, http.StatusConflict, CodeServiceNoTable},
	{order.ErrCoversMismatch, http.StatusConflict, CodeCoversMismatch},
	{order.ErrLineNotFound, http.StatusConflict, CodeLineNotFound},
	{order.ErrLineNotActive, http.StatusConflict, CodeLineNotActive},
	{order.ErrPaymentNotFound, http.StatusConflict, CodePaymentNotFound},
	{order.ErrInvoiceNotFound, http.StatusNotFound, CodeInvoiceNotFound},
	{order.ErrOrderInvoiced, http.StatusConflict, CodeOrderInvoiced},
	{order.ErrNotInvoiced, http.StatusConflict, CodeNotInvoiced},
	{order.ErrOverCredit, http.StatusConflict, CodeOverCredit},
	{order.ErrCreditOverPaid, http.StatusConflict, CodeCreditOverPaid},
	{order.ErrPaymentNotCaptured, http.StatusConflict, CodePaymentNotCaptured},
	{order.ErrOrderClosed, http.StatusConflict, CodeOrderClosed},
	{order.ErrOrderNotClosed, http.StatusConflict, CodeOrderNotClosed},
	{order.ErrAlreadyOpened, http.StatusConflict, CodeOrderClosed},
	{order.ErrQtyMismatch, http.StatusConflict, CodeQtyMismatch},
	{order.ErrModifiersMismatch, http.StatusConflict, CodeModifiersMismatch},
	{order.ErrLineBelowZero, http.StatusUnprocessableEntity, CodeLineBelowZero},
	{order.ErrLineInKitchen, http.StatusConflict, CodeLineInKitchen},
	{order.ErrOrderHeld, http.StatusConflict, CodeOrderHeld},
	// A buyer that cannot go on a bill (ADR-633). The part at fault before
	// ErrInvalidBuyer, which a wrong name or address is too.
	{tax.ErrBuyerIsSeller, http.StatusUnprocessableEntity, CodeBuyerIsSeller},
	{tax.ErrNoBuyerRegistration, http.StatusUnprocessableEntity, CodeBuyerRegistrationNotTaken},
	{tax.ErrBuyerRegistration, http.StatusUnprocessableEntity, CodeBuyerRegistrationInvalid},
	{order.ErrBuyerName, http.StatusUnprocessableEntity, CodeBuyerNameInvalid},
	{order.ErrBuyerAddress, http.StatusUnprocessableEntity, CodeBuyerAddressInvalid},
	{order.ErrInvalidBuyer, http.StatusUnprocessableEntity, CodeInvalidBuyer},
	{order.ErrNoBuyer, http.StatusConflict, CodeNoBuyer},
	{order.ErrOrderNotHeld, http.StatusConflict, CodeOrderNotHeld},
	{order.ErrBalanceDue, http.StatusConflict, CodeBalanceDue},
	{order.ErrOverTender, http.StatusConflict, CodeOverTender},
	{order.ErrOverRefund, http.StatusConflict, CodeOverRefund},
	{order.ErrDiscountExceedsValue, http.StatusConflict, CodeDiscountTooLarge},
	{order.ErrAlreadyInvoiced, http.StatusConflict, CodeAlreadyInvoiced},
	{order.ErrNothingToBill, http.StatusConflict, CodeNothingToBill},
	{order.ErrReceiptPrinted, http.StatusConflict, CodeReceiptPrinted},
	{order.ErrReceiptNotPrinted, http.StatusConflict, CodeReceiptNotPrinted},
	{printq.ErrStillNoPrinter, http.StatusConflict, CodeNoPrinter},
	{order.ErrCourseAlreadyFired, http.StatusConflict, CodeCourseAlreadyFired},
	{order.ErrTaxConfig, http.StatusConflict, CodeVenueNotConfigured},
	// A venue whose tax settings the engine refuses (a GST state that is none,
	// RS-9, ADR-722) can price no sale: the till is told it is not set up to
	// sell, as for every other setting it is missing, not "internal error".
	{tax.ErrInvalidContext, http.StatusConflict, CodeVenueNotConfigured},
	{fsm.ErrInvalidTransition, http.StatusConflict, CodeInvalidTransition},

	// The general ones, last. A currency mismatch usually reaches here as
	// the projection's own invalid_payload, with the two currencies named
	// in the message; this entry catches the arithmetic that does not go
	// through an event.
	{money.ErrCurrencyMismatch, http.StatusUnprocessableEntity, CodeCurrencyMismatch},
	{money.ErrOverflow, http.StatusUnprocessableEntity, CodeInvalidPayload},
	{order.ErrInvalidPayload, http.StatusUnprocessableEntity, CodeInvalidPayload},
}

// otherOrderErrors are the refusals a join answers about the order that was
// to join (svcorder.ErrOtherOrder), each in a code of its own: the same
// refusal unmarked is the bill's, in orderErrors. They are tried first for a
// marked refusal; one not here (something paid on it, a discount) has a code
// in orderErrors that is only ever said of that order.
var otherOrderErrors = []struct {
	err    error
	status int
	code   ErrorCode
}{
	{svcorder.ErrOrderNotFound, http.StatusNotFound, CodeJoinOrderNotFound},
	// Before closed, which a joined order is too.
	{order.ErrOrderJoined, http.StatusConflict, CodeJoinOrderJoined},
	{order.ErrOrderClosed, http.StatusConflict, CodeJoinOrderClosed},
	{order.ErrOrderHeld, http.StatusConflict, CodeJoinOrderHeld},
	{order.ErrOrderInvoiced, http.StatusConflict, CodeJoinOrderInvoiced},
	{order.ErrNoTable, http.StatusConflict, CodeJoinOrderNoTable},
}

// orderErrorWords are the refusals answered in words of their own rather
// than the error's, and the field they are about: ones the till shows as
// they are.
var orderErrorWords = map[ErrorCode]struct{ message, field string }{
	CodeTipNeedsApproval: {"A tip this large needs a manager's approval.", "tip"},
	// The till's own words (EC-4, ADR-571), not the database's: the same
	// sentences as its order-messages.ts, for a sale, a payment or a refund.
	CodeDrawerCounted: {"The drawer has been counted. A manager is closing the day: nothing more goes through the till on this shift.", ""},
	CodeNoOpenShift:   {"The shift isn't open. Someone who can open it needs to count the drawer first.", ""},
	// The receipt asked for on the paid panel printed already (Phase 19 Task 9b).
	CodeReceiptPrinted:    {"This receipt has printed. Print a copy instead.", ""},
	CodeReceiptNotPrinted: {"This receipt has not printed yet. Print it, not a copy.", ""},
	// A buyer that cannot go on a bill (ADR-633), each under its own box.
	CodeBuyerNameInvalid: {
		fmt.Sprintf("Give the buyer's name: up to %d characters, on one line.", order.MaxBuyerNameChars), "name"},
	CodeBuyerAddressInvalid: {
		fmt.Sprintf("The address is up to %d lines of %d characters.", order.MaxAddressLines, order.MaxAddressLineChars), "address"},
	CodeBuyerRegistrationInvalid:  {"That number does not look right. Check it with the buyer and key it again.", "registration"},
	CodeBuyerRegistrationNotTaken: {"A buyer has no tax number at this venue. Give a name, and an address if they want one.", "registration"},
	CodeBuyerIsSeller:             {"That is this venue's own number, not the buyer's.", "registration"},
}

// writeOrderError answers a refusal from the order path.
//
// The message is what the domain said was wrong with the bill, as a
// sentence the till can show ("Tender exceeds the balance due: tendered
// 44000, balance due 22000."), none of it a secret; the chain of where it
// happened goes to the log (EC-12, Task 51).
func (s *Server) writeOrderError(w http.ResponseWriter, r *http.Request, err error) {
	status, code, ok := orderErrorCode(err)
	if !ok {
		s.internalError(w, r, "an order command failed", err)
		return
	}
	s.refused(r, code, err)
	body := Error{Code: code, Message: errorWords(err), Field: fieldOf(err)}
	if said, ok := orderErrorWords[code]; ok {
		body.Message, body.Field = said.message, said.field
	}
	// An order that has joined another's bill says which (ADR-644, 13).
	var joined *order.JoinedError
	if errors.As(err, &joined) {
		ref := orderRef(joined.Into)
		body.JoinedInto = &ref
	}
	writeJSON(w, s.log, status, errorBody{Error: body})
}

// orderErrorCode finds a refusal's status and code: for one about the order
// that was to join another's bill, among otherOrderErrors first, then, as
// for every other, the first of orderErrors it is.
func orderErrorCode(err error) (int, ErrorCode, bool) {
	if errors.Is(err, svcorder.ErrOtherOrder) {
		for _, m := range otherOrderErrors {
			if errors.Is(err, m.err) {
				return m.status, m.code, true
			}
		}
	}
	for _, m := range orderErrors {
		if errors.Is(err, m.err) {
			return m.status, m.code, true
		}
	}
	return 0, "", false
}

// orderRef names an order as the domain's JoinRef does, in the API's words.
func orderRef(r order.JoinRef) OrderRef {
	return OrderRef{ID: r.Order, Number: r.Number}
}

// fieldOf names the event a projection refused, so a client can say which
// step of a multi-event command failed. It is empty for everything else.
func fieldOf(err error) string {
	var pe *order.ProjectionError
	if errors.As(err, &pe) {
		return string(pe.Type)
	}
	return ""
}

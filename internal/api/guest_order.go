package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"unicode"

	"github.com/mez-pos/mez/internal/domain/menu"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/payment"
	"github.com/mez-pos/mez/internal/domain/shift"
	"github.com/mez-pos/mez/internal/domain/tax"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// A guest places an order (phase 11, Task 4a, ADR-210):
//
//	POST /order/api/t/{code}/orders
//
// The phone sends what is in its cart as ids and counts, and a key so that
// sending twice is ordering once. Every name and price in the answer is the
// server's, from the menu as it stands.

// What a guest's order is refused with. The messages are for the guest.
const (
	CodeDishUnavailable  ErrorCode = "dish_unavailable"
	CodeChoicesInvalid   ErrorCode = "choices_invalid"
	CodeTableNotOrdering ErrorCode = "table_not_ordering"
	CodeRequestsWaiting  ErrorCode = "requests_waiting"
	// CodeNoteInvalid is a note the kitchen cannot take as written (ADR-600):
	// too long, or with a character its printer cannot print.
	CodeNoteInvalid ErrorCode = "note_invalid"
)

// GuestOrders is what the API needs to take a guest's order.
type GuestOrders interface {
	PlaceRound(ctx context.Context, meta svcorder.Meta, cmd svcorder.PlaceRound) (svcorder.Round, error)
	PlacePickup(ctx context.Context, meta svcorder.Meta, cmd svcorder.PlacePickup) (svcorder.Round, error)
	TrackRound(ctx context.Context, venueID, tableID int64, publicID string) (svcorder.Round, error)
	// QuoteRound prices a cart as placing it would, placing nothing
	// (ADR-599); tableID 0 for an order to collect. The table's bill is
	// read only with the phone's session bound to it, or where guests pay
	// first.
	QuoteRound(ctx context.Context, venueID, tableID int64, picks []menu.Pick, session string) (order.Rise, error)
	TaxAdded(ctx context.Context, venueID int64) (bool, error)
	Receipt(ctx context.Context, venueID, tableID int64, bill string) (svcorder.Receipt, error)
	// ReceiptByLink is the receipt an invoice's e-bill link opens, with no
	// table code (Phase 19 Task 15d1).
	ReceiptByLink(ctx context.Context, link string) (svcorder.Receipt, error)
	TableTicket(ctx context.Context, venueID, tableID int64) (svcorder.Result, bool, error)
	// SittingTicket is the bill a phone's sitting reads: its session's
	// bill, sitting non-zero, or the table's (ADR-727, 3).
	SittingTicket(ctx context.Context, venueID, tableID, sitting int64) (svcorder.Result, bool, error)
	UPIAccount(ctx context.Context, venueID int64) (payment.UPIAccount, error)
	TellPaid(ctx context.Context, venueID, tableID, sitting int64) (svcorder.PaidNotice, error)
	// PaidTold is whether the bill reads "staff have been told": an open
	// notice said of the bill as it is now, which comes to total and owes
	// due (ADR-511).
	PaidTold(ctx context.Context, orderID int64, total, due money.Amount) (bool, error)
	OpenGuestSession(ctx context.Context, venueID, tableID int64) (string, bool, error)
	// TableOrdering is whether a phone at the table can order now, and if
	// not, why (GST-16, ADR-513); bound, whether its session is the sitting's.
	TableOrdering(ctx context.Context, venueID, tableID, sitting int64) (svcorder.NotOrdering, error)
	GuestSession(ctx context.Context, venueID, tableID int64, token string) (svcorder.GuestSession, error)
}

// WithGuestOrders lets a guest place an order. It needs WithGuests.
func WithGuestOrders(o GuestOrders) Option {
	return func(s *Server) { s.guestOrders = o }
}

// guestOrderLineRequest is one line of the cart: a dish, the choices made on
// it, and how many. No name and no price: those are the menu's. Note is the
// guest's for the kitchen on this dish, or empty (ADR-600).
type guestOrderLineRequest struct {
	ItemID      int64   `json:"item_id"`
	ModifierIDs []int64 `json:"modifier_ids"`
	Qty         int64   `json:"qty"`
	Note        string  `json:"note,omitempty"`
}

// guestOrderRequest is the body of POST /order/api/t/{code}/orders, and of
// an order to collect and a cart priced. Note is the guest's on the order,
// or empty; a cart priced is priced without its notes.
type guestOrderRequest struct {
	Lines []guestOrderLineRequest `json:"lines"`
	Note  string                  `json:"note,omitempty"`
}

// picks is the cart as the menu rings it up: ids and counts.
func (req guestOrderRequest) picks() []menu.Pick {
	out := make([]menu.Pick, len(req.Lines))
	for i, l := range req.Lines {
		out[i] = menu.Pick{ItemID: l.ItemID, ModifierIDs: l.ModifierIDs, Qty: l.Qty}
	}
	return out
}

// lineNotes is the note on each line, in their order, or nil where no line
// has one, so a cart with none is the order it was before notes.
func (req guestOrderRequest) lineNotes() []string {
	out := make([]string, len(req.Lines))
	some := false
	for i, l := range req.Lines {
		out[i], some = l.Note, some || l.Note != ""
	}
	if !some {
		return nil
	}
	return out
}

// guestRoundLineResponse is one line as the server priced it.
type guestRoundLineResponse struct {
	ItemID  int64    `json:"item_id"`
	Name    string   `json:"name"`
	Qty     int64    `json:"qty"`
	Choices []string `json:"choices"`
	// Total is the dish and its choices, times how many, before tax.
	Total money.Amount `json:"total"`
	// Note is what the guest wrote on the dish for the kitchen (ADR-600).
	Note string `json:"note,omitempty"`
}

// guestRoundResponse is a guest's order as it stands: waiting for staff to
// accept it, or sent to the kitchen.
type guestRoundResponse struct {
	ID     string                   `json:"id"`
	Status svcorder.RoundStatus     `json:"status"`
	Lines  []guestRoundLineResponse `json:"lines"`
	// Note is what the guest wrote on the order for the kitchen (ADR-600).
	Note string `json:"note,omitempty"`
	// Subtotal is before any taxes and charges, which are on the bill.
	Subtotal money.Amount `json:"subtotal"`
	// Due is what an unpaid round asks the guest to pay before it is sent:
	// what it adds to the table's bill, taxes and all (ADR-225). Absent
	// unless the status is unpaid.
	Due *money.Amount `json:"due,omitempty"`
	// Progress is how far the kitchen has come with a sent order, read off
	// its own tickets (ADR-236). Only the order's own route answers it:
	// absent from the answer to placing one, and for an order that is not
	// sent.
	Progress order.Progress `json:"progress,omitempty"`
	// Bill is the id of the bill a sent order is on, which its receipt is
	// asked for by once it is settled (ADR-240). Only the order's own
	// route answers it.
	Bill string `json:"bill,omitempty"`
	// BillPaid is true once that bill has nothing left to pay (GST-18,
	// ADR-511), so the phone stops telling a table that has paid that it
	// pays on leaving. Only the order's own route answers it.
	BillPaid bool `json:"bill_paid,omitempty"`
	// PickupCode is what an order to collect is called out by, once it is
	// paid for and sent (ADR-249). Only that order's own route answers it:
	// a round at a table has none.
	PickupCode string `json:"pickup_code,omitempty"`
	// Session is the session for the sitting made for this phone when staff
	// let its order onto the table's ticket and it had none (ADR-262). Only
	// the order's own route answers it, and only until the phone sends it.
	Session string `json:"session,omitempty"`
}

func (s *Server) guestPlaceOrder(w http.ResponseWriter, r *http.Request) {
	table, ok := s.guestTableFor(w, r)
	if !ok {
		return
	}
	// Counted before the body is read, and whether or not the order is
	// taken: it is the asking that reaches the kitchen's printer.
	if !s.guestAllow(w, table, "o", guestOrderLimit, "This table has placed a lot of orders. Wait a few minutes, or ask a member of staff.") {
		return
	}
	var req guestOrderRequest
	if !s.decode(w, r, &req) {
		return
	}
	// The session is checked by the service, against the table as it finds
	// it: with none, at a table with a ticket open, the order asks staff to
	// let this phone join (ADR-262).
	cmd := svcorder.PlaceRound{
		TableID: table.TableID, Picks: req.picks(), LineNotes: req.lineNotes(), Note: req.Note,
		Session: r.Header.Get(HeaderGuestSession),
	}
	// A guest is nobody: no actor and no device. The venue is the code's.
	meta := svcorder.Meta{VenueID: table.VenueID, IdempotencyKey: r.Header.Get(HeaderIdempotencyKey)}
	round, err := s.guestOrders.PlaceRound(r.Context(), meta, cmd)
	if err != nil {
		s.writeGuestOrderError(w, r, err)
		return
	}
	resp, err := toGuestRoundResponse(round, false)
	if err != nil {
		s.internalError(w, r, "encoding a guest's order failed", err, "round", round.PublicID)
		return
	}
	status := http.StatusCreated
	if round.Replayed {
		status = http.StatusOK
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, s.log, status, resp)
}

// toGuestRoundResponse renders a round. away is one that leaves the venue,
// an order to collect: each line's total is at its price to take away, its
// packing in it, as its subtotal was added up (ADR-631).
func toGuestRoundResponse(round svcorder.Round, away bool) (guestRoundResponse, error) {
	value := menu.LineValue
	if away {
		value = menu.LineValueAway
	}
	out := guestRoundResponse{
		ID: round.PublicID, Status: round.Status, Note: round.Notes.Order, Subtotal: round.Subtotal, Progress: round.Progress, Bill: round.Bill, BillPaid: round.BillPaid,
		PickupCode: round.PickupCode, Session: round.Session,
		Lines: make([]guestRoundLineResponse, len(round.Lines)),
	}
	if round.Status == svcorder.RoundUnpaid {
		due := round.Due
		out.Due = &due
	}
	for i, l := range round.Lines {
		total, err := value(l)
		if err != nil {
			return guestRoundResponse{}, err
		}
		choices := make([]string, len(l.Modifiers))
		for j, m := range l.Modifiers {
			choices[j] = m.Name
		}
		out.Lines[i] = guestRoundLineResponse{ItemID: l.ItemID, Name: l.Name, Qty: l.Qty, Choices: choices, Total: total}
		if i < len(round.Notes.Lines) {
			out.Lines[i].Note = round.Notes.Lines[i]
		}
	}
	return out, nil
}

// writeGuestOrderError answers a refused order in words a guest can act on.
// None of them is the domain's own wording: that names seqs and ids.
func (s *Server) writeGuestOrderError(w http.ResponseWriter, r *http.Request, err error) {
	refuse := func(status int, code ErrorCode, message string) {
		writeError(w, s.log, status, code, message)
	}
	var pick *menu.PickError
	dish := "A dish in your cart"
	if errors.As(err, &pick) && pick.Item != "" {
		dish = pick.Item
	}
	var note *svcorder.NoteError
	switch {
	case errors.As(err, &note):
		refuse(http.StatusBadRequest, CodeNoteInvalid, noteRefusal(note))
	case errors.Is(err, svcorder.ErrGuestSession):
		writeGuestSessionRequired(w, s)
	case errors.Is(err, menu.ErrNoSuchItem), errors.Is(err, menu.ErrSoldOut):
		refuse(http.StatusConflict, CodeDishUnavailable, dish+" is no longer available. Take it out of your cart to order the rest.")
	case errors.Is(err, menu.ErrChoiceSoldOut) && pick != nil:
		refuse(http.StatusConflict, CodeChoicesInvalid, pick.Choice+" has run out. Take "+dish+" out of your cart and add it again with another choice.")
	case errors.Is(err, menu.ErrChoices):
		refuse(http.StatusConflict, CodeChoicesInvalid, "The choices for "+dish+" have changed. Take it out of your cart and add it again.")
	case errors.Is(err, menu.ErrBelowZero):
		refuse(http.StatusConflict, CodeLineBelowZero, "The choices for "+dish+" take it below nothing. Take it out of your cart and choose again.")
	case errors.Is(err, menu.ErrPickQty):
		refuse(http.StatusBadRequest, CodeInvalidRequest, dish+": the quantity is out of range.")
	case errors.Is(err, shift.ErrNoOpenShift):
		refuse(http.StatusConflict, CodeNoOpenShift, "Ordering is closed right now. Ask a member of staff.")
	case errors.Is(err, svcorder.ErrTableBusy):
		refuse(http.StatusConflict, CodeTableNotOrdering, "This table's bill is being settled, so it cannot take another order. Ask a member of staff.")
	case errors.Is(err, svcorder.ErrTooManyWaiting):
		refuse(http.StatusConflict, CodeRequestsWaiting, "Your table already has orders waiting to be accepted. Ask a member of staff.")
	case errors.Is(err, svcorder.ErrNoSuchTable):
		// The code led to a table a moment ago and the table is gone.
		refuse(http.StatusNotFound, CodeTableCodeUnknown, "This code does not lead to a table. Scan the code on your table again, or ask a member of staff.")
	case errors.Is(err, svcorder.ErrIdempotencyKeyReused):
		refuse(http.StatusConflict, CodeIdempotencyKeyReused, "This order was already sent with something else in it. Go back to your cart and place it again.")
	case errors.Is(err, svcorder.ErrVenueConfig), errors.Is(err, tax.ErrInvalidContext):
		// The venue cannot price a sale (RS-9, ADR-722): staff's to put right,
		// and the till says how; the guest is told whom to ask.
		refuse(http.StatusConflict, CodeVenueNotConfigured, "This table cannot take orders right now. Ask a member of staff.")
	case errors.Is(err, svcorder.ErrInvalidCommand):
		refuse(http.StatusBadRequest, CodeInvalidRequest, err.Error())
	default:
		s.log.Error("a guest's order failed", "request_id", RequestID(r.Context()), "path", s.loggedPath(r), "error", err)
		refuse(http.StatusInternalServerError, CodeInternal, "internal error")
	}
}

// noteRefusal is a note refused, in words a guest can fix it by. The phone
// checks the same rules as it is typed, so this is rarely seen.
func noteRefusal(e *svcorder.NoteError) string {
	on := "your order"
	if e.Dish != "" {
		on = e.Dish
	}
	if e.Char == 0 {
		return fmt.Sprintf("Keep the note on %s to %d characters.", on, svcorder.MaxGuestNote)
	}
	// A character that shows is shown; one that does not (a second line, a
	// space of no width) would be an empty pair of quotes.
	what := "a character"
	if unicode.IsGraphic(e.Char) && !unicode.IsSpace(e.Char) {
		what = "“" + string(e.Char) + "”"
	}
	return fmt.Sprintf("The note on %s has %s, which the kitchen's printer cannot print. Use letters, numbers and punctuation.", on, what)
}

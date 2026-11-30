package api

import (
	"cmp"
	"slices"
	"time"

	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// orderResponse is an order as every screen reads it: the projection, not
// the events. A terminal redraws the bill from this and nothing else.
type orderResponse struct {
	ID string `json:"id"`
	// Number is the order's daily number, "#0142" on screen (ADR-431); 0 on
	// an order opened before numbers existed, which a screen names otherwise.
	Number   int64         `json:"number"`
	Status   order.Status  `json:"status"`
	Channel  order.Channel `json:"channel"`
	Currency string        `json:"currency"`
	// Service is how it is served: dine_in, takeaway or delivery (ADR-146).
	Service   order.ServiceType `json:"service"`
	TableID   int64             `json:"table_id,omitempty"`
	Joined    []int64           `json:"joined,omitempty"` // tables joined for one party (ADR-088)
	Covers    int64             `json:"covers"`
	OpenedBy  int64             `json:"opened_by,omitempty"`
	OpenedAt  time.Time         `json:"opened_at"`
	ClosedAt  *time.Time        `json:"closed_at,omitempty"`
	UpdatedAt time.Time         `json:"updated_at"`

	// LastSeq is the order's last event. A client sends it back on a
	// WebSocket reconnect to be told what it missed.
	LastSeq  int64 `json:"last_seq"`
	Reopens  int64 `json:"reopens,omitempty"`
	Invoiced bool  `json:"invoiced"`
	// BillsPrinted is how many bills were printed before payment (ADR-434):
	// paper a guest may be holding, which the floor says to take back
	// before the order joins another table's bill (ADR-644, 14).
	BillsPrinted int64 `json:"bills_printed,omitempty"`

	Lines     []lineResponse     `json:"lines"`
	Notes     []noteResponse     `json:"notes"`
	Tickets   []ticketResponse   `json:"tickets"`
	Tenders   []tenderResponse   `json:"tenders"`
	Refunds   []refundResponse   `json:"refunds"`
	Invoices  []invoiceResponse  `json:"invoices"`
	Credits   []creditResponse   `json:"credits"`
	Discounts []discountResponse `json:"discounts"`

	Totals totalsResponse `json:"totals"`
	Tax    *taxResponse   `json:"tax,omitempty"`

	// JoinedInto is the bill this order's dishes went to when it joined
	// another party's (ADR-644): absent for every other order. An order
	// that has it is closed and is no bill; Moved is what went, each line
	// as it stood here, and Lines only what was voided here before. A moved
	// line's amounts are what it was worth here, for the history: they are
	// in no total of this order, whose totals are zero, and are owed on the
	// bill it went to.
	JoinedInto *OrderRef      `json:"joined_into,omitempty"`
	Moved      []lineResponse `json:"moved,omitempty"`
	// TookIn is the orders this bill has taken in, in the order it took
	// them: each one's dishes are among its lines, marked carried_from.
	TookIn []OrderRef `json:"took_in,omitempty"`

	// Buyer is who the bill is to (ADR-633): absent while nobody is named.
	Buyer *order.Buyer `json:"buyer,omitempty"`
	// BuyerRegistrationLabel is what a buyer's tax registration is called
	// on this order, by the profile it opened under: "GSTIN", "VAT No.".
	// Absent where a buyer has none, so a screen asks for a name and an
	// address alone; and on an order from before it carried its taxes
	// (ADR-374), whose number the server still holds to the venue's.
	BuyerRegistrationLabel string `json:"buyer_registration_label,omitempty"`
}

// lineResponse is one line of the bill. The money fields are what the line
// is worth now: Due is what the guest pays for it, and is what splitting by
// item divides.
type lineResponse struct {
	ID        int64            `json:"id"`
	ItemID    int64            `json:"item_id"`
	Name      string           `json:"name"`
	Qty       int64            `json:"qty"`
	UnitPrice money.Amount     `json:"unit_price"`
	Modifiers []order.Modifier `json:"modifiers,omitempty"`
	// Packing is the packing in the line's price, for one: on a takeaway or
	// a delivery whose dish has one (ADR-627). Absent on dine-in.
	Packing money.Amount `json:"packing,omitzero"`
	Course  int64        `json:"course,omitempty"`
	Station string       `json:"station,omitempty"`

	Status       order.LineStatus `json:"status"`
	ReasonCode   string           `json:"reason_code,omitempty"`
	AuthorisedBy int64            `json:"authorised_by,omitempty"`
	CourseFired  bool             `json:"course_fired"`
	Sent         bool             `json:"sent"`
	// Done is the kitchen's word that this dish is made, ahead of its
	// ticket (ADR-449): the order screen and the waiter say it is Ready.
	Done bool `json:"done"`

	Gross    money.Amount `json:"gross"`
	Discount money.Amount `json:"discount"`
	Tax      money.Amount `json:"tax"`
	Due      money.Amount `json:"due"`
	// PriceIncludesTax: its price holds its tax on a bill that adds tax to
	// the others, goods at a printed MRP, as the engine marked it (ADR-686).
	// Absent when not, and on every line of a bill whose prices all hold it.
	PriceIncludesTax bool `json:"price_includes_tax,omitempty"`

	// What credit notes have taken off the line so far (ADR-083): whole
	// units, and value. The refund sheet steps up to Qty - CreditedQty.
	CreditedQty int64        `json:"credited_qty"`
	Credited    money.Amount `json:"credited"`

	// CarriedFrom is the order and the line there that this line came from
	// when the bill took that order in (ADR-644); absent for a line rung
	// up here.
	CarriedFrom *carriedFromResponse `json:"carried_from,omitempty"`
}

// carriedFromResponse is where a carried line came from: an order, by its
// public id, and its line's id on that order.
type carriedFromResponse struct {
	Order string `json:"order"`
	Line  int64  `json:"line"`
}

type noteResponse struct {
	Seq    int64       `json:"seq"`
	Scope  order.Scope `json:"scope"`
	LineID int64       `json:"line_id,omitempty"`
	Text   string      `json:"text"`
}

type ticketResponse struct {
	Seq     int64     `json:"seq"`
	Station string    `json:"station"`
	LineIDs []int64   `json:"line_ids"`
	At      time.Time `json:"at"`
	// Status is where it is at its station, ready once bumped (ADR-090),
	// collected once served from the pass (ADR-452).
	Status   kitchen.TicketStatus `json:"status"`
	ReadyAt  *time.Time           `json:"ready_at,omitempty"`
	ServedAt *time.Time           `json:"served_at,omitempty"`
	// OffPass is true of a ticket the boards have let go unserved: on the
	// pass since before their recall window began, by this server's clock
	// at this answer (order.Ticket.GoneFromPass). Every screen takes it as
	// served, as the boards show it, so the till and the waiter say one
	// word of one dish (Phase 20 Task 53). Absent otherwise.
	OffPass bool `json:"off_pass,omitempty"`
}

type tenderResponse struct {
	ID         int64               `json:"id"`
	Method     order.PaymentMethod `json:"method"`
	Amount     money.Amount        `json:"amount"`
	Tip        money.Amount        `json:"tip"`
	Reference  string              `json:"reference,omitempty"`
	Status     order.PaymentStatus `json:"status"`
	Refunded   money.Amount        `json:"refunded"`
	VoidReason string              `json:"void_reason,omitempty"`
	// Received is the cash handed over and Change what it left after the
	// payment and its tip (ADR-624): the receipt's figures. Neither is sent
	// for a payment that does not say, and Change is not sent when none
	// was given.
	Received money.Amount `json:"received,omitzero"`
	Change   money.Amount `json:"change,omitzero"`
}

type refundResponse struct {
	Seq              int64        `json:"seq"`
	Amount           money.Amount `json:"amount"`
	AgainstPaymentID int64        `json:"against_payment_id"`
	Reason           string       `json:"reason"`
}

type invoiceResponse struct {
	Seq       int64  `json:"seq"`
	InvoiceNo string `json:"invoice_no"`
	Series    string `json:"series"`
	Reprints  int    `json:"reprints"`
	// ReceiptPrinted is whether its original receipt has printed: with the
	// payment, or once asked for at a venue that prints one only when asked
	// (Phase 19 Task 9b). False, the paid panel offers Print receipt.
	ReceiptPrinted bool `json:"receipt_printed"`
	// Buyer is who the invoice was issued to (ADR-633); absent for one to
	// nobody named.
	Buyer *order.Buyer `json:"buyer,omitempty"`
	// IssuedAt is when it was issued: the date a credit note against it
	// gives (Phase 20 Task 64). Absent only with no time to read.
	IssuedAt time.Time `json:"issued_at,omitzero"`
}

type discountResponse struct {
	Seq    int64              `json:"seq"`
	Scope  order.Scope        `json:"scope"`
	LineID int64              `json:"line_id,omitempty"`
	Kind   order.DiscountKind `json:"kind"`
	Reason string             `json:"reason"`
	Value  money.Amount       `json:"value"`
}

// totalsResponse is the money of the order. BalanceDue is what the charge
// button shows.
type totalsResponse struct {
	Gross          money.Amount `json:"gross"`
	LineDiscounts  money.Amount `json:"line_discounts"`
	OrderDiscounts money.Amount `json:"order_discounts"`
	Subtotal       money.Amount `json:"subtotal"`
	Taxable        money.Amount `json:"taxable"`
	Tax            money.Amount `json:"tax"`
	Total          money.Amount `json:"total"`
	Paid           money.Amount `json:"paid"`
	Refunded       money.Amount `json:"refunded"`
	NetPaid        money.Amount `json:"net_paid"`
	Credited       money.Amount `json:"credited"`
	BalanceDue     money.Amount `json:"balance_due"`
	// CashDue is what cash pays now: the balance rounded to the venue's
	// step (ADR-377); Rounding what rounding added or took off once cash
	// settled the bill. In the order Totals has them: the one is converted
	// to the other.
	CashDue  money.Amount `json:"cash_due"`
	Rounding money.Amount `json:"rounding"`
	Tips     money.Amount `json:"tips"`
	Voided   money.Amount `json:"voided"`
	Comped   money.Amount `json:"comped"`
	// Packing is how much of Gross is packing on a takeaway or delivery
	// (ADR-627): a memo, inside the prices already. Absent when none.
	Packing money.Amount `json:"packing,omitzero"`
}

// taxResponse is the rate-wise summary a receipt prints. It is absent for an
// untaxed venue rather than present and zero.
type taxResponse struct {
	Profile    string               `json:"profile"`
	Pricing    tax.Pricing          `json:"pricing"`
	Components []tax.ComponentTotal `json:"components"`
	Taxable    money.Amount         `json:"taxable"`
	Tax        money.Amount         `json:"tax"`
	Total      money.Amount         `json:"total"`
}

// commandResponse is what a mutating endpoint answers: the order as it now
// stands, and the events the command appended. Replayed says the command
// carried an idempotency key that had already been applied, so this is the
// earlier answer and nothing was written this time.
type commandResponse struct {
	Order    orderResponse `json:"order"`
	Events   []order.Event `json:"events"`
	Replayed bool          `json:"replayed,omitempty"`
}

// toCommandResponse renders a service result as it stands at now.
func toCommandResponse(res svcorder.Result, now time.Time) commandResponse {
	events := res.Events
	if events == nil {
		events = []order.Event{}
	}
	return commandResponse{Order: toOrderResponse(res, now), Events: events, Replayed: res.Replayed}
}

// toLineResponse renders a line as it stands, but for what credit notes have
// taken off it, which the order knows and the line does not.
func toLineResponse(l order.Line) lineResponse {
	out := lineResponse{
		ID: l.ID, ItemID: l.ItemID, Name: l.Name, Qty: l.Qty, UnitPrice: l.UnitPrice,
		Modifiers: l.Modifiers, Packing: l.PackingEach(), Course: l.Course, Station: l.Station,
		Status: l.Status, ReasonCode: l.ReasonCode, AuthorisedBy: l.AuthorisedBy,
		CourseFired: l.CourseFired, Sent: l.Sent, Done: l.Done,
		Gross: l.Gross, Discount: l.Discount, Tax: l.Tax, Due: l.Due,
	}
	if l.CarriedFrom != (order.CarriedFrom{}) {
		out.CarriedFrom = &carriedFromResponse{Order: l.CarriedFrom.Order, Line: l.CarriedFrom.Line}
	}
	return out
}

// toOrderResponse renders the projection as it stands at now: the one thing
// in it that moves with the clock alone is what the boards have let go.
func toOrderResponse(res svcorder.Result, now time.Time) orderResponse {
	s := res.State
	out := orderResponse{
		ID: res.PublicID, Number: s.Number, Status: s.Status, Channel: s.Channel, Currency: s.Currency, Service: s.Service,
		TableID: s.TableID, Joined: s.Joined, Covers: s.Covers, OpenedBy: s.OpenedBy, OpenedAt: s.OpenedAt.UTC(),
		UpdatedAt: s.UpdatedAt.UTC(), LastSeq: s.LastSeq, Reopens: s.Reopens, Invoiced: s.Invoiced, BillsPrinted: s.BillsPrinted,
		Totals: totalsResponse(s.Totals), Buyer: s.Buyer.Clone(),
	}
	if s.Taxes != nil {
		out.BuyerRegistrationLabel = tax.BuyerRegistrationLabel(s.Taxes.Profile)
	}
	if !s.ClosedAt.IsZero() {
		closed := s.ClosedAt.UTC()
		out.ClosedAt = &closed
	}

	// The lines whose prices held their tax on a bill that added it to the
	// others, as the engine marked them (ADR-683): so the screens say so,
	// and add the bill up from its taxable value as the paper does.
	inside := map[int64]bool{}
	for _, lt := range s.TaxDetail.Lines {
		if lt.IncludesTax {
			inside[lt.LineID] = true
		}
	}
	out.Lines = make([]lineResponse, len(s.Lines))
	for i, l := range s.Lines {
		out.Lines[i] = toLineResponse(l)
		out.Lines[i].PriceIncludesTax = inside[l.ID]
		c := s.CreditedFor(l.ID)
		out.Lines[i].CreditedQty, out.Lines[i].Credited = c.Qty, c.Amount
	}
	if s.JoinedInto != nil {
		ref := orderRef(*s.JoinedInto)
		out.JoinedInto = &ref
		for _, l := range s.Moved {
			m := toLineResponse(l)
			// Nothing is credited on a line that left: said in the order's
			// currency, as every amount is, never as an amount with none.
			m.Credited = money.Amount{Currency: s.Currency}
			out.Moved = append(out.Moved, m)
		}
	}
	for _, in := range s.TookIn {
		out.TookIn = append(out.TookIn, orderRef(in))
	}
	out.Notes = make([]noteResponse, len(s.Notes))
	for i, n := range s.Notes {
		out.Notes[i] = noteResponse{Seq: n.Seq, Scope: n.Scope, LineID: n.LineID, Text: n.Text}
	}
	out.Tickets = make([]ticketResponse, len(s.Tickets))
	passSince := now.Add(-svcorder.RecallWindow)
	for i, t := range s.Tickets {
		out.Tickets[i] = ticketResponse{Seq: t.Seq, Station: t.Station, LineIDs: t.LineIDs, At: t.At.UTC(), Status: t.Status, OffPass: t.GoneFromPass(passSince)}
		if !t.ReadyAt.IsZero() {
			ready := t.ReadyAt.UTC()
			out.Tickets[i].ReadyAt = &ready
		}
		if !t.ServedAt.IsZero() {
			served := t.ServedAt.UTC()
			out.Tickets[i].ServedAt = &served
		}
	}
	out.Tenders = toTenderResponses(s.Tenders)
	out.Credits = toCreditResponses(s.Credits, s.Invoices)
	out.Refunds = make([]refundResponse, len(s.Refunds))
	for i, r := range s.Refunds {
		out.Refunds[i] = refundResponse{Seq: r.Seq, Amount: r.Amount, AgainstPaymentID: r.AgainstPaymentID, Reason: r.Reason}
	}
	out.Invoices = make([]invoiceResponse, len(s.Invoices))
	for i, in := range s.Invoices {
		out.Invoices[i] = invoiceResponse{
			Seq: in.Seq, InvoiceNo: in.InvoiceNo, Series: in.Series, Reprints: in.Reprints, ReceiptPrinted: in.ReceiptPrinted,
			Buyer: in.Buyer.Clone(), IssuedAt: in.IssuedAt.UTC(),
		}
	}
	// A discount removed (ADR-373) is history, which the timeline shows;
	// the order as it stands has no such discount.
	out.Discounts = make([]discountResponse, 0, len(s.Discounts))
	for _, d := range s.Discounts {
		if d.Removed {
			continue
		}
		out.Discounts = append(out.Discounts, discountResponse{
			Seq: d.Seq, Scope: d.Scope, LineID: d.LineID, Kind: d.Kind,
			Reason: d.Reason, Value: d.Value,
		})
	}
	out.Tax = toTaxResponse(s.TaxDetail)
	return out
}

func toTenderResponses(tenders []order.Tender) []tenderResponse {
	out := make([]tenderResponse, len(tenders))
	for i, t := range tenders {
		out[i] = tenderResponse{
			ID: t.ID, Method: t.Method, Amount: t.Amount, Tip: t.Tip, Reference: t.Reference,
			Status: t.Status, Refunded: t.Refunded, VoidReason: t.VoidReason,
			Received: t.Received, Change: t.Change(),
		}
	}
	return out
}

// toTaxResponse is nil for an untaxed venue.
func toTaxResponse(t tax.TaxResult) *taxResponse {
	if t.Profile == "" {
		return nil
	}
	return &taxResponse{
		Profile: t.Profile, Pricing: t.Pricing, Components: t.Components,
		Taxable: t.Taxable, Tax: t.Tax, Total: t.Total,
	}
}

// ticketSummary is one open ticket, for the till's ticket list: enough to
// tell tickets apart and see which is late, not the bill itself.
type ticketSummary struct {
	ID string `json:"id"`
	// Number is the order's daily number, "#0142" on screen (ADR-431); 0 on
	// an order opened before numbers existed, which a screen names otherwise.
	Number     int64             `json:"number"`
	Status     order.Status      `json:"status"`
	Channel    order.Channel     `json:"channel"`
	Service    order.ServiceType `json:"service"`
	TableID    int64             `json:"table_id,omitempty"`
	Joined     []int64           `json:"joined,omitempty"`
	Covers     int64             `json:"covers"`
	OpenedBy   int64             `json:"opened_by,omitempty"`
	OpenedAt   time.Time         `json:"opened_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
	Lines      int64             `json:"lines"` // active lines
	Total      money.Amount      `json:"total"`
	BalanceDue money.Amount      `json:"balance_due"`
}

// openTicketsResponse is every ticket not yet closed, oldest first.
type openTicketsResponse struct {
	// LateAfterMinutes is how long a ticket may run before the till shows
	// its time in vermilion: the venue's terminal.ticket_late_minutes.
	LateAfterMinutes int64           `json:"late_after_minutes"`
	Orders           []ticketSummary `json:"orders"`
}

func toOpenTicketsResponse(open svcorder.OpenTickets) openTicketsResponse {
	out := openTicketsResponse{
		LateAfterMinutes: int64(open.LateAfter / time.Minute),
		Orders:           make([]ticketSummary, len(open.Orders)),
	}
	for i, r := range open.Orders {
		st := r.State
		var active int64
		for _, l := range st.Lines {
			if l.Status == order.LineStatusActive {
				active++
			}
		}
		out.Orders[i] = ticketSummary{
			ID: r.PublicID, Number: st.Number, Status: st.Status, Channel: st.Channel, Service: st.Service, TableID: st.TableID, Joined: st.Joined, Covers: st.Covers,
			OpenedBy: st.OpenedBy, OpenedAt: st.OpenedAt.UTC(), UpdatedAt: st.UpdatedAt.UTC(), Lines: active,
			Total: st.Totals.Total, BalanceDue: st.Totals.BalanceDue,
		}
	}
	return out
}

// nameResponse names a staff member or a device by the internal id events
// carry: actor_id, device_id, authorised_by and the like.
type nameResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// historyResponse is an order's events, oldest first, and every name they
// can mention. time_zone is the venue's, to show the times in.
type historyResponse struct {
	Events   []order.Event  `json:"events"`
	Staff    []nameResponse `json:"staff"`
	Devices  []nameResponse `json:"devices"`
	TimeZone string         `json:"time_zone"`
}

func toHistoryResponse(h svcorder.History) historyResponse {
	names := func(m map[int64]string) []nameResponse {
		out := make([]nameResponse, 0, len(m))
		for id, name := range m {
			out = append(out, nameResponse{ID: id, Name: name})
		}
		slices.SortFunc(out, func(a, b nameResponse) int { return cmp.Compare(a.ID, b.ID) })
		return out
	}
	events := h.Events
	if events == nil {
		events = []order.Event{}
	}
	return historyResponse{Events: events, Staff: names(h.Staff), Devices: names(h.Devices), TimeZone: h.TimeZone}
}

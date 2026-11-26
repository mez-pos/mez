package order

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/mez-pos/mez/internal/db/gen"
	"time"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/device/printq"
	"github.com/mez-pos/mez/internal/domain/id"
	"github.com/mez-pos/mez/internal/domain/invoice"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/printjob"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// ErrNothingToSend means a ticket was asked for with no lines given and none
// waiting for that station.
var ErrNothingToSend = errors.New("nothing to send to that station")

// ErrLinesWaiting refuses closing a table's ticket while a dish on it waits
// for a course nobody fired: paid for, and never made (TILL-52, ADR-533).
// The till asks, then closes with CloseSending.
var ErrLinesWaiting = errors.New("a dish on this order waits for its course and has not gone to the kitchen")

// orderPrefix is the public ID prefix of an order: ord_7K3M9QX2.
const orderPrefix = "ord"

// maxPublicIDDraws bounds the redraw on a public ID collision. Forty bits
// makes a second collision in a row a sign of a broken generator, not luck.
const maxPublicIDDraws = 5

// errReplay unwinds an open whose idempotency key was already applied.
var errReplay = errors.New("idempotency key already applied")

// The commands whose body is exactly their event's payload. The domain's
// projection checks every field, so the service passes them through.
type (
	AddLine       order.LineAdded
	ChangeQty     order.LineQtyChanged
	ModifyLine    order.LineModified
	VoidLine      order.LineVoided
	CompLine      order.LineComped
	ApplyDiscount order.DiscountApplied
	// RemoveDiscount takes a discount off again (ADR-373).
	RemoveDiscount order.DiscountRemoved
	AddNote        order.NoteAdded
	FireCourse     order.CourseFired
	VoidPayment    order.PaymentVoided
	Refund         order.RefundIssued
	Reopen         order.OrderReopened
)

// OpenOrder opens an order. The currency is the venue's and the opener is
// the caller, so neither is the client's to say. A Service left out is
// dine-in at a table and takeaway with none (ADR-146); the event always
// records the one that was meant.
//
// An order at a table where a party already sits is refused (EC-10,
// ADR-578): two tills seating one table at once, or a screen that has not
// caught up, would otherwise split one party's food over two bills.
// AnotherParty asks for a second party at a table that has one, on purpose
// (strangers sharing a long table); a table joined to a party's bill is
// refused even so.
type OpenOrder struct {
	Channel      order.Channel     `json:"channel"`
	Service      order.ServiceType `json:"service,omitempty"`
	TableID      int64             `json:"table_id,omitempty"`
	Covers       int64             `json:"covers"`
	AnotherParty bool              `json:"another_party,omitempty"`
}

// SendTicket sends lines to a station. With no LineIDs it sends every line
// for that station not yet sent, not voided, and not held back by an unfired
// course.
type SendTicket struct {
	Station string  `json:"station"`
	LineIDs []int64 `json:"line_ids,omitempty"`
}

// TenderPayment records a payment. The tenderer is the caller. A tip left
// out is no tip.
//
// AuthorisedBy is the manager who let through a tip over the venue's
// ceiling (ADR-261), and the caller must have checked their PIN and
// permission: the API sets it from a verified override, never from the
// body. Zero is nobody, and a tip over the ceiling is then refused.
type TenderPayment struct {
	Method       order.PaymentMethod `json:"method"`
	Amount       money.Amount        `json:"amount"`
	Tip          money.Amount        `json:"tip"`
	Reference    string              `json:"reference,omitempty"`
	AuthorisedBy int64               `json:"authorised_by,omitempty"`
	// Received is the cash handed over, for cash only (ADR-624). It is not
	// part of the payment's fingerprint (paymentIdentity).
	Received money.Amount `json:"received,omitzero"`
}

// paymentIdentity is what makes a payment the one it is, for its
// idempotency key: everything but the notes handed over (ADR-624). A
// retry of a payment whose answer was lost, sent with the notes keyed
// again otherwise, is the same payment: replayed as recorded if it was,
// never taken a second time. Without them it marshals as a payment did
// before Received, so a key from then keeps its fingerprint.
func (c TenderPayment) paymentIdentity() TenderPayment {
	c.Received = money.Amount{}
	return c
}

// ErrTipNeedsApproval means a tip is over the venue's ceiling, a percent of
// its payment, and no manager let it through (ADR-261). A card or UPI tip is
// never counted against the drawer and is paid out of the tip pool, so a
// large one is a manager's to approve.
var ErrTipNeedsApproval = errors.New("a tip this large needs a manager's approval")

// Open opens a new order at the caller's venue.
func (s *Service) Open(ctx context.Context, meta Meta, cmd OpenOrder) (Result, error) {
	if err := meta.validate(); err != nil {
		return Result{}, err
	}
	v, err := loadVenue(ctx, s.db.Queries(), meta.VenueID)
	if err != nil {
		return Result{}, err
	}
	// Defaulted before the fingerprint, so a request that says dine-in and
	// one that leaves it to the table are the same open under one key.
	if cmd.Service == "" {
		cmd.Service = order.DefaultService(cmd.TableID)
	}
	service := cmd.Service
	fp, err := fingerprint("open", 0, cmd)
	if err != nil {
		return Result{}, err
	}
	// A new ticket at a table whose ticket is paid in full and invoiced
	// closes that one first (ADR-372, ADR-376): the party is ordering
	// again, by a waiter this time, and the bill that is done gives way.
	if cmd.TableID != 0 {
		if orderID, err := s.ticketOf(ctx, s.db.Queries(), meta.VenueID, cmd.TableID); err == nil {
			if _, err := s.rollSettledTicket(ctx, meta.VenueID, orderID); err != nil {
				return Result{}, err
			}
		} else if !isNoRows(err) {
			return Result{}, err
		}
	}
	at := s.clock.Now().UTC()
	// The day the order's number counts in: the venue's trading day now, so
	// an order at 1 AM carries on the night before's numbers (ADR-431). A
	// day start that is not a time of day (a save refuses one, so it was
	// written by hand) does not stop a sale: the number counts on 04:00's
	// day, and the log says why.
	dayStart, err := dayStartOf(ctx, s.db.Queries(), meta.VenueID)
	if errors.Is(err, ErrVenueConfig) {
		s.log.Warn("numbering an order on the default trading day", "venue_id", meta.VenueID, "err", err)
		dayStart, err = shift.DefaultDayStart, nil
	}
	if err != nil {
		return Result{}, err
	}
	day, err := shift.TradingDay(at, v.Location, dayStart)
	if err != nil {
		return Result{}, fmt.Errorf("the trading day of venue %d: %w", meta.VenueID, err)
	}
	opened := order.NewEvent(1, at, meta.ActorID, meta.DeviceID, order.OrderOpened{
		Channel: cmd.Channel, Currency: v.Currency, Service: service, TableID: cmd.TableID, Covers: cmd.Covers, OpenedBy: meta.ActorID,
		// The venue's taxes as they are now, which are this order's for
		// good (ADR-374).
		Taxes: order.SnapshotTaxes(v.TaxCode, v.Taxes), CashRoundingStep: v.CashStep,
		// And how an exact half of the step settles, kept as the step is (ADR-548).
		CashRoundingRule: v.CashRule,
	})

	for range maxPublicIDDraws {
		publicID, err := id.NewPublic(orderPrefix)
		if err != nil {
			return Result{}, fmt.Errorf("drawing an order id: %w", err)
		}
		var prior *priorResult
		orderID, state, err := s.db.OpenOrder(ctx, db.NewOrder{
			PublicID:   publicID,
			VenueID:    meta.VenueID,
			Opened:     opened,
			TradingDay: day,
			// The key first, before the shift: a retry of an open whose
			// answer was lost is answered from its key even after the
			// shift closed.
			Before: func(ctx context.Context, q *gen.Queries) error {
				p, err := findPrior(ctx, q, meta, fp)
				if err != nil {
					return err
				}
				if p != nil {
					prior = p
					return errReplay
				}
				return nil
			},
			Within: func(ctx context.Context, tx *db.OrderTx) error {
				if err := tableSeatable(ctx, tx.Queries(), meta.VenueID, cmd.TableID, tx.OrderID, cmd.AnotherParty); err != nil {
					return err
				}
				return saveKey(ctx, tx.Queries(), meta, fp, tx.OrderID, 1, 1, at)
			},
		}, v.Taxes)
		switch {
		case errors.Is(err, errReplay):
			return s.replay(ctx, v, *prior)
		case errors.Is(err, db.ErrPublicIDTaken):
			s.log.Warn("order public id collided, redrawing", "public_id", publicID)
			continue
		case err != nil:
			return Result{}, err
		}
		res := Result{OrderID: orderID, PublicID: publicID, State: state, Events: []order.Event{numbered(opened, state)}}
		s.publish(ctx, meta.VenueID, res)
		return res, nil
	}
	return Result{}, fmt.Errorf("drawing an order id: %d collisions in a row", maxPublicIDDraws)
}

// numbered is the order.opened as it was written: the number is taken
// inside the opening transaction (ADR-431), and the state was projected
// from exactly that event, so its number and day are the event's.
func numbered(opened order.Event, state order.State) order.Event {
	if p, ok := opened.Payload.(order.OrderOpened); ok {
		p.Number, p.TradingDay = state.Number, state.TradingDay
		opened.Payload = p
	}
	return opened
}

// one is a decider that always appends the same single payload.
func one(p order.Payload) decider {
	return func(context.Context, *db.OrderTx, venue, time.Time) ([]order.Payload, error) {
		return []order.Payload{p}, nil
	}
}

// AddLine adds a line, with the price and tax facts as they are now.
//
// The service records the line as given. The till is not trusted for money
// (ADR-256): the API prices every line a till adds, and every change of
// choices, from the menu with menu.Ring, and passes only that here. Anything
// else that calls AddLine must price its line from the menu the same way.
func (s *Service) AddLine(ctx context.Context, meta Meta, orderID int64, cmd AddLine) (Result, error) {
	return s.run(ctx, meta, orderID, "add_line", cmd, one(order.LineAdded(cmd)))
}

// ChangeQty changes a line's quantity. From must be what the line holds, so
// two terminals editing one line cannot overwrite each other unseen.
func (s *Service) ChangeQty(ctx context.Context, meta Meta, orderID int64, cmd ChangeQty) (Result, error) {
	return s.run(ctx, meta, orderID, "change_qty", cmd, one(order.LineQtyChanged(cmd)))
}

// ModifyLine replaces a line's modifiers before the kitchen has it. From
// must be what the line holds, as with ChangeQty.
func (s *Service) ModifyLine(ctx context.Context, meta Meta, orderID int64, cmd ModifyLine) (Result, error) {
	return s.run(ctx, meta, orderID, "modify_line", cmd, one(order.LineModified(cmd)))
}

// Hold parks an open order; Resume takes it off hold (ADR-074).
func (s *Service) Hold(ctx context.Context, meta Meta, orderID int64) (Result, error) {
	return s.run(ctx, meta, orderID, "hold", struct{}{}, one(order.OrderHeld{}))
}

// PrintBill prints the bill before payment (Phase 19 Task 6c, ADR-434): a
// bill.printed carrying the bill as it stands, built as an invoice's
// snapshot is, which the printing plan lays out on the receipt printer as
// "BILL - NOT A TAX INVOICE" in the same transaction. It has no number: the
// invoice is numbered at settlement (ADR-078). Each press is another copy;
// a replay of one press prints nothing more. A bill is only paper: with no
// receipt printer it is refused, not recorded as printed.
func (s *Service) PrintBill(ctx context.Context, meta Meta, orderID int64) (Result, error) {
	return s.run(ctx, meta, orderID, "print_bill", struct{}{}, func(ctx context.Context, tx *db.OrderTx, v venue, _ time.Time) ([]order.Payload, error) {
		route, err := printq.RouteFor(ctx, tx.Queries(), meta.VenueID, printjob.Receipt, "")
		if err != nil {
			return nil, err
		}
		if route.PrinterID == 0 {
			return nil, printq.ErrStillNoPrinter
		}
		snapshot, err := json.Marshal(tx.State.TaxDetail)
		if err != nil {
			return nil, fmt.Errorf("encoding the bill's tax: %w", err)
		}
		return []order.Payload{order.BillPrinted{Prices: *pricesOf(tx.State, v.Seller), TaxSnapshot: snapshot}}, nil
	})
}

// Resume takes a held order off hold.
func (s *Service) Resume(ctx context.Context, meta Meta, orderID int64) (Result, error) {
	return s.run(ctx, meta, orderID, "resume", struct{}{}, one(order.OrderResumed{}))
}

// ErrNeedsApproval means a line cannot be removed without a manager: it
// has gone to the kitchen, or money has been taken on the order.
var ErrNeedsApproval = errors.New("this needs a manager's approval")

// ReasonEnteredInError is the reason RemoveLine records.
const ReasonEnteredInError = order.ReasonEnteredInError

// RemoveLine takes off a line rung up by mistake, with no manager: the
// caller authorises it themselves, and the void is on the order forever
// like any other. It is only for a line nothing has happened to yet: not
// sent, its course not fired, and no payment on the order, so it cannot
// take back an item whose money was taken (ADR-073).
func (s *Service) RemoveLine(ctx context.Context, meta Meta, orderID, lineID int64) (Result, error) {
	cmd := VoidLine{LineID: lineID, ReasonCode: ReasonEnteredInError, AuthorisedBy: meta.ActorID}
	return s.run(ctx, meta, orderID, "remove_line", cmd, func(_ context.Context, tx *db.OrderTx, _ venue, _ time.Time) ([]order.Payload, error) {
		for _, t := range tx.State.Tenders {
			if t.Status != order.PaymentStatusVoided {
				return nil, fmt.Errorf("%w: the order has a payment", ErrNeedsApproval)
			}
		}
		for _, l := range tx.State.Lines {
			if l.ID == lineID && (l.Sent || l.CourseFired) {
				return nil, fmt.Errorf("%w: line %d has gone to the kitchen", ErrNeedsApproval, lineID)
			}
		}
		// A line that does not exist, or is already voided, is the
		// projection's to refuse, with its own error.
		return []order.Payload{order.LineVoided(cmd)}, nil
	})
}

// VoidLine takes a line off the bill. A line already sent names its station
// on the void, so the station's display is told at once (ADR-392).
func (s *Service) VoidLine(ctx context.Context, meta Meta, orderID int64, cmd VoidLine) (Result, error) {
	return s.run(ctx, meta, orderID, "void_line", cmd, func(_ context.Context, tx *db.OrderTx, _ venue, _ time.Time) ([]order.Payload, error) {
		void := order.LineVoided(cmd)
		void.Station = ""
		for _, l := range tx.State.Lines {
			if l.ID == cmd.LineID && l.Sent {
				void.Station = l.Station
			}
		}
		return []order.Payload{void}, nil
	})
}

// CompLine gives a line away.
func (s *Service) CompLine(ctx context.Context, meta Meta, orderID int64, cmd CompLine) (Result, error) {
	return s.run(ctx, meta, orderID, "comp_line", cmd, one(order.LineComped(cmd)))
}

// ApplyDiscount discounts a line or the order.
func (s *Service) ApplyDiscount(ctx context.Context, meta Meta, orderID int64, cmd ApplyDiscount) (Result, error) {
	return s.run(ctx, meta, orderID, "apply_discount", cmd, one(order.DiscountApplied(cmd)))
}

// RemoveDiscount takes a discount off the order again (ADR-373). The
// projection refuses a seq that is no discount of this order, one removed
// already, and an order that no longer takes changes to what was sold.
func (s *Service) RemoveDiscount(ctx context.Context, meta Meta, orderID int64, cmd RemoveDiscount) (Result, error) {
	return s.run(ctx, meta, orderID, "remove_discount", cmd, one(order.DiscountRemoved(cmd)))
}

// AddNote adds a note to a line or the order.
func (s *Service) AddNote(ctx context.Context, meta Meta, orderID int64, cmd AddNote) (Result, error) {
	return s.run(ctx, meta, orderID, "add_note", cmd, one(order.NoteAdded(cmd)))
}

// FireCourse fires a course.
// With it go the course's lines not yet sent, a ticket to each of their
// stations and no other (ADR-089), in the same command: a course is never
// fired without its tickets.
func (s *Service) FireCourse(ctx context.Context, meta Meta, orderID int64, cmd FireCourse) (Result, error) {
	return s.run(ctx, meta, orderID, "fire_course", cmd, func(_ context.Context, tx *db.OrderTx, _ venue, _ time.Time) ([]order.Payload, error) {
		return order.Fire(tx.State, cmd.Course), nil
	})
}

// Send is the till's Send: what is waiting goes to its stations, and while
// nothing has been fired, the first course fires with it (order.ToSend,
// ADR-089). Nothing waiting is refused with ErrNothingToSend.
func (s *Service) Send(ctx context.Context, meta Meta, orderID int64) (Result, error) {
	return s.run(ctx, meta, orderID, "send", struct{}{}, func(_ context.Context, tx *db.OrderTx, _ venue, _ time.Time) ([]order.Payload, error) {
		out := order.ToSend(tx.State)
		if len(out) == 0 {
			return nil, fmt.Errorf("%w: nothing is waiting", ErrNothingToSend)
		}
		return out, nil
	})
}

// SendTicket sends lines to a station.
func (s *Service) SendTicket(ctx context.Context, meta Meta, orderID int64, cmd SendTicket) (Result, error) {
	return s.run(ctx, meta, orderID, "send_ticket", cmd, func(_ context.Context, tx *db.OrderTx, _ venue, _ time.Time) ([]order.Payload, error) {
		lines := cmd.LineIDs
		if len(lines) == 0 {
			lines = waiting(tx.State, cmd.Station)
			if len(lines) == 0 {
				return nil, fmt.Errorf("%w: %q", ErrNothingToSend, cmd.Station)
			}
		}
		return []order.Payload{order.TicketSent{Station: cmd.Station, LineIDs: lines}}, nil
	})
}

// waiting is the lines a station has not had yet and may have now.
func waiting(s order.State, station string) []int64 {
	var ids []int64
	for _, l := range s.Lines {
		if l.Station == station && !l.Sent && l.Status != order.LineStatusVoided && (l.Course == 0 || l.CourseFired) {
			ids = append(ids, l.ID)
		}
	}
	return ids
}

// TenderPayment records a payment against the order. The tender that
// settles the bill also issues its invoice, in the same transaction: the
// number is allocated with the payment that earned it, or not at all.
//
// On a sale rung up at the counter with no table, that tender also sends
// every line still unsent to its stations, every course, before the money,
// and closes the order after the invoice (ADR-383, ADR-509): a paid counter
// sale always reaches the kitchen, a dessert in a later course too, and
// never reads "open" because nobody tapped New Order.
func (s *Service) TenderPayment(ctx context.Context, meta Meta, orderID int64, cmd TenderPayment) (Result, error) {
	return s.run(ctx, meta, orderID, "tender_payment", cmd.paymentIdentity(), func(ctx context.Context, tx *db.OrderTx, v venue, at time.Time) ([]order.Payload, error) {
		tip := cmd.Tip
		if tip == (money.Amount{}) {
			tip = money.Amount{Currency: v.Currency}
		}
		if err := checkTip(tip, cmd.Amount, v.TipMaxPercent, cmd.AuthorisedBy); err != nil {
			return nil, err
		}
		tendered := order.PaymentTendered{
			Method: cmd.Method, Amount: cmd.Amount, Tip: tip, Reference: cmd.Reference, TenderedBy: meta.ActorID,
			AuthorisedBy: cmd.AuthorisedBy, Received: cmd.Received,
		}
		if !settles(tx.State, cmd.Method, cmd.Amount) {
			if paysAgain(tx.State, cmd.Method, cmd.Amount) {
				// A counter sale reopened by a payment void and paid again
				// closes as it did the first time, its invoice standing
				// (EC-5, ADR-571): not only because the till asks.
				return append(order.ToSettle(tx.State), tendered, order.OrderClosed{ClosedBy: meta.ActorID}), nil
			}
			return []order.Payload{tendered}, nil
		}
		// Cash settling at the rounded balance: the invoice says the
		// rounding, which the projection records with the tender (ADR-377).
		rounding := money.Amount{Currency: cmd.Amount.Currency, Minor: cmd.Amount.Minor - tx.State.Totals.BalanceDue.Minor}
		inv, err := issueInvoiceRounded(ctx, tx, v, at, rounding)
		if err != nil {
			return nil, err
		}
		if !closesWhenPaid(tx.State) {
			return []order.Payload{tendered, inv}, nil
		}
		// Every line still unsent, then the money, the number and the close:
		// the kitchen's tickets print and the stock is taken with them. Not
		// only what Send would: a later course left for a fire would never
		// go, since a closed order takes none (TILL-35, ADR-509).
		out := order.ToSettle(tx.State)
		return append(out, tendered, inv, order.OrderClosed{ClosedBy: meta.ActorID}), nil
	})
}

// paysAgain reports whether a tender clears a counter sale that was paid,
// invoiced and closed, then reopened by a payment void (ADR-084), so that
// the close that follows cannot be what refuses the payment: what it owes,
// exactly; or cash at that rounded to the venue's step (ADR-377), but only
// with no other cash left on the bill and no rounding standing from a
// credit, the one case the projection rounds the whole of. Cash already on
// the bill makes the rounding the bill's, not the balance's (₹10.20 kept,
// then ₹33.00 on ₹33.09 owed leaves 9 paise), and the payment is then
// taken as a part, as before.
func paysAgain(st order.State, method order.PaymentMethod, amount money.Amount) bool {
	due := st.Totals.BalanceDue
	if !st.Invoiced || !closesWhenPaid(st) || amount.Currency != due.Currency || due.Minor <= 0 {
		return false
	}
	if amount.Minor == due.Minor {
		return true
	}
	return method == order.PaymentCash && !st.RoundingStands && !cashKept(st) &&
		st.Totals.CashDue.Minor > 0 && amount.Minor == st.Totals.CashDue.Minor
}

// cashKept reports whether a cash payment not voided is on the bill.
func cashKept(st order.State) bool {
	for _, t := range st.Tenders {
		if t.Method == order.PaymentCash && t.Status != order.PaymentStatusVoided {
			return true
		}
	}
	return false
}

// closesWhenPaid reports whether the payment that settles an order also
// sends what waits and closes it (ADR-383): a sale rung up at the counter
// with no table. A table's ticket stays open for the party's next round
// (ADR-372), and an order to collect stays open until it is handed over
// (ADR-253); both come in by other channels or sit at a table.
func closesWhenPaid(st order.State) bool {
	return st.Channel == order.ChannelCounter && st.TableID == 0
}

// checkTip refuses a tip over the venue's ceiling that no manager let
// through. A payment the projection will refuse for itself (nothing, less
// than nothing, another currency) is left to it, so it is refused for what
// is wrong with it rather than for its tip.
func checkTip(tip, amount money.Amount, percent, authorisedBy int64) error {
	if authorisedBy != 0 || amount.Minor <= 0 || tip.Currency != amount.Currency {
		return nil
	}
	over, err := order.TipNeedsApproval(tip, amount, percent)
	if err != nil {
		return fmt.Errorf("checking the tip: %w", err)
	}
	if over {
		return fmt.Errorf("%w: a tip of %d on %d is over %d%%", ErrTipNeedsApproval, tip.Minor, amount.Minor, percent)
	}
	return nil
}

// settles reports whether a tender of amount brings the bill to exactly
// zero with no invoice yet for this settlement. A tender the projection will
// refuse (over the balance, the wrong currency) does not settle: it fails
// on its own, before any number is allocated.
func settles(st order.State, method order.PaymentMethod, amount money.Amount) bool {
	due := st.Totals.BalanceDue
	if st.Invoiced || st.Totals.Total.IsZero() || amount.Currency != due.Currency {
		return false
	}
	if amount.Minor == due.Minor {
		return true
	}
	// Cash settles at the balance rounded to the venue's step (ADR-377).
	return method == order.PaymentCash && st.Totals.CashDue.Minor > 0 && amount.Minor == st.Totals.CashDue.Minor
}

// VoidPayment voids a tender.
//
// On a closed bill it reopens it first, in the same command and under the
// same approval (ADR-084): the money has to be taken again, and a closed
// bill takes no payment. The invoice keeps its number (ADR-083).
func (s *Service) VoidPayment(ctx context.Context, meta Meta, orderID int64, cmd VoidPayment) (Result, error) {
	return s.run(ctx, meta, orderID, "void_payment", cmd, func(_ context.Context, tx *db.OrderTx, _ venue, _ time.Time) ([]order.Payload, error) {
		voided := order.PaymentVoided(cmd)
		if tx.State.Status != order.StatusClosed {
			return []order.Payload{voided}, nil
		}
		return []order.Payload{order.OrderReopened{Reason: cmd.Reason, AuthorisedBy: cmd.AuthorisedBy}, voided}, nil
	})
}

// Refund gives money back against a tender.
func (s *Service) Refund(ctx context.Context, meta Meta, orderID int64, cmd Refund) (Result, error) {
	return s.run(ctx, meta, orderID, "refund", cmd, one(order.RefundIssued(cmd)))
}

// IssueInvoice issues the next number in the venue's series for a settled
// order. The number is allocated, written to the register and put on the
// event in the one transaction, with the bill's tax detail as its snapshot.
func (s *Service) IssueInvoice(ctx context.Context, meta Meta, orderID int64) (Result, error) {
	return s.run(ctx, meta, orderID, "issue_invoice", struct{}{}, func(ctx context.Context, tx *db.OrderTx, v venue, at time.Time) ([]order.Payload, error) {
		inv, err := issueInvoice(ctx, tx, v, at)
		if err != nil {
			return nil, err
		}
		return []order.Payload{inv}, nil
	})
}

// Close closes a settled order. If this settlement has no invoice yet and
// the bill is not zero, one is issued first, in the same transaction: a sale
// never closes without its number.
//
// An order already closed is answered as done, with nothing appended: the
// payment that settled a counter sale closed it (ADR-383), and a till still
// running the code from before that closes again on New Order.
//
// A table's ticket with a dish still to go to the kitchen is refused
// (ErrLinesWaiting): the guests paid for it, and a closed ticket takes no
// fire. CloseSending sends it first.
func (s *Service) Close(ctx context.Context, meta Meta, orderID int64) (Result, error) {
	return s.closeAs(ctx, meta, orderID, false)
}

// CloseSending closes an order and first sends what has not gone to the
// kitchen: the till's "Send it and close", and the party's next round from a
// phone, where nobody is there to ask (TILL-52, ADR-533).
func (s *Service) CloseSending(ctx context.Context, meta Meta, orderID int64) (Result, error) {
	return s.closeAs(ctx, meta, orderID, true)
}

func (s *Service) closeAs(ctx context.Context, meta Meta, orderID int64, send bool) (Result, error) {
	res, err := s.closeOnce(ctx, meta, orderID, send)
	// A ticket closed already is answered as done. One that joined another
	// party's bill is closed too, and is not done: its refusal says where
	// its dishes went, and a till that still had it in front must be told
	// (ADR-644, 13).
	if errors.Is(err, order.ErrOrderClosed) && !errors.Is(err, order.ErrOrderJoined) {
		return s.Order(ctx, meta.VenueID, orderID)
	}
	return res, err
}

// closeCommand is what a close asks, for its fingerprint: a close that sends
// is not a retry of one that does not.
type closeCommand struct {
	Send bool `json:"send_waiting,omitempty"`
}

func (s *Service) closeOnce(ctx context.Context, meta Meta, orderID int64, send bool) (Result, error) {
	return s.run(ctx, meta, orderID, "close", closeCommand{Send: send}, func(ctx context.Context, tx *db.OrderTx, v venue, at time.Time) ([]order.Payload, error) {
		var payloads []order.Payload
		settled := tx.State.Totals.BalanceDue.IsZero()
		switch {
		// A counter sale closed with nothing to pay (a staff meal, every line
		// comped; a bill discounted to nothing) has no payment to send it, so
		// its close sends what waits first, as that payment would (ADR-509,
		// ADR-532). Only a close that will stand: one still owing is refused.
		case closesWhenPaid(tx.State) && settled:
			payloads = append(payloads, order.ToSettle(tx.State)...)
		// A table's ticket with a dish never sent: asked about, or sent
		// (TILL-52, ADR-533). Its tickets name their course, as a counter
		// sale's dessert does (ADR-509).
		// A ticket closed already is answered as done, as before, never refused.
		case tx.State.TableID != 0 && settled && tx.State.Status != order.StatusClosed && waitingLines(tx.State) > 0:
			if !send {
				return nil, fmt.Errorf("%w: %d waiting", ErrLinesWaiting, waitingLines(tx.State))
			}
			payloads = append(payloads, order.ToSettle(tx.State)...)
		}
		if !tx.State.Invoiced && !tx.State.Totals.Total.IsZero() {
			inv, err := issueInvoice(ctx, tx, v, at)
			if err != nil {
				return nil, err
			}
			payloads = append(payloads, inv)
		}
		return append(payloads, order.OrderClosed{ClosedBy: meta.ActorID}), nil
	})
}

// waitingLines is how many dishes on an order a Send would leave behind: on
// the bill, never sent, held for a later course nobody has fired (the till's
// heldBack). A dish Send would take is not counted: a station some venues
// serve from without sending is not asked about at every close. A comped
// dish is given away and a voided one is off the bill (TILL-52, ADR-533).
func waitingLines(st order.State) int {
	sending := map[int64]bool{}
	for _, p := range order.ToSend(st) {
		if t, ok := p.(order.TicketSent); ok {
			for _, id := range t.LineIDs {
				sending[id] = true
			}
		}
	}
	n := 0
	for _, l := range st.Lines {
		if l.Status == order.LineStatusActive && !l.Sent && l.Station != "" && !sending[l.ID] {
			n++
		}
	}
	return n
}

// Reopen reopens a closed order for a correction.
func (s *Service) Reopen(ctx context.Context, meta Meta, orderID int64, cmd Reopen) (Result, error) {
	return s.run(ctx, meta, orderID, "reopen", cmd, one(order.OrderReopened(cmd)))
}

// issueInvoiceRounded is issueInvoice with the cash rounding the settling
// tender carries (ADR-377), so the invoice says what was paid.
func issueInvoiceRounded(ctx context.Context, tx *db.OrderTx, v venue, at time.Time, rounding money.Amount) (order.InvoiceIssued, error) {
	inv, err := issueInvoice(ctx, tx, v, at)
	if err != nil {
		return order.InvoiceIssued{}, err
	}
	if rounding.Minor != 0 && inv.Prices != nil {
		inv.Prices.Rounding = rounding
	}
	return inv, nil
}

// issueInvoice allocates a number and records it, inside tx. The domain
// refuses the event if the bill is not settled or already invoiced, and the
// rollback then returns the number: no gap either way. The venue's receipt
// choice is read in the same transaction, so the invoice says whether its
// receipt printed with it (Phase 19 Task 9b).
func issueInvoice(ctx context.Context, tx *db.OrderTx, v venue, at time.Time) (order.InvoiceIssued, error) {
	issued, err := invoice.Issue(ctx, tx.Invoices(), v.Series, tx.VenueID, at, v.Location)
	if err != nil {
		return order.InvoiceIssued{}, err
	}
	if err := tx.RecordInvoice(ctx, issued, at); err != nil {
		return order.InvoiceIssued{}, err
	}
	// The till remembers who an invoice to a registered buyer was to
	// (ADR-642): written here, with the invoice, or not at all. Every
	// invoice is issued through this function.
	if b := tx.State.Buyer; b != nil && b.Registration != "" {
		if err := tx.RememberBuyer(ctx, *b, at); err != nil {
			return order.InvoiceIssued{}, err
		}
	}
	snapshot, err := json.Marshal(tx.State.TaxDetail)
	if err != nil {
		return order.InvoiceIssued{}, fmt.Errorf("encoding the tax snapshot: %w", err)
	}
	return order.InvoiceIssued{
		InvoiceNo: issued.InvoiceNo, Series: v.Series.Code, TaxSnapshot: snapshot, Prices: pricesOf(tx.State, v.Seller),
		NoReceipt: v.NoReceipt,
	}, nil
}

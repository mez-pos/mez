// Package printing decides what an order's events print (phase 07, Task
// 5b, ADR-081): a receipt when an invoice is issued (or, at a venue that
// prints one only when asked, the drawer's kick alone when cash was taken,
// and the receipt when it is asked for), a DUPLICATE when one is reprinted,
// a kitchen ticket for each ticket sent to a station that has a printer,
// and one headed VOIDED, CHANGED or MOVED when a ticket already sent
// changes (Phase 19 Task 16a2, ADR-589). It lays each out with
// escpos, finds its printer, and queues it with printq, all inside the
// transaction that appends the events. So a job exists exactly when its
// event does: a payment that commits has its receipt queued, and one that
// rolls back has none.
package printing

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/device/escpos"
	"github.com/mez-pos/mez/internal/device/printq"
	"github.com/mez-pos/mez/internal/domain/invoice"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/payment"
	"github.com/mez-pos/mez/internal/domain/printjob"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// Input is one append: the order after it, and the events it added.
type Input struct {
	VenueID  int64
	OrderID  int64
	PublicID string
	Location *time.Location // the venue's zone, for the times printed
	State    order.State    // after the append
	Appended []order.Event
	// Stream reads the order's whole stream in the transaction: a reprint
	// prints from the original invoice.issued, which is earlier.
	Stream func(ctx context.Context) ([]order.Event, error)
	// UPI is where the venue is paid by UPI: a bill before payment carries
	// a QR of what is due to it (Phase 19 Task 15c). No address, no QR.
	UPI payment.UPIAccount
	// GuestApp is the guest app at the venue's public address,
	// "https://cafe.example/order/", or empty where guests cannot reach the
	// venue from outside: an invoice's receipt carries a QR of its e-bill
	// there in place of the barcode (Phase 19 Task 15d2a).
	GuestApp string
}

// PayLink is a bill's UPI QR (Phase 19 Task 15c): the upi://pay link for
// what is due, its note the order's number ("Order #0142") so the payment
// that lands on the venue's phone says which bill it was. None where the
// link cannot be made: no UPI address, nothing due, a bill not in rupees.
// The till's cash rounding does not apply: UPI pays to the paisa.
func PayLink(account payment.UPIAccount, due money.Amount, ref string) string {
	link, err := account.Link(due, payNote(ref))
	if err != nil {
		return ""
	}
	return link
}

// PayNote is what a UPI payment of the order says it is for, "Order #0142":
// the paper's QR and the till's (Phase 20 Task 38a) say the one thing, so
// the venue's phone names the bill whichever was scanned. Nothing for an
// order from before numbers.
func PayNote(st order.State) string { return payNote(orderRef(st)) }

func payNote(ref string) string {
	if ref == "" {
		return ""
	}
	return "Order " + ref
}

// orderRef is what paper calls the order: its daily number, "#0142", as the
// screens and the counter do (ADR-431). An order from before numbers prints
// none: its ord_ id is the system's, and the invoice number finds a bill.
func orderRef(st order.State) string {
	if st.Number < 1 {
		return ""
	}
	return fmt.Sprintf("#%04d", st.Number)
}

// Plan queues the jobs the appended events call for and returns how many.
// An error means the transaction must roll back; a job that cannot be laid
// out is not an error but a dead job with the reason.
func Plan(ctx context.Context, tx *gen.Queries, in Input, now time.Time) (int, error) {
	var jobs []printq.Job
	// The orders this append took in whose stations have been told (carried).
	told := map[string]bool{}
	for _, e := range in.Appended {
		var (
			j   printq.Job
			err error
			ok  = true
		)
		switch pl := e.Payload.(type) {
		case order.InvoiceIssued:
			if pl.NoReceipt {
				j, ok, err = drawer(ctx, tx, in, e, pl)
			} else {
				j, err = receipt(ctx, tx, in, e, pl, receiptHow{kick: tookCash(in.State)})
			}
		case order.PaymentTendered:
			j, ok, err = paidAgain(ctx, tx, in, e)
		case order.InvoiceReprinted:
			j, err = duplicate(ctx, tx, in, e, pl)
		case order.ReceiptPrinted:
			j, err = asked(ctx, tx, in, e, pl)
		case order.BillPrinted:
			j, err = bill(ctx, tx, in, e, pl)
		case order.TicketSent:
			j, ok, err = kitchen(ctx, tx, in, e, pl)
		case order.TicketReprinted:
			j, ok, err = reprint(ctx, tx, in, e, pl)
		case order.LineVoided, order.NoteAdded, order.OrderTableChanged:
			// A change to tickets already sent: a delta at each station it
			// touches, so none here.
			var more []printq.Job
			more, err = deltas(ctx, tx, in, e)
			jobs, ok = append(jobs, more...), false
		case order.TicketCarried:
			// Tickets that came with another party's order: each station
			// holding one is told once where they go now, at the first of
			// that order's tickets.
			ok = false
			if !told[pl.FromOrder] {
				told[pl.FromOrder] = true
				var more []printq.Job
				more, err = carried(ctx, tx, in, pl.FromOrder)
				jobs = append(jobs, more...)
			}
		case order.CreditNoteIssued:
			j, err = creditNote(ctx, tx, in, e, pl)
		default:
			ok = false
		}
		if err != nil {
			return 0, err
		}
		if ok {
			jobs = append(jobs, j)
		}
	}
	for _, j := range jobs {
		if _, err := printq.EnqueueTx(ctx, tx, j, now); err != nil {
			return 0, err
		}
	}
	return len(jobs), nil
}

// receiptHow is how an invoice's receipt prints: a copy marked DUPLICATE
// (dup), opening the drawer first (kick), and for a bill paid again after
// a payment on it was voided, when (paidAgain, local) and the cash rounding
// that payment added (paidRounding). The zero value is the receipt as the
// invoice's own payment prints it, without the drawer.
type receiptHow struct {
	dup, kick    bool
	paidAgain    time.Time
	paidRounding money.Amount
}

// receipt lays out an invoice's receipt as how says.
func receipt(ctx context.Context, tx *gen.Queries, in Input, e order.Event, pl order.InvoiceIssued, how receiptHow) (printq.Job, error) {
	route, err := printq.RouteFor(ctx, tx, in.VenueID, printjob.Receipt, "")
	if err != nil {
		return printq.Job{}, err
	}
	var detail tax.TaxResult
	if len(pl.TaxSnapshot) > 0 {
		if err := json.Unmarshal(pl.TaxSnapshot, &detail); err != nil {
			return printq.Job{}, fmt.Errorf("printing: the tax snapshot of %s: %w", pl.InvoiceNo, err)
		}
	}
	tpl, err := templateFor(ctx, tx, in.VenueID)
	if err != nil {
		return printq.Job{}, err
	}
	r := escpos.Receipt{
		InvoiceNo: pl.InvoiceNo, IssuedAt: e.At.In(in.Location), OrderRef: orderRef(in.State), Table: in.State.TableID,
		Taxes: detail.Components, Tenders: in.State.Tenders, Copy: how.dup, Template: tpl, Kick: how.kick,
		PaidAgain: how.paidAgain, PaidRounding: how.paidRounding,
	}
	if pl.Prices != nil {
		r.Prices = *pl.Prices
	}
	if r.EBill, err = eBillOf(ctx, tx, in, pl.InvoiceNo); err != nil {
		return printq.Job{}, err
	}
	if r.Logo, err = LogoOf(ctx, tx, in.VenueID); err != nil {
		return printq.Job{}, err
	}
	label := "Receipt " + pl.InvoiceNo
	switch {
	// The guest's paper for the payment taken again: a receipt of the
	// invoice for the till's paid step (`receiptState` reads its label),
	// though it is printed as a copy.
	case !how.paidAgain.IsZero():
		label = PaidAgainLabel(pl.InvoiceNo)
	case how.dup:
		label = "Duplicate " + pl.InvoiceNo
	}
	data, layoutErr := r.Layout(paper(route))
	return job(in, e, route, printjob.Receipt, label, "", data, layoutErr), nil
}

// eBillOf is where an invoice's e-bill opens, for its receipt's QR, read
// in the transaction the receipt is queued in (the invoice issued with it
// is in the register by then): empty where the venue has no public address,
// or the invoice no link.
func eBillOf(ctx context.Context, tx *gen.Queries, in Input, invoiceNo string) (string, error) {
	if in.GuestApp == "" {
		return "", nil
	}
	link, err := tx.InvoiceLink(ctx, gen.InvoiceLinkParams{VenueID: in.VenueID, InvoiceNo: invoiceNo})
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("printing: the e-bill link of %s: %w", invoiceNo, err)
	}
	return invoice.EBillAddress(in.GuestApp, link.String), nil
}

// bill is the bill printed before payment (ADR-434): the receipt's layout
// with no invoice number, which prints "BILL - NOT A TAX INVOICE" and asks
// the guest to pay for their tax invoice. What has been paid so far prints
// under it, and what is left. No drawer kick: no money moved.
func bill(ctx context.Context, tx *gen.Queries, in Input, e order.Event, pl order.BillPrinted) (printq.Job, error) {
	route, err := printq.RouteFor(ctx, tx, in.VenueID, printjob.Receipt, "")
	if err != nil {
		return printq.Job{}, err
	}
	var detail tax.TaxResult
	if len(pl.TaxSnapshot) > 0 {
		if err := json.Unmarshal(pl.TaxSnapshot, &detail); err != nil {
			return printq.Job{}, fmt.Errorf("printing: the tax of order %d's bill: %w", in.OrderID, err)
		}
	}
	tpl, err := templateFor(ctx, tx, in.VenueID)
	if err != nil {
		return printq.Job{}, err
	}
	r := escpos.Receipt{
		IssuedAt: e.At.In(in.Location), OrderRef: orderRef(in.State), Table: in.State.TableID,
		Prices: pl.Prices, Taxes: detail.Components, Tenders: in.State.Tenders, Template: tpl,
		Due: in.State.Totals.BalanceDue, PayLink: PayLink(in.UPI, in.State.Totals.BalanceDue, orderRef(in.State)),
	}
	if r.Logo, err = LogoOf(ctx, tx, in.VenueID); err != nil {
		return printq.Job{}, err
	}
	label := "Bill"
	switch {
	case r.OrderRef != "":
		label += " " + r.OrderRef
	case r.Table > 0:
		label += fmt.Sprintf(", table %d", r.Table)
	}
	data, layoutErr := r.Layout(paper(route))
	return job(in, e, route, printjob.Receipt, label, "", data, layoutErr), nil
}

// duplicate is a copy of an invoice: paper only, the drawer stays shut.
func duplicate(ctx context.Context, tx *gen.Queries, in Input, e order.Event, pl order.InvoiceReprinted) (printq.Job, error) {
	return fromOriginal(ctx, tx, in, e, pl.InvoiceNo, func(order.InvoiceIssued) receiptHow { return receiptHow{dup: true} })
}

// asked is the original receipt of an invoice issued with none, printed on
// the cashier's ask (Phase 19 Task 9b): not a copy, and no drawer kick, as
// the drawer opened with the payment.
func asked(ctx context.Context, tx *gen.Queries, in Input, e order.Event, pl order.ReceiptPrinted) (printq.Job, error) {
	return fromOriginal(ctx, tx, in, e, pl.InvoiceNo, func(order.InvoiceIssued) receiptHow { return receiptHow{} })
}

// fromOriginal lays out invoiceNo's receipt from its own invoice.issued,
// which is earlier in the stream, as the job of the event e that asked,
// printed as how says for that invoice.
func fromOriginal(ctx context.Context, tx *gen.Queries, in Input, e order.Event, invoiceNo string, how func(order.InvoiceIssued) receiptHow) (printq.Job, error) {
	stream, err := in.Stream(ctx)
	if err != nil {
		return printq.Job{}, err
	}
	for _, orig := range stream {
		if issued, ok := orig.Payload.(order.InvoiceIssued); ok && issued.InvoiceNo == invoiceNo {
			// It shows when the invoice was issued, not when it was printed:
			// it is the same invoice.
			j, err := receipt(ctx, tx, in, orig, issued, how(issued))
			j.EventSeq = e.Seq
			return j, err
		}
	}
	return printq.Job{}, fmt.Errorf("printing: order %d has no invoice %s to print", in.OrderID, invoiceNo)
}

// PaidAgainLabel is the print queue's label for the paper of a bill paid
// again (paidAgain): the till's paid step finds the newest receipt of the
// invoice by it, or by the original's "Receipt <number>".
func PaidAgainLabel(invoiceNo string) string {
	return "Receipt " + invoiceNo + ", paid again"
}

// paidAgain is what a payment prints that settles a bill whose invoice
// stands: one paid and invoiced, a payment on it voided after (ADR-084, "Wrong
// method recorded"), and the balance taken again (Phase 20 Task 65a). Any
// other payment prints nothing of itself: the paper of a first settlement
// comes with its invoice, and a part payment prints nothing.
//
// The drawer opens where cash was taken after the invoice: the change is in
// it. Paper prints where the guest holds the invoice's receipt already, its
// payments now wrong: a copy of the invoice, marked DUPLICATE and keeping
// its number (ADR-083), laid out from its own invoice.issued with the
// payments as they now stand, saying when they were taken and any cash
// rounding they added. An invoice whose receipt never printed (a venue that
// prints only on asking, not asked) prints none now either: the paid step
// offers it, as for any such invoice, and the drawer opens alone.
func paidAgain(ctx context.Context, tx *gen.Queries, in Input, e order.Event) (printq.Job, bool, error) {
	st := in.State
	if !st.Invoiced || len(st.Invoices) == 0 || !st.Totals.BalanceDue.IsZero() || issuedIn(in.Appended) {
		return printq.Job{}, false, nil
	}
	inv := st.Invoices[len(st.Invoices)-1]
	stream, err := in.Stream(ctx)
	if err != nil {
		return printq.Job{}, false, err
	}
	// The bill last owed from the void before this payment: only cash taken
	// since then is in the drawer now. Cash kept from an earlier settling
	// (a part in cash, the card beside it voided and taken again by UPI)
	// opened it then.
	since := inv.Seq
	var orig order.Event
	var issued order.InvoiceIssued
	for _, ev := range stream {
		switch pl := ev.Payload.(type) {
		case order.InvoiceIssued:
			if pl.InvoiceNo == inv.InvoiceNo {
				orig, issued = ev, pl
			}
		case order.PaymentVoided:
			if ev.Seq < e.Seq {
				since = max(since, ev.Seq)
			}
		}
	}
	if orig.Seq == 0 {
		return printq.Job{}, false, fmt.Errorf("printing: order %d has no invoice %s to print", in.OrderID, inv.InvoiceNo)
	}
	kick := cashAfter(st, since)
	if !inv.ReceiptPrinted {
		if !kick {
			return printq.Job{}, false, nil
		}
		return drawerJob(ctx, tx, in, e, inv.InvoiceNo)
	}
	printed := money.Amount{Currency: st.Currency}
	if issued.Prices != nil {
		printed = issued.Prices.Rounding
	}
	j, err := receipt(ctx, tx, in, orig, issued, receiptHow{
		dup: true, kick: kick, paidAgain: e.At.In(in.Location), paidRounding: st.RoundingPaidAgain(printed),
	})
	// The copy is this payment's: it shows when the invoice was issued, and
	// its job names the payment that printed it.
	j.EventSeq = e.Seq
	return j, err == nil, err
}

// issuedIn reports whether an append issued an invoice: its payment is
// that invoice's, and prints with it.
func issuedIn(appended []order.Event) bool {
	for _, e := range appended {
		if _, ok := e.Payload.(order.InvoiceIssued); ok {
			return true
		}
	}
	return false
}

// cashAfter reports whether cash was taken on the bill after the event
// seq, and is kept: a payment's id is the seq of its event (ADR-045).
func cashAfter(st order.State, seq int64) bool {
	for _, t := range st.Tenders {
		if t.ID > seq && t.Method == order.PaymentCash && t.Status != order.PaymentStatusVoided {
			return true
		}
	}
	return false
}

// drawer is what an invoice issued with no receipt prints (Phase 19 Task
// 9b): nothing, unless cash was taken, when the receipt printer's drawer is
// kicked with no paper, so the change can be given.
func drawer(ctx context.Context, tx *gen.Queries, in Input, e order.Event, pl order.InvoiceIssued) (printq.Job, bool, error) {
	if !tookCash(in.State) {
		return printq.Job{}, false, nil
	}
	return drawerJob(ctx, tx, in, e, pl.InvoiceNo)
}

// drawerJob kicks the receipt printer's drawer with no paper, for the
// invoice numbered invoiceNo. With no receipt printer there is no drawer to
// open, and nothing is queued.
func drawerJob(ctx context.Context, tx *gen.Queries, in Input, e order.Event, invoiceNo string) (printq.Job, bool, error) {
	route, err := printq.RouteFor(ctx, tx, in.VenueID, printjob.Receipt, "")
	if err != nil {
		return printq.Job{}, false, err
	}
	if route.PrinterID == 0 {
		return printq.Job{}, false, nil
	}
	data, kickErr := escpos.DrawerKick()
	return job(in, e, route, printjob.Receipt, "Drawer "+invoiceNo, "", data, kickErr), true, nil
}

// kitchen is the ticket a send prints, and whether it prints one at all. A
// station with no printer works from its display: nothing is queued for it,
// where a dead job each time made "Not printed" count every ticket a
// display-only kitchen was sent, all day (ADR-342). A receipt is not like
// that: with no printer it is still kept dead, because one was expected.
func kitchen(ctx context.Context, tx *gen.Queries, in Input, e order.Event, pl order.TicketSent) (printq.Job, bool, error) {
	route, err := printq.RouteFor(ctx, tx, in.VenueID, printjob.Kitchen, pl.Station)
	if err != nil {
		return printq.Job{}, false, err
	}
	if route.PrinterID == 0 {
		return printq.Job{}, false, nil
	}
	k, err := ticketHead(ctx, tx, in, e)
	if err != nil {
		return printq.Job{}, false, err
	}
	k.Station, k.Note = title(pl.Station), orderNotes(in.State)
	k.Part, k.Parts = partOf(in.Appended, e.Seq)
	var course int64
	k.Lines, course = ticketLines(in.State, pl.LineIDs)
	// The ticket this send made: its seq is the event's (State.Tickets).
	if k.Course, err = ticketMark(ctx, tx, in, order.Ticket{Seq: e.Seq, Station: pl.Station}, course); err != nil {
		return printq.Job{}, false, err
	}
	label := fmt.Sprintf("%s ticket, %s", title(pl.Station), ticketWhere(in, k.Table))
	return kitchenJob(in, e, route, label, pl.Station, k), true, nil
}

// kitchenAlert is how a choice's kind prints on the KOT (ADR-445).
func kitchenAlert(k order.ModifierKind) escpos.Alert {
	switch k {
	case order.ModifierRemoval:
		return escpos.Removal
	case order.ModifierAllergy:
		return escpos.Allergy
	}
	return escpos.NoAlert
}

// job is a queued job, or, when the layout failed, a dead one that says so.
func job(in Input, e order.Event, route printq.Route, kind printjob.Kind, label, station string, data []byte, layoutErr error) printq.Job {
	j := printq.Job{
		VenueID: in.VenueID, PrinterID: route.PrinterID, Kind: kind, Label: label, Payload: data,
		OrderID: in.OrderID, EventSeq: e.Seq, Station: station,
	}
	if layoutErr != nil {
		j.Payload = []byte(label)
		j.Fail = "could not be laid out: " + layoutErr.Error()
	}
	return j
}

// paper is the line a job is laid out for: its printer's (Route.Paper).
func paper(r printq.Route) escpos.Paper { return r.Paper() }

func tookCash(s order.State) bool {
	for _, t := range s.Tenders {
		if t.Method == order.PaymentCash && t.Status == order.PaymentStatusCaptured {
			return true
		}
	}
	return false
}

func line(s order.State, id int64) (order.Line, bool) {
	for _, l := range s.Lines {
		if l.ID == id {
			return l, true
		}
	}
	return order.Line{}, false
}

func lineNotes(s order.State, id int64) string {
	var notes []string
	for _, n := range s.Notes {
		if n.Scope == order.ScopeLine && n.LineID == id {
			notes = append(notes, n.Text)
		}
	}
	return strings.Join(notes, "; ")
}

func orderNotes(s order.State) string {
	var notes []string
	for _, n := range s.Notes {
		if n.Scope == order.ScopeOrder {
			notes = append(notes, n.Text)
		}
	}
	return strings.Join(notes, "; ")
}

// title is a station code as a word: "kitchen" is "Kitchen".
func title(code string) string {
	if code == "" {
		return "Kitchen"
	}
	return words(code)
}

// words is a code as the timeline says it: "cold_or_late" is "Cold or
// late". Free text keeps its words, with its first letter raised.
func words(code string) string {
	first, n := utf8.DecodeRuneInString(code)
	if n == 0 {
		return ""
	}
	return string(unicode.ToUpper(first)) + strings.ReplaceAll(code[n:], "_", " ")
}

// refundWords is a credit note's reason as the till offered it
// (refundReasons in the till's bills-logic.ts), so the paper says what was
// picked: "Dish was wrong", where the code read "Wrong item" (ET-23,
// ADR-669). A code the till does not offer is said as the timeline says it.
func refundWords(code string) string {
	switch code {
	case "wrong_item":
		return "Dish was wrong"
	case "cold_or_late":
		return "Cold or late"
	case "guest_changed_mind":
		return "Guest changed their mind"
	case "overcharged":
		return "Overcharged"
	case "goodwill":
		return "Goodwill"
	}
	return words(code)
}

// creditNote lays out a credit note (ADR-083) for the receipt printer, with
// the refunds appended with it. The drawer opens first when any of the
// money goes back in cash.
func creditNote(ctx context.Context, tx *gen.Queries, in Input, e order.Event, pl order.CreditNoteIssued) (printq.Job, error) {
	route, err := printq.RouteFor(ctx, tx, in.VenueID, printjob.Receipt, "")
	if err != nil {
		return printq.Job{}, err
	}
	tpl, err := templateFor(ctx, tx, in.VenueID)
	if err != nil {
		return printq.Job{}, err
	}
	c := escpos.CreditNote{
		Header: tpl.Header, Footer: tpl.Footer,
		CreditNo: pl.CreditNo, AgainstInvoiceNo: pl.AgainstInvoiceNo, IssuedAt: e.At.In(in.Location), OrderRef: orderRef(in.State),
		// Its invoice's date as the note keeps it (Phase 20 Task 64).
		AgainstInvoiceAt: pl.AgainstAt(in.State).In(in.Location),
		Reason:           refundWords(pl.Reason), Lines: pl.Lines, Taxable: pl.Taxable, Tax: pl.Tax, Total: pl.Total, Components: pl.Components,
		Exempt: pl.Exempt,
		// Who its invoice was issued to, from the note's own event (ADR-633, 5).
		Buyer: pl.Buyer,
	}
	if pl.RoundOff != nil {
		c.RoundOff = *pl.RoundOff
	}
	if pl.Seller != nil {
		c.Seller = *pl.Seller
	}
	if c.Logo, err = LogoOf(ctx, tx, in.VenueID); err != nil {
		return printq.Job{}, err
	}
	for _, later := range in.Appended {
		r, ok := later.Payload.(order.RefundIssued)
		if !ok || later.Seq < e.Seq {
			continue
		}
		for _, t := range in.State.Tenders {
			if t.ID != r.AgainstPaymentID {
				continue
			}
			c.Refunds = append(c.Refunds, escpos.CreditRefund{Method: t.Method, Reference: t.Reference, Amount: r.Amount})
			if t.Method == order.PaymentCash {
				c.Kick = true
			}
		}
	}
	data, layoutErr := c.Layout(paper(route))
	return job(in, e, route, printjob.Receipt, "Credit note "+pl.CreditNo, "", data, layoutErr), nil
}

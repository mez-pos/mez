// Package export is phase 09, Task 5a: the files a bookkeeper takes away
// from a closed shift. The tax register, filled column by column from the
// venue's tax profile, so a VAT venue gets VAT columns and a US venue its
// authorities with no code here knowing which regime it is; a Tally
// voucher file; and the day's sales, one row per invoice.
//
// Like the Z-report (ADR-097), a file counts the invoices and credit notes
// issued in the shift, measured as each bill stood at that moment. Nothing
// is recomputed from prices: every figure is an invoice's own tax
// snapshot or a credit note's.
package export

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
	"github.com/mez-pos/mez/internal/domain/tax"
	"github.com/mez-pos/mez/internal/domain/zreport"
)

// ErrExport means the shift's documents cannot be written out as they are.
var ErrExport = errors.New("export")

// Input is what the files are made from.
type Input struct {
	ShiftID int64
	// ZReport is the number of the Z-report the shift closed with, as the
	// files are named by it: a move's voucher is numbered by it, so no two
	// in the venue's files share a number (Phase 20 Task 65b).
	ZReport  int64
	Currency string
	Taxes    order.Taxes // the venue's profile and place of supply
	// TaxProfile is the venue's tax profile by its code ("gst_in",
	// "gst_in_composition", "vat_uk"): what a buyer's registration is
	// called in the files is the tax package's word for it (ADR-640). The
	// composition scheme and no tax have no Profile to ask, so the code
	// is given beside it.
	TaxProfile string
	Location   *time.Location
	Orders     [][]shift.StampedEvent // the whole streams of the orders touched in the shift
	// Staff is everyone who has worked at the venue, by ID, so the day's
	// sales names who opened each bill (EC-14, ADR-551).
	Staff map[int64]string
	// From and To, when set, take the documents issued from From up to To,
	// whatever shift issued them, in place of ShiftID's: a month's register
	// (Phase 20 Task 48c, ADR-672). An invoice's date is the day it was
	// issued on the venue's clock, as its row says it. Only Register reads
	// a window: Build's other files are a shift's, and a credit note's
	// refunds are found by its shift.
	From, To time.Time
}

// Table is a file's header and rows, every cell already text.
type Table struct {
	Header []string
	Rows   [][]string
}

// CSV writes the table as RFC 4180 CSV, CRLF line endings, which is what
// a spreadsheet and Tally's import both read.
func (t Table) CSV() ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	w.UseCRLF = true
	if err := w.Write(t.Header); err != nil {
		return nil, err
	}
	if err := w.WriteAll(t.Rows); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Files are the shift's exports.
type Files struct {
	Register Table // the tax register, by the profile's columns
	Tally    Table // sales and credit note vouchers, for Tally's import
	Sales    Table // the day's sales, one row per invoice or credit note
}

// document is an invoice or credit note issued in the shift, as it stood.
type document struct {
	order   int // its order's place in Input.Orders
	Number  string
	At      time.Time // local
	Credit  bool
	Against string // a credit note's invoice
	// AgainstAt is when that invoice was issued, local (Phase 20 Task 64):
	// as the note keeps it, or its invoice's on a note from before. Zero
	// for an invoice.
	AgainstAt time.Time
	Detail    tax.TaxResult // per line; a credit note's amounts are negative
	State     order.State   // the bill as it stood when the document was issued
	Paid      []entry       // what the guest paid by, or was refunded to
	// Buyer is who the document is to (ADR-633): an invoice's from its own
	// price snapshot, a credit note's from its own event, which names who
	// its invoice named. Nil for a document to nobody.
	Buyer *order.Buyer
	// RoundOff is what cash rounding added to or took off an invoice's
	// total (ADR-377): its total and round-off make what was paid. A
	// credit note's is the round-off it booked back (ADR-695), negative
	// like its other amounts, so its total and round-off make what went
	// back; zero on every other credit note, whose refunds are its total.
	RoundOff money.Amount
	// CreditQty is how many of each line a credit note credits, by line
	// id, for the HSN summary's quantity (ADR-680). Nil for an invoice,
	// whose lines' quantities are its State's.
	CreditQty map[int64]int64
}

// printed is the document's total as printed: an invoice's under its
// round-off line (ADR-459), a credit note's under its own where it booked
// one back (ADR-695).
func (d document) printed() money.Amount {
	return money.Amount{Minor: d.Detail.Total.Minor + d.RoundOff.Minor, Currency: d.Detail.Total.Currency}
}

// entry is an amount under a ledger or payment method.
type entry struct {
	Name   string
	Amount money.Amount
}

// Build writes a closed shift's files.
func Build(in Input) (Files, error) {
	if in.Location == nil {
		return Files{}, fmt.Errorf("%w: no timezone", ErrExport)
	}
	if _, err := money.New(0, in.Currency); err != nil {
		return Files{}, fmt.Errorf("%w: %w", ErrExport, err)
	}
	docs, err := documents(in)
	if err != nil {
		return Files{}, err
	}
	var f Files
	byNumber := inNumberOrder(docs)
	label := buyerLabel(in.TaxProfile, docs)
	if f.Register, err = register(in, byNumber, label); err != nil {
		return Files{}, err
	}
	mv, err := moves(in, docs)
	if err != nil {
		return Files{}, err
	}
	if f.Tally, err = tally(in, byNumber, mv); err != nil {
		return Files{}, err
	}
	f.Sales = sales(docs, mv, names(in.Staff), label)
	return f, nil
}

// buyerLabel is what a buyer's registration is called in this shift's
// files, after "Buyer": the tax package's word for the venue's profile
// ("GSTIN", "VAT No."). Where the profile has no word for one it is "",
// and the files have no column for it, unless a document here names a
// number all the same (a ticket opened under GST and invoiced after the
// venue moved to no tax keeps the profile it opened under, ADR-374): then
// the column is there under the plain word "registration", so a number an
// invoice carries is never left out of the files.
func buyerLabel(profile string, docs []document) string {
	if label := tax.BuyerRegistrationLabel(profile); label != "" {
		return label
	}
	for _, d := range docs {
		if d.Buyer != nil && d.Buyer.Registration != "" {
			return "registration"
		}
	}
	return ""
}

// takes is whether an event is this export's: its shift's, or within its
// window.
func (in Input) takes(se shift.StampedEvent) bool {
	if in.From.IsZero() {
		return se.ShiftID == in.ShiftID
	}
	return !se.Event.At.Before(in.From) && se.Event.At.Before(in.To)
}

// Register is the tax register alone, over the input's shift or window: a
// month's is built over the orders with a document in it (ADR-672).
func Register(in Input) (Table, error) {
	if in.Location == nil {
		return Table{}, fmt.Errorf("%w: no timezone", ErrExport)
	}
	if _, err := money.New(0, in.Currency); err != nil {
		return Table{}, fmt.Errorf("%w: %w", ErrExport, err)
	}
	docs, err := documents(in)
	if err != nil {
		return Table{}, err
	}
	return register(in, inNumberOrder(docs), buyerLabel(in.TaxProfile, docs))
}

// documents folds each order's stream and keeps the invoices and credit
// notes issued in the shift, by bill: each order's in the order they were
// issued, the orders as the shift read them. The register and the Tally
// file put them in number order (inNumberOrder).
func documents(in Input) ([]document, error) {
	var docs []document
	for oi, events := range in.Orders {
		var st order.State
		for i, se := range events {
			before := st
			next, err := order.Resume(st, []order.Event{se.Event}, in.Taxes)
			if err != nil {
				return nil, fmt.Errorf("%w: projecting: %w", ErrExport, err)
			}
			st = next
			if !in.takes(se) {
				continue
			}
			switch p := se.Event.Payload.(type) {
			case order.InvoiceIssued:
				d, err := invoiceDoc(in, se.Event, p, st)
				if err != nil {
					return nil, err
				}
				d.order = oi
				docs = append(docs, d)
			case order.CreditNoteIssued:
				d := creditDoc(in, se.Event, p, before, events[i+1:])
				d.order = oi
				docs = append(docs, d)
			}
		}
	}
	return docs, nil
}

func invoiceDoc(in Input, e order.Event, p order.InvoiceIssued, st order.State) (document, error) {
	d := document{Number: p.InvoiceNo, At: e.At.In(in.Location), State: st, Detail: st.TaxDetail}
	if len(p.TaxSnapshot) > 0 && string(p.TaxSnapshot) != "{}" {
		if err := json.Unmarshal(p.TaxSnapshot, &d.Detail); err != nil {
			return document{}, fmt.Errorf("%w: invoice %s's tax snapshot: %w", ErrExport, p.InvoiceNo, err)
		}
	}
	if len(d.Detail.Lines) == 0 {
		d.Detail = untaxed(st)
	}
	paid := map[order.PaymentMethod]int64{}
	for _, t := range st.Tenders {
		if t.Status == order.PaymentStatusCaptured || t.Status == order.PaymentStatusRefunded {
			paid[t.Method] += t.Amount.Minor - t.Refunded.Minor
		}
	}
	d.Paid = byMethod(paid, in.Currency, 1)
	d.RoundOff = roundOff(in.Currency, p, st)
	if p.Prices != nil {
		d.Buyer = p.Prices.Buyer.Clone()
	}
	return d, nil
}

// roundOff is an invoice's cash rounding: as its price snapshot recorded
// it, the invoice as printed; where the snapshot has none, as the bill
// stood at issue, so an invoice with no snapshot, or one issued by a
// command that left the rounding out of it, is still booked as paid.
func roundOff(currency string, p order.InvoiceIssued, st order.State) money.Amount {
	return money.Amount{Minor: zreport.InvoiceRounding(p, st).Minor, Currency: currency}
}

// creditDoc is a credit note with its lines negative, their HSN and rate
// from the bill, and the refunds that went with it.
func creditDoc(in Input, e order.Event, p order.CreditNoteIssued, before order.State, after []shift.StampedEvent) document {
	d := document{
		Number: p.CreditNo, At: e.At.In(in.Location), Credit: true, Against: p.AgainstInvoiceNo,
		AgainstAt: p.AgainstAt(before).In(in.Location), State: before, Buyer: p.Buyer.Clone(),
	}
	d.Detail = tax.TaxResult{Taxable: neg(p.Taxable), Tax: neg(p.Tax), Total: neg(p.Total)}
	d.RoundOff = money.Amount{Minor: 0, Currency: in.Currency}
	if p.RoundOff != nil {
		d.RoundOff = neg(*p.RoundOff)
	}
	d.CreditQty = make(map[int64]int64, len(p.Lines))
	for _, cl := range p.Lines {
		d.CreditQty[cl.LineID] += cl.Qty
		lt := tax.LineTax{LineID: cl.LineID, Taxable: neg(cl.Taxable), Tax: neg(cl.Tax), Total: neg(cl.Amount)}
		for _, l := range before.Lines {
			if l.ID == cl.LineID {
				lt.HSN, lt.Rate = l.HSN, l.TaxRate
			}
		}
		for _, c := range cl.Components {
			lt.Components = append(lt.Components, tax.ComponentAmount{Name: c.Name, Rate: c.Rate, Amount: neg(c.Amount)})
		}
		d.Detail.Lines = append(d.Detail.Lines, lt)
	}
	// The command that issues a credit note appends its refunds right
	// after it (ADR-083): those are where the money went.
	back := map[order.PaymentMethod]int64{}
	for _, se := range after {
		r, ok := se.Event.Payload.(order.RefundIssued)
		// A refund made later, in another shift, is that shift's money
		// (ADR-550), not the note's here.
		if !ok || se.ShiftID != in.ShiftID {
			break
		}
		for _, t := range before.Tenders {
			if t.ID == r.AgainstPaymentID {
				back[t.Method] += r.Amount.Minor
			}
		}
	}
	d.Paid = byMethod(back, in.Currency, -1)
	return d
}

// untaxed is an untaxed venue's bill as a tax result: every line at its
// due, no tax, so the files still list what was sold.
func untaxed(st order.State) tax.TaxResult {
	zero := money.Amount{Currency: st.Currency}
	r := tax.TaxResult{Taxable: st.Totals.Total, Tax: zero, Total: st.Totals.Total}
	for _, l := range st.Lines {
		if l.Status == order.LineStatusActive {
			r.Lines = append(r.Lines, tax.LineTax{LineID: l.ID, HSN: l.HSN, Taxable: l.Due, Tax: zero, Total: l.Due})
		}
	}
	return r
}

var methodLedgers = []struct {
	m    order.PaymentMethod
	name string
}{{order.PaymentCash, "Cash"}, {order.PaymentCard, "Card"}, {order.PaymentUPI, "UPI"}, {order.PaymentOther, "Other payments"}}

func byMethod(sums map[order.PaymentMethod]int64, currency string, sign int64) []entry {
	var out []entry
	for _, ml := range methodLedgers {
		if v := sums[ml.m]; v != 0 {
			out = append(out, entry{Name: ml.name, Amount: money.Amount{Minor: sign * v, Currency: currency}})
		}
	}
	return out
}

func neg(a money.Amount) money.Amount { return money.Amount{Minor: -a.Minor, Currency: a.Currency} }

// Decimal is an amount as a plain decimal, "-285.30", with no symbol or
// grouping: what a spreadsheet and Tally read as a number.
func Decimal(a money.Amount) string {
	exp := money.Exponent(a.Currency)
	minor := a.Minor
	sign := ""
	if minor < 0 {
		sign, minor = "-", -minor
	}
	if exp == 0 {
		return fmt.Sprintf("%s%d", sign, minor)
	}
	scale := int64(1)
	for range exp {
		scale *= 10
	}
	return fmt.Sprintf("%s%d.%0*d", sign, minor/scale, exp, minor%scale)
}

// Text is a cell of text someone typed (an item's name, a reason) made safe
// for a spreadsheet, which runs a cell starting with =, +, - or @ as a
// formula: such a cell gets a leading apostrophe, which a spreadsheet reads
// as "this is text". Amounts are never passed through it: "-50.00" is a
// number.
func Text(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

// rateText is a tax rate as the register prints it: "5%".
func rateText(r tax.Rate) string { return strings.TrimSpace(r.String()) }

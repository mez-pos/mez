package export

import (
	"fmt"
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
	"github.com/mez-pos/mez/internal/domain/zreport"
)

// The day's sales file adds up to the shift's payments (EC-6, Phase 20 Task
// 6b, ADR-550). Its invoice rows say what each bill was paid however long
// ago, and its credit note rows the refunds that went with them; money the
// shift took on a bill still open, or that a bill it invoiced was paid
// before the shift, was on no row. A move row says it: the shift's money on
// one order that its documents' rows do not, by payment method, its sales
// columns blank. Every column and every document row stays as it was.

// Kinds of move row, as the file's Type column says them: the Z-report's
// parts (ADR-549).
const (
	MoveOpen    = "Taken on an open bill" // money the shift took on a bill not invoiced by its end
	MoveEarlier = "Taken earlier"         // paid before the shift on a bill it invoiced: taken off
	MoveOther   = "Other"                 // what is left: money on a bill invoiced before, or after its invoice
)

// move is one move row: an order's money in the shift that its document
// rows do not say.
type move struct {
	order   int // its order's place in Input.Orders, so it follows that order's rows
	Kind    string
	At      time.Time // local
	Number  string    // the order's daily number, "#0142"; empty before numbers
	Against string    // the invoice it is about, if the bill has one
	// AgainstAt is when that invoice was issued, local; zero with none.
	AgainstAt time.Time
	State     order.State
	Paid      []entry
	// RoundOff is the cash rounding payments taken again after the bill's
	// invoice moved in the shift (zreport.RoundingMoved, Phase 20 Task 65b):
	// an Other row's alone, and zero on most.
	RoundOff money.Amount
	// Advance is what the move put into the guests' advances (money taken on
	// a bill not yet invoiced, above zero) or took out of them (money taken
	// earlier, kept for the invoice or voided, below zero): the ledger
	// entries file's "Customer advances" (Phase 20 Task 65b).
	Advance money.Amount
}

// moves works out each order's move rows. docs are the shift's documents,
// from which what their rows already say is read.
func moves(in Input, docs []document) ([]move, error) {
	var out []move
	for i, events := range in.Orders {
		mv, err := ordersMoves(in, i, events, docs)
		if err != nil {
			return nil, err
		}
		out = append(out, mv...)
	}
	return out, nil
}

// shiftMoney is one order's money in the shift by payment method, net:
// tenders in, voids and refunds out, tips apart.
type shiftMoney map[order.PaymentMethod]int64

func ordersMoves(in Input, i int, events []shift.StampedEvent, docs []document) ([]move, error) {
	var st, first, last order.State
	seen, invoicedHere := false, false
	var invoiceNo string
	var lastAt, invoiceAt time.Time
	took := shiftMoney{}
	for _, se := range events {
		before := st
		next, err := order.Resume(st, []order.Event{se.Event}, in.Taxes)
		if err != nil {
			return nil, fmt.Errorf("%w: projecting: %w", ErrExport, err)
		}
		st = next
		if se.ShiftID != in.ShiftID {
			continue
		}
		if !seen {
			// The shift's first event of the order dates a move with no money
			// event of its own.
			first, seen, lastAt = before, true, se.Event.At
		}
		last = st
		switch p := se.Event.Payload.(type) {
		case order.PaymentTendered:
			took[p.Method] += p.Amount.Minor
			lastAt = se.Event.At
		case order.PaymentVoided:
			if t, ok := tenderIn(before, p.PaymentID); ok {
				took[t.Method] -= t.Amount.Minor
			}
			lastAt = se.Event.At
		case order.RefundIssued:
			if t, ok := tenderIn(before, p.AgainstPaymentID); ok {
				took[t.Method] -= p.Amount.Minor
			}
			lastAt = se.Event.At
		case order.InvoiceIssued:
			invoicedHere, invoiceNo, invoiceAt = true, p.InvoiceNo, se.Event.At
		}
	}
	if !seen {
		return nil, nil
	}

	// What the order's document rows already say, by method.
	said := shiftMoney{}
	for _, d := range docs {
		if d.order != i {
			continue
		}
		for _, e := range d.Paid {
			said[methodOf(e.Name)] += e.Amount.Minor
		}
	}
	left := shiftMoney{}
	for _, ml := range methodLedgers {
		left[ml.m] = took[ml.m] - said[ml.m]
	}

	amount := func(minor int64) money.Amount { return money.Amount{Minor: minor, Currency: in.Currency} }
	row := func(kind string, at time.Time, against string, paid shiftMoney, advance int64) move {
		m := move{order: i, Kind: kind, At: at.In(in.Location), Number: numberOf(last), Against: against, State: last,
			Paid: byMethod(paid, in.Currency, 1), RoundOff: amount(0), Advance: amount(advance)}
		if against != "" {
			m.AgainstAt = last.InvoiceIssuedAt(against).In(in.Location)
		}
		return m
	}
	// What payments taken again after the invoice moved of its rounding: an
	// Other row's, which a bill may need for that alone (a rounding that
	// stands moved back by a credit, with no money).
	moved := zreport.RoundingMoved(first, last).Minor
	other := func(at time.Time, against string, advance int64) []move {
		if left.zero() && moved == 0 {
			return nil
		}
		m := row(MoveOther, at, against, left, advance)
		m.RoundOff = amount(moved)
		return []move{m}
	}
	var out []move
	switch {
	case invoicedHere:
		// Paid before the shift and kept, on the invoice row: taken off
		// here, as the Z-report's TakenEarlier, out of the advances it was
		// held in. Then whatever else the shift did that the rows do not say
		// (a void of money taken earlier, which leaves the advances too).
		earlier := shiftMoney(zreport.EarlierPaid(first, last))
		if !earlier.zero() {
			taken := shiftMoney{}
			for m, v := range earlier {
				taken[m] = -v
				left[m] += v
			}
			out = append(out, row(MoveEarlier, invoiceAt, invoiceNo, taken, taken.net()))
		}
		// What the bill held before the shift: every paisa of it leaves the
		// advances now it is invoiced, kept (above) or voided (here).
		held := shiftMoney(zreport.EarlierPaid(first, first)).net()
		out = append(out, other(lastAt, invoiceNo, earlier.net()-held)...)
	case !first.Invoiced && !last.Invoiced:
		if !left.zero() {
			out = append(out, row(MoveOpen, lastAt, "", left, left.net()))
		}
	default:
		out = append(out, other(lastAt, lastInvoice(last), 0)...)
	}
	return out, nil
}

// net is the money over every method.
func (m shiftMoney) net() int64 {
	var sum int64
	for _, v := range m {
		sum += v
	}
	return sum
}

func (m shiftMoney) zero() bool {
	for _, v := range m {
		if v != 0 {
			return false
		}
	}
	return true
}

// tenderIn is the tender with the payment id in st.
func tenderIn(st order.State, id int64) (order.Tender, bool) {
	for _, t := range st.Tenders {
		if t.ID == id {
			return t, true
		}
	}
	return order.Tender{}, false
}

// methodOf is the payment method a ledger name stands for.
func methodOf(name string) order.PaymentMethod {
	for _, ml := range methodLedgers {
		if ml.name == name {
			return ml.m
		}
	}
	return order.PaymentOther
}

// numberOf is the order's daily number as the screens and the paper write
// it, "#0142" (ADR-431); empty for an order from before numbers.
func numberOf(st order.State) string {
	if st.Number < 1 {
		return ""
	}
	return fmt.Sprintf("#%04d", st.Number)
}

// lastInvoice is the bill's latest invoice number, or empty.
func lastInvoice(st order.State) string {
	if len(st.Invoices) == 0 {
		return ""
	}
	return st.Invoices[len(st.Invoices)-1].InvoiceNo
}

package order

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// Credit notes (phase 07, Task 6a, ADR-083). When money goes back to a guest
// on a bill that has its invoice, the invoice stands and a credit note says
// what was credited against it: which lines, how many of each, and the tax.
// The refund that pays it out is its own event, after it.

// The credit note refusals.
var (
	// ErrNotInvoiced means a credit note for a bill with no invoice to
	// correct. A bill not yet invoiced is corrected with a void or a comp.
	ErrNotInvoiced = errors.New("the bill has no invoice to credit")

	// ErrOverCredit means a credit for more of a line, or more of the bill,
	// than is left to credit.
	ErrOverCredit = errors.New("credit exceeds what is left to credit")

	// ErrCreditOverPaid means a credit for more than the guest paid for the
	// bill (ADR-544): its cash was rounded down, so the last paise of its
	// total were never paid and no payment holds them. The credit that
	// takes the bill to nothing books that round-off back and gives back
	// what was paid (ADR-695); a part credit reaching into the round-off
	// is refused, there being no payment it could go back to.
	ErrCreditOverPaid = errors.New("credit is more than was paid for the bill")
)

// CreditNoteIssued records a credit note against the bill's invoice. Its
// number is from the venue's credit note series, allocated in the same
// transaction. Everything it credits is snapshotted, so a reprint shows what
// was credited then, whatever the bill says later.
type CreditNoteIssued struct {
	CreditNo         string `json:"credit_no"`
	Series           string `json:"series"`
	AgainstInvoiceNo string `json:"against_invoice_no"`
	// AgainstInvoiceAt is when that invoice was issued, its own event's
	// time, kept as the note was issued (Phase 20 Task 64): the note gives
	// its invoice's date, as CGST Rule 53 (1A)(g) asks. Zero on a note
	// issued before, which reads its invoice's (AgainstAt).
	AgainstInvoiceAt time.Time    `json:"against_invoice_at,omitzero"`
	Reason           string       `json:"reason"`
	AuthorisedBy     int64        `json:"authorised_by"`
	Lines            []CreditLine `json:"lines"`
	Taxable          money.Amount `json:"taxable"`
	Tax              money.Amount `json:"tax"`
	Total            money.Amount `json:"total"` // Taxable + Tax: what goes back to the guest
	// Exempt is what the note credits of exempt lines, excluding tax
	// (ADR-696): inside Taxable, and printed apart as "Exempt value", the
	// "Taxable value" being the rest. Absent where it credits none, and on
	// every note from before.
	Exempt     money.Amount         `json:"exempt,omitzero"`
	Components []tax.ComponentTotal `json:"components,omitempty"`
	Seller     *InvoiceSeller       `json:"seller,omitempty"`
	// BillRounding is the bill's cash rounding as this credit note found it
	// (ADR-544): the invoice's round-off, as the bill was paid. A credit note
	// that carries it makes the rounding stand from then on (roundingStands).
	// Nil on one issued before: its bill keeps the rule it was credited
	// under, so a stored stream projects as it always did.
	BillRounding *money.Amount `json:"bill_rounding,omitempty"`
	// RoundOff is the bill's cash rounding booked back (ADR-695), on the
	// note that takes a rounded bill to nothing: the invoice's round-off,
	// with its sign, so that the note's Total and RoundOff make what goes
	// back to the guest, all they paid. It prints as the note's "Round
	// off" line, above its TOTAL as refunded (RoundedTotal). Nil on every
	// other note, and on one issued before.
	RoundOff *money.Amount `json:"round_off,omitempty"`
	// Buyer is who the credit note is to: who its invoice was issued to
	// (ADR-633, 5; CGST Rule 53 (1A)(e)), from the invoice and never from
	// the order as it is. Nil where the invoice named nobody.
	Buyer *Buyer `json:"buyer,omitempty"`
}

// AgainstAt is when the note's invoice was issued: as the note carries it,
// or, on a note issued before it carried one, as its invoice's own event on
// st says, which is the same instant. Zero only where st has no invoice by
// the note's number.
func (n CreditNoteIssued) AgainstAt(st State) time.Time {
	if !n.AgainstInvoiceAt.IsZero() {
		return n.AgainstInvoiceAt
	}
	return st.InvoiceIssuedAt(n.AgainstInvoiceNo)
}

// RoundedTotal is the credit note's TOTAL as printed: its Total with the
// round-off it books back (ADR-695), what goes back to the guest. Its
// Total where it books none.
func (n CreditNoteIssued) RoundedTotal() money.Amount {
	return withRoundOff(n.Total, n.RoundOff)
}

func withRoundOff(total money.Amount, roundOff *money.Amount) money.Amount {
	if roundOff == nil {
		return total
	}
	return money.Amount{Minor: total.Minor + roundOff.Minor, Currency: total.Currency}
}

// CreditLine is what a credit note takes off one line. Qty is how many of
// the line it credits whole; zero for a credit of an amount, which takes a
// share of the line's value and not any units of it.
type CreditLine struct {
	LineID     int64                 `json:"line_id"`
	Name       string                `json:"name"`
	Qty        int64                 `json:"qty"`
	Taxable    money.Amount          `json:"taxable"`
	Tax        money.Amount          `json:"tax"`
	Amount     money.Amount          `json:"amount"` // Taxable + Tax
	Components []tax.ComponentAmount `json:"components,omitempty"`
	// PriceIncludesTax: the line credited was priced with its tax inside on
	// a bill that added tax to the others, goods at a printed MRP, as its
	// invoice marked it (ADR-685). The note's paper says so under it.
	PriceIncludesTax bool `json:"price_includes_tax,omitempty"`
}

// Credit is a credit note as issued on the order.
type Credit struct {
	Seq              int64
	CreditNo         string
	Series           string
	AgainstInvoiceNo string
	// AgainstInvoiceAt is when its invoice was issued (AgainstAt): the
	// note's own, or its invoice's on a note from before.
	AgainstInvoiceAt time.Time
	Reason           string
	AuthorisedBy     int64
	Lines            []CreditLine
	Taxable          money.Amount
	Tax              money.Amount
	Total            money.Amount
	// RoundOff is the cash rounding the note booked back (ADR-695); zero
	// on a note that booked none.
	RoundOff money.Amount
}

// RoundedTotal is the credit note's TOTAL as printed, what it gives back
// to the guest: its Total with the round-off it booked back.
func (c Credit) RoundedTotal() money.Amount {
	return money.Amount{Minor: c.Total.Minor + c.RoundOff.Minor, Currency: c.Total.Currency}
}

// Credited is how much of a line has been credited so far, across every
// credit note: units, value, tax, and tax by component name.
type Credited struct {
	Qty        int64
	Amount     money.Amount
	Tax        money.Amount
	Components map[string]money.Amount
}

// CreditedFor sums what the order's credit notes have taken off a line.
func (s State) CreditedFor(lineID int64) Credited {
	z := money.Amount{Minor: 0, Currency: s.Currency}
	c := Credited{Amount: z, Tax: z, Components: map[string]money.Amount{}}
	for _, cr := range s.Credits {
		for _, l := range cr.Lines {
			if l.LineID != lineID {
				continue
			}
			c.Qty += l.Qty
			c.Amount.Minor += l.Amount.Minor
			c.Tax.Minor += l.Tax.Minor
			for _, comp := range l.Components {
				a := c.Components[comp.Name]
				a.Currency = s.Currency
				a.Minor += comp.Amount.Minor
				c.Components[comp.Name] = a
			}
		}
	}
	return c
}

// credit records a credit note. It checks the note against the bill: the
// current invoice, lines that exist and are active, no more of any line
// than is left to credit, and figures that add up. The rounding that made
// them is the planner's (PlanCredit); this holds the limits.
func (p *projector) credit(e Event, pl CreditNoteIssued) error {
	if strings.TrimSpace(pl.CreditNo) == "" || strings.TrimSpace(pl.Series) == "" {
		return invalid("a credit note needs a number and a series")
	}
	if err := needReason(pl.Reason, pl.AuthorisedBy); err != nil {
		return err
	}
	if !p.invoiced || len(p.s.Invoices) == 0 {
		return ErrNotInvoiced
	}
	against := p.s.Invoices[len(p.s.Invoices)-1]
	if pl.AgainstInvoiceNo != against.InvoiceNo {
		return fmt.Errorf("%w: %q is not this bill's invoice %q", ErrInvoiceNotFound, pl.AgainstInvoiceNo, against.InvoiceNo)
	}
	if !sameBuyer(pl.Buyer, against.Buyer) {
		return invalid("the credit note's buyer is not its invoice's")
	}
	if len(pl.Lines) == 0 {
		return invalid("a credit note credits nothing")
	}
	sum := p.zero()
	taxSum := p.zero()
	seen := map[int64]bool{}
	for _, cl := range pl.Lines {
		if seen[cl.LineID] {
			return invalid("line %d is credited twice in one note", cl.LineID)
		}
		seen[cl.LineID] = true
		if err := p.checkCreditLine(cl); err != nil {
			return err
		}
		sum.Minor += cl.Amount.Minor
		taxSum.Minor += cl.Tax.Minor
	}
	if err := p.checkPositive("credit", pl.Total); err != nil {
		return err
	}
	if sum != pl.Total || taxSum != pl.Tax || pl.Taxable.Minor+pl.Tax.Minor != pl.Total.Minor {
		return invalid("the credit note's lines come to %d with tax %d, its totals say %d with tax %d", sum.Minor, taxSum.Minor, pl.Total.Minor, pl.Tax.Minor)
	}
	if err := p.checkCreditExempt(pl); err != nil {
		return err
	}
	// A credit note that says the rounding it found fixes it (ADR-544):
	// from here on it is not worked out again (roundingStands). It must be
	// this bill's: a note planned against another rounding is refused.
	if r := pl.BillRounding; r != nil {
		if r.Minor != p.s.Totals.Rounding.Minor {
			return invalid("the credit note was made against a cash rounding of %d, the bill's is %d", r.Minor, p.s.Totals.Rounding.Minor)
		}
		if !p.s.RoundingStands {
			p.s.RoundingStands, p.s.RoundingAtCredit = true, p.s.Totals.Rounding
		}
	}
	roundOff, err := p.creditRoundOff(pl)
	if err != nil {
		return err
	}
	p.s.Credits = append(p.s.Credits, Credit{
		Seq: e.Seq, CreditNo: pl.CreditNo, Series: pl.Series, AgainstInvoiceNo: pl.AgainstInvoiceNo, AgainstInvoiceAt: pl.AgainstAt(p.s),
		Reason: pl.Reason, AuthorisedBy: pl.AuthorisedBy, Lines: cloneCreditLines(pl.Lines),
		Taxable: pl.Taxable, Tax: pl.Tax, Total: pl.Total, RoundOff: roundOff,
	})
	return nil
}

// creditRoundOff checks the round-off a credit note books back (ADR-695):
// only the note that takes the bill to nothing books it, the bill's own
// rounding, and only one that says the rounding it found. Zero where the
// note books none.
func (p *projector) creditRoundOff(pl CreditNoteIssued) (money.Amount, error) {
	r := pl.RoundOff
	if r == nil {
		return p.zero(), nil
	}
	if r.Currency != p.s.Currency {
		return money.Amount{}, fmt.Errorf("%w: a round-off in %s on a bill in %s", money.ErrCurrencyMismatch, r.Currency, p.s.Currency)
	}
	if pl.BillRounding == nil {
		return money.Amount{}, invalid("a credit note that books a round-off back says the cash rounding it found")
	}
	if r.IsZero() || r.Minor != p.s.Totals.Rounding.Minor {
		return money.Amount{}, invalid("the credit note books back a round-off of %d, the bill's cash rounding is %d", r.Minor, p.s.Totals.Rounding.Minor)
	}
	if left := p.s.Totals.Total.Minor - creditedValue(p.s.Credits); pl.Total.Minor != left {
		return money.Amount{}, invalid("only the credit note that takes the bill to nothing books its round-off back: %d is left to credit, this note credits %d", left, pl.Total.Minor)
	}
	if pl.Total.Minor+r.Minor < 0 {
		return money.Amount{}, invalid("the credit note would give back %d, less than nothing", pl.Total.Minor+r.Minor)
	}
	return *r, nil
}

// creditedValue is what the credit notes have credited of the bill's
// value, their Totals, without any round-off booked back.
func creditedValue(credits []Credit) int64 {
	var sum int64
	for _, c := range credits {
		sum += c.Total.Minor
	}
	return sum
}

func (p *projector) checkCreditLine(cl CreditLine) error {
	var line *Line
	for i := range p.s.Lines {
		if p.s.Lines[i].ID == cl.LineID {
			line = &p.s.Lines[i]
		}
	}
	if line == nil {
		return fmt.Errorf("%w: %d", ErrLineNotFound, cl.LineID)
	}
	if line.Status != LineStatusActive {
		return fmt.Errorf("%w: line %d is %s", ErrLineNotActive, line.ID, line.Status)
	}
	for _, a := range []money.Amount{cl.Amount, cl.Tax, cl.Taxable} {
		if err := p.checkPrice("credit", a); err != nil {
			return err
		}
	}
	if cl.Amount.Minor == 0 || cl.Qty < 0 || cl.Taxable.Minor+cl.Tax.Minor != cl.Amount.Minor {
		return invalid("line %d: a credit of %d with tax %d and %d units does not add up", cl.LineID, cl.Amount.Minor, cl.Tax.Minor, cl.Qty)
	}
	var compSum int64
	for _, c := range cl.Components {
		compSum += c.Amount.Minor
	}
	if len(cl.Components) > 0 && compSum != cl.Tax.Minor {
		return invalid("line %d: its tax components come to %d, its tax is %d", cl.LineID, compSum, cl.Tax.Minor)
	}
	done := p.s.CreditedFor(cl.LineID)
	switch {
	case done.Qty+cl.Qty > line.Qty:
		return fmt.Errorf("%w: line %d has %d of %d left to credit, asked for %d", ErrOverCredit, line.ID, line.Qty-done.Qty, line.Qty, cl.Qty)
	case done.Amount.Minor+cl.Amount.Minor > line.Due.Minor:
		return fmt.Errorf("%w: line %d has %d left to credit, asked for %d", ErrOverCredit, line.ID, line.Due.Minor-done.Amount.Minor, cl.Amount.Minor)
	case done.Tax.Minor+cl.Tax.Minor > line.Tax.Minor:
		return fmt.Errorf("%w: line %d has tax %d left to credit, asked for %d", ErrOverCredit, line.ID, line.Tax.Minor-done.Tax.Minor, cl.Tax.Minor)
	}
	return nil
}

func cloneCreditLines(lines []CreditLine) []CreditLine {
	out := make([]CreditLine, len(lines))
	for i, l := range lines {
		l.Components = append([]tax.ComponentAmount(nil), l.Components...)
		out[i] = l
	}
	return out
}

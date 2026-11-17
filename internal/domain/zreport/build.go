package zreport

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// ErrInconsistent means a bill's lines do not add up to its total: the
// projection and the report disagree, and the report is not issued.
var ErrInconsistent = errors.New("zreport: the figures do not add up")

// Category is the menu category an item is reported under.
type Category struct {
	ID   int64
	Name string
}

// Uncategorised is where an item with no category is reported.
var Uncategorised = Category{ID: 0, Name: "Uncategorised"}

// Input is everything a report is built from.
type Input struct {
	ShiftID  int64
	Currency string
	Taxes    order.Taxes
	// Orders are the whole streams of the orders with any event in the
	// shift, each stamped with the shift it was recorded in.
	Orders [][]shift.StampedEvent
	// Categories are the menu's categories by item ID, as they stand when
	// the report is built.
	Categories map[int64]Category
}

// Build adds up a shift's orders into its report.
func Build(in Input) (Report, error) {
	const key = "shift"
	reports, err := BuildEach(in, []string{key}, func(se shift.StampedEvent) []string {
		if se.ShiftID == in.ShiftID {
			return []string{key}
		}
		return nil
	})
	if err != nil {
		return Report{}, err
	}
	return reports[key], nil
}

// Keys names the reports an event is counted in: none, one or several.
type Keys func(shift.StampedEvent) []string

// BuildEach adds up the orders into one report per key, in one pass over
// them (the range reports, ADR-118). An event is counted, exactly as a
// Z-report counts it, in each report keys names for it. Every key in want
// has a report, an empty one if nothing was counted in it; a key keys
// names that is not in want is counted all the same. in.ShiftID is unused.
func BuildEach(in Input, want []string, keys Keys) (map[string]Report, error) {
	zero, err := money.New(0, in.Currency)
	if err != nil {
		return nil, fmt.Errorf("zreport: %w", err)
	}
	builders := make(map[string]*builder, len(want))
	builderOf := func(k string) *builder {
		b, ok := builders[k]
		if !ok {
			b = newBuilder(in, zero)
			builders[k] = b
		}
		return b
	}
	for _, k := range want {
		builderOf(k)
	}
	for _, events := range in.Orders {
		if err := walk(events, in.Taxes, keys, builderOf); err != nil {
			return nil, err
		}
	}
	out := make(map[string]Report, len(builders))
	for k, b := range builders {
		r, err := b.finish()
		if err != nil {
			return nil, err
		}
		out[k] = r
	}
	return out, nil
}

// walk goes through one order's stream, projecting as it goes, and counts
// each event in the reports keys names, against the state just before and
// after it. Then it tells each report what the order did to its balance:
// where the order stood before the report's first event of it, whether
// the report invoiced it, and where it stood after the report's last.
func walk(events []shift.StampedEvent, taxes order.Taxes, keys Keys, builderOf func(string) *builder) error {
	var before order.State
	flows := map[string]*flow{}
	var seen []string // the keys in the order first met, so the run is the same each time
	for _, se := range events {
		after, err := order.Resume(before, []order.Event{se.Event}, taxes)
		if err != nil {
			return fmt.Errorf("zreport: projecting: %w", err)
		}
		for _, k := range keys(se) {
			if err := builderOf(k).event(se.Event, before, after); err != nil {
				return fmt.Errorf("zreport: %s at seq %d: %w", se.Event.Type, se.Event.Seq, err)
			}
			f, ok := flows[k]
			if !ok {
				f = &flow{first: before}
				flows[k] = f
				seen = append(seen, k)
			}
			if p, ok := se.Event.Payload.(order.InvoiceIssued); ok {
				f.invoiced = true
				f.rounding = InvoiceRounding(p, after)
			}
			f.paid = append(f.paid, paidBy(before, after))
			f.last = after
		}
		before = after
	}
	for _, k := range seen {
		if err := builderOf(k).settle(*flows[k]); err != nil {
			return fmt.Errorf("zreport: the balance of an order: %w", err)
		}
	}
	return nil
}

// flow is what one order did within one report: where it stood before the
// report's first event of it, what each of the report's events changed of
// what was paid, whether the report invoiced it, and where it stood after
// the report's last. A report's events of an order are one run in time; a
// till that stamped one late, between another report's, would move what it
// explains into Other, never out of the balance (Other is the remainder).
type flow struct {
	first, last order.State
	paid        []money.Amount
	invoiced    bool
	rounding    money.Amount // the invoice's round-off, as printed
}

// InvoiceRounding is an invoice's cash rounding as printed: its price
// snapshot's, or where that has none, the bill's as it stood at issue
// (ADR-482). The day's sales file's round-off column and the Tally file's
// Round off ledger say the same (ADR-550).
func InvoiceRounding(p order.InvoiceIssued, st order.State) money.Amount {
	if p.Prices != nil && p.Prices.Rounding.Minor != 0 {
		return p.Prices.Rounding
	}
	return st.Totals.Rounding
}

// EarlierPaid is what was paid on a bill before first (a report's first
// event of it), by tenders not voided by last (its last): money taken
// earlier that the bill kept. A payment taken earlier and voided in the
// report did not pay the bill; its void is the report's own.
func EarlierPaid(first, last order.State) map[order.PaymentMethod]int64 {
	voided := map[int64]bool{}
	for _, t := range last.Tenders {
		if t.Status == order.PaymentStatusVoided {
			voided[t.ID] = true
		}
	}
	out := map[order.PaymentMethod]int64{}
	for _, t := range first.Tenders {
		if (t.Status == order.PaymentStatusCaptured || t.Status == order.PaymentStatusRefunded) && !voided[t.ID] {
			out[t.Method] += t.Amount.Minor - t.Refunded.Minor
		}
	}
	return out
}

// paidBy is what one event changed of what the bill has been paid, net of
// refunds and tips apart: a tender adds, a void or a refund takes away.
func paidBy(before, after order.State) money.Amount {
	if after.Totals.NetPaid == (money.Amount{}) {
		return money.Amount{}
	}
	if before.Totals.NetPaid == (money.Amount{}) {
		return after.Totals.NetPaid
	}
	return money.Amount{Minor: after.Totals.NetPaid.Minor - before.Totals.NetPaid.Minor, Currency: after.Totals.NetPaid.Currency}
}

// settle puts one order's part of the report's balance where it belongs
// (EC-6, ADR-549): a bill the report invoiced brings its cash rounding as
// the invoice printed it (ADR-550), and what was paid on it before the
// report and kept; one not invoiced by the report's end brings what the
// report took on it. What a bill invoiced before the report did in it, and
// anything after its invoice, is left to Other.
func (b *builder) settle(f flow) error {
	switch {
	case f.invoiced:
		b.add(&b.parts.Rounding, nonZero(f.rounding, b.zero))
		var earlier int64
		for _, v := range EarlierPaid(f.first, f.last) {
			earlier += v
		}
		b.add(&b.parts.TakenEarlier, money.Amount{Minor: earlier, Currency: b.zero.Currency})
	case !f.first.Invoiced && !f.last.Invoiced:
		for _, p := range f.paid {
			b.add(&b.parts.TakenOnOpen, nonZero(p, b.zero))
		}
	}
	return b.err
}

// event counts one of the shift's events.
func (b *builder) event(e order.Event, before, after order.State) error {
	switch p := e.Payload.(type) {
	case order.InvoiceIssued:
		return b.sale(p, after)
	case order.CreditNoteIssued:
		return b.credit(p)
	case order.InvoiceReprinted:
		b.r.Reprints++
	case order.LineVoided:
		return b.void(e, p, before)
	case order.LineComped:
		line, err := lineOf(before, p.LineID)
		if err != nil {
			return err
		}
		return b.tally(&b.r.Comps, line.Gross)
	case order.PaymentTendered:
		return b.tender(p)
	case order.PaymentVoided:
		t, err := tenderOf(before, p.PaymentID)
		if err != nil {
			return err
		}
		pay := b.payment(t.Method)
		b.add(&pay.Voided, t.Amount)
		tip := nonZero(t.Tip, b.zero)
		b.sub(&b.r.Tips, tip)
		if !tip.IsZero() {
			by := b.tipsOf(t.TenderedBy)
			by.Count--
			b.sub(&by.Amount, tip)
			if t.AuthorisedBy != 0 {
				b.r.TipsApproved.Count--
				b.sub(&b.r.TipsApproved.Amount, tip)
			}
		}
		return b.err
	case order.RefundIssued:
		t, err := tenderOf(before, p.AgainstPaymentID)
		if err != nil {
			return err
		}
		b.add(&b.payment(t.Method).Refunded, p.Amount)
		return b.tally(&b.r.Refunds, p.Amount)
	}
	return nil
}

func (b *builder) void(e order.Event, p order.LineVoided, before order.State) error {
	line, err := lineOf(before, p.LineID)
	if err != nil {
		return err
	}
	if p.ReasonCode != order.ReasonEnteredInError {
		return b.tally(&b.r.Voids, line.Gross)
	}
	t, ok := b.removed[e.ActorID]
	if !ok {
		t = &StaffTally{StaffID: e.ActorID, Tally: Tally{Amount: b.zero}}
		b.removed[e.ActorID] = t
	}
	return b.tally(&t.Tally, line.Gross)
}

func (b *builder) tender(p order.PaymentTendered) error {
	pay := b.payment(p.Method)
	pay.Count++
	b.add(&pay.Taken, p.Amount)
	tip := nonZero(p.Tip, b.zero)
	b.add(&b.r.Tips, tip)
	if !tip.IsZero() {
		by := b.tipsOf(p.TenderedBy)
		by.Count++
		b.add(&by.Amount, tip)
		if p.AuthorisedBy != 0 {
			b.r.TipsApproved.Count++
			b.add(&b.r.TipsApproved.Amount, tip)
		}
	}
	return b.err
}

// tipsOf is the tips tally of whoever took a payment.
func (b *builder) tipsOf(staffID int64) *StaffTally {
	t, ok := b.tips[staffID]
	if !ok {
		t = &StaffTally{StaffID: staffID, Tally: Tally{Amount: b.zero}}
		b.tips[staffID] = t
	}
	return t
}

// credit counts a credit note: sales reversed, and its tax off the tax lines.
func (b *builder) credit(p order.CreditNoteIssued) error {
	if err := b.tally(&b.r.CreditNotes, p.Total); err != nil {
		return err
	}
	for _, c := range p.Components {
		t := b.taxLine(c.Name, c.Rate)
		b.sub(&t.Taxable, c.Taxable)
		b.sub(&t.Amount, c.Amount)
	}
	return b.err
}

// sale counts a bill as it stood when its invoice was issued. Every
// heading is built from the same active lines, so each adds up to the
// same sales.
func (b *builder) sale(p order.InvoiceIssued, st order.State) error {
	b.invoices = append(b.invoices, p.InvoiceNo)
	bill := Group{Qty: 1, Gross: b.zero, Discounts: b.zero, Tax: b.zero, Total: b.zero}
	for _, l := range st.Lines {
		if l.Status == order.LineStatusActive {
			b.line(l, &bill)
		}
	}
	if b.err == nil && bill.Total != st.Totals.Total {
		return fmt.Errorf("%w: invoice %s's lines come to %s, its total is %s", ErrInconsistent, p.InvoiceNo, bill.Total, st.Totals.Total)
	}
	s := &b.r.Sales
	s.Bills++
	s.Covers += st.Covers
	b.add(&s.Gross, bill.Gross)
	b.add(&s.Discounts, bill.Discounts)
	b.add(&s.Taxable, st.Totals.Taxable)
	b.add(&s.Tax, bill.Tax)
	b.add(&s.Total, bill.Total)
	b.add(&b.r.Discounts.Amount, bill.Discounts)
	staff := strconv.FormatInt(st.OpenedBy, 10)
	for _, g := range []*Group{
		b.group(b.channels, string(st.Channel), string(st.Channel)),
		b.group(b.services, string(st.Service), string(st.Service)),
		b.group(b.staff, staff, staff),
	} {
		g.Qty++
		b.into(g, bill.Gross, bill.Discounts, bill.Tax, bill.Total)
	}
	for _, d := range st.Discounts {
		if !d.Value.IsZero() {
			b.r.Discounts.Count++
		}
	}
	for _, c := range st.TaxDetail.Components {
		t := b.taxLine(c.Name, c.Rate)
		b.add(&t.Taxable, c.Taxable)
		b.add(&t.Amount, c.Amount)
	}
	return b.err
}

// line counts an active line of an invoiced bill under its item and its
// category, and into the bill.
func (b *builder) line(l order.Line, bill *Group) {
	discount := b.zero
	b.add(&discount, l.Discount)
	b.add(&discount, l.OrderDiscount)
	cat, ok := b.in.Categories[l.ItemID]
	if !ok {
		cat = Uncategorised
	}
	item := strconv.FormatInt(l.ItemID, 10)
	for _, g := range []*Group{
		b.group(b.items, item, l.Name),
		b.group(b.categories, strconv.FormatInt(cat.ID, 10), cat.Name),
	} {
		g.Qty += l.Qty
		b.into(g, l.Gross, discount, l.Tax, l.Due)
	}
	b.into(bill, l.Gross, discount, l.Tax, l.Due)
}

func (b *builder) into(g *Group, gross, discount, tax, total money.Amount) {
	b.add(&g.Gross, gross)
	b.add(&g.Discounts, discount)
	b.add(&g.Tax, tax)
	b.add(&g.Total, total)
}

func lineOf(st order.State, id int64) (order.Line, error) {
	for _, l := range st.Lines {
		if l.ID == id {
			return l, nil
		}
	}
	return order.Line{}, fmt.Errorf("%w: no line %d", ErrInconsistent, id)
}

func tenderOf(st order.State, id int64) (order.Tender, error) {
	for _, t := range st.Tenders {
		if t.ID == id {
			return t, nil
		}
	}
	return order.Tender{}, fmt.Errorf("%w: no payment %d", ErrInconsistent, id)
}

// nonZero is a, or zero when a is the empty Amount an old tender carries
// for no tip.
func nonZero(a, zero money.Amount) money.Amount {
	if a == (money.Amount{}) {
		return zero
	}
	return a
}

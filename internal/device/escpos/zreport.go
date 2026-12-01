package escpos

import (
	"fmt"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
)

// ZReport is the end-of-day summary a shift close prints. Phase 09 works out
// the figures; this only lays them out, so every amount here is given, never
// summed. An X-report is the same with Final false: a look mid-shift that
// closes nothing. Its words are the screen's report's, figure for figure
// (ET-22, Phase 20 Task 45c).
type ZReport struct {
	Final    bool
	Copy     bool // printed again on request, not with the close
	Venue    string
	Device   string
	Number   int64     // the Z count, never reset; 0 for an X-report
	From, To time.Time // the shift, in the venue's zone
	By       string    // who closed it
	// TaxProfile and Registration are the venue's tax number as the report
	// was issued, printed under its name as a bill prints it ("GSTIN ...");
	// no line where there is none.
	TaxProfile   string
	Registration string

	// A correction names the report it corrects, and why (ADR-098).
	Corrects int64
	Reason   string
	// TradingDay is the day the shift is reported under, "2026-09-28".
	TradingDay string

	Bills        int64
	Guests       int64        // on those bills; no line where none were counted
	Gross        money.Amount // as priced, before discounts
	Discounts    money.Amount
	Net          money.Amount // Gross less Discounts
	Taxable      money.Amount
	Taxes        []ZTax
	Total        money.Amount  // what guests owed
	NetOfCredits *money.Amount // Total less the credit notes; nil to leave out
	Categories   []ZLine
	Channels     []ZLine
	Services     []ZLine // by how it was served: dine-in, takeaway, delivery
	Staff        []ZLine
	Items        []ZLine
	Tenders      []ZTender
	Tips         money.Amount
	// TipsBy is Tips by who took the payment; TipsApproved the tips over the
	// venue's ceiling a manager allowed, a line only where there were any.
	TipsBy       []ZLine
	TipsApproved ZCount
	Refunds      ZCount
	CreditNotes  ZCount
	Voids        ZCount
	Removed      ZCount // rung up by mistake and taken off, no manager
	Comps        ZCount
	Discounted   ZCount // how many discounts, and what they took off
	// Packing is how much of Gross was packing, on how many bills (ADR-632):
	// printed under Gross where there was any.
	Packing      ZCount
	FirstInvoice string
	LastInvoice  string
	Invoices     int64
	Reprints     int64
	// Balance is where payments and sales differ (EC-6, ADR-549), a line
	// for each part not zero; nil on a report issued before it was counted,
	// which prints its one Unbalanced figure as "Payments less sales".
	Balance    *ZBalance
	Unbalanced *money.Amount // payments less sales, when not zero
	// Carried is the orders still open at the close and what was still to
	// pay on them, which go on into the next shift; nil to leave out.
	Carried *ZCount
	// Restored is each time the venue was brought back from its backup
	// during the shift (ADR-691), said under the head.
	Restored  []ZRestored
	CashFloat *money.Amount // the drawer's make-up; nil to leave out
	CashIn    money.Amount
	CashOut   money.Amount
	// Moves is each cash in and out those two sum, in order (Phase 20 Task
	// 66), under CASH IN AND OUT; none on a report issued before they were
	// kept.
	Moves []ZMove
	// CashTaken is the cash tenders, bill and tip; CashVoided and
	// CashRefunded what went back out of them, a line only where not zero.
	CashTaken      money.Amount
	CashVoided     money.Amount
	CashRefunded   money.Amount
	CashExpected   money.Amount
	CashCounted    *money.Amount // nil until the blind count is entered
	CountedBy      string        // who counted it; "Counted" alone when not said
	CashDifference *money.Amount // counted less expected, from phase 09
	CashReason     string        // why the drawer was over or short
}

// ZBalance is a report's payments less its sales, by where it came from:
// Rounding plus OnOpen, less Earlier, plus Other.
type ZBalance struct {
	Rounding money.Amount // cash rounding on the bills invoiced
	OnOpen   money.Amount // taken on bills still open at the close
	Earlier  money.Amount // taken before the shift on bills invoiced in it
	Other    money.Amount // what is left: money on bills of other shifts, or reopened
}

// ZTax is one tax component over the shift.
type ZTax struct {
	Name   string
	Amount money.Amount
}

// ZTender is one payment method over the shift.
type ZTender struct {
	Method order.PaymentMethod
	Count  int64
	Amount money.Amount
}

// ZCount is how many of something, and what they came to.
type ZCount struct {
	Count  int64
	Amount money.Amount
}

// ZLine is one heading's line: a category, a channel, a staff member.
type ZLine struct {
	Name   string
	Count  int64
	Amount money.Amount
}

// Layout lays the report out for p and ends it with a full cut.
func (z ZReport) Layout(p Paper) ([]byte, error) {
	w := p.Columns
	b := New()
	z.header(b, w)

	section(b, "SALES", w)
	pair(b, "Bills", fmt.Sprint(z.Bills), w)
	if z.Guests > 0 {
		pair(b, "Guests", fmt.Sprint(z.Guests), w)
	}
	total(b, "Gross", z.Gross, w)
	if z.Packing.Count > 0 {
		total(b, fmt.Sprintf("Of which packing (%d)", z.Packing.Count), z.Packing.Amount, w)
	}
	if z.Discounted.Count > 0 {
		total(b, fmt.Sprintf("Discounts (%d)", z.Discounted.Count), negate(z.Discounts), w)
	} else {
		total(b, "Discounts", negate(z.Discounts), w)
	}
	total(b, "Net", z.Net, w)
	total(b, "Taxable value", z.Taxable, w)
	for _, t := range z.Taxes {
		total(b, t.Name, t.Amount, w)
	}
	b.Bold(true)
	total(b, "Total", z.Total, w)
	b.Bold(false)
	if z.NetOfCredits != nil {
		total(b, "Less credit notes", negate(z.CreditNotes.Amount), w)
		total(b, "Net sales", *z.NetOfCredits, w)
	}
	if z.Carried != nil {
		counted(b, "Open orders carried", *z.Carried, w)
	}
	lines(b, "BY CATEGORY", z.Categories, w)
	lines(b, "BY CHANNEL", z.Channels, w)
	lines(b, "BY HOW IT WAS SERVED", z.Services, w)
	lines(b, "BY STAFF", z.Staff, w)
	lines(b, "BY ITEM", z.Items, w)

	section(b, "PAYMENTS", w)
	for _, t := range z.Tenders {
		total(b, fmt.Sprintf("%s (%d)", methodWord(t.Method), t.Count), t.Amount, w)
	}
	total(b, "Tips, apart from sales", z.Tips, w)
	for _, t := range z.TipsBy {
		total(b, fmt.Sprintf("Tips on payments taken by %s (%d)", Printable(t.Name), t.Count), t.Amount, w)
	}
	if z.TipsApproved.Count > 0 {
		counted(b, "Of them, approved by a manager over the ceiling", z.TipsApproved, w)
	}
	balance(b, z, w)

	section(b, "EXCEPTIONS", w)
	counted(b, "Refunds", z.Refunds, w)
	if z.CreditNotes.Count > 0 {
		counted(b, "Credit notes", z.CreditNotes, w)
	}
	counted(b, "Voids", z.Voids, w)
	if z.Removed.Count > 0 {
		counted(b, "Removed in error", z.Removed, w)
	}
	counted(b, "Comps", z.Comps, w)
	pair(b, "Reprints", fmt.Sprint(z.Reprints), w)

	section(b, "INVOICES", w)
	pair(b, "Issued", fmt.Sprint(z.Invoices), w)
	if z.Invoices > 0 {
		pair(b, "First", z.FirstInvoice, w)
		pair(b, "Last", z.LastInvoice, w)
	}

	z.drawer(b, w)
	z.movesSection(b, w)
	b.Line(rule('=', w)).Feed(3)
	return b.Cut(false).Bytes()
}

// ZRestored is one restore during a shift, in the venue's time: what was
// sold after the backup was last written is not in the report.
type ZRestored struct {
	At      time.Time
	Written time.Time // when the backup was last written; zero where not known
	// InvoicesFrom and CreditsFrom are where each closed series' numbers
	// that may be on paper only begin; InvoicesEarlier and CreditsEarlier
	// the last of a year before, where they may run on from it too.
	InvoicesFrom, InvoicesEarlier string
	CreditsFrom, CreditsEarlier   string
}

// words is the restore said in full: when, what the report leaves out, and
// which numbers may be on paper only.
func (r ZRestored) words() string {
	written := "Sales after the backup was last written are not in this report, nor their cash in Expected."
	if !r.Written.IsZero() {
		written = fmt.Sprintf("Sales after the backup was last written, at %s, are not in this report, nor their cash in Expected.", stamp(r.Written))
	}
	var parts []string
	for _, p := range []struct{ many, from, earlier string }{
		{"bills", r.InvoicesFrom, r.InvoicesEarlier}, {"credit notes", r.CreditsFrom, r.CreditsEarlier},
	} {
		if p.from == "" {
			continue
		}
		s := p.many + " from " + p.from
		if p.earlier != "" {
			s = p.many + " after " + p.earlier + " or from " + p.from
		}
		parts = append(parts, s)
	}
	lost := "bills and credit notes printed before the restore"
	if len(parts) > 0 {
		lost = strings.Join(parts, " and ")
	}
	return fmt.Sprintf("At %s. %s %s%s may be on paper only: give them to the accountant.",
		stamp(r.At), written, strings.ToUpper(lost[:1]), lost[1:])
}

func (z ZReport) header(b *Builder, w int) {
	b.Align(Center).Bold(true).Size(2, 2)
	if z.Final {
		b.Line(fmt.Sprintf("Z-REPORT %d", z.Number))
	} else {
		b.Line("X-REPORT")
	}
	b.Size(1, 1).Line(Printable(z.Venue)).Bold(false)
	if z.Registration != "" {
		// A GSTIN fits any width; a number under "Reg." is the owner's to type.
		for _, s := range wrap(Printable(registrationLabel(z.TaxProfile)+" "+z.Registration), w) {
			b.Line(s)
		}
	}
	if !z.Final {
		b.Line("Not a close: nothing was reset")
	}
	if z.Copy {
		b.Bold(true).Line("COPY").Bold(false)
	}
	if z.Corrects > 0 {
		b.Bold(true).Line(fmt.Sprintf("CORRECTS Z-REPORT %d", z.Corrects)).Bold(false)
	}
	b.Align(Left).Feed(1)
	if z.Reason != "" {
		for _, s := range wrap(Printable(z.Reason), w) {
			b.Line(s)
		}
		b.Feed(1)
	}
	for _, r := range z.Restored {
		b.Bold(true).Line("RESTORED FROM THE BACKUP").Bold(false)
		for _, s := range wrap(Printable(r.words()), w) {
			b.Line(s)
		}
		b.Feed(1)
	}
	if z.TradingDay != "" {
		pair(b, "Trading day", z.TradingDay, w)
	}
	pair(b, "Till", z.Device, w)
	pair(b, "From", stamp(z.From), w)
	pair(b, "To", stamp(z.To), w)
	pair(b, "Closed by", z.By, w)
}

func (z ZReport) drawer(b *Builder, w int) {
	section(b, "CASH DRAWER", w)
	if z.CashFloat != nil {
		total(b, "Float", *z.CashFloat, w)
		total(b, "Cash in", z.CashIn, w)
		total(b, "Cash out", negate(z.CashOut), w)
		total(b, "Cash taken", z.CashTaken, w)
		if z.CashVoided.Minor != 0 {
			total(b, "Cash voided", negate(z.CashVoided), w)
		}
		if z.CashRefunded.Minor != 0 {
			total(b, "Cash refunded", negate(z.CashRefunded), w)
		}
	}
	b.Bold(true)
	total(b, "Expected", z.CashExpected, w)
	b.Bold(false)
	counted := "Counted"
	if z.CountedBy != "" {
		counted = "Counted by " + Printable(z.CountedBy)
	}
	if z.CashCounted != nil {
		total(b, counted, *z.CashCounted, w)
	} else {
		pair(b, "Counted", "not yet", w)
	}
	if z.CashDifference != nil {
		b.Bold(true)
		difference(b, *z.CashDifference, w)
		b.Bold(false)
	}
	if z.CashReason != "" {
		for _, s := range wrap("Why: "+Printable(z.CashReason), w) {
			b.Line(s)
		}
	}
}

// difference is the count against expected as the screen says it: "Short"
// or "Over" with the amount, or "Balanced" (ET-22).
func difference(b *Builder, d money.Amount, w int) {
	switch {
	case d.Minor < 0:
		total(b, "Short", negate(d), w)
	case d.Minor > 0:
		total(b, "Over", d, w)
	default:
		b.Line("Balanced")
	}
}

func lines(b *Builder, name string, ls []ZLine, w int) {
	if len(ls) == 0 {
		return
	}
	section(b, name, w)
	for _, l := range ls {
		total(b, fmt.Sprintf("%s (%d)", Printable(l.Name), l.Count), l.Amount, w)
	}
}

func section(b *Builder, name string, w int) {
	b.Line(rule('-', w)).Bold(true).Line(name).Bold(false)
}

func pair(b *Builder, label, value string, w int) {
	for _, s := range columns(label, value, w) {
		b.Line(s)
	}
}

func counted(b *Builder, label string, c ZCount, w int) {
	total(b, fmt.Sprintf("%s (%d)", label, c.Count), c.Amount, w)
}

func stamp(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("02/01/2006 15:04")
}

// balance prints where payments and sales differ, each part not zero on a
// line of its own, so a day that balances to the paisa reads so (EC-6,
// ADR-549); a report issued before the parts prints its one figure.
func balance(b *Builder, z ZReport, w int) {
	if z.Balance == nil {
		if z.Unbalanced != nil {
			total(b, "Payments less sales", *z.Unbalanced, w)
		}
		return
	}
	parts := []struct {
		label string
		a     money.Amount
	}{
		{"Cash rounding", z.Balance.Rounding},
		{"Taken on bills still open", z.Balance.OnOpen},
		{"Taken earlier, invoiced now", negate(z.Balance.Earlier)},
		{"Other difference", z.Balance.Other},
	}
	for _, p := range parts {
		if p.a.Minor != 0 {
			total(b, p.label, p.a, w)
		}
	}
}

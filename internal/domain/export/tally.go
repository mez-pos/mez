package export

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// tallyHeader is the voucher file's columns: one row per ledger entry,
// the rows of a voucher sharing its date, type and number, as TallyPrime's
// import from a spreadsheet maps them. A credit note's Reference is its
// invoice, and "Reference date", last (ADR-482), that invoice's date
// (Phase 20 Task 64), in the file's own Date form.
var tallyHeader = []string{"Date", "Voucher Type", "Voucher No", "Reference", "Ledger", "Debit", "Credit", "Reference date"}

// tallyDate is a date in the voucher file: 16-11-2026.
const tallyDate = "02-01-2006"

// customerCredit balances a credit note whose money did not all go back
// in this shift: what is left is owed to the guest.
const customerCredit = "Customer credit"

// roundOffLedger takes an invoice's cash rounding (ADR-482): a debit where
// the bill was rounded down, an expense; a credit where up, an income.
const roundOffLedger = "Round off"

// customerAdvances holds money taken on a bill before its invoice, until the
// invoice it pays (Phase 20 Task 65b): credited when it is taken on a bill
// still open at the shift's end, debited when the invoice in a later shift
// takes it as paid, or when it is voided.
const customerAdvances = "Customer advances"

// tally writes a Sales voucher per invoice and a Credit Note voucher per
// credit note. The payment ledgers are debited, the sales ledgers by rate
// and the tax ledgers by component and rate are credited, and an invoice's
// cash rounding goes to the round-off ledger; a credit note is the same
// reversed. After them, a voucher for each move of the day's sales
// (moveVouchers), so the payment ledgers come to the shift's payments.
// Every voucher balances, or the export fails.
func tally(in Input, docs []document, mv []move) (Table, error) {
	t := Table{Header: tallyHeader}
	for _, d := range docs {
		debits := d.Paid
		credits := salesLedgers(in.Currency, d.Detail)
		if d.RoundOff.Minor != 0 {
			credits = append(credits, entry{Name: roundOffLedger, Amount: d.RoundOff})
		}
		dr, cr := total(debits), total(credits)
		if dr != cr {
			if !d.Credit {
				return Table{}, fmt.Errorf("%w: invoice %s's payments come to %d, its sales, tax and round-off to %d", ErrExport, d.Number, dr, cr)
			}
			debits = append(debits, entry{Name: customerCredit, Amount: money.Amount{Minor: cr - dr, Currency: in.Currency}})
		}
		v := voucher{date: d.At.Format(tallyDate), kind: "Sales", number: d.Number}
		if d.Credit {
			v.kind, v.ref, v.refDate = "Credit Note", d.Against, dateOrBlank(d.AgainstAt, tallyDate)
		}
		for _, e := range debits {
			t.Rows = append(t.Rows, side(v, e, true))
		}
		for _, e := range credits {
			t.Rows = append(t.Rows, side(v, e, false))
		}
	}
	t.Rows = append(t.Rows, moveVouchers(in, mv)...)
	return t, nil
}

// moveVouchers books the money the documents' vouchers do not say, a
// voucher for each move row of the day's sales (ADR-550, 2; Phase 20 Task
// 65b), so the shift's payment ledgers come to its Z-report's payments by
// method and Round off to its cash rounding. The move's money is debited to
// the payment ledgers (a negative amount, a credit); against it, the
// round-off payments taken again moved (an Other row's), what it put into or
// took out of Customer advances, and the rest to Customer credit, the
// guest's account once a bill is invoiced: owed to them (a credit) or by
// them (a debit). Each balances by construction.
//
// Its type is what it did with money (moveKind); its number the Z-report's,
// its place among the file's moves, the bill and the move (moveNumber); its
// reference the invoice it is about and that invoice's date, as a credit
// note's.
func moveVouchers(in Input, mv []move) [][]string {
	var rows [][]string
	for i, m := range mv {
		net := total(m.Paid)
		credits := []entry{}
		if m.RoundOff.Minor != 0 {
			credits = append(credits, entry{Name: roundOffLedger, Amount: m.RoundOff})
		}
		if m.Advance.Minor != 0 {
			credits = append(credits, entry{Name: customerAdvances, Amount: m.Advance})
		}
		if rest := net - m.RoundOff.Minor - m.Advance.Minor; rest != 0 {
			credits = append(credits, entry{Name: customerCredit, Amount: money.Amount{Minor: rest, Currency: in.Currency}})
		}
		v := voucher{date: m.At.Format(tallyDate), kind: moveKind(m.Paid, len(credits) > 0), number: moveNumber(in.ZReport, i+1, m),
			ref: m.Against, refDate: dateOrBlank(m.AgainstAt, tallyDate)}
		for _, e := range m.Paid {
			rows = append(rows, side(v, e, true))
		}
		for _, e := range credits {
			rows = append(rows, side(v, e, false))
		}
	}
	return rows
}

// moveKind is a move voucher's type, by what it did with money: Receipt
// where more came in than went out, Payment where more went out, Contra
// where it only moved between methods (a card voided and the same taken in
// cash), and Journal where no money moved (a ledger beside the payments
// moved alone).
func moveKind(paid []entry, others bool) string {
	switch net := total(paid); {
	case len(paid) == 0:
		return "Journal"
	case net > 0:
		return "Receipt"
	case net < 0:
		return "Payment"
	case others:
		return "Journal"
	}
	return "Contra"
}

// moveWords are the move kinds as a voucher number says them, after the
// bill's number: "Z2-1 #0042 open".
var moveWords = map[string]string{MoveOpen: "open", MoveEarlier: "earlier", MoveOther: "other"}

// moveNumber is the number of the file's nth move voucher: the Z-report the
// shift closed with and n, which no other voucher in the venue's files has
// (a daily number comes round again each day, and one bill can move money
// in two shifts), then the bill as the day's sales name it, by its daily
// number or, from before them, its invoice, and the move: "Z2-1 #0042 open".
func moveNumber(z int64, n int, m move) string {
	ref := m.Number
	if ref == "" {
		ref = m.Against
	}
	return strings.Join(strings.Fields(fmt.Sprintf("Z%d-%d %s %s", z, n, ref, moveWords[m.Kind])), " ")
}

// salesLedgers is a document's credit side: its value by rate, then its
// tax by component and rate, in the order they first appear.
func salesLedgers(currency string, detail tax.TaxResult) []entry {
	var names []string
	sums := map[string]int64{}
	add := func(name string, v int64) {
		if _, ok := sums[name]; !ok {
			names = append(names, name)
		}
		sums[name] += v
	}
	for _, lt := range detail.Lines {
		switch {
		case lt.Rate == 0 && len(lt.Components) == 0 && lt.Tax.IsZero() && detail.Profile == "":
			add("Sales", lt.Taxable.Minor)
		case len(lt.Components) == 0:
			add("Sales, exempt", lt.Taxable.Minor)
		default:
			add("Sales @ "+rateText(lt.Rate), lt.Taxable.Minor)
		}
	}
	for _, lt := range detail.Lines {
		for _, c := range lt.Components {
			add(strings.ToUpper(c.Name)+" @ "+rateText(c.Rate), c.Amount.Minor)
		}
	}
	out := make([]entry, 0, len(names))
	for _, n := range names {
		if sums[n] != 0 {
			out = append(out, entry{Name: n, Amount: money.Amount{Minor: sums[n], Currency: currency}})
		}
	}
	return out
}

// voucher is what every ledger row of one voucher repeats: its date, type
// and number, and a credit note's invoice and that invoice's date.
type voucher struct {
	date, kind, number, ref, refDate string
}

// side is a ledger row. A negative amount belongs on the other side.
func side(v voucher, e entry, debit bool) []string {
	amount := e.Amount
	if amount.Minor < 0 {
		amount, debit = neg(amount), !debit
	}
	row := []string{v.date, v.kind, v.number, v.ref, e.Name, "", "", v.refDate}
	if debit {
		row[5] = Decimal(amount)
	} else {
		row[6] = Decimal(amount)
	}
	return row
}

func total(es []entry) int64 {
	var sum int64
	for _, e := range es {
		sum += e.Amount.Minor
	}
	return sum
}

// salesHeader is the day's sales: one row per invoice or credit note, and
// after an order's documents a row for its money in the shift they do not
// say (a move, ADR-550). The round-off and then the packing are last, each
// added after the others (ADR-482, ADR-632), so a sheet that reads the
// columns by place still finds them. Packing is how much of an invoice's
// Gross was packing: inside it already, and added to nothing. After them
// come the buyer's columns (salesHeaderFor).
var salesHeader = []string{
	"Date", "Time", "Type", "Number", "Against", "Channel", "Opened by",
	"Gross", "Discounts", "Taxable", "Tax", "Total", "Cash", "Card", "UPI", "Other", "Round off", "Packing",
}

// salesHeaderFor is the day's sales' headings: salesHeader, then the
// buyer's (buyerHeader), after Packing (ADR-633, 9; ADR-640), then
// "Against date", last of all (Phase 20 Task 64): the date of the invoice
// in Against, which a credit note must give (CGST Rule 53 (1A)(g)).
func salesHeaderFor(label string) []string {
	h := append(slices.Clone(salesHeader), buyerHeader(label)...)
	return append(h, againstDateHeader)
}

// buyerHeader is the day's sales' buyer columns: "Buyer", and the buyer's
// registration under label ("Buyer GSTIN") where there is one (buyerLabel:
// none under no tax and US sales tax, where a buyer is a name).
func buyerHeader(label string) []string {
	if label == "" {
		return []string{"Buyer"}
	}
	return []string{"Buyer", "Buyer " + label}
}

// againstDateHeader is the day's sales' last column: the date of the
// invoice its Against names, in the file's own Date form.
const againstDateHeader = "Against date"

// fileDate is a date in the day's sales and the register: 2026-11-16.
const fileDate = "2006-01-02"

// dateOrBlank is at in layout, or "" for the zero time.
func dateOrBlank(at time.Time, layout string) string {
	if at.IsZero() {
		return ""
	}
	return at.Format(layout)
}

// sales writes the day's sales. A credit note's figures are negative, and
// its gross and discounts are blank: it credits value, not items as priced.
// Total is before cash rounding, so taxable and tax make it; total and
// round-off make what was paid. A move row has its sales columns blank and
// its payments filled, so the payment columns add up to the shift's
// payments and the Total column still to its sales (ADR-550). An invoice's
// row and a credit note's say who the document is to, from its own event;
// label is what a buyer's registration is called here, or "" for none.
func sales(docs []document, mv []move, who names, label string) Table {
	t := Table{Header: salesHeaderFor(label)}
	buyerCells := len(buyerHeader(label))
	next := 0 // the first move not yet written
	moves := func(upTo int) {
		for next < len(mv) && mv[next].order <= upTo {
			t.Rows = append(t.Rows, moveRow(mv[next], who, buyerCells))
			next++
		}
	}
	for _, d := range docs {
		moves(d.order - 1) // the moves of the orders before this one
		st := d.State
		row := []string{
			d.At.Format("2006-01-02"), d.At.Format("15:04"), "Invoice", d.Number, d.Against,
			string(st.Channel), who.of(st.OpenedBy), "", "",
			Decimal(d.Detail.Taxable), Decimal(d.Detail.Tax), Decimal(d.Detail.Total),
		}
		if d.Credit {
			row[2] = "Credit note"
		} else {
			var gross, discounts int64
			for _, l := range st.Lines {
				if l.Status == order.LineStatusActive {
					gross += l.Gross.Minor
					discounts += l.Discount.Minor + l.OrderDiscount.Minor
				}
			}
			row[7] = Decimal(money.Amount{Minor: gross, Currency: d.Detail.Total.Currency})
			row[8] = Decimal(money.Amount{Minor: discounts, Currency: d.Detail.Total.Currency})
		}
		for _, ml := range methodLedgers {
			cell := ""
			for _, e := range d.Paid {
				if e.Name == ml.name {
					cell = Decimal(e.Amount)
				}
			}
			row = append(row, cell)
		}
		roundOff := ""
		if d.RoundOff.Minor != 0 {
			roundOff = Decimal(d.RoundOff)
		}
		// An invoice's alone: a credit note credits value, not items as priced.
		packing := ""
		if !d.Credit && st.Totals.Packing.Minor > 0 {
			packing = Decimal(st.Totals.Packing)
		}
		row = append(row, roundOff, packing)
		// Who it is to, typed by a person: text to a spreadsheet, never a formula.
		buyer := make([]string, buyerCells)
		if d.Buyer != nil {
			buyer[0] = Text(d.Buyer.Name)
			if buyerCells > 1 {
				buyer[1] = Text(d.Buyer.Registration)
			}
		}
		row = append(row, buyer...)
		t.Rows = append(t.Rows, append(row, dateOrBlank(d.AgainstAt, fileDate)))
	}
	moves(int(^uint(0) >> 1))
	return t
}

// moveRow is a move as a row of the day's sales: its date, kind, order and
// invoice, who opened the bill, blank sales columns, the money by method,
// the round-off payments taken again moved where they did (Phase 20 Task
// 65b), no packing or buyer (buyerCells empty cells for those), and last its
// invoice's date.
func moveRow(m move, who names, buyerCells int) []string {
	st := m.State
	row := []string{
		m.At.Format("2006-01-02"), m.At.Format("15:04"), m.Kind, m.Number, m.Against,
		string(st.Channel), who.of(st.OpenedBy), "", "", "", "", "",
	}
	for _, ml := range methodLedgers {
		cell := ""
		for _, e := range m.Paid {
			if e.Name == ml.name {
				cell = Decimal(e.Amount)
			}
		}
		row = append(row, cell)
	}
	roundOff := ""
	if m.RoundOff.Minor != 0 {
		roundOff = Decimal(m.RoundOff)
	}
	row = append(append(row, roundOff, ""), make([]string, buyerCells)...)
	return append(row, dateOrBlank(m.AgainstAt, fileDate))
}

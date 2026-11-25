package export

import (
	"fmt"
	"slices"
	"strings"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// tallyHeader is the voucher file's columns: one row per ledger entry,
// the rows of a voucher sharing its date, type and number, as TallyPrime's
// import from a spreadsheet maps them.
var tallyHeader = []string{"Date", "Voucher Type", "Voucher No", "Reference", "Ledger", "Debit", "Credit"}

// customerCredit balances a credit note whose money did not all go back
// in this shift: what is left is owed to the guest.
const customerCredit = "Customer credit"

// roundOffLedger takes an invoice's cash rounding (ADR-482): a debit where
// the bill was rounded down, an expense; a credit where up, an income.
const roundOffLedger = "Round off"

// tally writes a Sales voucher per invoice and a Credit Note voucher per
// credit note. The payment ledgers are debited, the sales ledgers by rate
// and the tax ledgers by component and rate are credited, and an invoice's
// cash rounding goes to the round-off ledger; a credit note is the same
// reversed. Every voucher balances, or the export fails.
func tally(in Input, docs []document) (Table, error) {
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
		kind, ref := "Sales", ""
		if d.Credit {
			kind, ref = "Credit Note", d.Against
		}
		date := d.At.Format("02-01-2006")
		for _, e := range debits {
			t.Rows = append(t.Rows, side(date, kind, d.Number, ref, e, true))
		}
		for _, e := range credits {
			t.Rows = append(t.Rows, side(date, kind, d.Number, ref, e, false))
		}
	}
	return t, nil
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

// side is a ledger row. A negative amount belongs on the other side.
func side(date, kind, number, ref string, e entry, debit bool) []string {
	amount := e.Amount
	if amount.Minor < 0 {
		amount, debit = neg(amount), !debit
	}
	row := []string{date, kind, number, ref, e.Name, "", ""}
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

// salesHeaderFor is the day's sales' headings: salesHeader, then "Buyer",
// and the buyer's registration under label ("Buyer GSTIN") where there is
// one (buyerLabel: none under no tax and US sales tax, where a buyer is a
// name). Last, after Packing (ADR-633, 9; ADR-640).
func salesHeaderFor(label string) []string {
	h := append(slices.Clone(salesHeader), "Buyer")
	if label != "" {
		h = append(h, "Buyer "+label)
	}
	return h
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
	buyerCells := len(t.Header) - len(salesHeader)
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
		t.Rows = append(t.Rows, append(row, buyer...))
	}
	moves(int(^uint(0) >> 1))
	return t
}

// moveRow is a move as a row of the day's sales: its date, kind, order and
// invoice, who opened the bill, blank sales columns, the money by method,
// and no round-off, packing or buyer (buyerCells empty cells for those).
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
	return append(append(row, "", ""), make([]string, buyerCells)...)
}

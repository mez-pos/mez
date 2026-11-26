package export

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// ErrNotGST is a GST return's summary asked of a venue not registered for
// regular GST: a composition dealer files no GSTR-1, and a venue outside
// India has no such return.
var ErrNotGST = errors.New("export: a GSTR-1 summary is for a venue under regular GST")

// The supplies a summary keeps apart: GSTR-1's Table 12 has one tab for
// sales to registered buyers and one for the rest (from 2025).
const (
	supplyB2B = "B2B"
	supplyB2C = "B2C"
)

// hsnKey is one row of the summary: who was supplied, the code and the rate.
type hsnKey struct {
	supply, hsn string
	rate        int64 // the rate's basis points, to sort by
	rateText    string
}

// hsnSum is a row's figures, in minor units, and its quantity in units.
type hsnSum struct {
	qty                                    int64
	value, taxable, igst, cgst, sgst, cess int64
}

// HSNSummary is GSTR-1's Table 12 over the input's window (Phase 20 Task
// 40a, ADR-680): the month's invoices and credit notes, net, by who was
// supplied (B2B where the document names a buyer's registration, B2C
// otherwise), HSN or SAC, and rate. A SAC (99...) is a service, its unit
// "NA" and no quantity; anything else is counted in units, "NOS". The
// description is left for the portal, which fills it from the code.
func HSNSummary(in Input) (Table, error) {
	if in.TaxProfile != tax.CodeGST {
		return Table{}, fmt.Errorf("%w: %q", ErrNotGST, in.TaxProfile)
	}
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
	sums := map[hsnKey]*hsnSum{}
	for _, d := range docs {
		supply := supplyB2C
		if d.Buyer != nil && strings.TrimSpace(d.Buyer.Registration) != "" {
			supply = supplyB2B
		}
		for _, lt := range d.Detail.Lines {
			k := hsnKey{supply: supply, hsn: lt.HSN, rate: int64(lt.Rate), rateText: rateText(lt.Rate)}
			s, ok := sums[k]
			if !ok {
				s = &hsnSum{}
				sums[k] = s
			}
			s.qty += d.qtyOf(lt.LineID)
			s.value += lt.Total.Minor
			s.taxable += lt.Taxable.Minor
			for _, c := range lt.Components {
				switch strings.ToUpper(c.Name) {
				case "IGST":
					s.igst += c.Amount.Minor
				case "CGST":
					s.cgst += c.Amount.Minor
				case "SGST", "UTGST":
					s.sgst += c.Amount.Minor
				case "CESS":
					s.cess += c.Amount.Minor
				}
			}
		}
	}
	keys := make([]hsnKey, 0, len(sums))
	for k := range sums {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b hsnKey) int {
		return cmp.Or(cmp.Compare(a.supply, b.supply), cmp.Compare(a.hsn, b.hsn), cmp.Compare(a.rate, b.rate))
	})
	t := Table{Header: []string{
		"Supplies to", "HSN/SAC", "Description", "UQC", "Total quantity", "Total value", "Rate", "Taxable value",
		"Integrated tax", "Central tax", "State/UT tax", "Cess",
	}, Rows: [][]string{}}
	amount := func(minor int64) string { return Decimal(money.Amount{Minor: minor, Currency: in.Currency}) }
	for _, k := range keys {
		s := sums[k]
		uqc, qty := "NOS", strconv.FormatInt(s.qty, 10)
		if strings.HasPrefix(k.hsn, "99") {
			uqc, qty = "NA", "0"
		}
		// An exempt line may have no code: said so, for the accountant to
		// find, never a blank the portal refuses without a word.
		code := Text(k.hsn)
		if strings.TrimSpace(k.hsn) == "" {
			code = "Not set"
		}
		t.Rows = append(t.Rows, []string{
			k.supply, code, "", uqc, qty, amount(s.value), k.rateText, amount(s.taxable),
			amount(s.igst), amount(s.cgst), amount(s.sgst), amount(s.cess),
		})
	}
	return t, nil
}

// qtyOf is how many of a line a document is for: an invoice's line as the
// bill had it, a credit note's as it credited, taken off.
func (d document) qtyOf(lineID int64) int64 {
	if d.Credit {
		return -d.CreditQty[lineID]
	}
	for _, l := range d.State.Lines {
		if l.ID == lineID {
			return l.Qty
		}
	}
	return 0
}

package export

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// b2cKey is one row of the B2C summary: where it was supplied and the rate.
type b2cKey struct {
	place    string
	rate     int64 // basis points, to sort by
	rateText string
}

// B2CSummary is GSTR-1's Table 7 over the input's window (Phase 20 Task
// 40b, ADR-681): sales to buyers with no GSTIN, net of their credit notes,
// by place of supply and rate. Type "OE" (not through an e-commerce
// operator), the place as "29-Karnataka", and the taxes beside the taxable
// value for the accountant to check against. A document naming a buyer's
// registration is B2B and not here; a line at 0%, or exempt, is nil-rated,
// GSTR-1's Table 8, and not here either. An order through a delivery app is
// taxed in its operator's hands (section 9(5)) and reported apart, not here.
// A restaurant supplies where it serves, so its place is its own state:
// there is no B2C large (Table 5) to keep apart.
func B2CSummary(in Input) (Table, error) {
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
	sums := map[b2cKey]*hsnSum{}
	for _, d := range docs {
		if d.Buyer != nil && strings.TrimSpace(d.Buyer.Registration) != "" {
			continue
		}
		if d.State.Channel == order.ChannelAggregator {
			continue
		}
		place := tax.PlaceOfSupply(placeOf(d, in))
		for _, lt := range d.Detail.Lines {
			if lt.Rate == 0 || len(lt.Components) == 0 {
				continue
			}
			k := b2cKey{place: place, rate: int64(lt.Rate), rateText: rateText(lt.Rate)}
			s, ok := sums[k]
			if !ok {
				s = &hsnSum{}
				sums[k] = s
			}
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
	keys := make([]b2cKey, 0, len(sums))
	for k := range sums {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b b2cKey) int { return cmp.Or(cmp.Compare(a.place, b.place), cmp.Compare(a.rate, b.rate)) })
	t := Table{
		Header: []string{"Type", "Place of supply", "Rate", "Taxable value", "Integrated tax", "Central tax", "State/UT tax", "Cess", "E-commerce GSTIN"},
		Rows:   [][]string{},
	}
	amount := func(minor int64) string { return Decimal(money.Amount{Minor: minor, Currency: in.Currency}) }
	for _, k := range keys {
		s := sums[k]
		t.Rows = append(t.Rows, []string{
			"OE", Text(k.place), k.rateText, amount(s.taxable), amount(s.igst), amount(s.cgst), amount(s.sgst), amount(s.cess), "",
		})
	}
	return t, nil
}

// placeOf is where a document supplied, as its bill recorded when it opened
// (ADR-374): the place of supply named there, else the venue's state then,
// so a venue that moves state later does not move last month's bills. A bill
// opened before the snapshot was kept is the venue's state now.
func placeOf(d document, in Input) string {
	if t := d.State.Taxes; t != nil {
		if t.PlaceOfSupply != "" {
			return t.PlaceOfSupply
		}
		if t.StateCode != "" {
			return t.StateCode
		}
	}
	return in.Taxes.Venue.StateCode
}

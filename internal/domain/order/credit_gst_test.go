package order

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/mez-pos/mez/internal/domain/tax"
)

// CGST equals SGST on every credit note (Phase 20 Task 3, EC-2, ADR-545).
// An invoice works each component out from the same base at half the rate,
// so the two are equal line by line; a credit note must reverse them the
// same way, or its rate-wise summary, the tax register and the Tally file
// say CGST and SGST differ by a paisa or three.

// dish18 is a line at 18% GST, as a bar's drinks are.
func dish18(name string, qty, unitMinor int64) LineAdded {
	l := dish(name, qty, unitMinor)
	l.TaxRate = 18000
	return l
}

// gstBills are bills that make odd paise: GST outside the price and inside
// it, two rates, an odd unit price and an order discount.
func gstBills() map[string]struct {
	taxes Taxes
	bill  []Payload
} {
	exclusive := []Payload{opened(),
		dish("Masala dosa", 3, 12000), dish("Idli", 3, 1001), dish18("Mojito", 2, 23900), dish("Filter coffee", 1, 4000),
		pct(ScopeOrder, 0, 750)}
	inclusive := []Payload{opened(),
		dish("Paneer tikka", 2, 31900), dish18("Cold coffee", 3, 18900), dish("Gulab jamun", 1, 9900), dish18("Lime soda", 1, 9000)}
	// Goods at their MRP, 18% inside, beside dishes and a drink taxed on top
	// at the same 18% (ADR-683); as large as the others, for the parts the
	// tests credit.
	mrpBeside := []Payload{opened(),
		dish("Masala dosa", 4, 12000), mrp("Water 1l", 6, 2000), dish18("Mojito", 2, 23900), mrp("Juice", 3, 3500),
		pct(ScopeOrder, 0, 500)}
	out := map[string]struct {
		taxes Taxes
		bill  []Payload
	}{}
	for name, b := range map[string]struct {
		taxes Taxes
		bill  []Payload
	}{
		"exclusive, two rates, 7.5% off": {gstCafe(tax.Exclusive), exclusive},
		"inclusive, two rates":           {gstCafe(tax.Inclusive), inclusive},
		"exclusive, MRP goods beside":    {gstCafe(tax.Exclusive), mrpBeside},
	} {
		s, err := Project(stream(b.bill...), b.taxes)
		if err != nil {
			panic(err)
		}
		bill := append(append([]Payload{}, b.bill...), pay(PaymentCard, s.Totals.Total.Minor), invoiceNo("NF/26-27/000001"), closed)
		out[name] = struct {
			taxes Taxes
			bill  []Payload
		}{b.taxes, bill}
	}
	return out
}

// evenGST fails the test where a credit plan's CGST and SGST differ, on any
// line or in its rate-wise summary.
func evenGST(t *testing.T, what string, p CreditPlan) {
	t.Helper()
	for _, l := range p.Lines {
		if l.Tax.Minor > 0 && len(l.Components) == 0 {
			t.Fatalf("%s: line %d carries tax %d with no components", what, l.LineID, l.Tax.Minor)
		}
		if l.Taxable.Minor < 0 {
			t.Fatalf("%s: line %d carries tax %d on a credit of %d", what, l.LineID, l.Tax.Minor, l.Amount.Minor)
		}
		byRate := map[tax.Rate][]int64{}
		for _, c := range l.Components {
			byRate[c.Rate] = append(byRate[c.Rate], c.Amount.Minor)
		}
		for rate, amounts := range byRate {
			if len(amounts) == 2 && amounts[0] != amounts[1] {
				t.Fatalf("%s: line %d at %d: CGST %d, SGST %d", what, l.LineID, rate, amounts[0], amounts[1])
			}
		}
	}
	byRate := map[tax.Rate]map[string]int64{}
	for _, c := range p.Components {
		if byRate[c.Rate] == nil {
			byRate[c.Rate] = map[string]int64{}
		}
		byRate[c.Rate][c.Name] = c.Amount.Minor
	}
	for rate, by := range byRate {
		if by["CGST"] != by["SGST"] {
			t.Fatalf("%s: the summary at %d: CGST %d, SGST %d", what, rate, by["CGST"], by["SGST"])
		}
	}
}

// TestAnAmountCreditSplitsGSTEvenly: the audit's amounts, and then every
// amount a bill can be credited, each a credit note whose CGST is its SGST.
func TestAnAmountCreditSplitsGSTEvenly(t *testing.T) {
	audit := []int64{6333, 4000, 50287, 9333, 41666, 20000, 1, 333}
	for name, b := range gstBills() {
		t.Run(name, func(t *testing.T) {
			s := projectTaxed(t, b.taxes, b.bill...)
			for _, a := range audit {
				if a > s.Totals.Total.Minor {
					continue
				}
				evenGST(t, name, plan(t, s, amountOf(a)))
			}
			for a := int64(1); a <= s.Totals.Total.Minor; a++ {
				p, err := PlanCredit(s, amountOf(a))
				if err != nil {
					t.Fatalf("a credit of %d: %v", a, err)
				}
				evenGST(t, name, p)
			}
		})
	}
}

// TestCreditsInPartsComeToTheInvoice: credited in uneven parts, by amount
// and by units, each part even and all of them together the invoice's tax,
// component by component, to the paisa.
func TestCreditsInPartsComeToTheInvoice(t *testing.T) {
	for name, b := range gstBills() {
		t.Run(name, func(t *testing.T) {
			events := append([]Payload{}, b.bill...)
			s := projectTaxed(t, b.taxes, events...)
			var payment int64
			for _, tn := range s.Tenders {
				payment = tn.ID
			}
			parts := []CreditRequest{amountOf(50287), units(2, 1), amountOf(6333), amountOf(4000)}
			for i, req := range parts {
				p := plan(t, s, req)
				evenGST(t, name, p)
				events = append(events, note(p, "CN/26-27/00000"+string(rune('1'+i))), refund(payment, p.Total.Minor))
				s = projectTaxed(t, b.taxes, events...)
			}
			rest := s.Totals.Total.Minor - s.Totals.Credited.Minor
			last := plan(t, s, amountOf(rest))
			evenGST(t, name, last)
			events = append(events, note(last, "CN/26-27/000009"), refund(payment, last.Total.Minor))
			s = projectTaxed(t, b.taxes, events...)

			credited := map[string]int64{}
			for _, cr := range s.Credits {
				for _, l := range cr.Lines {
					for _, c := range l.Components {
						credited[c.Name+"@"+c.Rate.String()] += c.Amount.Minor
					}
				}
			}
			invoiced := map[string]int64{}
			for _, l := range s.TaxDetail.Lines {
				for _, c := range l.Components {
					invoiced[c.Name+"@"+c.Rate.String()] += c.Amount.Minor
				}
			}
			for k, v := range invoiced {
				if credited[k] != v {
					t.Errorf("%s: credited %d, invoiced %d", k, credited[k], v)
				}
			}
			if s.Totals.Credited != s.Totals.Total || !s.Totals.BalanceDue.IsZero() {
				t.Errorf("credited %d of %d, balance %d", s.Totals.Credited.Minor, s.Totals.Total.Minor, s.Totals.BalanceDue.Minor)
			}
		})
	}
}

// TestHalfALineByUnits: one of two mojitos, whose CGST and SGST are each an
// odd number of paise, credits half of each, rounded alike, so the note's
// tax is even and the other half takes what is left.
func TestHalfALineByUnits(t *testing.T) {
	bill := []Payload{opened(), dish18("Mojito", 2, 23950), pay(PaymentCard, 56522), invoiceNo("NF/26-27/000001"), closed}
	s := projectTaxed(t, gstCafe(tax.Exclusive), bill...)
	if c := s.TaxDetail.Lines[0].Components; len(c) != 2 || c[0].Amount.Minor%2 == 0 {
		t.Fatalf("the test wants odd components: %+v", c)
	}
	one := plan(t, s, units(2, 1))
	evenGST(t, "one of two", one)
	card := s.Tenders[0].ID
	rest := plan(t, projectTaxed(t, gstCafe(tax.Exclusive), append(bill, note(one, "CN/26-27/000001"), refund(card, one.Total.Minor))...), units(2, 1))
	if one.Tax.Minor+rest.Tax.Minor != s.Lines[0].Tax.Minor || one.Total.Minor+rest.Total.Minor != s.Lines[0].Due.Minor {
		t.Errorf("the two halves: tax %d + %d of %d, total %d + %d of %d",
			one.Tax.Minor, rest.Tax.Minor, s.Lines[0].Tax.Minor, one.Total.Minor, rest.Total.Minor, s.Lines[0].Due.Minor)
	}
}

// creditsLeft holds what a bill has left to credit to the rules every
// credit must keep: no line left with more tax than value (or the rest of
// the bill could never be credited), and nothing below zero.
func creditsLeft(t *testing.T, what string, s State) {
	t.Helper()
	for _, l := range s.Lines {
		if l.Status != LineStatusActive {
			continue
		}
		lf, err := leftOn(s, l.ID)
		if err != nil {
			t.Fatal(err)
		}
		if lf.tax.Minor > lf.amount.Minor || lf.tax.Minor < 0 || lf.amount.Minor < 0 {
			t.Fatalf("%s: line %d left with %d of value and %d of tax", what, l.ID, lf.amount.Minor, lf.tax.Minor)
		}
		for _, c := range lf.components {
			if c.Amount.Minor < 0 {
				t.Fatalf("%s: line %d left with %s %d", what, l.ID, c.Name, c.Amount.Minor)
			}
		}
	}
}

// creditAll credits a bill in the order given, then the rest by amount,
// holding every note and what is left after it, and the whole to the
// invoice's components exactly. A request the planner refuses as more than
// is left (a random order can ask for units already credited by amount) is
// dropped when skip is set, and fails the test when not.
func creditAll(t *testing.T, what string, taxes Taxes, bill []Payload, reqs []CreditRequest, skip bool) {
	t.Helper()
	events := append([]Payload{}, bill...)
	s := projectTaxed(t, taxes, events...)
	card := s.Tenders[0].ID
	n := 0
	step := func(req CreditRequest) {
		p, err := PlanCredit(s, req)
		if skip && errors.Is(err, ErrOverCredit) {
			return
		}
		if err != nil {
			t.Fatalf("%s: note %d, %+v: %v", what, n+1, req, err)
		}
		evenGST(t, fmt.Sprintf("%s, note %d", what, n+1), p)
		n++
		events = append(events, note(p, fmt.Sprintf("CN/26-27/%06d", n)), refund(card, p.Total.Minor))
		s = projectTaxed(t, taxes, events...)
		creditsLeft(t, fmt.Sprintf("%s, after note %d", what, n), s)
	}
	for _, req := range reqs {
		step(req)
	}
	if rest := s.Totals.Total.Minor - s.Totals.Credited.Minor; rest > 0 {
		step(amountOf(rest))
	}
	credited, invoiced := map[string]int64{}, map[string]int64{}
	for _, cr := range s.Credits {
		for _, l := range cr.Lines {
			for _, c := range l.Components {
				credited[c.Name+"@"+c.Rate.String()] += c.Amount.Minor
			}
		}
	}
	for _, l := range s.TaxDetail.Lines {
		for _, c := range l.Components {
			invoiced[c.Name+"@"+c.Rate.String()] += c.Amount.Minor
		}
	}
	for k, v := range invoiced {
		if credited[k] != v {
			t.Fatalf("%s: %s credited %d, invoiced %d", what, k, credited[k], v)
		}
	}
	if s.Totals.Credited != s.Totals.Total || !s.Totals.BalanceDue.IsZero() {
		t.Fatalf("%s: credited %d of %d, balance %d", what, s.Totals.Credited.Minor, s.Totals.Total.Minor, s.Totals.BalanceDue.Minor)
	}
}

// paidBill invoices and closes a bill paid by card.
func paidBill(taxes Taxes, lines ...Payload) []Payload {
	bill := append([]Payload{opened()}, lines...)
	s, err := Project(stream(bill...), taxes)
	if err != nil {
		panic(err)
	}
	return append(bill, pay(PaymentCard, s.Totals.Total.Minor), invoiceNo("NF/26-27/000001"), closed)
}

// TestAmountThenUnitsThenTheRest is a review's case: inside tax, most of
// the bill by amount, then a unit of the first line, then the rest. Taxed
// by units from the line as invoiced and by amount from what was left, the
// first line was left with a paisa of value and two of tax, and the rest
// of the bill could not be credited at all ("a credit of 1 carries tax 2").
func TestAmountThenUnitsThenTheRest(t *testing.T) {
	bill := paidBill(gstCafe(tax.Inclusive), dish18("X", 4, 8897), dish18("Y", 3, 2078))
	creditAll(t, "amount, a unit, the rest", gstCafe(tax.Inclusive), bill, []CreditRequest{amountOf(31365), units(2, 1), amountOf(1560)}, false)
}

// TestCreditsInAnyOrder: bills that make odd paise, credited in seeded
// orders of units and amounts mixed, each note even, no line ever left
// with more tax than value, and every bill credited to the invoice's
// components exactly in the end.
func TestCreditsInAnyOrder(t *testing.T) {
	cola := dish("Cola", 3, 4999)
	cola.TaxRate = 28000
	bills := map[string]struct {
		taxes Taxes
		bill  []Payload
	}{
		"inside tax, 18% and 5%": {gstCafe(tax.Inclusive), paidBill(gstCafe(tax.Inclusive), dish18("X", 4, 8897), dish18("Y", 3, 2078), dish("Z", 2, 9900))},
		"outside tax, 7.5% off":  {gstCafe(tax.Exclusive), paidBill(gstCafe(tax.Exclusive), dish("Dosa", 3, 12000), dish("Idli", 3, 1001), dish18("Mojito", 2, 23950), pct(ScopeOrder, 0, 750))},
		"a 28% line inside tax":  {gstCafe(tax.Inclusive), paidBill(gstCafe(tax.Inclusive), cola, dish("Samosa", 4, 1999))},
	}
	r := rand.New(rand.NewPCG(2026, 1116))
	for name, b := range bills {
		t.Run(name, func(t *testing.T) {
			s := projectTaxed(t, b.taxes, b.bill...)
			for run := range 400 {
				var reqs []CreditRequest
				rest := s.Totals.Total.Minor
				for range 1 + r.IntN(5) {
					if r.IntN(2) == 0 {
						l := s.Lines[r.IntN(len(s.Lines))]
						reqs = append(reqs, units(l.ID, 1+r.Int64N(l.Qty)))
						continue
					}
					if rest > 1 {
						a := 1 + r.Int64N(rest/2)
						reqs = append(reqs, amountOf(a))
						rest -= a
					}
				}
				creditAll(t, fmt.Sprintf("%s, run %d", name, run), b.taxes, b.bill, reqs, true)
			}
		})
	}
}

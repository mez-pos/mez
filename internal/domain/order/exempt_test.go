package order

import (
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/domain/tax"
)

// The exempt value a tax document prints apart (Phase 20 Task 7b, ADR-696).
//
// mixedBill is the audit's EC-16 in small, under GST added on top: a dosa
// (line 2, 120.00 at 5%), a bottled water (line 3, 40.00 at 18%), three
// bananas (line 4, 15.00 each, exempt) and a buttermilk nil-rated (line 5,
// 30.00 at 0%, not exempt). Taxable 235.00, of which 45.00 exempt.
func mixedBill(extra ...Payload) []Payload {
	return mixedBillOpened(withTaxes(tax.Exclusive), extra...)
}

// withTaxes is an order opened as the till opens one, keeping the venue's
// taxes (ADR-374): its documents' exempt value is held to its lines.
func withTaxes(p tax.Pricing) OrderOpened {
	o := opened()
	o.Taxes = &TaxSnapshot{Profile: tax.CodeGST, Currency: "INR", Pricing: p, GSTIN: "29ABCDE1234F1ZW", StateCode: "29"}
	return o
}

func mixedBillOpened(o OrderOpened, extra ...Payload) []Payload {
	water := dish("Bottled water", 1, 4000)
	water.TaxRate = 18000
	banana := dish("Banana", 3, 1500)
	banana.TaxRate, banana.TaxExempt = 0, true
	buttermilk := dish("Buttermilk", 1, 3000)
	buttermilk.TaxRate = 0
	return append([]Payload{o, dish("Masala dosa", 1, 12000), water, banana, buttermilk}, extra...)
}

func TestTheExemptValueIsTheExemptLines(t *testing.T) {
	for _, tt := range []struct {
		name            string
		open            OrderOpened
		taxes           Taxes
		extra           []Payload
		exempt, taxable int64
	}{
		{"tax added on top", withTaxes(tax.Exclusive), gst, nil, 4500, 23500},
		// 10% off the bill takes 4.50 off the bananas as off the rest.
		{"with 10% off the bill", withTaxes(tax.Exclusive), gst, []Payload{pct(ScopeOrder, 0, 1000)}, 4050, 21150},
		{"prices holding their tax", withTaxes(tax.Inclusive), gst, nil, 4500, 0},
		// A banana voided is not on the bill.
		{"the bananas voided", withTaxes(tax.Exclusive), gst, []Payload{LineVoided{LineID: 4, ReasonCode: "out_of_stock", AuthorisedBy: 3}}, 0, 19000},
		// An untaxed venue's bill has no tax detail, and nothing exempt to print.
		{"an untaxed venue", opened(), Taxes{}, nil, 0, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := projectTaxed(t, tt.taxes, mixedBillOpened(tt.open, tt.extra...)...)
			if got := s.ExemptValue(); got.Minor != tt.exempt || got.Currency != "INR" {
				t.Errorf("exempt value %d %q, want %d INR", got.Minor, got.Currency, tt.exempt)
			}
			if tt.taxable != 0 && s.Totals.Taxable.Minor != tt.taxable {
				t.Errorf("taxable %d, want %d", s.Totals.Taxable.Minor, tt.taxable)
			}
		})
	}
}

// TestTheTaxedValueLeavesTheExemptOut: the document's "Taxable value" is the
// bill's taxable less its exempt value; the nil-rated buttermilk stays in it,
// a taxable supply at no tax. A snapshot from before names none and prints
// its taxable as it did.
func TestTheTaxedValueLeavesTheExemptOut(t *testing.T) {
	s := projectTaxed(t, gst, mixedBill()...)
	p := InvoicePrices{Taxable: s.Totals.Taxable, Exempt: s.ExemptValue()}
	if got := p.TaxedValue(); got != inr(19000) {
		t.Errorf("taxed value %d, want 19000: the dosa, the water and the buttermilk", got.Minor)
	}
	if got := (InvoicePrices{Taxable: inr(23500)}).TaxedValue(); got != inr(23500) {
		t.Errorf("a snapshot from before: %d, want its taxable", got.Minor)
	}
}

// TestAnInvoiceSaysTheBillsExemptValue: the projection takes an invoice or a
// bill printed whose snapshot names the bill's exempt value, or none (every
// one from before), and refuses one that names another.
func TestAnInvoiceSaysTheBillsExemptValue(t *testing.T) {
	s := projectTaxed(t, gst, mixedBill()...)
	prices := func(exempt int64) *InvoicePrices {
		return &InvoicePrices{Total: s.Totals.Total, Taxable: s.Totals.Taxable, Exempt: inr(exempt)}
	}
	invoice := func(exempt int64) InvoiceIssued {
		inv := invoiceNo("NF/26-27/000001")
		inv.Prices = prices(exempt)
		return inv
	}
	for _, tt := range []struct {
		name   string
		event  Payload
		refuse bool
	}{
		{"an invoice with the bill's", invoice(4500), false},
		{"an invoice with none", invoice(0), false},
		{"an invoice with another", invoice(4000), true},
		{"a bill printed with the bill's", BillPrinted{Prices: *prices(4500)}, false},
		{"a bill printed with another", BillPrinted{Prices: *prices(4501)}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			events := mixedBill()
			if _, ok := tt.event.(InvoiceIssued); ok {
				events = append(events, pay(PaymentCard, s.Totals.Total.Minor))
			}
			_, err := Project(stream(append(events, tt.event)...), gst)
			if tt.refuse != errors.Is(err, ErrInvalidPayload) || (!tt.refuse && err != nil) {
				t.Errorf("err = %v, refused %v wanted", err, tt.refuse)
			}
		})
	}
}

// TestACreditNoteSaysWhatItCreditsExempt: the planner works out what a note
// credits of exempt lines, by units or as an amount, and the projection
// holds a note to its lines.
func TestACreditNoteSaysWhatItCreditsExempt(t *testing.T) {
	s := projectTaxed(t, gst, mixedBill()...)
	bill := append(mixedBill(), pay(PaymentCard, s.Totals.Total.Minor), invoiceNo("NF/26-27/000001"), closed)
	paid := projectTaxed(t, gst, bill...)
	for _, tt := range []struct {
		name   string
		req    CreditRequest
		exempt int64
	}{
		{"two bananas", units(4, 2), 3000},
		{"the dosa", units(2, 1), 0},
		{"the whole bill", CreditRequest{Lines: []CreditItem{{LineID: 2, Qty: 1}, {LineID: 3, Qty: 1}, {LineID: 4, Qty: 3}, {LineID: 5, Qty: 1}}}, 4500},
		// 50.00 over what each line has left: the bananas' 45.00 of the
		// bill's 248.20 takes 9.07, the largest remainder rounding it up.
		{"an amount", amountOf(5000), 907},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := plan(t, paid, tt.req)
			if p.Exempt.Minor != tt.exempt {
				t.Fatalf("exempt %d, want %d", p.Exempt.Minor, tt.exempt)
			}
			if _, err := Project(stream(append(append([]Payload{}, bill...), note(p, "CN/26-27/000001"))...), gst); err != nil {
				t.Errorf("the note as planned: %v", err)
			}
		})
	}
	bananas := note(plan(t, paid, units(4, 2)), "CN/26-27/000001")
	bananas.Exempt = inr(2999)
	if _, err := Project(stream(append(append([]Payload{}, bill...), bananas)...), gst); !errors.Is(err, ErrInvalidPayload) {
		t.Errorf("a note saying 29.99 of two bananas: %v, want %v", err, ErrInvalidPayload)
	}
	bananas.Exempt = inr(0)
	if _, err := Project(stream(append(append([]Payload{}, bill...), bananas)...), gst); err != nil {
		t.Errorf("a note from before, saying none: %v", err)
	}
}

// TestAnOrderFromBeforeItsTaxesIsNotHeldToIt: an order opened before orders
// kept their taxes (ADR-374) is folded by the venue's as they are now, which
// may have moved since it was invoiced. Its documents' exempt value is not
// checked: an order that no longer projects could not be read at all.
func TestAnOrderFromBeforeItsTaxesIsNotHeldToIt(t *testing.T) {
	old := mixedBillOpened(opened())
	s := projectTaxed(t, gst, old...)
	inv := invoiceNo("NF/26-27/000001")
	inv.Prices = &InvoicePrices{Total: s.Totals.Total, Taxable: s.Totals.Taxable, Exempt: inr(4000)}
	if _, err := Project(stream(append(old, pay(PaymentCard, s.Totals.Total.Minor), inv)...), gst); err != nil {
		t.Errorf("an old order's invoice naming another exempt value: %v", err)
	}
}

// TestAnUntaxedVenuesCreditNoteNamesNoExemptValue: with no tax detail there
// is nothing exempt to say, on the note as on its invoice.
func TestAnUntaxedVenuesCreditNoteNamesNoExemptValue(t *testing.T) {
	bill := mixedBillOpened(opened())
	s := projectTaxed(t, Taxes{}, bill...)
	paid := projectTaxed(t, Taxes{}, append(bill, pay(PaymentCard, s.Totals.Total.Minor), invoiceNo("NF/26-27/000001"), closed)...)
	if p := plan(t, paid, units(4, 2)); !p.Exempt.IsZero() {
		t.Errorf("two bananas at an untaxed venue: exempt %d, want none", p.Exempt.Minor)
	}
}

package export

import (
	"slices"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// A buyer in the files (Phase 20 Task 36e1, ADR-633, 9; ADR-640): the tax
// register and the day's sales say who an invoice was to, and a credit
// note against it, from each document's own event.

// acme is a registered buyer of another State than the venue's 29.
var acme = order.Buyer{Name: "Acme Foods Pvt Ltd", Registration: "27AAACB1234C1ZF", Address: []string{"14 MG Road", "Pune 411001"}}

// billTo names the bill's buyer, as a till does before the payment.
func (b *bill) billTo(buyer order.Buyer) {
	b.t.Helper()
	b.add(order.BuyerSet(buyer))
}

// settleNamed pays the whole bill and invoices it with its price snapshot,
// which is where an invoice keeps who it is to.
func (b *bill) settleNamed(method order.PaymentMethod, no string) int64 {
	b.t.Helper()
	pay := b.add(order.PaymentTendered{Method: method, Amount: b.state().Totals.Total, Tip: b.m(0), TenderedBy: 3})
	st := b.state()
	b.add(order.InvoiceIssued{InvoiceNo: no, Series: "INV", Prices: &order.InvoicePrices{Total: st.Totals.Total, Buyer: st.Buyer.Clone()}})
	return pay
}

// creditNamed credits a line as credit does, the note naming who its
// invoice named.
func (b *bill) creditNamed(lineID, qty, payment int64, no string) {
	b.t.Helper()
	st := b.state()
	plan, err := order.PlanCredit(st, order.CreditRequest{Lines: []order.CreditItem{{LineID: lineID, Qty: qty}}})
	if err != nil {
		b.t.Fatal(err)
	}
	against := st.Invoices[len(st.Invoices)-1]
	b.add(order.CreditNoteIssued{
		CreditNo: no, Series: "CN", AgainstInvoiceNo: against.InvoiceNo, Reason: "cold", AuthorisedBy: 2,
		Lines: plan.Lines, Taxable: plan.Taxable, Tax: plan.Tax, Total: plan.Total, Components: plan.Components,
		Buyer: against.Buyer.Clone(),
	})
	b.add(order.RefundIssued{Amount: plan.Total, AgainstPaymentID: payment, Reason: "cold"})
}

// buyerDay: invoice 1 to nobody, a filter coffee at 60 (5%); invoice 2 to
// Acme, 2 lattes at 200 (5%) and a cake at 150 (18%), by card, one latte
// credited back; invoice 3 to a name alone, a tea at 40 (5%).
func buyerDay(t *testing.T) Input {
	t.Helper()
	a := newBill(t, gstCafe, "INR", order.ChannelCounter)
	a.line("Filter coffee", "996331", 1, 6000, 5000, false)
	a.settleNamed(order.PaymentCash, "INV/26-27/000001")

	b := newBill(t, gstCafe, "INR", order.ChannelCounter)
	latte := b.line("Latte", "996331", 2, 20000, 5000, false)
	b.line("Carrot cake", "1905", 1, 15000, 18000, false)
	b.billTo(acme)
	card := b.settleNamed(order.PaymentCard, "INV/26-27/000002")
	b.creditNamed(latte, 1, card, "CN/26-27/000001")

	c := newBill(t, gstCafe, "INR", order.ChannelCounter)
	c.line("Tea", "996331", 1, 4000, 5000, false)
	c.billTo(order.Buyer{Name: "Priya Raman"})
	c.settleNamed(order.PaymentUPI, "INV/26-27/000003")
	return Input{
		ShiftID: 1, Currency: "INR", Taxes: gstCafe, TaxProfile: "gst_in", Location: kolkata, Staff: staff,
		Orders: [][]shift.StampedEvent{a.events, b.events, c.events},
	}
}

// column is one column of a table by its heading, a cell to a row.
func column(t *testing.T, tb Table, heading string) []string {
	t.Helper()
	i := slices.Index(tb.Header, heading)
	if i < 0 {
		t.Fatalf("no %q column among %v", heading, tb.Header)
	}
	out := make([]string, len(tb.Rows))
	for r, row := range tb.Rows {
		if len(row) != len(tb.Header) {
			t.Fatalf("a row of %d cells under %d headings: %v", len(row), len(tb.Header), row)
		}
		out[r] = row[i]
	}
	return out
}

// TestTheRegisterSaysWhoAnInvoiceWasTo: two columns, last, on every row of
// an invoice that named a buyer and of the credit note against it, and
// empty on the rest. The register is in number order: the invoices, then
// the credit notes.
func TestTheRegisterSaysWhoAnInvoiceWasTo(t *testing.T) {
	f, err := Build(buyerDay(t))
	if err != nil {
		t.Fatal(err)
	}
	h := f.Register.Header
	if n := len(h); h[n-2] != "Buyer GSTIN" || h[n-1] != "Buyer name" || h[n-3] != "Row value" || h[n-4] != "Invoice value" {
		t.Fatalf("the register's last columns are %q, want Invoice value, Row value (ADR-672), Buyer GSTIN, Buyer name", h[n-4:])
	}
	numbers := column(t, f.Register, "Invoice No.")
	wantNumbers := []string{"INV/26-27/000001", "INV/26-27/000002", "INV/26-27/000002", "INV/26-27/000003", "CN/26-27/000001"}
	if !slices.Equal(numbers, wantNumbers) {
		t.Fatalf("the register's rows are %v, want %v: a buyer must not split or join an invoice's rows", numbers, wantNumbers)
	}
	if got, want := column(t, f.Register, "Buyer GSTIN"), []string{"", "27AAACB1234C1ZF", "27AAACB1234C1ZF", "", "27AAACB1234C1ZF"}; !slices.Equal(got, want) {
		t.Errorf("Buyer GSTIN = %q, want %q", got, want)
	}
	if got, want := column(t, f.Register, "Buyer name"), []string{"", "Acme Foods Pvt Ltd", "Acme Foods Pvt Ltd", "Priya Raman", "Acme Foods Pvt Ltd"}; !slices.Equal(got, want) {
		t.Errorf("Buyer name = %q, want %q", got, want)
	}
	// The figures are what they were: a buyer in another State is charged
	// CGST and SGST at the venue (ADR-633, 7).
	if got := column(t, f.Register, "IGST"); slices.ContainsFunc(got, func(c string) bool { return c != "0.00" }) {
		t.Errorf("IGST = %q, want none whoever the buyer is", got)
	}
	if got := column(t, f.Register, "Place of supply"); slices.ContainsFunc(got, func(c string) bool { return c != "29" }) {
		t.Errorf("place of supply = %q, want the venue's 29", got)
	}
}

// TestTheDaysSalesSayTheBuyer: "Buyer" and "Buyer GSTIN" after Packing,
// with only the invoice's date after them (Phase 20 Task 64), on the
// invoice's row and its credit note's.
func TestTheDaysSalesSayTheBuyer(t *testing.T) {
	f, err := Build(buyerDay(t))
	if err != nil {
		t.Fatal(err)
	}
	h := f.Sales.Header
	if n := len(h); h[n-4] != "Packing" || h[n-3] != "Buyer" || h[n-2] != "Buyer GSTIN" || h[n-1] != againstDateHeader {
		t.Fatalf("the sales file's last columns are %q, want Packing, Buyer, Buyer GSTIN, Against date", h[n-4:])
	}
	if got, want := column(t, f.Sales, "Number"), []string{"INV/26-27/000001", "INV/26-27/000002", "CN/26-27/000001", "INV/26-27/000003"}; !slices.Equal(got, want) {
		t.Fatalf("the sales file's rows are %v, want %v", got, want)
	}
	if got, want := column(t, f.Sales, "Buyer"), []string{"", "Acme Foods Pvt Ltd", "Acme Foods Pvt Ltd", "Priya Raman"}; !slices.Equal(got, want) {
		t.Errorf("Buyer = %q, want %q", got, want)
	}
	if got, want := column(t, f.Sales, "Buyer GSTIN"), []string{"", "27AAACB1234C1ZF", "27AAACB1234C1ZF", ""}; !slices.Equal(got, want) {
		t.Errorf("Buyer GSTIN = %q, want %q", got, want)
	}
}

// TestTheTallyFileNamesNoBuyer: its vouchers name no party (ADR-633, 9).
func TestTheTallyFileNamesNoBuyer(t *testing.T) {
	f, err := Build(buyerDay(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range append([][]string{f.Tally.Header}, f.Tally.Rows...) {
		for _, cell := range row {
			if cell == acme.Name || cell == acme.Registration || cell == "Priya Raman" {
				t.Fatalf("the Tally file names a buyer: %v", row)
			}
		}
	}
}

// TestABuyersColumnsAreTheProfiles: what a buyer's number is called is the
// tax package's word for the venue's profile, and a profile with no word
// has no column for one; a register kept by authority and not by invoice
// has no buyer at all.
func TestABuyersColumnsAreTheProfiles(t *testing.T) {
	vat := order.Taxes{Profile: tax.VAT{}, Venue: tax.VenueContext{Currency: "GBP", Pricing: tax.Inclusive, VATNumber: "GB123456789"}}
	us := order.Taxes{Profile: tax.USSalesTax{}, Venue: tax.VenueContext{
		Currency: "USD", Pricing: tax.Exclusive, Jurisdiction: []tax.Component{{Name: "New York State", Rate: 4000}},
	}}
	tests := []struct {
		name     string
		taxes    order.Taxes
		code     string
		currency string
		buyer    order.Buyer
		register []string // the register's headings after the profile's own
		sales    []string // the sales file's headings after Packing
	}{
		{"GST", gstCafe, "gst_in", "INR", acme, []string{"Buyer GSTIN", "Buyer name"}, []string{"Buyer", "Buyer GSTIN"}},
		{"the composition scheme", order.Taxes{}, "gst_in_composition", "INR", acme, []string{"Buyer GSTIN", "Buyer name"}, []string{"Buyer", "Buyer GSTIN"}},
		{"VAT", vat, "vat_uk", "GBP", order.Buyer{Name: "Acme Ltd", Registration: "GB999999973"}, []string{"Buyer VAT No.", "Buyer name"}, []string{"Buyer", "Buyer VAT No."}},
		{"no tax", order.Taxes{}, "none", "INR", order.Buyer{Name: "Priya Raman"}, []string{"Buyer name"}, []string{"Buyer"}},
		{"US sales tax, kept by authority", us, "sales_tax_us", "USD", order.Buyer{Name: "Acme Inc"}, nil, []string{"Buyer"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := newBill(t, tt.taxes, tt.currency, order.ChannelCounter)
			b.line("Coffee", "996331", 1, 500, 5000, false)
			b.billTo(tt.buyer)
			b.settleNamed(order.PaymentCard, "N-1")
			f, err := Build(Input{ShiftID: 1, Currency: tt.currency, Taxes: tt.taxes, TaxProfile: tt.code, Location: time.UTC, Orders: [][]shift.StampedEvent{b.events}})
			if err != nil {
				t.Fatal(err)
			}
			own := len(registerColumns(tt.taxes.Profile))
			if got := f.Register.Header[own:]; !slices.Equal(got, tt.register) {
				t.Errorf("the register's buyer columns are %q, want %q", got, tt.register)
			}
			// The buyer's, then only the invoice's date (Phase 20 Task 64).
			if got, want := f.Sales.Header[len(salesHeader):], append(slices.Clone(tt.sales), againstDateHeader); !slices.Equal(got, want) {
				t.Errorf("the sales file's last columns are %q, want %q", got, want)
			}
			if got := column(t, f.Sales, "Buyer"); !slices.Equal(got, []string{tt.buyer.Name}) {
				t.Errorf("Buyer = %q, want %q", got, tt.buyer.Name)
			}
			if len(tt.register) > 0 {
				if got := column(t, f.Register, "Buyer name"); slices.ContainsFunc(got, func(c string) bool { return c != tt.buyer.Name }) {
					t.Errorf("the register's Buyer name = %q, want %q on every row", got, tt.buyer.Name)
				}
			}
			if tt.buyer.Registration != "" {
				heading := tt.sales[1]
				if got := column(t, f.Sales, heading); !slices.Equal(got, []string{tt.buyer.Registration}) {
					t.Errorf("%s = %q, want %q", heading, got, tt.buyer.Registration)
				}
			}
			for _, row := range append(f.Register.Rows, f.Sales.Rows...) {
				if n := len(row); n != len(f.Register.Header) && n != len(f.Sales.Header) {
					t.Errorf("a row of %d cells fits neither file: %v", n, row)
				}
			}
		})
	}
}

// TestABuyersNameIsTextToASpreadsheet: a name someone typed is never run
// as a formula.
func TestABuyersNameIsTextToASpreadsheet(t *testing.T) {
	b := newBill(t, gstCafe, "INR", order.ChannelCounter)
	b.line("Tea", "996331", 1, 4000, 5000, false)
	b.billTo(order.Buyer{Name: "=HYPERLINK(\"http://x\")"})
	b.settleNamed(order.PaymentCash, "INV/26-27/000001")
	f, err := Build(Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, TaxProfile: "gst_in", Location: kolkata, Staff: staff, Orders: [][]shift.StampedEvent{b.events}})
	if err != nil {
		t.Fatal(err)
	}
	const want = "'=HYPERLINK(\"http://x\")"
	if got := column(t, f.Sales, "Buyer"); got[0] != want {
		t.Errorf("sales Buyer = %q, want %q", got[0], want)
	}
	if got := column(t, f.Register, "Buyer name"); got[0] != want {
		t.Errorf("register Buyer name = %q, want %q", got[0], want)
	}
}

// TestAMoveRowNamesNoBuyer: a move is money, not a document; its row has
// the buyer's cells empty and as many cells as the heading, with a column
// for the number and without.
func TestAMoveRowNamesNoBuyer(t *testing.T) {
	for _, label := range []string{"GSTIN", ""} {
		header := salesHeaderFor(label)
		row := moveRow(move{}, names{}, len(buyerHeader(label)))
		if len(row) != len(header) {
			t.Errorf("label %q: a move's row has %d cells under %d headings", label, len(row), len(header))
		}
		if slices.ContainsFunc(row[len(salesHeader):], func(c string) bool { return c != "" }) {
			t.Errorf("label %q: a move's row names a buyer: %q", label, row[len(salesHeader):])
		}
	}
}

// TestADocumentsBuyerIsItsOwnEvents: who a document is to is read from the
// document's own event, never from the bill as it stands. The fold keeps
// the two the same, so they are held apart here by hand: an invoice whose
// snapshot names another than the bill does, one with no snapshot, and a
// credit note that names nobody on a bill that names someone.
func TestADocumentsBuyerIsItsOwnEvents(t *testing.T) {
	in := Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, TaxProfile: "gst_in", Location: kolkata}
	onTheBill := order.State{Currency: "INR", Buyer: &order.Buyer{Name: "The bill's own"}}
	e := order.NewEvent(1, at, 3, 1, order.OrderOpened{})

	named, err := invoiceDoc(in, e, order.InvoiceIssued{InvoiceNo: "INV/1", Prices: &order.InvoicePrices{Buyer: &acme}}, onTheBill)
	if err != nil || named.Buyer == nil || named.Buyer.Name != acme.Name {
		t.Errorf("an invoice whose snapshot names Acme is to %+v, %v", named.Buyer, err)
	}
	if named.Buyer == &acme {
		t.Error("the document holds the event's own buyer, not a copy")
	}
	bare, err := invoiceDoc(in, e, order.InvoiceIssued{InvoiceNo: "INV/2"}, onTheBill)
	if err != nil || bare.Buyer != nil {
		t.Errorf("an invoice with no snapshot is to %+v, %v; want nobody", bare.Buyer, err)
	}
	if cn := creditDoc(in, e, order.CreditNoteIssued{CreditNo: "CN/1", AgainstInvoiceNo: "INV/1"}, onTheBill, nil); cn.Buyer != nil {
		t.Errorf("a credit note that names nobody is to %+v", cn.Buyer)
	}
	if cn := creditDoc(in, e, order.CreditNoteIssued{CreditNo: "CN/2", AgainstInvoiceNo: "INV/1", Buyer: &acme}, order.State{Currency: "INR"}, nil); cn.Buyer == nil || cn.Buyer.Registration != acme.Registration {
		t.Errorf("a credit note that names Acme is to %+v", cn.Buyer)
	}
}

// TestACreditNoteInALaterShiftNamesItsBuyer: the invoice was the shift
// before's; the credit note is this one's, and its rows say who it is to.
func TestACreditNoteInALaterShiftNamesItsBuyer(t *testing.T) {
	b := newBill(t, gstCafe, "INR", order.ChannelCounter)
	latte := b.line("Latte", "996331", 2, 20000, 5000, false)
	b.billTo(acme)
	card := b.settleNamed(order.PaymentCard, "INV/26-27/000002")
	issued := len(b.events)
	b.creditNamed(latte, 1, card, "CN/26-27/000001")
	for i := issued; i < len(b.events); i++ {
		b.events[i].ShiftID = 2
	}
	f, err := Build(Input{ShiftID: 2, Currency: "INR", Taxes: gstCafe, TaxProfile: "gst_in", Location: kolkata, Staff: staff, Orders: [][]shift.StampedEvent{b.events}})
	if err != nil {
		t.Fatal(err)
	}
	if got := column(t, f.Register, "Invoice No."); !slices.Equal(got, []string{"CN/26-27/000001"}) {
		t.Fatalf("the later shift's register has %v, want the credit note alone", got)
	}
	if got := column(t, f.Register, "Buyer GSTIN"); got[0] != acme.Registration {
		t.Errorf("the credit note's Buyer GSTIN = %q", got[0])
	}
	numbers, buyers := column(t, f.Sales, "Number"), column(t, f.Sales, "Buyer")
	if i := slices.Index(numbers, "CN/26-27/000001"); i < 0 || buyers[i] != acme.Name {
		t.Errorf("the sales file's rows %v name %v", numbers, buyers)
	}
}

// TestANumberWithNoWordStillHasAColumn: a ticket opened under GST keeps
// its profile (ADR-374) and may be invoiced to a GSTIN after the venue
// moved to no tax. The files are headed by the venue as it is, which has
// no word for a buyer's number: the number is under "Buyer registration",
// never left out. With no such document there is no such column.
func TestANumberWithNoWordStillHasAColumn(t *testing.T) {
	for _, code := range []string{"none", "sales_tax_us"} {
		t.Run(code, func(t *testing.T) {
			b := newBill(t, order.Taxes{}, "INR", order.ChannelCounter)
			b.line("Tea", "", 1, 4000, 0, false)
			b.billTo(acme)
			b.settleNamed(order.PaymentCash, "INV/1")
			c := newBill(t, order.Taxes{}, "INR", order.ChannelCounter)
			c.line("Tea", "", 1, 4000, 0, false)
			c.settleNamed(order.PaymentCash, "INV/2")

			f, err := Build(Input{ShiftID: 1, Currency: "INR", TaxProfile: code, Location: kolkata, Staff: staff, Orders: [][]shift.StampedEvent{b.events, c.events}})
			if err != nil {
				t.Fatal(err)
			}
			if got := f.Sales.Header[len(salesHeader):]; !slices.Equal(got, []string{"Buyer", "Buyer registration", againstDateHeader}) {
				t.Fatalf("the sales file's last columns are %q", got)
			}
			if got := column(t, f.Sales, "Buyer registration"); !slices.Equal(got, []string{acme.Registration, ""}) {
				t.Errorf("Buyer registration = %q", got)
			}
			if got := column(t, f.Register, "Buyer registration"); !slices.Equal(got, []string{acme.Registration, ""}) {
				t.Errorf("the register's Buyer registration = %q", got)
			}

			alone, err := Build(Input{ShiftID: 1, Currency: "INR", TaxProfile: code, Location: kolkata, Staff: staff, Orders: [][]shift.StampedEvent{c.events}})
			if err != nil {
				t.Fatal(err)
			}
			if got := alone.Sales.Header[len(salesHeader):]; !slices.Equal(got, []string{"Buyer", againstDateHeader}) {
				t.Errorf("with no number named, the sales file's buyer columns are %q", got)
			}
		})
	}
}

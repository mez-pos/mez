package order

import (
	"bytes"
	"context"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
)

// banana is an exempt line: 15.00, no tax whatever the rate.
func banana(qty int64) AddLine {
	return AddLine{ItemID: 9, Name: "Banana", Qty: qty, UnitPrice: inr(1500), Station: "kitchen", TaxExempt: true}
}

// TestAnExemptLineIsSaidApartOnTheDocuments (ADR-696, the audit's EC-16):
// table 4's dosa (126.00 with 5% GST) and a banana (15.00, exempt), paid by
// card. The invoice's snapshot keeps the banana's value as its exempt
// value; its paper, and the guest's e-bill, say "Exempt value 15.00" and a
// "Taxable value" of the dosa's 120.00 alone; the banana credited, its note
// says it apart too.
func TestAnExemptLineIsSaidApartOnTheDocuments(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	opened := open(t, s)
	must(t)(s.AddLine(ctx, cashier(""), opened.OrderID, dosa(1)))
	must(t)(s.AddLine(ctx, cashier(""), opened.OrderID, banana(1)))
	paid := must(t)(s.TenderPayment(ctx, cashier(""), opened.OrderID, TenderPayment{Method: order.PaymentCard, Amount: inr(14100)}))
	if !paid.State.Invoiced {
		t.Fatalf("not invoiced: %+v", paid.State.Totals)
	}
	issued, err := s.Invoice(ctx, 1, paid.OrderID, paid.State.Invoices[0].Seq)
	if err != nil {
		t.Fatal(err)
	}
	if p := issued.Prices; p.Exempt != inr(1500) || p.Taxable != inr(13500) || p.TaxedValue() != inr(12000) {
		t.Errorf("the snapshot: exempt %v, taxable %v, taxed %v", p.Exempt, p.Taxable, p.TaxedValue())
	}
	paper := payload(t, d, jobs(t, d)[0].ID)
	for _, want := range []string{"Exempt value", "15.00", "Taxable value", "120.00"} {
		if !bytes.Contains(paper, []byte(want)) {
			t.Errorf("the receipt has no %q:\n%q", want, paper)
		}
	}
	if bytes.Contains(paper, []byte("135.00")) {
		t.Errorf("the receipt still says the taxable value with the banana in it:\n%q", paper)
	}

	got, err := s.Receipt(ctx, 1, 4, paid.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Taxable != inr(12000) || got.Exempt != inr(1500) {
		t.Errorf("the e-bill: taxable %v, exempt %v, want 120.00 and 15.00", got.Taxable, got.Exempt)
	}

	// The dosa and the banana back: the note says the banana apart. A note
	// of the banana alone carries no tax and prints no tax at all, as an
	// invoice of exempt lines alone does.
	res := must(t)(s.Credit(ctx, cashier(""), paid.OrderID, IssueCredit{
		Credit: order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 1}, {LineID: 3, Qty: 1}}}, Reason: "cold_or_late", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: paid.State.Tenders[0].ID, Amount: inr(14100)}},
	}))
	if len(res.State.Credits) != 1 {
		t.Fatalf("credits = %+v", res.State.Credits)
	}
	note := payload(t, d, jobs(t, d)[0].ID)
	for _, want := range []string{"CREDIT NOTE", "Exempt value", "15.00", "Taxable value", "120.00"} {
		if !bytes.Contains(note, []byte(want)) {
			t.Errorf("the credit note has no %q:\n%q", want, note)
		}
	}
}

// TestABillWithNothingExemptSaysNone: the snapshot names no exempt value,
// and the e-bill none, as on every invoice before.
func TestABillWithNothingExemptSaysNone(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()
	paid := settled(t, s)
	issued, err := s.Invoice(ctx, 1, paid.OrderID, paid.State.Invoices[0].Seq)
	if err != nil {
		t.Fatal(err)
	}
	if !issued.Prices.Exempt.IsZero() || issued.Prices.TaxedValue() != issued.Prices.Taxable {
		t.Errorf("the snapshot: exempt %v, taxed %v, taxable %v", issued.Prices.Exempt, issued.Prices.TaxedValue(), issued.Prices.Taxable)
	}
	got, err := s.Receipt(ctx, 1, 4, paid.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Exempt.IsZero() || got.Taxable != inr(20000) {
		t.Errorf("the e-bill: exempt %v, taxable %v", got.Exempt, got.Taxable)
	}
}

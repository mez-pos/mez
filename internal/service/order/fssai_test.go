package order

import (
	"bytes"
	"context"
	"testing"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/order"
)

// TestTheFSSAINumberIsOnEverySnapshot (Phase 19 Task 15a): the venue's food
// licence number, as its setting stands, is on the seller of the bill printed
// before payment, the invoice the payment issues and a credit note against
// it, with the certificate's spaces taken out, and on the paper each queues.
// Cleared, the next credit note has none, and the invoice already issued
// keeps its own: read back, and on a duplicate printed after.
func TestTheFSSAINumberIsOnEverySnapshot(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	m := cashier("")
	setFSSAI := func(v string) {
		t.Helper()
		err := d.WriteTx(ctx, func(q *gen.Queries) error {
			if v == "" {
				return q.DeleteSetting(ctx, gen.DeleteSettingParams{VenueID: 1, Key: SettingFSSAI})
			}
			return q.SetSetting(ctx, gen.SetSettingParams{VenueID: 1, Key: SettingFSSAI, Value: v, UpdatedAt: now})
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	const want = "11223344556677"
	line := []byte("FSSAI " + want)
	// lastPrints is whether the newest job's paper carries the number.
	lastPrints := func() bool {
		t.Helper()
		var newest int64
		for _, j := range jobs(t, d) {
			newest = max(newest, j.ID)
		}
		return bytes.Contains(payload(t, d, newest), line)
	}
	setFSSAI("112 2334 4556 677")

	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, m, id, dosa(1)))
	billed := must(t)(s.PrintBill(ctx, m, id))
	if bill := billed.Events[0].Payload.(order.BillPrinted); bill.Prices.Seller.FSSAI != want || !lastPrints() {
		t.Errorf("the bill's seller %+v, want FSSAI %s on it and its paper", bill.Prices.Seller, want)
	}
	paid := must(t)(s.TenderPayment(ctx, m, id, TenderPayment{Method: order.PaymentCash, Amount: inr(12600)}))
	issued := paid.Events[len(paid.Events)-1].Payload.(order.InvoiceIssued)
	if issued.Prices == nil || issued.Prices.Seller.FSSAI != want || !lastPrints() {
		t.Fatalf("the invoice's prices %+v, want the seller's FSSAI %s on it and its receipt", issued.Prices, want)
	}
	closed := must(t)(s.Close(ctx, m, id)).State

	setFSSAI("")
	credited := must(t)(s.Credit(ctx, m, id, IssueCredit{
		Credit: order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 1}}}, Reason: "cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: closed.Tenders[0].ID, Amount: inr(12600)}},
	}))
	if cn := credited.Events[0].Payload.(order.CreditNoteIssued); cn.Seller == nil || cn.Seller.FSSAI != "" || lastPrints() {
		t.Errorf("a credit note after the number was cleared names %+v, want no FSSAI", cn.Seller)
	}
	inv, err := s.Invoice(ctx, 1, id, closed.Invoices[0].Seq)
	if err != nil || inv.Prices == nil || inv.Prices.Seller.FSSAI != want {
		t.Errorf("the issued invoice read back %+v, %v: want it to keep FSSAI %s", inv.Prices, err, want)
	}
	must(t)(s.Reprint(ctx, m, id, ReprintInvoice{InvoiceSeq: closed.Invoices[0].Seq, Reason: "guest asked", AuthorisedBy: 7}))
	if !lastPrints() {
		t.Error("a duplicate printed after the number was cleared lost the original's FSSAI")
	}

	setFSSAI(want)
	again := open(t, s).OrderID
	must(t)(s.AddLine(ctx, m, again, dosa(1)))
	paid = must(t)(s.TenderPayment(ctx, m, again, TenderPayment{Method: order.PaymentCash, Amount: inr(12600)}))
	must(t)(s.Close(ctx, m, again))
	credited = must(t)(s.Credit(ctx, m, again, IssueCredit{
		Credit: order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 1}}}, Reason: "cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: paid.State.Tenders[0].ID, Amount: inr(12600)}},
	}))
	if cn := credited.Events[0].Payload.(order.CreditNoteIssued); cn.Seller == nil || cn.Seller.FSSAI != want || !lastPrints() {
		t.Errorf("a credit note's seller %+v, want FSSAI %s on it and its paper", cn.Seller, want)
	}
}

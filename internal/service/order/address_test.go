package order

import (
	"bytes"
	"context"
	"slices"
	"testing"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/order"
)

// TestTheAddressIsOnEverySnapshot (Phase 20 Task 28a): where the venue is
// and how it is reached, as its settings stand, are on the seller of the
// bill printed before payment, the invoice the payment issues and a credit
// note against it, and on the paper each queues. Cleared, the next credit
// note has none, and the invoice already issued keeps its own: read back,
// and on a duplicate printed after.
func TestTheAddressIsOnEverySnapshot(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	m := cashier("")
	set := func(values map[string]string) {
		t.Helper()
		err := d.WriteTx(ctx, func(q *gen.Queries) error {
			for key, v := range values {
				var err error
				if v == "" {
					err = q.DeleteSetting(ctx, gen.DeleteSettingParams{VenueID: 1, Key: key})
				} else {
					err = q.SetSetting(ctx, gen.SetSettingParams{VenueID: 1, Key: key, Value: v, UpdatedAt: now})
				}
				if err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	given := map[string]string{
		SettingAddress: "12, 100 Feet Road\nIndiranagar\nBengaluru 560038",
		SettingPhone:   "+91 80 4123 4567", SettingEmail: "hello@bluedoor.in",
	}
	cleared := map[string]string{SettingAddress: "", SettingPhone: "", SettingEmail: ""}
	address := []string{"12, 100 Feet Road", "Indiranagar", "Bengaluru 560038"}
	carries := func(s *order.InvoiceSeller) bool {
		return s != nil && slices.Equal(s.Address, address) && s.Phone == "+91 80 4123 4567" && s.Email == "hello@bluedoor.in"
	}
	// lastPrints is whether the newest job's paper carries the address.
	lastPrints := func() bool {
		t.Helper()
		var newest int64
		for _, j := range jobs(t, d) {
			newest = max(newest, j.ID)
		}
		paper := payload(t, d, newest)
		return bytes.Contains(paper, []byte("Indiranagar")) && bytes.Contains(paper, []byte("Phone +91 80 4123 4567")) &&
			bytes.Contains(paper, []byte("hello@bluedoor.in"))
	}
	set(given)

	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, m, id, dosa(1)))
	billed := must(t)(s.PrintBill(ctx, m, id))
	if bill := billed.Events[0].Payload.(order.BillPrinted); !carries(&bill.Prices.Seller) || !lastPrints() {
		t.Errorf("the bill's seller %+v, want the address on it and its paper", bill.Prices.Seller)
	}
	paid := must(t)(s.TenderPayment(ctx, m, id, TenderPayment{Method: order.PaymentCash, Amount: inr(12600)}))
	issued := paid.Events[len(paid.Events)-1].Payload.(order.InvoiceIssued)
	if issued.Prices == nil || !carries(&issued.Prices.Seller) || !lastPrints() {
		t.Fatalf("the invoice's prices %+v, want the address on its seller and its receipt", issued.Prices)
	}
	closed := must(t)(s.Close(ctx, m, id)).State

	set(cleared)
	credited := must(t)(s.Credit(ctx, m, id, IssueCredit{
		Credit: order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 1}}}, Reason: "cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: closed.Tenders[0].ID, Amount: inr(12600)}},
	}))
	if cn := credited.Events[0].Payload.(order.CreditNoteIssued); cn.Seller == nil || len(cn.Seller.Address) != 0 || cn.Seller.Phone != "" || cn.Seller.Email != "" || lastPrints() {
		t.Errorf("a credit note after the address was cleared names %+v, want none", cn.Seller)
	}
	inv, err := s.Invoice(ctx, 1, id, closed.Invoices[0].Seq)
	if err != nil || inv.Prices == nil || !carries(&inv.Prices.Seller) {
		t.Errorf("the issued invoice read back %+v, %v: want it to keep its address", inv.Prices, err)
	}
	must(t)(s.Reprint(ctx, m, id, ReprintInvoice{InvoiceSeq: closed.Invoices[0].Seq, Reason: "guest asked", AuthorisedBy: 7}))
	if !lastPrints() {
		t.Error("a duplicate printed after the address was cleared lost the original's")
	}

	set(given)
	again := open(t, s).OrderID
	must(t)(s.AddLine(ctx, m, again, dosa(1)))
	paid = must(t)(s.TenderPayment(ctx, m, again, TenderPayment{Method: order.PaymentCash, Amount: inr(12600)}))
	must(t)(s.Close(ctx, m, again))
	credited = must(t)(s.Credit(ctx, m, again, IssueCredit{
		Credit: order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 1}}}, Reason: "cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: paid.State.Tenders[0].ID, Amount: inr(12600)}},
	}))
	if cn := credited.Events[0].Payload.(order.CreditNoteIssued); !carries(cn.Seller) || !lastPrints() {
		t.Errorf("a credit note's seller %+v, want the address on it and its paper", cn.Seller)
	}
}

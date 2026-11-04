package order

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/invoice"
	"github.com/mez-pos/mez/internal/domain/order"
)

// TestAnEBillLinkOpensItsReceipt (Phase 19 Task 15d1): every invoice is
// issued with an e-bill link of its own, and the link alone opens its
// receipt: a counter sale's, with no table, as a table's. A link of no
// invoice, one of the wrong shape and one past the receipt's 45 days are
// refused alike.
func TestAnEBillLinkOpensItsReceipt(t *testing.T) {
	s, d, _ := newService(t)
	ctx := context.Background()
	m := cashier("")

	counter := must(t)(s.Open(ctx, m, OpenOrder{Channel: order.ChannelCounter})).OrderID
	must(t)(s.AddLine(ctx, m, counter, dosa(1)))
	paid := must(t)(s.TenderPayment(ctx, m, counter, TenderPayment{Method: order.PaymentCash, Amount: inr(12600)}))
	no := paid.State.Invoices[0].InvoiceNo
	link, err := s.EBillLink(ctx, 1, no)
	if err != nil || !invoice.ValidLink(link) {
		t.Fatalf("the counter sale's link %q, %v", link, err)
	}
	got, err := s.ReceiptByLink(ctx, link)
	if err != nil {
		t.Fatal(err)
	}
	if got.InvoiceNo != no || got.Bill != paid.PublicID || got.Total != inr(12600) || len(got.Lines) != 1 || got.Lines[0].Name != "Masala dosa" {
		t.Errorf("the counter sale's receipt: %+v", got)
	}

	table := settled(t, s)
	tableLink, err := s.EBillLink(ctx, 1, table.State.Invoices[0].InvoiceNo)
	if err != nil || tableLink == link {
		t.Fatalf("the table's link %q (the counter's %q), %v", tableLink, link, err)
	}
	byLink, err := s.ReceiptByLink(ctx, tableLink)
	if err != nil {
		t.Fatal(err)
	}
	byCode, err := s.Receipt(ctx, 1, 4, table.PublicID)
	if err != nil || byLink.InvoiceNo != byCode.InvoiceNo || byLink.Total != byCode.Total || len(byLink.Payments) != len(byCode.Payments) {
		t.Errorf("by link %+v, by the table's code %+v (%v): want the same receipt", byLink, byCode, err)
	}

	for name, bad := range map[string]string{
		"a link of no invoice": "00000000000000000000",
		"the wrong shape":      "ord_7K3M9QX2",
		"upper case":           "0001ABCDEF10203040FF",
		"nothing":              "",
	} {
		if _, err := s.ReceiptByLink(ctx, bad); !errors.Is(err, ErrReceiptNotFound) {
			t.Errorf("%s: %v, want ErrReceiptNotFound", name, err)
		}
	}
	if l, err := s.EBillLink(ctx, 1, "INV/26-27/999999"); err != nil || l != "" {
		t.Errorf("the link of no invoice: %q, %v", l, err)
	}

	at := func(after time.Duration) *Service {
		later, err := New(Options{DB: d, Clock: clockAt(now.Add(after))})
		if err != nil {
			t.Fatal(err)
		}
		return later
	}
	if _, err := at(ReceiptLife).ReceiptByLink(ctx, link); err != nil {
		t.Errorf("on its last day: %v", err)
	}
	if _, err := at(ReceiptLife+time.Second).ReceiptByLink(ctx, link); !errors.Is(err, ErrReceiptNotFound) {
		t.Errorf("a second past it: %v", err)
	}
}

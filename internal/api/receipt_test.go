package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/menu"
)

// TestPrintAReceiptWhenAskedOverHTTP: at a venue that prints receipts only
// when asked (Phase 19 Task 9b), the paying order's invoice says its receipt
// has not printed, and POST /orders/{id}/invoices/{seq}/receipt prints it:
// refused with no receipt printer, then printed once, then refused as
// printed, in the till's words. An invoice that is not the order's is not
// found.
func TestPrintAReceiptWhenAskedOverHTTP(t *testing.T) {
	r := newRegister(t)
	ctx := context.Background()
	if err := r.db.WriteTx(ctx, func(q *gen.Queries) error {
		return q.SetSetting(ctx, gen.SetSettingParams{VenueID: 1, Key: menu.SettingTillReceipt, Value: "none", UpdatedAt: seededAt})
	}); err != nil {
		t.Fatal(err)
	}
	id := r.openOrder(t)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines",
		`{"item_id":1,"name":"Masala dosa","qty":1,"unit_price":{"minor":12000,"currency":"INR"},"station":"kitchen","tax_rate":5000,"hsn":"996331"}`)
	paid := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/payments",
		`{"method":"card","amount":{"minor":12600,"currency":"INR"},"tip":{"minor":0,"currency":"INR"}}`)
	if len(paid.Order.Invoices) != 1 || paid.Order.Invoices[0].ReceiptPrinted {
		t.Fatalf("the paying order's invoices: %+v", paid.Order.Invoices)
	}
	path := fmt.Sprintf("/api/v1/orders/%s/invoices/%d/receipt", id, paid.Order.Invoices[0].Seq)

	// A receipt is only paper: with no receipt printer it is refused.
	status, _, apiErr := r.call(t, http.MethodPost, path, "")
	if status != http.StatusConflict || apiErr.Code != CodeNoPrinter {
		t.Fatalf("a receipt with no receipt printer: %d %+v", status, apiErr)
	}
	if _, err := r.db.Writer().ExecContext(ctx, `INSERT INTO printers (venue_id, name, transport, address, is_receipt, created_at, updated_at)
		VALUES (1, 'Counter', 'tcp', '127.0.0.1:1', 1, '2026-09-18 04:30:00+00:00', '2026-09-18 04:30:00+00:00')`); err != nil {
		t.Fatal(err)
	}

	res := r.ok(t, http.MethodPost, path, "")
	if len(res.Events) != 1 || res.Events[0].Type != "receipt.printed" || !res.Order.Invoices[0].ReceiptPrinted {
		t.Fatalf("the answer: events %+v, invoices %+v", res.Events, res.Order.Invoices)
	}

	status, _, apiErr = r.call(t, http.MethodPost, path, "")
	if status != http.StatusConflict || apiErr.Code != CodeReceiptPrinted || apiErr.Message != "This receipt has printed. Print a copy instead." {
		t.Errorf("a second ask: %d %+v", status, apiErr)
	}
	other := fmt.Sprintf("/api/v1/orders/%s/invoices/%d/receipt", id, 2)
	if status, _, apiErr = r.call(t, http.MethodPost, other, ""); status != http.StatusNotFound || apiErr.Code != CodeInvoiceNotFound {
		t.Errorf("a seq that is not an invoice: %d %+v", status, apiErr)
	}
	if rec := send(r.handler, http.MethodGet, path, "", r.asStaff(r.staffToken)); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET: %d", rec.Code)
	}
}

// TestAReceiptPrintedWithThePayment: by default the receipt prints with the
// payment, so the order's invoice says so and the till offers no Print
// receipt.
func TestAReceiptPrintedWithThePayment(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines",
		`{"item_id":1,"name":"Masala dosa","qty":1,"unit_price":{"minor":12000,"currency":"INR"},"station":"kitchen","tax_rate":5000,"hsn":"996331"}`)
	paid := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/payments",
		`{"method":"cash","amount":{"minor":12600,"currency":"INR"},"tip":{"minor":0,"currency":"INR"}}`)
	if len(paid.Order.Invoices) != 1 || !paid.Order.Invoices[0].ReceiptPrinted {
		t.Fatalf("invoices: %+v", paid.Order.Invoices)
	}
	path := fmt.Sprintf("/api/v1/orders/%s/invoices/%d/receipt", id, paid.Order.Invoices[0].Seq)
	if status, _, apiErr := r.call(t, http.MethodPost, path, ""); status != http.StatusConflict || apiErr.Code != CodeReceiptPrinted {
		t.Errorf("asking for a receipt that printed: %d %+v", status, apiErr)
	}
}

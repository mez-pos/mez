package api

import (
	"context"
	"net/http"
	"testing"
)

// TestPrintTheBillOverHTTP: POST /orders/{id}/bill prints the bill before
// payment (ADR-434), answering with the order and its bill.printed. A venue
// with no receipt printer has nothing to print it on, and an order with
// nothing on it has nothing to bill.
func TestPrintTheBillOverHTTP(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines",
		`{"item_id":1,"name":"Masala dosa","qty":2,"unit_price":{"minor":12000,"currency":"INR"},"station":"kitchen","tax_rate":5000,"hsn":"996331"}`)

	// A bill is only paper: with no receipt printer it is refused.
	status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+id+"/bill", "")
	if status != http.StatusConflict || apiErr.Code != CodeNoPrinter {
		t.Fatalf("a bill with no receipt printer: %d %+v", status, apiErr)
	}
	if _, err := r.db.Writer().ExecContext(context.Background(), `INSERT INTO printers (venue_id, name, transport, address, is_receipt, created_at, updated_at)
		VALUES (1, 'Counter', 'tcp', '127.0.0.1:1', 1, '2026-09-18 04:30:00+00:00', '2026-09-18 04:30:00+00:00')`); err != nil {
		t.Fatal(err)
	}

	empty := r.openOrder(t)
	status, _, apiErr = r.call(t, http.MethodPost, "/api/v1/orders/"+empty+"/bill", "")
	if status != http.StatusConflict || apiErr.Code != CodeNothingToBill {
		t.Fatalf("a bill for nothing: %d %+v", status, apiErr)
	}

	res := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/bill", "")
	if len(res.Events) != 1 || res.Events[0].Type != "bill.printed" {
		t.Fatalf("the answer's events: %+v", res.Events)
	}
	if res.Order.ID != id || res.Order.Status != "open" {
		t.Errorf("printing the bill changed the order: %+v", res.Order.Status)
	}
}

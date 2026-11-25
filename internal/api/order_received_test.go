package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

const dosaLine = `{"item_id":1,"name":"Masala dosa","qty":1,"unit_price":{"minor":12000,"currency":"INR"},"station":"kitchen","tax_rate":5000,"hsn":"996331"}`

// TestTheCashHandedOverOverHTTP (ADR-624): a cash payment says what was
// handed over, and the order and its invoice answer it with the change,
// the receipt's two figures. A card says neither, so a payment that does
// not say is the JSON it always was; and notes handed over on a card are
// refused, in the projection's words.
func TestTheCashHandedOverOverHTTP(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", dosaLine)
	paid := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/payments",
		`{"method":"cash","amount":{"minor":12600,"currency":"INR"},"tip":{"minor":0,"currency":"INR"},"received":{"minor":20000,"currency":"INR"}}`)
	if len(paid.Order.Tenders) != 1 || len(paid.Order.Invoices) != 1 {
		t.Fatalf("the answer: tenders %+v, invoices %+v", paid.Order.Tenders, paid.Order.Invoices)
	}
	if tn := paid.Order.Tenders[0]; tn.Received.Minor != 20000 || tn.Change.Minor != 7400 || tn.Change.Currency != "INR" {
		t.Errorf("the tender = %+v, want 20000 received and 7400 change", tn)
	}

	inv := send(r.handler, http.MethodGet, fmt.Sprintf("/api/v1/orders/%s/invoices/%d", id, paid.Order.Invoices[0].Seq), "", r.asStaff(r.staffToken))
	if inv.Code != http.StatusOK {
		t.Fatalf("the invoice: %d %s", inv.Code, inv.Body)
	}
	if body := inv.Body.String(); !strings.Contains(body, `"received":{"minor":20000,"currency":"INR"}`) || !strings.Contains(body, `"change":{"minor":7400,"currency":"INR"}`) {
		t.Errorf("the invoice's tenders do not carry the notes and the change: %s", body)
	}

	card := r.openOrder(t)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+card+"/lines", dosaLine)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+card+"/payments",
		`{"method":"card","amount":{"minor":12600,"currency":"INR"},"tip":{"minor":0,"currency":"INR"}}`)
	got := send(r.handler, http.MethodGet, "/api/v1/orders/"+card, "", r.asStaff(r.staffToken))
	if body := got.Body.String(); got.Code != http.StatusOK || strings.Contains(body, `"received"`) || strings.Contains(body, `"change"`) {
		t.Errorf("a card's order says notes or change: %d %s", got.Code, body)
	}

	other := r.openOrder(t)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+other+"/lines", dosaLine)
	status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+other+"/payments",
		`{"method":"card","amount":{"minor":12600,"currency":"INR"},"tip":{"minor":0,"currency":"INR"},"received":{"minor":20000,"currency":"INR"}}`)
	if status != http.StatusUnprocessableEntity || apiErr.Code != CodeInvalidPayload || !strings.Contains(apiErr.Message, "hands no cash over") {
		t.Errorf("notes on a card: %d %+v", status, apiErr)
	}
}

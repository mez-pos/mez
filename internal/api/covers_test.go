package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/mez-pos/mez/internal/service/floor"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// TestGuestsCountedAgainOverHTTP: POST /orders/{id}/covers counts a table's
// guests again, the floor reads the new count at once, a retry under its
// key counts nothing twice, and every refusal comes back with its code
// (Phase 20 Task 37b, ADR-644, 1 and 2).
func TestGuestsCountedAgainOverHTTP(t *testing.T) {
	r := newRegister(t)
	// The register with the floor mounted too, so the count is read where a
	// till reads it.
	orders, err := svcorder.New(svcorder.Options{DB: r.db})
	if err != nil {
		t.Fatal(err)
	}
	tables, err := floor.New(floor.Options{DB: r.db, Orders: orders})
	if err != nil {
		t.Fatal(err)
	}
	r.rebuild(t, WithOrders(orders), WithFloor(tables))
	id := r.openOrder(t) // at table 4, a party of two
	path := "/api/v1/orders/" + id + "/covers"
	atTable4 := func() int64 {
		t.Helper()
		rec := send(r.handler, http.MethodGet, "/api/v1/floor/live", "", r.asStaff(r.staffToken))
		var live liveFloorResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &live); err != nil {
			t.Fatalf("live floor: %s (%v)", rec.Body, err)
		}
		for _, tb := range live.Tables {
			if tb.ID == 4 {
				return tb.Covers
			}
		}
		t.Fatalf("table 4 is not on the floor: %d %s", rec.Code, rec.Body)
		return 0
	}
	if got := atTable4(); got != 2 {
		t.Fatalf("the floor seats %d at table 4 before anything, want 2", got)
	}

	status, res, apiErr := r.callKeyed(t, http.MethodPost, path, `{"from":2,"to":5}`, "guests-1")
	if status != http.StatusOK || res.Order.Covers != 5 {
		t.Fatalf("counting again: %d %+v, covers %d", status, apiErr, res.Order.Covers)
	}
	if len(res.Events) != 1 || res.Events[0].Type != "order.covers_changed" {
		t.Errorf("events = %+v, want one order.covers_changed", res.Events)
	}
	if got := atTable4(); got != 5 {
		t.Errorf("the floor seats %d at table 4, want 5", got)
	}
	// The answer lost on the way, the same request again: the same answer.
	seq := res.Order.LastSeq
	status, res, _ = r.callKeyed(t, http.MethodPost, path, `{"from":2,"to":5}`, "guests-1")
	if status != http.StatusOK || res.Order.Covers != 5 || res.Order.LastSeq != seq {
		t.Errorf("a retry under its key: %d, covers %d, seq %d (was %d)", status, res.Order.Covers, res.Order.LastSeq, seq)
	}

	held := r.openOrder(t)
	if status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+held+"/hold", ""); status != http.StatusOK {
		t.Fatalf("putting an order aside: %d %+v", status, apiErr)
	}
	refusals := []struct {
		name, method, path, body string
		status                   int
		code                     ErrorCode
	}{
		{"from a stale screen", http.MethodPost, path, `{"from":2,"to":3}`, 409, CodeCoversMismatch},
		{"to nobody", http.MethodPost, path, `{"from":5,"to":0}`, 422, CodeInvalidPayload},
		{"to fewer than nobody", http.MethodPost, path, `{"from":5,"to":-2}`, 422, CodeInvalidPayload},
		{"to what it has", http.MethodPost, path, `{"from":5,"to":5}`, 422, CodeInvalidPayload},
		{"to more than a count may be", http.MethodPost, path, `{"from":5,"to":10000}`, 422, CodeInvalidPayload},
		{"with nothing said", http.MethodPost, path, `{}`, 409, CodeCoversMismatch},
		{"with no body", http.MethodPost, path, ``, 400, CodeInvalidRequest},
		{"with a count that is no number", http.MethodPost, path, `{"from":5,"to":"six"}`, 400, CodeInvalidRequest},
		{"an order put aside", http.MethodPost, "/api/v1/orders/" + held + "/covers", `{"from":2,"to":3}`, 409, CodeOrderHeld},
		{"an order nobody has", http.MethodPost, "/api/v1/orders/ord_NOSUCH01/covers", `{"from":2,"to":3}`, 404, CodeOrderNotFound},
		{"read, not sent", http.MethodGet, path, ``, 405, CodeMethodNotAllowed},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			status, _, apiErr := r.call(t, tt.method, tt.path, tt.body)
			if status != tt.status || apiErr.Code != tt.code {
				t.Errorf("%d %s, want %d %s", status, apiErr.Code, tt.status, tt.code)
			}
		})
	}
	if got := atTable4(); got != 7 {
		// Two parties at table 4: this one of five, and the one put aside, two.
		t.Errorf("the floor seats %d at table 4 after the refusals, want 7", got)
	}

	// Paid in full, the bill is invoiced and stays at its table; then closed.
	// Each refuses a count in its own code.
	bill := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines",
		`{"item_id":1,"name":"Dosa","qty":1,"unit_price":{"minor":10000,"currency":"INR"},"station":"kitchen","tax_rate":5000,"hsn":"996331"}`)
	paid := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/payments",
		fmt.Sprintf(`{"method":"card","amount":{"minor":%d,"currency":"INR"}}`, bill.Order.Totals.BalanceDue.Minor))
	if len(paid.Order.Invoices) != 1 {
		t.Fatalf("the bill paid in full has %d invoices", len(paid.Order.Invoices))
	}
	if status, _, apiErr := r.call(t, http.MethodPost, path, `{"from":5,"to":6}`); status != http.StatusConflict || apiErr.Code != CodeOrderInvoiced {
		t.Errorf("once invoiced: %d %s, want 409 %s", status, apiErr.Code, CodeOrderInvoiced)
	}
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/close", ``)
	if status, _, apiErr := r.call(t, http.MethodPost, path, `{"from":5,"to":6}`); status != http.StatusConflict || apiErr.Code != CodeOrderClosed {
		t.Errorf("once closed: %d %s, want 409 %s", status, apiErr.Code, CodeOrderClosed)
	}

	// Nobody signed in counts nobody.
	rec := send(r.handler, http.MethodPost, path, `{"from":5,"to":6}`, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("with nobody signed in: %d, want 401", rec.Code)
	}
	// Nor does someone who may not change an order: the kitchen's role holds
	// kitchen.view and nothing of the register's.
	other := "/api/v1/orders/" + held + "/covers"
	if _, err := r.db.Writer().ExecContext(context.Background(),
		`UPDATE staff SET role_id = (SELECT id FROM roles WHERE name = 'kitchen') WHERE public_id = 'stf_ASHA0001'`); err != nil {
		t.Fatal(err)
	}
	if status, _, apiErr := r.call(t, http.MethodPost, other, `{"from":2,"to":3}`); status != http.StatusForbidden || apiErr.Code != CodeForbidden {
		t.Errorf("a cook counting guests: %d %+v, want 403 %s", status, apiErr, CodeForbidden)
	}
}

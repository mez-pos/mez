package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

// TestCreditRefusalsOverHTTP: the codes a till switches on when a credit
// note is refused.
func TestCreditRefusalsOverHTTP(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)
	path := "/api/v1/orders/" + id
	added := r.ok(t, http.MethodPost, path+"/lines",
		`{"item_id":1,"name":"Dosa","qty":2,"unit_price":{"minor":10000,"currency":"INR"},"station":"kitchen","tax_rate":5000,"hsn":"996331"}`)

	// Nothing to credit before the invoice.
	status, _, apiErr := r.call(t, http.MethodPost, path+"/credit-notes/preview", `{"lines":[{"line_id":2,"qty":1}]}`)
	if status != http.StatusConflict || apiErr.Code != CodeNotInvoiced {
		t.Errorf("before the invoice: %d %s", status, apiErr.Code)
	}

	paid := r.ok(t, http.MethodPost, path+"/payments", fmt.Sprintf(`{"method":"card","amount":{"minor":%d,"currency":"INR"}}`, added.Order.Totals.BalanceDue.Minor))
	pay := paid.Order.Tenders[0].ID
	tests := []struct {
		name   string
		body   string
		status int
		code   ErrorCode
	}{
		{"three of two", fmt.Sprintf(`{%s,"credit":{"lines":[{"line_id":2,"qty":3}]},"refunds":[{"payment_id":%d,"amount":{"minor":100,"currency":"INR"}}],"reason":"x"}`, r.override(), pay), 409, CodeOverCredit},
		{"refunds short", fmt.Sprintf(`{%s,"credit":{"lines":[{"line_id":2,"qty":1}]},"refunds":[{"payment_id":%d,"amount":{"minor":100,"currency":"INR"}}],"reason":"x"}`, r.override(), pay), 422, CodeRefundsMismatch},
		{"a cashier approving", fmt.Sprintf(`{"authorised_by":"stf_ASHA0001","pin":"2468","credit":{"lines":[{"line_id":2,"qty":1}]},"refunds":[{"payment_id":%d,"amount":{"minor":10500,"currency":"INR"}}],"reason":"x"}`, pay), 403, CodeForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, _, apiErr := r.call(t, http.MethodPost, path+"/credit-notes", tt.body)
			if status != tt.status || apiErr.Code != tt.code {
				t.Errorf("%d %s, want %d %s", status, apiErr.Code, tt.status, tt.code)
			}
		})
	}
}

// TestACreditPastWhatWasPaidOverHTTP: on a bill rounded down in cash, a
// part credit reaching past what was paid is refused by its own code (EC-1,
// ET-17, ADR-544); the whole bill previews with its round-off booked back
// and what goes back, and is issued with refunds of all that was paid
// (ADR-695).
func TestACreditPastWhatWasPaidOverHTTP(t *testing.T) {
	r := newRegister(t)
	if _, err := r.db.Writer().ExecContext(context.Background(), `UPDATE venues SET cash_rounding_step_minor = 100 WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	id := r.openOrder(t)
	path := "/api/v1/orders/" + id
	r.ok(t, http.MethodPost, path+"/lines",
		`{"item_id":1,"name":"Dosa","qty":2,"unit_price":{"minor":10000,"currency":"INR"},"station":"kitchen","tax_rate":5000,"hsn":"996331"}`)
	card := r.ok(t, http.MethodPost, path+"/payments", `{"method":"card","amount":{"minor":1080,"currency":"INR"}}`).Order.Tenders[0].ID
	paid := r.ok(t, http.MethodPost, path+"/payments", `{"method":"cash","amount":{"minor":19900,"currency":"INR"}}`)
	if got := paid.Order.Totals.Rounding.Minor; got != -20 {
		t.Fatalf("rounding %d, want -20: 210.00 paid as 10.80 card and 199.00 cash", got)
	}
	cash := paid.Order.Tenders[1].ID
	status, _, apiErr := r.call(t, http.MethodPost, path+"/credit-notes/preview", `{"amount":{"minor":20990,"currency":"INR"}}`)
	if status != http.StatusConflict || apiErr.Code != CodeCreditOverPaid {
		t.Errorf("a part past what was paid: %d %s, want 409 %s", status, apiErr.Code, CodeCreditOverPaid)
	}
	rec := send(r.handler, http.MethodPost, path+"/credit-notes/preview", `{"lines":[{"line_id":2,"qty":2}]}`, r.asStaff(r.staffToken))
	var plan creditPlanResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &plan) != nil {
		t.Fatalf("the whole bill previewed: %d %s", rec.Code, rec.Body)
	}
	if plan.Total.Minor != 21000 || plan.RoundOff.Minor != -20 || plan.Refund.Minor != 20980 {
		t.Errorf("the whole bill: total %d, round-off %d, refund %d, want 21000, -20 and 20980", plan.Total.Minor, plan.RoundOff.Minor, plan.Refund.Minor)
	}
	res := r.ok(t, http.MethodPost, path+"/credit-notes", fmt.Sprintf(
		`{%s,"credit":{"lines":[{"line_id":2,"qty":2}]},"refunds":[{"payment_id":%d,"amount":{"minor":1080,"currency":"INR"}},{"payment_id":%d,"amount":{"minor":19900,"currency":"INR"}}],"reason":"cold"}`,
		r.override(), card, cash))
	if c := res.Order.Credits; len(c) != 1 || c[0].Total.Minor != 21000 || c[0].RoundOff.Minor != -20 || c[0].Refund.Minor != 20980 {
		t.Errorf("the note: %+v", c)
	}
	// The note gives its invoice's date, the time the invoice says it was
	// issued (Phase 20 Task 64).
	if in, c := res.Order.Invoices, res.Order.Credits; len(in) != 1 || in[0].IssuedAt.IsZero() || len(c) != 1 || !c[0].AgainstInvoiceAt.Equal(in[0].IssuedAt) {
		t.Errorf("the invoice issued at %+v, its note says %+v", in, c)
	}
	if got := res.Order.Totals; got.Credited.Minor != 20980 || got.BalanceDue.Minor != 0 || got.Rounding.Minor != -20 {
		t.Errorf("the bill after: credited %d, balance %d, rounding %d", got.Credited.Minor, got.BalanceDue.Minor, got.Rounding.Minor)
	}
}

// TestPastBillsOverHTTP: a settled bill is found by its number, and its
// lines say what has been credited.
func TestPastBillsOverHTTP(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)
	path := "/api/v1/orders/" + id
	added := r.ok(t, http.MethodPost, path+"/lines",
		`{"item_id":1,"name":"Dosa","qty":2,"unit_price":{"minor":10000,"currency":"INR"},"station":"kitchen","tax_rate":5000,"hsn":"996331"}`)
	paid := r.ok(t, http.MethodPost, path+"/payments", fmt.Sprintf(`{"method":"cash","amount":{"minor":%d,"currency":"INR"}}`, added.Order.Totals.BalanceDue.Minor))
	r.ok(t, http.MethodPost, path+"/close", ``)

	list := func(q string) pastBillsResponse {
		t.Helper()
		rec := send(r.handler, http.MethodGet, "/api/v1/orders/closed?q="+q, "", r.asStaff(r.staffToken))
		var out pastBillsResponse
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &out) != nil {
			t.Fatalf("closed %q: %d %s", q, rec.Code, rec.Body)
		}
		return out
	}
	if got := list(""); len(got.Bills) != 1 || got.Bills[0].ID != id || got.Bills[0].InvoiceNo != "INV/26-27/000001" {
		t.Errorf("latest = %+v", got)
	}
	if got := list("INV%2F26-27%2F000001"); len(got.Bills) != 1 {
		t.Errorf("by number = %+v", got)
	}
	if got := list("7"); len(got.Bills) != 0 {
		t.Errorf("a number nobody has = %+v", got)
	}

	res := r.ok(t, http.MethodPost, path+"/credit-notes", fmt.Sprintf(
		`{%s,"credit":{"lines":[{"line_id":2,"qty":1}]},"refunds":[{"payment_id":%d,"amount":{"minor":10500,"currency":"INR"}}],"reason":"cold"}`,
		r.override(), paid.Order.Tenders[0].ID))
	if l := res.Order.Lines[0]; l.CreditedQty != 1 || l.Credited.Minor != 10500 {
		t.Errorf("line after the credit = %+v", l)
	}
	if got := list(""); got.Bills[0].Credited.Minor != 10500 {
		t.Errorf("credited on the list = %+v", got.Bills[0])
	}
}

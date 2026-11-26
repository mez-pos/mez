package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/mez-pos/mez/internal/domain/qr"
	"github.com/mez-pos/mez/internal/service/settings"
)

// TestTheTillsUPICodeOverHTTP (Phase 20 Task 38a, ADR-656): the till reads
// the venue's UPI code for one payment, the bill's part and the tip in one
// sum, only where the venue can be paid by UPI and never for more of the
// bill than it owes; the picture is that link drawn, and nothing else.
func TestTheTillsUPICodeOverHTTP(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)
	path := "/api/v1/orders/" + id
	added := r.ok(t, http.MethodPost, path+"/lines",
		`{"item_id":1,"name":"Masala dosa","qty":1,"unit_price":{"minor":12000,"currency":"INR"},"station":"kitchen","tax_rate":500,"hsn":"996331"}`)
	owed := added.Order.Totals.BalanceDue.Minor
	if owed != 12060 {
		t.Fatalf("the dosa owes %d", owed)
	}
	code := func(amount, tip any) string { return fmt.Sprintf("%s/upi-code?amount=%v&tip=%v", path, amount, tip) }

	if status, _, apiErr := r.call(t, http.MethodGet, code(owed, 0), ""); status != http.StatusNotFound || apiErr.Code != CodeNoUPICode {
		t.Errorf("with no UPI address: %d %s", status, apiErr.Code)
	}
	svc, err := settings.New(settings.Options{DB: r.till.db})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.UpdatePayments(context.Background(), 1, settings.PaymentsInput{UPIAddress: "cafe@okbank", UPIPayee: "Filter Coffee"}); err != nil {
		t.Fatal(err)
	}

	read := func(t *testing.T, address string) upiCodeResponse {
		t.Helper()
		rec := send(r.handler, http.MethodGet, address, "", r.asStaff(r.staffToken))
		var got upiCodeResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); rec.Code != http.StatusOK || err != nil {
			t.Fatalf("%s: %d %s", address, rec.Code, rec.Body)
		}
		if cache := rec.Header().Get("Cache-Control"); cache != "no-store" {
			t.Errorf("%s: Cache-Control %q", address, cache)
		}
		return got
	}
	amountOf := func(t *testing.T, link string) string {
		t.Helper()
		u, err := url.Parse(link)
		if err != nil || u.Scheme != "upi" || u.Query().Get("pa") != "cafe@okbank" || u.Query().Get("pn") != "Filter Coffee" {
			t.Fatalf("link %q: %v", link, err)
		}
		return u.Query().Get("am")
	}

	tests := []struct {
		name    string
		address string
		wantSum int64
		wantAm  string
	}{
		{"the whole bill", code(owed, 0), owed, "120.60"},
		{"the whole bill and a tip", code(owed, 1000), owed + 1000, "130.60"},
		{"a part, no tip named", path + "/upi-code?amount=4200", 4200, "42.00"},
		{"a tip left empty", path + "/upi-code?amount=4200&tip=", 4200, "42.00"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := read(t, tt.address)
			if got.Amount.Minor != tt.wantSum || got.Amount.Currency != "INR" || got.Address != "cafe@okbank" || got.Payee != "Filter Coffee" {
				t.Errorf("code = %+v", got)
			}
			if am := amountOf(t, got.Link); am != tt.wantAm {
				t.Errorf("the link asks for %s, want %s", am, tt.wantAm)
			}
			// The picture is the link drawn, with its quiet band, and no other.
			drawn, err := qr.Encode([]byte(got.Link))
			if err != nil {
				t.Fatal(err)
			}
			if got.SVG != drawn.SVG(4) {
				t.Errorf("the picture is not the link drawn: %.80s", got.SVG)
			}
		})
	}

	refused := []struct {
		name    string
		address string
		status  int
		code    ErrorCode
		field   string
	}{
		{"a paisa more than the bill owes", code(owed+1, 0), http.StatusConflict, CodeOverTender, "amount"},
		{"no amount", path + "/upi-code", http.StatusBadRequest, CodeInvalidRequest, "amount"},
		{"nothing of the bill", code(0, 500), http.StatusBadRequest, CodeInvalidRequest, "amount"},
		{"an amount below nothing", code(-100, 0), http.StatusBadRequest, CodeInvalidRequest, "amount"},
		{"rupees with a point", code("126.00", 0), http.StatusBadRequest, CodeInvalidRequest, "amount"},
		{"an exponent", code("1e3", 0), http.StatusBadRequest, CodeInvalidRequest, "amount"},
		{"a plus sign", code("%2B100", 0), http.StatusBadRequest, CodeInvalidRequest, "amount"},
		{"a space before it", code("%20100", 0), http.StatusBadRequest, CodeInvalidRequest, "amount"},
		{"an amount past what a number holds", code("9223372036854775808", 0), http.StatusBadRequest, CodeInvalidRequest, "amount"},
		{"the largest amount there is, and a tip: the amount's fault", code("9223372036854775807", 1), http.StatusConflict, CodeOverTender, "amount"},
		{"a tip below nothing", code(owed, -1), http.StatusBadRequest, CodeInvalidRequest, "tip"},
		{"a tip that is not a number", code(owed, "ten"), http.StatusBadRequest, CodeInvalidRequest, "tip"},
		{"a tip past what a number holds", code(owed, "9223372036854775807"), http.StatusBadRequest, CodeInvalidRequest, "tip"},
		{"an order that is not there", "/api/v1/orders/ord_NOSUCHORDER1/upi-code?amount=100", http.StatusNotFound, CodeOrderNotFound, ""},
	}
	for _, tt := range refused {
		t.Run(tt.name, func(t *testing.T) {
			status, _, apiErr := r.call(t, http.MethodGet, tt.address, "")
			if status != tt.status || apiErr.Code != tt.code || apiErr.Field != tt.field {
				t.Errorf("%d %s field %q, want %d %s field %q", status, apiErr.Code, apiErr.Field, tt.status, tt.code, tt.field)
			}
		})
	}

	// Put aside, the order takes no payment and shows no code to pay by.
	r.ok(t, http.MethodPost, path+"/hold", "")
	if status, _, apiErr := r.call(t, http.MethodGet, code(owed, 0), ""); status != http.StatusConflict || apiErr.Code != CodeOrderHeld {
		t.Errorf("an order put aside: %d %s", status, apiErr.Code)
	}
	r.ok(t, http.MethodPost, path+"/resume", "")

	// Paid in part since the till keyed the whole: the old sum is refused
	// as its payment would be, and what is left is drawn.
	r.ok(t, http.MethodPost, path+"/payments", `{"method":"card","amount":{"minor":5000,"currency":"INR"}}`)
	if status, _, apiErr := r.call(t, http.MethodGet, code(owed, 0), ""); status != http.StatusConflict || apiErr.Code != CodeOverTender {
		t.Errorf("the whole bill once part is paid: %d %s", status, apiErr.Code)
	}
	if got := read(t, code(owed-5000, 0)); amountOf(t, got.Link) != "70.60" {
		t.Errorf("what is left: %s", got.Link)
	}

	// A code is for whoever is taking the payment: signed in, at the till.
	if rec := send(r.handler, http.MethodGet, code(owed-5000, 0), "", r.till.asDevice()); rec.Code != http.StatusUnauthorized {
		t.Errorf("with nobody signed in: %d %s", rec.Code, rec.Body)
	}
	if rec := send(r.handler, http.MethodPost, code(owed-5000, 0), "", r.asStaff(r.staffToken)); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("a POST: %d", rec.Code)
	}
}

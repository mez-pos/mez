package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// The buyers the till remembers, over the API (Phase 20 Task 36f1,
// ADR-642).

// invoiceTo rings two dosas to buyer and pays by card, which issues the
// invoice.
func (r *register) invoiceTo(t *testing.T, buyer string) {
	t.Helper()
	path := "/api/v1/orders/" + r.openOrder(t)
	r.ok(t, http.MethodPost, path+"/lines", dosas)
	named := r.ok(t, http.MethodPost, path+"/buyer", buyer)
	r.ok(t, http.MethodPost, path+"/payments", fmt.Sprintf(`{"method":"card","amount":{"minor":%d,"currency":"INR"}}`, named.Order.Totals.BalanceDue.Minor))
}

func (r *register) buyers(t *testing.T, typed string) []order.Buyer {
	t.Helper()
	rec := send(r.handler, http.MethodGet, "/api/v1/buyers?q="+url.QueryEscape(typed), "", r.asStaff(r.staffToken))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/buyers?q=%s: %d %s", typed, rec.Code, rec.Body)
	}
	// Always a list, never null: a screen maps over it.
	if !strings.Contains(rec.Body.String(), `"buyers":[`) {
		t.Fatalf("GET /api/v1/buyers?q=%s: %s, want a list", typed, rec.Body)
	}
	var got buyersResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	return got.Buyers
}

func TestTheTillIsOfferedTheBuyersItRemembers(t *testing.T) {
	r := newRegister(t)
	gstin := buyerGSTIN(t)
	want := order.Buyer{Name: "Acme Foods Pvt Ltd", Registration: gstin, Address: []string{"14 MG Road", "Pune 411001"}}
	if got := r.buyers(t, "27"); len(got) != 0 {
		t.Fatalf("before any invoice: %+v", got)
	}
	r.invoiceTo(t, fmt.Sprintf(`{"name":"Acme Foods Pvt Ltd","registration":%q,"address":["14 MG Road","Pune 411001"]}`, gstin))
	r.invoiceTo(t, `{"name":"Priya Nair"}`)

	for _, typed := range []string{"27", "27 aaacb", gstin, "ac", "ACME FOODS"} {
		if got := r.buyers(t, typed); len(got) != 1 || !reflect.DeepEqual(got[0], want) {
			t.Errorf("typed %q: %+v, want %+v", typed, got, want)
		}
	}
	// Too little typed, nothing typed, a name with no number, a middle.
	for _, typed := range []string{"", "2", "a", "Priya", "Foods"} {
		if got := r.buyers(t, typed); len(got) != 0 {
			t.Errorf("typed %q: %+v, want nobody", typed, got)
		}
	}
	// The address of a buyer with none is left out, not an empty list.
	r.invoiceTo(t, fmt.Sprintf(`{"name":"Zenith Traders","registration":%q}`, "29AABCZ1234C1Z"+checkCharOf(t, "29AABCZ1234C1Z")))
	rec := send(r.handler, http.MethodGet, "/api/v1/buyers?q=zen", "", r.asStaff(r.staffToken))
	if !strings.Contains(rec.Body.String(), `"name":"Zenith Traders"`) || strings.Contains(rec.Body.String(), "address") {
		t.Errorf("a buyer with no address: %s", rec.Body)
	}
}

// checkCharOf is the check character of a GSTIN's first fourteen.
func checkCharOf(t *testing.T, first14 string) string {
	t.Helper()
	c, ok := tax.GSTINCheckChar(first14)
	if !ok {
		t.Fatalf("%q is not fourteen of a GSTIN's characters", first14)
	}
	return string(c)
}

func TestABuyerIsForgottenOverHTTP(t *testing.T) {
	r := newRegister(t)
	gstin := buyerGSTIN(t)
	r.invoiceTo(t, fmt.Sprintf(`{"name":"Acme Foods Pvt Ltd","registration":%q}`, gstin))

	// The cashier who rings the bills may read the buyers and not forget
	// one: that is for whoever keeps the venue's settings, here the owner.
	if rec := send(r.handler, http.MethodPost, "/api/v1/buyers/forget", `{"registration":"`+gstin+`"}`, r.asStaff(r.staffToken)); rec.Code != http.StatusForbidden {
		t.Fatalf("a cashier forgetting a buyer: %d %s, want 403", rec.Code, rec.Body)
	}
	if got := r.buyers(t, "27"); len(got) != 1 {
		t.Fatalf("after a refused forget the till offers %+v", got)
	}
	owner := r.signInAs(t, "stf_PRIYA001", r.ownerPIN).Token
	forget := func(body string) (int, forgetBuyerResponse, Error) {
		t.Helper()
		rec := send(r.handler, http.MethodPost, "/api/v1/buyers/forget", body, r.asStaff(owner))
		var out forgetBuyerResponse
		var apiErr struct {
			Error Error `json:"error"`
		}
		if rec.Code == http.StatusOK {
			if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
		} else if err := json.Unmarshal(rec.Body.Bytes(), &apiErr); err != nil {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		return rec.Code, out, apiErr.Error
	}
	if status, _, apiErr := forget(`{"registration":"` + gstin + `","name":"Acme"}`); status != http.StatusBadRequest || apiErr.Code != CodeInvalidRequest {
		t.Errorf("a field the endpoint does not take: %d %s", status, apiErr.Code)
	}
	if status, _, apiErr := forget(`{"registration":"  "}`); status != http.StatusUnprocessableEntity || apiErr.Code != CodeBuyerRegistrationInvalid || apiErr.Field != "registration" {
		t.Errorf("no number given: %d %s %q, want 422 %s registration", status, apiErr.Code, apiErr.Field, CodeBuyerRegistrationInvalid)
	}
	// As keyed: small letters and spaces.
	if status, out, _ := forget(`{"registration":" ` + strings.ToLower(gstin[:7]) + " " + gstin[7:] + `"}`); status != http.StatusOK || !out.Forgotten {
		t.Fatalf("forgetting: %d %+v", status, out)
	}
	if got := r.buyers(t, "27"); len(got) != 0 {
		t.Errorf("a forgotten buyer is still offered: %+v", got)
	}
	if status, out, _ := forget(`{"registration":"` + gstin + `"}`); status != http.StatusOK || out.Forgotten {
		t.Errorf("forgetting twice: %d %+v, want 200 and nothing forgotten", status, out)
	}
}

func TestTheBuyersAreGuarded(t *testing.T) {
	r := newRegister(t)
	if rec := send(r.handler, http.MethodGet, "/api/v1/buyers?q=27", "", r.asDevice()); rec.Code != http.StatusUnauthorized {
		t.Errorf("the buyers with nobody signed in: %d", rec.Code)
	}
	if rec := send(r.handler, http.MethodPost, "/api/v1/buyers/forget", `{"registration":"27AAACB1234C1ZF"}`, r.asDevice()); rec.Code != http.StatusUnauthorized {
		t.Errorf("forgetting with nobody signed in: %d", rec.Code)
	}
	if rec := send(r.handler, http.MethodPost, "/api/v1/buyers", `{}`, r.asStaff(r.staffToken)); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /api/v1/buyers: %d, want 405", rec.Code)
	}
	if rec := send(r.handler, http.MethodGet, "/api/v1/buyers/forget", "", r.asStaff(r.staffToken)); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /api/v1/buyers/forget: %d, want 405", rec.Code)
	}

	// The kitchen's role holds kitchen.view alone: it reads no buyers and
	// forgets none.
	if _, err := r.db.Writer().ExecContext(context.Background(),
		`UPDATE staff SET role_id = (SELECT id FROM roles WHERE name = 'kitchen') WHERE public_id = 'stf_ASHA0001'`); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		method, path, body string
		needs              auth.Permission
	}{
		{http.MethodGet, "/api/v1/buyers?q=27", "", auth.PermOrderEdit},
		{http.MethodPost, "/api/v1/buyers/forget", `{"registration":"27AAACB1234C1ZF"}`, auth.PermSettingsEdit},
	} {
		rec := send(r.handler, c.method, c.path, c.body, r.asStaff(r.staffToken))
		var apiErr struct {
			Error Error `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &apiErr); rec.Code != http.StatusForbidden || err != nil || apiErr.Error.Field != string(c.needs) {
			t.Errorf("%s %s without %s: %d %s", c.method, c.path, c.needs, rec.Code, rec.Body)
		}
	}
}

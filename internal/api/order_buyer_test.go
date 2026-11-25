package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"testing"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// A buyer on a bill, over the API (Phase 20 Task 36b2, ADR-633 to ADR-635).

// buyerGSTIN is a registered buyer's number, of another State than the
// venue's 29, with its check character worked out.
func buyerGSTIN(t *testing.T) string {
	t.Helper()
	c, ok := tax.GSTINCheckChar("27AAACB1234C1Z")
	if !ok {
		t.Fatal("the fixture's GSTIN has no check character")
	}
	return "27AAACB1234C1Z" + string(c)
}

const dosas = `{"item_id":1,"name":"Masala dosa","qty":2,"unit_price":{"minor":12000,"currency":"INR"},"station":"kitchen","course":1,"tax_rate":5000,"hsn":"996331"}`

func TestABuyerOverHTTP(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)
	path := "/api/v1/orders/" + id
	gstin := buyerGSTIN(t)
	want := order.Buyer{Name: "Acme Foods Pvt Ltd", Registration: gstin, Address: []string{"14 MG Road", "Pune 411001"}}

	opened := r.ok(t, http.MethodPost, path+"/lines", dosas)
	// Before anyone is named the order says what a buyer's number is
	// called here, so the till's sheet can ask for it by name.
	if opened.Order.Buyer != nil || opened.Order.BuyerRegistrationLabel != "GSTIN" {
		t.Fatalf("before a buyer: %+v, label %q; want none and GSTIN", opened.Order.Buyer, opened.Order.BuyerRegistrationLabel)
	}

	// As a cashier keys it: small letters, groups, a blank line.
	typed := fmt.Sprintf(`{"name":"  Acme  Foods Pvt Ltd ","registration":" %s ","address":["14 MG Road\nPune 411001",""]}`,
		"27 aaacb 1234 c 1z"+string(gstin[14]))
	status, res, apiErr := r.call(t, http.MethodPost, path+"/buyer", typed)
	if status != http.StatusOK {
		t.Fatalf("naming a buyer: %d %+v", status, apiErr)
	}
	if res.Order.Buyer == nil || !reflect.DeepEqual(*res.Order.Buyer, want) {
		t.Fatalf("the order's buyer = %+v, want %+v", res.Order.Buyer, want)
	}
	if len(res.Events) != 1 || res.Events[0].Type != order.TypeBuyerSet {
		t.Errorf("events = %+v, want one buyer.set", res.Events)
	}
	if got := r.read(t, id); got.Buyer == nil || got.Buyer.Registration != gstin || got.Totals != opened.Order.Totals {
		t.Errorf("read back: buyer %+v, totals %+v (were %+v)", got.Buyer, got.Totals, opened.Order.Totals)
	}

	// Replaced whole, then taken off, then named again.
	res = r.ok(t, http.MethodPost, path+"/buyer", `{"name":"Priya Nair"}`)
	if b := res.Order.Buyer; b == nil || b.Name != "Priya Nair" || b.Registration != "" || b.Address != nil {
		t.Fatalf("after a second buyer: %+v", b)
	}
	res = r.ok(t, http.MethodPost, path+"/buyer/remove", ``)
	if res.Order.Buyer != nil || res.Events[0].Type != order.TypeBuyerCleared {
		t.Fatalf("after a remove: %+v, %+v", res.Order.Buyer, res.Events)
	}
	if status, _, apiErr := r.call(t, http.MethodPost, path+"/buyer/remove", ``); status != http.StatusConflict || apiErr.Code != CodeNoBuyer {
		t.Errorf("a remove with nobody named: %d %s, want 409 %s", status, apiErr.Code, CodeNoBuyer)
	}
	r.ok(t, http.MethodPost, path+"/buyer", typed)

	// Paid: the invoice on the order names them, and so does the invoice
	// read for the preview, from its own snapshot.
	due := r.read(t, id).Totals.BalanceDue
	paid := r.ok(t, http.MethodPost, path+"/payments", fmt.Sprintf(`{"method":"card","amount":{"minor":%d,"currency":"INR"}}`, due.Minor))
	if len(paid.Order.Invoices) != 1 || paid.Order.Invoices[0].Buyer == nil || !reflect.DeepEqual(*paid.Order.Invoices[0].Buyer, want) {
		t.Fatalf("the order's invoice = %+v, want it to name %+v", paid.Order.Invoices, want)
	}
	rec := send(r.handler, http.MethodGet, fmt.Sprintf("%s/invoices/%d", path, paid.Order.Invoices[0].Seq), "", r.asStaff(r.staffToken))
	var inv issuedInvoiceResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &inv) != nil || inv.Prices == nil || inv.Prices.Buyer == nil ||
		!reflect.DeepEqual(*inv.Prices.Buyer, want) {
		t.Fatalf("the invoice read: %d %s", rec.Code, rec.Body)
	}
	if inv.Prices.Seller.StateCode != "29" {
		t.Errorf("place of supply %q, want the venue's whoever the buyer is", inv.Prices.Seller.StateCode)
	}
	// The preview is told what the number is called (36c2): no screen
	// works a word out from a profile's code.
	if inv.BuyerRegistrationLabel != "GSTIN" {
		t.Errorf("the invoice read calls its buyer's number %q, want GSTIN", inv.BuyerRegistrationLabel)
	}

	// Once invoiced the bill takes no buyer and gives none up.
	for _, c := range []struct{ path, body string }{{path + "/buyer", `{"name":"Priya Nair"}`}, {path + "/buyer/remove", ``}} {
		if status, _, apiErr := r.call(t, http.MethodPost, c.path, c.body); status != http.StatusConflict || apiErr.Code != CodeOrderInvoiced {
			t.Errorf("%s on an invoiced bill: %d %s, want 409 %s", c.path, status, apiErr.Code, CodeOrderInvoiced)
		}
	}

	// A credit note on it is to the same buyer.
	r.ok(t, http.MethodPost, path+"/close", ``)
	tender := paid.Order.Tenders[0].ID
	credited := r.ok(t, http.MethodPost, path+"/credit-notes", fmt.Sprintf(
		`{%s,"credit":{"lines":[{"line_id":2,"qty":1}]},"refunds":[{"payment_id":%d,"amount":{"minor":12600,"currency":"INR"}}],"reason":"cold"}`,
		r.override(), tender))
	if len(credited.Order.Credits) != 1 || credited.Order.Credits[0].Buyer == nil || !reflect.DeepEqual(*credited.Order.Credits[0].Buyer, want) {
		t.Errorf("the credit note = %+v, want it to name %+v", credited.Order.Credits, want)
	}
	var note *order.CreditNoteIssued
	for _, e := range credited.Events {
		if p, ok := e.Payload.(order.CreditNoteIssued); ok {
			note = &p
		}
	}
	if note == nil || note.Buyer == nil || note.Buyer.Registration != gstin {
		t.Errorf("the credit note's event names %+v", note)
	}

	// The venue has since moved to another profile: the invoice still calls
	// its buyer's number what it was issued as, by its own snapshot.
	if _, err := r.db.Writer().ExecContext(context.Background(), `UPDATE venues SET tax_profile = 'vat_uk', tax_registration_id = 'GB123456789' WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	rec = send(r.handler, http.MethodGet, fmt.Sprintf("%s/invoices/%d", path, paid.Order.Invoices[0].Seq), "", r.asStaff(r.staffToken))
	var later issuedInvoiceResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &later) != nil || later.BuyerRegistrationLabel != "GSTIN" {
		t.Errorf("read after the venue changed profile: %d, the number is called %q, want GSTIN: %s", rec.Code, later.BuyerRegistrationLabel, rec.Body)
	}
}

// TestEveryBuyerRefusalHasACodeAndAField: each thing wrong with a buyer is
// a code of its own, in words a till can show, under the box it is about.
func TestEveryBuyerRefusalHasACodeAndAField(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)
	path := "/api/v1/orders/" + id
	gstin := buyerGSTIN(t)
	slip := gstin[:5] + "X" + gstin[6:]

	tests := []struct {
		name   string
		path   string
		body   string
		status int
		code   ErrorCode
		field  string
	}{
		{"no name", path + "/buyer", `{"registration":"` + gstin + `"}`, http.StatusUnprocessableEntity, CodeBuyerNameInvalid, "name"},
		{"a name of spaces", path + "/buyer", `{"name":"   "}`, http.StatusUnprocessableEntity, CodeBuyerNameInvalid, "name"},
		{"a name too long", path + "/buyer", fmt.Sprintf(`{"name":%q}`, fmt.Sprintf("%0101d", 7)), http.StatusUnprocessableEntity, CodeBuyerNameInvalid, "name"},
		{"four address lines", path + "/buyer", `{"name":"Acme","address":["a","b","c","d"]}`, http.StatusUnprocessableEntity, CodeBuyerAddressInvalid, "address"},
		{"a number one character off", path + "/buyer", `{"name":"Acme","registration":"` + slip + `"}`, http.StatusUnprocessableEntity, CodeBuyerRegistrationInvalid, "registration"},
		{"a number with a hyphen", path + "/buyer", `{"name":"Acme","registration":"27-AAACB-1234"}`, http.StatusUnprocessableEntity, CodeBuyerRegistrationInvalid, "registration"},
		{"the venue's own number", path + "/buyer", `{"name":"Filter Coffee House","registration":"29abcde1234f1zw"}`, http.StatusUnprocessableEntity, CodeBuyerIsSeller, "registration"},
		// Refused by the order itself, the field names the event that was refused.
		{"a remove with nobody named", path + "/buyer/remove", ``, http.StatusConflict, CodeNoBuyer, "buyer.cleared"},
		{"a field the endpoint does not take", path + "/buyer", `{"name":"Acme","phone":"98450 00000"}`, http.StatusBadRequest, CodeInvalidRequest, ""},
		{"a body that is not JSON", path + "/buyer", `{`, http.StatusBadRequest, CodeInvalidRequest, ""},
		{"an order that does not exist", "/api/v1/orders/ord_NOSUCH01/buyer", `{"name":"Acme"}`, http.StatusNotFound, CodeOrderNotFound, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, _, apiErr := r.call(t, http.MethodPost, tt.path, tt.body)
			if status != tt.status || apiErr.Code != tt.code {
				t.Fatalf("%d %s (%s), want %d %s", status, apiErr.Code, apiErr.Message, tt.status, tt.code)
			}
			if tt.field != "" && apiErr.Field != tt.field {
				t.Errorf("field %q, want %q", apiErr.Field, tt.field)
			}
			if apiErr.Message == "" {
				t.Error("an error with no message for the cashier to read")
			}
		})
	}
	if got := r.read(t, id); got.Buyer != nil {
		t.Errorf("a refused buyer was kept: %+v", got.Buyer)
	}

	// A number at a venue that charges no tax.
	t.Run("a number where a buyer has none", func(t *testing.T) {
		if _, err := r.db.Writer().ExecContext(context.Background(), `UPDATE venues SET tax_profile = 'none' WHERE id = 1`); err != nil {
			t.Fatal(err)
		}
		untaxed := r.openOrder(t)
		if got := r.read(t, untaxed); got.BuyerRegistrationLabel != "" {
			t.Errorf("an untaxed order's label for a buyer's number: %q, want none", got.BuyerRegistrationLabel)
		}
		status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+untaxed+"/buyer", `{"name":"Acme","registration":"`+gstin+`"}`)
		if status != http.StatusUnprocessableEntity || apiErr.Code != CodeBuyerRegistrationNotTaken || apiErr.Field != "registration" {
			t.Errorf("%d %s %q, want 422 %s registration", status, apiErr.Code, apiErr.Field, CodeBuyerRegistrationNotTaken)
		}
		// A name and an address go on any bill.
		res := r.ok(t, http.MethodPost, "/api/v1/orders/"+untaxed+"/buyer", `{"name":"Acme","address":["14 MG Road"]}`)
		if res.Order.Buyer == nil || res.Order.Buyer.Name != "Acme" {
			t.Errorf("a name at an untaxed venue: %+v", res.Order.Buyer)
		}
	})
}

func TestABuyerIsGuardedAndIdempotent(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)
	path := "/api/v1/orders/" + id

	for _, p := range []string{path + "/buyer", path + "/buyer/remove"} {
		if rec := send(r.handler, http.MethodPost, p, `{"name":"Acme"}`, r.asDevice()); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s with nobody signed in: %d", p, rec.Code)
		}
		if rec := send(r.handler, http.MethodGet, p, "", r.asStaff(r.staffToken)); rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("GET %s: %d, want 405", p, rec.Code)
		}
	}

	status, first, _ := r.callKeyed(t, http.MethodPost, path+"/buyer", `{"name":"Acme"}`, "buyer-key-1")
	_, again, _ := r.callKeyed(t, http.MethodPost, path+"/buyer", `{"name":"Acme"}`, "buyer-key-1")
	if status != http.StatusOK || first.Replayed || !again.Replayed || again.Order.LastSeq != first.Order.LastSeq {
		t.Errorf("a retry under one key: %d, replayed %v then %v, seq %d then %d", status, first.Replayed, again.Replayed, first.Order.LastSeq, again.Order.LastSeq)
	}
	if status, _, apiErr := r.callKeyed(t, http.MethodPost, path+"/buyer", `{"name":"Priya Nair"}`, "buyer-key-1"); status != http.StatusConflict || apiErr.Code != CodeIdempotencyKeyReused {
		t.Errorf("one key, two buyers: %d %s", status, apiErr.Code)
	}

	// Whoever cannot work the order cannot name its buyer: the kitchen's
	// role holds kitchen.view alone.
	if _, err := r.db.Writer().ExecContext(context.Background(),
		`UPDATE staff SET role_id = (SELECT id FROM roles WHERE name = 'kitchen') WHERE public_id = 'stf_ASHA0001'`); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{path + "/buyer", path + "/buyer/remove"} {
		status, _, apiErr := r.call(t, http.MethodPost, p, `{"name":"Acme"}`)
		if status != http.StatusForbidden || apiErr.Field != string(auth.PermOrderEdit) {
			t.Errorf("%s without order.edit: %d %+v, want 403 naming %s", p, status, apiErr, auth.PermOrderEdit)
		}
	}
}

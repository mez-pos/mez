package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/menu"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// register is a till with an order service behind it: a GST cafe, a paired
// terminal, Asha the cashier signed in, Priya the owner to authorise what
// Asha cannot do alone, and the menu the till rings from.
type register struct {
	*till
	staffToken string
	ownerPIN   string
	menu       *tillMenu
}

func newRegister(t *testing.T) *register {
	t.Helper()
	w := newTill(t)

	// The venue this till was seeded with is untaxed; give it GST, which is
	// what makes the totals worth asserting.
	ctx := context.Background()
	err := w.db.WriteTx(ctx, func(q *gen.Queries) error {
		if _, err := q.UpdateVenue(ctx, gen.UpdateVenueParams{
			ID: 1, Name: "Filter Coffee House", LegalName: "Filter Coffee House",
			Timezone: "Asia/Kolkata", FinancialYearStartMonth: 4,
			TaxProfile: "gst_in", TaxRegistrationID: "29ABCDE1234F1ZW",
			CashRoundingStepMinor: 1, UpdatedAt: seededAt,
		}); err != nil {
			return err
		}
		for key, value := range map[string]string{
			svcorder.SettingTaxStateCode: "29",
			svcorder.SettingTaxPricing:   "exclusive",
		} {
			if err := q.SetSetting(ctx, gen.SetSettingParams{VenueID: 1, Key: key, Value: value, UpdatedAt: seededAt}); err != nil {
				return err
			}
		}
		return seedTables(ctx, q, 1)
	})
	if err != nil {
		t.Fatalf("giving the venue GST and tables: %v", err)
	}
	w.openTestShift(t)

	orders, err := svcorder.New(svcorder.Options{DB: w.db})
	if err != nil {
		t.Fatal(err)
	}
	r := &register{till: w, ownerPIN: "2468", menu: newTillMenu()}
	r.rebuild(t, WithOrders(orders))
	r.staffToken = w.signIn(t, "2468").Token
	return r
}

// rebuild is the till's, with the register's menu always among the options:
// a till's lines are priced from it, and without one they are not mounted.
func (r *register) rebuild(t *testing.T, extra ...Option) {
	t.Helper()
	r.till.rebuild(t, append([]Option{WithMenus(r.menu)}, extra...)...)
}

// openTestShift opens the venue's shift behind the API's back: an order
// is refused without one (ADR-094).
func (w *till) openTestShift(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	err := w.db.WriteTx(ctx, func(q *gen.Queries) error {
		_, err := q.CreateShift(ctx, gen.CreateShiftParams{
			PublicID: "shf_TILL0001", VenueID: 1, TradingDay: "2026-09-18", OpenedBy: 2, OpenedAt: seededAt,
		})
		return err
	})
	if err != nil {
		t.Fatalf("opening a shift: %v", err)
	}
}

// seedTables gives a venue an area with tables 1 to 10, whose ids are 1 to
// 10 in a fresh database, so an order can be opened at table 4.
func seedTables(ctx context.Context, q *gen.Queries, venueID int64) error {
	area, err := q.CreateArea(ctx, gen.CreateAreaParams{VenueID: venueID, Name: "Floor", CreatedAt: seededAt, UpdatedAt: seededAt})
	if err != nil {
		return err
	}
	for i := int64(1); i <= 10; i++ {
		if _, err := q.CreateTable(ctx, gen.CreateTableParams{
			VenueID: venueID, AreaID: area, Name: fmt.Sprint(i), Seats: 4, Shape: "square", X: i - 1, Y: 0,
			CreatedAt: seededAt, UpdatedAt: seededAt,
		}); err != nil {
			return err
		}
	}
	return nil
}

// call sends a request as the signed-in cashier.
func (r *register) call(t *testing.T, method, path, body string) (int, commandResponse, Error) {
	t.Helper()
	return r.callWith(t, method, path, body, r.asStaff(r.staffToken))
}

// callKeyed sends a request carrying an idempotency key.
func (r *register) callKeyed(t *testing.T, method, path, body, key string) (int, commandResponse, Error) {
	t.Helper()
	header := r.asStaff(r.staffToken)
	header[HeaderIdempotencyKey] = key
	return r.callWith(t, method, path, body, header)
}

func (r *register) callWith(t *testing.T, method, path, body string, header map[string]string) (int, commandResponse, Error) {
	t.Helper()
	if isAddLine(method, path) {
		r.menu.echoLine(body)
	}
	rec := send(r.handler, method, path, body, header)
	if rec.Code >= 400 {
		return rec.Code, commandResponse{}, errorOf(t, rec)
	}
	var out commandResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("%s %s: %v: %s", method, path, err, rec.Body)
	}
	return rec.Code, out, Error{}
}

// ok runs a request that must succeed and returns the order it answered.
func (r *register) ok(t *testing.T, method, path, body string) commandResponse {
	t.Helper()
	status, res, apiErr := r.call(t, method, path, body)
	if status >= 400 {
		t.Fatalf("%s %s: %d %+v", method, path, status, apiErr)
	}
	return res
}

// read is the order as a GET answers it: the order itself, where a command
// answers it inside its envelope (so ok's Order is empty for a GET).
func (r *register) read(t *testing.T, id string) orderResponse {
	t.Helper()
	rec := send(r.handler, http.MethodGet, "/api/v1/orders/"+id, "", r.asStaff(r.staffToken))
	if rec.Code != http.StatusOK {
		t.Fatalf("reading order %s: %d %s", id, rec.Code, rec.Body)
	}
	var out orderResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.ID != id {
		t.Fatalf("reading order %s: %v: %s", id, err, rec.Body)
	}
	return out
}

// override is a manager's authorisation, as a request body fragment.
func (r *register) override() string {
	return `"authorised_by":"stf_PRIYA001","pin":"` + r.ownerPIN + `"`
}

// openOrder opens one and returns its public ID.
func (r *register) openOrder(t *testing.T) string {
	t.Helper()
	// Tests open several at table 4, each a party of its own, so on purpose
	// (EC-10, ADR-578); the refusal itself is TestASecondOrderAtATableOverHTTP's.
	status, res, apiErr := r.call(t, http.MethodPost, "/api/v1/orders", `{"channel":"counter","table_id":4,"covers":2,"another_party":true}`)
	if status != http.StatusCreated {
		t.Fatalf("open: %d %+v", status, apiErr)
	}
	return res.Order.ID
}

// TestASaleOverHTTP is the phase's done-when, over the API: open an order,
// add lines, send the kitchen its ticket, split the bill, close it, and find
// the invoice on the order that comes back.
func TestASaleOverHTTP(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)

	res := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines",
		`{"item_id":1,"name":"Masala dosa","qty":2,"unit_price":{"minor":12000,"currency":"INR"},"station":"kitchen","tax_rate":5000,"hsn":"996331"}`)
	if len(res.Order.Lines) != 1 || res.Order.Lines[0].Qty != 2 || len(res.Events) != 1 {
		t.Fatalf("after one line: %+v", res.Order)
	}
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines",
		`{"item_id":2,"name":"Filter coffee","qty":3,"unit_price":{"minor":4000,"currency":"INR"},"station":"bar","tax_rate":5000,"hsn":"996331"}`)

	sent := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/tickets", `{"station":"kitchen"}`)
	if len(sent.Order.Tickets) != 1 || !sent.Order.Lines[0].Sent {
		t.Errorf("tickets = %+v", sent.Order.Tickets)
	}

	// 360.00 of food, 5% GST added at the till.
	if due := sent.Order.Totals.BalanceDue; due.Minor != 37800 || due.Currency != "INR" {
		t.Fatalf("balance due = %+v, want 378.00", due)
	}
	if sent.Order.Tax == nil || sent.Order.Tax.Tax.Minor != 1800 {
		t.Errorf("tax = %+v", sent.Order.Tax)
	}

	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/payments",
		`{"method":"cash","amount":{"minor":20000,"currency":"INR"},"tip":{"minor":0,"currency":"INR"}}`)
	paid := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/payments",
		`{"method":"card","amount":{"minor":17800,"currency":"INR"},"tip":{"minor":2000,"currency":"INR"},"reference":"AUTH 1"}`)
	if !paid.Order.Totals.BalanceDue.IsZero() || paid.Order.Totals.Tips.Minor != 2000 || len(paid.Order.Tenders) != 2 {
		t.Fatalf("after paying: %+v", paid.Order.Totals)
	}
	// The settling tender brings its invoice with it.
	if len(paid.Events) != 2 || len(paid.Order.Invoices) != 1 || paid.Order.Invoices[0].InvoiceNo != "INV/26-27/000001" {
		t.Errorf("settling tender: %d events, invoices %+v", len(paid.Events), paid.Order.Invoices)
	}

	closed := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/close", `{}`)
	if closed.Order.Status != "closed" || closed.Order.ClosedAt == nil {
		t.Fatalf("closed = %+v", closed.Order)
	}
	if len(closed.Order.Invoices) != 1 || closed.Order.Invoices[0].InvoiceNo != "INV/26-27/000001" {
		t.Errorf("invoices = %+v", closed.Order.Invoices)
	}
	if len(closed.Events) != 1 {
		t.Errorf("close appended %d events, want only the close", len(closed.Events))
	}

	// And the order reads back the same as the last command answered.
	rec := send(r.handler, http.MethodGet, "/api/v1/orders/"+id, "", r.asStaff(r.staffToken))
	var read orderResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &read); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("read back: %d %s (%v)", rec.Code, rec.Body, err)
	}
	if read.LastSeq != closed.Order.LastSeq || read.Totals != closed.Order.Totals {
		t.Errorf("the read differs from the command's answer")
	}
}

// TestTheRestOfTheCommands covers every remaining endpoint once, including
// the five that need a manager.
func TestTheRestOfTheCommands(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)
	line := func(n int) string {
		return fmt.Sprintf(`{"item_id":%d,"name":"Dish %d","qty":2,"unit_price":{"minor":10000,"currency":"INR"},"station":"kitchen","course":%d,"tax_rate":5000,"hsn":"996331"}`, n, n, n)
	}
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", line(1)) // line 2
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", line(2)) // line 3
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", line(3)) // line 4

	res := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines/2/qty", `{"from":2,"to":1}`)
	if res.Order.Lines[0].Qty != 1 {
		t.Errorf("qty = %d", res.Order.Lines[0].Qty)
	}
	res = r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines/3/void",
		`{`+r.override()+`,"reason_code":"wrong_item"}`)
	if res.Order.Lines[1].Status != "voided" || res.Order.Lines[1].AuthorisedBy != 2 {
		t.Errorf("voided line = %+v", res.Order.Lines[1])
	}
	res = r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines/4/comp",
		`{`+r.override()+`,"reason_code":"regular"}`)
	if res.Order.Lines[2].Status != "comped" {
		t.Errorf("comped line = %+v", res.Order.Lines[2])
	}
	res = r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/discounts",
		`{`+r.override()+`,"scope":"order","kind":"pct","basis_points":1000,"reason":"regular"}`)
	if len(res.Order.Discounts) != 1 || res.Order.Discounts[0].Value.Minor != 1000 {
		t.Errorf("discounts = %+v", res.Order.Discounts)
	}
	// Taken off again (ADR-373): a manager's, and the order shows no
	// discount; given once more for the rest of the walk.
	seq := res.Order.Discounts[0].Seq
	res = r.ok(t, http.MethodPost, fmt.Sprintf("/api/v1/orders/%s/discounts/%d/remove", id, seq),
		`{`+r.override()+`,"reason":"entered_in_error"}`)
	if len(res.Order.Discounts) != 0 || res.Order.Totals.OrderDiscounts.Minor != 0 {
		t.Errorf("after removing the discount: %+v, %+v", res.Order.Discounts, res.Order.Totals)
	}
	if status, _, apiErr := r.call(t, http.MethodPost, fmt.Sprintf("/api/v1/orders/%s/discounts/%d/remove", id, seq), `{`+r.override()+`}`); status < 400 {
		t.Errorf("removing it twice: %d %+v", status, apiErr)
	}
	res = r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/discounts",
		`{`+r.override()+`,"scope":"order","kind":"pct","basis_points":1000,"reason":"regular"}`)
	if len(res.Order.Discounts) != 1 || res.Order.Discounts[0].Value.Minor != 1000 {
		t.Errorf("discounts given again = %+v", res.Order.Discounts)
	}
	res = r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/notes", `{"scope":"line","line_id":2,"text":"no chilli"}`)
	if len(res.Order.Notes) != 1 {
		t.Errorf("notes = %+v", res.Order.Notes)
	}
	res = r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/courses/1/fire", ``)
	if !res.Order.Lines[0].CourseFired {
		t.Errorf("course 1 was not fired")
	}

	// Pay part, void that payment, pay the lot (which invoices), close,
	// reopen, refund.
	due := res.Order.Totals.BalanceDue
	pay := fmt.Sprintf(`{"method":"card","amount":{"minor":%d,"currency":"INR"}}`, due.Minor)
	res = r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/payments", `{"method":"card","amount":{"minor":100,"currency":"INR"}}`)
	tender := res.Order.Tenders[0].ID
	res = r.ok(t, http.MethodPost, fmt.Sprintf("/api/v1/orders/%s/payments/%d/void", id, tender),
		`{`+r.override()+`,"reason":"wrong card"}`)
	if res.Order.Tenders[0].Status != "voided" {
		t.Errorf("tender = %+v", res.Order.Tenders[0])
	}
	res = r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/payments", pay)
	tender = res.Order.Tenders[1].ID
	if len(res.Order.Invoices) != 1 {
		t.Fatalf("invoices = %+v", res.Order.Invoices)
	}
	status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+id+"/invoice", ``)
	if status != http.StatusConflict || apiErr.Code != CodeAlreadyInvoiced {
		t.Errorf("a second invoice: %d %s", status, apiErr.Code)
	}
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/close", ``)

	// A refund on the closed, invoiced bill is a credit note (ADR-083):
	// preview the figures, then issue it with a manager's approval.
	rec := send(r.handler, http.MethodPost, "/api/v1/orders/"+id+"/credit-notes/preview", `{"amount":{"minor":1000,"currency":"INR"}}`, r.asStaff(r.staffToken))
	var preview creditPlanResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &preview) != nil || preview.Total.Minor != 1000 {
		t.Fatalf("preview: %d %s", rec.Code, rec.Body)
	}
	res = r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/credit-notes", fmt.Sprintf(
		`{%s,"credit":{"amount":{"minor":1000,"currency":"INR"}},"refunds":[{"payment_id":%d,"amount":{"minor":1000,"currency":"INR"}}],"reason":"stale"}`,
		r.override(), tender))
	if len(res.Order.Credits) != 1 || res.Order.Credits[0].CreditNo != "CN/26-27/000001" || len(res.Order.Refunds) != 1 ||
		res.Order.Totals.Credited.Minor != 1000 || res.Order.Status != "closed" {
		t.Errorf("credit: %+v, refunds %+v, status %s", res.Order.Credits, res.Order.Refunds, res.Order.Status)
	}
	// A reopen, for a payment fix, keeps the invoice.
	res = r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/reopen",
		`{`+r.override()+`,"reason":"card reversed"}`)
	if res.Order.Status != "reopened" || !res.Order.Invoiced {
		t.Errorf("status = %s, invoiced %v", res.Order.Status, res.Order.Invoiced)
	}
}

// TestEveryErrorShape is the other half of the contract: what a client is
// told when the bill will not allow something.
func TestEveryErrorShape(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines",
		`{"item_id":1,"name":"Dosa","qty":1,"unit_price":{"minor":10000,"currency":"INR"},"station":"kitchen","tax_rate":5000,"hsn":"996331"}`)

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		status int
		code   ErrorCode
	}{
		{"an order that does not exist", http.MethodGet, "/api/v1/orders/ord_NOSUCH01", "", http.StatusNotFound, CodeOrderNotFound},
		{"a command on an order that does not exist", http.MethodPost, "/api/v1/orders/ord_NOSUCH01/notes", `{"scope":"order","text":"x"}`, http.StatusNotFound, CodeOrderNotFound},
		{"a line that does not exist", http.MethodPost, "/api/v1/orders/" + id + "/lines/99/void", `{` + r.override() + `,"reason_code":"x"}`, http.StatusConflict, CodeLineNotFound},
		{"a quantity that changed underneath", http.MethodPost, "/api/v1/orders/" + id + "/lines/2/qty", `{"from":9,"to":1}`, http.StatusConflict, CodeQtyMismatch},
		{"a tender larger than the bill", http.MethodPost, "/api/v1/orders/" + id + "/payments", `{"method":"cash","amount":{"minor":99999,"currency":"INR"}}`, http.StatusConflict, CodeOverTender},
		{"an invoice before the bill is settled", http.MethodPost, "/api/v1/orders/" + id + "/invoice", ``, http.StatusConflict, CodeBalanceDue},
		{"a course fired twice", http.MethodPost, "/api/v1/orders/" + id + "/courses/1/fire", ``, http.StatusConflict, CodeCourseAlreadyFired},
		{"a ticket for a station with nothing waiting", http.MethodPost, "/api/v1/orders/" + id + "/tickets", `{"station":"bar"}`, http.StatusConflict, CodeNothingToSend},
		{"a payment in another currency", http.MethodPost, "/api/v1/orders/" + id + "/payments", `{"method":"cash","amount":{"minor":100,"currency":"GBP"}}`, http.StatusUnprocessableEntity, CodeInvalidPayload},
		{"a line of none", http.MethodPost, "/api/v1/orders/" + id + "/lines", `{"item_id":1,"qty":0,"unit_price":{"minor":100,"currency":"INR"}}`, http.StatusUnprocessableEntity, CodeInvalidPayload},
		{"more on a line than a till may put there", http.MethodPost, "/api/v1/orders/" + id + "/lines/2/qty", `{"from":1,"to":1000}`, http.StatusBadRequest, CodeInvalidRequest},
		{"a line id that is not a number", http.MethodPost, "/api/v1/orders/" + id + "/lines/abc/qty", `{"from":1,"to":2}`, http.StatusBadRequest, CodeInvalidRequest},
		{"a body that is not JSON", http.MethodPost, "/api/v1/orders/" + id + "/notes", `{`, http.StatusBadRequest, CodeInvalidRequest},
		{"a field the endpoint does not take", http.MethodPost, "/api/v1/orders/" + id + "/notes", `{"scope":"order","text":"x","colour":"red"}`, http.StatusBadRequest, CodeInvalidRequest},
		{"a reopen of an order that is open", http.MethodPost, "/api/v1/orders/" + id + "/reopen", `{` + r.override() + `,"reason":"x"}`, http.StatusConflict, CodeOrderNotClosed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The course fired twice needs to have been fired once.
			if tt.code == CodeCourseAlreadyFired {
				r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/courses/1/fire", ``)
			}
			status, _, apiErr := r.call(t, tt.method, tt.path, tt.body)
			if status != tt.status || apiErr.Code != tt.code {
				t.Fatalf("%d %s, want %d %s", status, apiErr.Code, tt.status, tt.code)
			}
			if apiErr.Message == "" {
				t.Error("an error with no message for the cashier to read")
			}
		})
	}
}

// TestOrderRoutesAreGuarded checks the chain in front of every order route.
func TestOrderRoutesAreGuarded(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)

	t.Run("a device with nobody signed in", func(t *testing.T) {
		rec := send(r.handler, http.MethodPost, "/api/v1/orders", `{"channel":"counter"}`, r.asDevice())
		if rec.Code != http.StatusUnauthorized || errorOf(t, rec).Code != CodeSignInRequired {
			t.Errorf("%d %s", rec.Code, rec.Body)
		}
	})

	t.Run("no device at all", func(t *testing.T) {
		rec := send(r.handler, http.MethodGet, "/api/v1/orders/"+id, "", nil)
		if rec.Code != http.StatusUnauthorized || errorOf(t, rec).Code != CodeUnauthenticated {
			t.Errorf("%d %s", rec.Code, rec.Body)
		}
	})

	t.Run("a cashier voiding without a manager", func(t *testing.T) {
		status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+id+"/lines/2/void",
			`{"authorised_by":"stf_ASHA0001","pin":"2468","reason_code":"x"}`)
		if status != http.StatusForbidden || apiErr.Code != CodeForbidden {
			t.Errorf("%d %s", status, apiErr.Code)
		}
	})

	t.Run("a cashier authorising a refund as themselves", func(t *testing.T) {
		status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+id+"/refunds",
			`{"authorised_by":"stf_ASHA0001","pin":"2468","amount":{"minor":1,"currency":"INR"},"against_payment_id":1,"reason":"x"}`)
		if status != http.StatusForbidden || apiErr.Code != CodeForbidden {
			t.Errorf("%d %s", status, apiErr.Code)
		}
	})

	t.Run("a kitchen screen cannot work the register", func(t *testing.T) {
		// The kitchen role holds kitchen.view and nothing else, so the
		// caller's own permission is still checked on every route.
		if _, err := r.db.Writer().ExecContext(context.Background(),
			`UPDATE staff SET role_id = (SELECT id FROM roles WHERE name = 'kitchen') WHERE public_id = 'stf_ASHA0001'`); err != nil {
			t.Fatal(err)
		}
		status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+id+"/lines/2/void",
			`{`+r.override()+`,"reason_code":"x"}`)
		if status != http.StatusForbidden || apiErr.Field != string(auth.PermOrderOpen) {
			t.Errorf("%d %+v", status, apiErr)
		}
	})

	t.Run("another venue's order", func(t *testing.T) {
		second := newTill(t)
		rec := send(r.handler, http.MethodGet, "/api/v1/orders/"+id, "", second.asDevice())
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%d %s", rec.Code, rec.Body)
		}
	})

	t.Run("a method the route does not take", func(t *testing.T) {
		rec := send(r.handler, http.MethodDelete, "/api/v1/orders/"+id+"/close", "", r.asStaff(r.staffToken))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%d %s", rec.Code, rec.Body)
		}
	})
}

// TestIdempotencyKeyOverHTTP is the header doing its job: a terminal on
// flaky wifi retries a payment and is charged once.
func TestIdempotencyKeyOverHTTP(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines",
		`{"item_id":1,"name":"Dosa","qty":1,"unit_price":{"minor":10000,"currency":"INR"},"station":"kitchen","tax_rate":5000,"hsn":"996331"}`)
	pay := `{"method":"card","amount":{"minor":5000,"currency":"INR"}}`

	status, first, apiErr := r.callKeyed(t, http.MethodPost, "/api/v1/orders/"+id+"/payments", pay, "pay-1")
	if status != http.StatusOK || first.Replayed {
		t.Fatalf("first: %d %+v %+v", status, first.Replayed, apiErr)
	}
	status, again, _ := r.callKeyed(t, http.MethodPost, "/api/v1/orders/"+id+"/payments", pay, "pay-1")
	if status != http.StatusOK || !again.Replayed {
		t.Fatalf("retry: %d replayed=%v", status, again.Replayed)
	}
	if len(again.Order.Tenders) != 1 || !jsonEqual(t, first.Events, again.Events) {
		t.Errorf("the retry is not the first answer: %+v", again.Order.Tenders)
	}

	// The same key on a different request is refused.
	other := `{"method":"cash","amount":{"minor":1000,"currency":"INR"}}`
	status, _, apiErr = r.callKeyed(t, http.MethodPost, "/api/v1/orders/"+id+"/payments", other, "pay-1")
	if status != http.StatusConflict || apiErr.Code != CodeIdempotencyKeyReused {
		t.Errorf("%d %s", status, apiErr.Code)
	}

	// And an open repeated under one key opens one order.
	status, openedOnce, _ := r.callKeyed(t, http.MethodPost, "/api/v1/orders", `{"channel":"counter"}`, "open-1")
	if status != http.StatusCreated {
		t.Fatalf("open: %d", status)
	}
	status, openedTwice, _ := r.callKeyed(t, http.MethodPost, "/api/v1/orders", `{"channel":"counter"}`, "open-1")
	if status != http.StatusOK || !openedTwice.Replayed || openedTwice.Order.ID != openedOnce.Order.ID {
		t.Errorf("the repeated open made another order: %d %+v", status, openedTwice.Order.ID)
	}
}

// TestAVenueThatCannotSellSaysSo covers the setup failure a till can hit:
// GST configured with no state code.
func TestAVenueThatCannotSellSaysSo(t *testing.T) {
	r := newRegister(t)
	ctx := context.Background()
	if err := r.db.WriteTx(ctx, func(q *gen.Queries) error {
		return q.DeleteSetting(ctx, gen.DeleteSettingParams{VenueID: 1, Key: svcorder.SettingTaxStateCode})
	}); err != nil {
		t.Fatal(err)
	}
	status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders", `{"channel":"counter"}`)
	if status != http.StatusConflict || apiErr.Code != CodeVenueNotConfigured {
		t.Errorf("%d %s", status, apiErr.Code)
	}
}

// TestAVenueOfNoStateSaysSo (RS-9, ADR-722): a venue whose GST state is
// none the tax engine takes (a GSTIN of 99 made one before setup refused
// it) cannot price an order, and the till is told the venue is not set up
// to sell, not "internal error".
func TestAVenueOfNoStateSaysSo(t *testing.T) {
	r := newRegister(t)
	ctx := context.Background()
	if err := r.db.WriteTx(ctx, func(q *gen.Queries) error {
		return q.SetSetting(ctx, gen.SetSettingParams{VenueID: 1, Key: svcorder.SettingTaxStateCode, Value: "99", UpdatedAt: seededAt})
	}); err != nil {
		t.Fatal(err)
	}
	status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders", `{"channel":"counter"}`)
	if status != http.StatusConflict || apiErr.Code != CodeVenueNotConfigured {
		t.Errorf("%d %s, want 409 %s", status, apiErr.Code, CodeVenueNotConfigured)
	}
}

// TestWithoutTheOrderServiceTheRoutesDoNotExist keeps the mounting honest.
func TestWithoutTheOrderServiceTheRoutesDoNotExist(t *testing.T) {
	h := newTestServer(t, testConfig(), WithDevices(workingDevices{}), WithStaff(brokenStaff{})).Handler()
	for _, path := range []string{"/api/v1/orders", "/api/v1/orders/ord_X"} {
		if rec := send(h, http.MethodGet, path, "", bearerOf("nfd_anything")); rec.Code != http.StatusNotFound {
			t.Errorf("%s: %d, want 404", path, rec.Code)
		}
	}
}

// jsonEqual compares two values by their JSON, which is what a client sees.
func jsonEqual(t *testing.T, a, b any) bool {
	t.Helper()
	left, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	right, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	return string(left) == string(right)
}

// TestModifyALineOverHTTP: a line's modifiers change until the kitchen has
// it, a stale From is refused, and a sent line is refused with the code a
// terminal turns into "void it and add it again".
func TestModifyALineOverHTTP(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)
	const dairy = `{"modifier_id":3,"name":"Dairy","price":{"minor":0,"currency":"INR"}}`
	const oat = `{"modifier_id":4,"name":"Oat","price":{"minor":5000,"currency":"INR"}}`
	r.menu.stopEcho()
	r.menu.stock(menu.Item{
		ID: 5, Name: "Flat white", Price: inr(21000), Station: "bar", Course: 1, TaxRate: tax.RateFromBP(500), HSN: "996331", Groups: []int64{1},
	}, menu.ModifierGroup{ID: 1, Name: "Milk", MaxSelect: 1, Modifiers: []menu.Modifier{
		{ID: 3, Name: "Dairy", Price: inr(0)}, {ID: 4, Name: "Oat", Price: inr(5000)},
	}})
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines",
		`{"item_id":5,"name":"Flat white","qty":2,"unit_price":{"minor":21000,"currency":"INR"},"modifiers":[`+dairy+`],"station":"bar","course":1,"tax_rate":5000,"hsn":"996331"}`)

	res := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines/2/modifiers", `{"from":[`+dairy+`],"to":[`+oat+`]}`)
	line := res.Order.Lines[0]
	if len(line.Modifiers) != 1 || line.Modifiers[0].Name != "Oat" || line.Gross.Minor != 52000 {
		t.Fatalf("line after the change = %+v", line)
	}
	if len(res.Events) != 1 || res.Events[0].Type != "line.modified" {
		t.Errorf("events = %+v, want one line.modified", res.Events)
	}

	tests := []struct {
		name string
		body string
		code ErrorCode
	}{
		{"from modifiers the line no longer has", `{"from":[` + dairy + `],"to":[]}`, CodeModifiersMismatch},
		{"no change", `{"from":[` + oat + `],"to":[` + oat + `]}`, CodeInvalidPayload},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+id+"/lines/2/modifiers", tt.body)
			if status < 400 || apiErr.Code != tt.code {
				t.Errorf("status %d, code %q, want %q", status, apiErr.Code, tt.code)
			}
		})
	}

	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/tickets", `{"station":"bar","line_ids":[2]}`)
	status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+id+"/lines/2/modifiers", `{"from":[`+oat+`],"to":[`+dairy+`]}`)
	if status != http.StatusConflict || apiErr.Code != CodeLineInKitchen {
		t.Errorf("a sent line: status %d, code %q, want 409 line_in_kitchen", status, apiErr.Code)
	}
}

// TestRemoveALineRungUpByMistake: the cashier takes off a line nothing has
// happened to, with no manager, and the void records them and the reason.
// Once it has gone to the kitchen, or money is on the order, it needs a
// manager's void instead (ADR-073).
func TestRemoveALineRungUpByMistake(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)
	line := `{"item_id":1,"name":"Upma","qty":1,"unit_price":{"minor":9000,"currency":"INR"},"station":"kitchen","tax_rate":5000,"hsn":"996331"}`
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", line) // 2
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", line) // 3
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", line) // 4

	res := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines/2/remove", ``)
	removed := res.Order.Lines[0]
	if removed.Status != "voided" || removed.ReasonCode != "entered_in_error" || removed.AuthorisedBy == 0 {
		t.Fatalf("removed line = %+v", removed)
	}
	if len(res.Events) != 1 || res.Events[0].Type != "line.voided" || res.Events[0].ActorID != removed.AuthorisedBy {
		t.Errorf("events = %+v, want one line.voided by the caller", res.Events)
	}

	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/tickets", `{"station":"kitchen","line_ids":[3]}`)
	status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+id+"/lines/3/remove", ``)
	if status != http.StatusConflict || apiErr.Code != CodeNeedsApproval {
		t.Errorf("a sent line: %d %q, want 409 needs_approval", status, apiErr.Code)
	}

	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/payments", `{"method":"cash","amount":{"minor":1000,"currency":"INR"}}`)
	status, _, apiErr = r.call(t, http.MethodPost, "/api/v1/orders/"+id+"/lines/4/remove", ``)
	if status != http.StatusConflict || apiErr.Code != CodeNeedsApproval {
		t.Errorf("after a payment: %d %q, want 409 needs_approval", status, apiErr.Code)
	}

	status, _, apiErr = r.call(t, http.MethodPost, "/api/v1/orders/"+id+"/lines/2/remove", ``)
	if status != http.StatusConflict || (apiErr.Code != CodeLineNotActive && apiErr.Code != CodeNeedsApproval) {
		t.Errorf("removing twice: %d %q", status, apiErr.Code)
	}
}

func (r *register) openTickets(t *testing.T) openTicketsResponse {
	t.Helper()
	rec := send(r.handler, http.MethodGet, "/api/v1/orders", "", r.asStaff(r.staffToken))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /orders: %d %s", rec.Code, rec.Body)
	}
	var out openTicketsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestOpenTicketsHoldAndResume: the list shows every unclosed ticket,
// oldest first, with the venue's late threshold; a held ticket says so and
// takes nothing but notes until it is resumed (ADR-074).
func TestOpenTicketsHoldAndResume(t *testing.T) {
	r := newRegister(t)
	line := `{"item_id":1,"name":"Upma","qty":1,"unit_price":{"minor":9000,"currency":"INR"},"station":"kitchen","tax_rate":5000,"hsn":"996331"}`

	if got := r.openTickets(t); got.LateAfterMinutes != 20 || len(got.Orders) != 0 {
		t.Fatalf("an empty venue: %+v", got)
	}
	first := r.openOrder(t)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+first+"/lines", line)
	second := r.openOrder(t)

	list := r.openTickets(t)
	if len(list.Orders) != 2 || list.Orders[0].ID != first || list.Orders[1].ID != second {
		t.Fatalf("list = %+v", list.Orders)
	}
	if o := list.Orders[0]; o.Lines != 1 || o.Total.Minor == 0 || o.TableID != 4 || o.Covers != 2 || o.Status != "open" {
		t.Errorf("first ticket = %+v", o)
	}

	res := r.ok(t, http.MethodPost, "/api/v1/orders/"+first+"/hold", ``)
	if res.Order.Status != "held" || res.Events[0].Type != "order.held" {
		t.Fatalf("after hold: %s %+v", res.Order.Status, res.Events)
	}
	if got := r.openTickets(t).Orders[0].Status; got != "held" {
		t.Errorf("the list says %q", got)
	}
	tests := []struct {
		name, path, body string
		code             ErrorCode
	}{
		{"a line on a held ticket", "/lines", line, CodeOrderHeld},
		{"holding twice", "/hold", ``, CodeOrderHeld},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+first+tt.path, tt.body)
			if status != http.StatusConflict || apiErr.Code != tt.code {
				t.Errorf("%d %q, want 409 %q", status, apiErr.Code, tt.code)
			}
		})
	}
	r.ok(t, http.MethodPost, "/api/v1/orders/"+first+"/notes", `{"scope":"order","text":"back in five"}`)

	res = r.ok(t, http.MethodPost, "/api/v1/orders/"+first+"/resume", ``)
	if res.Order.Status != "open" {
		t.Errorf("after resume: %s", res.Order.Status)
	}
	status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+first+"/resume", ``)
	if status != http.StatusConflict || apiErr.Code != CodeOrderNotHeld {
		t.Errorf("resuming twice: %d %q", status, apiErr.Code)
	}

	// Closed tickets leave the list; a venue setting moves the threshold.
	r.ok(t, http.MethodPost, "/api/v1/orders/"+second+"/close", ``)
	if err := r.db.WriteTx(context.Background(), func(q *gen.Queries) error {
		return q.SetSetting(context.Background(), gen.SetSettingParams{
			VenueID: 1, Key: svcorder.SettingTicketLateMinutes, Value: "12", UpdatedAt: seededAt,
		})
	}); err != nil {
		t.Fatal(err)
	}
	list = r.openTickets(t)
	if len(list.Orders) != 1 || list.Orders[0].ID != first || list.LateAfterMinutes != 12 {
		t.Errorf("after closing one and setting 12 minutes: %+v", list)
	}
}

func TestLateAfterFallsBackToTwentyMinutes(t *testing.T) {
	r := newRegister(t)
	for _, v := range []string{"", "0", "-5", "ten", "601"} {
		if err := r.db.WriteTx(context.Background(), func(q *gen.Queries) error {
			return q.SetSetting(context.Background(), gen.SetSettingParams{
				VenueID: 1, Key: svcorder.SettingTicketLateMinutes, Value: v, UpdatedAt: seededAt,
			})
		}); err != nil {
			t.Fatal(err)
		}
		if got := r.openTickets(t).LateAfterMinutes; got != 20 {
			t.Errorf("setting %q gave %d minutes, want 20", v, got)
		}
	}
}

// TestAnOrdersHistory: every event, in order, with the names of the staff
// and devices they mention, and the venue's time zone (Task 6).
func TestAnOrdersHistory(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines",
		`{"item_id":1,"name":"Upma","qty":1,"unit_price":{"minor":9000,"currency":"INR"},"station":"kitchen","tax_rate":5000,"hsn":"996331"}`)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines/2/void", `{`+r.override()+`,"reason_code":"wrong_item"}`)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/notes", `{"scope":"order","text":"regular"}`)

	rec := send(r.handler, http.MethodGet, "/api/v1/orders/"+id+"/events", "", r.asStaff(r.staffToken))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var h historyResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &h); err != nil {
		t.Fatal(err)
	}
	var types []string
	for i, e := range h.Events {
		types = append(types, string(e.Type))
		if e.Seq != int64(i+1) {
			t.Errorf("event %d has seq %d", i, e.Seq)
		}
	}
	if got := strings.Join(types, ","); got != "order.opened,line.added,line.voided,note.added" {
		t.Errorf("events = %s", got)
	}
	named := func(list []nameResponse, id int64) string {
		for _, n := range list {
			if n.ID == id {
				return n.Name
			}
		}
		return ""
	}
	void := h.Events[2]
	if named(h.Staff, void.ActorID) == "" || named(h.Devices, void.DeviceID) == "" {
		t.Errorf("the void's actor %d or device %d has no name: %+v %+v", void.ActorID, void.DeviceID, h.Staff, h.Devices)
	}
	if p, ok := void.Payload.(order.LineVoided); !ok || named(h.Staff, p.AuthorisedBy) == "" {
		t.Errorf("the authoriser has no name: %+v", void.Payload)
	}
	if h.TimeZone != "Asia/Kolkata" {
		t.Errorf("time zone = %q", h.TimeZone)
	}

	rec = send(r.handler, http.MethodGet, "/api/v1/orders/ord_NOSUCH01/events", "", r.asStaff(r.staffToken))
	if rec.Code != http.StatusNotFound {
		t.Errorf("an unknown order: %d", rec.Code)
	}
}

// TestTablesOverHTTP: a ticket moves to a free table, joins another, lets
// it go, and every refusal comes back with its code (ADR-088).
func TestTablesOverHTTP(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t) // at table 4
	path := func(suffix string) string { return "/api/v1/orders/" + id + suffix }

	status, res, _ := r.call(t, http.MethodPost, path("/table"), `{"from":4,"to":6}`)
	if status != http.StatusOK || res.Order.TableID != 6 {
		t.Fatalf("move: %d %+v", status, res.Order)
	}
	_, res, _ = r.call(t, http.MethodPost, path("/tables/join"), `{"tables":[7,8]}`)
	if len(res.Order.Joined) != 2 || res.Order.Joined[0] != 7 {
		t.Fatalf("join: %+v", res.Order.Joined)
	}
	_, res, _ = r.call(t, http.MethodPost, path("/tables/part"), `{"tables":[8]}`)
	if len(res.Order.Joined) != 1 {
		t.Fatalf("part: %+v", res.Order.Joined)
	}

	other := r.openOrder(t) // a second party at table 4, now free again
	refusals := []struct {
		name, path, body string
		status           int
		code             ErrorCode
	}{
		{"onto a table in use", path("/table"), `{"from":6,"to":4}`, 409, CodeTableTaken},
		{"from a stale screen", path("/table"), `{"from":3,"to":9}`, 409, CodeTableMoved},
		{"onto no table", path("/table"), `{"from":6,"to":99}`, 422, CodeTableNotFound},
		{"joining a table in use", path("/tables/join"), `{"tables":[4]}`, 409, CodeTableTaken},
		{"parting a table never joined", path("/tables/part"), `{"tables":[9]}`, 409, CodeTableNotJoined},
		{"joining nothing", path("/tables/join"), `{"tables":[]}`, 422, CodeInvalidPayload},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			status, _, apiErr := r.call(t, http.MethodPost, tt.path, tt.body)
			if status != tt.status || apiErr.Code != tt.code {
				t.Errorf("%d %s, want %d %s", status, apiErr.Code, tt.status, tt.code)
			}
		})
	}
	_ = other
}

// TestASecondOrderAtATableOverHTTP (EC-10, ADR-578): an order at a table
// where a party sits is refused as table_taken, which the till words; one
// asked for as another_party opens; a table joined to a party's bill is
// refused either way.
func TestASecondOrderAtATableOverHTTP(t *testing.T) {
	r := newRegister(t)
	open := func(body string) (int, commandResponse, Error) {
		t.Helper()
		return r.call(t, http.MethodPost, "/api/v1/orders", body)
	}
	status, party, _ := open(`{"channel":"counter","table_id":5,"covers":2}`)
	if status != http.StatusCreated {
		t.Fatalf("seating table 5: %d", status)
	}
	if status, _, _ := r.call(t, http.MethodPost, "/api/v1/orders/"+party.Order.ID+"/tables/join", `{"tables":[6]}`); status != http.StatusOK {
		t.Fatalf("joining table 6: %d", status)
	}
	tests := []struct {
		name, body string
		status     int
		code       ErrorCode
	}{
		{"where a party sits", `{"channel":"counter","table_id":5,"covers":2}`, 409, CodeTableTaken},
		{"at a table joined to a party's bill", `{"channel":"counter","table_id":6,"covers":2}`, 409, CodeTableTaken},
		{"at a joined table, on purpose", `{"channel":"counter","table_id":6,"covers":2,"another_party":true}`, 409, CodeTableTaken},
		{"a second party, on purpose", `{"channel":"counter","table_id":5,"covers":3,"another_party":true}`, 201, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, res, apiErr := open(tt.body)
			if status != tt.status || apiErr.Code != tt.code {
				t.Fatalf("%d %s, want %d %s", status, apiErr.Code, tt.status, tt.code)
			}
			if status == http.StatusCreated && (res.Order.ID == party.Order.ID || res.Order.Covers != 3) {
				t.Errorf("the second party's order: %s with %d covers", res.Order.ID, res.Order.Covers)
			}
		})
	}
}

// TestClosingOverACourseNeverFired (TILL-52, ADR-533): a table paid in full
// with its second course never fired. A close with no body, as a till from
// before sends, is refused as lines_waiting; send_waiting sends the course,
// then closes.
func TestClosingOverACourseNeverFired(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)
	for _, l := range []struct {
		name   string
		course int
	}{{"Samosa", 1}, {"Kulfi", 2}} {
		r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", fmt.Sprintf(
			`{"item_id":1,"name":%q,"qty":1,"unit_price":{"minor":10000,"currency":"INR"},"station":"kitchen","course":%d,"tax_rate":5000,"hsn":"996331"}`,
			l.name, l.course))
	}
	sent := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/send", ``)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/payments", fmt.Sprintf(`{"method":"card","amount":{"minor":%d,"currency":"INR"}}`, sent.Order.Totals.BalanceDue.Minor))

	if status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+id+"/close", ``); status != http.StatusConflict || apiErr.Code != CodeLinesWaiting {
		t.Fatalf("closing over a course never fired: %d %s, want 409 %s", status, apiErr.Code, CodeLinesWaiting)
	}
	closed := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/close", `{"send_waiting":true}`)
	if closed.Order.Status != "closed" || !closed.Order.Lines[1].Sent {
		t.Errorf("after the close that sends: status %s, the kulfi sent %v", closed.Order.Status, closed.Order.Lines[1].Sent)
	}
}

// TestSendOverHTTP: Send fires the first course, one ticket per station;
// a second Send has nothing; firing course 2 sends it on its own (ADR-089).
func TestSendOverHTTP(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)
	line := func(name, station string, course int) {
		r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", fmt.Sprintf(
			`{"item_id":1,"name":%q,"qty":1,"unit_price":{"minor":10000,"currency":"INR"},"station":%q,"course":%d,"tax_rate":5000,"hsn":"996331"}`,
			name, station, course))
	}
	line("Samosa", "kitchen", 1)
	line("Lime soda", "bar", 1)
	line("Thali", "kitchen", 2)

	sent := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/send", ``)
	if len(sent.Order.Tickets) != 2 || sent.Order.Tickets[0].Station != "kitchen" || sent.Order.Tickets[1].Station != "bar" {
		t.Fatalf("tickets after Send = %+v", sent.Order.Tickets)
	}
	if sent.Order.Lines[2].Sent {
		t.Error("the thali went before course 2 was fired")
	}
	if status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+id+"/send", ``); status != http.StatusConflict || apiErr.Code != CodeNothingToSend {
		t.Errorf("a second Send: %d %s", status, apiErr.Code)
	}
	fired := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/courses/2/fire", ``)
	if len(fired.Order.Tickets) != 3 || fired.Order.Tickets[2].Station != "kitchen" || !fired.Order.Lines[2].Sent {
		t.Errorf("after firing course 2: %+v", fired.Order.Tickets)
	}
}

func TestMoveAndReuseBothTables(t *testing.T) {
	r := newRegister(t)
	post := func(path, body, key string) commandResponse {
		t.Helper()
		status, res, err := r.callKeyed(t, http.MethodPost, "/api/v1/orders"+path, body, key)
		if status >= 400 {
			t.Fatalf("%s: %d %+v", path, status, err)
		}
		return res
	}
	party := post("", `{"channel":"counter","table_id":2,"covers":2}`, "open-2").Order.ID
	add := func(id, key string) {
		post("/"+id+"/lines", `{"item_id":1,"name":"Masala dosa","qty":1,"unit_price":{"minor":12000,"currency":"INR"},"station":"kitchen","course":1,"tax_rate":5000,"hsn":"996331"}`, key)
		post("/"+id+"/send", "", key+"-send")
	}
	add(party, "first")
	post("/"+party+"/table", `{"from":2,"to":1}`, "move")
	second := post("", `{"channel":"counter","table_id":2,"covers":2}`, "reopen-2").Order.ID
	add(second, "second")
	add(party, "third")
	a, b := r.read(t, party), r.read(t, second)
	if a.TableID != 1 || b.TableID != 2 || len(a.Lines) != 2 || len(b.Lines) != 1 {
		t.Fatal("orders crossed after table move")
	}
}

package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// Two parties become one bill, over HTTP (Phase 20 Task 37d2b, ADR-644, 13;
// ADR-650).

const joinDosa = `{"item_id":1,"name":"Dosa","qty":1,"unit_price":{"minor":10000,"currency":"INR"},"station":"kitchen","tax_rate":5000,"hsn":"996331"}`

func (r *register) seat(t *testing.T, table, covers int) string {
	t.Helper()
	res := r.ok(t, http.MethodPost, "/api/v1/orders", fmt.Sprintf(`{"channel":"counter","table_id":%d,"covers":%d}`, table, covers))
	return res.Order.ID
}

func (r *register) readOrder(t *testing.T, id string) orderResponse {
	t.Helper()
	rec := send(r.handler, http.MethodGet, "/api/v1/orders/"+id, "", r.asStaff(r.staffToken))
	var o orderResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &o); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("reading order %s: %d %s (%v)", id, rec.Code, rec.Body, err)
	}
	return o
}

func joinBody(id string) string { return `{"order":"` + id + `"}` }

func TestTwoTablesBecomeOneBillOverHTTP(t *testing.T) {
	r := newRegister(t)
	bill, goes := r.seat(t, 4, 2), r.seat(t, 7, 3)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+bill+"/lines", joinDosa)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+goes+"/lines", joinDosa)
	sent := r.ok(t, http.MethodPost, "/api/v1/orders/"+goes+"/send", "")
	if len(sent.Order.Tickets) != 1 {
		t.Fatalf("table 7 has %d tickets in the kitchen, want one", len(sent.Order.Tickets))
	}
	path := "/api/v1/orders/" + bill + "/join"

	status, res, apiErr := r.callKeyed(t, http.MethodPost, path, joinBody(goes), "join-1")
	if status != http.StatusOK {
		t.Fatalf("the join: %d %+v", status, apiErr)
	}
	o := res.Order
	if o.ID != bill || len(o.Lines) != 2 || o.Covers != 5 || len(o.Joined) != 1 || o.Joined[0] != 7 || len(o.Tickets) != 1 {
		t.Errorf("the bill: %s, %d lines, %d guests, joined %v, %d tickets", o.ID, len(o.Lines), o.Covers, o.Joined, len(o.Tickets))
	}
	if len(o.TookIn) != 1 || o.TookIn[0].ID != goes || o.TookIn[0].Number == 0 {
		t.Errorf("took_in = %+v, want table 7's order by its id and number", o.TookIn)
	}
	if own, came := o.Lines[0], o.Lines[1]; own.CarriedFrom != nil || came.CarriedFrom == nil || *came.CarriedFrom != (carriedFromResponse{Order: goes, Line: 2}) {
		t.Errorf("carried_from: the bill's own %+v, the one that came %+v", own.CarriedFrom, came.CarriedFrom)
	}
	if len(res.Events) == 0 || res.Events[0].Type != order.TypeOrderTookIn {
		t.Errorf("events = %d, the first %v; want order.took_in first", len(res.Events), res.Events)
	}
	if want := 2 * int64(10500); o.Totals.Total.Minor != want {
		t.Errorf("the one bill owes %d, want both dosas with their tax, %d", o.Totals.Total.Minor, want)
	}

	// The answer lost on the way, the same request again: the same answer.
	status, again, _ := r.callKeyed(t, http.MethodPost, path, joinBody(goes), "join-1")
	if status != http.StatusOK || !again.Replayed || again.Order.LastSeq != o.LastSeq || len(again.Order.Lines) != 2 {
		t.Errorf("a retry under its key: %d, replayed %v, seq %d (was %d)", status, again.Replayed, again.Order.LastSeq, o.LastSeq)
	}

	// The order that went, read: over, saying where it went and what went.
	went := r.readOrder(t, goes)
	if went.Status != order.StatusClosed || went.JoinedInto == nil || went.JoinedInto.ID != bill || went.JoinedInto.Number != o.Number {
		t.Errorf("the order that went: %s, joined_into %+v, want the bill %s #%d", went.Status, went.JoinedInto, bill, o.Number)
	}
	if len(went.Lines) != 0 || len(went.Moved) != 1 || went.Moved[0].Name != "Dosa" || len(went.Tickets) != 0 || went.Totals.Total.Minor != 0 {
		t.Errorf("the order that went: %d lines, moved %+v, %d tickets, total %d", len(went.Lines), went.Moved, len(went.Tickets), went.Totals.Total.Minor)
	}
	// Every amount on a line that left is in the order's currency: a screen
	// that formats one with no currency fails.
	if m := went.Moved[0]; m.Credited.Currency != "INR" || m.Due.Currency != "INR" || m.Gross.Minor != 10000 || m.Credited.Minor != 0 {
		t.Errorf("the line that left: gross %+v, due %+v, credited %+v", m.Gross, m.Due, m.Credited)
	}
	if own := r.readOrder(t, bill); own.JoinedInto != nil || len(own.Moved) != 0 {
		t.Errorf("the bill says it joined %+v and moved %d", own.JoinedInto, len(own.Moved))
	}

	// Anything sent to it is refused, with the bill to turn to.
	sentToIt := []struct{ name, path, body string }{
		{"a dish", "/lines", joinDosa},
		{"a note", "/notes", `{"scope":"order","text":"nut allergy"}`},
		{"a payment", "/payments", `{"method":"cash","amount":{"minor":100,"currency":"INR"}}`},
		{"a count of its guests", "/covers", `{"from":3,"to":4}`},
		{"a close", "/close", ``},
		{"another join onto it", "/join", joinBody(bill)},
	}
	for _, tt := range sentToIt {
		t.Run(tt.name+" sent to the order that went", func(t *testing.T) {
			status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+goes+tt.path, tt.body)
			if status != http.StatusConflict || apiErr.Code != CodeOrderJoined {
				t.Fatalf("%d %s (%s), want 409 %s", status, apiErr.Code, apiErr.Message, CodeOrderJoined)
			}
			if apiErr.JoinedInto == nil || apiErr.JoinedInto.ID != bill || apiErr.JoinedInto.Number != o.Number {
				t.Errorf("joined_into = %+v, want the bill %s #%d", apiErr.JoinedInto, bill, o.Number)
			}
		})
	}

	// The day's list: the order that went is joined, not voided, and says
	// where; the bill is open with both dosas.
	rec := send(r.handler, http.MethodGet, "/api/v1/orders/today", "", r.asStaff(r.staffToken))
	var day dayOrdersResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &day); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("the day's list: %d %s (%v)", rec.Code, rec.Body, err)
	}
	rows := map[string]dayOrderResponse{}
	for _, d := range day.Orders {
		rows[d.ID] = d
	}
	if got := rows[goes]; got.Status != svcorder.DayJoined || got.JoinedInto == nil || got.JoinedInto.ID != bill || len(got.Items) != 0 {
		t.Errorf("the day's row for the order that went: %s, joined_into %+v, %d items", got.Status, got.JoinedInto, len(got.Items))
	}
	if got := rows[bill]; got.Status != svcorder.DayOpen || got.JoinedInto != nil || len(got.Items) != 2 {
		t.Errorf("the day's row for the bill: %s, joined_into %+v, %d items", got.Status, got.JoinedInto, len(got.Items))
	}
}

func TestAJoinIsRefusedOverHTTP(t *testing.T) {
	r := newRegister(t)
	bill, goes := r.seat(t, 4, 2), r.seat(t, 7, 3)
	held, counter, closed := r.seat(t, 8, 1), "", r.seat(t, 9, 1)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+held+"/hold", "")
	if status, res, apiErr := r.call(t, http.MethodPost, "/api/v1/orders", `{"channel":"counter","covers":1}`); status != http.StatusCreated {
		t.Fatalf("a counter sale: %d %+v", status, apiErr)
	} else {
		counter = res.Order.ID
	}
	r.ok(t, http.MethodPost, "/api/v1/orders/"+closed+"/close", "")
	// One that joined a bill already: table 10's, onto table 9's own bill? No:
	// onto a third bill, so the body can be seen to name that one.
	third, gone := r.seat(t, 5, 1), r.seat(t, 10, 1)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+third+"/join", joinBody(gone))
	// Something paid on table 6's order.
	paid := r.seat(t, 6, 1)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+paid+"/lines", joinDosa)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+paid+"/payments", `{"method":"cash","amount":{"minor":1000,"currency":"INR"}}`)

	path := "/api/v1/orders/" + bill + "/join"
	refusals := []struct {
		name, method, path, body string
		status                   int
		code                     ErrorCode
		joinedInto               string
	}{
		{"naming nobody", http.MethodPost, path, `{}`, 400, CodeInvalidRequest, ""},
		{"with no body", http.MethodPost, path, ``, 400, CodeInvalidRequest, ""},
		{"with an id that is no text", http.MethodPost, path, `{"order":7}`, 400, CodeInvalidRequest, ""},
		{"its own bill", http.MethodPost, path, joinBody(bill), 400, CodeInvalidRequest, ""},
		{"an order nobody has", http.MethodPost, path, joinBody("ord_NOSUCH01"), 404, CodeJoinOrderNotFound, ""},
		{"onto a bill nobody has", http.MethodPost, "/api/v1/orders/ord_NOSUCH01/join", joinBody(goes), 404, CodeOrderNotFound, ""},
		{"an order put aside", http.MethodPost, path, joinBody(held), 409, CodeJoinOrderHeld, ""},
		{"onto a bill put aside", http.MethodPost, "/api/v1/orders/" + held + "/join", joinBody(goes), 409, CodeOrderHeld, ""},
		{"an order that is closed", http.MethodPost, path, joinBody(closed), 409, CodeJoinOrderClosed, ""},
		{"onto a bill that is closed", http.MethodPost, "/api/v1/orders/" + closed + "/join", joinBody(goes), 409, CodeOrderClosed, ""},
		{"an order that joined a bill already", http.MethodPost, path, joinBody(gone), 409, CodeJoinOrderJoined, third},
		{"a counter sale", http.MethodPost, path, joinBody(counter), 409, CodeJoinOrderNoTable, ""},
		{"onto a counter sale", http.MethodPost, "/api/v1/orders/" + counter + "/join", joinBody(goes), 409, CodeNoTable, ""},
		{"an order with something paid", http.MethodPost, path, joinBody(paid), 409, CodeJoinPaid, ""},
		{"read, not sent", http.MethodGet, path, ``, 405, CodeMethodNotAllowed, ""},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			status, _, apiErr := r.call(t, tt.method, tt.path, tt.body)
			if status != tt.status || apiErr.Code != tt.code {
				t.Fatalf("%d %s (%s), want %d %s", status, apiErr.Code, apiErr.Message, tt.status, tt.code)
			}
			switch {
			case tt.joinedInto == "" && apiErr.JoinedInto != nil:
				t.Errorf("joined_into = %+v on a refusal that is not about a joined order", apiErr.JoinedInto)
			case tt.joinedInto != "" && (apiErr.JoinedInto == nil || apiErr.JoinedInto.ID != tt.joinedInto):
				t.Errorf("joined_into = %+v, want the bill it went to, %s", apiErr.JoinedInto, tt.joinedInto)
			}
		})
	}
	// Nothing above moved either order: they join.
	if status, res, apiErr := r.call(t, http.MethodPost, path, joinBody(goes)); status != http.StatusOK || len(res.Order.TookIn) != 1 {
		t.Errorf("after the refusals the two still join: %d %+v", status, apiErr)
	}
}

// TestJoinRefusalsHaveCodes holds every refusal a join can meet to its code:
// the ones no request in this file can set up (a discount, a buyer, a
// payment page) among them, and which of two codes a refusal gets when it is
// said of the order that was to join.
func TestJoinRefusalsHaveCodes(t *testing.T) {
	other := func(err error) error { return fmt.Errorf("%w: %w", svcorder.ErrOtherOrder, err) }
	joined := &order.JoinedError{Into: order.JoinRef{Order: "ord_STAYS001", Number: 142}}
	folded := func(err error) error {
		return &order.ProjectionError{Seq: 9, Type: order.TypeOrderJoinedInto, Err: err}
	}
	tests := []struct {
		name   string
		err    error
		status int
		code   ErrorCode
	}{
		{"sent to an order that joined a bill", folded(joined), 409, CodeOrderJoined},
		{"sent to an order closed in the ordinary way", folded(order.ErrOrderClosed), 409, CodeOrderClosed},
		{"the order to join has joined a bill", other(folded(joined)), 409, CodeJoinOrderJoined},
		{"the order to join is closed", other(order.ErrOrderClosed), 409, CodeJoinOrderClosed},
		{"the order to join is put aside", other(folded(order.ErrOrderHeld)), 409, CodeJoinOrderHeld},
		{"the bill is put aside", folded(order.ErrOrderHeld), 409, CodeOrderHeld},
		{"the order to join is invoiced", other(folded(order.ErrOrderInvoiced)), 409, CodeJoinOrderInvoiced},
		{"the bill is invoiced", folded(order.ErrOrderInvoiced), 409, CodeOrderInvoiced},
		{"the order to join is at no table", other(folded(order.ErrNoTable)), 409, CodeJoinOrderNoTable},
		{"the order to join is not found", other(svcorder.ErrOrderNotFound), 404, CodeJoinOrderNotFound},
		{"something paid", other(folded(order.ErrJoinPaid)), 409, CodeJoinPaid},
		{"a discount", other(folded(order.ErrJoinDiscount)), 409, CodeJoinDiscount},
		{"a buyer", other(order.ErrJoinBuyer), 409, CodeJoinBuyer},
		{"other taxes", other(order.ErrJoinTaxes), 409, CodeJoinTaxes},
		{"a payment page open", other(svcorder.ErrJoinPaying), 409, CodeJoinPaying},
		{"a guest says paid", other(svcorder.ErrJoinSaidPaid), 409, CodeJoinSaidPaid},
		{"no shift open", shift.ErrNoOpenShift, 409, CodeNoOpenShift},
		{"a carried dish from an order never taken in", folded(order.ErrNotTakenIn), 422, CodeInvalidPayload},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, code, ok := orderErrorCode(tt.err)
			if !ok || status != tt.status || code != tt.code {
				t.Errorf("orderErrorCode = %d %s (%v), want %d %s", status, code, ok, tt.status, tt.code)
			}
		})
	}
	if _, _, ok := orderErrorCode(errors.New("the disk is full")); ok {
		t.Error("a failure that is nobody's refusal was given a code")
	}
	// A marked refusal with no code of its own for the other order keeps the
	// one it has: a join is never answered with a 500 for the marker alone.
	if _, code, ok := orderErrorCode(other(order.ErrInvalidPayload)); !ok || code != CodeInvalidPayload {
		t.Errorf("a marked refusal with no row of its own: %s (%v)", code, ok)
	}
}

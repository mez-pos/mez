package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/order"
)

// TestServedOverHTTP: the expo's Served takes an order's tickets from every
// pass at once, and its Undo puts back what it took (ADR-452).
func TestServedOverHTTP(t *testing.T) {
	r := newRegister(t)
	code, err := r.devices.CreatePairingCode(context.Background(), auth.NewCode{VenueID: 1, DeviceName: "Expo", DeviceKind: auth.KindKitchen})
	if err != nil {
		t.Fatal(err)
	}
	kds := bearerOf(pairOK(t, r.handler, code.Code).Token)
	post := func(path, body string) (int, commandResponse, Error) {
		t.Helper()
		rec := send(r.handler, http.MethodPost, path, body, kds)
		if rec.Code >= 400 {
			return rec.Code, commandResponse{}, errorOf(t, rec)
		}
		var out commandResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s: %v: %s", path, err, rec.Body)
		}
		return rec.Code, out, Error{}
	}
	pass := func(station string) int {
		t.Helper()
		rec := send(r.handler, http.MethodGet, "/api/v1/kitchen/"+station+"/tickets", "", kds)
		var b kitchenBoardResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
			t.Fatalf("%s board: %v: %s", station, err, rec.Body)
		}
		n := 0
		for _, tk := range b.Tickets {
			if tk.Status == kitchen.TicketReady {
				n++
			}
		}
		return n
	}

	id := r.openOrder(t)
	for _, l := range []string{
		`{"item_id":1,"name":"Masala dosa","qty":1,"unit_price":{"minor":12000,"currency":"INR"},"station":"kitchen","course":1,"tax_rate":5000,"hsn":"996331"}`,
		`{"item_id":2,"name":"Filter coffee","qty":1,"unit_price":{"minor":4000,"currency":"INR"},"station":"bar","course":1,"tax_rate":5000,"hsn":"996331"}`,
	} {
		r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", l)
	}
	sent := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/send", ``)
	seq := map[string]int64{}
	for _, tk := range sent.Order.Tickets {
		seq[tk.Station] = tk.Seq
	}
	ticket := func(station, verb string) string {
		return fmt.Sprintf("/api/v1/kitchen/orders/%s/tickets/%d/%s", id, seq[station], verb)
	}
	served := "/api/v1/kitchen/orders/" + id + "/served"
	unserved := "/api/v1/kitchen/orders/" + id + "/unserved"

	names := func(stations ...string) string {
		seqs := make([]string, len(stations))
		for i, st := range stations {
			seqs[i] = fmt.Sprint(seq[st])
		}
		return `{"ticket_seqs":[` + strings.Join(seqs, ",") + `]}`
	}
	// Served names what it serves: the expo serves what it sees, never a ticket bumped a second before unseen.
	if status, _, _ := post(served, `{}`); status != http.StatusBadRequest {
		t.Errorf("served naming nothing: %d", status)
	}
	// Still in the kitchen: nothing to serve; a ticket the order does not have, nothing at all.
	if status, _, apiErr := post(served, names("bar")); status != http.StatusConflict || apiErr.Code != CodeInvalidTransition {
		t.Errorf("served while it is made: %d %s", status, apiErr.Code)
	}
	if status, _, _ := post(served, `{"ticket_seqs":[99]}`); status != http.StatusNotFound {
		t.Errorf("served a ticket there is not: %d", status)
	}
	// Back on the pass when never served, while it is made: refused, not a ticket put on the pass unmade.
	if status, _, apiErr := post(unserved, names("bar")); status != http.StatusConflict || apiErr.Code != CodeInvalidTransition {
		t.Errorf("unserved while it is made: %d %s", status, apiErr.Code)
	}
	// The coffee is up first: Served takes it, and the dosa stays in the kitchen.
	post(ticket("bar", "bump"), ``)
	_, out, _ := post(served, names("bar"))
	statuses := func(res commandResponse) map[string]kitchen.TicketStatus {
		m := map[string]kitchen.TicketStatus{}
		for _, tk := range res.Order.Tickets {
			m[tk.Station] = tk.Status
		}
		return m
	}
	if got := statuses(out); got["bar"] != kitchen.TicketCollected || got["kitchen"] != kitchen.TicketFired {
		t.Errorf("after the coffee is served: %v", got)
	}
	if pass("bar") != 0 {
		t.Error("the coffee is still on the bar's pass")
	}

	// The dosa up, then served.
	post(ticket("kitchen", "bump"), ``)
	if pass("kitchen") != 1 {
		t.Fatal("the dosa is not on the kitchen's pass")
	}
	_, out, _ = post(served, names("kitchen"))
	if got := statuses(out); got["kitchen"] != kitchen.TicketCollected || len(out.Events) != 1 ||
		out.Events[0].Type != order.TypeTicketServed {
		t.Errorf("the dosa served: %v, events %+v", got, out.Events)
	}
	for _, tk := range out.Order.Tickets {
		if tk.ServedAt == nil || tk.ReadyAt == nil {
			t.Errorf("a served ticket says when: %+v", tk)
		}
	}
	if pass("kitchen") != 0 || pass("bar") != 0 {
		t.Error("a served ticket is still on a pass")
	}
	// Served twice: a second screen's tap. Bumped once served: a second screen's bump, not a serve undone.
	if status, _, apiErr := post(served, names("kitchen")); status != http.StatusConflict || apiErr.Code != CodeInvalidTransition {
		t.Errorf("served twice: %d %s", status, apiErr.Code)
	}
	if rec := send(r.handler, http.MethodPost, ticket("kitchen", "bump"), "", kds); rec.Code != http.StatusConflict {
		t.Errorf("bumped once served: %d", rec.Code)
	}

	// Undo puts back what it names, and only that.
	if status, _, _ := post(unserved, `{}`); status != http.StatusBadRequest {
		t.Errorf("unserved naming nothing: %d", status)
	}
	if status, _, _ := post(unserved, fmt.Sprintf(`{"ticket_seqs":[%d,%d]}`, seq["kitchen"], seq["kitchen"])); status != http.StatusBadRequest {
		t.Errorf("unserved naming a ticket twice: %d", status)
	}
	_, out, _ = post(unserved, fmt.Sprintf(`{"ticket_seqs":[%d]}`, seq["kitchen"]))
	if got := statuses(out); got["kitchen"] != kitchen.TicketReady || got["bar"] != kitchen.TicketCollected {
		t.Errorf("after the Undo: %v", got)
	}
	if pass("kitchen") != 1 || pass("bar") != 0 {
		t.Errorf("after the Undo, the passes hold %d and %d", pass("kitchen"), pass("bar"))
	}

	// The done drawer (ADR-455): the coffee, served, is the bar's, with when; the dosa, back on the pass, is nobody's yet.
	doneOf := func(station string) kitchenDoneResponse {
		t.Helper()
		rec := send(r.handler, http.MethodGet, "/api/v1/kitchen/"+station+"/done", "", kds)
		var out kitchenDoneResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("%s's drawer: %d %v %s", station, rec.Code, err, rec.Body)
		}
		return out
	}
	if d := doneOf("bar"); len(d.Tickets) != 1 || d.Tickets[0].ServedAt == nil || d.Tickets[0].Status != kitchen.TicketCollected || d.More {
		t.Errorf("the bar's drawer: %+v", d)
	}
	if d := doneOf("kitchen"); len(d.Tickets) != 0 || d.Tickets == nil {
		t.Errorf("the kitchen's drawer: %+v", d)
	}
}

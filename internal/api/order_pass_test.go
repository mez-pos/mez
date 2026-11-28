package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// TestAnOrderSaysWhatTheBoardsLetGo: a ticket bumped and left on the pass
// past the boards' recall window is said to be gone from it, in the order's
// own answer and by this server's clock, so the till and the waiter take it
// as served, as the boards do (Phase 20 Task 53). Within the window it is
// on the pass; one served is served, not let go; one still in the kitchen
// is neither.
func TestAnOrderSaysWhatTheBoardsLetGo(t *testing.T) {
	r := newRegister(t)
	code, err := r.devices.CreatePairingCode(context.Background(), auth.NewCode{VenueID: 1, DeviceName: "Pass", DeviceKind: auth.KindKitchen})
	if err != nil {
		t.Fatal(err)
	}
	kds := bearerOf(pairOK(t, r.handler, code.Code).Token)
	kitchenPost := func(path, body string) {
		t.Helper()
		if rec := send(r.handler, http.MethodPost, path, body, kds); rec.Code >= 400 {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
		}
	}

	id := r.openOrder(t)
	for _, l := range []string{
		`{"item_id":1,"name":"Masala dosa","qty":1,"unit_price":{"minor":12000,"currency":"INR"},"station":"kitchen","course":1,"tax_rate":5000,"hsn":"996331"}`,
		`{"item_id":2,"name":"Filter coffee","qty":1,"unit_price":{"minor":4000,"currency":"INR"},"station":"bar","course":1,"tax_rate":5000,"hsn":"996331"}`,
		`{"item_id":3,"name":"Lemon soda","qty":1,"unit_price":{"minor":6000,"currency":"INR"},"station":"juice","course":1,"tax_rate":5000,"hsn":"996331"}`,
	} {
		r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", l)
	}
	seq := map[string]int64{}
	for _, tk := range r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/send", ``).Order.Tickets {
		seq[tk.Station] = tk.Seq
	}
	// The dosa and the coffee go up; the coffee is taken to the table; the soda is still being made.
	kitchenPost(fmt.Sprintf("/api/v1/kitchen/orders/%s/tickets/%d/bump", id, seq["kitchen"]), ``)
	kitchenPost(fmt.Sprintf("/api/v1/kitchen/orders/%s/tickets/%d/bump", id, seq["bar"]), ``)
	kitchenPost("/api/v1/kitchen/orders/"+id+"/served", fmt.Sprintf(`{"ticket_seqs":[%d]}`, seq["bar"]))

	gone := func(tickets []ticketResponse) map[string]bool {
		out := map[string]bool{}
		for _, tk := range tickets {
			out[tk.Station] = tk.OffPass
		}
		return out
	}
	if g := gone(r.read(t, id).Tickets); g["kitchen"] || g["bar"] || g["juice"] {
		t.Errorf("within the window, gone from the pass: %v, want none", g)
	}

	// The same order read past the window: the dosa nobody served has been let go.
	later := time.Now().Add(svcorder.RecallWindow + time.Minute)
	orders, err := svcorder.New(svcorder.Options{DB: r.db})
	if err != nil {
		t.Fatal(err)
	}
	r.rebuild(t, WithOrders(orders), WithClock(func() time.Time { return later }))
	if g := gone(r.read(t, id).Tickets); !g["kitchen"] || g["bar"] || g["juice"] {
		t.Errorf("past the window, gone from the pass: %v, want the kitchen's alone", g)
	}
	// A command's answer says it as the read does: a note on the order.
	res := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/notes", `{"scope":"order","text":"window seat"}`)
	if g := gone(res.Order.Tickets); !g["kitchen"] || g["bar"] || g["juice"] {
		t.Errorf("a command's answer past the window: %v, want the kitchen's alone", g)
	}
}

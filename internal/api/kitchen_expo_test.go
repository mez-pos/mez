package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/kitchen"
)

// TestTheExpoBoardOverHTTP: the expo sees every station's tickets in the
// kitchen or on the pass, a table's together, and a served one leaves it
// (ADR-453).
func TestTheExpoBoardOverHTTP(t *testing.T) {
	r := newRegister(t)
	code, err := r.devices.CreatePairingCode(context.Background(), auth.NewCode{VenueID: 1, DeviceName: "Expo", DeviceKind: auth.KindKitchen})
	if err != nil {
		t.Fatal(err)
	}
	kds := bearerOf(pairOK(t, r.handler, code.Code).Token)
	// The venue's expo, and a kitchen beside it, as stations of their own (ADR-453).
	err = r.db.WriteTx(context.Background(), func(q *gen.Queries) error {
		now := time.Now().UTC()
		for _, st := range []gen.CreateStationParams{
			{VenueID: 1, Code: "pass", Name: "Pass", WarnMinutes: 5, LateMinutes: 12, Kind: "expo", CreatedAt: now, UpdatedAt: now},
			{VenueID: 1, Code: "kitchen", Name: "Kitchen", WarnMinutes: 8, LateMinutes: 15, Kind: "prep", CreatedAt: now, UpdatedAt: now},
		} {
			if _, err := q.CreateStation(context.Background(), st); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// Only an expo has the expo's board: a prep station's is its own, and a code the venue has not, nobody's.
	for _, station := range []string{"kitchen", "nonsense"} {
		if rec := send(r.handler, http.MethodGet, "/api/v1/kitchen/"+station+"/expo", "", kds); rec.Code != http.StatusNotFound {
			t.Errorf("the expo's board for %q: %d", station, rec.Code)
		}
	}
	expo := func() expoBoardResponse {
		t.Helper()
		rec := send(r.handler, http.MethodGet, "/api/v1/kitchen/pass/expo", "", kds)
		if rec.Code != http.StatusOK {
			t.Fatalf("the expo's board: %d %s", rec.Code, rec.Body)
		}
		var out expoBoardResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("the expo's board: %v: %s", err, rec.Body)
		}
		return out
	}
	move := func(path, body string) {
		t.Helper()
		if rec := send(r.handler, http.MethodPost, path, body, kds); rec.Code >= 400 {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
		}
	}

	// The venue is taking orders: a shift is open (EK-8, ADR-594).
	if b := expo(); len(b.Orders) != 0 || b.Orders == nil || b.More || len(b.Stations) != 2 || b.WarnAfterMinutes != 5 || b.LateAfterMinutes != 12 || b.RecallMinutes != 30 || b.Shift != "open" {
		t.Errorf("an empty expo: %+v", b)
	}

	order := func(dishes ...string) (string, map[string]int64) {
		t.Helper()
		id := r.openOrder(t)
		for _, d := range dishes {
			station := map[string]string{"Masala dosa": "kitchen", "Filter coffee": "bar"}[d]
			r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines",
				fmt.Sprintf(`{"item_id":1,"name":%q,"qty":1,"unit_price":{"minor":12000,"currency":"INR"},"station":%q,"course":1,"tax_rate":5000,"hsn":"996331"}`, d, station))
		}
		sent := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/send", ``)
		seq := map[string]int64{}
		for _, tk := range sent.Order.Tickets {
			seq[tk.Station] = tk.Seq
		}
		return id, seq
	}
	first, seq := order("Masala dosa", "Filter coffee")
	second, _ := order("Filter coffee")

	b := expo()
	if len(b.Orders) != 2 || b.Orders[0].OrderID != first || b.Orders[1].OrderID != second {
		t.Fatalf("the orders, oldest first: %+v", b.Orders)
	}
	stations := map[string]kitchen.TicketStatus{}
	for _, tk := range b.Orders[0].Tickets {
		stations[tk.Station] = tk.Status
		if tk.OrderID != first || len(tk.Lines) != 1 {
			t.Errorf("a ticket of the first order: %+v", tk)
		}
	}
	if stations["kitchen"] != kitchen.TicketFired || stations["bar"] != kitchen.TicketFired {
		t.Errorf("the first order's tickets: %v", stations)
	}

	// The coffee on the pass, then served: it leaves the expo, and the dosa stays.
	ticket := func(station, verb string) string {
		return fmt.Sprintf("/api/v1/kitchen/orders/%s/tickets/%d/%s", first, seq[station], verb)
	}
	move(ticket("bar", "start"), ``)
	move(ticket("bar", "bump"), ``)
	if tk := expo().Orders[0].Tickets; len(tk) != 2 || tk[1].Station != "bar" || tk[1].Status != kitchen.TicketReady || tk[1].ReadyAt == nil {
		t.Errorf("the coffee on the pass: %+v", tk)
	}
	move("/api/v1/kitchen/orders/"+first+"/served", fmt.Sprintf(`{"ticket_seqs":[%d]}`, seq["bar"]))
	if tk := expo().Orders[0].Tickets; len(tk) != 1 || tk[0].Station != "kitchen" {
		t.Errorf("after the coffee is served: %+v", tk)
	}
	// The dosa up and served: the order leaves the board, and the second is first.
	move(ticket("kitchen", "bump"), ``)
	move("/api/v1/kitchen/orders/"+first+"/served", fmt.Sprintf(`{"ticket_seqs":[%d]}`, seq["kitchen"]))
	if b := expo(); len(b.Orders) != 1 || b.Orders[0].OrderID != second {
		t.Errorf("after the first order is served: %+v", b.Orders)
	}

	// Its Done today (ADR-593): the first order, served in two goes, is one order with both tickets, each
	// saying when it went; the second, still in the kitchen, is not in it. Only an expo has one.
	rec := send(r.handler, http.MethodGet, "/api/v1/kitchen/pass/expo/done", "", kds)
	var done expoDoneResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &done); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("the expo's Done today: %d %v %s", rec.Code, err, rec.Body)
	}
	if done.Station != "pass" || done.More || len(done.Orders) != 1 || done.Orders[0].OrderID != first || len(done.Orders[0].Tickets) != 2 {
		t.Fatalf("the expo's Done today: %+v", done)
	}
	for _, tk := range done.Orders[0].Tickets {
		if tk.Status != kitchen.TicketCollected || tk.ServedAt == nil || tk.ReadyAt == nil || tk.OrderID != first || len(tk.Lines) != 1 {
			t.Errorf("a ticket in the expo's Done today: %+v", tk)
		}
	}
	for _, station := range []string{"kitchen", "nonsense"} {
		if rec := send(r.handler, http.MethodGet, "/api/v1/kitchen/"+station+"/expo/done", "", kds); rec.Code != http.StatusNotFound {
			t.Errorf("the expo's Done today for %q: %d", station, rec.Code)
		}
	}
}

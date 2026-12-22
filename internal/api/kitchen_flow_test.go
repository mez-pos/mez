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
	"github.com/mez-pos/mez/internal/domain/order"
)

// TestAStationsFlowOverHTTP: a station's flow is on its board (ADR-451), and
// at a station that readies its tickets with their dishes, the tap on the
// last dish puts the ticket on the pass in the same command.
func TestAStationsFlowOverHTTP(t *testing.T) {
	r := newRegister(t)
	ctx := context.Background()
	code, err := r.devices.CreatePairingCode(ctx, auth.NewCode{VenueID: 1, DeviceName: "Pass", DeviceKind: auth.KindKitchen})
	if err != nil {
		t.Fatal(err)
	}
	kds := bearerOf(pairOK(t, r.handler, code.Code).Token)
	board := func(method, path string) kitchenBoardResponse {
		t.Helper()
		rec := send(r.handler, method, path, "", kds)
		if rec.Code >= 400 {
			t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body)
		}
		var out kitchenBoardResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s: %v: %s", path, err, rec.Body)
		}
		return out
	}

	// With no station of its own on file, a board takes its code's: the bar skips Preparing, the kitchen does
	// not, and neither readies a ticket with its dishes.
	if bar := board(http.MethodGet, "/api/v1/kitchen/bar/tickets"); !bar.SkipPreparing || bar.ReadyWhenDone {
		t.Errorf("the bar's flow: skip %v, ready when done %v", bar.SkipPreparing, bar.ReadyWhenDone)
	}
	if k := board(http.MethodGet, "/api/v1/kitchen/kitchen/tickets"); k.SkipPreparing || k.ReadyWhenDone {
		t.Errorf("the kitchen's flow: skip %v, ready when done %v", k.SkipPreparing, k.ReadyWhenDone)
	}

	id := r.openOrder(t)
	for _, name := range []string{"Masala dosa", "Idli vada"} {
		r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines",
			fmt.Sprintf(`{"item_id":1,"name":%q,"qty":2,"unit_price":{"minor":12000,"currency":"INR"},"station":"kitchen","course":1,"tax_rate":5000,"hsn":"996331"}`, name))
	}
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/send", ``)
	k := board(http.MethodGet, "/api/v1/kitchen/kitchen/tickets")
	if len(k.Tickets) != 1 || len(k.Tickets[0].Lines) != 2 {
		t.Fatalf("the kitchen's board: %+v", k.Tickets)
	}
	tk := k.Tickets[0]
	dish := func(i int, verb string) string {
		return fmt.Sprintf("/api/v1/kitchen/orders/%s/tickets/%d/lines/%d/%s", id, tk.TicketSeq, tk.Lines[i].ID, verb)
	}

	// Off: every dish done, and the ticket waits for its button.
	board(http.MethodPost, dish(0, "done"))
	if out := board(http.MethodPost, dish(1, "done")); out.Tickets[0].Status != kitchen.TicketFired {
		t.Errorf("every dish done, off: %s", out.Tickets[0].Status)
	}
	board(http.MethodPost, dish(1, "undone"))

	// On: the first dish leaves it in the kitchen, the last puts it on the pass.
	err = r.db.WriteTx(ctx, func(q *gen.Queries) error {
		_, err := q.CreateStation(ctx, gen.CreateStationParams{
			VenueID: 1, Code: "kitchen", Name: "Kitchen", WarnMinutes: 8, LateMinutes: 15, ReadyWhenDone: true, Kind: "prep",
			CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
		})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if out := board(http.MethodGet, "/api/v1/kitchen/kitchen/tickets"); !out.ReadyWhenDone {
		t.Error("the board does not say the kitchen readies with the last dish")
	}
	board(http.MethodPost, fmt.Sprintf("/api/v1/kitchen/orders/%s/tickets/%d/start", id, tk.TicketSeq))
	partial := board(http.MethodPost, dish(1, "done")+"?unit=2").Tickets[0]
	if partial.Status != kitchen.TicketInProgress || partial.Lines[1].Done || len(partial.Lines[1].DoneUnits) != 1 || partial.Lines[1].DoneUnits[0] != 2 {
		t.Fatalf("partial: %+v", partial)
	}
	board(http.MethodPost, dish(1, "undone")+"?unit=2")
	board(http.MethodPost, dish(1, "done")+"?unit=1")
	out := board(http.MethodPost, dish(1, "done")+"?unit=2")
	if got := out.Tickets[0]; got.Status != kitchen.TicketReady || got.ReadyAt == nil || !got.Lines[0].Done || !got.Lines[1].Done {
		t.Errorf("the last dish done, on: %+v", got)
	}
	// One move, two events: the dish and the ticket, in one transaction.
	var history historyResponse
	rec := send(r.handler, http.MethodGet, "/api/v1/orders/"+id+"/events", "", r.asStaff(r.staffToken))
	if err := json.Unmarshal(rec.Body.Bytes(), &history); err != nil {
		t.Fatalf("events: %v: %s", err, rec.Body)
	}
	n := len(history.Events)
	if n < 2 || history.Events[n-2].Type != order.TypeTicketLineDone || history.Events[n-1].Type != order.TypeTicketBumped ||
		history.Events[n-1].Seq != history.Events[n-2].Seq+1 {
		t.Errorf("the last events: %+v", history.Events[max(0, n-2):])
	}
}

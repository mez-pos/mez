package api

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/order"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// TestWaitingOverHTTP: the orders waiting too long come as a list, empty
// with nothing late, and to nobody signed out (Phase 19 Task 17c2).
func TestWaitingOverHTTP(t *testing.T) {
	r := newRegister(t)
	rec := send(r.handler, http.MethodGet, "/api/v1/orders/waiting", "", r.asStaff(r.staffToken))
	var got waitingResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &got) != nil {
		t.Fatalf("waiting: %d %s", rec.Code, rec.Body)
	}
	if got.Orders == nil || len(got.Orders) != 0 || got.At.IsZero() {
		t.Errorf("nothing late: %s", rec.Body)
	}
	if rec := send(r.handler, http.MethodGet, "/api/v1/orders/waiting", "", r.asStaff("")); rec.Code != http.StatusUnauthorized {
		t.Errorf("unsigned: %d", rec.Code)
	}
}

// Each station named once, by its name, or by its code where it has none.
func TestToWaitingResponse(t *testing.T) {
	sent := time.Date(2026, 11, 5, 8, 0, 0, 0, time.UTC)
	tk := func(station string, status kitchen.TicketStatus) order.Ticket {
		return order.Ticket{Station: station, Status: status, At: sent}
	}
	got := toWaitingResponse(svcorder.Waits{
		At: sent.Add(37 * time.Minute),
		Orders: []svcorder.WaitingOrder{{
			PublicID: "ord_WAIT0001", Number: 142, TableID: 3,
			Wait: order.Wait{
				Since:  sent,
				Late:   []order.Ticket{tk("kitchen", kitchen.TicketFired), tk("kitchen", kitchen.TicketInProgress), tk("grill", kitchen.TicketFired)},
				AtPass: []order.Ticket{tk("bar", kitchen.TicketReady)},
				Held:   1,
			},
		}},
		Tables:   map[int64]string{3: "3"},
		Stations: map[string]string{"kitchen": "Kitchen", "bar": "Bar"},
	})
	if len(got.Orders) != 1 {
		t.Fatalf("orders %+v", got.Orders)
	}
	o := got.Orders[0]
	if o.ID != "ord_WAIT0001" || o.Number != 142 || o.Table != "3" || !o.Since.Equal(sent) || o.Held != 1 {
		t.Errorf("order %+v", o)
	}
	if !slices.Equal(o.Late, []string{"Kitchen", "grill"}) || !slices.Equal(o.AtPass, []string{"Bar"}) || o.Cooking == nil || len(o.Cooking) != 0 {
		t.Errorf("late %q, on the pass %q, cooking %q", o.Late, o.AtPass, o.Cooking)
	}
}

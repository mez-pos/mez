package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
)

// TestReprintTicketOverHTTP: a sent ticket printed again is one
// ticket.reprinted; a ticket the order does not have is 404, and one at a
// station with no printer is 409 no_printer with nothing recorded
// (Phase 19 Task 16a3, ADR-467).
func TestReprintTicketOverHTTP(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)
	path := "/api/v1/orders/" + id
	r.ok(t, http.MethodPost, path+"/lines", `{"item_id":1,"name":"Dosa","qty":1,"unit_price":{"minor":10000,"currency":"INR"},"station":"kitchen","tax_rate":5000,"hsn":"996331"}`)
	sent := r.ok(t, http.MethodPost, path+"/send", ``)
	if len(sent.Order.Tickets) != 1 {
		t.Fatalf("tickets = %+v", sent.Order.Tickets)
	}
	seq := sent.Order.Tickets[0].Seq
	reprint := func(seq int64) (int, Error) {
		t.Helper()
		status, _, apiErr := r.call(t, http.MethodPost, fmt.Sprintf("%s/tickets/%d/reprint", path, seq), ``)
		return status, apiErr
	}

	if status, apiErr := reprint(99); status != http.StatusNotFound || apiErr.Code != CodeTicketNotFound {
		t.Errorf("a ticket the order does not have: %d %+v", status, apiErr)
	}
	if status, apiErr := reprint(seq); status != http.StatusConflict || apiErr.Code != CodeNoPrinter {
		t.Errorf("the kitchen works from its display: %d %+v", status, apiErr)
	}

	ctx := context.Background()
	for _, stmt := range []string{
		`INSERT INTO printers (id, venue_id, name, transport, address, created_at, updated_at)
		 VALUES (40, 1, 'Pass', 'tcp', '10.0.0.6', '2026-09-18 04:30:00+00:00', '2026-09-18 04:30:00+00:00')`,
		`INSERT INTO stations (venue_id, code, name, printer_id, created_at, updated_at)
		 VALUES (1, 'kitchen', 'Kitchen', 40, '2026-09-18 04:30:00+00:00', '2026-09-18 04:30:00+00:00')
		 ON CONFLICT (venue_id, code) DO UPDATE SET printer_id = excluded.printer_id`,
	} {
		if _, err := r.db.Writer().ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	res := r.ok(t, http.MethodPost, fmt.Sprintf("%s/tickets/%d/reprint", path, seq), ``)
	if len(res.Events) != 1 || res.Events[0].Type != order.TypeTicketReprinted {
		t.Fatalf("with a printer: events %+v", res.Events)
	}
	if pl, ok := res.Events[0].Payload.(order.TicketReprinted); !ok || pl.TicketSeq != seq || pl.Station != "kitchen" {
		t.Errorf("payload = %+v", res.Events[0].Payload)
	}
	// The refusals recorded nothing: the reprint follows the send directly.
	if res.Events[0].Seq != seq+1 {
		t.Errorf("the reprint is event %d, want %d: a refusal was recorded", res.Events[0].Seq, seq+1)
	}
}

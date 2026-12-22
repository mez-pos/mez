package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/order"
)

// TestKitchenOverHTTP: a kitchen display, with no one signed in, reads its
// station's board, bumps and recalls; a terminal cannot; refusals have
// their codes (ADR-090).
func TestKitchenOverHTTP(t *testing.T) {
	r := newRegister(t)
	code, err := r.devices.CreatePairingCode(context.Background(), auth.NewCode{VenueID: 1, DeviceName: "Pass", DeviceKind: auth.KindKitchen})
	if err != nil {
		t.Fatal(err)
	}
	kds := bearerOf(pairOK(t, r.handler, code.Code).Token)

	id := r.openOrder(t) // table 4
	for _, l := range []string{
		`{"item_id":1,"name":"Masala dosa","qty":2,"unit_price":{"minor":12000,"currency":"INR"},"station":"kitchen","course":1,"tax_rate":5000,"hsn":"996331","modifiers":[{"modifier_id":3,"name":"Extra chutney","price":{"minor":0,"currency":"INR"}},{"modifier_id":4,"name":"No onion","price":{"minor":0,"currency":"INR"},"kind":"removal"}]}`,
		`{"item_id":2,"name":"Filter coffee","qty":1,"unit_price":{"minor":4000,"currency":"INR"},"station":"bar","course":1,"tax_rate":5000,"hsn":"996331"}`,
	} {
		r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", l)
	}
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/notes", `{"scope":"line","line_id":2,"text":"no onion"}`)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/send", ``)

	board := func(method, path string) (int, kitchenBoardResponse, Error) {
		t.Helper()
		rec := send(r.handler, method, path, "", kds)
		if rec.Code >= 400 {
			return rec.Code, kitchenBoardResponse{}, errorOf(t, rec)
		}
		var out kitchenBoardResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s: %v: %s", path, err, rec.Body)
		}
		return rec.Code, out, Error{}
	}

	status, out, _ := board(http.MethodGet, "/api/v1/kitchen/kitchen/tickets")
	if status != http.StatusOK || len(out.Tickets) != 1 {
		t.Fatalf("kitchen board: %d %+v", status, out)
	}
	tk := out.Tickets[0]
	if tk.Table != "4" || tk.Service != order.ServiceDineIn || tk.Status != kitchen.TicketFired || tk.Covers != 2 || len(tk.Lines) != 1 || tk.Round != 1 ||
		tk.Lines[0].Name != "Masala dosa" || tk.Lines[0].Qty != 2 || len(tk.Lines[0].Modifiers) != 2 || tk.Lines[0].Notes[0] != "no onion" {
		t.Errorf("ticket = %+v", tk)
	}
	// A plain choice has no kind; a removal says so, for the card to draw it red (ADR-445).
	if mods := tk.Lines[0].Modifiers; mods[0] != (kitchenModifierResponse{Name: "Extra chutney"}) ||
		mods[1] != (kitchenModifierResponse{Name: "No onion", Kind: order.ModifierRemoval}) {
		t.Errorf("modifiers = %+v", mods)
	}
	// Who sent it, and nothing changed since (ADR-446).
	if tk.SentBy != "Asha" || tk.ChangedSeq != 0 || tk.Lines[0].VoidReason != "" {
		t.Errorf("sent by %q, changed at %d", tk.SentBy, tk.ChangedSeq)
	}
	if _, bar, _ := board(http.MethodGet, "/api/v1/kitchen/bar/tickets"); len(bar.Tickets) != 1 || bar.Tickets[0].Lines[0].Name != "Filter coffee" {
		t.Errorf("bar board = %+v", bar.Tickets)
	} else if bar.WarnAfterMinutes != 3 || bar.LateAfterMinutes != 6 {
		// Each station times its own (ADR-447): a bar's drinks are late long before a kitchen's dishes.
		t.Errorf("the bar's board times at %d and %d, want 3 and 6", bar.WarnAfterMinutes, bar.LateAfterMinutes)
	}
	if out.WarnAfterMinutes != 8 || out.LateAfterMinutes != 15 {
		t.Errorf("the kitchen's board times at %d and %d, want 8 and 15", out.WarnAfterMinutes, out.LateAfterMinutes)
	}

	// One dish done ahead of its ticket, on the board for every screen; twice is a second screen's tap; then taken back (ADR-449).
	dish := fmt.Sprintf("/api/v1/kitchen/orders/%s/tickets/%d/lines/%d", id, tk.TicketSeq, tk.Lines[0].ID)
	if _, out, _ = board(http.MethodPost, dish+"/done"); !out.Tickets[0].Lines[0].Done {
		t.Errorf("after done: %+v", out.Tickets[0].Lines[0])
	}
	if status, _, apiErr := board(http.MethodPost, dish+"/done"); status != http.StatusConflict || apiErr.Code != CodeInvalidTransition {
		t.Errorf("done twice: %d %s", status, apiErr.Code)
	}
	if _, out, _ = board(http.MethodPost, dish+"/undone"); out.Tickets[0].Lines[0].Done {
		t.Errorf("after undone: %+v", out.Tickets[0].Lines[0])
	}
	if status, _, _ := board(http.MethodPost, fmt.Sprintf("/api/v1/kitchen/orders/%s/tickets/%d/lines/99/done", id, tk.TicketSeq)); status < 400 {
		t.Errorf("a dish not on the ticket: %d", status)
	}
	// A portion is a number from 1, up to how many there are to make; a mistyped one is never the whole dish (ADR-742).
	for _, unit := range []string{"", "0", "-1", "two"} {
		if status, _, apiErr := board(http.MethodPost, dish+"/done?unit="+unit); status != http.StatusBadRequest || apiErr.Code != CodeInvalidRequest {
			t.Errorf("portion %q done: %d %s", unit, status, apiErr.Code)
		}
	}
	if status, _, _ := board(http.MethodPost, dish+"/done?unit=99"); status < 400 {
		t.Errorf("a portion there is none of, done: %d", status)
	}

	bump := fmt.Sprintf("/api/v1/kitchen/orders/%s/tickets/%d/bump", id, tk.TicketSeq)
	if _, out, _ = board(http.MethodPost, bump); out.Tickets[0].Status != kitchen.TicketReady || out.Tickets[0].ReadyAt == nil || out.RecallMinutes != 30 {
		t.Errorf("after the bump: %+v", out)
	}
	if status, _, apiErr := board(http.MethodPost, bump); status != http.StatusConflict || apiErr.Code != CodeInvalidTransition {
		t.Errorf("bumped twice: %d %s", status, apiErr.Code)
	}
	recall := fmt.Sprintf("/api/v1/kitchen/orders/%s/tickets/%d/recall", id, tk.TicketSeq)
	if _, out, _ = board(http.MethodPost, recall); out.Tickets[0].Status != kitchen.TicketFired || out.Tickets[0].ReadyAt != nil {
		t.Errorf("after the recall: %+v", out.Tickets[0])
	}
	// Start preparing: in progress, with when; then ready from there.
	start := fmt.Sprintf("/api/v1/kitchen/orders/%s/tickets/%d/start", id, tk.TicketSeq)
	if _, out, _ = board(http.MethodPost, start); out.Tickets[0].Status != kitchen.TicketInProgress || out.Tickets[0].StartedAt == nil {
		t.Errorf("after the start: %+v", out.Tickets[0])
	}
	if status, _, apiErr := board(http.MethodPost, start); status != http.StatusConflict || apiErr.Code != CodeInvalidTransition {
		t.Errorf("started twice: %d %s", status, apiErr.Code)
	}
	if _, out, _ = board(http.MethodPost, bump); out.Tickets[0].Status != kitchen.TicketReady || out.Tickets[0].StartedAt == nil {
		t.Errorf("ready from in progress: %+v", out.Tickets[0])
	}
	// Nothing is held back for a later course: an empty list, not null.
	if out.Coming == nil || len(out.Coming) != 0 || out.ComingMore != 0 {
		t.Errorf("coming = %+v, %d more", out.Coming, out.ComingMore)
	}
	// The board carries the station's day: one ticket sent, and it is on the pass.
	if st := out.Stats; st.Sent != 1 || st.InKitchen != 0 || st.Ready != 1 || st.Slowest == nil || st.Slowest.Name != "Masala dosa" || st.Slowest.More != 0 {
		t.Errorf("the day's stats: %+v, slowest %+v", st, st.Slowest)
	}
	if _, out, _ = board(http.MethodPost, recall); out.Tickets[0].Status != kitchen.TicketFired || out.Tickets[0].StartedAt != nil {
		t.Errorf("recalled, new again: %+v", out.Tickets[0])
	}
	// A dish done, the Ready undone in its first seconds: back as it was, the dish still done. Recalled once on the
	// pass again: made again, the dish to make (EK-9, ADR-597).
	board(http.MethodPost, dish+"/done")
	board(http.MethodPost, bump)
	unready := fmt.Sprintf("/api/v1/kitchen/orders/%s/tickets/%d/unready", id, tk.TicketSeq)
	if _, out, _ = board(http.MethodPost, unready); out.Tickets[0].Status != kitchen.TicketFired || !out.Tickets[0].Lines[0].Done {
		t.Errorf("the Ready undone: %+v", out.Tickets[0])
	}
	if status, _, apiErr := board(http.MethodPost, unready); status != http.StatusConflict || apiErr.Code != CodeInvalidTransition {
		t.Errorf("a Ready undone twice: %d %s", status, apiErr.Code)
	}
	board(http.MethodPost, bump)
	if _, out, _ = board(http.MethodPost, recall); out.Tickets[0].Status != kitchen.TicketFired || out.Tickets[0].Lines[0].Done {
		t.Errorf("recalled to be made again: %+v", out.Tickets[0])
	}
	if status, _, apiErr := board(http.MethodPost, fmt.Sprintf("/api/v1/kitchen/orders/%s/tickets/99/bump", id)); status != http.StatusNotFound || apiErr.Code != CodeTicketNotFound {
		t.Errorf("no such ticket: %d %s", status, apiErr.Code)
	}

	// The terminal's view of the order carries the ticket's status too.
	var read orderResponse
	rec := send(r.handler, http.MethodGet, "/api/v1/orders/"+id, "", r.asStaff(r.staffToken))
	if err := json.Unmarshal(rec.Body.Bytes(), &read); err != nil || len(read.Tickets) != 2 || read.Tickets[0].Status != kitchen.TicketFired {
		t.Errorf("order tickets = %+v (%v)", read.Tickets, err)
	}

	// A terminal with nobody signed in is not a kitchen display.
	if rec := send(r.handler, http.MethodGet, "/api/v1/kitchen/kitchen/tickets", "", r.asDevice()); rec.Code != http.StatusUnauthorized {
		t.Errorf("a terminal with nobody signed in read the board: %d", rec.Code)
	}
	if rec := send(r.handler, http.MethodPost, start, "", r.asDevice()); rec.Code != http.StatusUnauthorized {
		t.Errorf("a terminal with nobody signed in started a ticket: %d", rec.Code)
	}

	// A cashier signed in on it may see the kitchen (kitchen.view) and reads
	// the same board, and may not move a ticket on it (ADR-180).
	rec = send(r.handler, http.MethodGet, "/api/v1/kitchen/kitchen/tickets", "", r.asStaff(r.staffToken))
	var seen kitchenBoardResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &seen); rec.Code != http.StatusOK || err != nil || len(seen.Tickets) != 1 || seen.Tickets[0].Status != kitchen.TicketFired {
		t.Fatalf("a cashier's sight of the board: %d %s", rec.Code, rec.Body.Bytes())
	}
	for _, move := range []string{start, bump, recall} {
		if rec := send(r.handler, http.MethodPost, move, "", r.asStaff(r.staffToken)); rec.Code != http.StatusForbidden || errorOf(t, rec).Code != CodeForbidden {
			t.Errorf("a cashier moved a ticket with %s: %d", move, rec.Code)
		}
	}
	if rec := send(r.handler, http.MethodGet, "/api/v1/kitchen/kitchen/tickets", "", r.asStaff(r.staffToken)); json.Unmarshal(rec.Body.Bytes(), &seen) != nil || seen.Tickets[0].Status != kitchen.TicketFired {
		t.Errorf("a refused move changed the ticket: %s", rec.Body.Bytes())
	}

	// Someone who holds kitchen.work moves it, and the move carries their
	// name (ADR-179).
	cook := r.asStaff(r.signInAs(t, "stf_PRIYA001", "2468").Token)
	rec = send(r.handler, http.MethodPost, start, "", cook)
	if err := json.Unmarshal(rec.Body.Bytes(), &seen); rec.Code != http.StatusOK || err != nil || seen.Tickets[0].Status != kitchen.TicketInProgress {
		t.Fatalf("a signed-in cook starts a ticket: %d %s", rec.Code, rec.Body.Bytes())
	}
	var history historyResponse
	rec = send(r.handler, http.MethodGet, "/api/v1/orders/"+id+"/events", "", r.asStaff(r.staffToken))
	if err := json.Unmarshal(rec.Body.Bytes(), &history); err != nil || len(history.Events) == 0 {
		t.Fatalf("the order's events: %v %s", err, rec.Body.Bytes())
	}
	last := history.Events[len(history.Events)-1]
	if last.Type != order.TypeTicketStarted || last.ActorID == 0 {
		t.Errorf("the start is by %d, type %s: want a person's", last.ActorID, last.Type)
	}

	// Changed since it was sent: the order noted, then its dish voided, with why (ADR-446).
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/notes", `{"scope":"order","text":"birthday"}`)
	_, out, _ = board(http.MethodGet, "/api/v1/kitchen/kitchen/tickets")
	noted := out.Tickets[0].ChangedSeq
	if noted == 0 {
		t.Fatalf("an order noted after the send: %+v", out.Tickets[0])
	}
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines/2/void", `{`+r.override()+`,"reason_code":"guest_changed_mind"}`)
	_, out, _ = board(http.MethodGet, "/api/v1/kitchen/kitchen/tickets")
	if got := out.Tickets[0]; got.ChangedSeq <= noted || got.Lines[0].VoidReason != "guest_changed_mind" {
		t.Errorf("after the void: changed at %d (noted at %d), reason %q", got.ChangedSeq, noted, got.Lines[0].VoidReason)
	}
}

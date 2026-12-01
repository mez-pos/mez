package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/mez-pos/mez/internal/hub"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// The stream asks for a person on a till (Phase 20 Task 68, ADR-725, RO-4),
// on the real stack: the database, the staff sessions, the order service
// publishing to the hub, and a real socket. 41g's probe was a till's token
// with nobody signed in, asking for the whole stream, and it brought every
// payment back to the first day.

// say sends a message on the socket.
func (s *socket) say(msg hub.ClientMessage) {
	s.t.Helper()
	b, err := json.Marshal(msg)
	if err != nil {
		s.t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), within)
	defer cancel()
	if err := s.conn.Write(ctx, websocket.MessageText, b); err != nil {
		s.t.Fatalf("writing %s: %v", msg.Type, err)
	}
}

// hearsNoEvent reads until the socket is quiet and fails on any event.
func (s *socket) hearsNoEvent(why string) {
	s.t.Helper()
	for {
		m, ok := s.next(300 * time.Millisecond)
		if !ok {
			return
		}
		if m.Type == string(hub.MsgEvent) || m.Type == string(hub.MsgCaughtUp) {
			s.t.Fatalf("%s, the till heard %s %d", why, m.Type, m.ID)
		}
	}
}

func TestTheStreamAsksForAPerson(t *testing.T) {
	r := newRegister(t)
	events, err := hub.New(hub.Options{Source: r.db, PingEvery: 200 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = events.Close(context.Background()) })
	orders, err := svcorder.New(svcorder.Options{DB: r.db, Publisher: svcorder.PublisherFunc(func(_ context.Context, c svcorder.Change) {
		events.Notify(c.VenueID)
	})})
	if err != nil {
		t.Fatal(err)
	}
	r.rebuild(t, WithOrders(orders), WithStream(events))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) { r.handler.ServeHTTP(w, req) }))
	t.Cleanup(server.Close)

	// A bill paid before anyone looks: the history 41g's probe read.
	sell := func() string {
		t.Helper()
		id := r.openOrder(t)
		r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines",
			`{"item_id":1,"name":"Masala chai","qty":1,"unit_price":{"minor":4000,"currency":"INR"},"station":"bar","course":1,"tax_rate":5000,"hsn":"996331"}`)
		var bill orderResponse
		rec := send(r.handler, http.MethodGet, "/api/v1/orders/"+id, "", r.asStaff(r.staffToken))
		if err := json.Unmarshal(rec.Body.Bytes(), &bill); err != nil {
			t.Fatal(err)
		}
		r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/payments", fmt.Sprintf(
			`{"method":"cash","amount":{"minor":%d,"currency":"INR"},"tip":{"minor":1000,"currency":"INR"}}`, bill.Totals.BalanceDue.Minor))
		return id
	}
	first := sell()

	// The till's token alone, nobody signed in, asking for the whole stream.
	till := dialStream(t, server.URL, r.deviceToken, hub.ClientMessage{FromStart: true}, map[int64]int{})
	welcome, ok := till.nextOf(string(hub.MsgWelcome), within)
	if !ok {
		t.Fatal("no welcome")
	}
	if welcome.From != 0 || welcome.Latest != 0 {
		t.Errorf("nobody signed in was told the venue's position: from %d, latest %d", welcome.From, welcome.Latest)
	}
	till.hearsNoEvent("with nobody signed in, asking for the whole stream")

	// A sale while the till is locked: not heard either.
	second := sell()
	till.hearsNoEvent("with nobody signed in, as a sale was made")

	// Someone signs in on the till: everything from the start, both
	// payments with them.
	till.say(hub.ClientMessage{Type: hub.MsgSession, StaffToken: r.staffToken})
	paid := map[string]bool{}
	for len(paid) < 2 {
		got := till.await("payment.tendered", within)
		paid[got[len(got)-1].OrderID] = true
	}
	if !paid[first] || !paid[second] {
		t.Errorf("signed in, heard payments on %v, want %s and %s", paid, first, second)
	}
	till.drain()

	// The session ends by the API, as the till's lock ends it: the next
	// sale is not heard, and the till is told nobody is signed in.
	if rec := send(r.handler, http.MethodDelete, "/api/v1/sessions/current", "", r.asStaff(r.staffToken)); rec.Code != http.StatusNoContent {
		t.Fatalf("sign out: %d %s", rec.Code, rec.Body)
	}
	r.staffToken = r.signIn(t, "2468").Token // someone at another till carries on selling
	sell()
	refusal, ok := till.nextOf(string(hub.MsgError), within)
	if !ok || refusal.Code != "sign_in_required" {
		t.Fatalf("after the session ended, heard %+v", refusal)
	}
	till.hearsNoEvent("after the session ended")
}

// TestTheStreamAsksForThePersonAsARequestDoes: the check the hub is handed
// takes a staff token as requireStaff takes one, a live session opened on
// this device, and nothing else; and a server with no staff hands none, so
// nobody is ever signed in on its stream.
func TestTheStreamAsksForThePersonAsARequestDoes(t *testing.T) {
	w := newTill(t)
	stream := &servedStream{}
	w.rebuild(t, WithStream(stream))
	send(w.handler, http.MethodGet, "/api/v1/stream", "", w.asDevice())
	client, _ := stream.last()
	if client.Session == nil {
		t.Fatal("the hub was handed no way to ask who is signed in")
	}
	ctx := context.Background()

	asha := w.signIn(t, "2468")
	other := pairOK(t, w.handler, newCode(t, w.devices))
	rec := send(w.handler, http.MethodPost, "/api/v1/sessions", `{"staff_id":"stf_ASHA0001","pin":"2468"}`, bearerOf(other.Token))
	var elsewhere sessionResponse
	if rec.Code != http.StatusCreated || json.Unmarshal(rec.Body.Bytes(), &elsewhere) != nil {
		t.Fatalf("sign in on another device: %d %s", rec.Code, rec.Body)
	}
	ended := w.signIn(t, "2468")
	if rec := send(w.handler, http.MethodDelete, "/api/v1/sessions/current", "", w.asStaff(ended.Token)); rec.Code != http.StatusNoContent {
		t.Fatalf("sign out: %d %s", rec.Code, rec.Body)
	}

	tests := []struct {
		name  string
		token string
		want  error
	}{
		{"a session on this device", asha.Token, nil},
		{"a session on another device", elsewhere.Token, hub.ErrNotSignedIn},
		{"a session signed out", ended.Token, hub.ErrNotSignedIn},
		{"a token of no session", "nfs_" + strings.Repeat("A", 43), hub.ErrNotSignedIn},
		{"the device's own token", w.deviceToken, hub.ErrNotSignedIn},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := client.Session(ctx, tt.token); !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
		})
	}

	t.Run("a server with no staff", func(t *testing.T) {
		alone := &servedStream{}
		srv := newTestServer(t, testConfig(), WithDevices(w.devices), WithStream(alone))
		send(srv.Handler(), http.MethodGet, "/api/v1/stream", "", w.asDevice())
		if c, n := alone.last(); n != 1 || c.Session != nil {
			t.Errorf("handed %+v (%d), want a client with no session check", c, n)
		}
	})
}

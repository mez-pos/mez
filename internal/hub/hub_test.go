package hub

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
)

var at = time.Date(2026, 9, 18, 4, 30, 0, 0, time.UTC)

// source is a stream in memory, standing in for the database. The hub's
// contract with it is small enough that a real one would only make these
// tests slower and less deliberate; internal/db tests the query itself.
type source struct {
	mu     sync.Mutex
	events []db.StreamEvent
	menu   int64
	print  int64
	floor  int64
	fail   error
}

func (s *source) PrintVersion(context.Context, int64) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fail != nil {
		return 0, s.fail
	}
	return s.print, nil
}

func (s *source) FloorVersion(context.Context, int64) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fail != nil {
		return 0, s.fail
	}
	return s.floor, nil
}

// setFloor moves the floor version on, as clearing a table would.
func (s *source) setFloor(v int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.floor = v
}

// setPrint moves the print version on, as a job change would.
func (s *source) setPrint(v int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.print = v
}

func (s *source) MenuVersion(context.Context, int64) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fail != nil {
		return 0, s.fail
	}
	return s.menu, nil
}

// setMenu moves the menu to a version, as a menu write would.
func (s *source) setMenu(v int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.menu = v
}

func (s *source) VenueEventsAfter(_ context.Context, venueID, afterID int64, limit int) ([]db.StreamEvent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fail != nil {
		return nil, s.fail
	}
	var out []db.StreamEvent
	for _, e := range s.events {
		if e.ID > afterID && len(out) < limit {
			out = append(out, e)
		}
	}
	_ = venueID
	return out, nil
}

func (s *source) VenueLastEventID(context.Context, int64) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fail != nil {
		return 0, s.fail
	}
	if len(s.events) == 0 {
		return 0, nil
	}
	return s.events[len(s.events)-1].ID, nil
}

// append adds an event to the stream and returns its id.
func (s *source) append(orderID string, table int64, payload order.Payload) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := int64(len(s.events) + 1)
	s.events = append(s.events, db.StreamEvent{
		ID: id, OrderID: 1, OrderPublicID: orderID, OrderStatus: "open", TableID: table,
		Event: order.NewEvent(id, at, 7, 3, payload),
	})
	return id
}

// appendTo adds an event the stream says concerns the stations named, as
// it does a move or a note (db.StreamEvent.Stations), and returns its id.
func (s *source) appendTo(orderID string, table int64, payload order.Payload, stations ...string) int64 {
	id := s.append(orderID, table, payload)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events[id-1].Stations = stations
	return id
}

func (s *source) breaks(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fail = err
}

// signedIn is the staff token a world's till names in its hello unless a
// test says otherwise: Meera, signed in on it.
const signedIn = "nfs_meera"

// sessions stands in for the staff sessions, as source does for the
// stream: the tokens live now on the connecting device.
type sessions struct {
	mu     sync.Mutex
	live   map[string]bool
	checks int
	fail   error
}

func (s *sessions) check(_ context.Context, token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.checks++
	if s.fail != nil {
		return s.fail
	}
	if !s.live[token] {
		return ErrNotSignedIn
	}
	return nil
}

// open signs someone in; end signs them out, or lets their session lapse.
func (s *sessions) open(token string) { s.set(token, true) }
func (s *sessions) end(token string)  { s.set(token, false) }

func (s *sessions) set(token string, live bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.live[token] = live
}

func (s *sessions) breaks(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fail = err
}

func (s *sessions) asked() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.checks
}

func line(station string) order.LineAdded {
	return order.LineAdded{
		ItemID: 1, Name: "Flat white", Qty: 1, Station: station,
		UnitPrice: money.Amount{Minor: 22000, Currency: "INR"},
	}
}

// world is a hub behind an HTTP server, with a stream to feed it and the
// staff sessions its device's socket is checked against.
type world struct {
	hub      *Hub
	src      *source
	sessions *sessions
	server   *httptest.Server
}

// till is the device every world connects as unless a test says otherwise:
// a terminal, which may ask for the whole stream.
var till = Client{VenueID: 1, DeviceID: 3, Name: "Till", Kind: auth.KindTerminal}

// worldOptions is what a test may change about a world.
type worldOptions struct {
	hub     Options
	client  Client
	noStaff bool
}

// as connects the world's socket as another device.
func as(c Client) func(*worldOptions) {
	return func(o *worldOptions) { o.client = c }
}

// withoutStaff is a server with no staff sign-in, where nobody is ever
// signed in on a device.
func withoutStaff() func(*worldOptions) {
	return func(o *worldOptions) { o.noStaff = true }
}

func newWorld(t *testing.T, opts ...func(*worldOptions)) *world {
	t.Helper()
	src := &source{}
	staff := &sessions{live: map[string]bool{signedIn: true}}
	o := worldOptions{
		hub:    Options{Source: src, PingEvery: 50 * time.Millisecond, WriteTimeout: 2 * time.Second, Batch: 3},
		client: till,
	}
	for _, fn := range opts {
		fn(&o)
	}
	if o.client.Session == nil && !o.noStaff {
		o.client.Session = staff.check
	}
	h, err := New(o.hub)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.Serve(w, r, o.client)
	}))
	t.Cleanup(func() {
		_ = h.Close(context.Background())
		srv.Close()
	})
	return &world{hub: h, src: src, sessions: staff, server: srv}
}

// client is a connected device in a test.
type client struct {
	ws *websocket.Conn
	t  *testing.T
}

func (w *world) dial(t *testing.T) *client {
	t.Helper()
	ws, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(w.server.URL, "http")+"/api/v1/stream",
		&websocket.DialOptions{Subprotocols: []string{Subprotocol}})
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = ws.CloseNow() })
	return &client{ws: ws, t: t}
}

func (c *client) send(v any) {
	c.t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		c.t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := c.ws.Write(ctx, websocket.MessageText, raw); err != nil {
		c.t.Fatalf("write: %v", err)
	}
}

// next is the next message, as a map so a test can read any of them.
func (c *client) next() map[string]any {
	c.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, raw, err := c.ws.Read(ctx)
	if err != nil {
		c.t.Fatalf("read: %v", err)
	}
	var msg map[string]any
	if err := json.Unmarshal(raw, &msg); err != nil {
		c.t.Fatalf("decoding %s: %v", raw, err)
	}
	return msg
}

// hello sends the opening message, as Meera signed in on the device unless
// it names someone else, and returns the welcome.
func (c *client) hello(msg ClientMessage) map[string]any {
	c.t.Helper()
	if msg.StaffToken == "" {
		msg.StaffToken = signedIn
	}
	return c.helloAlone(msg)
}

// helloAlone sends the opening message as it is, so with nobody signed in
// unless it names someone, and returns the welcome.
func (c *client) helloAlone(msg ClientMessage) map[string]any {
	c.t.Helper()
	msg.Type = MsgHello
	c.send(msg)
	welcome := c.next()
	if welcome["type"] != string(MsgWelcome) {
		c.t.Fatalf("first message back = %v", welcome)
	}
	return welcome
}

// eventIDs collects event ids until a caught_up arrives.
func (c *client) eventIDs() []int64 {
	c.t.Helper()
	var ids []int64
	for {
		msg := c.next()
		switch msg["type"] {
		case string(MsgEvent):
			ids = append(ids, int64(msg["id"].(float64)))
		case string(MsgCaughtUp):
			return ids
		default:
			c.t.Fatalf("unexpected message %v", msg)
		}
	}
}

// TestAReconnectLosesNothing is the phase's test: a device is cut off mid
// stream, comes back with the last id it saw, and is given the gap.
func TestAReconnectLosesNothing(t *testing.T) {
	w := newWorld(t)
	for i := range 5 {
		w.src.append("ord_AAAA1111", 4, order.NoteAdded{Scope: order.ScopeOrder, Text: fmt.Sprint("before ", i)})
	}

	first := w.dial(t)
	welcome := first.hello(ClientMessage{FromStart: true})
	if welcome["from_event_id"] != float64(0) || welcome["latest_event_id"] != float64(5) {
		t.Fatalf("welcome = %v", welcome)
	}
	got := first.eventIDs()
	// The batch is three, so the replay arrives in two goes.
	if len(got) != 3 {
		t.Fatalf("first batch = %v", got)
	}
	got = append(got, first.eventIDs()...)
	if len(got) != 5 || got[4] != 5 {
		t.Fatalf("replayed %v, want 1 to 5", got)
	}

	// The kitchen tablet's wifi dies. Three more events happen while it is
	// gone, and one more arrives as it is coming back.
	_ = first.ws.CloseNow()
	for i := range 3 {
		w.src.append("ord_AAAA1111", 4, order.NoteAdded{Scope: order.ScopeOrder, Text: fmt.Sprint("during ", i)})
	}
	waitFor(t, func() bool { return w.hub.Connections() == 0 })

	second := w.dial(t)
	welcome = second.hello(ClientMessage{LastEventID: 5})
	if welcome["from_event_id"] != float64(5) {
		t.Fatalf("welcome = %v", welcome)
	}
	if got := second.eventIDs(); len(got) != 3 || got[0] != 6 || got[2] != 8 {
		t.Fatalf("after reconnecting: %v, want 6 to 8", got)
	}

	// And it is live again.
	w.src.append("ord_AAAA1111", 4, order.NoteAdded{Scope: order.ScopeOrder, Text: "after"})
	w.hub.Notify(1)
	if got := second.eventIDs(); len(got) != 1 || got[0] != 9 {
		t.Fatalf("live: %v", got)
	}
}

// TestAMenuChangeReachesEveryone: the welcome says which menu is current,
// a new version is announced to every connection whatever it subscribed
// to, and a change whose nudge never came is found on the next ping.
func TestAMenuChangeReachesEveryone(t *testing.T) {
	w := newWorld(t)
	w.src.setMenu(4)

	till := w.dial(t)
	if welcome := till.hello(ClientMessage{}); welcome["menu_version"] != float64(4) {
		t.Fatalf("welcome = %v, want menu_version 4", welcome)
	}
	kitchen := w.dial(t)
	kitchen.hello(ClientMessage{Topics: []string{"station:kitchen"}})

	w.src.setMenu(5)
	w.hub.Notify(1)
	for name, c := range map[string]*client{"till": till, "kitchen": kitchen} {
		msg := c.next()
		if msg["type"] != string(MsgMenuChanged) || msg["version"] != float64(5) {
			t.Fatalf("%s got %v, want menu_changed 5", name, msg)
		}
	}

	// No Notify this time: the ping loop finds it.
	w.src.setMenu(6)
	if msg := till.next(); msg["type"] != string(MsgMenuChanged) || msg["version"] != float64(6) {
		t.Fatalf("after a missed nudge: %v", msg)
	}

	// Events still flow, and an unchanged menu is not announced again.
	w.src.append("ord_AAAA1111", 0, order.NoteAdded{Scope: order.ScopeOrder, Text: "hi"})
	w.hub.Notify(1)
	if got := till.eventIDs(); len(got) != 1 {
		t.Fatalf("events after the menu change: %v", got)
	}
}

// TestAPrintChangeReachesEveryone: print jobs moving is announced like the
// menu: to every connection, by version, and found on a ping if missed.
func TestAPrintChangeReachesEveryone(t *testing.T) {
	w := newWorld(t)
	w.src.setPrint(7)
	till := w.dial(t)
	if welcome := till.hello(ClientMessage{}); welcome["print_version"] != float64(7) {
		t.Fatalf("welcome = %v, want print_version 7", welcome)
	}
	kitchen := w.dial(t)
	kitchen.hello(ClientMessage{Topics: []string{"station:kitchen"}})

	w.src.setPrint(8)
	w.hub.Notify(1)
	for name, c := range map[string]*client{"till": till, "kitchen": kitchen} {
		if msg := c.next(); msg["type"] != string(MsgPrintChanged) || msg["version"] != float64(8) {
			t.Fatalf("%s got %v, want print_changed 8", name, msg)
		}
	}
	w.src.setPrint(9)
	if msg := till.next(); msg["type"] != string(MsgPrintChanged) || msg["version"] != float64(9) {
		t.Fatalf("after a missed nudge: %v", msg)
	}
}

// TestAFloorChangeReachesEveryone: a table cleared or the plan edited is
// announced like the print jobs, and found on a ping if the nudge is missed.
func TestAFloorChangeReachesEveryone(t *testing.T) {
	w := newWorld(t)
	w.src.setFloor(3)
	till := w.dial(t)
	if welcome := till.hello(ClientMessage{}); welcome["floor_version"] != float64(3) {
		t.Fatalf("welcome = %v, want floor_version 3", welcome)
	}
	other := w.dial(t)
	other.hello(ClientMessage{})

	w.src.setFloor(4)
	w.hub.Notify(1)
	for name, c := range map[string]*client{"till": till, "other": other} {
		if msg := c.next(); msg["type"] != string(MsgFloorChanged) || msg["version"] != float64(4) {
			t.Fatalf("%s got %v, want floor_changed 4", name, msg)
		}
	}
	w.src.setFloor(5)
	if msg := till.next(); msg["type"] != string(MsgFloorChanged) || msg["version"] != float64(5) {
		t.Fatalf("after a missed nudge: %v", msg)
	}
}

func TestAFreshScreenStartsAtNow(t *testing.T) {
	w := newWorld(t)
	for range 4 {
		w.src.append("ord_AAAA1111", 0, order.NoteAdded{Scope: order.ScopeOrder, Text: "old"})
	}

	c := w.dial(t)
	welcome := c.hello(ClientMessage{})
	if welcome["from_event_id"] != float64(4) {
		t.Fatalf("a fresh screen was given history: %v", welcome)
	}

	w.src.append("ord_AAAA1111", 0, order.NoteAdded{Scope: order.ScopeOrder, Text: "new"})
	w.hub.Notify(1)
	if got := c.eventIDs(); len(got) != 1 || got[0] != 5 {
		t.Fatalf("live = %v, want only the new event", got)
	}
}

// TestAClientAheadOfTheStreamStartsAgain covers a restored backup: the
// device remembers further than the database goes.
func TestAClientAheadOfTheStreamStartsAgain(t *testing.T) {
	w := newWorld(t)
	w.src.append("ord_AAAA1111", 0, order.NoteAdded{Scope: order.ScopeOrder, Text: "only"})

	c := w.dial(t)
	welcome := c.hello(ClientMessage{LastEventID: 900})
	if welcome["from_event_id"] != float64(0) {
		t.Fatalf("welcome = %v", welcome)
	}
	if got := c.eventIDs(); len(got) != 1 {
		t.Fatalf("replay = %v, want the whole stream", got)
	}
}

func TestTopicsDecideWhatIsSent(t *testing.T) {
	w := newWorld(t)
	c := w.dial(t)
	c.hello(ClientMessage{Topics: []string{prefixStation + "bar"}})

	// A bar line and a bar ticket are the station's; the kitchen's are not,
	// and neither is a note on the same order the stream names no station
	// for (one before any ticket was sent).
	w.src.append("ord_AAAA1111", 4, line("kitchen"))
	w.src.append("ord_AAAA1111", 4, order.NoteAdded{Scope: order.ScopeOrder, Text: "hi"})
	wanted := w.src.append("ord_AAAA1111", 4, line("bar"))
	w.hub.Notify(1)
	if got := c.eventIDs(); len(got) != 1 || got[0] != wanted {
		t.Fatalf("station topic gave %v, want only %d", got, wanted)
	}
	// A start at the bar is the bar's too (ADR-175).
	started := w.src.append("ord_AAAA1111", 4, order.TicketStarted{TicketSeq: 3, Station: "bar"})
	w.src.append("ord_AAAA1111", 4, order.TicketStarted{TicketSeq: 5, Station: "kitchen"})
	w.hub.Notify(1)
	if got := c.eventIDs(); len(got) != 1 || got[0] != started {
		t.Fatalf("the bar's start gave %v, want only %d", got, started)
	}
	// And so are a bump and a recall there (ADR-090).
	bumped := w.src.append("ord_AAAA1111", 4, order.TicketBumped{TicketSeq: 3, Station: "bar"})
	w.src.append("ord_AAAA1111", 4, order.TicketBumped{TicketSeq: 5, Station: "kitchen"})
	recalled := w.src.append("ord_AAAA1111", 4, order.TicketRecalled{TicketSeq: 3, Station: "bar"})
	w.hub.Notify(1)
	if got := c.eventIDs(); len(got) != 2 || got[0] != bumped || got[1] != recalled {
		t.Fatalf("the bar's bump and recall gave %v, want %d and %d", got, bumped, recalled)
	}
	// A void of a line sent to the bar names the bar, and reaches it at once;
	// a void of a line never sent names no station (ADR-392).
	voided := w.src.append("ord_AAAA1111", 4, order.LineVoided{LineID: 2, ReasonCode: "wrong_item", Station: "bar"})
	w.src.append("ord_AAAA1111", 4, order.LineVoided{LineID: 3, ReasonCode: "wrong_item"})
	w.hub.Notify(1)
	if got := c.eventIDs(); len(got) != 1 || got[0] != voided {
		t.Fatalf("the bar's void gave %v, want only %d", got, voided)
	}

	// A move or a note names no station: the stream says which stations hold
	// the order's tickets, and it reaches each of them at once (EC-17,
	// ADR-589); a station not among them hears nothing.
	movedHere := w.src.appendTo("ord_AAAA1111", 9, order.OrderTableChanged{From: 4, To: 9}, "bar", "kitchen")
	w.src.appendTo("ord_CCCC3333", 9, order.OrderTableChanged{From: 5, To: 7}, "kitchen")
	notedHere := w.src.appendTo("ord_AAAA1111", 9, order.NoteAdded{Scope: order.ScopeOrder, Text: "birthday"}, "bar")
	w.hub.Notify(1)
	if got := c.eventIDs(); len(got) != 2 || got[0] != movedHere || got[1] != notedHere {
		t.Fatalf("a move and a note at the bar gave %v, want %d and %d", got, movedHere, notedHere)
	}

	// Subscribing again replaces the topics, and a table topic follows the
	// order rather than the station.
	c.send(ClientMessage{Type: MsgSubscribe, Topics: []string{prefixTable + "4"}})
	if welcome := c.next(); welcome["type"] != string(MsgWelcome) {
		t.Fatalf("subscribe was not acknowledged: %v", welcome)
	}
	onFour := w.src.append("ord_AAAA1111", 4, order.NoteAdded{Scope: order.ScopeOrder, Text: "table four"})
	w.src.append("ord_BBBB2222", 9, order.NoteAdded{Scope: order.ScopeOrder, Text: "table nine"})
	w.hub.Notify(1)
	if got := c.eventIDs(); len(got) != 1 || got[0] != onFour {
		t.Fatalf("table topic gave %v, want only %d", got, onFour)
	}

	// An order topic, and then the venue topic, which is everything.
	c.send(ClientMessage{Type: MsgSubscribe, Topics: []string{prefixOrder + "ord_BBBB2222"}})
	c.next()
	w.src.append("ord_AAAA1111", 4, order.NoteAdded{Scope: order.ScopeOrder, Text: "not mine"})
	mine := w.src.append("ord_BBBB2222", 9, order.NoteAdded{Scope: order.ScopeOrder, Text: "mine"})
	w.hub.Notify(1)
	if got := c.eventIDs(); len(got) != 1 || got[0] != mine {
		t.Fatalf("order topic gave %v, want only %d", got, mine)
	}
}

func TestTheProtocolRefusesWhatItDoesNotUnderstand(t *testing.T) {
	t.Run("a first message that is not a hello", func(t *testing.T) {
		w := newWorld(t)
		c := w.dial(t)
		c.send(ClientMessage{Type: MsgSubscribe})
		if msg := c.next(); msg["type"] != string(MsgError) || msg["code"] != "expected_hello" {
			t.Fatalf("message = %v", msg)
		}
		// The hub closes it, which the client learns on its next read. That
		// read is also what completes the close handshake.
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if _, _, err := c.ws.Read(ctx); err == nil {
			t.Fatal("the connection survived a first message that was not a hello")
		}
		waitFor(t, func() bool { return w.hub.Connections() == 0 })
	})

	t.Run("a message that is not JSON", func(t *testing.T) {
		w := newWorld(t)
		c := w.dial(t)
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := c.ws.Write(ctx, websocket.MessageText, []byte("not json")); err != nil {
			t.Fatal(err)
		}
		if msg := c.next(); msg["code"] != "invalid_message" {
			t.Fatalf("message = %v", msg)
		}
	})

	t.Run("a message this build does not know", func(t *testing.T) {
		w := newWorld(t)
		c := w.dial(t)
		c.hello(ClientMessage{})
		c.send(map[string]string{"type": "loyalty.redeem"})
		if msg := c.next(); msg["code"] != "unknown_message" {
			t.Fatalf("message = %v", msg)
		}
	})
}

// TestASourceThatFailsClosesTheConnection: the database has gone away, so
// the socket ends rather than sitting there silently out of date.
func TestASourceThatFailsClosesTheConnection(t *testing.T) {
	w := newWorld(t)
	c := w.dial(t)
	c.hello(ClientMessage{})

	w.src.breaks(errors.New("disk I/O error"))
	w.src.append("ord_AAAA1111", 0, order.NoteAdded{Scope: order.ScopeOrder, Text: "never seen"})
	w.hub.Notify(1)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, _, err := c.ws.Read(ctx); err == nil {
		t.Fatal("the connection survived the source failing")
	}
	waitFor(t, func() bool { return w.hub.Connections() == 0 })
}

func TestShutdownDropsEveryone(t *testing.T) {
	w := newWorld(t)
	first, second := w.dial(t), w.dial(t)
	first.hello(ClientMessage{})
	second.hello(ClientMessage{})
	if w.hub.Connections() != 2 {
		t.Fatalf("%d connections, want 2", w.hub.Connections())
	}

	if err := w.hub.Close(context.Background()); err != nil {
		t.Fatalf("Close: %v", err)
	}
	waitFor(t, func() bool { return w.hub.Connections() == 0 })
	if err := w.hub.Close(context.Background()); err != nil {
		t.Errorf("closing twice: %v", err)
	}

	// And a device connecting afterwards is turned away.
	ws, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(w.server.URL, "http"),
		&websocket.DialOptions{Subprotocols: []string{Subprotocol}})
	if err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if _, _, err := ws.Read(ctx); err == nil {
			t.Error("a device connected to a closed hub")
		}
		_ = ws.CloseNow()
	}
}

func TestHeartbeat(t *testing.T) {
	w := newWorld(t)
	c := w.dial(t)
	c.hello(ClientMessage{})

	// coder/websocket answers pings underneath, so a connection that is
	// still here after several ping intervals is one the heartbeat has
	// been passing.
	time.Sleep(250 * time.Millisecond)
	if w.hub.Connections() != 1 {
		t.Fatalf("the heartbeat closed a healthy connection")
	}
	w.src.append("ord_AAAA1111", 0, order.NoteAdded{Scope: order.ScopeOrder, Text: "still working"})
	w.hub.Notify(1)
	if got := c.eventIDs(); len(got) != 1 {
		t.Errorf("after the heartbeat: %v", got)
	}
}

func TestNewRefusesNoSource(t *testing.T) {
	if _, err := New(Options{}); err == nil {
		t.Error("New with no source succeeded")
	}
}

// waitFor polls until cond is true, or fails the test.
func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("timed out waiting")
}

// TestARevokedDeviceIsCutOff: a stream is authenticated when it opens, so
// revoking a device must reach the socket it already holds, or the device
// goes on receiving every event of the venue for as long as it keeps the
// connection alive.
func TestARevokedDeviceIsCutOff(t *testing.T) {
	w := newWorld(t)
	c := w.dial(t)
	c.hello(ClientMessage{})
	if w.hub.Connections() != 1 {
		t.Fatalf("%d connections, want 1", w.hub.Connections())
	}

	// Another device of the venue is left alone.
	w.hub.Disconnect(1, 99)
	if w.hub.Connections() != 1 {
		t.Fatalf("cutting a device that is not connected dropped %d connections", 1-w.hub.Connections())
	}

	w.hub.Disconnect(1, 3)
	waitFor(t, func() bool { return w.hub.Connections() == 0 })
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, _, err := c.ws.Read(ctx); err == nil {
		t.Error("the revoked device's socket is still open")
	}
}

// TestADeviceCannotHoldTheHub: one device gets a handful of streams, and
// the next is refused at the door with a policy violation, while the ones
// it already holds carry on.
func TestADeviceCannotHoldTheHub(t *testing.T) {
	w := newWorld(t)
	var held []*client
	for range maxConnsPerDevice {
		c := w.dial(t)
		c.hello(ClientMessage{})
		held = append(held, c)
	}
	if n := w.hub.Connections(); n != maxConnsPerDevice {
		t.Fatalf("%d connections, want %d", n, maxConnsPerDevice)
	}

	refused := w.dial(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, _, err := refused.ws.Read(ctx)
	if status := websocket.CloseStatus(err); status != websocket.StatusPolicyViolation {
		t.Fatalf("the ninth connection read %v (close status %d), want a policy violation", err, status)
	}
	if n := w.hub.Connections(); n != maxConnsPerDevice {
		t.Errorf("%d connections after the refusal, want %d still held", n, maxConnsPerDevice)
	}

	// Letting one go makes room for one more.
	_ = held[0].ws.CloseNow()
	waitFor(t, func() bool { return w.hub.Connections() == maxConnsPerDevice-1 })
	again := w.dial(t)
	again.hello(ClientMessage{})
}

// TestFromStartIsNotForTheKitchen: a terminal or back office may replay the
// whole stream, and a kitchen display asking for it is started from the
// latest position instead, as if it had sent no position at all.
func TestFromStartIsNotForTheKitchen(t *testing.T) {
	tests := []struct {
		name     string
		kind     auth.DeviceKind
		wantFrom float64
	}{
		{"a terminal replays from the start", auth.KindTerminal, 0},
		{"a back office replays from the start", auth.KindBackOffice, 0},
		{"a kitchen display starts from now", auth.KindKitchen, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t, as(Client{VenueID: 1, DeviceID: 3, Name: "Screen", Kind: tt.kind}))
			for i := range 5 {
				w.src.append("ord_AAAA1111", 4, order.NoteAdded{Scope: order.ScopeOrder, Text: fmt.Sprint("before ", i)})
			}
			c := w.dial(t)
			welcome := c.hello(ClientMessage{FromStart: true})
			if welcome["from_event_id"] != tt.wantFrom || welcome["latest_event_id"] != float64(5) {
				t.Fatalf("welcome = %v, want from %v", welcome, tt.wantFrom)
			}
		})
	}
}

// TestAGoneDeviceLeavesTheMapAtOnce: a device whose socket stops answering
// is out of Connections() as soon as its stream ends, not after the close
// handshake has waited for a peer that is not there.
func TestAGoneDeviceLeavesTheMapAtOnce(t *testing.T) {
	w := newWorld(t)
	c := w.dial(t)
	c.hello(ClientMessage{})
	if w.hub.Connections() != 1 {
		t.Fatalf("%d connections, want 1", w.hub.Connections())
	}
	// The peer is cut without a close frame, as a dead tablet is, and the
	// hub must notice within the ping, not after a five second handshake.
	_ = c.ws.CloseNow()
	began := time.Now()
	waitFor(t, func() bool { return w.hub.Connections() == 0 })
	if took := time.Since(began); took > 2*time.Second {
		t.Errorf("the device lingered %s after it was gone", took)
	}
}

package hub

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/domain/order"
)

// The message types, in both directions. They are a contract: a terminal
// switches on them, and they are generated into TypeScript.
const (
	// From the client.
	MsgHello     MessageType = "hello"     // first message: where I am, what I want
	MsgSubscribe MessageType = "subscribe" // change my topics
	MsgSession   MessageType = "session"   // who is signed in on me now: a staff token, or none

	// From the server.
	MsgWelcome      MessageType = "welcome"       // your position and what you are subscribed to
	MsgEvent        MessageType = "event"         // one event
	MsgCaughtUp     MessageType = "caught_up"     // you have everything up to this position
	MsgMenuChanged  MessageType = "menu_changed"  // the venue's menu has a new version
	MsgPrintChanged MessageType = "print_changed" // the venue's print jobs moved
	MsgFloorChanged MessageType = "floor_changed" // the venue's floor moved other than by an order event
	MsgError        MessageType = "error"         // what you sent could not be used
)

// MessageType names a message in either direction.
type MessageType string

// ClientMessage is anything a client sends to the hub. Only a handful of
// fields are ever set; the type says which.
type ClientMessage struct {
	Type MessageType `json:"type"`

	// LastEventID is the position the client has. Zero with Replay false
	// means "only what happens next", which is what a screen opening fresh
	// wants; a reconnecting one sends the last id it saw. A kitchen display
	// further back than a reconnect's gap, or ahead of the stream, is
	// started from now and reads its board again (ADR-726).
	LastEventID int64 `json:"last_event_id,omitempty"`

	// FromStart asks for the venue's whole stream. A kitchen display is
	// not allowed it: it rebuilds from the open tickets over HTTP and
	// streams from now, and asking for the whole day is answered as if it
	// had asked for the latest position.
	FromStart bool `json:"from_start,omitempty"`

	Topics []string `json:"topics,omitempty"`

	// StaffToken is the session of the person signed in on the device, in
	// a hello or a session message; none is nobody. A till or a back office
	// hears no order event, live or replayed, without one (ADR-725). It
	// rides on the socket and not in the handshake: a sign-in and a lock
	// change it many times a shift, and the socket keeps the device's
	// place while nobody is signed in.
	StaffToken string `json:"staff_token,omitempty"`
}

// WelcomeMessage answers the hello, and a later subscribe.
type WelcomeMessage struct {
	Type     MessageType `json:"type"`
	VenueID  int64       `json:"venue_id"`
	DeviceID int64       `json:"device_id"`
	From     int64       `json:"from_event_id"`
	Latest   int64       `json:"latest_event_id"`
	Topics   []string    `json:"topics"`

	// MenuVersion is the venue's menu as of this welcome. A client whose
	// cached menu is another version fetches it again: a reconnect is when
	// a menu_changed missed while offline is caught.
	MenuVersion int64 `json:"menu_version"`
	// PrintVersion is the venue's print jobs as of this welcome.
	PrintVersion int64 `json:"print_version"`
	// FloorVersion is the venue's floor as of this welcome.
	FloorVersion int64 `json:"floor_version"`
}

// EventMessage is one event on the wire, with the little about its order
// that a screen needs to file it.
type EventMessage struct {
	Type    MessageType `json:"type"`
	ID      int64       `json:"id"`
	OrderID string      `json:"order_id"`
	Status  string      `json:"order_status"`
	TableID int64       `json:"table_id,omitempty"`
	Station string      `json:"station,omitempty"`
	Event   order.Event `json:"event"`
}

// MenuChangedMessage says the venue's menu is at a new version. It goes to
// every connection, whatever its topics: a kitchen watching one station
// still needs that station's new items. It carries the version and not the
// menu, which the client fetches from GET /api/v1/menu.
type MenuChangedMessage struct {
	Type    MessageType `json:"type"`
	Version int64       `json:"version"`
}

// PrintChangedMessage says the venue's print jobs have moved: queued,
// printed, failed, retried. Like the menu's, it goes to every connection
// and carries a version, not the jobs, which the client reads from
// GET /api/v1/print-jobs (ADR-081).
type PrintChangedMessage struct {
	Type    MessageType `json:"type"`
	Version int64       `json:"version"`
}

// FloorChangedMessage says the venue's floor has changed in a way its
// orders' events do not show: the plan edited, a table cleared. The client
// reads the floor again from GET /api/v1/floor/live (ADR-086). A change an
// order makes, seating or settling, arrives as that order's event.
type FloorChangedMessage struct {
	Type    MessageType `json:"type"`
	Version int64       `json:"version"`
}

// CaughtUpMessage says the client has everything up to a position.
type CaughtUpMessage struct {
	Type MessageType `json:"type"`
	ID   int64       `json:"id"`
}

// ErrorMessage says what the client sent could not be used.
type ErrorMessage struct {
	Type    MessageType `json:"type"`
	Code    string      `json:"code"`
	Message string      `json:"message"`
}

// conn is one connected device.
type conn struct {
	hub    *Hub
	ws     *websocket.Conn
	client Client

	// cut ends the connection from outside its own loop: the hub calls it
	// when the device is revoked, so a socket opened while the device was
	// paired does not go on streaming after it is not.
	cut context.CancelFunc

	// woken has room for one nudge. More than one pending nudge says
	// nothing extra: the reader will go to the database and find whatever
	// is there.
	woken chan struct{}

	mu     sync.Mutex
	topics map[string]struct{}
	cursor int64
	// staff is the token of the person signed in on the device, as last
	// checked; empty is nobody. The read loop sets it, the writer reads it.
	staff string

	// menu, print and floor are the versions this connection last told its
	// client about. Only the writing goroutine touches them.
	menu  int64
	print int64
	floor int64
}

// wake tells the connection there may be more to read, without blocking.
func (c *conn) wake() {
	select {
	case c.woken <- struct{}{}:
	default:
	}
}

// run reads the client's hello, then streams until something ends it.
func (c *conn) run(ctx context.Context) error {
	// A client that connects and says nothing holds a slot for nothing;
	// the hello has as long as a write does.
	helloCtx, cancelHello := context.WithTimeout(ctx, c.hub.writeTimeout)
	hello, err := c.readHello(helloCtx)
	cancelHello()
	if err != nil {
		return err
	}
	refused, err := c.signIn(ctx, hello.StaffToken)
	if err != nil {
		return err
	}
	latest, err := c.hub.source.VenueLastEventID(ctx, c.client.VenueID)
	if err != nil {
		return err
	}
	c.menu, err = c.hub.source.MenuVersion(ctx, c.client.VenueID)
	if err != nil {
		return err
	}
	c.print, err = c.hub.source.PrintVersion(ctx, c.client.VenueID)
	if err != nil {
		return err
	}
	c.floor, err = c.hub.source.FloorVersion(ctx, c.client.VenueID)
	if err != nil {
		return err
	}

	from := c.startAt(hello, latest)
	c.setCursor(from)
	c.setTopics(hello.Topics)

	// A device that hears nothing yet has nothing to catch up on: its
	// welcome says it is where it asked to be, and keeps the venue's
	// position to itself. A sign-in later replays the gap from there.
	if !c.hears() {
		latest = from
	}
	if err := c.hub.writeJSON(ctx, c.ws, WelcomeMessage{
		Type: MsgWelcome, VenueID: c.client.VenueID, DeviceID: c.client.DeviceID,
		From: from, Latest: latest, Topics: c.topicList(), MenuVersion: c.menu, PrintVersion: c.print,
		FloorVersion: c.floor,
	}); err != nil {
		return err
	}
	if refused {
		if err := c.signInRequired(ctx); err != nil {
			return err
		}
	}

	// One goroutine reads the client's control messages; this one writes.
	// The read loop is also what notices a dead connection, since a pong
	// arrives there.
	errs := make(chan error, 1)
	go func() { errs <- c.readLoop(ctx) }()

	ping := time.NewTicker(c.hub.pingEvery)
	defer ping.Stop()

	for {
		if err := c.drain(ctx); err != nil {
			return err
		}
		if err := c.checkVersions(ctx); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-errs:
			return err
		case <-c.woken:
		case <-ping.C:
			// A ping doubles as a check that the socket is still there,
			// and the drain above covers a nudge that was missed.
			pingCtx, cancel := context.WithTimeout(ctx, c.hub.writeTimeout)
			err := c.ws.Ping(pingCtx)
			cancel()
			if err != nil {
				return fmt.Errorf("hub: pinging device %d: %w", c.client.DeviceID, err)
			}
		}
	}
}

// startAt is the position a connection's stream starts after: where the
// client asked to be, unless it cannot be given that. A start other than
// where it asked tells the client to read its screens again (a resync).
func (c *conn) startAt(hello ClientMessage, latest int64) int64 {
	from := hello.LastEventID
	kitchen := isKitchen(c.client.Kind)
	log := func(msg string) {
		c.hub.log.Info(msg, "venue_id", c.client.VenueID, "device_id", c.client.DeviceID,
			"client_at", from, "stream_at", latest)
	}
	switch {
	case hello.FromStart && kitchen:
		// A kitchen display rebuilding itself has the open tickets over
		// HTTP; the whole stream is every sale of the day, which is not
		// its business and is a venue's worth of writes per reconnect.
		c.hub.log.Warn("a kitchen display asked for the whole stream, starting it from the latest position instead",
			"venue_id", c.client.VenueID, "device_id", c.client.DeviceID, "stream_at", latest)
		return latest
	case hello.FromStart:
		return 0
	case from <= 0:
		// No position: start from now, so a screen opening fresh is not
		// buried under the day's history.
		return latest
	case from > latest && kitchen:
		// Ahead of the stream, a kitchen display is not replayed the whole
		// of it either: its board reads itself again.
		log("a kitchen display is ahead of the stream, starting it from the latest position")
		return latest
	case from > latest:
		// A client remembering further than the database goes: a restored
		// backup, or another venue's id. Sending it nothing would leave it
		// silent forever, so it starts again from the top.
		c.hub.log.Warn("a device is ahead of the stream, replaying it whole",
			"venue_id", c.client.VenueID, "device_id", c.client.DeviceID, "client_at", from, "stream_at", latest)
		return 0
	case kitchen && latest-from > c.hub.kitchenReplay:
		// Further back than a reconnect's gap: a display that slept, or a
		// token asking for history. Started from now, it reads its board
		// again over HTTP, which a replay would only have told it to do
		// (ADR-726). Every morning's first connection lands here, so it is
		// no warning.
		log("a kitchen display is further back than a reconnect's gap, starting it from the latest position")
		return latest
	}
	return from
}

// readHello waits for the first message, which must be a hello.
func (c *conn) readHello(ctx context.Context) (ClientMessage, error) {
	msg, err := c.read(ctx)
	if err != nil {
		return ClientMessage{}, err
	}
	if msg.Type != MsgHello {
		_ = c.hub.writeJSON(ctx, c.ws, ErrorMessage{Type: MsgError, Code: "expected_hello", Message: "say hello first"})
		return ClientMessage{}, fmt.Errorf("hub: first message was %q, not a hello", msg.Type)
	}
	return msg, nil
}

// readLoop handles everything the client says after the hello.
func (c *conn) readLoop(ctx context.Context) error {
	for {
		msg, err := c.read(ctx)
		if err != nil {
			return err
		}
		switch msg.Type {
		case MsgSubscribe:
			c.setTopics(msg.Topics)
			// The versions are read by the writing goroutine only, so the
			// reply carries none: a client compares versions on the
			// messages that announce a change, not on this.
			if err := c.hub.writeJSON(ctx, c.ws, WelcomeMessage{
				Type: MsgWelcome, VenueID: c.client.VenueID, DeviceID: c.client.DeviceID,
				From: c.at(), Latest: c.at(), Topics: c.topicList(),
			}); err != nil {
				return err
			}
		case MsgSession:
			refused, err := c.signIn(ctx, msg.StaffToken)
			if err != nil {
				return err
			}
			if refused {
				if err := c.signInRequired(ctx); err != nil {
					return err
				}
				continue
			}
			// Answered as a subscribe is, so the client knows it was
			// heard; then whatever happened since its place, if it now
			// hears, follows from the writer.
			if err := c.hub.writeJSON(ctx, c.ws, WelcomeMessage{
				Type: MsgWelcome, VenueID: c.client.VenueID, DeviceID: c.client.DeviceID,
				From: c.at(), Latest: c.at(), Topics: c.topicList(),
			}); err != nil {
				return err
			}
			c.wake()
		default:
			if err := c.hub.writeJSON(ctx, c.ws, ErrorMessage{
				Type: MsgError, Code: "unknown_message", Message: "this build does not understand " + string(msg.Type),
			}); err != nil {
				return err
			}
		}
	}
}

func (c *conn) read(ctx context.Context) (ClientMessage, error) {
	_, raw, err := c.ws.Read(ctx)
	if err != nil {
		return ClientMessage{}, err
	}
	var msg ClientMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		_ = c.hub.writeJSON(ctx, c.ws, ErrorMessage{Type: MsgError, Code: "invalid_message", Message: "that is not a message this endpoint takes"})
		return ClientMessage{}, fmt.Errorf("hub: decoding a client message: %w", err)
	}
	return msg, nil
}

// drain sends everything the venue has after this connection's position,
// in batches, until there is nothing left.
func (c *conn) drain(ctx context.Context) error {
	for {
		// Nobody signed in: nothing is read, and the place is kept for
		// when someone is.
		if !c.hears() {
			return nil
		}
		events, err := c.hub.source.VenueEventsAfter(ctx, c.client.VenueID, c.at(), c.hub.batch)
		if err != nil {
			return err
		}
		if len(events) == 0 {
			return nil
		}
		// The person is asked for again before anything is written, as a
		// request asks on every call: a session ended since it was named
		// (a sign-out, the lock, its hours run out, its person let go)
		// hears none of this batch.
		if ok, err := c.stillSignedIn(ctx); err != nil || !ok {
			return err
		}
		for _, e := range events {
			// A lock said on the socket mid-batch: the rest waits, from
			// this event, for the next sign-in.
			if !c.hears() {
				return nil
			}
			// Passed over or written, the place moves past it: a client
			// is told how far it has been taken by caught_up.
			if c.gives(e) {
				if err := c.hub.writeJSON(ctx, c.ws, c.message(e)); err != nil {
					return err
				}
			}
			c.setCursor(e.ID)
		}
		if err := c.hub.writeJSON(ctx, c.ws, CaughtUpMessage{Type: MsgCaughtUp, ID: c.at()}); err != nil {
			return err
		}
		if len(events) < c.hub.batch {
			return nil
		}
	}
}

// checkVersions tells the client when the venue's menu, print jobs or floor
// have moved on. It runs after every drain, so like an event, a change whose
// nudge was missed is caught on the next ping.
func (c *conn) checkVersions(ctx context.Context) error {
	src := c.hub.source
	if err := c.checkVersion(ctx, &c.menu, src.MenuVersion, func(v int64) any {
		return MenuChangedMessage{Type: MsgMenuChanged, Version: v}
	}); err != nil {
		return err
	}
	if err := c.checkVersion(ctx, &c.print, src.PrintVersion, func(v int64) any {
		return PrintChangedMessage{Type: MsgPrintChanged, Version: v}
	}); err != nil {
		return err
	}
	return c.checkVersion(ctx, &c.floor, src.FloorVersion, func(v int64) any {
		return FloorChangedMessage{Type: MsgFloorChanged, Version: v}
	})
}

// checkVersion reads one of the venue's versions and, if it differs from the
// one the client was last told, tells it and remembers the new one in told.
func (c *conn) checkVersion(ctx context.Context, told *int64,
	read func(context.Context, int64) (int64, error), message func(int64) any) error {
	version, err := read(ctx, c.client.VenueID)
	if err != nil {
		return err
	}
	if version == *told {
		return nil
	}
	if err := c.hub.writeJSON(ctx, c.ws, message(version)); err != nil {
		return err
	}
	*told = version
	return nil
}

// gives reports whether an event goes to this connection: one of its topics,
// and on a kitchen display, one of the kitchen's events (ADR-726).
func (c *conn) gives(e db.StreamEvent) bool {
	if isKitchen(c.client.Kind) && !kitchenHears(e.Event) {
		return false
	}
	return c.wants(e)
}

// message is an event as this connection is sent it. A kitchen display is
// given its dishes without their money (forKitchen), and is not told the
// order's status: "settling" says a payment stands on a bill still open,
// which none of its answers over HTTP says. It learns that an order closed
// by order.closed.
func (c *conn) message(e db.StreamEvent) EventMessage {
	m := toMessage(e)
	if isKitchen(c.client.Kind) {
		m.Status = ""
		m.Event = forKitchen(m.Event)
	}
	return m
}

// wants reports whether this connection is subscribed to an event.
func (c *conn) wants(e db.StreamEvent) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, all := c.topics[TopicVenue]; all {
		return true
	}
	for _, t := range topicsOf(e) {
		if _, ok := c.topics[t]; ok {
			return true
		}
	}
	return false
}

// topicsOf is where an event belongs: its order, its table, the station it
// names, if it names one, and, for a move or a note, which name none, each
// station holding the order's tickets, as the stream says (EC-17, ADR-589).
func topicsOf(e db.StreamEvent) []string {
	topics := []string{prefixOrder + e.OrderPublicID}
	if e.TableID > 0 {
		topics = append(topics, prefixTable+strconv.FormatInt(e.TableID, 10))
	}
	if station := stationOf(e.Event); station != "" {
		topics = append(topics, prefixStation+station)
	}
	for _, station := range e.Stations {
		topics = append(topics, prefixStation+station)
	}
	return topics
}

// stationOf is the station an event concerns. A ticket is sent to one,
// started, bumped and recalled there, its dishes done there (ADR-449) and
// served from its pass (ADR-452); a line belongs to one, and a void of a
// line sent names its station (ADR-392). A dish and a ticket carried from
// another party's order arrive at theirs (ADR-644). Nothing else does.
func stationOf(e order.Event) string {
	switch p := e.Payload.(type) {
	case order.TicketSent:
		return p.Station
	case order.TicketBumped:
		return p.Station
	case order.TicketRecalled:
		return p.Station
	case order.TicketStarted:
		return p.Station
	case order.TicketLineDone:
		return p.Station
	case order.TicketServed:
		return p.Station
	case order.TicketReprinted:
		return p.Station
	case order.LineAdded:
		return p.Station
	case order.LineVoided:
		return p.Station
	case order.LineCarried:
		return p.Station
	case order.TicketCarried:
		return p.Station
	default:
		return ""
	}
}

func toMessage(e db.StreamEvent) EventMessage {
	return EventMessage{
		Type: MsgEvent, ID: e.ID, OrderID: e.OrderPublicID, Status: e.OrderStatus,
		TableID: e.TableID, Station: stationOf(e.Event), Event: e.Event,
	}
}

// signIn takes the staff token a device names, in its hello or a session
// message, as who is signed in on it from now. An empty one is nobody, and
// is no refusal. refused is a token named and not live: the device is then
// nobody's too, and is told so.
func (c *conn) signIn(ctx context.Context, token string) (refused bool, err error) {
	if token == "" {
		c.setStaff("")
		return false, nil
	}
	if c.client.Session == nil {
		c.setStaff("")
		return true, nil
	}
	switch err := c.client.Session(ctx, token); {
	case errors.Is(err, ErrNotSignedIn):
		c.setStaff("")
		c.hub.log.Info("a staff session named on the stream is not live; the device hears nothing until someone signs in",
			"venue_id", c.client.VenueID, "device_id", c.client.DeviceID)
		return true, nil
	case err != nil:
		return false, fmt.Errorf("hub: checking device %d's staff session: %w", c.client.DeviceID, err)
	}
	c.setStaff(token)
	return false, nil
}

// stillSignedIn asks again whether the device's person is signed in, before
// a batch is written. A device that hears alone needs nobody. One whose
// session has ended is told so, and hears nothing more until someone signs
// in on it; ok is then false, with no error, and the connection stays.
func (c *conn) stillSignedIn(ctx context.Context) (ok bool, err error) {
	if hearsAlone(c.client.Kind) {
		return true, nil
	}
	token := c.staffToken()
	if token == "" || c.client.Session == nil {
		return false, nil
	}
	switch err := c.client.Session(ctx, token); {
	case errors.Is(err, ErrNotSignedIn):
		// Only the token that was checked: a sign-in or a lock the read
		// loop took meanwhile stands, is not told it has ended, and is
		// read for by the wake it brought.
		if !c.dropStaff(token) {
			return false, nil
		}
		c.hub.log.Info("a staff session on the stream has ended; the device hears nothing until someone signs in",
			"venue_id", c.client.VenueID, "device_id", c.client.DeviceID)
		return false, c.signInRequired(ctx)
	case err != nil:
		return false, fmt.Errorf("hub: checking device %d's staff session: %w", c.client.DeviceID, err)
	}
	return true, nil
}

// signInRequired tells the client that nobody is signed in on it as far as
// the stream goes, in the code a request is refused with, so a till locks
// as it would for a refused request.
func (c *conn) signInRequired(ctx context.Context) error {
	return c.hub.writeJSON(ctx, c.ws, ErrorMessage{
		Type: MsgError, Code: "sign_in_required", Message: "sign in to hear the venue's orders",
	})
}

// hears reports whether the venue's orders go to this connection now.
func (c *conn) hears() bool {
	return hearsAlone(c.client.Kind) || c.staffToken() != ""
}

func (c *conn) staffToken() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.staff
}

func (c *conn) setStaff(token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.staff = token
}

// dropStaff forgets the device's person if it is still the one named, and
// reports whether it did.
func (c *conn) dropStaff(token string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.staff != token {
		return false
	}
	c.staff = ""
	return true
}

func (c *conn) at() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cursor
}

func (c *conn) setCursor(id int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cursor = id
}

// setTopics replaces the subscription. An empty list means the venue topic,
// which is everything: a client that asks for nothing in particular gets
// the lot rather than silence.
func (c *conn) setTopics(topics []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.topics = map[string]struct{}{}
	for _, t := range topics {
		if t = strings.TrimSpace(t); t != "" {
			c.topics[t] = struct{}{}
		}
	}
	if len(c.topics) == 0 {
		c.topics[TopicVenue] = struct{}{}
	}
}

func (c *conn) topicList() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, 0, len(c.topics))
	for t := range c.topics {
		out = append(out, t)
	}
	slices.Sort(out)
	return out
}

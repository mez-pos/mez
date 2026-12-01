package hub

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/domain/order"
)

// The stream asks for a person on a till and on a back office (Phase 20
// Task 68, ADR-725, RO-4). A paired device's token alone used to bring the
// venue's whole history: every payment with its tip and who took it, to a
// till left locked. Now only a kitchen display hears with nobody signed in.

// note adds an event about nothing in particular and nudges the hub.
func (w *world) note(text string) int64 {
	id := w.src.append("ord_AAAA1111", 4, order.NoteAdded{Scope: order.ScopeOrder, Text: text})
	w.hub.Notify(1)
	return id
}

// settle waits long enough for the hub to have read whatever is there:
// a nudge, or failing that two pings.
func settle() { time.Sleep(150 * time.Millisecond) }

// eventsTo reads events until the hub says it is caught up at last, and
// returns their ids. Anything else heard first fails the test.
func (c *client) eventsTo(last int64) []int64 {
	c.t.Helper()
	var ids []int64
	for {
		msg := c.next()
		switch msg["type"] {
		case string(MsgEvent):
			ids = append(ids, int64(msg["id"].(float64)))
		case string(MsgCaughtUp):
			if int64(msg["id"].(float64)) >= last {
				return ids
			}
		default:
			c.t.Fatalf("heard %v while catching up to %d", msg, last)
		}
	}
}

// signIn names someone on the open socket, and fails the test unless the
// hub's answer is the next thing heard: so nothing came before it.
func (c *client) signIn(token string) {
	c.t.Helper()
	c.send(ClientMessage{Type: MsgSession, StaffToken: token})
	if msg := c.next(); msg["type"] != string(MsgWelcome) {
		c.t.Fatalf("heard %v before the sign-in's answer", msg)
	}
}

// refused fails the test unless the next thing heard is the hub saying
// nobody is signed in.
func (c *client) refused() {
	c.t.Helper()
	if msg := c.next(); msg["type"] != string(MsgError) || msg["code"] != "sign_in_required" {
		c.t.Fatalf("heard %v, want sign_in_required", msg)
	}
}

// TestNobodySignedInHearsNothing: a till, a back office or any device that
// is not a kitchen display, with nobody signed in, is replayed nothing
// however it asks and hears nothing live; its welcome keeps the venue's
// position to itself. Signing in then gives it everything from where it
// asked to be, the sale made meanwhile included: nothing lost.
func TestNobodySignedInHearsNothing(t *testing.T) {
	asks := []struct {
		name     string
		hello    ClientMessage
		wantFrom float64
		wantGap  []int64
	}{
		{"no position", ClientMessage{}, 5, []int64{6}},
		{"the whole stream", ClientMessage{FromStart: true}, 0, []int64{1, 2, 3, 4, 5, 6}},
		{"a position near the start", ClientMessage{LastEventID: 1}, 1, []int64{2, 3, 4, 5, 6}},
		{"a position ahead of the stream", ClientMessage{LastEventID: 99}, 0, []int64{1, 2, 3, 4, 5, 6}},
	}
	kinds := []auth.DeviceKind{auth.KindTerminal, auth.KindBackOffice, auth.KindGuest}

	for _, kind := range kinds {
		for _, a := range asks {
			t.Run(fmt.Sprintf("%s, %s", kind, a.name), func(t *testing.T) {
				w := newWorld(t, as(Client{VenueID: 1, DeviceID: 3, Name: "Screen", Kind: kind}))
				for i := range 5 {
					w.src.append("ord_AAAA1111", 4, order.NoteAdded{Scope: order.ScopeOrder, Text: fmt.Sprint("before ", i)})
				}
				c := w.dial(t)
				welcome := c.helloAlone(a.hello)
				if welcome["from_event_id"] != a.wantFrom || welcome["latest_event_id"] != a.wantFrom {
					t.Fatalf("welcome = %v, want from and latest both %v", welcome, a.wantFrom)
				}

				// A sale while nobody is signed in, read by the hub and not sent.
				w.note("while locked")
				settle()

				c.signIn(signedIn)
				if got := c.eventsTo(6); !slices.Equal(got, a.wantGap) {
					t.Errorf("after the sign-in heard %v, want %v", got, a.wantGap)
				}
			})
		}
	}
}

// TestASessionThatEndsHearsNoMore: the person is asked for again before
// every batch, so a session ended any way (a sign-out, the lock, its hours
// run out, its person let go: each is a session the check no longer takes)
// hears nothing after it, and is told. The device's place is kept, and the
// next person to sign in hears what was sold meanwhile.
func TestASessionThatEndsHearsNoMore(t *testing.T) {
	w := newWorld(t)
	c := w.dial(t)
	c.hello(ClientMessage{})
	w.note("signed in")
	if got := c.eventsTo(1); !slices.Equal(got, []int64{1}) {
		t.Fatalf("signed in, heard %v", got)
	}

	w.sessions.end(signedIn)
	w.note("after the session ended")
	c.refused()
	settle()
	w.note("and another")
	settle()

	w.sessions.open("nfs_arjun")
	c.signIn("nfs_arjun")
	if got := c.eventsTo(3); !slices.Equal(got, []int64{2, 3}) {
		t.Errorf("Arjun signed in and heard %v, want what was sold meanwhile, 2 and 3", got)
	}
}

// TestSigningOutOnTheSocket: a session message naming nobody, as a till
// sends when it locks, stops what the device hears at once, with no
// refusal: it asked.
func TestSigningOutOnTheSocket(t *testing.T) {
	w := newWorld(t)
	c := w.dial(t)
	c.hello(ClientMessage{})
	c.signIn("")
	w.note("while locked")
	settle()
	c.signIn(signedIn)
	if got := c.eventsTo(1); !slices.Equal(got, []int64{1}) {
		t.Errorf("signed in again, heard %v", got)
	}
}

// TestASessionThatIsNoneIsTold: a token named that opens no live session
// is answered sign_in_required, the code a request is refused with, so a
// till locks; the device hears nothing until someone signs in.
func TestASessionThatIsNoneIsTold(t *testing.T) {
	tests := []struct {
		name  string
		opts  []func(*worldOptions)
		hello ClientMessage
	}{
		{"named in the hello", nil, ClientMessage{StaffToken: "nfs_nobody"}},
		{"on a server with no staff", []func(*worldOptions){withoutStaff()}, ClientMessage{StaffToken: signedIn}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t, tt.opts...)
			w.note("before")
			c := w.dial(t)
			welcome := c.helloAlone(tt.hello)
			if welcome["latest_event_id"] != welcome["from_event_id"] {
				t.Errorf("a refused device was told the venue's position: %v", welcome)
			}
			c.refused()
		})
	}

	t.Run("named on the socket", func(t *testing.T) {
		w := newWorld(t)
		c := w.dial(t)
		c.hello(ClientMessage{})
		c.send(ClientMessage{Type: MsgSession, StaffToken: "nfs_nobody"})
		c.refused()
		w.note("after the refusal")
		settle()
		c.signIn(signedIn)
		if got := c.eventsTo(1); !slices.Equal(got, []int64{1}) {
			t.Errorf("signed in after a refusal, heard %v", got)
		}
	})
}

// TestAKitchenHearsWithNobody: a kitchen display has no person to sign in
// and hears its tickets as it always has, never asked for one.
func TestAKitchenHearsWithNobody(t *testing.T) {
	w := newWorld(t, as(Client{VenueID: 1, DeviceID: 5, Name: "Pass", Kind: auth.KindKitchen}))
	c := w.dial(t)
	c.helloAlone(ClientMessage{})
	w.note("for the pass")
	if got := c.eventsTo(1); !slices.Equal(got, []int64{1}) {
		t.Errorf("the kitchen heard %v", got)
	}
	if n := w.sessions.asked(); n != 0 {
		t.Errorf("a kitchen display was asked for a person %d times", n)
	}
}

// TestTheSessionIsAskedBeforeEachBatch: a replay in three batches asks
// three times, besides the hello's.
func TestTheSessionIsAskedBeforeEachBatch(t *testing.T) {
	w := newWorld(t)
	for i := range 7 {
		w.src.append("ord_AAAA1111", 4, order.NoteAdded{Scope: order.ScopeOrder, Text: fmt.Sprint(i)})
	}
	c := w.dial(t)
	c.hello(ClientMessage{FromStart: true})
	if got := c.eventsTo(7); len(got) != 7 {
		t.Fatalf("replayed %v", got)
	}
	if n := w.sessions.asked(); n < 4 {
		t.Errorf("asked %d times for a hello and three batches", n)
	}
}

// TestASessionCheckThatFailsClosesTheConnection: a check that cannot answer
// (the database gone) is a stream that cannot go on, as a failed read is,
// and not a device signed out.
func TestASessionCheckThatFailsClosesTheConnection(t *testing.T) {
	w := newWorld(t)
	c := w.dial(t)
	c.hello(ClientMessage{})
	w.sessions.breaks(errors.New("database gone"))
	w.note("unheard")
	waitFor(t, func() bool { return w.hub.Connections() == 0 })
}

// TestASignInDuringTheCheckIsNotLocked: a session found ended as someone
// else signs in on the device (the read loop takes their token while the
// writer checks the old one) leaves the new person signed in and untold:
// told, the till would lock them out.
func TestASignInDuringTheCheckIsNotLocked(t *testing.T) {
	h, err := New(Options{Source: &source{}})
	if err != nil {
		t.Fatal(err)
	}
	c := &conn{hub: h}
	c.client = Client{VenueID: 1, DeviceID: 3, Kind: auth.KindTerminal, Session: func(context.Context, string) error {
		c.setStaff("nfs_arjun") // Arjun signs in while Meera's session is asked for
		return ErrNotSignedIn
	}}
	c.setStaff(signedIn)
	ok, err := c.stillSignedIn(context.Background())
	if ok || err != nil {
		t.Fatalf("stillSignedIn = %v, %v; want false and no error", ok, err)
	}
	if got := c.staffToken(); got != "nfs_arjun" {
		t.Errorf("the device's person is %q, want Arjun's, who signed in", got)
	}
}

// TestASessionCheckThatFailsAtTheHelloClosesTheConnection: as before a
// batch, a check that cannot answer at the hello ends the stream.
func TestASessionCheckThatFailsAtTheHelloClosesTheConnection(t *testing.T) {
	w := newWorld(t)
	w.sessions.breaks(errors.New("database gone"))
	c := w.dial(t)
	c.send(ClientMessage{Type: MsgHello, StaffToken: signedIn})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, raw, err := c.ws.Read(ctx); err == nil {
		t.Fatalf("heard %s from a hub that could not ask who is signed in", raw)
	}
	waitFor(t, func() bool { return w.hub.Connections() == 0 })
}

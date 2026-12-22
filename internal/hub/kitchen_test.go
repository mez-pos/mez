package hub

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
)

// A kitchen display hears its tickets, not the takings (Phase 20 Task 69,
// ADR-726, RO-11). Task 68's review found a kitchen token, with no PIN
// asked, replaying the venue from `last_event_id: 1` on the venue topic (an
// expo's): 651 events, 59 payments among them with their tips and who took
// them, and every payment live as it was made.

// pass is a kitchen display; on the venue topic it is an expo.
var pass = Client{VenueID: 1, DeviceID: 5, Name: "Pass", Kind: auth.KindKitchen}

// replayingAtMost bounds a world's kitchen replay to n positions.
func replayingAtMost(n int64) func(*worldOptions) {
	return func(o *worldOptions) { o.hub.KitchenReplay = n }
}

// sample is one event of type t at the kitchen station: decoded from a body
// naming the station, so a payload with a station has it and one without
// is its zero value.
func sample(t *testing.T, typ order.Type) order.Payload {
	t.Helper()
	p, err := order.DecodePayload(typ, json.RawMessage(`{"station":"kitchen"}`))
	if err != nil {
		t.Fatalf("a %s to stream: %v", typ, err)
	}
	return p
}

// everyType appends one event of every type, each one the stream says
// concerns the kitchen station, so its topic reaches a station's display
// and an expo alike and only its type decides. Then a dish with no station
// and one carried with none. It returns the last id.
func everyType(t *testing.T, w *world) int64 {
	t.Helper()
	for _, typ := range order.Types() {
		w.src.appendTo("ord_AAAA1111", 4, sample(t, typ), "kitchen")
	}
	w.src.append("ord_AAAA1111", 4, line(""))
	last := w.src.append("ord_AAAA1111", 4, order.LineCarried{LineAdded: line(""), FromOrder: "ord_BBBB2222", FromLine: 1})
	w.hub.Notify(1)
	return last
}

// kitchenTypes is what a kitchen display is to hear of everyType: every
// type it is given, and those given at a station once (the ones with none
// are not).
func kitchenTypes() []string {
	var out []string
	for _, typ := range order.Types() {
		if r := kitchenRules[typ]; r == given || r == givenAtAStation {
			out = append(out, string(typ))
		}
	}
	return out
}

// heard reads events until the hub says it is caught up at last, and
// returns them. Anything else heard first fails the test.
func (c *client) heard(last int64) []map[string]any {
	c.t.Helper()
	var out []map[string]any
	for {
		msg := c.next()
		switch msg["type"] {
		case string(MsgEvent):
			out = append(out, msg)
		case string(MsgCaughtUp):
			if int64(msg["id"].(float64)) >= last {
				return out
			}
		default:
			c.t.Fatalf("heard %v while catching up to %d", msg, last)
		}
	}
}

// typesOf is the event types of what was heard, in order.
func typesOf(ms []map[string]any) []string {
	out := make([]string, 0, len(ms))
	for _, m := range ms {
		out = append(out, m["event"].(map[string]any)["type"].(string))
	}
	return out
}

// TestEveryEventTypeIsDecidedForTheKitchen: a new event type reaches no
// kitchen display until someone decides it should, and this fails until
// they have.
func TestEveryEventTypeIsDecidedForTheKitchen(t *testing.T) {
	for _, typ := range order.Types() {
		if kitchenRules[typ] == unclassified {
			t.Errorf("%s is not decided for the kitchen: add it to kitchenRules, and to ADR-726's list", typ)
		}
	}
	for typ := range kitchenRules {
		if !slices.Contains(order.Types(), typ) {
			t.Errorf("kitchenRules decides %s, which is no event type", typ)
		}
	}
	// What a kitchen display is given, written out: each changes something
	// one of its screens reads (ADR-726's list). Anything else is withheld.
	want := []order.Type{
		order.TypeTicketSent, order.TypeTicketStarted, order.TypeTicketLineDone, order.TypeTicketBumped,
		order.TypeTicketRecalled, order.TypeTicketServed, order.TypeTicketCarried,
		order.TypeLineAdded, order.TypeLineCarried, order.TypeLineQtyChanged, order.TypeLineVoided, order.TypeCourseFired,
		order.TypeNoteAdded, order.TypeOrderTableChanged, order.TypeTablesJoined, order.TypeTablesParted,
		order.TypeOrderCoversChanged, order.TypeOrderJoinedInto, order.TypeOrderTookIn,
		order.TypeOrderClosed, order.TypeOrderReopened,
	}
	var got []order.Type
	for _, typ := range order.Types() {
		if r := kitchenRules[typ]; r == given || r == givenAtAStation {
			got = append(got, typ)
		}
	}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("a kitchen display is given\n  %v\nwant\n  %v", got, want)
	}
	// What no kitchen display is ever given, whatever else changes.
	for _, typ := range []order.Type{
		order.TypePaymentTendered, order.TypePaymentVoided, order.TypeInvoiceIssued, order.TypeInvoiceReprinted,
		order.TypeRefundIssued, order.TypeCreditNoteIssued, order.TypeDiscountApplied, order.TypeDiscountRemoved,
		order.TypeBillPrinted, order.TypeReceiptPrinted, order.TypeBuyerSet, order.TypeBuyerCleared, order.TypeLineComped,
	} {
		if kitchenRules[typ] != withheld {
			t.Errorf("%s reaches a kitchen display", typ)
		}
	}
}

// TestAKitchenIsGivenItsTicketsNotTheTakings: a station's display and an
// expo, live and replayed however they ask, are given every event a board,
// the pass or a Done drawer reads again on, and no payment, tip, invoice,
// credit note, refund, discount, comp or buyer; nor the order's status.
func TestAKitchenIsGivenItsTicketsNotTheTakings(t *testing.T) {
	displays := []struct {
		name   string
		topics []string
	}{
		{"a station's display", []string{prefixStation + "kitchen"}},
		{"an expo", []string{TopicVenue}},
	}
	for _, d := range displays {
		t.Run(d.name+", live", func(t *testing.T) {
			w := newWorld(t, as(pass))
			c := w.dial(t)
			c.helloAlone(ClientMessage{Topics: d.topics})
			mustHearTheKitchensOnly(t, c.heard(everyType(t, w)))
		})
		t.Run(d.name+", replayed from the first event", func(t *testing.T) {
			// The reviewer's probe: the kitchen's token, last_event_id 1.
			w := newWorld(t, as(pass))
			w.src.append("ord_AAAA1111", 4, order.NoteAdded{Scope: order.ScopeOrder, Text: "first"})
			last := everyType(t, w)
			c := w.dial(t)
			if welcome := c.helloAlone(ClientMessage{LastEventID: 1, Topics: d.topics}); welcome["from_event_id"] != float64(1) {
				t.Fatalf("welcome = %v, want a replay from 1", welcome)
			}
			mustHearTheKitchensOnly(t, c.heard(last))
		})
		for _, ask := range []struct {
			name  string
			hello ClientMessage
		}{
			{"from the start", ClientMessage{FromStart: true}},
			{"from ahead of the stream", ClientMessage{LastEventID: 900}},
		} {
			t.Run(d.name+", asking "+ask.name, func(t *testing.T) {
				w := newWorld(t, as(pass))
				last := everyType(t, w)
				c := w.dial(t)
				ask.hello.Topics = d.topics
				if welcome := c.helloAlone(ask.hello); welcome["from_event_id"] != float64(last) {
					t.Fatalf("welcome = %v, want it started from now, %d", welcome, last)
				}
				// Nothing replayed: the next thing heard is what happens next.
				mustHearTheKitchensOnly(t, c.heard(everyType(t, w)))
			})
		}
	}

	// The same stream to a till with Meera signed in: every event, its
	// order's status on each, so what the kitchen is not given is the
	// kitchen's rule and not the samples'.
	t.Run("a till signed in hears it all", func(t *testing.T) {
		w := newWorld(t)
		c := w.dial(t)
		c.hello(ClientMessage{})
		got := c.heard(everyType(t, w))
		if len(got) != len(order.Types())+2 {
			t.Fatalf("the till heard %d events, want %d: %v", len(got), len(order.Types())+2, typesOf(got))
		}
		for _, m := range got {
			if m["order_status"] != "open" {
				t.Fatalf("the till was not told the order's status: %v", m)
			}
		}
	})
}

// mustHearTheKitchensOnly fails the test unless what was heard is the
// kitchen's types of everyType, in order, with no order status on any.
func mustHearTheKitchensOnly(t *testing.T, got []map[string]any) {
	t.Helper()
	if !slices.Equal(typesOf(got), kitchenTypes()) {
		t.Errorf("a kitchen display heard\n  %v\nwant\n  %v", typesOf(got), kitchenTypes())
	}
	for _, m := range got {
		if m["order_status"] != "" {
			t.Errorf("a kitchen display was told the order is %v: %v", m["order_status"], m)
		}
	}
}

// TestAKitchenIsReplayedAReconnectsGap: a display back from a blip is
// given what it missed, nothing lost; one further back than the bound, or
// asking from the first event, is started from now and reads its board
// again. A till is replayed as before (ADR-725).
func TestAKitchenIsReplayedAReconnectsGap(t *testing.T) {
	const bound, latest = 5, 20
	tests := []struct {
		name     string
		device   Client
		asks     int64
		wantFrom int64
	}{
		{"a kitchen display just within the bound is given its gap", pass, latest - bound, latest - bound},
		{"a kitchen display one behind it starts from now", pass, latest - bound - 1, latest},
		{"a kitchen display asking from the first event starts from now", pass, 1, latest},
		{"a kitchen display one short of the latest is given the last", pass, latest - 1, latest - 1},
		{"a kitchen display at the latest has nothing to replay", pass, latest, latest},
		{"a till signed in is replayed from the first event", till, 1, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t, as(tt.device), replayingAtMost(bound))
			for range latest {
				w.src.append("ord_AAAA1111", 4, order.NoteAdded{Scope: order.ScopeOrder, Text: "earlier"})
			}
			c := w.dial(t)
			welcome := c.hello(ClientMessage{LastEventID: tt.asks})
			if welcome["from_event_id"] != float64(tt.wantFrom) || welcome["latest_event_id"] != float64(latest) {
				t.Fatalf("welcome = %v, want from %d to %d", welcome, tt.wantFrom, latest)
			}
			var want []int64
			for id := tt.wantFrom + 1; id <= latest; id++ {
				want = append(want, id)
			}
			// Then the live stream, once.
			now := w.note("now")
			want = append(want, now)
			if got := c.eventsTo(now); !slices.Equal(got, want) {
				t.Errorf("heard %v, want %v", got, want)
			}
		})
	}
}

// TestAKitchenIsGivenTheDishNotItsPrice: a dish reaches a kitchen display as
// its ticket shows it, with no price, tax or packing on it or its choices; a
// dish carried from another party without its comp; a bill reopened without
// its reason. A till hears them whole, and the stream's own event is left
// as it was for every connection after.
func TestAKitchenIsGivenTheDishNotItsPrice(t *testing.T) {
	inr := func(minor int64) money.Amount { return money.Amount{Minor: minor, Currency: "INR"} }
	dish := order.LineAdded{
		ItemID: 9, Name: "Masala dosa", Qty: 2, UnitPrice: inr(14000), Course: 2, Station: "kitchen",
		Modifiers: []order.Modifier{{ModifierID: 4, Name: "No onion", Price: inr(0), Kind: order.ModifierRemoval}, {ModifierID: 5, Name: "Extra chutney", Price: inr(2000)}},
		TaxRate:   500, HSN: "996331", PriceIncludesTax: true, Packing: inr(1500),
	}
	carried := order.LineCarried{
		LineAdded: dish, FromOrder: "ord_BBBB2222", FromLine: 3,
		Comp: &order.CarriedComp{ReasonCode: "long_wait", AuthorisedBy: 2}, CourseFired: true, DoneUnits: []int64{2},
	}
	reopened := order.OrderReopened{Reason: "card taken twice, Rs 420 back", AuthorisedBy: 2}

	run := func(t *testing.T, device Client) []map[string]any {
		w := newWorld(t, as(device))
		c := w.dial(t)
		c.hello(ClientMessage{})
		w.src.append("ord_AAAA1111", 4, dish)
		w.src.append("ord_AAAA1111", 4, carried)
		last := w.src.append("ord_AAAA1111", 4, reopened)
		w.hub.Notify(1)
		got := c.heard(last)
		if len(got) != 3 {
			t.Fatalf("heard %v", typesOf(got))
		}
		// The stream's event is as it was written.
		w.src.mu.Lock()
		e := w.src.events[1].Event.Payload.(order.LineCarried)
		w.src.mu.Unlock()
		if e.Comp == nil || e.UnitPrice.Minor != 14000 || e.Modifiers[1].Price.Minor != 2000 {
			t.Errorf("the stream's own event was changed: %+v", e)
		}
		return got
	}
	payload := func(m map[string]any) map[string]any {
		return m["event"].(map[string]any)["payload"].(map[string]any)
	}

	t.Run("a kitchen display", func(t *testing.T) {
		got := run(t, pass)
		for _, i := range []int{0, 1} {
			p := payload(got[i])
			if p["name"] != "Masala dosa" || p["qty"] != float64(2) || p["course"] != float64(2) || p["station"] != "kitchen" {
				t.Errorf("the dish the kitchen makes is not all there: %v", p)
			}
			mods := p["modifiers"].([]any)
			if len(mods) != 2 || mods[0].(map[string]any)["name"] != "No onion" || mods[0].(map[string]any)["kind"] != string(order.ModifierRemoval) {
				t.Errorf("its choices: %v", mods)
			}
			if p["unit_price"].(map[string]any)["minor"] != float64(0) || mods[1].(map[string]any)["price"].(map[string]any)["minor"] != float64(0) ||
				p["tax_rate"] != float64(0) || p["hsn"] != nil || p["price_includes_tax"] != nil || p["packing"] != nil {
				t.Errorf("a kitchen display was given a dish's money: %v", p)
			}
		}
		if c := payload(got[1]); c["comp"] != nil || c["from_order"] != "ord_BBBB2222" || c["course_fired"] != true || !reflect.DeepEqual(c["done_units"], []any{float64(2)}) {
			t.Errorf("the carried dish: %v", c)
		}
		if r := payload(got[2]); r["reason"] != "" {
			t.Errorf("a kitchen display was told why the bill was reopened: %v", r)
		}
	})
	t.Run("a till signed in", func(t *testing.T) {
		got := run(t, till)
		if p := payload(got[1]); p["unit_price"].(map[string]any)["minor"] != float64(14000) || p["comp"] == nil {
			t.Errorf("the till was not given the dish whole: %v", p)
		}
		if r := payload(got[2]); r["reason"] != reopened.Reason {
			t.Errorf("the till was not told why: %v", r)
		}
	})
}

// TestAKitchenTakenPastWhatItIsNotGivenReconnectsFromThere: a display whose
// last events were withheld is told by caught_up how far it was taken, and
// reconnecting from there is replayed nothing and not started again.
func TestAKitchenTakenPastWhatItIsNotGivenReconnectsFromThere(t *testing.T) {
	w := newWorld(t, as(pass))
	c := w.dial(t)
	c.helloAlone(ClientMessage{})
	w.src.append("ord_AAAA1111", 4, line("kitchen"))
	w.src.append("ord_AAAA1111", 4, order.PaymentTendered{Method: order.PaymentCash})
	last := w.src.append("ord_AAAA1111", 4, order.InvoiceIssued{InvoiceNo: "INV/26-27/000101"})
	w.hub.Notify(1)
	if got := typesOf(c.heard(last)); !slices.Equal(got, []string{string(order.TypeLineAdded)}) {
		t.Fatalf("heard %v", got)
	}
	_ = c.ws.CloseNow()

	back := w.dial(t)
	if welcome := back.helloAlone(ClientMessage{LastEventID: last}); welcome["from_event_id"] != float64(last) {
		t.Fatalf("welcome = %v, want it where it was taken, %d", welcome, last)
	}
	now := w.note("next")
	if got := back.eventsTo(now); !slices.Equal(got, []int64{now}) {
		t.Errorf("after reconnecting heard %v, want only %d", got, now)
	}
}

// TestTheKitchensReplayDefaultsToAnHourOfABusyCafe: a hub left at its
// defaults keeps a kitchen display's gap to the bound ADR-726 measured.
func TestTheKitchensReplayDefaultsToAnHourOfABusyCafe(t *testing.T) {
	h, err := New(Options{Source: &source{}})
	if err != nil {
		t.Fatal(err)
	}
	if h.kitchenReplay != defaultKitchenReplay || defaultKitchenReplay != 500 {
		t.Errorf("the kitchen's replay is %d positions", h.kitchenReplay)
	}
}

package hub

import (
	"slices"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/domain/order"
)

// A kitchen display hears its tickets, not the takings (Phase 20 Task 69,
// ADR-726, RO-11). It has no person to sign in, so it hears with nobody
// signed in (ADR-725), and its token sits in the display's browser storage
// with no PIN in front of it. On the stream it is given no more than it may
// read over HTTP: the events that change something one of its screens reads
// (a station's board and Coming, its Done today, the expo's pass and Done
// today), and none about what the order costs or who pays for it. Every
// kitchen screen uses an event only as "read again" (the expo's Done drawer
// by its type), so an event it is not given loses it nothing.

// defaultKitchenReplay is how many positions behind the stream a kitchen
// display may ask to be replayed from. A display back from a wifi blip is
// given its gap; one further back is started from now and reads its board
// again over HTTP, as it does when it opens. The soak's month of a busy
// cafe wrote 495 events in its busiest hour (ADR-726). Positions are the
// events' own ids, shared by every venue on the server, so another venue's
// events count against the bound too: it only ever starts a display sooner.
const defaultKitchenReplay = 500

// kitchenRule is what a kitchen display is given of one event type.
type kitchenRule int

const (
	// unclassified is a type nobody has decided on, a new one: withheld,
	// so a new kind of event never reaches a kitchen display by default,
	// and a test fails until it is decided.
	unclassified kitchenRule = iota
	// withheld: never, live or replayed.
	withheld
	// given: as the display's topics allow, as before. An expo hears every
	// one; a station's display, one that names its station or that the
	// stream says reaches it (ADR-589), and reads the rest at its next
	// read of the board.
	given
	// givenAtAStation: only when the event names a station. A dish with no
	// station goes on no ticket and into no station's Coming.
	givenAtAStation
)

// kitchenRules is every event type, decided (ADR-726 lists them against the
// screens). An order's money changes no kitchen answer. A counter sale paid
// sends its dishes still unsent and closes in the same command, as their
// ticket.sent and an order.closed; a table's bill paid stays open until it
// is closed, by its own order.closed. Either reaches Coming without the
// payment.
var kitchenRules = map[order.Type]kitchenRule{
	// A ticket at its station, on the pass, served from it, carried to
	// another party's bill: the board, the pass and both Done drawers.
	order.TypeTicketSent:     given,
	order.TypeTicketStarted:  given,
	order.TypeTicketLineDone: given,
	order.TypeTicketBumped:   given,
	order.TypeTicketRecalled: given,
	order.TypeTicketServed:   given,
	order.TypeTicketCarried:  given,
	// Printed again on asking: paper only, nothing on a board moves.
	order.TypeTicketReprinted: withheld,

	// What to make. A dish added, or carried from another party, is in its
	// station's Coming until its course goes; a quantity is changed only
	// before the kitchen has the dish (ADR-073), and Coming shows it; a void
	// strikes a dish on a ticket and takes one out of Coming; a course fired
	// sends its tickets. Choices are changed only before the kitchen has the
	// dish too, and Coming shows a dish's name and quantity, not its choices:
	// the ticket that takes it there brings them. A comp changes nothing to
	// make (order.kitchenChange): the dish is made and served as before.
	// A dish goes without its money, and a carried one without its comp
	// (forKitchen).
	order.TypeLineAdded:      givenAtAStation,
	order.TypeLineCarried:    givenAtAStation,
	order.TypeLineQtyChanged: given,
	order.TypeLineVoided:     given,
	order.TypeCourseFired:    given,
	order.TypeLineModified:   withheld,
	order.TypeLineComped:     withheld,

	// Where it goes and for whom: a note on the ticket, the party's table,
	// its size, a join or a part of tables, the party joining another's bill.
	order.TypeNoteAdded:          given,
	order.TypeOrderTableChanged:  given,
	order.TypeTablesJoined:       given,
	order.TypeTablesParted:       given,
	order.TypeOrderCoversChanged: given,
	order.TypeOrderJoinedInto:    given,
	order.TypeOrderTookIn:        given,

	// Whether the order is open: Coming is read from the orders not closed.
	// A bill parked is still open, its tickets and its Coming as they were.
	// An order opened has no dish yet, and its event carries the venue's
	// tax snapshot.
	order.TypeOrderClosed:   given,
	order.TypeOrderReopened: given,
	order.TypeOrderHeld:     withheld,
	order.TypeOrderResumed:  withheld,
	order.TypeOrderOpened:   withheld,

	// The takings and who they are billed to: never.
	order.TypeDiscountApplied:  withheld,
	order.TypeDiscountRemoved:  withheld,
	order.TypePaymentTendered:  withheld,
	order.TypePaymentVoided:    withheld,
	order.TypeInvoiceIssued:    withheld,
	order.TypeInvoiceReprinted: withheld,
	order.TypeRefundIssued:     withheld,
	order.TypeCreditNoteIssued: withheld,
	order.TypeBillPrinted:      withheld,
	order.TypeReceiptPrinted:   withheld,
	order.TypeBuyerSet:         withheld,
	order.TypeBuyerCleared:     withheld,
}

// kitchenHears reports whether a kitchen display is given an event, live or
// replayed. Its topics then decide as they do for any device.
func kitchenHears(e order.Event) bool {
	switch kitchenRules[e.Type] {
	case given:
		return true
	case givenAtAStation:
		return stationOf(e) != ""
	default:
		return false
	}
}

// forKitchen is an event as a kitchen display is given it: whole, but for
// what its tickets over HTTP never show. A dish keeps what makes it (its
// name, quantity, choices by name and kind, course and station) and loses
// its price, its choices' prices, its tax and its packing: one line's money
// is no ticket's business, and every line's together is the day's sales. A
// dish carried from another party loses the comp it came with too, and a
// bill reopened the reason, which is the bill's. The event read from the
// stream is not touched: e is a copy, and so is every slice put in it.
func forKitchen(e order.Event) order.Event {
	switch p := e.Payload.(type) {
	case order.LineAdded:
		e.Payload = dishOnly(p)
	case order.LineCarried:
		e.Payload = order.LineCarried{
			LineAdded: dishOnly(p.LineAdded), FromOrder: p.FromOrder, FromLine: p.FromLine,
			DoneAt: p.DoneAt, DoneUnits: slices.Clone(p.DoneUnits), CourseFired: p.CourseFired,
		}
	case order.OrderReopened:
		e.Payload = order.OrderReopened{AuthorisedBy: p.AuthorisedBy}
	}
	return e
}

// dishOnly is a dish as a ticket shows it. It names what it keeps, so a
// field added to a dish later stays off the kitchen's stream until someone
// decides otherwise.
func dishOnly(l order.LineAdded) order.LineAdded {
	var mods []order.Modifier
	if l.Modifiers != nil {
		mods = make([]order.Modifier, len(l.Modifiers))
		for i, m := range l.Modifiers {
			mods[i] = order.Modifier{ModifierID: m.ModifierID, Name: m.Name, Kind: m.Kind}
		}
	}
	return order.LineAdded{
		ItemID: l.ItemID, Name: l.Name, Qty: l.Qty, Modifiers: mods, Course: l.Course, Station: l.Station,
	}
}

// isKitchen reports whether a device is a kitchen display or an expo, which
// are one kind.
func isKitchen(kind auth.DeviceKind) bool {
	return kind == auth.KindKitchen
}

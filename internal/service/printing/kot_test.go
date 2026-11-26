package printing

import (
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/order"
)

// TestPartOf: a ticket's place among the tickets its send printed, counted
// over the append's ticket.sent events and nothing else (Task 16a1).
func TestPartOf(t *testing.T) {
	at := time.Date(2026, 11, 4, 8, 0, 0, 0, time.UTC)
	appended := []order.Event{
		order.NewEvent(7, at, 1, 1, order.CourseFired{Course: 1}),
		order.NewEvent(8, at, 1, 1, order.TicketSent{Station: "kitchen", LineIDs: []int64{2}}),
		order.NewEvent(9, at, 1, 1, order.TicketSent{Station: "bar", LineIDs: []int64{3}}),
	}
	for _, tt := range []struct {
		seq         int64
		part, parts int
	}{{8, 1, 2}, {9, 2, 2}} {
		if part, parts := partOf(appended, tt.seq); part != tt.part || parts != tt.parts {
			t.Errorf("partOf(%d) = %d of %d, want %d of %d", tt.seq, part, parts, tt.part, tt.parts)
		}
	}
	if part, parts := partOf(appended[1:2], 8); part != 1 || parts != 1 {
		t.Errorf("a send to one station = %d of %d, want 1 of 1", part, parts)
	}
}

// TestTicketWhere: the print queue names a ticket by its table, or a
// counter order by its daily number, never its ord_ id (ADR-431).
func TestTicketWhere(t *testing.T) {
	in := Input{PublicID: "ord_3B2EKCEZ", State: order.State{Number: 60}}
	if got := ticketWhere(in, "T1"); got != "T1" {
		t.Errorf("at a table = %q", got)
	}
	if got := ticketWhere(in, ""); got != "counter #0060" {
		t.Errorf("at the counter = %q", got)
	}
	in.State.Number = 0
	if got := ticketWhere(in, ""); got != "counter" {
		t.Errorf("from before numbers = %q", got)
	}
}

// TestDigits: only a bare number is called "Table 4" on the ticket.
func TestDigits(t *testing.T) {
	for s, want := range map[string]bool{"4": true, "12": true, "T4": false, "Patio 2": false, "": false, "4a": false} {
		if got := digits(s); got != want {
			t.Errorf("digits(%q) = %v, want %v", s, got, want)
		}
	}
}

// TestVoidWords: why a line was voided, as the board's chip says it
// (ADR-446): the till's reasons in a cook's words, others as their words.
func TestVoidWords(t *testing.T) {
	for code, want := range map[string]string{
		"wrong_item": "wrong item", "entered_twice": "entered twice", order.ReasonEnteredInError: "entered in error",
		"guest_changed_mind": "changed their mind", "kitchen_error": "kitchen error", "walked_out": "walked out",
		"cold__and_late_": "cold and late", "Burnt": "Burnt", "": "",
	} {
		if got := voidWords(code); got != want {
			t.Errorf("voidWords(%q) = %q, want %q", code, got, want)
		}
	}
}

// TestServiceWords: how an order is served, as the ticket says it, and
// nothing for a kind it does not know.
func TestServiceWords(t *testing.T) {
	for s, want := range map[order.ServiceType]string{
		order.ServiceDineIn: "Dine in", order.ServiceTakeaway: "Takeaway", order.ServiceDelivery: "Delivery", "": "", "drive_through": "",
	} {
		if got := serviceWords(s); got != want {
			t.Errorf("serviceWords(%q) = %q, want %q", s, got, want)
		}
	}
}

// TestCourseMark: a kitchen ticket's mark is the board's chip (KDS-12,
// ADR-392; EK-5, ADR-588): a later course by the menu's name for it,
// "Course n" for one the menu no longer names, "Add-on" for a later send of
// the same course, and nothing for the order's first ticket at the station.
func TestCourseMark(t *testing.T) {
	names := map[int64]string{1: "Main", 2: "Dessert"}
	for _, tt := range []struct {
		name   string
		course int64
		round  int
		want   string
	}{
		{"the first ticket, the first course", 1, 1, ""},
		{"the first ticket, no course", 0, 1, ""},
		{"a later course, by its name", 2, 2, "Dessert"},
		{"a later course sent first", 2, 1, "Dessert"},
		{"a course the menu no longer names", 3, 3, "Course 3"},
		{"a later send of the first course", 1, 2, "Add-on"},
		{"a later send with no course", 0, 3, "Add-on"},
	} {
		if got := courseMark(tt.course, tt.round, names); got != tt.want {
			t.Errorf("%s: courseMark(%d, %d) = %q, want %q", tt.name, tt.course, tt.round, got, tt.want)
		}
	}
	if got := courseMark(2, 2, nil); got != "Course 2" {
		t.Errorf("no names at all: %q", got)
	}
}

// TestRefundWordsAreTheTills (ET-23, ADR-669): a credit note prints the
// reason as the till offered it, not its code made into words.
func TestRefundWordsAreTheTills(t *testing.T) {
	for code, want := range map[string]string{
		"wrong_item":         "Dish was wrong",
		"cold_or_late":       "Cold or late",
		"guest_changed_mind": "Guest changed their mind",
		"overcharged":        "Overcharged",
		"goodwill":           "Goodwill",
		"burnt_toast":        "Burnt toast",
		"":                   "",
	} {
		if got := refundWords(code); got != want {
			t.Errorf("refundWords(%q) = %q, want %q", code, got, want)
		}
	}
}

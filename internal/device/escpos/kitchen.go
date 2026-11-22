package escpos

import (
	"fmt"
	"strings"
	"time"
)

// KitchenTicket is what a station is asked to make: no prices, big enough
// to read from the pass at arm's length (Phase 19 Task 16a1).
type KitchenTicket struct {
	Station  string    // "Kitchen", "Bar"
	OrderRef string    // the order's daily number, "#0142" (ADR-431); empty for one from before numbers
	Table    string    // the table's name, "T6"; empty for an order at no table
	Service  string    // how it is served, in words: "Dine in", "Takeaway"; empty if not known
	Covers   int64     // 0 when not counted
	Course   string    // the board's chip for a later send (EK-5, ADR-588): "Dessert", "Add-on"; empty for the first
	At       time.Time // when it was sent, in the venue's zone
	By       string    // who sent it: a name, "Guest" for a guest's phone; empty if not known
	Lines    []KitchenLine
	// Part and Parts place the ticket among the stations one send went to:
	// "1 of 2" prints when Parts is more than one, so the pass waits for the
	// rest of the order.
	Part, Parts int
	Reprint     bool   // a copy of a ticket already sent: marked, so it is not made twice
	Note        string // the order's note, if any
	// Delta marks a ticket printed for a change to one already sent
	// (Phase 19 Task 16a2): VOIDED for its lines not to make after all,
	// CHANGED for a note to read before making, MOVED for the party gone
	// to another table (EC-17, ADR-589). SentAt is when the ticket it
	// changes was sent, zero when it changes more than one.
	Delta  Delta
	SentAt time.Time
	// MovedFrom is where a MOVED ticket was going, as Table names it:
	// "T4", empty for a ticket seated from the counter. Table is where it
	// goes now.
	MovedFrom string
}

// KitchenLine is one thing to make.
type KitchenLine struct {
	Qty       int64
	Name      string
	Modifiers []KitchenModifier
	Note      string
	Why       string // why a voided line was voided, in a cook's words
}

// Delta is what a ticket printed after a send says of the one sent.
type Delta string

const (
	NoDelta Delta = ""
	Voided  Delta = "VOIDED"
	Changed Delta = "CHANGED"
	Moved   Delta = "MOVED"
)

// banner is the word a ticket that is not simply one to make is headed
// with, and what it asks: VOIDED, CHANGED or MOVED for a change (Task 16a2,
// ADR-589), or REPRINT for a copy of one sent (Task 16a3, ADR-467). None
// for a ticket as sent.
func (k KitchenTicket) banner() (word, ask string) {
	switch {
	case k.Delta == Moved:
		return string(k.Delta), k.moved()
	case k.Delta != NoDelta:
		return string(k.Delta), k.Delta.instruction()
	case k.Reprint:
		return "REPRINT", "ALREADY SENT, MAKE IT ONCE"
	}
	return "", ""
}

// instruction is what a delta asks of the station, under its word.
func (d Delta) instruction() string {
	switch d {
	case Voided:
		return "DO NOT MAKE"
	case Changed:
		return "READ BEFORE MAKING"
	}
	return ""
}

// moved is what a MOVED ticket asks: take it where the party is now, said
// as where it was and where it goes, "FROM T4 TO T7"; from the counter for
// a ticket seated from it (ADR-589).
func (k KitchenTicket) moved() string {
	from := strings.TrimSpace(k.MovedFrom)
	if from == "" {
		from = "the counter"
	}
	return strings.ToUpper(Printable("from " + from + " to " + k.where()))
}

// KitchenModifier is one of a line's choices, and whether the kitchen must
// not miss it (ADR-445).
type KitchenModifier struct {
	Name  string
	Alert Alert
}

// Alert is how a choice stands out on the paper, which has no red: a plain
// choice not at all, a removal in bold capitals, an allergy in bold capitals
// at double height, the loudest line after the dish.
type Alert int

const (
	NoAlert Alert = iota
	Removal
	Allergy
)

// Layout lays the ticket out for p and ends it with a full cut: a kitchen
// ticket goes on a rail, not into a guest's hand.
//
//	#0142            13:05     the number and the time, double size
//	T6                         where it goes, double width and height
//	DINE IN  4 guests  Asha
//	DESSERT                    a later course by its name, or ADD-ON
//	------------------------------------------------
//	2  MASALA DOSA             quantity first, the dish double height
//	   + Extra chutney
//	   - NO ONION              a removal bold
//	------------------------------------------------
//	Kitchen  1 of 2               2 items / 3 pcs
func (k KitchenTicket) Layout(p Paper) ([]byte, error) {
	data, _, err := k.LayoutMarked(p)
	return data, err
}

// LayoutMarked is Layout, and where in its bytes the head ends: the print
// queue lays a ticket printed well after it was sent there, under its head
// (EK-7, ADR-591, LateMark). There the printer is as a ticket's lines leave
// it: left aligned, single size, not bold.
func (k KitchenTicket) LayoutMarked(p Paper) ([]byte, int, error) {
	w := p.Columns
	b := New()
	if word, ask := k.banner(); word != "" {
		// A copy of a ticket already on the rail, or a change to one: its
		// word at double size, what it asks, and which ticket it is of.
		b.Align(Center).Bold(true).Size(2, 2).Line(word).Size(1, 1)
		for _, s := range wrap(ask, w) {
			b.Line(s)
		}
		b.Bold(false)
		if !k.SentAt.IsZero() {
			b.Line("of the ticket sent " + k.SentAt.Format("15:04"))
		}
	}
	b.Align(Left)
	k.head(b, w)
	headEnd := b.buf.Len()

	// Each line double height, quantity first: the quantity is what gets
	// misread across a busy pass, and the dish in capitals is read at a
	// glance. Double width would halve the room for a long dish name. A
	// name that wraps hangs under itself, clear of the quantities. A MOVED
	// slip has nothing under its head but its foot, so no rule of its own.
	if len(k.Lines) > 0 || k.Note != "" {
		b.Line(rule('-', w))
	}
	qw := qtyWidth(k.Lines)
	hang := strings.Repeat(" ", qw+2)
	for _, l := range k.Lines {
		b.Bold(true).Size(1, 2)
		for i, s := range wrap(strings.ToUpper(Printable(l.Name)), w-len(hang)) {
			if i == 0 {
				b.Line(fmt.Sprintf("%*d  %s", qw, l.Qty, s))
				continue
			}
			b.Line(hang + s)
		}
		b.Size(1, 1).Bold(false)
		for _, m := range l.Modifiers {
			switch m.Alert {
			case Removal:
				b.Bold(true)
				hanging(b, hang, "- "+strings.ToUpper(Printable(m.Name)), w)
				b.Bold(false)
			case Allergy:
				b.Bold(true).Size(1, 2)
				hanging(b, hang, "!! "+strings.ToUpper(Printable(m.Name)), w)
				b.Size(1, 1).Bold(false)
			default:
				hanging(b, hang, "+ "+m.Name, w)
			}
		}
		if l.Note != "" {
			b.Bold(true)
			hanging(b, hang, "NOTE: "+l.Note, w)
			b.Bold(false)
		}
		if l.Why != "" {
			hanging(b, hang, "Why: "+l.Why, w)
		}
	}
	if k.Note != "" {
		if len(k.Lines) > 0 {
			b.Line(rule('-', w))
		}
		b.Bold(true)
		for _, l := range wrap("ORDER NOTE: "+k.Note, w) {
			b.Line(l)
		}
		b.Bold(false)
	}

	// The foot: which station's ticket this is, whether the order went to
	// others too, and how much is on it, to check the ticket is whole. A
	// change (a delta) has nothing to count: it is the station alone.
	b.Line(rule('-', w)).Bold(true)
	foot := []string{Printable(k.Station)}
	if k.Parts > 1 && k.Delta == NoDelta {
		foot = append(foot, fmt.Sprintf("%d of %d", k.Part, k.Parts))
	}
	if foot = phrases(foot, w); len(foot) == 0 {
		foot = []string{""}
	}
	count, last := countText(k.Lines), foot[len(foot)-1]
	switch {
	case k.Delta != NoDelta:
	case len(last)+2+len(count) <= w:
		foot[len(foot)-1] = last + strings.Repeat(" ", w-len(last)-len(count)) + count
	default:
		foot = append(foot, pad(count, w))
	}
	for _, s := range foot {
		b.Line(s)
	}
	b.Bold(false).Feed(2)
	data, err := b.Cut(false).Bytes()
	if err != nil {
		return nil, 0, err
	}
	return data, headEnd, nil
}

// head is the ticket's top: the number and the time at double size, where
// it goes at double width and height, then how it is served, for how many
// and by whom, and the course. Double size halves the columns.
func (k KitchenTicket) head(b *Builder, w int) {
	b.Bold(true).Size(2, 2)
	clock := ""
	if !k.At.IsZero() {
		clock = k.At.Format("15:04")
	}
	if k.OrderRef != "" || clock != "" {
		for _, s := range columns(k.OrderRef, clock, w/2) {
			b.Line(s)
		}
	}
	for _, s := range wrap(strings.ToUpper(Printable(k.where())), w/2) {
		b.Line(s)
	}
	b.Size(1, 1).Bold(false)

	var meta []string
	if k.Table != "" && k.Service != "" {
		// At no table, where it goes already says how it is served.
		meta = append(meta, strings.ToUpper(k.Service))
	}
	switch {
	case k.Covers == 1:
		meta = append(meta, "1 guest")
	case k.Covers > 1:
		meta = append(meta, fmt.Sprintf("%d guests", k.Covers))
	}
	if k.By != "" {
		meta = append(meta, k.By)
	}
	for _, s := range phrases(meta, w) {
		b.Line(s)
	}
	if k.Course != "" {
		b.Bold(true)
		for _, s := range wrap(strings.ToUpper(k.Course), w) {
			b.Line(s)
		}
		b.Bold(false)
	}
}

// where is where the ticket goes, as the pass calls it: the table by its
// name, or, at no table, how it is served (TAKEAWAY), or the counter.
func (k KitchenTicket) where() string {
	switch {
	case k.Table != "":
		return k.Table
	case k.Service != "" && !strings.EqualFold(k.Service, "Dine in"):
		return k.Service
	}
	return "Counter"
}

// qtyWidth is the room the widest quantity takes, so the dishes line up.
func qtyWidth(lines []KitchenLine) int {
	w := 1
	for _, l := range lines {
		if n := len(fmt.Sprint(l.Qty)); n > w {
			w = n
		}
	}
	return w
}

// countText is how much is on the ticket: "2 items / 3 pcs".
func countText(lines []KitchenLine) string {
	var pcs int64
	for _, l := range lines {
		pcs += l.Qty
	}
	items := fmt.Sprintf("%d items", len(lines))
	if len(lines) == 1 {
		items = "1 item"
	}
	if pcs == 1 {
		return items + " / 1 pc"
	}
	return fmt.Sprintf("%s / %d pcs", items, pcs)
}

// phrases lays short phrases along lines of w, two spaces between them, as
// many to a line as fit: a phrase is never split while it fits a line, and
// one longer than a line is wrapped on lines of its own. None is no lines.
func phrases(parts []string, w int) []string {
	var lines []string
	cur := ""
	for _, p := range parts {
		p = strings.Join(strings.Fields(Printable(p)), " ")
		switch {
		case p == "":
			continue
		case len(p) > w:
			if cur != "" {
				lines, cur = append(lines, cur), ""
			}
			lines = append(lines, wrap(p, w)...)
		case cur == "":
			cur = p
		case len(cur)+2+len(p) <= w:
			cur += "  " + p
		default:
			lines, cur = append(lines, cur), p
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

// hanging is text under a dish, in line with its name, wrapped there.
func hanging(b *Builder, indent, text string, w int) {
	for _, l := range wrap(text, w-len(indent)) {
		b.Line(indent + l)
	}
}

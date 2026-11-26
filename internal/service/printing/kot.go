package printing

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/device/escpos"
	"github.com/mez-pos/mez/internal/device/printq"
	kitchenstate "github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/printjob"
)

// What the kitchen ticket says beyond the lines (Phase 19 Task 16a1): the
// table by its name, how the order is served, who sent it, and where the
// ticket stands among those one send printed.

// tableText is where the order sits, as the kitchen board says it: the
// table by its name, with any joined to it, "T4 + T7" (ADR-088). Where the
// names are bare numbers it is "Table 4", so a lone 4 at the top of the
// ticket is not read as a count. Empty at no table.
func tableText(ctx context.Context, tx *gen.Queries, venueID int64, ids []int64) (string, error) {
	if len(ids) == 0 {
		return "", nil
	}
	names := make([]string, len(ids))
	numbers := true
	for i, id := range ids {
		name, err := tableName(ctx, tx, venueID, id)
		if err != nil {
			return "", err
		}
		names[i] = name
		numbers = numbers && digits(name)
	}
	text := strings.Join(names, " + ")
	if numbers {
		text = "Table " + text
	}
	return text, nil
}

// tableName is a table as the floor names it, "T6". A table the floor
// does not have, which retiring one never makes, goes by its number
// rather than unnamed.
func tableName(ctx context.Context, tx *gen.Queries, venueID, id int64) (string, error) {
	t, err := tx.TableByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && t.VenueID != venueID) {
		return fmt.Sprint(id), nil
	}
	if err != nil {
		return "", fmt.Errorf("printing: the name of table %d: %w", id, err)
	}
	if name := strings.TrimSpace(t.Name); name != "" {
		return name, nil
	}
	return fmt.Sprint(id), nil
}

// digits is whether s is a number and nothing else.
func digits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// sentBy is who sent a ticket, as the board names them (ADR-446): the
// person by name, leavers too, and a guest's phone, which is no staff
// member, as Guest. Someone the venue does not know is nobody named.
func sentBy(ctx context.Context, tx *gen.Queries, venueID, actorID int64) (string, error) {
	if actorID == 0 {
		return "Guest", nil
	}
	staff, err := tx.StaffNamesForVenue(ctx, venueID)
	if err != nil {
		return "", fmt.Errorf("printing: who sent the ticket: %w", err)
	}
	for _, s := range staff {
		if s.ID == actorID {
			return s.Name, nil
		}
	}
	return "", nil
}

// serviceWords is how an order is served, as the ticket says it.
func serviceWords(s order.ServiceType) string {
	switch s {
	case order.ServiceDineIn:
		return "Dine in"
	case order.ServiceTakeaway:
		return "Takeaway"
	case order.ServiceDelivery:
		return "Delivery"
	}
	return ""
}

// deltas is what a change to tickets already sent prints (Phase 19 Task
// 16a2): a ticket headed VOIDED where a sent line is voided, CHANGED where
// a note reaches a sent ticket, MOVED where the party has gone to another
// table before it was served (EC-17, ADR-589), one at each station it
// touches that has a printer, by the board's rule for CHANGED
// (State.TicketsChangedBy, ADR-446), so the paper and the screen agree. A
// station working from its display is told there. One delta for a station
// however many of the order's tickets it holds.
func deltas(ctx context.Context, tx *gen.Queries, in Input, e order.Event) ([]printq.Job, error) {
	touched := in.State.TicketsChangedBy(e)
	var stations []string
	sentAt := map[string][]time.Time{}
	for _, t := range touched {
		if _, ok := sentAt[t.Station]; !ok {
			stations = append(stations, t.Station)
		}
		sentAt[t.Station] = append(sentAt[t.Station], t.At)
	}
	var (
		out  []printq.Job
		head *escpos.KitchenTicket // read once, and only when a station prints
	)
	for _, station := range stations {
		route, err := printq.RouteFor(ctx, tx, in.VenueID, printjob.Kitchen, station)
		if err != nil {
			return nil, err
		}
		if route.PrinterID == 0 {
			continue
		}
		if head == nil {
			k, err := deltaHead(ctx, tx, in, e)
			if err != nil {
				return nil, err
			}
			head = &k
		}
		k := *head
		k.Station = title(station)
		if at := sentAt[station]; len(at) == 1 {
			k.SentAt = at[0].In(in.Location)
		}
		label := fmt.Sprintf("%s ticket %s, %s", title(station), k.Delta, ticketWhere(in, k.Table))
		out = append(out, kitchenJob(in, e, route, label, station, k))
	}
	return out, nil
}

// carried is the MOVED tickets for what a bill took in from another party's
// order (ADR-644, 11; ADR-651): one at each station with a printer that
// holds a ticket of that order still to go, in the kitchen or on the pass,
// saying where its dishes were going and, in its head, where they go now
// and under which number. Nothing is asked to be made: the dishes are
// cooking, and no kitchen ticket prints again. A ticket served is carried
// quietly, as a move after it is; and nothing prints where the dishes go
// where they were going: two parties at tables the bill sat at already
// becoming one, which brings the bill no table (stayedPut).
//
// It is one slip to a station however many of that order's tickets it
// holds, as a move's is, and names the time of the ticket where there is
// one. It reads the tables of the order that went in the transaction that
// ended it: that order keeps its rows, closed.
func carried(ctx context.Context, tx *gen.Queries, in Input, from string) ([]printq.Job, error) {
	var stations []string
	first := map[string]order.Event{}
	sentAt := map[string][]time.Time{}
	for _, e := range in.Appended {
		pl, ok := e.Payload.(order.TicketCarried)
		if !ok || pl.FromOrder != from || pl.Status == kitchenstate.TicketCollected {
			continue
		}
		if _, seen := first[pl.Station]; !seen {
			stations = append(stations, pl.Station)
			first[pl.Station] = e
		}
		sentAt[pl.Station] = append(sentAt[pl.Station], pl.SentAt)
	}
	var (
		out  []printq.Job
		head *escpos.KitchenTicket // read once, and only when a station prints
	)
	for _, station := range stations {
		route, err := printq.RouteFor(ctx, tx, in.VenueID, printjob.Kitchen, station)
		if err != nil {
			return nil, err
		}
		if route.PrinterID == 0 {
			continue
		}
		e := first[station]
		if head == nil {
			k, err := ticketHead(ctx, tx, in, e)
			if err != nil {
				return nil, err
			}
			was, err := tx.TablesOfOrder(ctx, gen.TablesOfOrderParams{PublicID: from, VenueID: in.VenueID})
			if err != nil {
				return nil, fmt.Errorf("printing: the tables of order %s: %w", from, err)
			}
			if k.MovedFrom, err = tableText(ctx, tx, in.VenueID, was); err != nil {
				return nil, err
			}
			// Said before any slip is laid out, so it is every station's or none's.
			if stayedPut(was, in.Appended) || k.MovedFrom == k.Table {
				return nil, nil
			}
			k.Delta = escpos.Moved
			head = &k
		}
		k := *head
		k.Station = title(station)
		if at := sentAt[station]; len(at) == 1 {
			k.SentAt = at[0].In(in.Location)
		}
		label := fmt.Sprintf("%s ticket %s, %s", title(station), k.Delta, ticketWhere(in, k.Table))
		out = append(out, kitchenJob(in, e, route, label, station, k))
	}
	return out, nil
}

// stayedPut reports whether the dishes of an order a bill took in go where
// they were going: the order sat at no table the bill did not hold already,
// so the join brought the bill none of its tables (two parties who shared a
// long table, ADR-578). An order whose tables cannot be read is one of them:
// there is nowhere to say it came from.
func stayedPut(was []int64, appended []order.Event) bool {
	for _, e := range appended {
		if pl, ok := e.Payload.(order.TablesJoined); ok {
			for _, t := range pl.Tables {
				if slices.Contains(was, t) {
					return false
				}
			}
		}
	}
	return true
}

// deltaHead is a delta ticket but for its station: the order's head as its
// tickets print it, who made the change, and what changed: the voided line
// and why, the line with its new note, the order's new note alone, or, for
// a move, where it was (the head says where it goes) and nothing to make.
func deltaHead(ctx context.Context, tx *gen.Queries, in Input, e order.Event) (escpos.KitchenTicket, error) {
	k, err := ticketHead(ctx, tx, in, e)
	if err != nil {
		return escpos.KitchenTicket{}, err
	}
	switch pl := e.Payload.(type) {
	case order.OrderTableChanged:
		k.Delta = escpos.Moved
		if pl.From > 0 {
			// A move leaves the tables joined to the party with it, so where
			// it was is its old table and those (ADR-088).
			if k.MovedFrom, err = tableText(ctx, tx, in.VenueID, append([]int64{pl.From}, in.State.Joined...)); err != nil {
				return escpos.KitchenTicket{}, err
			}
		}
	case order.LineVoided:
		k.Delta = escpos.Voided
		if l, ok := line(in.State, pl.LineID); ok {
			kl := kitchenLine(in.State, l)
			kl.Note, kl.Why = "", voidWords(pl.ReasonCode)
			k.Lines = []escpos.KitchenLine{kl}
		}
	case order.NoteAdded:
		k.Delta = escpos.Changed
		if pl.Scope != order.ScopeLine {
			k.Note = pl.Text
			break
		}
		if l, ok := line(in.State, pl.LineID); ok {
			kl := kitchenLine(in.State, l)
			kl.Note = pl.Text
			k.Lines = []escpos.KitchenLine{kl}
		}
	}
	return k, nil
}

// reprint is a sent ticket printed again on asking (Phase 19 Task 16a3,
// ADR-467): headed REPRINT, of the ticket sent at its time, who asked, and
// its lines as they are now: a line voided since is not to make, and its
// VOIDED slip said so, so it is left out. Nothing where the station has no
// printer, which the order service refuses before it is recorded.
func reprint(ctx context.Context, tx *gen.Queries, in Input, e order.Event, pl order.TicketReprinted) (printq.Job, bool, error) {
	route, err := printq.RouteFor(ctx, tx, in.VenueID, printjob.Kitchen, pl.Station)
	if err != nil {
		return printq.Job{}, false, err
	}
	if route.PrinterID == 0 {
		return printq.Job{}, false, nil
	}
	var sent order.Ticket
	for _, t := range in.State.Tickets {
		if t.Seq == pl.TicketSeq {
			sent = t
		}
	}
	k, err := ticketHead(ctx, tx, in, e)
	if err != nil {
		return printq.Job{}, false, err
	}
	k.Station, k.Note, k.Reprint, k.SentAt = title(pl.Station), orderNotes(in.State), true, sent.At.In(in.Location)
	var course int64
	k.Lines, course = ticketLines(in.State, sent.LineIDs)
	if k.Course, err = ticketMark(ctx, tx, in, sent, course); err != nil {
		return printq.Job{}, false, err
	}
	label := fmt.Sprintf("%s ticket REPRINT, %s", title(pl.Station), ticketWhere(in, k.Table))
	return kitchenJob(in, e, route, label, pl.Station, k), true, nil
}

// kitchenJob is a kitchen ticket's job, laid out with where its head ends,
// so one printed well after it was sent says so there (EK-7, ADR-591).
func kitchenJob(in Input, e order.Event, route printq.Route, label, station string, k escpos.KitchenTicket) printq.Job {
	data, headEnd, layoutErr := k.LayoutMarked(paper(route))
	j := job(in, e, route, printjob.Kitchen, label, station, data, layoutErr)
	if layoutErr == nil {
		j.HeadEnd = headEnd
	}
	return j
}

// ticketHead is what heads every kitchen ticket an event prints (ADR-465):
// the order's number, the time of the event, the table as the board says
// it, how the order is served, its guests, and who did it.
func ticketHead(ctx context.Context, tx *gen.Queries, in Input, e order.Event) (escpos.KitchenTicket, error) {
	table, err := tableText(ctx, tx, in.VenueID, in.State.Tables())
	if err != nil {
		return escpos.KitchenTicket{}, err
	}
	by, err := sentBy(ctx, tx, in.VenueID, e.ActorID)
	if err != nil {
		return escpos.KitchenTicket{}, err
	}
	return escpos.KitchenTicket{
		OrderRef: orderRef(in.State), Table: table, Service: serviceWords(in.State.Service), Covers: in.State.Covers,
		At: e.At.In(in.Location), By: by,
	}, nil
}

// ticketLines is a ticket's lines to make, voided ones left out, and its
// course where its lines share one (0 where they do not).
func ticketLines(s order.State, ids []int64) ([]escpos.KitchenLine, int64) {
	var lines []escpos.KitchenLine
	courses := map[int64]bool{}
	var course int64
	for _, id := range ids {
		l, ok := line(s, id)
		if !ok || l.Status == order.LineStatusVoided {
			continue
		}
		lines = append(lines, kitchenLine(s, l))
		courses[l.Course], course = true, l.Course
	}
	if len(courses) != 1 {
		course = 0
	}
	return lines, course
}

// ticketMark is the mark a ticket prints under its head (EK-5, ADR-588):
// its courseMark, the menu's courses read only where a later course needs
// its name.
func ticketMark(ctx context.Context, tx *gen.Queries, in Input, t order.Ticket, course int64) (string, error) {
	var names map[int64]string
	if course > 1 {
		courses, err := tx.CoursesForVenue(ctx, in.VenueID)
		if err != nil {
			return "", fmt.Errorf("printing: the names of the courses: %w", err)
		}
		names = make(map[int64]string, len(courses))
		for _, c := range courses {
			names[c.Number] = strings.TrimSpace(c.Name)
		}
	}
	return courseMark(course, in.State.TicketRound(t), names), nil
}

// courseMark is what tells a later send from an order's first at its
// station, in the words of the board's chip (KDS-12, ADR-392), so the paper
// and the screen agree (EK-5, ADR-588): a later course by the name the menu
// gives it, "Course 3" for one it does not name (the board's courses are
// the menu's active ones), or "Add-on" for a later send of the same course.
// Nothing for the order's first ticket at the station.
func courseMark(course int64, round int, names map[int64]string) string {
	if course > 1 {
		if name := names[course]; name != "" {
			return name
		}
		return fmt.Sprintf("Course %d", course)
	}
	if round > 1 {
		return "Add-on"
	}
	return ""
}

// kitchenLine is a line as a kitchen ticket prints it: its quantity, name,
// choices by kind (ADR-445) and notes.
func kitchenLine(s order.State, l order.Line) escpos.KitchenLine {
	mods := make([]escpos.KitchenModifier, len(l.Modifiers))
	for i, m := range l.Modifiers {
		mods[i] = escpos.KitchenModifier{Name: m.Name, Alert: kitchenAlert(m.Kind)}
	}
	return escpos.KitchenLine{Qty: l.Qty, Name: l.Name, Modifiers: mods, Note: lineNotes(s, l.ID)}
}

// ticketWhere is where a kitchen ticket goes, as the print queue's label
// names it: the table as the ticket prints it, or the counter order by its
// daily number, "counter #0142" (ADR-431: no ord_ id on a screen); one from
// before numbers is "counter".
func ticketWhere(in Input, table string) string {
	if table != "" {
		return table
	}
	if ref := orderRef(in.State); ref != "" {
		return "counter " + ref
	}
	return "counter"
}

// voidWords is why a line was voided, as the kitchen reads it (ADR-446,
// the board's voidWords): the till's reasons in a cook's words, and any
// other code as its words. Empty for none.
func voidWords(code string) string {
	switch code {
	case "wrong_item":
		return "wrong item"
	case "entered_twice":
		return "entered twice"
	case order.ReasonEnteredInError:
		return "entered in error"
	case "guest_changed_mind":
		return "changed their mind"
	case "kitchen_error":
		return "kitchen error"
	case "walked_out":
		return "walked out"
	}
	return strings.Join(strings.Fields(strings.ReplaceAll(code, "_", " ")), " ")
}

// partOf is where the ticket sent at seq stands among the tickets its send
// printed, "1 of 2": a send, a course fired and a guest's order append a
// ticket.sent for each station together, so the append is the send.
func partOf(appended []order.Event, seq int64) (part, parts int) {
	for _, e := range appended {
		if _, ok := e.Payload.(order.TicketSent); ok {
			parts++
			if e.Seq == seq {
				part = parts
			}
		}
	}
	return part, parts
}

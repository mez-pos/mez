package printing

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/device/escpos"
	"github.com/mez-pos/mez/internal/device/printq"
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
// a note reaches a sent ticket, one at each station it touches that has a
// printer, by the board's rule for CHANGED (State.TicketsChangedBy,
// ADR-446), so the paper and the screen agree. A station working from its
// display is told there. One delta for a station however many of the
// order's tickets it holds.
func deltas(ctx context.Context, tx *gen.Queries, in Input, e order.Event) ([]printq.Job, error) {
	touched := in.State.TicketsChangedBy(e.Payload)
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
		data, layoutErr := k.Layout(paper(route))
		out = append(out, job(in, e, route, printjob.Kitchen, label, station, data, layoutErr))
	}
	return out, nil
}

// deltaHead is a delta ticket but for its station: the order's head as its
// tickets print it, who made the change, and what changed: the voided line
// and why, the line with its new note, or the order's new note alone.
func deltaHead(ctx context.Context, tx *gen.Queries, in Input, e order.Event) (escpos.KitchenTicket, error) {
	table, err := tableText(ctx, tx, in.VenueID, in.State.Tables())
	if err != nil {
		return escpos.KitchenTicket{}, err
	}
	by, err := sentBy(ctx, tx, in.VenueID, e.ActorID)
	if err != nil {
		return escpos.KitchenTicket{}, err
	}
	k := escpos.KitchenTicket{
		OrderRef: orderRef(in.State), Table: table, Service: serviceWords(in.State.Service), Covers: in.State.Covers,
		At: e.At.In(in.Location), By: by,
	}
	switch pl := e.Payload.(type) {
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
// names it: the table as the ticket prints it, or the counter order.
func ticketWhere(in Input, table string) string {
	if table != "" {
		return table
	}
	return "counter " + in.PublicID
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

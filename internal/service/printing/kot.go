package printing

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/order"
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

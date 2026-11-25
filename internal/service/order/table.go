package order

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/table"
)

// ErrTableTaken means a party was moved or joined to a table that is not
// free: seated, being cleared, or someone else's (ADR-088).
var ErrTableTaken = errors.New("that table is not free")

// MoveTable moves a ticket to a free table. From is the table the till saw
// it at, so a move from a stale screen is refused.
type MoveTable struct {
	From int64 `json:"from"`
	To   int64 `json:"to"`
}

// JoinTables puts free tables with a ticket, for a party that has grown.
type JoinTables struct {
	Tables []int64 `json:"tables"`
}

// PartTables lets joined tables go again.
type PartTables struct {
	Tables []int64 `json:"tables"`
}

// MoveTable moves an order to another table, which must be free.
func (s *Service) MoveTable(ctx context.Context, meta Meta, orderID int64, cmd MoveTable) (Result, error) {
	return s.run(ctx, meta, orderID, "move_table", cmd, func(ctx context.Context, tx *db.OrderTx, _ venue, _ time.Time) ([]order.Payload, error) {
		// Said before the table is looked at, so a delivery gets the same
		// answer whichever table it was sent to (ADR-146).
		if tx.State.Service == order.ServiceDelivery {
			return nil, order.ErrServiceNoTable
		}
		if err := tableFree(ctx, tx.Queries(), meta.VenueID, cmd.To); err != nil {
			return nil, err
		}
		return []order.Payload{order.OrderTableChanged(cmd)}, nil
	})
}

// JoinTables joins free tables to an order.
func (s *Service) JoinTables(ctx context.Context, meta Meta, orderID int64, cmd JoinTables) (Result, error) {
	return s.run(ctx, meta, orderID, "join_tables", cmd, func(ctx context.Context, tx *db.OrderTx, _ venue, _ time.Time) ([]order.Payload, error) {
		for _, t := range cmd.Tables {
			if err := tableFree(ctx, tx.Queries(), meta.VenueID, t); err != nil {
				return nil, err
			}
		}
		return []order.Payload{order.TablesJoined(cmd)}, nil
	})
}

// PartTables lets tables joined to an order go. A parted table goes back
// to where its own turn stands, free unless a bill closed there uncleared:
// parting is for a party that no longer needs it, not one that has left
// (ADR-088).
func (s *Service) PartTables(ctx context.Context, meta Meta, orderID int64, cmd PartTables) (Result, error) {
	return s.run(ctx, meta, orderID, "part_tables", cmd, one(order.TablesParted(cmd)))
}

// ChangeCovers counts an order's guests again (Phase 20 Task 37b, ADR-644):
// From is the count the screen saw, To the count now. The projection checks
// both, and refuses an order on hold, invoiced or closed.
type ChangeCovers order.CoversChanged

// ChangeCovers changes how many guests an order has.
func (s *Service) ChangeCovers(ctx context.Context, meta Meta, orderID int64, cmd ChangeCovers) (Result, error) {
	return s.run(ctx, meta, orderID, "change_covers", cmd, one(order.CoversChanged(cmd)))
}

// tableFree refuses a table to move or join a party to unless it is in
// service at the venue and free: no order at it, and cleared since the last
// one closed. It runs in the command's own transaction, so two tills cannot
// both take the same free table.
func tableFree(ctx context.Context, q *gen.Queries, venueID, tableID int64) error {
	if tableID <= 0 {
		return nil // no table: the domain refuses a move to nowhere in its own words
	}
	t, err := q.TableTurn(ctx, tableID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && (t.VenueID != venueID || !t.Active)) {
		return fmt.Errorf("%w: %d", ErrNoSuchTable, tableID)
	}
	if err != nil {
		return fmt.Errorf("reading table %d: %w", tableID, err)
	}
	if t.Unclosed > 0 || table.Settled(t.LastClosedAt.Time, t.ClearedAt.Time) != table.StatusFree {
		return fmt.Errorf("%w: %s", ErrTableTaken, t.Name)
	}
	return nil
}

// tableSeatable refuses an order opened where a party already sits (EC-10,
// ADR-578), after the checks of tableInService: at a table with its own
// order open, unless a second party there is asked for on purpose; and at a
// table joined to a party's bill however it is asked, since a joined
// table's guests are counted, and owe, at the party's own table, and a
// second party there would be counted nowhere. It runs in the opening's own
// transaction, so two tills seating one table at once cannot both open;
// opening is the order being opened, already written there. Zero is no
// table: a counter sale.
func tableSeatable(ctx context.Context, q *gen.Queries, venueID, tableID, opening int64, anotherParty bool) error {
	if err := tableInService(ctx, q, venueID, tableID); err != nil || tableID == 0 {
		return err
	}
	at, err := q.PartiesAtTable(ctx, gen.PartiesAtTableParams{TableID: tableID, VenueID: venueID, Opening: opening})
	if err != nil {
		return fmt.Errorf("reading who sits at table %d: %w", tableID, err)
	}
	switch {
	case at.Joined > 0:
		return fmt.Errorf("%w: table %d is joined to another party's bill; part it first", ErrTableTaken, tableID)
	case at.Own > 0 && !anotherParty:
		return fmt.Errorf("%w: an order is open at table %d; another_party opens a second one there", ErrTableTaken, tableID)
	}
	return nil
}

// tableInService refuses an order opened at a table the venue does not have
// in service (ADR-086). Zero is no table: a counter sale.
func tableInService(ctx context.Context, q *gen.Queries, venueID, tableID int64) error {
	if tableID == 0 {
		return nil
	}
	t, err := q.TableByID(ctx, tableID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && (t.VenueID != venueID || !t.Active)) {
		return fmt.Errorf("%w: %d", ErrNoSuchTable, tableID)
	}
	if err != nil {
		return fmt.Errorf("reading table %d: %w", tableID, err)
	}
	return nil
}

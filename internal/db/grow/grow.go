// Package grow gives a copy of a venue's database a year of trade before
// its first day, so that a read can be measured against the history a
// venue has after a year (EO-9, ADR-563; RO-1 and RO-2, ADR-707). It is
// for the measurements, which are skipped unless a venue's database is
// named; nothing in mez imports it.
package grow

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"time"

	"github.com/mez-pos/mez/internal/db"
)

// Year copies the venue database src to dst and gives it a year of trade
// before its first day: days trading days, perDay orders on each, every
// one a closed bill of src's moved by whole days, so it is rung at the time
// of day it was, with the events, the stock it took, the dishes it sold
// and the kitchen's tickets as they were. The copies' public IDs carry
// "-year-", so the source's own first day can still be found.
func Year(ctx context.Context, src, dst string, days, perDay int) error {
	// Grown beside dst and put in its place when whole, so a run that stops
	// part way leaves nothing the next run would take for a year.
	part := dst + ".part"
	for _, f := range []string{part, part + "-wal", part + "-shm"} {
		if err := os.Remove(f); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("clearing a part grown before: %w", err)
		}
	}
	if err := Copy(ctx, src, part); err != nil {
		return err
	}
	if err := grow(ctx, part, days, perDay); err != nil {
		return err
	}
	return os.Rename(part, dst)
}

// Copy copies the venue database src to dst, a path with nothing at it,
// as it stands, its log included, so a measurement changes nothing of the
// venue it was given.
func Copy(ctx context.Context, src, dst string) error {
	from, err := db.Open(ctx, db.Options{Path: src})
	if err != nil {
		return err
	}
	_, err = from.Reader().ExecContext(ctx, "VACUUM INTO ?", dst)
	if cerr := from.Close(ctx); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("copying %s: %w", src, err)
	}
	return nil
}

func grow(ctx context.Context, path string, days, perDay int) error {
	d, err := db.Open(ctx, db.Options{Path: path})
	if err != nil {
		return err
	}
	if err := growIn(ctx, d, days, perDay); err != nil {
		_ = d.Close(ctx)
		return err
	}
	// Closed, so the log is checkpointed into the file before it moves.
	return d.Close(ctx)
}

func growIn(ctx context.Context, d *db.DB, days, perDay int) error {
	if err := d.Migrate(ctx); err != nil {
		return err
	}
	bills, err := closedBills(ctx, d.Reader())
	if err != nil {
		return err
	}
	if len(bills) == 0 {
		return fmt.Errorf("%s has no closed bill to copy", d.Path())
	}
	first := bills[0].day
	for _, b := range bills {
		first = min(first, b.day)
	}
	start, err := time.Parse(time.DateOnly, first)
	if err != nil {
		return err
	}
	start = start.AddDate(0, 0, -days)
	// A day at a time, so no one transaction holds a year.
	for i := range days {
		day := start.AddDate(0, 0, i)
		err := d.Tx(ctx, func(tx *sql.Tx) error {
			for j := range perDay {
				n := i*perDay + j
				if err := copyBill(ctx, tx, bills[n%len(bills)], day, n, j+1); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("growing %s: %w", day.Format(time.DateOnly), err)
		}
	}
	return nil
}

type bill struct {
	id  int64
	day string
}

func closedBills(ctx context.Context, r *sql.DB) ([]bill, error) {
	rows, err := r.QueryContext(ctx, `SELECT id, trading_day FROM orders WHERE status = 'closed' AND trading_day != '' ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("reading the bills to copy: %w", err)
	}
	defer rows.Close()
	var out []bill
	for rows.Next() {
		var b bill
		if err := rows.Scan(&b.id, &b.day); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// moved is a stored instant moved by the days bound as ?1, kept in the form
// the database checks for.
const moved = `strftime('%%Y-%%m-%%d %%H:%%M:%%f+00:00', %s, ?1 || ' days')`

func at(col string) string { return fmt.Sprintf(moved, col) }

// copyBill copies one bill onto day: the order, its events, its stock and
// its kitchen tickets. The stock is found by its index on the order,
// named, as the close's own read names it (ADR-707): SQLite would read
// every movement the venue made, so each copy slower than the last.
func copyBill(ctx context.Context, tx *sql.Tx, b bill, day time.Time, n, number int) error {
	was, err := time.Parse(time.DateOnly, b.day)
	if err != nil {
		return err
	}
	shift := strconv.Itoa(int(day.Sub(was).Hours() / 24))
	var id int64
	err = tx.QueryRowContext(ctx, `INSERT INTO orders (public_id, venue_id, channel, table_id, status, last_seq,
		opened_at, closed_at, updated_at, shift_id, day_number, trading_day)
		SELECT public_id || '-year-' || ?2, venue_id, channel, table_id, status, last_seq,
		`+at("opened_at")+`, CASE WHEN closed_at IS NULL THEN NULL ELSE `+at("closed_at")+` END, `+at("updated_at")+`,
		shift_id, ?3, ?4 FROM orders WHERE id = ?5 RETURNING id`,
		shift, n, number, day.Format(time.DateOnly), b.id).Scan(&id)
	if err != nil {
		return fmt.Errorf("copying order %d: %w", b.id, err)
	}
	for _, stmt := range []string{
		`INSERT INTO order_events (order_id, seq, type, payload, actor_id, device_id, at, shift_id)
		 SELECT ?2, seq, type, payload, actor_id, device_id, ` + at("at") + `, shift_id FROM order_events WHERE order_id = ?3 ORDER BY seq`,
		`INSERT INTO stock_movements (venue_id, stock_item_id, kind, delta, counted, reason, note, staff_id, shift_id,
		 order_id, created_at, closing, unit_cost, menu_item_id)
		 SELECT venue_id, stock_item_id, kind, delta, counted, reason, note, staff_id, shift_id,
		 ?2, ` + at("created_at") + `, closing, unit_cost, menu_item_id FROM stock_movements INDEXED BY stock_movements_order
		 WHERE venue_id = (SELECT venue_id FROM orders WHERE id = ?3) AND order_id = ?3 AND order_id != 0 ORDER BY id`,
		`INSERT INTO stock_dish_sales (venue_id, order_id, menu_item_id, qty, created_at)
		 SELECT venue_id, ?2, menu_item_id, qty, ` + at("created_at") + ` FROM stock_dish_sales
		 WHERE venue_id = (SELECT venue_id FROM orders WHERE id = ?3) AND order_id = ?3 ORDER BY id`,
		`INSERT INTO station_tickets (order_id, ticket_seq, venue_id, station, status, sent_at, ready_at)
		 SELECT ?2, ticket_seq, venue_id, station, status, ` + at("sent_at") + `,
		 CASE WHEN ready_at IS NULL THEN NULL ELSE ` + at("ready_at") + ` END FROM station_tickets WHERE order_id = ?3`,
	} {
		if _, err := tx.ExecContext(ctx, stmt, shift, id, b.id); err != nil {
			return fmt.Errorf("copying order %d: %w", b.id, err)
		}
	}
	return nil
}

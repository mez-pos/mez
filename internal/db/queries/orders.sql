-- Orders, their events and their snapshots. internal/db/orders.go is the only
-- caller: it keeps the orders row, the events and the snapshot in step inside
-- one transaction, which a handler calling these directly would not.

-- name: CreateOrder :one
INSERT INTO orders (
    public_id,
    venue_id,
    channel,
    table_id,
    status,
    last_seq,
    opened_at,
    closed_at,
    updated_at,
    shift_id,
    day_number,
    trading_day
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: NextOrderNumber :one
-- The venue's next daily order number on a trading day (ADR-431): 1 for the
-- day's first, one more than the last after. Run inside the transaction that
-- opens the order, so a failed open gives its number back.
INSERT INTO order_numbers (venue_id, trading_day, last)
VALUES (sqlc.arg(venue_id), sqlc.arg(trading_day), 1)
ON CONFLICT (venue_id, trading_day) DO UPDATE SET last = order_numbers.last + 1
RETURNING last;

-- name: OrderByID :one
SELECT
    id, public_id, venue_id, channel, table_id, status, last_seq,
    opened_at, closed_at, updated_at
FROM orders
WHERE id = ?;

-- name: UpdateOrderIndex :execrows
-- Brings the index columns up to the projection just appended. The guard on
-- the previous last_seq makes a write from a stale read touch no row, which
-- the caller reports as a conflict rather than moving the index backwards.
UPDATE orders
SET table_id   = sqlc.arg(table_id),
    status     = sqlc.arg(status),
    last_seq   = sqlc.arg(last_seq),
    closed_at  = sqlc.arg(closed_at),
    updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id) AND last_seq = sqlc.arg(prev_seq);

-- name: AppendOrderEvent :exec
INSERT INTO order_events (order_id, seq, type, payload, actor_id, device_id, at, shift_id)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: OrderEventsAfter :many
SELECT id, order_id, seq, type, payload, actor_id, device_id, at
FROM order_events
WHERE order_id = ? AND seq > ?
ORDER BY seq;

-- name: OrderSnapshot :one
SELECT order_id, seq, basis, state
FROM order_snapshots
WHERE order_id = ?;

-- name: SaveOrderSnapshot :exec
INSERT INTO order_snapshots (order_id, seq, basis, state)
VALUES (?, ?, ?, ?)
ON CONFLICT (order_id) DO UPDATE
SET seq = excluded.seq, basis = excluded.basis, state = excluded.state;

-- name: OrderByPublicID :one
SELECT
    id, public_id, venue_id, channel, table_id, status, last_seq,
    opened_at, closed_at, updated_at
FROM orders
WHERE public_id = ?;

-- name: VenueEventsAfter :many
-- The venue's events after a point in its stream, oldest first. This is what
-- the hub reads, for a replay and for the live stream alike: order_events.id
-- only grows, so a client's last-seen id is a position in one sequence.
-- Read by that sequence, from the position on, and each event's order by
-- its id alone (ADR-709): SQLite would walk the venue's orders by an index
-- of the venue, the venue being ten rows to it, and look in each for events
-- after the position, every order the venue had at every event.
SELECT
    e.id, e.order_id, e.seq, e.type, e.payload, e.actor_id, e.device_id, e.at,
    o.public_id AS order_public_id, o.table_id, o.status AS order_status
FROM order_events e
JOIN orders o NOT INDEXED ON o.id = e.order_id
WHERE o.venue_id = ? AND e.id > ?
ORDER BY e.id
LIMIT ?;

-- name: OrderStationsBefore :many
-- The stations an order had tickets at before one of its events, each once:
-- where the stream takes a change to its tickets that names no station, a
-- move, a note or the order joining another's bill, so each board hears of
-- it at once (EC-17, ADR-589). A ticket that came with another party's
-- order (ticket.carried, ADR-644) is at its station as one sent is. The
-- unique index on (order_id, seq) finds the order's events.
-- A ticket with no station is refused by the projection; one read without
-- it is left out here, never scanned as a NULL that fails the stream.
SELECT DISTINCT CAST(json_extract(payload, '$.station') AS TEXT) AS station
FROM order_events
WHERE order_id = sqlc.arg(order_id) AND type IN ('ticket.sent', 'ticket.carried') AND seq < sqlc.arg(seq)
  AND json_extract(payload, '$.station') <> ''
ORDER BY station;

-- name: VenueLastEventID :one
-- The venue's last event, read from the end of the sequence back to the
-- first of the venue's, each one's order by its id alone (ADR-709): a
-- max() over the join would look in every order the venue had. A database
-- is one venue's, so that is the last event of all. The cast is what gives
-- sqlc an int64 rather than an any: coalesce over a subquery has no column
-- to take a type from; 0 is a venue with no events.
SELECT CAST(coalesce((
    SELECT e.id
    FROM order_events e
    JOIN orders o NOT INDEXED ON o.id = e.order_id
    WHERE o.venue_id = ?
    ORDER BY e.id DESC
    LIMIT 1
), 0) AS INTEGER) AS last_id;

-- name: UnclosedOrdersForVenue :many
--
-- The tickets a till can switch between: everything not closed. It is a
-- working set, tens of orders, not history, so it is capped rather than
-- paginated (ADR-074). Newest first, so that what the cap drops is the
-- oldest tabs nobody closed and never the table being served; the service
-- turns them oldest first for the screens. Its index holds only these
-- (ADR-707), and is named (ADR-708): with the venue's orders indexed by
-- when each was opened too, SQLite would walk those instead, newest first.
SELECT id, public_id
FROM orders INDEXED BY orders_unclosed
WHERE venue_id = ? AND status != 'closed'
ORDER BY opened_at DESC, id DESC
LIMIT ?;

-- name: ClosedOrdersForVenue :many
-- The till's past bills: the latest closed, newest first (Task 6b).
SELECT id, public_id
FROM orders
WHERE venue_id = ? AND status = 'closed'
ORDER BY closed_at DESC, id DESC
LIMIT ?;

-- name: OrdersByDocument :many
-- The orders an invoice or credit note number belongs to, as typed or
-- scanned from a receipt, or whose invoice has the sequence number seq in
-- any series or year ("42" for INV/26-27/000042). Newest first.
SELECT o.id, o.public_id
FROM orders o
WHERE o.venue_id = sqlc.arg(venue_id) AND o.id IN (
    SELECT i.order_id FROM invoices i
    WHERE i.venue_id = sqlc.arg(venue_id) AND (i.invoice_no = sqlc.arg(number) OR i.seq = sqlc.arg(seq))
    UNION
    SELECT c.order_id FROM credit_notes c
    WHERE c.venue_id = sqlc.arg(venue_id) AND c.credit_no = sqlc.arg(number)
)
ORDER BY o.id DESC
LIMIT 20;

-- name: DeleteOrderTables :exec
-- The order's rows in order_tables, before they are written again from its
-- projection (ADR-088).
DELETE FROM order_tables WHERE order_id = ?;

-- name: AddOrderTable :exec
INSERT INTO order_tables (order_id, table_id, closed_at) VALUES (?, ?, ?);

-- name: TablesOfOrder :many
-- The tables an order sits or sat at, its own first, found by its public
-- id: where the tickets a bill took in from it were going (ADR-644, 11). A
-- closed order keeps its rows, with when it closed.
SELECT ot.table_id
FROM order_tables ot
JOIN orders o ON o.id = ot.order_id
WHERE o.public_id = sqlc.arg(public_id) AND o.venue_id = sqlc.arg(venue_id)
ORDER BY ot.table_id <> o.table_id, ot.table_id;

-- name: UpsertStationTicket :exec
-- A ticket as its order's projection now has it (ADR-090).
INSERT INTO station_tickets (order_id, ticket_seq, venue_id, station, status, sent_at, ready_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (order_id, ticket_seq) DO UPDATE SET status = excluded.status, ready_at = excluded.ready_at;

-- name: DeleteStationTicket :exec
-- A ticket that left the kitchen with every dish voided was never made: it
-- is not kept as made, for the pass, Done today or the day's figures
-- (KDS-43, ADR-533).
DELETE FROM station_tickets WHERE order_id = ? AND ticket_seq = ?;

-- name: StationBoard :many
-- A station's tickets still in the kitchen, oldest first, and those bumped
-- since a time, for the display's recall. Two reads, not one with an OR:
-- the OR kept the state out of the board's index, so every ticket the
-- station was ever sent was read (RO-1, ADR-707). Those in the kitchen are
-- read by the board's index, and those on the pass by when they went
-- there, as the expo's are: a ready ticket nobody serves stays ready.
SELECT st.order_id, st.ticket_seq, st.status, st.sent_at, st.ready_at, o.public_id
FROM station_tickets st
JOIN orders o ON o.id = st.order_id
WHERE st.venue_id = sqlc.arg(venue_id) AND st.station = sqlc.arg(station) AND st.status = 'fired'
UNION ALL
SELECT st.order_id, st.ticket_seq, st.status, st.sent_at, st.ready_at, o.public_id
FROM station_tickets st
JOIN orders o ON o.id = st.order_id
WHERE st.venue_id = sqlc.arg(venue_id) AND st.station = sqlc.arg(station)
  AND st.status = 'ready' AND st.ready_at >= sqlc.arg(ready_since)
ORDER BY sent_at, order_id, ticket_seq
LIMIT sqlc.arg(max_tickets);

-- name: ExpoOrders :many
-- The orders with a ticket at any station still in the kitchen, or on the
-- pass since a time (ADR-453): what an expo calls and serves, the one sent
-- longest ago first. Capped by order, not by ticket, so an order is never
-- half on the board: its tickets are read from the order. A served ticket
-- is collected, and on no pass. The tickets in the kitchen and those on
-- the pass are read apart, each by the pass's index, as a station's board
-- reads them (RO-1, ADR-707): with an OR, every ticket the venue was ever
-- sent was read. The index is named for those in the kitchen: SQLite
-- would take the board's, which holds all a half asks for, and read it
-- from the venue's first ticket to its last.
SELECT t.order_id, o.public_id
FROM (
    SELECT st.order_id, st.sent_at
    FROM station_tickets st INDEXED BY station_tickets_pass
    WHERE st.venue_id = sqlc.arg(venue_id) AND st.status = 'fired'
    UNION ALL
    SELECT st.order_id, st.sent_at
    FROM station_tickets st
    WHERE st.venue_id = sqlc.arg(venue_id) AND st.status = 'ready' AND st.ready_at >= sqlc.arg(ready_since)
) t
JOIN orders o ON o.id = t.order_id
GROUP BY t.order_id, o.public_id
ORDER BY MIN(t.sent_at), t.order_id
LIMIT sqlc.arg(max_orders);

-- name: ExpoServed :many
-- The orders with a ticket served from the pass, at any station, that went
-- on the pass since a time: the expo's Done today (Phase 20 Task 25d2,
-- ADR-593). The one last on the pass first, capped by order, so an order is
-- never in the drawer in part: its tickets are read from the order, which
-- says when each was served. A served ticket keeps when it went on the pass
-- (ADR-452), and the pass index reads it by that; the caller reaches back
-- the recall window before the trading day, and keeps the day's Serveds.
SELECT st.order_id, o.public_id
FROM station_tickets st
JOIN orders o ON o.id = st.order_id
WHERE st.venue_id = sqlc.arg(venue_id) AND st.status = 'collected'
  AND st.ready_at >= sqlc.arg(ready_since)
GROUP BY st.order_id, o.public_id
ORDER BY MAX(st.ready_at) DESC, st.order_id DESC
LIMIT sqlc.arg(max_orders);

-- name: StationDone :many
-- A station's tickets put on the pass since a time (the trading day's
-- start) and off it now: served (collected), or on the pass since before
-- another time (the recall window's start), when the pass stops showing
-- them (ADR-455). The newest first.
SELECT st.order_id, st.ticket_seq, st.status, st.ready_at, o.public_id
FROM station_tickets st
JOIN orders o ON o.id = st.order_id
WHERE st.venue_id = sqlc.arg(venue_id) AND st.station = sqlc.arg(station)
  AND st.ready_at >= sqlc.arg(day_since)
  AND (st.status = 'collected' OR (st.status = 'ready' AND st.ready_at < sqlc.arg(pass_since)))
ORDER BY st.ready_at DESC, st.order_id DESC, st.ticket_seq DESC
LIMIT sqlc.arg(max_tickets);

-- name: StationDay :many
-- Every ticket a station was sent since a time, in the order they were sent:
-- what its day's figures are added up from (ADR-178). A busy station is a
-- few hundred a day, so it is capped.
SELECT st.order_id, st.ticket_seq, st.status, st.sent_at, st.ready_at
FROM station_tickets st
WHERE st.venue_id = sqlc.arg(venue_id) AND st.station = sqlc.arg(station)
  AND st.sent_at >= sqlc.arg(since)
ORDER BY st.sent_at, st.order_id, st.ticket_seq
LIMIT sqlc.arg(max_tickets);

-- name: OrdersOfDay :many
-- The till's orders list (rebuild Task 10a): every order opened or closed
-- since the trading day began, and any still open from before it, newest
-- first. A day at a busy counter is hundreds of orders, so it is capped.
-- Three reads, one for each, not one with an OR, which read every order
-- the venue had (ADR-708); UNION, since an order can be in two of them.
-- The open ones name their index: SQLite would take the venue's status
-- index whole, or walk the venue's orders by when each was opened.
SELECT u.id, u.public_id, u.opened_at
FROM orders u INDEXED BY orders_unclosed
WHERE u.venue_id = sqlc.arg(venue_id) AND u.status != 'closed'
UNION
SELECT n.id, n.public_id, n.opened_at
FROM orders n
WHERE n.venue_id = sqlc.arg(venue_id) AND n.opened_at >= sqlc.arg(since)
UNION
SELECT c.id, c.public_id, c.opened_at
FROM orders c
WHERE c.venue_id = sqlc.arg(venue_id) AND c.closed_at >= sqlc.arg(since)
ORDER BY opened_at DESC, id DESC
LIMIT sqlc.arg(max);

-- name: TakingsBetween :many
-- What the venue took between two moments, the till's "collected" (Phase
-- 20 Task 62, ADR-713): every payment, payment voided and refund recorded
-- in it, whichever order and whichever day took the money, and for a void
-- the payment it cancels. Searched by the events' type and time, its index
-- named, each event's order by its id alone (NOT INDEXED): with no
-- statistics SQLite would walk the venue's orders and probe each (ADR-709).
-- Unsorted: it is added up.
SELECT e.order_id, e.seq, e.type, e.payload,
       CAST(COALESCE(t.payload, '') AS TEXT) AS voided
FROM order_events e INDEXED BY order_events_type_at
JOIN orders o NOT INDEXED ON o.id = e.order_id
LEFT JOIN order_events t ON e.type = 'payment.voided'
     AND t.order_id = e.order_id
     AND t.seq = json_extract(e.payload, '$.payment_id')
WHERE o.venue_id = sqlc.arg(venue_id)
  AND e.type IN ('payment.tendered', 'payment.voided', 'refund.issued')
  AND e.at >= sqlc.arg(from_at) AND e.at < sqlc.arg(to_at);

-- name: WaitingOrders :many
-- The orders with a ticket still in the kitchen, sent since a time, at a
-- station that has put a ticket on the pass since another (Phase 19 Task
-- 17c2, ADR-473): a station worked from a board. One that only prints never
-- puts a ticket on the pass, and its tickets stay in the kitchen for good.
-- The one sent longest ago first, capped by order.
SELECT st.order_id, o.public_id
FROM station_tickets st
JOIN orders o ON o.id = st.order_id
WHERE st.venue_id = sqlc.arg(venue_id) AND st.status = 'fired' AND st.sent_at >= sqlc.arg(sent_since)
  AND st.station IN (
    SELECT p.station FROM station_tickets p
    WHERE p.venue_id = sqlc.arg(also_venue_id) AND p.status IN ('ready', 'collected') AND p.ready_at >= sqlc.arg(worked_since)
  )
GROUP BY st.order_id, o.public_id
ORDER BY MIN(st.sent_at), st.order_id
LIMIT sqlc.arg(max_orders);

-- name: WorkedStations :many
-- The stations that have put a ticket on the pass since a time: those
-- worked from a board (ADR-473). The pass's index is named (ADR-708):
-- SQLite took the board's, which gives the stations in order with no
-- sort, and read every ticket the venue was ever sent to find a week's.
SELECT DISTINCT station FROM station_tickets INDEXED BY station_tickets_pass
WHERE venue_id = sqlc.arg(venue_id) AND status IN ('ready', 'collected') AND ready_at >= sqlc.arg(worked_since);

-- The range reports (phase 10, Task 5a, ADR-118).

-- name: OrderEventsTouchingRange :many
--
-- The whole streams of the orders with any event in [from_at, to_at): a
-- refund in the range may be against a payment taken before it. An order's
-- events all fall between its opening and its last write (updated_at).
-- Searched by the last write, its index named (ADR-708): SQLite would take
-- the orders opened before the range's end, nearly every one.
SELECT e.order_id, e.seq, e.type, e.payload, e.actor_id, e.device_id, e.at, e.shift_id
FROM order_events e
JOIN orders o INDEXED BY orders_venue_updated ON o.id = e.order_id
WHERE o.venue_id = sqlc.arg(venue_id)
  AND o.updated_at >= sqlc.arg(from_at) AND o.opened_at < sqlc.arg(to_at)
ORDER BY e.order_id, e.seq;

-- name: FirstTradingDay :one
--
-- The venue's first trading day: its first shift's. Nothing is sold
-- outside a shift, so its sales begin there, and a day before it has no
-- sales to compare with (Phase 19 Task 17b, ADR-471). '' before the first.
SELECT CAST(COALESCE(MIN(trading_day), '') AS TEXT) AS first_day
FROM shifts
WHERE venue_id = sqlc.arg(venue_id);

-- name: OrdersTouchingRangeAt :many
--
-- The orders OrderEventsTouchingRange reads, each at its last event, and
-- none of their events: what a range holds its stored days against
-- (Phase 20 Task 14c2, ADR-566). Its WHERE is that query's, word for word,
-- and so is its index (ADR-708); a test holds the two to the same orders.
SELECT id, last_seq
FROM orders INDEXED BY orders_venue_updated
WHERE venue_id = sqlc.arg(venue_id)
  AND updated_at >= sqlc.arg(from_at) AND opened_at < sqlc.arg(to_at);

-- name: OrderEventsOfOrders :many
--
-- The whole streams of the venue's orders named in ids, a JSON array of
-- their IDs: the orders of a range its stored days do not hold.
SELECT e.order_id, e.seq, e.type, e.payload, e.actor_id, e.device_id, e.at, e.shift_id
FROM order_events e
JOIN orders o ON o.id = e.order_id
WHERE o.venue_id = sqlc.arg(venue_id)
  AND e.order_id IN (SELECT value FROM json_each(CAST(sqlc.arg(ids) AS TEXT)))
ORDER BY e.order_id, e.seq;

-- name: ReportDaysBetween :many
--
-- The stored days from from_day to to_day, as they were summed.
SELECT trading_day, summed_under, body
FROM report_days
WHERE venue_id = sqlc.arg(venue_id)
  AND trading_day >= sqlc.arg(from_day) AND trading_day <= sqlc.arg(to_day)
ORDER BY trading_day;

-- name: PutReportDay :exec
--
-- A day summed, over whatever was stored for it before, unless that was
-- summed later: two sums of one day finishing out of order leave the newer.
INSERT INTO report_days (venue_id, trading_day, summed_under, body, summed_at)
VALUES (sqlc.arg(venue_id), sqlc.arg(trading_day), sqlc.arg(summed_under), sqlc.arg(body), sqlc.arg(summed_at))
ON CONFLICT (venue_id, trading_day) DO UPDATE
SET summed_under = excluded.summed_under, body = excluded.body, summed_at = excluded.summed_at
WHERE excluded.summed_at >= report_days.summed_at;

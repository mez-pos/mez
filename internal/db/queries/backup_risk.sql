-- What no backup holds, counted from the last time one had everything
-- (ADR-557).

-- name: TradingDaysChangedSince :one
-- The trading days with a bill opened or changed after since. A bill from
-- before bills kept their trading day (migration 00059) counts by its
-- date.
SELECT count(DISTINCT CASE WHEN trading_day != '' THEN trading_day ELSE date(opened_at) END) AS days
FROM orders
WHERE venue_id = sqlc.arg(venue_id) AND updated_at > sqlc.arg(since);

-- name: InvoicesIssuedSince :one
-- The invoices issued after since.
SELECT count(*) AS invoices
FROM invoices
WHERE venue_id = sqlc.arg(venue_id) AND issued_at > sqlc.arg(since);

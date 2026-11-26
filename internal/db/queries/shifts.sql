-- Shifts, their drawer counts and their events (phase 09, Task 1a). Written
-- only by internal/service/shift, each change in one transaction.

-- name: CreateShift :one
INSERT INTO shifts (public_id, venue_id, status, trading_day, opened_by, opened_at)
VALUES (?, ?, 'open', ?, ?, ?)
RETURNING id;

-- name: OpenShiftForVenue :one
SELECT id, public_id, venue_id, status, trading_day, opened_by, opened_at, closed_by, closed_at
FROM shifts
WHERE venue_id = ? AND status = 'open';

-- name: ShiftByID :one
SELECT id, public_id, venue_id, status, trading_day, opened_by, opened_at, closed_by, closed_at
FROM shifts
WHERE id = ?;

-- name: CloseShift :execrows
UPDATE shifts
SET status = 'closed', closed_by = sqlc.arg(closed_by), closed_at = sqlc.arg(closed_at)
WHERE id = sqlc.arg(id) AND status = 'open';

-- name: CreateDrawerCount :exec
INSERT INTO drawer_counts (shift_id, kind, denominations, total, counted_by, counted_at, expected, variance, threshold)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: DrawerCountsForShift :many
SELECT kind, denominations, total, counted_by, counted_at, expected, variance, threshold
FROM drawer_counts
WHERE shift_id = ?
ORDER BY id;

-- name: AppendShiftEvent :one
INSERT INTO shift_events (shift_id, type, amount, reason, actor_id, authorised_by, device_id, idempotency_key, at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: ShiftEvents :many
SELECT id, type, amount, reason, actor_id, authorised_by, device_id, at
FROM shift_events
WHERE shift_id = ?
ORDER BY id;

-- name: ShiftEventByKey :one
SELECT id, type, amount, reason, actor_id, authorised_by, device_id, at
FROM shift_events
WHERE shift_id = ? AND idempotency_key = ? AND idempotency_key != '';

-- name: OpenShiftIDForVenue :one
-- The shift an order event is recorded in, read inside the appending
-- transaction so a close cannot slip between the read and the write. A
-- shift whose drawer is counted takes nothing more (ADR-095).
SELECT id FROM shifts
WHERE venue_id = ? AND status = 'open'
  AND NOT EXISTS (SELECT 1 FROM drawer_counts WHERE drawer_counts.shift_id = shifts.id AND kind = 'closing');

-- name: OpenShiftCounted :one
-- Whether the venue's open shift has its closing count, in one statement,
-- for a kitchen board that says why nothing comes (EK-8, ADR-594): no row
-- is no shift open, 1 a shift being closed that takes nothing more
-- (ADR-095), 0 one taking orders, as shiftFor's two reads decide it.
SELECT CAST(EXISTS (
    SELECT 1 FROM drawer_counts WHERE drawer_counts.shift_id = shifts.id AND kind = 'closing'
) AS INTEGER) AS counted
FROM shifts
WHERE venue_id = ? AND status = 'open';

-- name: ShiftOfOrderEvents :many
-- Which shift each of an order's events was recorded in, by seq.
SELECT seq, shift_id FROM order_events WHERE order_id = ? ORDER BY seq;

-- name: OrderEventsTouchingShift :many
-- The whole streams of the orders with any event in a shift: a refund in
-- it may be against a tender taken in an earlier one.
SELECT order_id, seq, type, payload, actor_id, device_id, at, shift_id
FROM order_events
WHERE order_id IN (SELECT DISTINCT e.order_id FROM order_events e WHERE e.shift_id = sqlc.arg(shift_id))
ORDER BY order_id, seq;

-- name: OrderEventsDocumentedBetween :many
-- The whole streams of a venue's orders with an invoice or a credit note
-- issued in a window, whatever shift issued it: a month's tax register
-- (Phase 20 Task 48c, ADR-672). The columns are OrderEventsTouchingShift's.
SELECT order_id, seq, type, payload, actor_id, device_id, at, shift_id
FROM order_events
WHERE order_id IN (
    SELECT DISTINCT d.order_id
    FROM order_events d
    JOIN orders o ON o.id = d.order_id
    WHERE o.venue_id = sqlc.arg(venue_id)
      AND d.type IN ('invoice.issued', 'credit_note.issued')
      AND d.at >= sqlc.arg(from_at) AND d.at < sqlc.arg(to_at))
ORDER BY order_id, seq;

-- name: CreateVarianceReason :exec
INSERT INTO variance_reasons (shift_id, reason, explained_by, explained_at)
VALUES (?, ?, ?, ?);

-- name: VarianceReason :one
SELECT shift_id, reason, explained_by, explained_at
FROM variance_reasons
WHERE shift_id = ?;

-- name: CreateTipPool :exec
INSERT INTO tip_pools (shift_id, rule, total, body, pooled_by, pooled_at)
VALUES (?, ?, ?, ?, ?, ?);

-- name: TipPool :one
SELECT shift_id, rule, total, body, pooled_by, pooled_at
FROM tip_pools
WHERE shift_id = ?;

-- name: StaffRolesForVenue :many
-- Everyone who has worked at the venue with their role's name: a tip pool
-- weighs each by their role.
SELECT s.id, s.public_id, s.name, r.name AS role_name
FROM staff s
JOIN roles r ON r.id = s.role_id
WHERE s.venue_id = ?
ORDER BY s.id;

-- name: CreateExport :exec
INSERT INTO exports (shift_id, kind, filename, body, created_at)
VALUES (?, ?, ?, ?, ?);

-- name: ExportsForShift :many
SELECT id, kind, filename, length(body) AS size, created_at
FROM exports
WHERE shift_id = ?
ORDER BY id;

-- name: ExportByID :one
SELECT e.id, e.shift_id, e.kind, e.filename, e.body, e.created_at, s.venue_id
FROM exports e
JOIN shifts s ON s.id = e.shift_id
WHERE e.id = ?;

-- name: AddShiftCash :exec
-- A cash event's effect on its shift's drawer, added to the running figures
-- (ADR-378). The first event makes the row.
INSERT INTO shift_cash (shift_id, currency, taken_minor, voided_minor, refunded_minor, updated_at)
VALUES (sqlc.arg(shift_id), sqlc.arg(currency), sqlc.arg(taken_minor), sqlc.arg(voided_minor), sqlc.arg(refunded_minor), sqlc.arg(updated_at))
ON CONFLICT (shift_id) DO UPDATE SET
    taken_minor    = taken_minor + excluded.taken_minor,
    voided_minor   = voided_minor + excluded.voided_minor,
    refunded_minor = refunded_minor + excluded.refunded_minor,
    updated_at     = excluded.updated_at;

-- name: ShiftCash :one
-- The running cash figures of a shift, if any cash event has touched it.
SELECT shift_id, currency, taken_minor, voided_minor, refunded_minor, updated_at
FROM shift_cash
WHERE shift_id = ?;

-- name: OpenShiftStanding :one
-- The venue's open shift as the dashboard says it (EB-6, ADR-612): its
-- day, who opened it and when, by the name they have now, and whether its
-- drawer has had the closing count, so it takes nothing more and waits to
-- be closed (ADR-095). No row is no shift open.
SELECT s.trading_day, s.opened_by, s.opened_at,
       CAST(COALESCE((SELECT name FROM staff WHERE staff.id = s.opened_by AND staff.venue_id = s.venue_id), '') AS TEXT) AS opened_by_name,
       CAST(EXISTS (
           SELECT 1 FROM drawer_counts WHERE drawer_counts.shift_id = s.id AND kind = 'closing'
       ) AS INTEGER) AS counted
FROM shifts s
WHERE s.venue_id = ? AND s.status = 'open';

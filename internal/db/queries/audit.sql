-- The audit trail (phase 10, Task 4c, ADR-117): corrections read straight
-- from the order events. staff_id 0 is anyone; otherwise it matches the
-- person who did it or the person who authorised it. A payment is one only
-- when a manager let its tip through over the venue's ceiling (ADR-261).

-- name: AuditEvents :many
--
-- Newest first, a page at a time: before_id is the last id of the page
-- before, or 0 for the first page.
SELECT e.id, e.order_id, o.public_id AS order_public_id, e.seq, e.type, e.payload, e.actor_id, e.at
FROM order_events e
JOIN orders o ON o.id = e.order_id
WHERE o.venue_id = sqlc.arg(venue_id)
  AND (e.type IN ('line.voided', 'line.comped', 'discount.applied', 'refund.issued', 'payment.voided', 'order.reopened')
       OR (e.type = 'payment.tendered' AND COALESCE(json_extract(e.payload, '$.authorised_by'), 0) <> 0))
  AND e.at >= sqlc.arg(from_at) AND e.at < sqlc.arg(to_at)
  AND (sqlc.arg(kind) = '' OR e.type = sqlc.arg(kind))
  -- A line removed because it was entered in error is a kind of its own, as
  -- the Z-report counts it (ADR-679): 1 asks for those voids alone, 2 for
  -- every other void, 0 for both.
  AND (CAST(sqlc.arg(removed) AS INTEGER) = 0
       OR (CAST(sqlc.arg(removed) AS INTEGER) = 1 AND COALESCE(json_extract(e.payload, '$.reason_code'), '') = 'entered_in_error')
       OR (CAST(sqlc.arg(removed) AS INTEGER) = 2 AND COALESCE(json_extract(e.payload, '$.reason_code'), '') <> 'entered_in_error'))
  AND (sqlc.arg(staff_id) = 0 OR e.actor_id = sqlc.arg(staff_id)
       OR json_extract(e.payload, '$.authorised_by') = sqlc.arg(staff_id))
  AND (sqlc.arg(before_id) = 0 OR e.id < sqlc.arg(before_id))
ORDER BY e.id DESC
LIMIT sqlc.arg(max_rows);

-- name: AuditCounts :many
--
-- How many of each type the same filter finds, over every page, and of
-- the voids how many were lines removed because they were entered in error
-- (ADR-679).
SELECT e.type, COUNT(*) AS n,
       CAST(SUM(CASE WHEN e.type = 'line.voided' AND COALESCE(json_extract(e.payload, '$.reason_code'), '') = 'entered_in_error'
                     THEN 1 ELSE 0 END) AS INTEGER) AS removed
FROM order_events e
JOIN orders o ON o.id = e.order_id
WHERE o.venue_id = sqlc.arg(venue_id)
  AND (e.type IN ('line.voided', 'line.comped', 'discount.applied', 'refund.issued', 'payment.voided', 'order.reopened')
       OR (e.type = 'payment.tendered' AND COALESCE(json_extract(e.payload, '$.authorised_by'), 0) <> 0))
  AND e.at >= sqlc.arg(from_at) AND e.at < sqlc.arg(to_at)
  AND (sqlc.arg(staff_id) = 0 OR e.actor_id = sqlc.arg(staff_id)
       OR json_extract(e.payload, '$.authorised_by') = sqlc.arg(staff_id))
GROUP BY e.type;

-- The buyers the till remembers (ADR-642): what the invoices to registered
-- buyers already say, kept where "Bill to" can find it.

-- name: RememberBuyer :exec
--
-- The buyer an invoice was just issued to, over whatever the venue had for
-- that registration: the name and address are as last invoiced. It runs in
-- the transaction that issues the invoice.
INSERT INTO buyers (venue_id, registration, name, address, invoiced_at)
VALUES (sqlc.arg(venue_id), sqlc.arg(registration), sqlc.arg(name), sqlc.arg(address), sqlc.arg(invoiced_at))
ON CONFLICT (venue_id, registration) DO UPDATE
SET name = excluded.name, address = excluded.address, invoiced_at = excluded.invoiced_at;

-- name: BuyersStartingWith :many
--
-- The venue's buyers whose registration starts with one thing or whose name
-- starts with another, the most lately invoiced first. A start is compared
-- as text, character for character, never as a pattern: what a cashier
-- typed has no wildcards. The name is compared with a to z in either case.
-- An empty start matches nothing, so neither alone can list everyone.
SELECT registration, name, address
FROM buyers
WHERE venue_id = sqlc.arg(venue_id)
  AND (
    (length(CAST(sqlc.arg(registration_start) AS TEXT)) > 0
      AND substr(registration, 1, length(CAST(sqlc.arg(registration_start) AS TEXT))) = CAST(sqlc.arg(registration_start) AS TEXT))
    OR (length(CAST(sqlc.arg(name_start) AS TEXT)) > 0
      AND lower(substr(name, 1, length(CAST(sqlc.arg(name_start) AS TEXT)))) = lower(CAST(sqlc.arg(name_start) AS TEXT)))
  )
ORDER BY invoiced_at DESC, registration
LIMIT sqlc.arg(most);

-- name: ForgetBuyer :execrows
--
-- Takes a buyer out of what the till offers. The invoices issued to them
-- are untouched.
DELETE FROM buyers
WHERE venue_id = sqlc.arg(venue_id) AND registration = sqlc.arg(registration);

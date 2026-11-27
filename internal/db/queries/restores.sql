-- name: CreateRestore :one
INSERT INTO restores (
    venue_id, restored_at, generation, backup_written_at,
    invoice_series_was, invoice_prefix_was, invoice_last_no,
    credit_series_was, credit_prefix_was, credit_last_no,
    invoice_series, invoice_prefix, credit_series, credit_prefix,
    template_was, template
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: RestoresForVenue :many
SELECT id, restored_at, generation, backup_written_at,
       invoice_series_was, invoice_prefix_was, invoice_last_no,
       credit_series_was, credit_prefix_was, credit_last_no,
       invoice_series, invoice_prefix, credit_series, credit_prefix,
       template_was, template, read_at
FROM restores
WHERE venue_id = ?
ORDER BY restored_at DESC, id DESC;

-- name: SeriesCodeUsed :one
-- A series code a venue has counted in, in any year: a new series after a
-- restore takes one it never has (ADR-688).
SELECT EXISTS (SELECT 1 FROM invoice_series WHERE venue_id = ? AND series = ?);

-- name: InvoiceStemUsed :one
-- Whether an invoice already issued at the venue begins with stem, in any
-- case: a new series' numbers must not (ADR-688).
SELECT EXISTS (
    SELECT 1 FROM invoices
    WHERE venue_id = sqlc.arg(venue_id)
      AND upper(substr(invoice_no, 1, length(CAST(sqlc.arg(stem) AS TEXT)))) = upper(CAST(sqlc.arg(stem) AS TEXT))
);

-- name: CreditStemUsed :one
-- The same of credit notes.
SELECT EXISTS (
    SELECT 1 FROM credit_notes
    WHERE venue_id = sqlc.arg(venue_id)
      AND upper(substr(credit_no, 1, length(CAST(sqlc.arg(stem) AS TEXT)))) = upper(CAST(sqlc.arg(stem) AS TEXT))
);

-- name: LastInvoiceNoInSeries :one
SELECT invoice_no
FROM invoices
WHERE venue_id = ? AND series = ?
ORDER BY fy_start DESC, seq DESC
LIMIT 1;

-- name: LastCreditNoInSeries :one
SELECT credit_no
FROM credit_notes
WHERE venue_id = ? AND series = ?
ORDER BY fy_start DESC, seq DESC
LIMIT 1;

-- name: MarkRestoreRead :execrows
-- Someone at the venue has read that it was restored (42a2b): the first
-- reading stands, and a second is no change.
UPDATE restores
SET read_at = COALESCE(read_at, sqlc.arg(read_at))
WHERE id = sqlc.arg(id) AND venue_id = sqlc.arg(venue_id);

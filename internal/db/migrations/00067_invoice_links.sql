-- +goose Up
-- An invoice's e-bill link (Phase 19 Task 15d1, ADR-460): twenty random hex
-- digits that open its receipt on a guest's phone at /order/r/<link>, with
-- no table code. Made with the invoice, in the transaction that issues it
-- (invoice.NewLink); every invoice from before is given one here, so a
-- reprint of last week's bill can carry its e-bill too.
--
-- NULL is allowed by the column so it can be added to a table with rows;
-- nothing writes one, and the CHECK holds every link to its shape.
ALTER TABLE invoices ADD COLUMN link TEXT
    CHECK (link IS NULL OR (length(link) = 20 AND link NOT GLOB '*[^0-9a-f]*'));

-- The register is never edited (invoices_no_update, 00002). The backfill
-- is the one write that guard is lifted for: it adds a link and changes no
-- number, order, series or date, and the guard is back, as it was, before
-- the migration's transaction commits.
DROP TRIGGER invoices_no_update;

UPDATE invoices SET link = lower(hex(randomblob(10))) WHERE link IS NULL;

-- +goose StatementBegin
CREATE TRIGGER invoices_no_update BEFORE UPDATE ON invoices
BEGIN
    SELECT RAISE(ABORT, 'invoices are never edited');
END;
-- +goose StatementEnd

CREATE UNIQUE INDEX invoices_link ON invoices (link);

-- +goose Down
DROP INDEX invoices_link;
ALTER TABLE invoices DROP COLUMN link;

-- +goose Up
-- A marker, with no schema change of its own (ADR-552, 2): from this
-- version a document's seller may carry the venue's address, phone and
-- email (Phase 20 Task 28a, ADR-601), in the prices of `bill.printed` and
-- `invoice.issued` and on `credit_note.issued`. An older mez would read
-- such an invoice without them and print its duplicate without the
-- supplier's address a tax invoice carries, so it refuses this database
-- rather than reprint one short. The settings they come from
-- (`venue.address`, `venue.phone`, `venue.email`) are rows of
-- `settings`, which needs no change.
SELECT 1;

-- +goose Down
SELECT 1;

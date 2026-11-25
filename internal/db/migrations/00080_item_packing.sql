-- +goose Up
-- A dish's packing (Phase 20 Task 35b2a, ADR-627, ADR-628).
--
-- packing is what the dish's packing costs, for one, in the venue's minor
-- units: nothing unless the owner sets it. A line copies it as it is rung,
-- and it is in the line's price only while the order is takeaway or
-- delivery, as a takeaway price.
--
-- This migration is also the marker an older mez is refused by (ADR-552,
-- ADR-627, 7): one that does not know a line's packing would price a packed
-- takeaway line without it.

ALTER TABLE items ADD COLUMN packing INTEGER NOT NULL DEFAULT 0
    CHECK (typeof(packing) = 'integer' AND packing >= 0);

-- +goose Down
ALTER TABLE items DROP COLUMN packing;

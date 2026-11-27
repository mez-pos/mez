-- +goose Up
-- A tax class can say its prices include tax (Phase 20 Task 50b2,
-- ADR-683 and ADR-684): goods sold at a printed MRP in a venue that adds
-- tax on top. A line rung from such a class carries `price_includes_tax`,
-- and the bill backs the tax out of that line alone. An older mez knows
-- nothing of it: it would add the tax on top of the bottle's MRP, and the
-- bill and its invoice would disagree. This column is the first a build
-- that writes such a line adds, so an older one refuses this database
-- rather than misread one (ADR-552, 2). Every class there is stays as it
-- prices now.

ALTER TABLE tax_classes ADD COLUMN includes_tax BOOLEAN NOT NULL DEFAULT 0
    CHECK (includes_tax IN (0, 1));

-- +goose Down
-- Lines already rung keep their word in their events: a database taken down
-- past this, by hand, would be read by an older mez with the tax added on
-- top of those lines. `mez go-back` restores a copy instead, and never runs
-- this.
ALTER TABLE tax_classes DROP COLUMN includes_tax;

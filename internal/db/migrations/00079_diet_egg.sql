-- +goose Up
-- Egg, a fourth dietary mark (Phase 20 Task 33, ADR-623): a dish with egg and
-- no meat or fish, which Indian menus mark apart from veg and non-veg. Every
-- existing item keeps its mark; none is egg until the owner says.
--
-- SQLite cannot change a CHECK, and items is referred to by two tables with
-- ON DELETE CASCADE, so rather than build the table again with foreign keys
-- off (00058), the column alone is swapped: a new one under the wider CHECK,
-- the marks copied in, the old one dropped and the new one given its name. A
-- column may be dropped while only its own CHECK names it, as diet's is; it
-- is in no index, trigger or view. It all runs in goose's transaction, and
-- the column is last in the table after it, which no query depends on (none
-- reads items with *).
ALTER TABLE items ADD COLUMN diet_marks TEXT NOT NULL DEFAULT ''
    CHECK (diet_marks IN ('', 'veg', 'non_veg', 'egg', 'vegan'));
UPDATE items SET diet_marks = diet;
ALTER TABLE items DROP COLUMN diet;
ALTER TABLE items RENAME COLUMN diet_marks TO diet;

-- +goose Down
-- Back to three marks, for a developer: startup only goes up. An egg dish is
-- kept as non-veg, as FSSAI counts egg, so a guest choosing for a vegetarian
-- is never shown it as veg or with no mark.
ALTER TABLE items ADD COLUMN diet_marks TEXT NOT NULL DEFAULT ''
    CHECK (diet_marks IN ('', 'veg', 'non_veg', 'vegan'));
UPDATE items SET diet_marks = CASE diet WHEN 'egg' THEN 'non_veg' ELSE diet END;
ALTER TABLE items DROP COLUMN diet;
ALTER TABLE items RENAME COLUMN diet_marks TO diet;

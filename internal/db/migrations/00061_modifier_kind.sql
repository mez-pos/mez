-- +goose Up
-- A modifier's kind (Phase 19 Task 13b1): what the kitchen must not miss. A
-- choice ("Extra chutney", "Oat milk") is how the dish is made; a removal
-- ("No onion") takes something out of it; an allergy ("Nut allergy") says
-- what must not touch it. The kitchen's card draws a removal and an allergy
-- in red with a glyph, and the KOT prints them apart, from this and never
-- from the words. Every existing modifier is a choice.

ALTER TABLE modifiers ADD COLUMN kind TEXT NOT NULL DEFAULT 'choice'
    CHECK (kind IN ('choice', 'removal', 'allergy'));

-- +goose Down
ALTER TABLE modifiers DROP COLUMN kind;

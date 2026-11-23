-- +goose Up
-- What a guest wrote on a round (Phase 20 Task 27, EG-2, ADR-600): a note
-- on some of its dishes and one on the order, kept with the round while it
-- waits to be accepted or paid for, so the ticket it reaches carries them
-- as a waiter's typed notes are carried. A JSON object, {"lines": [...],
-- "order": "..."}, the lines by their place in the round and "" for a dish
-- with none; '' for a round with no note, every round from before among
-- them.
ALTER TABLE guest_rounds ADD COLUMN notes TEXT NOT NULL DEFAULT ''
    CHECK (notes = '' OR json_valid(notes));

-- +goose Down
ALTER TABLE guest_rounds DROP COLUMN notes;

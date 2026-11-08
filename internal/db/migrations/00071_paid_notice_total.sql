-- +goose Up
-- What the bill came to when the guest said "I have paid" (Phase 19 Task
-- 23b2b, ADR-511). The notice already keeps what was left to pay; with the
-- bill's total beside it, "staff have been told" holds for the bill told of
-- and no other. Told 60.00 of a 60.00 bill, then a second 60.00 coffee
-- added and the first 60.00 recorded, the bill owes 60.00 again: the same
-- figure, of another bill, and the guest said nothing of the second coffee.
--
-- NULL for a notice from before, which is compared by what was left alone,
-- as it was.
ALTER TABLE paid_notices ADD COLUMN total_minor INTEGER
    CHECK (total_minor IS NULL OR (typeof(total_minor) = 'integer' AND total_minor > 0));

-- +goose Down
ALTER TABLE paid_notices DROP COLUMN total_minor;

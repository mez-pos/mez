-- +goose Up
-- What a job says of itself when it prints later than it was queued, or
-- again (Phase 20 Task 25c2, EK-7, ADR-591). A job's bytes are fixed when it
-- is queued (ADR-080), so the queue adds to them as it sends:
--
-- head_end is where a kitchen ticket's head ends in its bytes: one printed
-- well after it was sent says so there, under its head. NULL for a job that
-- is not a kitchen ticket, and for every job from before.
--
-- maybe_printed is 1 for a job put back after a send whose end nothing
-- recorded (the server stopped mid-send, a stuck send swept): its bytes may
-- have reached the printer, so it prints again headed REPEAT. 0 for every
-- job from before.
ALTER TABLE print_jobs ADD COLUMN head_end INTEGER
    CHECK (head_end IS NULL OR (typeof(head_end) = 'integer' AND head_end > 0 AND head_end <= length(payload)));
ALTER TABLE print_jobs ADD COLUMN maybe_printed INTEGER NOT NULL DEFAULT 0
    CHECK (maybe_printed IN (0, 1));

-- +goose Down
ALTER TABLE print_jobs DROP COLUMN maybe_printed;
ALTER TABLE print_jobs DROP COLUMN head_end;

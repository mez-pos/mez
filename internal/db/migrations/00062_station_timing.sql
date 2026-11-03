-- +goose Up
-- A station's own minutes (Phase 19 Task 13c1): its tickets are Waiting from
-- warn_minutes after they were sent and Late from late_minutes, on the
-- kitchen's board. A coffee is late long before a biryani is, so each
-- station keeps its own, set on the back office's stations card. Every
-- station starts as a kitchen's, 8 and 15; the station coded "bar" (the
-- demo's, and a setup's) as a bar's, 3 and 6. The venue's
-- terminal.ticket_late_minutes stays the order screen's.

ALTER TABLE stations ADD COLUMN warn_minutes INTEGER NOT NULL DEFAULT 8
    CHECK (typeof(warn_minutes) = 'integer' AND warn_minutes >= 1);
ALTER TABLE stations ADD COLUMN late_minutes INTEGER NOT NULL DEFAULT 15
    CHECK (typeof(late_minutes) = 'integer' AND late_minutes > warn_minutes AND late_minutes <= 240);

UPDATE stations SET warn_minutes = 3, late_minutes = 6 WHERE code = 'bar';

-- +goose Down
ALTER TABLE stations DROP COLUMN late_minutes;
ALTER TABLE stations DROP COLUMN warn_minutes;

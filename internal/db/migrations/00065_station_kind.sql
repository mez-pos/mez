-- +goose Up
-- A station's kind (Phase 19 Task 14b2b1, ADR-453): prep, where items are
-- made and tickets are sent, or expo, which makes nothing and sees every
-- station's tickets, calling a table's food from all of them and serving it
-- from the pass (ADR-452). Every station from before is a prep station. The
-- kind is chosen when the station is made and never changes, as its code:
-- a prep station with items cannot become one that makes nothing.
ALTER TABLE stations ADD COLUMN kind TEXT NOT NULL DEFAULT 'prep'
    CHECK (kind IN ('prep', 'expo'));

-- The expo's board reads every station's tickets in the kitchen, and on the
-- pass since a time; the board index is by station first. Ready rows stay
-- for good when nobody serves them, so the pass is read by when it was
-- put there.
CREATE INDEX station_tickets_pass ON station_tickets (venue_id, status, ready_at);

-- +goose Down
DROP INDEX station_tickets_pass;
ALTER TABLE stations DROP COLUMN kind;

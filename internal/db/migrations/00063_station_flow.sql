-- +goose Up
-- How a station's tickets move (Phase 19 Task 14b1, ADR-451), kept on the
-- station beside its minutes, not on each screen (KDS-20): a screen moved
-- from the bar to the kitchen no longer takes the bar's way with it.
--
-- skip_preparing: a new ticket's one button is Ready, not Start; a drink
-- made in thirty seconds has no Preparing (KDS-17). The station coded
-- "bar" starts with it on, as its minutes start as a bar's.
--
-- ready_when_done: the tap on a ticket's last dish (ADR-449) puts the ticket
-- on the pass, in the same command. Off everywhere to start with: a cook
-- who taps dishes only now and then would see tickets leave the board.

ALTER TABLE stations ADD COLUMN skip_preparing BOOLEAN NOT NULL DEFAULT 0
    CHECK (skip_preparing IN (0, 1));
ALTER TABLE stations ADD COLUMN ready_when_done BOOLEAN NOT NULL DEFAULT 0
    CHECK (ready_when_done IN (0, 1));

UPDATE stations SET skip_preparing = 1 WHERE code = 'bar';

-- +goose Down
ALTER TABLE stations DROP COLUMN ready_when_done;
ALTER TABLE stations DROP COLUMN skip_preparing;

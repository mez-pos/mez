-- +goose Up
-- A device's lock can be cleared (Phase 20 Task 30c, EO-8, ADR-610).
--
-- Twenty wrong PINs on one device, whoever's, lock it for fifteen minutes
-- (ADR-260). The lock is not stored: each sign-in counts the device's
-- latest failures in sign_in_attempts. Nothing reset that count, not even
-- a success, so a locked till waited out its fifteen minutes whoever could
-- vouch for it. lock_cleared_at is when someone who manages devices, or
-- `mez unlock` at the machine, last cleared it: the failures before it no
-- longer count. NULL when it never has been.

ALTER TABLE devices ADD COLUMN lock_cleared_at TIMESTAMP
    CHECK (lock_cleared_at IS NULL OR lock_cleared_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00');

-- +goose Down
ALTER TABLE devices DROP COLUMN lock_cleared_at;

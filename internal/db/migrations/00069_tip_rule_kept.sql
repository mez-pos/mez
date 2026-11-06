-- +goose Up
-- A fourth tip rule, kept (Phase 19 Task 18c2, ADR-481): each keeps the tips
-- on their own payments. SQLite cannot change a CHECK, so the table is made
-- again with the rule allowed and its rows copied over, and its two triggers
-- are made again: a pool is still recorded once and never changed. Nothing
-- references tip_pools, so it can be dropped and renamed in place.

CREATE TABLE tip_pools_next (
    shift_id  INTEGER PRIMARY KEY REFERENCES shifts (id) ON DELETE RESTRICT,
    rule      TEXT    NOT NULL,
    total     INTEGER NOT NULL,
    body      TEXT    NOT NULL,
    pooled_by INTEGER NOT NULL,
    pooled_at TIMESTAMP NOT NULL,

    CHECK (rule IN ('even', 'hours', 'role_weight', 'kept')),
    CHECK (typeof(total) = 'integer' AND total >= 0),
    CHECK (json_valid(body) AND json_type(body) = 'object'),
    CHECK (typeof(pooled_by) = 'integer' AND pooled_by >= 1),
    CHECK (pooled_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00')
) WITHOUT ROWID;

INSERT INTO tip_pools_next (shift_id, rule, total, body, pooled_by, pooled_at)
SELECT shift_id, rule, total, body, pooled_by, pooled_at FROM tip_pools;

DROP TRIGGER tip_pools_no_delete;
DROP TRIGGER tip_pools_no_update;
DROP TABLE tip_pools;
ALTER TABLE tip_pools_next RENAME TO tip_pools;

-- +goose StatementBegin
CREATE TRIGGER tip_pools_no_update BEFORE UPDATE ON tip_pools
BEGIN
    SELECT RAISE(ABORT, 'a tip pool is recorded once and never changed');
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER tip_pools_no_delete BEFORE DELETE ON tip_pools
BEGIN
    SELECT RAISE(ABORT, 'a tip pool is recorded once and never changed');
END;
-- +goose StatementEnd

-- +goose Down
-- Back to three rules. A pool kept by whoever took them fails the old
-- CHECK and stops the way down: it cannot be undone without losing it.
CREATE TABLE tip_pools_prev (
    shift_id  INTEGER PRIMARY KEY REFERENCES shifts (id) ON DELETE RESTRICT,
    rule      TEXT    NOT NULL,
    total     INTEGER NOT NULL,
    body      TEXT    NOT NULL,
    pooled_by INTEGER NOT NULL,
    pooled_at TIMESTAMP NOT NULL,

    CHECK (rule IN ('even', 'hours', 'role_weight')),
    CHECK (typeof(total) = 'integer' AND total >= 0),
    CHECK (json_valid(body) AND json_type(body) = 'object'),
    CHECK (typeof(pooled_by) = 'integer' AND pooled_by >= 1),
    CHECK (pooled_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00')
) WITHOUT ROWID;

INSERT INTO tip_pools_prev (shift_id, rule, total, body, pooled_by, pooled_at)
SELECT shift_id, rule, total, body, pooled_by, pooled_at FROM tip_pools;

DROP TRIGGER tip_pools_no_delete;
DROP TRIGGER tip_pools_no_update;
DROP TABLE tip_pools;
ALTER TABLE tip_pools_prev RENAME TO tip_pools;

-- +goose StatementBegin
CREATE TRIGGER tip_pools_no_update BEFORE UPDATE ON tip_pools
BEGIN
    SELECT RAISE(ABORT, 'a tip pool is recorded once and never changed');
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER tip_pools_no_delete BEFORE DELETE ON tip_pools
BEGIN
    SELECT RAISE(ABORT, 'a tip pool is recorded once and never changed');
END;
-- +goose StatementEnd

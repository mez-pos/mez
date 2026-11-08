-- +goose Up
-- A print job let go (Phase 19 Task 23b1, ADR-508): cancelled, beside done,
-- failed and dead. A person's Cancel made a job dead, and a dead job is what
-- the till's "Not printed" counts, so a cancelled receipt, or a test page of
-- a printer the setup wizard retired, stayed an alarm nobody could clear
-- (SET-14). A cancelled job is not printed and asks nobody for anything.
--
-- SQLite cannot change a CHECK, so the table is built again, its columns in
-- the order they had (station last, as 00009 added it). Nothing refers to
-- it. Two kinds of row change on the way: a job a person cancelled ("cancelled
-- by ...", dead until now), and a test page that never printed on a printer
-- since retired, which is what the wizard left behind.
CREATE TABLE print_jobs_new (
    id              INTEGER PRIMARY KEY,
    venue_id        INTEGER NOT NULL REFERENCES venues (id) ON DELETE CASCADE,
    printer_id      INTEGER REFERENCES printers (id),
    kind            TEXT    NOT NULL,
    label           TEXT    NOT NULL,
    payload         BLOB    NOT NULL,
    state           TEXT    NOT NULL,
    attempts        INTEGER NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMP NOT NULL,
    last_error      TEXT    NOT NULL DEFAULT '',
    order_id        INTEGER REFERENCES orders (id),
    event_seq       INTEGER,
    created_at      TIMESTAMP NOT NULL,
    updated_at      TIMESTAMP NOT NULL,
    done_at         TIMESTAMP,
    station         TEXT    NOT NULL DEFAULT '',

    CHECK (kind IN ('receipt', 'kitchen', 'z_report', 'test')),
    CHECK (state IN ('queued', 'printing', 'done', 'failed', 'dead', 'cancelled')),
    CHECK (length(payload) > 0),
    CHECK (attempts >= 0),
    CHECK ((order_id IS NULL) = (event_seq IS NULL)),
    CHECK ((state = 'done') = (done_at IS NOT NULL)),
    CHECK (next_attempt_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00'),
    CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00'),
    CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00'),
    CHECK (done_at IS NULL OR done_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00')
);

INSERT INTO print_jobs_new (id, venue_id, printer_id, kind, label, payload, state, attempts, next_attempt_at,
                            last_error, order_id, event_seq, created_at, updated_at, done_at, station)
SELECT j.id, j.venue_id, j.printer_id, j.kind, j.label, j.payload,
       CASE
           WHEN j.state = 'dead' AND j.last_error LIKE 'cancelled by %' THEN 'cancelled'
           WHEN j.kind = 'test' AND j.state IN ('queued', 'failed', 'dead')
                AND EXISTS (SELECT 1 FROM printers p WHERE p.id = j.printer_id AND p.active = 0) THEN 'cancelled'
           ELSE j.state
       END,
       j.attempts, j.next_attempt_at,
       CASE
           WHEN j.state = 'dead' AND j.last_error LIKE 'cancelled by %' THEN j.last_error
           WHEN j.kind = 'test' AND j.state IN ('queued', 'failed', 'dead')
                AND EXISTS (SELECT 1 FROM printers p WHERE p.id = j.printer_id AND p.active = 0) THEN 'the printer was retired'
           ELSE j.last_error
       END,
       j.order_id, j.event_seq, j.created_at, j.updated_at, j.done_at, j.station
FROM print_jobs j;

DROP INDEX print_jobs_pending;
DROP INDEX print_jobs_venue;
DROP TABLE print_jobs;
ALTER TABLE print_jobs_new RENAME TO print_jobs;
-- The worker's read: the oldest unfinished job per printer.
CREATE INDEX print_jobs_pending ON print_jobs (printer_id, state, id);
-- The screen's read: a venue's jobs, newest first.
CREATE INDEX print_jobs_venue ON print_jobs (venue_id, id);

-- +goose Down
-- A cancelled job goes back to dead, as a cancel left it before this: the
-- table before this one knows no state for a job let go.
CREATE TABLE print_jobs_old (
    id              INTEGER PRIMARY KEY,
    venue_id        INTEGER NOT NULL REFERENCES venues (id) ON DELETE CASCADE,
    printer_id      INTEGER REFERENCES printers (id),
    kind            TEXT    NOT NULL,
    label           TEXT    NOT NULL,
    payload         BLOB    NOT NULL,
    state           TEXT    NOT NULL,
    attempts        INTEGER NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMP NOT NULL,
    last_error      TEXT    NOT NULL DEFAULT '',
    order_id        INTEGER REFERENCES orders (id),
    event_seq       INTEGER,
    created_at      TIMESTAMP NOT NULL,
    updated_at      TIMESTAMP NOT NULL,
    done_at         TIMESTAMP,
    station         TEXT    NOT NULL DEFAULT '',

    CHECK (kind IN ('receipt', 'kitchen', 'z_report', 'test')),
    CHECK (state IN ('queued', 'printing', 'done', 'failed', 'dead')),
    CHECK (length(payload) > 0),
    CHECK (attempts >= 0),
    CHECK ((order_id IS NULL) = (event_seq IS NULL)),
    CHECK ((state = 'done') = (done_at IS NOT NULL)),
    CHECK (next_attempt_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00'),
    CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00'),
    CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00'),
    CHECK (done_at IS NULL OR done_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00')
);

INSERT INTO print_jobs_old (id, venue_id, printer_id, kind, label, payload, state, attempts, next_attempt_at,
                            last_error, order_id, event_seq, created_at, updated_at, done_at, station)
SELECT id, venue_id, printer_id, kind, label, payload, CASE state WHEN 'cancelled' THEN 'dead' ELSE state END,
       attempts, next_attempt_at, last_error, order_id, event_seq, created_at, updated_at, done_at, station
FROM print_jobs;

DROP INDEX print_jobs_pending;
DROP INDEX print_jobs_venue;
DROP TABLE print_jobs;
ALTER TABLE print_jobs_old RENAME TO print_jobs;
CREATE INDEX print_jobs_pending ON print_jobs (printer_id, state, id);
CREATE INDEX print_jobs_venue ON print_jobs (venue_id, id);

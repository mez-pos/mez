-- +goose Up
-- A ticket served from the pass (Phase 19 Task 14b2a, ADR-452): the index
-- keeps a third state, collected, beside in the kitchen ("fired") and on the
-- pass ("ready"). A served ticket keeps when it went on the pass, so a
-- station's day still counts it ready; the pass reads "ready" alone, so a
-- served ticket leaves every pass.
--
-- SQLite cannot change a CHECK, so the table is built again. Nothing refers
-- to it, and every row is carried over as it is.
CREATE TABLE station_tickets_new (
    order_id   INTEGER NOT NULL REFERENCES orders (id) ON DELETE RESTRICT,
    ticket_seq INTEGER NOT NULL,
    venue_id   INTEGER NOT NULL REFERENCES venues (id) ON DELETE RESTRICT,
    station    TEXT    NOT NULL,
    status     TEXT    NOT NULL,
    sent_at    TIMESTAMP NOT NULL,
    ready_at   TIMESTAMP,
    PRIMARY KEY (order_id, ticket_seq),
    CHECK (length(station) > 0),
    CHECK (status IN ('fired', 'ready', 'collected')),
    CHECK ((status IN ('ready', 'collected')) = (ready_at IS NOT NULL)),
    CHECK (sent_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00'),
    CHECK (ready_at IS NULL OR ready_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00')
) WITHOUT ROWID;

INSERT INTO station_tickets_new (order_id, ticket_seq, venue_id, station, status, sent_at, ready_at)
SELECT order_id, ticket_seq, venue_id, station, status, sent_at, ready_at FROM station_tickets;

DROP INDEX station_tickets_board;
DROP TABLE station_tickets;
ALTER TABLE station_tickets_new RENAME TO station_tickets;
CREATE INDEX station_tickets_board ON station_tickets (venue_id, station, status, sent_at);

-- +goose Down
-- A served ticket goes back to the pass: the table before this one knows
-- no third state, and the pass is where it was last in the kitchen's hands.
CREATE TABLE station_tickets_old (
    order_id   INTEGER NOT NULL REFERENCES orders (id) ON DELETE RESTRICT,
    ticket_seq INTEGER NOT NULL,
    venue_id   INTEGER NOT NULL REFERENCES venues (id) ON DELETE RESTRICT,
    station    TEXT    NOT NULL,
    status     TEXT    NOT NULL,
    sent_at    TIMESTAMP NOT NULL,
    ready_at   TIMESTAMP,
    PRIMARY KEY (order_id, ticket_seq),
    CHECK (length(station) > 0),
    CHECK (status IN ('fired', 'ready')),
    CHECK ((status = 'ready') = (ready_at IS NOT NULL)),
    CHECK (sent_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00'),
    CHECK (ready_at IS NULL OR ready_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00')
) WITHOUT ROWID;

INSERT INTO station_tickets_old (order_id, ticket_seq, venue_id, station, status, sent_at, ready_at)
SELECT order_id, ticket_seq, venue_id, station, CASE status WHEN 'collected' THEN 'ready' ELSE status END, sent_at, ready_at
FROM station_tickets;

DROP INDEX station_tickets_board;
DROP TABLE station_tickets;
ALTER TABLE station_tickets_old RENAME TO station_tickets;
CREATE INDEX station_tickets_board ON station_tickets (venue_id, station, status, sent_at);

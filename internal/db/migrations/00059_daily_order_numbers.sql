-- +goose Up
-- The daily order number (Phase 19 Task 5, ADR-431): "#0142", what the till,
-- the kitchen and the counter call an order by. One counter per venue per
-- trading day, taken in the transaction that opens the order, as the
-- invoice series is taken in the one that issues it: the number is never
-- MAX(n)+1. Unlike an invoice number it may skip (a number taken by an open
-- that then fails rolls back with it, so it does not), and nothing is filed
-- by it; it starts again at 1 each trading day.
--
-- The number and its day are facts of order.opened. orders carries them too,
-- as it carries status and table_id, so that one unique index can refuse a
-- second order under a number already called that day. 0 and '' are an
-- order opened before numbers existed.

CREATE TABLE order_numbers (
    venue_id    INTEGER NOT NULL REFERENCES venues (id) ON DELETE RESTRICT,
    trading_day TEXT    NOT NULL,
    last        INTEGER NOT NULL,

    PRIMARY KEY (venue_id, trading_day),
    CHECK (trading_day GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
    CHECK (typeof(last) = 'integer' AND last >= 1)
);

ALTER TABLE orders ADD COLUMN day_number INTEGER NOT NULL DEFAULT 0
    CHECK (typeof(day_number) = 'integer' AND day_number >= 0);

ALTER TABLE orders ADD COLUMN trading_day TEXT NOT NULL DEFAULT ''
    CHECK (trading_day = '' OR trading_day GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]');

CREATE UNIQUE INDEX orders_day_number ON orders (venue_id, trading_day, day_number)
    WHERE day_number > 0;

-- +goose Down
DROP INDEX orders_day_number;
ALTER TABLE orders DROP COLUMN trading_day;
ALTER TABLE orders DROP COLUMN day_number;
DROP TABLE order_numbers;

-- +goose Up
-- A marker, with no schema change of its own (ADR-552, 2): from this
-- version a `ticket.line_done` may name one portion of its line in `unit`,
-- and a `line.carried` the portions made in `done_units` (ADR-742). An
-- older mez knows neither. It reads the first portion of three dosas made
-- as all three, and then refuses the second as a dish done already, which
-- stops it reading the order at all: a table that could be neither added to
-- nor paid. So it refuses this database instead.
SELECT 1;

-- +goose Down
SELECT 1;

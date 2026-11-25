-- +goose Up
-- A marker, with no schema change of its own (ADR-552, 2): from this
-- version an order's guests may be counted again after it opens (Phase 20
-- Task 37b1, ADR-644 and ADR-645). One new event, `order.covers_changed`,
-- carries the count the till saw and the count now. An older mez does not
-- know the event and cannot open an order that has one: it stops at it,
-- and the table could be neither added to nor paid. So it refuses this
-- database rather than strand a party's bill. Nothing is stored outside
-- the event, so no table changes.
SELECT 1;

-- +goose Down
SELECT 1;

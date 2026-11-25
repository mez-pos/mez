-- +goose Up
-- A marker, with no schema change of its own (ADR-552, 2): from this
-- version two parties may become one bill (Phase 20 Task 37c, ADR-644 and
-- ADR-647). Four new events: `order.joined_into` ends an order whose
-- dishes go to another's bill; `order.took_in`, `line.carried` and
-- `ticket.carried` put them on that bill. An older mez knows none of
-- them. It would stop at a bill that took another order in, the table
-- then neither added to nor paid, and read an order that joined another's
-- bill as open with nothing on it, so it refuses this database rather
-- than do either. Nothing is stored outside the events, so no table
-- changes. No server writes one of them before Task 37d: the marker is
-- here with the events so that the first build to fold them is the first
-- an older one refuses.
SELECT 1;

-- +goose Down
SELECT 1;

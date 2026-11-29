-- +goose Up
-- The till's orders list read without the venue's history (Phase 20 Task
-- 60, ADR-708), as the kitchen's reads were (ADR-707).
--
-- The day's orders (`OrdersOfDay`) are those not closed, opened since the
-- trading day began, or closed since it: one OR, which no index served,
-- so every order the venue had was read for each list. The open ones are
-- read by `orders_unclosed` (00088); these two serve the other two parts.
CREATE INDEX orders_opened ON orders (venue_id, opened_at);
CREATE INDEX orders_closed ON orders (venue_id, closed_at);

-- The pickup codes on that list were found from every round a guest ever
-- ordered to collect, by the venue. They are read now by the orders on the
-- list, and this holds those rounds by their order.
CREATE INDEX guest_rounds_pickup_order ON guest_rounds (order_id) WHERE pickup_code IS NOT NULL;

-- +goose Down
DROP INDEX guest_rounds_pickup_order;
DROP INDEX orders_closed;
DROP INDEX orders_opened;

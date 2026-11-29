-- +goose Up
-- Two reads that went through the venue's whole history, each given an
-- index that holds what it asks for (Phase 20 Task 59, RO-1, ADR-707).
--
-- A station's day (`StationDay`, ADR-178) is every ticket it was sent
-- since the trading day began. The board's index has the ticket's state
-- before when it was sent, so the read was by venue and station alone:
-- every ticket the station was ever sent, read to find the day's. This
-- one is by when it was sent, and, the table having no rowid, carries the
-- order and the ticket after it, so the day comes out in the order it is
-- added up in.
CREATE INDEX station_tickets_sent ON station_tickets (venue_id, station, sent_at);

-- The orders not closed (`UnclosedOrdersForVenue`): the till's open
-- tickets, the board's coming courses, a shift's carried orders. A venue
-- has tens of them and, in a year, tens of thousands closed, and `!=`
-- takes no index, so the read went through every order. This one holds
-- only the orders not closed, the newest at its end, and nothing in the
-- query changes.
CREATE INDEX orders_unclosed ON orders (venue_id, opened_at, id) WHERE status != 'closed';

-- +goose Down
DROP INDEX orders_unclosed;
DROP INDEX station_tickets_sent;

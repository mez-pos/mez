-- +goose Up
-- A trading day's range-report sums, stored (Phase 20 Task 14c2, ADR-563 to
-- ADR-566): report.DaySums as JSON, the orders wholly on the day added up
-- and each named at the last event it was summed at. Derived from the
-- events, never a source: a range takes a day only while every order it
-- names still stands at that event and summed_under is what the venue is
-- summed under now, and reads the rest live. A row can always be thrown away
-- and summed again; it is replaced, not appended to.
--
-- summed_under is what the day was summed under: the venue's timezone, day
-- start, currency and taxes, the sums' and the projection's versions, and
-- the release.
CREATE TABLE report_days (
    venue_id     INTEGER   NOT NULL REFERENCES venues (id),
    trading_day  TEXT      NOT NULL,
    summed_under TEXT      NOT NULL,
    body         TEXT      NOT NULL,
    summed_at    TIMESTAMP NOT NULL,

    PRIMARY KEY (venue_id, trading_day),
    CHECK (trading_day GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
    CHECK (length(summed_under) > 0),
    CHECK (json_valid(body) AND json_type(body) = 'object'),
    CHECK (summed_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00')
);

-- +goose Down
DROP TABLE report_days;

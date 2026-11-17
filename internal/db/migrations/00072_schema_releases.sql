-- +goose Up
-- Which mez brought this database to each version (Phase 20 Task 8,
-- ADR-552). A mez refuses a database past the newest migration it carries
-- (EO-1): what a newer mez wrote it would misread. This table is how it
-- names the mez to run instead: "upgraded by mez v0.3.0". Each start
-- records its own release beside the version it leaves the database at,
-- keeping the first release to reach each version, which is the oldest
-- that reads it.
--
-- An older mez reads this table to refuse a newer database, so no later
-- migration changes it: a mez from before the change would refuse in
-- vaguer words.
--
-- This version is also the marker for two changes that came with no
-- migration of their own (ADR-552, 2): an order may carry a choice below
-- zero (ADR-546) and a cash rounding rule (ADR-548). A mez that knows this
-- version reads both.
CREATE TABLE schema_releases (
    version INTEGER PRIMARY KEY,
    release TEXT    NOT NULL,

    CHECK (typeof(version) = 'integer' AND version > 0),
    CHECK (release <> '')
);

-- +goose Down
DROP TABLE schema_releases;

-- +goose Up
-- A record of each restore (Phase 20 Task 42a1, ADR-688): `mez restore`
-- writes one for each venue in the database it brings back, in the
-- transaction that starts the venue's new invoice and credit-note series,
-- so that no number of a series the backup may be behind on is issued a
-- second time (EO-14, ADR-342, 10; ADR-687, 3).
--
-- What it keeps: when the restore ran; the backup it came from and when
-- that was last written; each old series as the backup left it, its code,
-- its prefix and its last number (empty for a series that issued none),
-- from which number bills printed before the failure may exist on paper;
-- and the new series. read_at is when someone at the venue read that it
-- was restored (42a2); empty until then.
CREATE TABLE restores (
    id                   INTEGER   PRIMARY KEY,
    venue_id             INTEGER   NOT NULL REFERENCES venues (id) ON DELETE CASCADE,
    restored_at          TIMESTAMP NOT NULL,
    generation           TEXT      NOT NULL,
    backup_written_at    TIMESTAMP NOT NULL,
    invoice_series_was   TEXT      NOT NULL,
    invoice_prefix_was   TEXT      NOT NULL,
    invoice_last_no      TEXT      NOT NULL DEFAULT '',
    credit_series_was    TEXT      NOT NULL,
    credit_prefix_was    TEXT      NOT NULL,
    credit_last_no       TEXT      NOT NULL DEFAULT '',
    invoice_series       TEXT      NOT NULL,
    invoice_prefix       TEXT      NOT NULL,
    credit_series        TEXT      NOT NULL,
    credit_prefix        TEXT      NOT NULL,
    template_was         TEXT      NOT NULL,
    template             TEXT      NOT NULL,
    read_at              TIMESTAMP,

    CHECK (length(invoice_series_was) > 0 AND length(credit_series_was) > 0),
    CHECK (length(invoice_series) > 0 AND length(credit_series) > 0),
    CHECK (invoice_series <> invoice_series_was AND credit_series <> credit_series_was),
    CHECK (length(template) > 0),
    CHECK (restored_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00'),
    CHECK (backup_written_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00'),
    CHECK (read_at IS NULL OR read_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00')
);

CREATE INDEX restores_by_venue ON restores (venue_id, restored_at);

-- +goose Down
DROP TABLE restores;

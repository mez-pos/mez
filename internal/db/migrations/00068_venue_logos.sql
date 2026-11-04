-- +goose Up
-- The venue's logo on paper (Phase 19 Task 16b1, ADR-468): a 1-bit image
-- as the printer takes it (GS v 0), printed above the venue's name on every
-- receipt, bill and credit note. Kept here, not as a file, so it is read in
-- the transaction that prints, and goes with the venue's backup.
--
-- bits is the image row by row, each row (width + 7) / 8 bytes, the most
-- significant bit leftmost, a set bit black. The settings service makes it
-- from an upload, no wider than the narrowest paper prints.
CREATE TABLE venue_logos (
    venue_id   INTEGER PRIMARY KEY REFERENCES venues (id) ON DELETE CASCADE,
    width      INTEGER NOT NULL,
    height     INTEGER NOT NULL,
    bits       BLOB    NOT NULL,
    updated_at TIMESTAMP NOT NULL,

    CHECK (width BETWEEN 1 AND 384),
    CHECK (height BETWEEN 1 AND 192),
    CHECK (length(bits) = ((width + 7) / 8) * height),
    CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00')
);

-- +goose Down
DROP TABLE venue_logos;

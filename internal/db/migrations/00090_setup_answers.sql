-- +goose Up
-- The answer to Create, kept so that the wizard's tab whose answer was lost
-- is answered again after mez restarts (SET-41, Phase 20 Task 72a,
-- ADR-729). First run writes it in the transaction that makes the venue,
-- and only for a Create that held the setup token and named its attempt.
--
-- What it keeps: the owner Create made, and SHA-256 of the setup token it
-- spent and of the tab's attempt, as hex; the device the tab named, for the
-- fresh code it is answered with; and until when. Never the token, the
-- attempt or a code: a hash cannot be presented, and the code is made anew
-- when the tab is answered. It is good until a device first pairs with the
-- venue or expires_at, and is removed when it is found past either.
CREATE TABLE setup_answers (
    venue_id      INTEGER   PRIMARY KEY REFERENCES venues (id) ON DELETE CASCADE,
    owner_id      INTEGER   NOT NULL REFERENCES staff (id) ON DELETE CASCADE,
    token_hash    TEXT      NOT NULL,
    attempt_hash  TEXT      NOT NULL,
    device_name   TEXT      NOT NULL,
    device_kind   TEXT      NOT NULL,
    created_at    TIMESTAMP NOT NULL,
    expires_at    TIMESTAMP NOT NULL,

    CHECK (length(token_hash) = 64 AND token_hash NOT GLOB '*[^0-9a-f]*'),
    CHECK (length(attempt_hash) = 64 AND attempt_hash NOT GLOB '*[^0-9a-f]*'),
    CHECK (length(device_name) > 0),
    CHECK (device_kind IN ('terminal', 'kitchen', 'back_office')),
    CHECK (expires_at > created_at),
    CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00'),
    CHECK (expires_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9] [0-9][0-9]:[0-9][0-9]:[0-9][0-9]*+00:00')
);

-- +goose Down
DROP TABLE setup_answers;

-- name: KeepSetupAnswer :exec
INSERT INTO setup_answers (venue_id, owner_id, token_hash, attempt_hash, device_name, device_kind, created_at, expires_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: SetupAnswer :one
-- The kept answer to Create, with what a second answer needs: the venue's
-- and its owner's public ids, and whether any device has paired with the
-- venue since. A database holds one venue (first run refuses a second).
SELECT a.venue_id, v.public_id AS venue_public_id, a.owner_id, s.public_id AS owner_public_id,
       a.token_hash, a.attempt_hash, a.device_name, a.device_kind, a.expires_at,
       CAST(EXISTS (
           SELECT 1 FROM devices d
           WHERE d.venue_id = a.venue_id AND d.kind != 'guest' AND d.paired_at IS NOT NULL
       ) AS INTEGER) AS paired
FROM setup_answers a
JOIN venues v ON v.id = a.venue_id
JOIN staff s ON s.id = a.owner_id
ORDER BY a.venue_id
LIMIT 1;

-- name: ForgetSetupAnswer :exec
DELETE FROM setup_answers WHERE venue_id = ?;

-- name: AnyDevicePaired :one
-- Whether any device of the venue's own has ever paired, revoked since or
-- not: a guest's is not one (ADR-729, 3).
SELECT CAST(EXISTS (
    SELECT 1 FROM devices WHERE kind != 'guest' AND paired_at IS NOT NULL
) AS INTEGER) AS paired;

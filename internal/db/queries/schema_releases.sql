-- Which mez brought the database to each schema version (ADR-552).

-- name: RecordSchemaRelease :exec
-- The first release to reach a version is kept: it is the oldest that
-- reads the database, so the one a refusal names.
INSERT INTO schema_releases (version, release)
VALUES (?, ?)
ON CONFLICT (version) DO NOTHING;

-- name: SchemaReleaseAt :one
SELECT release
FROM schema_releases
WHERE version = ?;

-- name: GetSystemMetaValue :one
SELECT value
FROM system_meta
WHERE key = $1;

-- name: InsertSystemMetaIfAbsent :exec
INSERT INTO system_meta (key, value, updated_at)
VALUES ($1, $2, now())
ON CONFLICT (key) DO NOTHING;

-- name: GetSystemMetaValueForUpdate :one
SELECT value
FROM system_meta
WHERE key = $1
FOR UPDATE;

-- name: UpsertSystemMetaValue :one
INSERT INTO system_meta (
    key,
    value,
    updated_at
) VALUES (
    $1, $2, now()
)
ON CONFLICT (key) DO UPDATE
SET value = EXCLUDED.value,
    updated_at = now()
RETURNING key, value, updated_at;

-- name: DeleteSystemMetaValue :execrows
DELETE FROM system_meta
WHERE key = $1;

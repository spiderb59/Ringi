-- name: GetSystemMetaValue :one
SELECT value
FROM system_meta
WHERE key = $1;

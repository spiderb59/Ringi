-- name: InsertNotification :one
INSERT INTO notifications (
    id, user_id, event_type, request_id, title_ja, title_en, body_ja, body_en
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
RETURNING id, user_id, event_type, request_id, title_ja, title_en, body_ja, body_en, read_at, created_at;

-- name: ListNotificationsForUserPage :many
SELECT id, user_id, event_type, request_id, title_ja, title_en, body_ja, body_en, read_at, created_at
FROM notifications
WHERE user_id = $1
  AND (sqlc.arg(unread_only)::bool = false OR read_at IS NULL)
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(page_limit)
OFFSET sqlc.arg(page_offset);

-- name: CountNotificationsForUser :one
SELECT count(*)::bigint
FROM notifications
WHERE user_id = $1
  AND (sqlc.arg(unread_only)::bool = false OR read_at IS NULL);

-- name: CountUnreadNotificationsForUser :one
SELECT count(*)::bigint
FROM notifications
WHERE user_id = $1
  AND read_at IS NULL;

-- name: MarkNotificationRead :execrows
UPDATE notifications
SET read_at = now()
WHERE id = $1
  AND user_id = $2
  AND read_at IS NULL;

-- name: MarkAllNotificationsRead :execrows
UPDATE notifications
SET read_at = now()
WHERE user_id = $1
  AND read_at IS NULL;

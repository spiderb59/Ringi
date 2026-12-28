-- name: CreateRequest :one
INSERT INTO requests (
    id,
    request_type_id,
    applicant_id,
    department_id,
    title,
    amount_yen,
    details,
    field_values,
    status,
    cycle
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, 'draft', 1
)
RETURNING *;

-- name: GetRequestByID :one
SELECT * FROM requests WHERE id = $1;

-- name: GetRequestForUpdate :one
SELECT * FROM requests WHERE id = $1 FOR UPDATE;

-- name: UpdateRequestDraft :one
UPDATE requests
SET title = $2,
    amount_yen = $3,
    details = $4,
    field_values = $5,
    updated_at = now()
WHERE id = $1 AND status IN ('draft', 'returned')
RETURNING *;

-- name: DeleteRequestDraft :execrows
DELETE FROM requests WHERE id = $1 AND status = 'draft';

-- name: UpdateRequestLifecycle :one
UPDATE requests
SET status = $2,
    cycle = $3,
    active_step_id = $4,
    withdraw_reason = $5,
    submitted_at = $6,
    decided_at = $7,
    withdrawn_at = $8,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: CreateStepInstance :one
INSERT INTO step_instances (
    id,
    request_id,
    cycle,
    position,
    name_ja,
    name_en,
    target_kind,
    target_role,
    assignee_user_id,
    status,
    activated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
RETURNING *;

-- name: ListStepInstancesByRequest :many
SELECT * FROM step_instances
WHERE request_id = $1
ORDER BY cycle ASC, position ASC;

-- name: GetStepInstanceForUpdate :one
SELECT * FROM step_instances
WHERE id = $1 AND request_id = $2
FOR UPDATE;

-- name: DecideStepInstance :execrows
UPDATE step_instances
SET status = $3,
    acted_by_user_id = $4,
    comment = $5,
    acted_on_behalf_of_id = $6,
    decided_at = now(),
    updated_at = now()
WHERE id = $1 AND request_id = $2 AND status = 'active';

-- name: ActivateStepInstance :execrows
UPDATE step_instances
SET status = 'active',
    activated_at = now(),
    updated_at = now()
WHERE id = $1 AND request_id = $2 AND status = 'pending';

-- name: CancelRemainingSteps :exec
UPDATE step_instances
SET status = 'cancelled',
    updated_at = now()
WHERE request_id = $1 AND cycle = $2 AND status IN ('pending', 'active');

-- name: CountMyRequests :one
SELECT count(*)
FROM requests
WHERE applicant_id = $1
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status)::text)
  AND (sqlc.narg(request_type_id)::uuid IS NULL OR request_type_id = sqlc.narg(request_type_id)::uuid);

-- name: ListMyRequestsPage :many
SELECT * FROM requests
WHERE applicant_id = $1
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status)::text)
  AND (sqlc.narg(request_type_id)::uuid IS NULL OR request_type_id = sqlc.narg(request_type_id)::uuid)
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: CountWatchedRequests :one
SELECT count(*)
FROM requests r
INNER JOIN request_watchers w ON w.request_id = r.id
WHERE w.user_id = $1
  AND r.status <> 'draft';

-- name: ListWatchedRequestsPage :many
SELECT r.*
FROM requests r
INNER JOIN request_watchers w ON w.request_id = r.id
WHERE w.user_id = $1
  AND r.status <> 'draft'
ORDER BY r.updated_at DESC, r.id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: CountPendingRequestsForUser :one
SELECT count(*)
FROM step_instances s
INNER JOIN requests r ON r.id = s.request_id
WHERE s.status = 'active'
  AND r.status = 'in_review'
  AND (
    s.assignee_user_id = $1
    OR (
      r.applicant_id <> $1
      AND EXISTS (
        SELECT 1
        FROM delegations d
        WHERE d.principal_id = s.assignee_user_id
          AND d.delegate_id = $1
          AND d.revoked_at IS NULL
          AND d.starts_at <= sqlc.arg(as_of)::timestamptz
          AND d.ends_at > sqlc.arg(as_of)::timestamptz
      )
    )
  );

-- name: ListPendingRequestsForUserPage :many
SELECT r.*, s.id AS pending_step_id, s.position AS pending_step_position, s.activated_at AS pending_activated_at
FROM step_instances s
INNER JOIN requests r ON r.id = s.request_id
WHERE s.status = 'active'
  AND r.status = 'in_review'
  AND (
    s.assignee_user_id = $1
    OR (
      r.applicant_id <> $1
      AND EXISTS (
        SELECT 1
        FROM delegations d
        WHERE d.principal_id = s.assignee_user_id
          AND d.delegate_id = $1
          AND d.revoked_at IS NULL
          AND d.starts_at <= sqlc.arg(as_of)::timestamptz
          AND d.ends_at > sqlc.arg(as_of)::timestamptz
      )
    )
  )
ORDER BY s.activated_at ASC, s.id ASC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: CountDepartmentSubordinateRequests :one
SELECT count(*)
FROM requests r
INNER JOIN users u ON u.id = r.applicant_id
WHERE r.department_id = $1
  AND r.status <> 'draft'
  AND r.applicant_id <> $2
  AND (
    (sqlc.arg(caller_tier)::text = 'department_head' AND u.department_tier IN ('manager', 'employee'))
    OR (sqlc.arg(caller_tier)::text = 'manager' AND u.department_tier = 'employee')
  );

-- name: ListDepartmentSubordinateRequestsPage :many
SELECT r.*
FROM requests r
INNER JOIN users u ON u.id = r.applicant_id
WHERE r.department_id = $1
  AND r.status <> 'draft'
  AND r.applicant_id <> $2
  AND (
    (sqlc.arg(caller_tier)::text = 'department_head' AND u.department_tier IN ('manager', 'employee'))
    OR (sqlc.arg(caller_tier)::text = 'manager' AND u.department_tier = 'employee')
  )
ORDER BY r.submitted_at DESC NULLS LAST, r.id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: AddRequestWatcher :exec
INSERT INTO request_watchers (request_id, user_id, added_by)
VALUES ($1, $2, $3)
ON CONFLICT (request_id, user_id) DO NOTHING;

-- name: RemoveRequestWatcher :execrows
DELETE FROM request_watchers WHERE request_id = $1 AND user_id = $2;

-- name: ListRequestWatchers :many
SELECT w.request_id, w.user_id, w.added_by, w.created_at, u.display_name_ja, u.display_name_en, u.department_id, u.department_tier
FROM request_watchers w
INNER JOIN users u ON u.id = w.user_id
WHERE w.request_id = $1
ORDER BY w.created_at ASC, w.user_id ASC;

-- name: CreateComment :one
INSERT INTO comments (id, request_id, author_id, body)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ListCommentsByRequest :many
SELECT c.id, c.request_id, c.author_id, c.body, c.created_at, u.display_name_ja, u.display_name_en
FROM comments c
INNER JOIN users u ON u.id = c.author_id
WHERE c.request_id = $1
ORDER BY c.created_at ASC, c.id ASC;

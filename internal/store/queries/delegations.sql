-- name: CreateDelegation :one
INSERT INTO delegations (
    id, principal_id, delegate_id, starts_at, ends_at, reason, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING id, principal_id, delegate_id, starts_at, ends_at, reason, revoked_at, created_by, created_at, updated_at;

-- name: GetDelegationByID :one
SELECT id, principal_id, delegate_id, starts_at, ends_at, reason, revoked_at, created_by, created_at, updated_at
FROM delegations
WHERE id = $1;

-- name: ListDelegationsPage :many
SELECT id, principal_id, delegate_id, starts_at, ends_at, reason, revoked_at, created_by, created_at, updated_at
FROM delegations
WHERE (sqlc.narg(principal_id)::uuid IS NULL OR principal_id = sqlc.narg(principal_id)::uuid)
  AND (sqlc.narg(delegate_id)::uuid IS NULL OR delegate_id = sqlc.narg(delegate_id)::uuid)
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(page_limit)
OFFSET sqlc.arg(page_offset);

-- name: CountDelegations :one
SELECT count(*)::bigint
FROM delegations
WHERE (sqlc.narg(principal_id)::uuid IS NULL OR principal_id = sqlc.narg(principal_id)::uuid)
  AND (sqlc.narg(delegate_id)::uuid IS NULL OR delegate_id = sqlc.narg(delegate_id)::uuid);

-- name: UpdateDelegation :one
UPDATE delegations
SET starts_at = $2,
    ends_at = $3,
    reason = $4,
    updated_at = now()
WHERE id = $1
  AND revoked_at IS NULL
RETURNING id, principal_id, delegate_id, starts_at, ends_at, reason, revoked_at, created_by, created_at, updated_at;

-- name: RevokeDelegation :execrows
UPDATE delegations
SET revoked_at = now(),
    updated_at = now()
WHERE id = $1
  AND revoked_at IS NULL;

-- name: ListActiveDelegationsForPrincipal :many
SELECT id, principal_id, delegate_id, starts_at, ends_at, reason, revoked_at, created_by, created_at, updated_at
FROM delegations
WHERE principal_id = $1
  AND revoked_at IS NULL
  AND starts_at <= $2
  AND ends_at > $2
ORDER BY starts_at ASC, id ASC;

-- name: ListActiveStaleSteps :many
SELECT id, request_id, assignee_user_id, position, name_ja, name_en, activated_at
FROM step_instances
WHERE status = 'active'
  AND reminded_at IS NULL
  AND activated_at IS NOT NULL
  AND activated_at <= $1
ORDER BY activated_at ASC, id ASC
LIMIT sqlc.arg(batch_limit);

-- name: MarkStepReminded :execrows
UPDATE step_instances
SET reminded_at = $2,
    updated_at = now()
WHERE id = $1
  AND status = 'active'
  AND reminded_at IS NULL;

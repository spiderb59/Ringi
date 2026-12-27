-- name: CreateRequestType :one
INSERT INTO request_types (
    id,
    code,
    name_ja,
    name_en,
    description_ja,
    description_en,
    amount_policy,
    field_defs,
    is_active
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING id, code, name_ja, name_en, description_ja, description_en, amount_policy, field_defs, is_active, created_at, updated_at;

-- name: GetRequestTypeByID :one
SELECT id, code, name_ja, name_en, description_ja, description_en, amount_policy, field_defs, is_active, created_at, updated_at
FROM request_types
WHERE id = $1;

-- name: GetRequestTypeByCode :one
SELECT id, code, name_ja, name_en, description_ja, description_en, amount_policy, field_defs, is_active, created_at, updated_at
FROM request_types
WHERE code = $1;

-- name: CountActiveRequestTypes :one
SELECT count(*)
FROM request_types
WHERE is_active = true
  AND (
    sqlc.narg(search_pattern)::text IS NULL
    OR code ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR name_ja ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR name_en ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
  );

-- name: ListActiveRequestTypesPage :many
SELECT id, code, name_ja, name_en, description_ja, description_en, amount_policy, field_defs, is_active, created_at, updated_at
FROM request_types
WHERE is_active = true
  AND (
    sqlc.narg(search_pattern)::text IS NULL
    OR code ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR name_ja ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR name_en ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
  )
ORDER BY
    CASE WHEN sqlc.arg(sort_by)::text = 'code' THEN code END ASC,
    CASE WHEN sqlc.arg(sort_by)::text = '-code' THEN code END DESC,
    CASE WHEN sqlc.arg(sort_by)::text = 'name' THEN name_en END ASC,
    CASE WHEN sqlc.arg(sort_by)::text = '-name' THEN name_en END DESC,
    code ASC,
    id ASC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: CountAdminRequestTypes :one
SELECT count(*)
FROM request_types
WHERE (
    sqlc.narg(search_pattern)::text IS NULL
    OR code ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR name_ja ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR name_en ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
);

-- name: ListAdminRequestTypesPage :many
SELECT id, code, name_ja, name_en, description_ja, description_en, amount_policy, field_defs, is_active, created_at, updated_at
FROM request_types
WHERE (
    sqlc.narg(search_pattern)::text IS NULL
    OR code ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR name_ja ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR name_en ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
)
ORDER BY
    CASE WHEN sqlc.arg(sort_by)::text = 'code' THEN code END ASC,
    CASE WHEN sqlc.arg(sort_by)::text = '-code' THEN code END DESC,
    CASE WHEN sqlc.arg(sort_by)::text = 'name' THEN name_en END ASC,
    CASE WHEN sqlc.arg(sort_by)::text = '-name' THEN name_en END DESC,
    code ASC,
    id ASC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: UpdateRequestType :one
UPDATE request_types
SET name_ja = $2,
    name_en = $3,
    description_ja = $4,
    description_en = $5,
    amount_policy = $6,
    field_defs = $7,
    is_active = $8,
    updated_at = now()
WHERE id = $1
RETURNING id, code, name_ja, name_en, description_ja, description_en, amount_policy, field_defs, is_active, created_at, updated_at;

-- name: DeleteRequestType :execrows
DELETE FROM request_types
WHERE id = $1;

-- name: ListWorkflowStepsByRequestType :many
SELECT id, request_type_id, position, name_ja, name_en, target_kind, target_user_id, target_role, min_amount_yen, created_at, updated_at
FROM workflow_steps
WHERE request_type_id = $1
ORDER BY position ASC;

-- name: CountWorkflowStepsGroupByRequestType :many
SELECT request_type_id, count(*) AS step_count
FROM workflow_steps
GROUP BY request_type_id;

-- name: DeleteWorkflowStepsByRequestType :exec
DELETE FROM workflow_steps
WHERE request_type_id = $1;

-- name: CreateWorkflowStep :one
INSERT INTO workflow_steps (
    id,
    request_type_id,
    position,
    name_ja,
    name_en,
    target_kind,
    target_user_id,
    target_role,
    min_amount_yen
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING id, request_type_id, position, name_ja, name_en, target_kind, target_user_id, target_role, min_amount_yen, created_at, updated_at;

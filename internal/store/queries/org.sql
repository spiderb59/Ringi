-- name: CreateDepartment :one
INSERT INTO departments (
    id,
    code,
    name_ja,
    name_en,
    primary_section_chief_id,
    primary_department_head_id,
    is_active
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING id, code, name_ja, name_en, primary_section_chief_id, primary_department_head_id, is_active, created_at, updated_at;

-- name: GetDepartmentByID :one
SELECT id, code, name_ja, name_en, primary_section_chief_id, primary_department_head_id, is_active, created_at, updated_at
FROM departments
WHERE id = $1;

-- name: GetDepartmentByCode :one
SELECT id, code, name_ja, name_en, primary_section_chief_id, primary_department_head_id, is_active, created_at, updated_at
FROM departments
WHERE code = $1;

-- name: ListActiveDepartments :many
SELECT id, code, name_ja, name_en, primary_section_chief_id, primary_department_head_id, is_active, created_at, updated_at
FROM departments
WHERE is_active = true
ORDER BY code ASC;

-- name: ListAllDepartments :many
SELECT id, code, name_ja, name_en, primary_section_chief_id, primary_department_head_id, is_active, created_at, updated_at
FROM departments
ORDER BY code ASC;

-- name: CountAdminDepartments :one
SELECT count(*)
FROM departments
WHERE (
    sqlc.narg(search_pattern)::text IS NULL
    OR code ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR name_ja ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR name_en ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
);

-- name: ListAdminDepartmentsPage :many
SELECT id, code, name_ja, name_en, primary_section_chief_id, primary_department_head_id, is_active, created_at, updated_at
FROM departments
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

-- name: UpdateDepartment :one
UPDATE departments
SET name_ja = $2,
    name_en = $3,
    primary_section_chief_id = $4,
    primary_department_head_id = $5,
    is_active = $6,
    updated_at = now()
WHERE id = $1
RETURNING id, code, name_ja, name_en, primary_section_chief_id, primary_department_head_id, is_active, created_at, updated_at;

-- name: CountUsersInDepartment :one
SELECT count(*)
FROM users
WHERE department_id = $1;

-- name: CountUsersGroupByDepartment :many
SELECT department_id, count(*) AS member_count
FROM users
GROUP BY department_id;

-- name: DeleteDepartment :execrows
DELETE FROM departments
WHERE id = $1;

-- name: CreateUser :one
INSERT INTO users (
    id,
    email,
    password_hash,
    display_name_ja,
    display_name_en,
    department_id,
    department_tier,
    reports_to_id,
    is_finance_approver,
    locale,
    is_active
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
RETURNING id, email, password_hash, display_name_ja, display_name_en, department_id, department_tier, reports_to_id, is_finance_approver, locale, is_active, created_at, updated_at;

-- name: GetUserByID :one
SELECT id, email, password_hash, display_name_ja, display_name_en, department_id, department_tier, reports_to_id, is_finance_approver, locale, is_active, created_at, updated_at
FROM users
WHERE id = $1;

-- name: GetUserByEmail :one
SELECT id, email, password_hash, display_name_ja, display_name_en, department_id, department_tier, reports_to_id, is_finance_approver, locale, is_active, created_at, updated_at
FROM users
WHERE lower(email) = lower($1);

-- name: ListUsersDirectory :many
SELECT id, display_name_ja, display_name_en, department_id, department_tier
FROM users
WHERE is_active = true
ORDER BY department_id ASC, department_tier DESC, display_name_ja ASC, id ASC;

-- name: CountUsersDirectory :one
SELECT count(*)
FROM users
WHERE is_active = true
  AND (
    sqlc.narg(search_pattern)::text IS NULL
    OR email ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR display_name_ja ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR display_name_en ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
  );

-- name: ListUsersDirectoryPage :many
SELECT id, display_name_ja, display_name_en, department_id, department_tier
FROM users
WHERE is_active = true
  AND (
    sqlc.narg(search_pattern)::text IS NULL
    OR email ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR display_name_ja ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR display_name_en ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
  )
ORDER BY department_id ASC, department_tier DESC, display_name_ja ASC, id ASC
LIMIT sqlc.arg(page_limit)
OFFSET sqlc.arg(page_offset);

-- name: ListUsersFiltered :many
SELECT id, email, display_name_ja, display_name_en, department_id, department_tier, reports_to_id, is_finance_approver, locale, is_active, created_at, updated_at
FROM users
WHERE (sqlc.narg(department_id)::uuid IS NULL OR department_id = sqlc.narg(department_id)::uuid)
  AND (sqlc.narg(department_tier)::text IS NULL OR department_tier = sqlc.narg(department_tier)::text)
  AND (sqlc.narg(is_active)::boolean IS NULL OR is_active = sqlc.narg(is_active)::boolean)
  AND (
    sqlc.narg(role_code)::text IS NULL
    OR EXISTS (
      SELECT 1
      FROM user_roles AS ur
      JOIN roles AS r ON r.id = ur.role_id
      WHERE ur.user_id = users.id
        AND r.code = sqlc.narg(role_code)::text
    )
  )
ORDER BY department_id ASC, department_tier DESC, email ASC;

-- name: CountAdminUsers :one
SELECT count(*)
FROM users
WHERE (sqlc.narg(department_id)::uuid IS NULL OR department_id = sqlc.narg(department_id)::uuid)
  AND (sqlc.narg(department_tier)::text IS NULL OR department_tier = sqlc.narg(department_tier)::text)
  AND (sqlc.narg(is_active)::boolean IS NULL OR is_active = sqlc.narg(is_active)::boolean)
  AND (
    sqlc.narg(role_code)::text IS NULL
    OR EXISTS (
      SELECT 1
      FROM user_roles AS ur
      JOIN roles AS r ON r.id = ur.role_id
      WHERE ur.user_id = users.id
        AND r.code = sqlc.narg(role_code)::text
    )
  )
  AND (
    sqlc.narg(search_pattern)::text IS NULL
    OR email ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR display_name_ja ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR display_name_en ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
  );

-- name: ListAdminUsersPage :many
SELECT id, email, display_name_ja, display_name_en, department_id, department_tier, reports_to_id, is_finance_approver, locale, is_active, created_at, updated_at
FROM users
WHERE (sqlc.narg(department_id)::uuid IS NULL OR department_id = sqlc.narg(department_id)::uuid)
  AND (sqlc.narg(department_tier)::text IS NULL OR department_tier = sqlc.narg(department_tier)::text)
  AND (sqlc.narg(is_active)::boolean IS NULL OR is_active = sqlc.narg(is_active)::boolean)
  AND (
    sqlc.narg(role_code)::text IS NULL
    OR EXISTS (
      SELECT 1
      FROM user_roles AS ur
      JOIN roles AS r ON r.id = ur.role_id
      WHERE ur.user_id = users.id
        AND r.code = sqlc.narg(role_code)::text
    )
  )
  AND (
    sqlc.narg(search_pattern)::text IS NULL
    OR email ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR display_name_ja ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR display_name_en ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
  )
ORDER BY
    CASE WHEN sqlc.arg(sort_by)::text = 'email' THEN email END ASC,
    CASE WHEN sqlc.arg(sort_by)::text = '-email' THEN email END DESC,
    CASE WHEN sqlc.arg(sort_by)::text = 'name' THEN display_name_en END ASC,
    CASE WHEN sqlc.arg(sort_by)::text = '-name' THEN display_name_en END DESC,
    email ASC,
    id ASC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: ListUsersByDepartmentAndTier :many
SELECT id, email, display_name_ja, display_name_en, department_id, department_tier, reports_to_id, is_finance_approver, locale, is_active, created_at, updated_at
FROM users
WHERE department_id = $1
  AND department_tier = $2
  AND is_active = true
ORDER BY email ASC;

-- name: ListActiveFinanceApprovers :many
SELECT id, email, display_name_ja, display_name_en, department_id, department_tier
FROM users
WHERE is_active = true
  AND is_finance_approver = true
ORDER BY email ASC;

-- name: UpdateUser :one
UPDATE users
SET display_name_ja = $2,
    display_name_en = $3,
    department_id = $4,
    department_tier = $5,
    reports_to_id = $6,
    is_finance_approver = $7,
    is_active = $8,
    updated_at = now()
WHERE id = $1
RETURNING id, email, password_hash, display_name_ja, display_name_en, department_id, department_tier, reports_to_id, is_finance_approver, locale, is_active, created_at, updated_at;

-- name: UpdateUserLocale :one
UPDATE users
SET locale = $2,
    updated_at = now()
WHERE id = $1
RETURNING id, locale, updated_at;

-- name: UpdateUserPasswordHash :execrows
UPDATE users
SET password_hash = $2,
    updated_at = now()
WHERE id = $1;

-- name: DeactivateUser :execrows
UPDATE users
SET is_active = false,
    updated_at = now()
WHERE id = $1
  AND is_active = true;

-- name: CountDirectReports :one
SELECT count(*)
FROM users
WHERE reports_to_id = $1
  AND is_active = true;

-- name: GetUserRefByID :one
SELECT id, department_id, department_tier, is_active, reports_to_id
FROM users
WHERE id = $1;

-- name: ListUserRefsByDepartment :many
SELECT id, department_id, department_tier, is_active, reports_to_id
FROM users
WHERE department_id = $1;

-- name: ListActiveDepartmentHeads :many
SELECT id, display_name_ja, display_name_en, department_id, department_tier
FROM users
WHERE is_active = true
  AND department_tier = 'department_head'
ORDER BY department_id ASC, display_name_ja ASC;

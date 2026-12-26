-- name: UpsertPermission :one
INSERT INTO permissions (
    code,
    description_ja,
    description_en
) VALUES (
    $1, $2, $3
)
ON CONFLICT (code) DO UPDATE
SET description_ja = EXCLUDED.description_ja,
    description_en = EXCLUDED.description_en
RETURNING code, description_ja, description_en, created_at;

-- name: ListPermissions :many
SELECT code, description_ja, description_en, created_at
FROM permissions
ORDER BY code ASC;

-- name: CreateRole :one
INSERT INTO roles (
    id,
    code,
    name_ja,
    name_en,
    description_ja,
    description_en,
    is_system
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING id, code, name_ja, name_en, description_ja, description_en, is_system, created_at, updated_at;

-- name: GetRoleByID :one
SELECT id, code, name_ja, name_en, description_ja, description_en, is_system, created_at, updated_at
FROM roles
WHERE id = $1;

-- name: GetRoleByCode :one
SELECT id, code, name_ja, name_en, description_ja, description_en, is_system, created_at, updated_at
FROM roles
WHERE code = $1;

-- name: ListRoles :many
SELECT id, code, name_ja, name_en, description_ja, description_en, is_system, created_at, updated_at
FROM roles
ORDER BY is_system DESC, code ASC;

-- name: CountAdminRoles :one
SELECT count(*)
FROM roles
WHERE (
    sqlc.narg(search_pattern)::text IS NULL
    OR code ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR name_ja ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
    OR name_en ILIKE sqlc.narg(search_pattern)::text ESCAPE '\'
);

-- name: ListAdminRolesPage :many
SELECT id, code, name_ja, name_en, description_ja, description_en, is_system, created_at, updated_at
FROM roles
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
    is_system DESC,
    code ASC,
    id ASC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: UpdateRole :one
UPDATE roles
SET name_ja = $2,
    name_en = $3,
    description_ja = $4,
    description_en = $5,
    updated_at = now()
WHERE id = $1
RETURNING id, code, name_ja, name_en, description_ja, description_en, is_system, created_at, updated_at;

-- name: DeleteRoleIfCustom :execrows
DELETE FROM roles
WHERE id = $1
  AND is_system = false;

-- name: AddRolePermission :exec
INSERT INTO role_permissions (
    role_id,
    permission_code
) VALUES (
    $1, $2
)
ON CONFLICT (role_id, permission_code) DO NOTHING;

-- name: DeleteRolePermissionsByRole :exec
DELETE FROM role_permissions
WHERE role_id = $1;

-- name: ListPermissionCodesByRole :many
SELECT permission_code
FROM role_permissions
WHERE role_id = $1
ORDER BY permission_code ASC;

-- name: AssignUserRole :exec
INSERT INTO user_roles (
    user_id,
    role_id,
    assigned_by
) VALUES (
    $1, $2, $3
)
ON CONFLICT (user_id, role_id) DO NOTHING;

-- name: DeleteUserRolesByUser :exec
DELETE FROM user_roles
WHERE user_id = $1;

-- name: ListRolesByUser :many
SELECT r.id, r.code, r.name_ja, r.name_en, r.description_ja, r.description_en, r.is_system, r.created_at, r.updated_at
FROM roles AS r
JOIN user_roles AS ur ON ur.role_id = r.id
WHERE ur.user_id = $1
ORDER BY r.code ASC;

-- name: ListPermissionCodesByUser :many
SELECT DISTINCT rp.permission_code
FROM user_roles AS ur
JOIN role_permissions AS rp ON rp.role_id = ur.role_id
WHERE ur.user_id = $1
ORDER BY rp.permission_code ASC;

-- name: CountUsersWithRole :one
SELECT count(*)
FROM user_roles
WHERE role_id = $1;

-- name: CountActiveUsersWithPermission :one
SELECT count(DISTINCT u.id)
FROM users AS u
JOIN user_roles AS ur ON ur.user_id = u.id
JOIN role_permissions AS rp ON rp.role_id = ur.role_id
WHERE u.is_active = true
  AND rp.permission_code = $1;

-- name: ListAllRolePermissions :many
SELECT role_id, permission_code
FROM role_permissions
ORDER BY role_id ASC, permission_code ASC;

-- name: CountUsersGroupByRole :many
SELECT role_id, count(*) AS user_count
FROM user_roles
GROUP BY role_id;

-- name: ListRoleCodesByUsers :many
SELECT ur.user_id, r.code
FROM user_roles AS ur
JOIN roles AS r ON r.id = ur.role_id
WHERE ur.user_id = ANY(sqlc.arg(user_ids)::uuid[])
ORDER BY ur.user_id ASC, r.code ASC;

-- name: AcquireLastAdminLock :exec
SELECT pg_advisory_xact_lock(sqlc.arg(lock_key)::bigint);

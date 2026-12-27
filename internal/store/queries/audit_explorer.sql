-- name: ListAuditEventsPage :many
SELECT
    id,
    public_id,
    occurred_at,
    actor_kind,
    actor_id,
    on_behalf_of_id,
    department_id,
    event_type,
    entity_type,
    entity_id,
    request_id,
    metadata
FROM audit_events
WHERE (sqlc.narg(event_type)::text IS NULL OR event_type = sqlc.narg(event_type)::text)
  AND (sqlc.narg(entity_type)::text IS NULL OR entity_type = sqlc.narg(entity_type)::text)
  AND (sqlc.narg(actor_id)::uuid IS NULL OR actor_id = sqlc.narg(actor_id)::uuid)
  AND (sqlc.narg(department_id)::uuid IS NULL OR department_id = sqlc.narg(department_id)::uuid)
ORDER BY occurred_at DESC, id DESC
LIMIT sqlc.arg(page_limit)
OFFSET sqlc.arg(page_offset);

-- name: CountAuditEvents :one
SELECT count(*)::bigint
FROM audit_events
WHERE (sqlc.narg(event_type)::text IS NULL OR event_type = sqlc.narg(event_type)::text)
  AND (sqlc.narg(entity_type)::text IS NULL OR entity_type = sqlc.narg(entity_type)::text)
  AND (sqlc.narg(actor_id)::uuid IS NULL OR actor_id = sqlc.narg(actor_id)::uuid)
  AND (sqlc.narg(department_id)::uuid IS NULL OR department_id = sqlc.narg(department_id)::uuid);

-- name: ListAuditEventsForExport :many
SELECT
    public_id,
    occurred_at,
    actor_kind,
    actor_id,
    on_behalf_of_id,
    department_id,
    event_type,
    entity_type,
    entity_id,
    request_id,
    metadata
FROM audit_events
WHERE (sqlc.narg(event_type)::text IS NULL OR event_type = sqlc.narg(event_type)::text)
  AND (sqlc.narg(entity_type)::text IS NULL OR entity_type = sqlc.narg(entity_type)::text)
  AND (sqlc.narg(actor_id)::uuid IS NULL OR actor_id = sqlc.narg(actor_id)::uuid)
  AND (sqlc.narg(department_id)::uuid IS NULL OR department_id = sqlc.narg(department_id)::uuid)
ORDER BY occurred_at DESC, id DESC
LIMIT 10000;

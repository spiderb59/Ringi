-- name: InsertAuditEvent :one
INSERT INTO audit_events (
    public_id,
    actor_kind,
    actor_id,
    on_behalf_of_id,
    department_id,
    event_type,
    entity_type,
    entity_id,
    request_id,
    metadata
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING id, public_id, occurred_at, actor_kind, actor_id, on_behalf_of_id, department_id, event_type, entity_type, entity_id, request_id, metadata;

-- name: ListAuditEventsByEntity :many
SELECT id, public_id, occurred_at, actor_kind, actor_id, on_behalf_of_id, department_id, event_type, entity_type, entity_id, request_id, metadata
FROM audit_events
WHERE entity_type = $1 AND entity_id = $2
ORDER BY id ASC;

-- name: CountAuditEventsByType :one
SELECT count(*)
FROM audit_events
WHERE event_type = $1;

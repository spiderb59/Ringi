-- name: InsertTestdataBatch :one
INSERT INTO testdata_batches (
    id,
    job_id,
    pattern,
    seed,
    requested_count,
    counts,
    status,
    created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, 'queued', $7
)
RETURNING id, job_id, pattern, seed, requested_count, counts, status, created_by, created_at, completed_at;

-- name: GetTestdataBatchByID :one
SELECT id, job_id, pattern, seed, requested_count, counts, status, created_by, created_at, completed_at
FROM testdata_batches
WHERE id = $1;

-- name: GetTestdataBatchByJobID :one
SELECT id, job_id, pattern, seed, requested_count, counts, status, created_by, created_at, completed_at
FROM testdata_batches
WHERE job_id = $1;

-- name: ListTestdataBatches :many
SELECT id, job_id, pattern, seed, requested_count, counts, status, created_by, created_at, completed_at
FROM testdata_batches
ORDER BY created_at DESC;

-- name: MarkTestdataBatchRunning :exec
UPDATE testdata_batches
SET status = 'running'
WHERE id = $1;

-- name: CompleteTestdataBatch :exec
UPDATE testdata_batches
SET status = 'completed',
    counts = $2,
    completed_at = now()
WHERE id = $1;

-- name: FailTestdataBatch :exec
UPDATE testdata_batches
SET status = 'failed',
    completed_at = now()
WHERE id = $1;

-- name: InsertTestdataRecord :exec
INSERT INTO testdata_records (
    batch_id,
    pattern,
    entity_type,
    entity_id
) VALUES (
    $1, $2, $3, $4
);

-- name: ListTestdataRecordsByBatch :many
SELECT batch_id, pattern, entity_type, entity_id, created_at
FROM testdata_records
WHERE batch_id = $1
ORDER BY created_at DESC;

-- name: DeleteTestdataBatchRow :execrows
DELETE FROM testdata_batches
WHERE id = $1;

-- name: DeleteUsersByIDs :execrows
DELETE FROM users
WHERE id = ANY(sqlc.arg(ids)::uuid[]);

-- name: DeleteCustomRolesByIDs :execrows
DELETE FROM roles
WHERE id = ANY(sqlc.arg(ids)::uuid[])
  AND is_system = false;

-- name: DeleteDepartmentsByIDs :execrows
DELETE FROM departments
WHERE id = ANY(sqlc.arg(ids)::uuid[]);

-- name: DeleteRequestsByIDs :execrows
DELETE FROM requests
WHERE id = ANY(sqlc.arg(ids)::uuid[]);

-- name: DeleteRequestTypesByIDs :execrows
DELETE FROM request_types
WHERE id = ANY(sqlc.arg(ids)::uuid[]);

-- name: DeleteDelegationsByIDs :execrows
DELETE FROM delegations
WHERE id = ANY(sqlc.arg(ids)::uuid[]);

-- name: GetRequestIDByTitle :one
SELECT id
FROM requests
WHERE title = $1
ORDER BY created_at DESC
LIMIT 1;

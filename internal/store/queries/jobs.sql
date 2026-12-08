-- name: InsertJob :one
INSERT INTO jobs (
    id,
    type,
    payload,
    status,
    progress,
    created_by
) VALUES (
    $1, $2, $3, 'queued', $4, $5
)
RETURNING id, type, payload, status, progress, error, created_by, started_at, completed_at, created_at, updated_at;

-- name: GetJobByID :one
SELECT id, type, payload, status, progress, error, created_by, started_at, completed_at, created_at, updated_at
FROM jobs
WHERE id = $1;

-- name: ClaimNextQueuedJob :one
UPDATE jobs
SET status = 'running',
    started_at = now(),
    updated_at = now()
WHERE id = (
    SELECT j.id
    FROM jobs AS j
    WHERE j.type = $1 AND j.status = 'queued'
    ORDER BY j.created_at ASC
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
RETURNING id, type, payload, status, progress, error, created_by, started_at, completed_at, created_at, updated_at;

-- name: UpdateJobProgress :exec
UPDATE jobs
SET progress = $2,
    updated_at = now()
WHERE id = $1;

-- name: CompleteJob :exec
UPDATE jobs
SET status = 'completed',
    progress = $2,
    completed_at = now(),
    updated_at = now()
WHERE id = $1;

-- name: FailJob :exec
UPDATE jobs
SET status = 'failed',
    error = $2,
    completed_at = now(),
    updated_at = now()
WHERE id = $1;

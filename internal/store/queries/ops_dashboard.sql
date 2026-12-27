-- name: GetOpsSummaryCounts :one
SELECT
    (SELECT count(*)::bigint FROM requests WHERE status = 'in_review') AS in_review_requests,
    (SELECT count(*)::bigint FROM step_instances WHERE status = 'active' AND activated_at <= now() - interval '72 hours') AS stale_steps,
    (SELECT count(*)::bigint FROM departments WHERE is_active = true AND (primary_section_chief_id IS NULL OR primary_department_head_id IS NULL)) AS departments_missing_leaders,
    (SELECT count(*)::bigint FROM users WHERE is_active = true) AS active_users,
    (SELECT count(*)::bigint FROM audit_events) AS audit_event_count;

-- +goose Up
CREATE INDEX idx_audit_events_dept_occurred
    ON audit_events (department_id, occurred_at DESC, id DESC)
    WHERE department_id IS NOT NULL;

CREATE INDEX idx_audit_events_entity_occurred
    ON audit_events (entity_type, entity_id, occurred_at DESC, id DESC);

-- +goose Down
DROP INDEX IF EXISTS idx_audit_events_entity_occurred;
DROP INDEX IF EXISTS idx_audit_events_dept_occurred;

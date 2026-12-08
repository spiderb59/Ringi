-- +goose Up

-- 1. Append-only audit trail (FK-free UUID snapshot columns per ADR-015 / QA Q1).
CREATE TABLE audit_events (
    id BIGSERIAL PRIMARY KEY,
    public_id UUID UNIQUE NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    actor_kind TEXT NOT NULL CHECK (actor_kind IN ('user', 'system')),
    actor_id UUID NULL,
    on_behalf_of_id UUID NULL,
    department_id UUID NULL,
    event_type TEXT NOT NULL,
    entity_type TEXT NOT NULL,
    entity_id UUID NOT NULL,
    request_id UUID NULL,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    CHECK (actor_kind = 'system' OR actor_id IS NOT NULL)
);

CREATE INDEX idx_audit_events_occurred_at ON audit_events (occurred_at DESC, id DESC);
CREATE INDEX idx_audit_events_event_type ON audit_events (event_type);
CREATE INDEX idx_audit_events_actor_id ON audit_events (actor_id) WHERE actor_id IS NOT NULL;
CREATE INDEX idx_audit_events_request_id ON audit_events (request_id) WHERE request_id IS NOT NULL;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION forbid_audit_events_mutation()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    RAISE EXCEPTION 'audit_events is append-only: % is forbidden', TG_OP
        USING ERRCODE = '55000';
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER trg_audit_events_append_only
BEFORE UPDATE OR DELETE ON audit_events
FOR EACH ROW
EXECUTE FUNCTION forbid_audit_events_mutation();

-- 2. Async DB-backed jobs table (ADR-017 / QA Q3).
CREATE TABLE jobs (
    id UUID PRIMARY KEY,
    type TEXT NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    status TEXT NOT NULL CHECK (status IN ('queued', 'running', 'completed', 'failed')),
    progress JSONB NOT NULL DEFAULT '{}'::jsonb,
    error TEXT NULL,
    created_by UUID NULL,
    started_at TIMESTAMPTZ NULL,
    completed_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_jobs_claim ON jobs (type, status, created_at ASC);

-- 3. Dedicated test-data generation ledger (zero test columns on domain tables per ADR-015 / QA Q1).
CREATE TABLE testdata_batches (
    id UUID PRIMARY KEY,
    job_id UUID NULL REFERENCES jobs(id) ON DELETE SET NULL,
    pattern TEXT NOT NULL,
    seed BIGINT NOT NULL,
    requested_count INT NOT NULL CHECK (requested_count > 0),
    counts JSONB NOT NULL DEFAULT '{}'::jsonb,
    status TEXT NOT NULL CHECK (status IN ('queued', 'running', 'completed', 'failed')),
    created_by UUID NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ NULL
);

CREATE INDEX idx_testdata_batches_created_at ON testdata_batches (created_at DESC);

CREATE TABLE testdata_records (
    batch_id UUID NOT NULL REFERENCES testdata_batches(id) ON DELETE CASCADE,
    pattern TEXT NOT NULL,
    entity_type TEXT NOT NULL,
    entity_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (entity_type, entity_id)
);

CREATE INDEX idx_testdata_records_batch_id ON testdata_records (batch_id);

-- +goose Down
DROP TABLE IF EXISTS testdata_records;
DROP TABLE IF EXISTS testdata_batches;
DROP TABLE IF EXISTS jobs;
DROP TRIGGER IF EXISTS trg_audit_events_append_only ON audit_events;
DROP FUNCTION IF EXISTS forbid_audit_events_mutation();
DROP TABLE IF EXISTS audit_events;

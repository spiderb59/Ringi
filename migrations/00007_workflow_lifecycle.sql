-- +goose Up

-- 1. Approval requests with multi-cycle support and terminal withdrawn state (Q1=B, US-13B).
CREATE TABLE requests (
    id UUID PRIMARY KEY,
    request_number BIGSERIAL NOT NULL UNIQUE,
    request_type_id UUID NOT NULL REFERENCES request_types(id) ON DELETE RESTRICT,
    applicant_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    department_id UUID NOT NULL REFERENCES departments(id) ON DELETE RESTRICT,
    title TEXT NOT NULL CHECK (btrim(title) <> ''),
    amount_yen BIGINT NULL CHECK (amount_yen IS NULL OR amount_yen >= 0),
    details TEXT NOT NULL DEFAULT '',
    field_values JSONB NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(field_values) = 'object'),
    status TEXT NOT NULL CHECK (status IN ('draft', 'in_review', 'returned', 'approved', 'rejected', 'withdrawn')),
    cycle INT NOT NULL DEFAULT 1 CHECK (cycle >= 1),
    active_step_id UUID NULL,
    withdraw_reason TEXT NULL CHECK (withdraw_reason IS NULL OR char_length(btrim(withdraw_reason)) >= 10),
    submitted_at TIMESTAMPTZ NULL,
    decided_at TIMESTAMPTZ NULL,
    withdrawn_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (status <> 'withdrawn' OR (withdraw_reason IS NOT NULL AND char_length(btrim(withdraw_reason)) >= 10))
);

CREATE INDEX idx_requests_applicant ON requests (applicant_id, created_at DESC, id DESC);
CREATE INDEX idx_requests_department ON requests (department_id, status, created_at DESC, id DESC);
CREATE INDEX idx_requests_type ON requests (request_type_id);
CREATE INDEX idx_requests_status ON requests (status, updated_at DESC, id DESC);

-- 2. Immutable-history step instances snapshotted at submit/resubmit time.
-- Enforces substantive >= 10 trimmed char comments on returned/rejected decisions at the DB boundary.
CREATE TABLE step_instances (
    id UUID PRIMARY KEY,
    request_id UUID NOT NULL REFERENCES requests(id) ON DELETE CASCADE,
    cycle INT NOT NULL CHECK (cycle >= 1),
    position INT NOT NULL CHECK (position > 0),
    name_ja TEXT NOT NULL CHECK (btrim(name_ja) <> ''),
    name_en TEXT NOT NULL CHECK (btrim(name_en) <> ''),
    target_kind TEXT NOT NULL CHECK (target_kind IN ('user', 'role')),
    target_role TEXT NULL,
    assignee_user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    acted_by_user_id UUID NULL REFERENCES users(id) ON DELETE RESTRICT,
    status TEXT NOT NULL CHECK (status IN ('pending', 'active', 'approved', 'returned', 'rejected', 'cancelled')),
    comment TEXT NULL,
    activated_at TIMESTAMPTZ NULL,
    decided_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (request_id, cycle, position),
    CHECK (status NOT IN ('returned', 'rejected') OR (comment IS NOT NULL AND char_length(btrim(comment)) >= 10))
);

CREATE INDEX idx_step_instances_pending ON step_instances (assignee_user_id, activated_at ASC, id ASC)
    WHERE status = 'active';
CREATE INDEX idx_step_instances_request ON step_instances (request_id, cycle ASC, position ASC);

-- 3. Read-only Watchers / CC (参考共有).
CREATE TABLE request_watchers (
    request_id UUID NOT NULL REFERENCES requests(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    added_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (request_id, user_id)
);

CREATE INDEX idx_request_watchers_user ON request_watchers (user_id, created_at DESC);

-- 4. Immutable discussion comments on requests.
CREATE TABLE comments (
    id UUID PRIMARY KEY,
    request_id UUID NOT NULL REFERENCES requests(id) ON DELETE CASCADE,
    author_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    body TEXT NOT NULL CHECK (btrim(body) <> ''),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_comments_request ON comments (request_id, created_at ASC, id ASC);

-- +goose Down

DROP TABLE IF EXISTS comments;
DROP TABLE IF EXISTS request_watchers;
DROP TABLE IF EXISTS step_instances;
DROP TABLE IF EXISTS requests;

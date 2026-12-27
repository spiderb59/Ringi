-- +goose Up

-- 1. Request types catalog (data-driven forms and amount policies, ADR-006).
CREATE TABLE request_types (
    id UUID PRIMARY KEY,
    code TEXT NOT NULL UNIQUE CHECK (code = btrim(code) AND code <> ''),
    name_ja TEXT NOT NULL CHECK (btrim(name_ja) <> ''),
    name_en TEXT NOT NULL CHECK (btrim(name_en) <> ''),
    description_ja TEXT NOT NULL DEFAULT '',
    description_en TEXT NOT NULL DEFAULT '',
    amount_policy TEXT NOT NULL CHECK (amount_policy IN ('required', 'optional', 'none')),
    field_defs JSONB NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(field_defs) = 'array'),
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_request_types_active ON request_types (is_active, code);

-- 2. Ordered approval workflow steps with optional Yen threshold rule as data (Q3=A).
-- Self-approval prohibition (Q2=B) and leader existence checks are enforced in internal/catalog.
CREATE TABLE workflow_steps (
    id UUID PRIMARY KEY,
    request_type_id UUID NOT NULL REFERENCES request_types(id) ON DELETE CASCADE,
    position INT NOT NULL CHECK (position > 0),
    name_ja TEXT NOT NULL CHECK (btrim(name_ja) <> ''),
    name_en TEXT NOT NULL CHECK (btrim(name_en) <> ''),
    target_kind TEXT NOT NULL CHECK (target_kind IN ('user', 'role')),
    target_user_id UUID NULL REFERENCES users(id) ON DELETE RESTRICT,
    target_role TEXT NULL CHECK (
        target_role IS NULL OR target_role IN (
            'applicant_section_chief',
            'applicant_department_head',
            'finance_approver'
        )
    ),
    min_amount_yen BIGINT NULL CHECK (min_amount_yen IS NULL OR min_amount_yen >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (request_type_id, position),
    CHECK (
        (target_kind = 'user' AND target_user_id IS NOT NULL AND target_role IS NULL)
        OR (target_kind = 'role' AND target_role IS NOT NULL AND target_user_id IS NULL)
    )
);

CREATE INDEX idx_workflow_steps_request_type ON workflow_steps (request_type_id, position);
CREATE INDEX idx_workflow_steps_target_user ON workflow_steps (target_user_id) WHERE target_user_id IS NOT NULL;

-- +goose Down

DROP TABLE IF EXISTS workflow_steps;
DROP TABLE IF EXISTS request_types;

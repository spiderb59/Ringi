-- +goose Up
-- +goose StatementBegin

CREATE TABLE delegations (
    id           UUID PRIMARY KEY,
    principal_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    delegate_id  UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    starts_at    TIMESTAMPTZ NOT NULL,
    ends_at      TIMESTAMPTZ NOT NULL,
    reason       TEXT NOT NULL DEFAULT '',
    revoked_at   TIMESTAMPTZ,
    created_by   UUID NOT NULL REFERENCES users(id),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_delegations_not_self CHECK (principal_id <> delegate_id),
    CONSTRAINT chk_delegations_window CHECK (ends_at > starts_at)
);

CREATE INDEX idx_delegations_principal_active
    ON delegations (principal_id, starts_at, ends_at)
    WHERE revoked_at IS NULL;

CREATE INDEX idx_delegations_delegate_active
    ON delegations (delegate_id, starts_at, ends_at)
    WHERE revoked_at IS NULL;

ALTER TABLE step_instances
    ADD COLUMN acted_on_behalf_of_id UUID REFERENCES users(id),
    ADD COLUMN reminded_at TIMESTAMPTZ;

CREATE INDEX idx_step_instances_stale_reminders
    ON step_instances (activated_at)
    WHERE status = 'active' AND reminded_at IS NULL;

CREATE TABLE notifications (
    id         UUID PRIMARY KEY,
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    event_type TEXT NOT NULL,
    request_id UUID REFERENCES requests(id) ON DELETE CASCADE,
    title_ja   TEXT NOT NULL,
    title_en   TEXT NOT NULL,
    body_ja    TEXT NOT NULL DEFAULT '',
    body_en    TEXT NOT NULL DEFAULT '',
    read_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_notifications_user_created
    ON notifications (user_id, created_at DESC, id DESC);

CREATE INDEX idx_notifications_user_unread
    ON notifications (user_id)
    WHERE read_at IS NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS notifications;

DROP INDEX IF EXISTS idx_step_instances_stale_reminders;
ALTER TABLE step_instances
    DROP COLUMN IF EXISTS reminded_at,
    DROP COLUMN IF EXISTS acted_on_behalf_of_id;

DROP TABLE IF EXISTS delegations;

-- +goose StatementEnd

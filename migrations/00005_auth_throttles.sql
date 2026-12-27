-- +goose Up
-- Per-account authentication throttle state shared across instances (multi-instance backstop for A2).
CREATE TABLE auth_throttles (
    scope TEXT NOT NULL CHECK (scope IN ('login_email', 'password_change_user')),
    key_hash BYTEA NOT NULL CHECK (octet_length(key_hash) = 32),
    failures INT NOT NULL DEFAULT 0 CHECK (failures >= 0),
    window_start TIMESTAMPTZ NOT NULL,
    locked_until TIMESTAMPTZ NULL,
    PRIMARY KEY (scope, key_hash)
);

-- +goose Down
DROP TABLE IF EXISTS auth_throttles;

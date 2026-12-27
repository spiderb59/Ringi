-- +goose Up

-- 1. Multi-department organisation (ADR-004).
-- Primary leader FKs are added after users is created to break the circular dependency cleanly.
CREATE TABLE departments (
    id UUID PRIMARY KEY,
    code TEXT NOT NULL UNIQUE CHECK (code = btrim(code) AND code <> ''),
    name_ja TEXT NOT NULL CHECK (btrim(name_ja) <> ''),
    name_en TEXT NOT NULL CHECK (btrim(name_en) <> ''),
    primary_section_chief_id UUID NULL,
    primary_department_head_id UUID NULL,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_departments_active ON departments (is_active, code);

-- 2. Users classified by department, tier, and optional same-department upward reporting link (ADR-004, ADR-005).
-- Cross-department reports_to_id and tier-inversion rules are enforced in internal/org.
CREATE TABLE users (
    id UUID PRIMARY KEY,
    email TEXT NOT NULL CHECK (email = btrim(email) AND email <> ''),
    password_hash TEXT NOT NULL CHECK (password_hash <> ''),
    display_name_ja TEXT NOT NULL CHECK (btrim(display_name_ja) <> ''),
    display_name_en TEXT NOT NULL CHECK (btrim(display_name_en) <> ''),
    department_id UUID NOT NULL REFERENCES departments(id) ON DELETE RESTRICT,
    department_tier TEXT NOT NULL CHECK (department_tier IN ('employee', 'manager', 'department_head')),
    reports_to_id UUID NULL REFERENCES users(id) ON DELETE SET NULL,
    is_finance_approver BOOLEAN NOT NULL DEFAULT false,
    locale TEXT NOT NULL DEFAULT 'ja' CHECK (locale IN ('ja', 'en')),
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (reports_to_id IS NULL OR reports_to_id <> id)
);

CREATE UNIQUE INDEX uq_users_email_lower ON users (lower(email));
CREATE INDEX idx_users_department_tier ON users (department_id, department_tier) WHERE is_active;
CREATE INDEX idx_users_reports_to ON users (reports_to_id) WHERE reports_to_id IS NOT NULL;
CREATE INDEX idx_users_finance_approver ON users (id) WHERE is_active AND is_finance_approver;

ALTER TABLE departments
    ADD CONSTRAINT fk_departments_primary_section_chief
        FOREIGN KEY (primary_section_chief_id) REFERENCES users(id) ON DELETE SET NULL,
    ADD CONSTRAINT fk_departments_primary_department_head
        FOREIGN KEY (primary_department_head_id) REFERENCES users(id) ON DELETE SET NULL;

-- 3. Managed RBAC roles, permissions, and mappings (ADR-004).
CREATE TABLE roles (
    id UUID PRIMARY KEY,
    code TEXT NOT NULL UNIQUE CHECK (code = btrim(code) AND code <> ''),
    name_ja TEXT NOT NULL CHECK (btrim(name_ja) <> ''),
    name_en TEXT NOT NULL CHECK (btrim(name_en) <> ''),
    description_ja TEXT NOT NULL DEFAULT '',
    description_en TEXT NOT NULL DEFAULT '',
    is_system BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE permissions (
    code TEXT PRIMARY KEY CHECK (code = btrim(code) AND code <> ''),
    description_ja TEXT NOT NULL,
    description_en TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE role_permissions (
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_code TEXT NOT NULL REFERENCES permissions(code) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (role_id, permission_code)
);

CREATE INDEX idx_role_permissions_permission_code ON role_permissions (permission_code);

CREATE TABLE user_roles (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE RESTRICT,
    assigned_by UUID NULL REFERENCES users(id) ON DELETE SET NULL,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, role_id)
);

CREATE INDEX idx_user_roles_role_id ON user_roles (role_id);

-- 4. Self-service WebAuthn Passkeys (ADR-003).
-- sign_count uses BIGINT so the full unsigned uint32 WebAuthn counter range fits without overflow.
CREATE TABLE webauthn_credentials (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    credential_id BYTEA NOT NULL UNIQUE,
    public_key BYTEA NOT NULL,
    sign_count BIGINT NOT NULL DEFAULT 0 CHECK (sign_count >= 0),
    aaguid UUID NULL,
    attestation_type TEXT NOT NULL DEFAULT '',
    transports TEXT[] NOT NULL DEFAULT '{}',
    backup_eligible BOOLEAN NOT NULL DEFAULT false,
    backup_state BOOLEAN NOT NULL DEFAULT false,
    label TEXT NOT NULL DEFAULT '',
    last_used_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_webauthn_credentials_user_id ON webauthn_credentials (user_id);

-- 5. Pre-auth 2fa_pending challenges: Email OTP & WebAuthn ceremonies (ADR-003).
-- Raw pre-auth tokens and OTP codes are never stored; only SHA-256 digests are persisted.
CREATE TABLE auth_challenges (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('email_otp', 'webauthn_login', 'webauthn_register')),
    token_hash BYTEA NOT NULL UNIQUE,
    otp_hash BYTEA NULL,
    ceremony_data JSONB NULL,
    attempts INT NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    max_attempts INT NOT NULL DEFAULT 5 CHECK (max_attempts > 0),
    resend_count INT NOT NULL DEFAULT 0 CHECK (resend_count >= 0),
    last_sent_at TIMESTAMPTZ NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    consumed_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (kind <> 'email_otp' OR otp_hash IS NOT NULL)
);

CREATE INDEX idx_auth_challenges_user_active
    ON auth_challenges (user_id, kind, expires_at DESC)
    WHERE consumed_at IS NULL;
CREATE INDEX idx_auth_challenges_expires_at ON auth_challenges (expires_at);

-- 6. Authenticated post-2FA httpOnly cookie sessions (ADR-003).
-- token_hash stores the SHA-256 digest of the opaque session cookie.
CREATE TABLE sessions (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash BYTEA NOT NULL UNIQUE,
    csrf_token TEXT NOT NULL CHECK (csrf_token <> ''),
    auth_method TEXT NOT NULL CHECK (auth_method IN ('email_otp', 'passkey')),
    user_agent TEXT NOT NULL DEFAULT '',
    ip_address TEXT NOT NULL DEFAULT '',
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_sessions_user_active
    ON sessions (user_id, expires_at DESC)
    WHERE revoked_at IS NULL;
CREATE INDEX idx_sessions_expires_at ON sessions (expires_at);

-- +goose Down
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS auth_challenges;
DROP TABLE IF EXISTS webauthn_credentials;
DROP TABLE IF EXISTS user_roles;
DROP TABLE IF EXISTS role_permissions;
DROP TABLE IF EXISTS permissions;
DROP TABLE IF EXISTS roles;
ALTER TABLE IF EXISTS departments
    DROP CONSTRAINT IF EXISTS fk_departments_primary_section_chief,
    DROP CONSTRAINT IF EXISTS fk_departments_primary_department_head;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS departments;

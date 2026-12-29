# Database Schema — Ringi

## Migrations `00001` – `00005` (Foundation, Auth, Org, RBAC & Throttles)

- `00001_init_system_meta.sql`: `system_meta` key-value metadata table (also stores optional `org.tier_labels` JSON override).
- `00002_qa_foundation.sql`:
  - `audit_events`: strictly append-only audit ledger (`BEFORE UPDATE OR DELETE` trigger `forbid_audit_events_mutation()`). Uses **FK-free UUID snapshot columns** (`actor_id`, `on_behalf_of_id`, `department_id`, `request_id`, `entity_id`) so testdata batch cleanup never conflicts with the append-only trigger (`ADR-015`).
  - `jobs`: DB-backed async job queue (`testdata.generate`).
  - `testdata_batches` & `testdata_records`: isolated batch tracking ledger (zero test columns on domain tables).
- `00003_auth_org_rbac.sql`:
  - `departments`: multi-department directory with optional `primary_section_chief_id` and `primary_department_head_id` leader references (circular FKs added via `ALTER TABLE`).
  - `users`: multi-department user accounts with case-insensitive unique email (`uq_users_email_lower`), `argon2id` PHC password hash, `department_tier` (`employee` < `manager` < `department_head`), optional same-department `reports_to_id`, `is_finance_approver`, and `locale` (`ja`/`en`).
  - `roles`, `permissions`, `role_permissions`, `user_roles`: DB-backed managed RBAC (`is_system` protects built-in roles).
  - `webauthn_credentials`: passkey credentials with `BIGINT sign_count`, `backup_eligible`, `backup_state`, and owner scoping.
  - `auth_challenges`: hashed Email OTP (`otp_hash`) and WebAuthn ceremony challenges (`kind`, `expires_at`, `attempts`).
  - `sessions`: opaque SHA-256 `token_hash` session store with `auth_method`, `revoked_at`, and `last_seen_at`.
- `00004_hash_csrf_token.sql`:
  - Replaces plaintext `sessions.csrf_token` with domain-separated SHA-256 `csrf_token_hash BYTEA` (`chk_sessions_csrf_token_hash_len` enforcing 32 bytes) so database dumps never expose usable CSRF tokens.
- `00005_auth_throttles.sql`:
  - `auth_throttles(scope, key_hash, failures, window_start, locked_until)`: shared PostgreSQL per-account throttle state (`login_email` and `password_change_user` scopes keyed by 32-byte SHA-256 `key_hash`).

```mermaid
erDiagram
    SYSTEM_META {
        text key PK
        text value
        timestamptz updated_at
    }
    JOBS ||--o{ TESTDATA_BATCHES : "executes"
    TESTDATA_BATCHES ||--o{ TESTDATA_RECORDS : "tracks generated entities"
    DEPARTMENTS ||--o{ USERS : "contains"
    USERS ||--o{ USER_ROLES : "assigned"
    ROLES ||--o{ USER_ROLES : "granted to"
    ROLES ||--o{ ROLE_PERMISSIONS : "includes"
    PERMISSIONS ||--o{ ROLE_PERMISSIONS : "belongs to"
    USERS ||--o{ WEBAUTHN_CREDENTIALS : "registers"
    USERS ||--o{ AUTH_CHALLENGES : "completes 2FA"
    USERS ||--o{ SESSIONS : "holds"

    DEPARTMENTS {
        uuid id PK
        text code UK
        text name_ja
        text name_en
        uuid primary_section_chief_id FK
        uuid primary_department_head_id FK
        boolean is_active
    }
    USERS {
        uuid id PK
        text email UK
        text password_hash
        text display_name_ja
        text display_name_en
        uuid department_id FK
        text department_tier
        uuid reports_to_id FK
        boolean is_finance_approver
        boolean is_active
        text locale
    }
    ROLES {
        uuid id PK
        text code UK
        text name_ja
        text name_en
        boolean is_system
    }
    PERMISSIONS {
        text code PK
        text description_ja
        text description_en
    }
    ROLE_PERMISSIONS {
        uuid role_id FK
        text permission_code FK
    }
    USER_ROLES {
        uuid user_id FK
        uuid role_id FK
    }
    WEBAUTHN_CREDENTIALS {
        uuid id PK
        uuid user_id FK
        bytea credential_id UK
        bytea public_key
        bigint sign_count
        boolean backup_eligible
        boolean backup_state
        text label
        timestamptz last_used_at
    }
    AUTH_CHALLENGES {
        uuid id PK
        uuid user_id FK
        text kind
        bytea token_hash UK
        bytea otp_hash
        int attempts
        timestamptz expires_at
        timestamptz consumed_at
    }
    SESSIONS {
        uuid id PK
        uuid user_id FK
        bytea token_hash UK
        bytea csrf_token_hash
        text auth_method
        timestamptz expires_at
        timestamptz revoked_at
    }
    AUTH_THROTTLES {
        text scope PK
        bytea key_hash PK
        int failures
        timestamptz window_start
        timestamptz locked_until
    }
    AUDIT_EVENTS {
        bigserial id PK
        uuid public_id UK
        timestamptz occurred_at
        text actor_kind
        uuid actor_id
        uuid on_behalf_of_id
        uuid department_id
        text event_type
        text entity_type
        uuid entity_id
        uuid request_id
        jsonb metadata
    }
```

## Migration `00006_request_types_and_chains.sql` (Unit 3)

Adds data-driven request-type definitions and ordered approval workflow steps (`Q3=A` built-in role targets and optional `min_amount_yen` inclusive threshold rule). Self-approval prohibition (`Q2=B`) is enforced in `internal/catalog`.

```mermaid
erDiagram
    REQUEST_TYPES ||--o{ WORKFLOW_STEPS : "has ordered steps"
    USERS ||--o{ WORKFLOW_STEPS : "optional target_user_id"
    REQUEST_TYPES ||--o{ REQUESTS : "instantiates"
    REQUESTS ||--o{ STEP_INSTANCES : "snapshots cycles"
    REQUESTS ||--o{ REQUEST_WATCHERS : "cc read-only"
    REQUESTS ||--o{ COMMENTS : "records discussion"
    REQUESTS ||--o{ NOTIFICATIONS : "optional request_id"
    USERS ||--o{ DELEGATIONS : "principal / delegate"
    USERS ||--o{ NOTIFICATIONS : "receives"

    REQUEST_TYPES {
        uuid id PK
        text code UK
        text name_ja
        text name_en
        text description_ja
        text description_en
        text amount_policy
        jsonb field_defs
        boolean is_active
        timestamptz created_at
        timestamptz updated_at
    }
    WORKFLOW_STEPS {
        uuid id PK
        uuid request_type_id FK
        int position
        text name_ja
        text name_en
        text target_kind
        uuid target_user_id FK
        text target_role
        bigint min_amount_yen
        timestamptz created_at
        timestamptz updated_at
    }
    REQUESTS {
        uuid id PK
        bigint request_number UK
        uuid request_type_id FK
        uuid applicant_id FK
        uuid department_id FK
        text title
        bigint amount_yen
        text details
        jsonb field_values
        text status
        int cycle
        uuid active_step_id
        text withdraw_reason
        timestamptz submitted_at
        timestamptz decided_at
        timestamptz withdrawn_at
        timestamptz created_at
        timestamptz updated_at
    }
    STEP_INSTANCES {
        uuid id PK
        uuid request_id FK
        int cycle
        int position
        text name_ja
        text name_en
        text target_kind
        text target_role
        uuid assignee_user_id FK
        uuid acted_by_user_id FK
        uuid acted_on_behalf_of_id FK
        text status
        text comment
        timestamptz activated_at
        timestamptz decided_at
        timestamptz reminded_at
        timestamptz created_at
        timestamptz updated_at
    }
    DELEGATIONS {
        uuid id PK
        uuid principal_id FK
        uuid delegate_id FK
        timestamptz starts_at
        timestamptz ends_at
        text reason
        timestamptz revoked_at
        uuid created_by FK
        timestamptz created_at
        timestamptz updated_at
    }
    NOTIFICATIONS {
        uuid id PK
        uuid user_id FK
        text event_type
        uuid request_id FK
        text title_ja
        text title_en
        text body_ja
        text body_en
        timestamptz read_at
        timestamptz created_at
    }
    REQUEST_WATCHERS {
        uuid request_id PK, FK
        uuid user_id PK, FK
        uuid added_by FK
        timestamptz created_at
    }
    COMMENTS {
        uuid id PK
        uuid request_id FK
        uuid author_id FK
        text body
        timestamptz created_at
    }
```

## Workflow Lifecycle Tables (`migrations/00007_workflow_lifecycle.sql`)

- `requests`: Tracks the lifecycle (`draft`, `in_review`, `returned`, `approved`, `rejected`, `withdrawn`), current `cycle`, and DB check enforcing `char_length(btrim(withdraw_reason)) >= 10` on `withdrawn`.
- `step_instances`: Immutable per-cycle snapshot of resolved approval steps with DB check enforcing `char_length(btrim(comment)) >= 10` on `returned`/`rejected`.
- `request_watchers`: Read-only CC/watcher grants (`request_id`, `user_id`, `added_by`); removing a watcher immediately returns `404` on future reads.
- `comments`: Discussion entries restricted to active participants (pure auditors remain read-only `403`).

## Delegations & Notifications Tables (`migrations/00008_delegations_and_notifications.sql`)

- `delegations`: Time-bounded proxy grants (`[starts_at, ends_at)`), DB checks forbidding self-delegation and inverted windows, soft revocation via `revoked_at`.
- `step_instances`: Extended with `acted_on_behalf_of_id` (proxy attribution) and `reminded_at` (idempotent stale-step reminder guard).
- `notifications`: Per-user persistent bilingual notification stream with partial index on `read_at IS NULL` for fast unread counts.

## Audit Explorer Indexes (`migrations/00009_audit_indexes.sql`)

- `idx_audit_events_dept_occurred`: Composite index `(department_id, occurred_at DESC, id DESC)` supporting departmental Audit Explorer pagination.
- `idx_audit_events_entity_occurred`: Composite index `(entity_type, entity_id, occurred_at DESC, id DESC)` supporting entity timeline lookups.

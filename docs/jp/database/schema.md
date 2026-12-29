# データベーススキーマ — Ringi

## マイグレーション `00001` – `00005`（システム基盤・認証・組織・RBAC・スロットル）

- `00001_init_system_meta.sql`: キーバリュー形式の `system_meta` テーブル（任意の `org.tier_labels` JSON 上書きも保持）。
- `00002_qa_foundation.sql`:
  - `audit_events`: 厳格な追記専用監査ログ（`BEFORE UPDATE OR DELETE` トリガー `forbid_audit_events_mutation()`）。**外部キーを持たない UUID スナップショット列**（`actor_id`, `on_behalf_of_id`, `department_id`, `request_id`, `entity_id`）を使用し、テストデータ削除と衝突しません（`ADR-015`）。
  - `jobs`: DB バックエンドの非同期ジョブキュー（`testdata.generate`）。
  - `testdata_batches` / `testdata_records`: 業務テーブルにテスト列を一切持たせない独立バッチ台帳。
- `00003_auth_org_rbac.sql`:
  - `departments`: 複数部署テーブル（循環 FK となる `primary_section_chief_id` / `primary_department_head_id` は `ALTER TABLE` で付与）。
  - `users`: 大文字小文字非依存ユニークメール（`uq_users_email_lower`）、`argon2id` PHC パスワードハッシュ、`department_tier`（`employee` < `manager` < `department_head`）、同一部署内の任意 `reports_to_id`、`is_finance_approver`、`locale`（`ja`/`en`）。
  - `roles`, `permissions`, `role_permissions`, `user_roles`: DB 管理 RBAC（`is_system` で組込ロールを保護）。
  - `webauthn_credentials`: パスキー資格情報（`BIGINT sign_count`、`backup_eligible`、`backup_state`、所有者スコープ）。
  - `auth_challenges`: ハッシュ化メール OTP（`otp_hash`）および WebAuthn セレモニーチャレンジ。
  - `sessions`: SHA-256 `token_hash` ベースのセッション管理（`auth_method`、`revoked_at`、`last_seen_at`）。
- `00004_hash_csrf_token.sql`:
  - `sessions` の平文 `csrf_token` を廃止し、ドメイン分離付き SHA-256 `csrf_token_hash BYTEA`（32 バイト固定長制約 `chk_sessions_csrf_token_hash_len`）へ移行。DB ダンプから有効な CSRF トークンが復元されるリスクを排除。
- `00005_auth_throttles.sql`:
  - `auth_throttles(scope, key_hash, failures, window_start, locked_until)`: マルチインスタンス環境向けのアカウント単位認証スロットル台帳（`login_email` / `password_change_user` スコープ、32 バイト SHA-256 `key_hash` 主キー）。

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

## マイグレーション `00006_request_types_and_chains.sql`（Unit 3）

データ駆動の申請種別定義と順序付き承認ステップ（`Q3=A` 組み込みロールターゲットおよび任意の `min_amount_yen` 以上条件）を追加します。自己承認禁止（`Q2=B`）は `internal/catalog` で強制されます。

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

## ワークフローライフサイクルテーブル（`migrations/00007_workflow_lifecycle.sql`）

- `requests`: 申請状態（`draft`、`in_review`、`returned`、`approved`、`rejected`、`withdrawn`）と現在の `cycle` を管理し、`withdrawn` 時は `char_length(btrim(withdraw_reason)) >= 10` の DB チェックを強制。
- `step_instances`: 解決済み承認ルートをサイクルごとに不変スナップショットとして保持し、`returned`／`rejected` 時は `char_length(btrim(comment)) >= 10` の DB チェックを強制。
- `request_watchers`: 読み取り専用の参考共有（CC）付与テーブル（削除後は即座に `404`）。
- `comments`: 関係者向けの議論コメント（監査役は読み取り専用のため `403`）。

## 代理承認・通知テーブル（`migrations/00008_delegations_and_notifications.sql`）

- `delegations`: 期間限定の代理承認権限（`[starts_at, ends_at)`）。自己委任禁止・終了時刻 > 開始時刻の DB チェックおよび `revoked_at` による即時失効を保持。
- `step_instances`: `acted_on_behalf_of_id`（代理承認者帰属）と `reminded_at`（滞留リマインダーの冪等送信ガード）を追加。
- `notifications`: ユーザー別の日英通知ストリーム（未読件数高速取得用 `read_at IS NULL` 部分インデックス付き）。

## 監査ログ検索インデックス（`migrations/00009_audit_indexes.sql`）

- `idx_audit_events_dept_occurred`: 部署別監査ログ検索向けの複合インデックス `(department_id, occurred_at DESC, id DESC)`。
- `idx_audit_events_entity_occurred`: エンティティ別履歴検索向けの複合インデックス `(entity_type, entity_id, occurred_at DESC, id DESC)`。

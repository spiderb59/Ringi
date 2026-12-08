# データベーススキーマ — Ringi

## マイグレーション `00001` 〜 `00002`

- `00001_init_system_meta.sql`: `system_meta` システムメタデータテーブル。
- `00002_qa_foundation.sql`:
  - `audit_events`: 厳格な追記専用監査テーブル（`BEFORE UPDATE OR DELETE` トリガー `forbid_audit_events_mutation()` により更新・削除を禁止）。`ADR-015` に基づき、実行者・対象エンティティ等の参照列（`actor_id`, `on_behalf_of_id`, `department_id`, `request_id`, `entity_id`）を **外部キー制約なしの UUID スナップショット列** とすることで、バッチ削除時も監査履歴を破壊せずトリガー競合を起こさない。
  - `jobs`: DB バックエンドの非同期ジョブテーブル（`testdata.generate` 等）。
  - `testdata_batches` & `testdata_records`: ドメインテーブルを汚染しない独立テストデータ台帳。

```mermaid
erDiagram
    SYSTEM_META {
        text key PK
        text value
        timestamptz updated_at
    }
    JOBS ||--o{ TESTDATA_BATCHES : "executes"
    TESTDATA_BATCHES ||--o{ TESTDATA_RECORDS : "tracks generated entities"
    JOBS {
        uuid id PK
        text type
        jsonb payload
        text status
        jsonb progress
        text error
        uuid created_by
        timestamptz started_at
        timestamptz completed_at
        timestamptz created_at
        timestamptz updated_at
    }
    TESTDATA_BATCHES {
        uuid id PK
        uuid job_id FK
        text pattern
        bigint seed
        int requested_count
        jsonb counts
        text status
        uuid created_by
        timestamptz created_at
        timestamptz completed_at
    }
    TESTDATA_RECORDS {
        uuid batch_id FK
        text pattern
        text entity_type PK
        uuid entity_id PK
        timestamptz created_at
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

# Database Schema — Ringi

## Migrations `00001` – `00002`

- `00001_init_system_meta.sql`: `system_meta` key-value metadata table.
- `00002_qa_foundation.sql`:
  - `audit_events`: strictly append-only audit ledger (`BEFORE UPDATE OR DELETE` trigger `forbid_audit_events_mutation()`). Uses **FK-free UUID snapshot columns** (`actor_id`, `on_behalf_of_id`, `department_id`, `request_id`, `entity_id`) so testdata batch cleanup never conflicts with the append-only trigger (`ADR-015`).
  - `jobs`: DB-backed async job queue (`testdata.generate`, later v2 jobs).
  - `testdata_batches` & `testdata_records`: isolated batch tracking ledger (zero test columns on business tables).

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

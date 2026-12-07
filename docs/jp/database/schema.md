# データベーススキーマ — Ringi

## マイグレーション `00001_init_system_meta.sql`

```mermaid
erDiagram
    SYSTEM_META {
        text key PK
        text value
        timestamptz updated_at
    }
```

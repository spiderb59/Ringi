# システムアーキテクチャ — Ringi

## 1. ローカル開発（Dev）および独立 QA 環境の並列構成

Dev（`compose.yaml`）と QA（`compose.qa.yaml`、プロジェクト名 `ringi-qa`、`.env.qa`）は、コンテナ・プロセス・メールボックス・PostgreSQL ボリューム（`ringi_pg_data` と `ringi_qa`）を完全分離した状態で同一マシン上に同時稼働できる。Swagger UI（`:8081`）は Dev 側の 1 インスタンスで両環境を対象とし、各アプリバイナリも自身の埋め込み契約を `GET /api/openapi.yaml` で配信する。

```mermaid
flowchart TB
    subgraph Dev["Dev スタック (compose.yaml)"]
        Vite["Vite 開発サーバー (:5173)\nmake fe-dev (:8080) | make fe-qa (:8090)"] --> AppDev["Go Echo v5 (:8080)\nAPP_ENV=development\nTESTDATA_ENABLED=off"]
        Swagger["共有 Swagger UI (:8081)"] --> AppDev
        AppDev --> PGDev[("PostgreSQL 17 (:5434)\nvol: ringi_pg_data")]
        AppDev --> MailDev["Mailpit (:8025 UI / :1025 SMTP)"]
    end

    subgraph QA["独立 QA スタック (compose.qa.yaml / ringi-qa)"]
        PW["Playwright 並列ワーカー\nworker{n}@qa.local"] --> AppQA["Go Echo v5 (:8090)\nAPP_ENV=qa\nTESTDATA_ENABLED=on\n+ 非同期 Journey ワーカー"]
        Swagger --> AppQA
        PW -->|"OTP 取得・受信箱クリア"| MailQA["Mailpit QA (:8026 UI / :1026 SMTP)"]
        AppQA --> PGQA[("PostgreSQL 17 (:5435)\nvol: ringi_qa")]
        AppQA --> MailQA
    end
```

## 2. QA バナーおよびテストデータ生成ワーカーのフロー

```mermaid
sequenceDiagram
    participant SPA as Vue 3 SPA / Playwright
    participant API as Echo v5 (/api/v1)
    participant DB as PostgreSQL (jobs, ledger, audit_events)
    participant W as 非同期 Testdata ワーカー (TESTDATA_ENABLED=on)

    SPA->>API: GET /api/v1/meta
    API-->>SPA: { product_name, version, default_locale, environment: "qa" }
    Note over SPA: 朱色 "QA ENVIRONMENT" バナー表示 + タイトル末尾 "(QA)" 付与
    SPA->>API: POST /api/v1/admin/dev-tools/testdata/generate
    API->>DB: jobs + testdata_batches + audit_events (triggered) 登録
    API-->>SPA: 202 Accepted { job_id, batch_id }
    W->>DB: キュー内ジョブ取得 (FOR UPDATE SKIP LOCKED)
    W->>DB: 実サービス Journey 実行 (Clock + Cast) + testdata_records 記録 + audit_events 追記
```

## 3. 本番想定構成

- `web/dist`、`migrations/*.sql`、`api/openapi.yaml`、`docs/{en,jp}` を `//go:embed` で統合した単一静的 Go バイナリ（`gcr.io/distroless/static-debian12:nonroot`）を TLS イングレス配下で稼働。
- `APP_ENV=production`、`TESTDATA_ENABLED=off`（テストデータ生成ワーカーは起動せず、`/api/v1/admin/dev-tools/testdata/*` はすべて `404` を返し、CORS も無効）。
- マネージド PostgreSQL 17 に対し起動時に埋め込み `goose` マイグレーションを適用。

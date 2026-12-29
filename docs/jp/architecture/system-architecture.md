# システムアーキテクチャ — Ringi

## 1. ローカル Dev と隔離 QA 環境の並列構成

Dev（`compose.yaml`）と QA（`compose.qa.yaml`、プロジェクト `ringi-qa`、`.env.qa`）は完全に分離されたコンテナ・プロセス・メールボックス・PostgreSQL ボリューム（`ringi_pg_data` と `ringi_qa`）で同一マシン上に同時起動できます。共有 Swagger UI（`:8081`）が両環境を参照し、各アプリバイナリは組み込みの OpenAPI 3.1 仕様を `GET /api/openapi.yaml` で配信します。

```mermaid
flowchart TB
    subgraph Dev["Dev Stack (compose.yaml)"]
        Vite["Vite Dev Server (:5173)\nmake fe-dev (:8080) | make fe-qa (:8090)"] --> AppDev["Go Echo v5 (:8080)\nAPP_ENV=development\nTESTDATA_ENABLED=off"]
        Swagger["Shared Swagger UI (:8081)"] --> AppDev
        AppDev --> PGDev[("PostgreSQL 17 (:5434)\nvol: ringi_pg_data")]
        AppDev --> MailDev["Mailpit (:8025 UI / :1025 SMTP)"]
    end

    subgraph QA["Isolated QA Stack (compose.qa.yaml / ringi-qa)"]
        PW["Playwright Parallel Workers\nworker{n}@qa.local"] --> AppQA["Go Echo v5 (:8090)\nAPP_ENV=qa\nTESTDATA_ENABLED=on\n+ Async Journey Worker"]
        Swagger --> AppQA
        PW -->|"OTP Lookup & Snapshot"| MailQA["Mailpit QA (:8026 UI / :1026 SMTP)"]
        AppQA --> PGQA[("PostgreSQL 17 (:5435)\nvol: ringi_qa")]
        AppQA --> MailQA
    end
```

## 2. フロントエンドシェルとレイヤー構成（`U2.1`）

- **シェルの分離**:
  - `CenteredAuthShell.vue`: `/login`・`/login/2fa` 用の中央配置カードレイアウト（サイドバーなし）。
  - `AuthenticatedShell.vue` + `AppSidebar.vue`: 左サイドナビゲーション（`アカウント` セクションと権限連動の `管理` セクション、コンパクトなフッターステータス行、スキップリンク、遷移時の `h1` フォーカス、`56.25em` 未満でのモバイルドロワー収納 `nav-toggle`）。
  - `GET /api/v1/meta` が `environment === "qa"` を返す場合、すべてのシェル最上部に朱色の `QA ENVIRONMENT` バナーを表示します。
- **フィードバック基盤**:
  - 右上キュー型 `ToastRegion.vue` + `useToast.ts`（最大3件表示、5秒自動消去、`aria-live` polite / assertive）。
  - 再利用可能な `ConfirmDialog.vue` モーダル（フォーカストラップ、Esc/背景クリックで閉じる、トリガーへフォーカス復帰）。
  - URL クエリ状態（`limit`, `offset`, `search`, `sort`）と連動する共有 `PaginationBar.vue`。
- **責務分離**: ルートビュー（`views/`）はプレゼンテーショナル子コンポーネント（`components/`）とコンポーザブル（`composables/use*.ts`）を組み合わせ、API 呼び出しはコンポーザブルのみに集約します。サーバーサイド一覧標準は [api.md](api.md) を参照してください。

## 3. QA バナーおよびテストデータワーカーの流れ

```mermaid
sequenceDiagram
    participant SPA as Vue 3 SPA / Playwright
    participant API as Echo v5 (/api/v1)
    participant DB as PostgreSQL (jobs, ledger, audit_events)
    participant W as Async Testdata Worker (TESTDATA_ENABLED=on)

    SPA->>API: GET /api/v1/meta
    API-->>SPA: { product_name, version, default_locale, environment: "qa" }
    Note over SPA: 朱色の "QA ENVIRONMENT" バナー + "(QA)" タイトルを表示
    SPA->>API: POST /api/v1/admin/dev-tools/testdata/generate
    API->>DB: jobs + testdata_batches + audit_events を挿入
    API-->>SPA: 202 Accepted { job_id, batch_id }
    W->>DB: キューからジョブを取得 (FOR UPDATE SKIP LOCKED)
    W->>DB: 実サービス経由でデータ生成 + testdata_records / audit_events 記録
```

## 4. 本番構成

- `CGO_ENABLED=0` の単一静的 Go バイナリ（`gcr.io/distroless/static-debian12:nonroot`）に `web/dist`、`migrations/*.sql`、`api/openapi.yaml`、`docs/{en,jp}` を組み込み、TLS Ingress の背後に配置。
- `APP_ENV=production`、`TESTDATA_ENABLED=off`（ワーカー起動なし、`/api/v1/admin/dev-tools/testdata/*` はすべて `404`、CORS なし）。
- 起動時に組み込み `goose` マイグレーションをマネージド PostgreSQL 17 へ適用。

## 5. ワークフローライフサイクルと IDOR 防御（`U4`）

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> in_review: submit（ルートスナップショット）
    in_review --> in_review: approve（次ステップへ）
    in_review --> approved: approve（最終承認）
    in_review --> returned: return（10文字以上）
    in_review --> rejected: reject（10文字以上）
    in_review --> withdrawn: withdraw（10文字以上）
    returned --> in_review: resubmit（Q1=B 直接再開／再構築）
    returned --> withdrawn: withdraw（10文字以上）
```

- **可視性（`404` マスキング）**: 下書きは申請者本人のみ閲覧可能。提出済み申請は、申請者・割当承認者（他部門含む）・有効な参考共有者・同一部門の上位役職者・全件閲覧監査役のみ閲覧可能で、その他はすべて `404 Not Found` を返します。
- **同時実行制御**: ステップ遷移は `SELECT ... FOR UPDATE` と `:execrows` ガード付きトランザクションで実行され、二重承認競合は常に 1 件のみ成功・残りは `409 Conflict` になります。
- **監査の原子性**: すべての状態遷移は同一トランザクション内で `audit_events` を記録します。

## 6. 代理承認・滞留リマインダーワーカー（`U6`）

- **代理ウィンドウ規則**: `revoked_at IS NULL` かつ `[starts_at, ends_at)` の期間のみ有効。代理による自己承認（`delegate == applicant`）は `403` で禁止し、失効・取消済み権限は `404` としてマスクします。
- **リマインダーワーカー**: `notify.ReminderWorker` は `cmd/ringi/serve.go` 内で稼働し、72 時間以上承認待ちかつ `reminded_at IS NULL` のステップをトランザクション内で冪等に処理して日英 `notifications` と `audit_events` を作成し、`ctx.Done()` で安全に停止します（`testing/synctest` で決定論的検証済み）。

## 7. セキュリティハードニング・Request-ID 相関・可観測性（`U9`）

- **HTTP セキュリティヘッダとボディ上限（`go-security`）**:
  - すべての応答に厳格な `Content-Security-Policy`（`script-src 'self'`、`frame-ancestors 'none'`、`object-src 'none'`、`'unsafe-inline'` および `'unsafe-eval'` は完全に不使用）、`Permissions-Policy`、`Cross-Origin-Opener-Policy: same-origin`、`X-Content-Type-Options: nosniff`、`X-Frame-Options: DENY`、`Referrer-Policy: strict-origin-when-cross-origin` を付与します（`APP_ENV=production` または TLS / `X-Forwarded-Proto: https` 時は `Strict-Transport-Security` も付与）。
  - `/api/v1*` には `Cache-Control: no-store` を強制し、リクエストボディは `http.MaxBytesReader`（`1 MiB`）＋ `bindJSON` により `Content-Length` 指定時・チャンク転送時ともに超過ペイロードを `413 Payload Too Large` で遮断します。
  - 全 80 本の認証必須 `/api/v1` ルートに対して、未認証 `401`・`2fa_pending` セッション隔離 `401`・CSRF 欠落／改ざん `403` を機械的に検証しています。
- **Request-ID エンドツーエンド相関と PII 非出力 `pgx` トレーサー**:
  - `X-Request-Id`（UUIDv4 検証または自動採番）を `reqid.NewSlogHandler` 経由ですべてのコンテキスト対応 `slog` JSON ログと `pgx.QueryTracer`（`store.NewQueryTracer`）へトップレベル属性 `"request_id"` として相関させます。
  - HTTP アクセスログでは機微クエリ引数（`token`, `code`, `secret`, `password`, `email`, `csrf`, `session` 等）を `[REDACTED]` にマスクし、`pgx.QueryTracer` は `sqlc` クエリ識別子または先頭 SQL 動詞（`db_op`）・遅いクエリ（`>= 200ms` `WARN`）・5 文字の SQLSTATE（`pg_code`）のみを記録し、バインド引数（`data.Args`）・インライン SQL リテラル・`PgError.Detail`（一意制約違反時のメールアドレス等の漏洩源）を一切ログへ出力しません。
- **内部ポート分離型 Prometheus RED メトリクス（`go-observability`）**:
  - `http_requests_in_flight`、`http_requests_total`、`http_request_duration_seconds` を `(method, route, status_class)` の閉じたルートテンプレートラベルのみで集計し、生 URL や UUID の混入による高カーディナリティ爆発を防止します。
  - 公開アプリケーションリスナー（`HTTP_ADDR`）上の `/metrics` は常に `404 Not Found` で遮断し、`METRICS_ADDR`（`HTTP_ADDR` と異なる内部専用アドレス、例 `127.0.0.1:9090`）が明示設定された場合のみ独立した内部 `http.Server` で `GET /metrics` を公開します。

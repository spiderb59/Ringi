# 設定リファレンス

すべてのランタイム環境変数は `internal/config` でのみ読み込まれ、DB プールやリスナーを起動する前にフェイルファスト検証されます。コード・Compose・`.env*.example`・本ドキュメント間のドリフトは `scripts/check_config_docs.py`（`make lint` および CI で実行）により検出されます。

シークレット値は 🔒 で示します。実際のシークレット値をリポジトリにコミットしないでください。

## コア設定

| 変数名 | 型 | デフォルト | 必須 (dev / qa / prod) | 利用箇所 | 説明 |
|---|---|---|---|---|---|
| `APP_ENV` | string | なし | **必須** / **必須** / **必須** | `internal/config`, `cmd/ringi` | 実行環境（`development`、`qa`、`production`）。デフォルトなし・明示設定が必須。 |
| `PRODUCT_NAME` | string | `Ringi` | 任意 / 任意 / 任意 | `internal/config`, `internal/mail`, `GET /api/v1/meta` | メール共通枠、`WEBAUTHN_RP_DISPLAY_NAME`・`MAIL_FROM_NAME` のデフォルト名。 |
| `APP_VERSION` | string | ビルド時埋め込みまたは `dev` | 任意 / 任意 / 任意 | `internal/config`, `GET /api/v1/meta` | バイナリに埋め込まれたバージョン文字列を上書きします。 |
| `SESSION_SECRET` 🔒 | string | なし | **必須**（32文字以上） / **必須**（32文字以上・12種類以上・プレースホルダー不可） / **必須**（32文字以上・12種類以上・プレースホルダー不可） | `internal/config`, `internal/auth` | CSRF 導出用 HMAC 鍵。デフォルトなし・明示設定が必須。`development` は長さのみ検査、`qa`・`production` は12種類以上の文字とプレースホルダー除外も必須。 |

## データベース

| 変数名 | 型 | デフォルト | 必須 (dev / qa / prod) | 利用箇所 | 説明 |
|---|---|---|---|---|---|
| `DATABASE_URL` 🔒 | string | ローカル開発 DSN（`development` のみ） | 任意 / **必須** / **必須** | `internal/config`, `cmd/ringi/pool.go` | PostgreSQL 接続 URL。`qa`・`production` ではフォールバックなし。 |
| `DB_MAX_CONNS` | int32 | `16` | 任意 / 任意 / 任意 | `internal/config`, `cmd/ringi/pool.go` | `pgxpool.Pool` の最大接続数（`> 0`）。 |
| `DB_MAX_CONN_LIFETIME` | duration | `30m` | 任意 / 任意 / 任意 | `internal/config`, `cmd/ringi/pool.go` | プール接続の最大生存期間（`> 0`）。 |
| `DB_MAX_CONN_IDLE_TIME` | duration | `5m` | 任意 / 任意 / 任意 | `internal/config`, `cmd/ringi/pool.go` | アイドル接続を閉じるまでの時間（`> 0`）。 |

## HTTP サーバー・セキュリティ

| 変数名 | 型 | デフォルト | 必須 (dev / qa / prod) | 利用箇所 | 説明 |
|---|---|---|---|---|---|
| `HTTP_ADDR` | string | `:8080` | 任意 / 任意 / 任意 | `internal/config`, `cmd/ringi/serve.go` | HTTP サーバーの待ち受けアドレス。 |
| `METRICS_ADDR` | `host:port` | 空（無効） | 任意 / 任意 / 内部ポート推奨（例 `127.0.0.1:9090`） | `internal/config`, `cmd/ringi/serve.go` | Prometheus RED メトリクス（`GET /metrics`）専用の内部待ち受けアドレス（`HTTP_ADDR` と別ポート必須。公開リスナーでは非公開）。 |
| `HTTP_READ_HEADER_TIMEOUT` | duration | `5s` | 任意 / 任意 / 任意 | `internal/config`, `cmd/ringi/serve.go` | `http.Server.ReadHeaderTimeout`（`> 0`）。 |
| `HTTP_READ_TIMEOUT` | duration | `15s` | 任意 / 任意 / 任意 | `internal/config`, `cmd/ringi/serve.go` | `http.Server.ReadTimeout`（`> 0`）。 |
| `HTTP_WRITE_TIMEOUT` | duration | `30s` | 任意 / 任意 / 任意 | `internal/config`, `cmd/ringi/serve.go` | `http.Server.WriteTimeout`（`> 0`）。 |
| `HTTP_IDLE_TIMEOUT` | duration | `60s` | 任意 / 任意 / 任意 | `internal/config`, `cmd/ringi/serve.go` | `http.Server.IdleTimeout`（`> 0`）。 |
| `SHUTDOWN_TIMEOUT` | duration | `10s` | 任意 / 任意 / 任意 | `internal/config`, `cmd/ringi/serve.go` | SIGTERM/SIGINT 受信時のグレースフルシャットダウン上限（`> 0`）。 |
| `REQUEST_TIMEOUT` | duration | `15s` | 任意 / 任意 / 任意 | `internal/config`, `internal/httpapi` | リクエスト単位のコンテキストタイムアウト（`> 0`）。 |
| `TRUSTED_PROXIES` | CSV IPs/CIDRs | 空 | 任意 / 任意 / プロキシ配下では推奨 | `internal/config`, `internal/httpapi/ratelimit.go` | `X-Forwarded-For` を信頼するリバースプロキシ IP/CIDR。 |
| `RATE_LIMIT_ENABLED` | bool | `true` | 任意 / 任意 / **`true` 必須** | `internal/config`, `internal/httpapi/ratelimit.go` | クライアント単位のトークンバケット制限を有効化。 |
| `RATE_LIMIT_AUTH_PER_MINUTE` | int | `10` | 任意 / 任意 / 任意 | `internal/config`, `internal/httpapi/ratelimit.go` | auth ティアの毎分持続レート（`> 0`。QA Compose は `600`）。 |
| `RATE_LIMIT_AUTH_BURST` | int | `20` | 任意 / 任意 / 任意 | `internal/config`, `internal/httpapi/ratelimit.go` | auth ティアのバースト許容数（`> 0`。QA Compose は `600`）。 |
| `ARGON2_MAX_CONCURRENT` | int | `max(1, NumCPU)` | 任意 / 任意 / 任意 | `internal/config`, `internal/auth` | Argon2id パスワード検証の同時実行上限（`> 0`）。 |
| `AUTH_THROTTLE_MAX_FAILURES` | int | `10` | 任意 / 任意 / 任意 | `internal/config`, `internal/auth` | ロックアウトまでの連続失敗回数（`> 0`）。 |
| `AUTH_THROTTLE_WINDOW` | duration | `15m` | 任意 / 任意 / 任意 | `internal/config`, `internal/auth` | 失敗回数の集計ウィンドウ（`> 0`）。 |
| `AUTH_THROTTLE_LOCK_DURATION` | duration | `15m` | 任意 / 任意 / 任意 | `internal/config`, `internal/auth` | ロックアウト継続時間（`> 0`）。 |

## WebAuthn（パスキー）

| 変数名 | 型 | デフォルト | 必須 (dev / qa / prod) | 利用箇所 | 説明 |
|---|---|---|---|---|---|
| `WEBAUTHN_RP_ID` | string | `localhost`（`dev`/`qa` のみ） | 任意 / 任意 / **必須** | `internal/config`, `cmd/ringi/serve.go` | WebAuthn の Relying Party ID（ドメイン）。 |
| `WEBAUTHN_RP_DISPLAY_NAME` | string | `PRODUCT_NAME` | 任意 / 任意 / 任意 | `internal/config`, `cmd/ringi/serve.go` | 認証器に表示されるサービス名。 |
| `WEBAUTHN_RP_ORIGINS` | CSV URLs | `localhost:8080,8090,5173`（`dev`/`qa` のみ） | 任意 / 任意 / **必須**（`https://`） | `internal/config`, `cmd/ringi/serve.go` | 許可する WebAuthn オリジン。本番は `https://` 必須。 |

## メール / SMTP

| 変数名 | 型 | デフォルト | 必須 (dev / qa / prod) | 利用箇所 | 説明 |
|---|---|---|---|---|---|
| `SMTP_ADDR` | `host:port` | `localhost:1025`（`dev`/`qa` のみ） | 任意 / 任意 / **必須** | `internal/config`, `internal/mail` | SMTP サーバーアドレス（ポート `1..65535`）。Compose では `mailpit:1025`。 |
| `SMTP_TLS_MODE` | `none` / `starttls` / `implicit` | `none`（`dev`/`qa`）、`starttls`（`prod`） | 任意 / 任意 / **必須**（`starttls` または `implicit`） | `internal/config`, `internal/mail` | 暗号化モード（TLS 1.2 以上）。本番では `none` を拒否します。 |
| `SMTP_USERNAME` | string | 空 | 任意 / 任意 / **必須** | `internal/config`, `internal/mail` | SMTP `AUTH PLAIN` ユーザー名（TLS 接続時のみ送信）。 |
| `SMTP_PASSWORD` 🔒 | string | 空 | 任意 / 任意 / **必須** | `internal/config`, `internal/mail` | SMTP `AUTH PLAIN` パスワード（ログではマスク、TLS 接続時のみ送信）。 |
| `MAIL_FROM` | email address | `noreply@ringi.local`（`dev`/`qa` のみ） | 任意 / 任意 / **必須** | `internal/config`, `internal/mail` | 送信元メールアドレス（RFC 5322、CR/LF 不可）。 |
| `MAIL_FROM_NAME` | string | `PRODUCT_NAME` | 任意 / 任意 / 任意 | `internal/config`, `internal/mail` | `From` ヘッダーの表示名（CR/LF 不可）。 |

## 開発ツール・QA

| 変数名 | 型 | デフォルト | 必須 (dev / qa / prod) | 利用箇所 | 説明 |
|---|---|---|---|---|---|
| `DEV_CORS_ORIGIN` | origin URL | 空 | 任意 / 任意 / **空必須** | `internal/config`, `internal/httpapi` | Swagger UI（`:8081`）向けの許可 CORS オリジン。`*` は禁止。 |
| `TESTDATA_ENABLED` | `on` / `off` | `off` | 任意 / 任意 / **`off` 必須** | `internal/config`, `cmd/ringi/serve.go` | QA テストデータ生成 API・ワーカーを有効化（QA は `on`）。 |

## CLI 入力（`internal/config` 外の許可リスト）

サーバー設定ではなく、ワンショット CLI 入力および誤操作防止ガードです。

| 変数名 | 型 | デフォルト | 必須 | 利用箇所 | 説明 |
|---|---|---|---|---|---|
| `DEV_ADMIN_EMAIL` | email string | なし | `app:seed-dev-admin` 時 | `cmd/ringi/dev_admin.go` | 開発専用初期管理者のメールアドレス（`APP_ENV=development` のみ）。 |
| `DEV_ADMIN_PASSWORD` 🔒 | string | なし | `app:seed-dev-admin` 時 | `cmd/ringi/dev_admin.go` | 開発専用初期管理者のパスワード（12 文字以上）。 |
| `RECOVER_ADMIN_CONFIRM` | 固定値 `yes` | なし | `admin:recover` 時 | `cmd/ringi/admin_recover.go` | `ringi admin:recover` 実行に必要な明示的確認ガード。 |

## Compose 専用ホスト変数

`compose.yaml` / `compose.qa.yaml` でのみ使用します（Go コードからは読み込みません）。

| 変数名 | 型 | デフォルト (dev / qa) | 説明 |
|---|---|---|---|
| `POSTGRES_USER` | string | `ringi` / `ringi_qa` | PostgreSQL コンテナユーザー名。 |
| `POSTGRES_PASSWORD` 🔒 | string | `ringi` / `ringi_qa` | PostgreSQL コンテナパスワード。 |
| `POSTGRES_DB` | string | `ringi` / `ringi_qa` | PostgreSQL コンテナ DB 名。 |
| `POSTGRES_PORT` | port | `5434` / `5435` | コンテナ `:5432` にマップするホストポート。 |
| `HTTP_PORT` | port | `8080` / `8090` | アプリ `:8080` にマップするホストポート。 |
| `MAILPIT_UI_PORT` | port | `8025` / `8026` | Mailpit Web UI `:8025` のホストポート。 |
| `MAILPIT_SMTP_PORT` | port | `1025` / `1026` | Mailpit SMTP `:1025` のホストポート。 |
| `SWAGGER_PORT` | port | `8081` / — | 共有 Swagger UI `:8080` のホストポート。 |
| `SWAGGER_JSON` | path | `/openapi/openapi.yaml` / — | `swagger-ui` コンテナ内にマウントされた OpenAPI 仕様ファイルのパス。 |
| `WITH_CREDENTIALS` | bool string | `"true"` / — | `swagger-ui` コンテナからの Cookie / 認証情報送信を有効化。 |

## テストフィクスチャ（テストファイル専用）

| 変数名 | 利用箇所 | 説明 |
|---|---|---|
| `TESTCONTAINERS_SKIP` | `*_postgres_test.go` | 非空の場合 Docker 依存の Postgres テストをスキップします。 |
| `PATH` | `cmd/ringi/smoke_postgres_test.go` | スモークテストで起動する `ringi` サブプロセスへ引き継ぎます。 |

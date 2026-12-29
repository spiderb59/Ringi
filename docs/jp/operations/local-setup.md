# ローカル環境構築・運用手順書（Runbook） — Ringi

本仕様書では、Ringi のローカル環境設定、Dev／QA スタックの起動・切り替え、テストデータ生成、および 3 層テストスイートの実行手順を定義する。

---

## 1. 前提条件

| ツール | バージョン | 用途 |
|--------|------------|------|
| **Docker Engine / Docker Desktop** | 26 以上（BuildKit 有効） | Dev（`compose.yaml`）および分離された QA（`compose.qa.yaml`）コンテナスタックの実行 |
| **Go** | `1.26+` | ローカル単体／エンドポイントテスト（`testcontainers-go`）、`sqlc`、CLI 実行 |
| **Node.js & npm** | `22+` | Vue 3 Vite HMR 開発サーバー、Vitest、トークン監査、OpenAPI 型生成、Playwright E2E |
| **OpenSSL** | OS 標準 | `make env-init` による 256-bit `SESSION_SECRET` の自動生成 |

---

## 2. 環境変数ファイルの設定

Git にはテンプレートファイル（`.env.example` および `.env.qa.example`）のみをコミットする。実運用するローカル環境ファイル（`.env`、`.env.local`、`.env.qa`、`web/.env.local`）はすべて `.gitignore` 対象とし、シークレットやローカル設定が誤ってコミットされない構成とする。

### ローカル `.env` ファイルの初期化

```bash
make env-init
```

`make env-init`（`make up` および `make qa-up` 実行時にも自動実行）は以下を行う：
1. `.env.example` → `.env.local`（未作成時、**Dev** 用）をコピーする。
2. `.env.qa.example` → `.env.qa`（未作成時、**QA** 用）をコピーする。
3. 両ファイル内のプレースホルダ `SESSION_SECRET` を `openssl rand -hex 32` による 256-bit 暗号論的乱数キーへ自動置換する。

> **本番環境ガードレール**: `APP_ENV=production` では、`SESSION_SECRET` が 32 文字未満または `"placeholder"` を含む場合、`TESTDATA_ENABLED=on` の場合、あるいは `DEV_CORS_ORIGIN` が設定されている場合に起動時検証（`config.Validate`）で即座に失敗（Fail-fast）する。

### フロントエンド（`web/`）にビルド時 `.env` を置かない理由
- Docker および本番環境では、Go バイナリが `web/dist` を埋め込み（`//go:embed`）、Vue 3 SPA と `/api/v1/*` を **同一オリジン**（Dev は `:8080`、QA は `:8090`）で配信する。
- SPA は常に相対パス `/api/v1/...` を呼び出し、`GET /api/v1/meta`（`environment: "development" | "qa" | "production"`）の応答に基づいて接続先環境を判定する。
- QA バックエンド接続時は、画面上部に WCAG AA 準拠の深朱色（`#9E2D0D`）の **`QA ENVIRONMENT`** バナーを常時表示し、ブラウザタイトル末尾に **`(QA)`** を付与する。

---

## 3. 環境・ポート構成

Dev と QA は完全に分離されたスタック（別 Compose プロジェクト・別プロセス・別メールボックス・別 PostgreSQL ボリューム `ringi_pg_data` / `ringi_qa`）であり、**1 台のマシン上で同時に稼働**できる。

| サービス | Dev（`compose.yaml`） | QA（`compose.qa.yaml` / `ringi-qa`） | 備考 |
|----------|-----------------------|--------------------------------------|------|
| **App（Go API + 埋め込み Vue SPA）** | `http://localhost:8080` | `http://localhost:8090` | QA のみ非同期テストデータ生成ワーカー起動（`TESTDATA_ENABLED=on`） |
| **PostgreSQL 17** | `localhost:5434`（`ringi`） | `localhost:5435`（`ringi_qa`） | 分離ボリューム（`ringi_pg_data` / `ringi_qa`） |
| **Mailpit Web UI** | `http://localhost:8025` | `http://localhost:8026` | ローカル 2FA メール OTP の受信確認用 |
| **Mailpit SMTP** | `localhost:1025` | `localhost:1026` | コンテナ内 `:1025` を環境別ホストポートへ公開 |
| **Swagger UI（共通）** | `http://localhost:8081` | *（`:8081` を共用）* | 各 App も `/api/openapi.yaml` で自身の仕様書を配信 |
| **内部 Prometheus `/metrics`（任意）** | `127.0.0.1:9090`（`METRICS_ADDR` 設定時） | `127.0.0.1:9091`（`METRICS_ADDR` 設定時） | 公開ポート（`:8080` / `:8090`）の `/metrics` は常に `404` |
| **Vite 開発サーバー（任意 HMR）** | `http://localhost:5173` | `http://localhost:5173` | `make fe-dev` / `make fe-qa` でプロキシ先を切替 |

---

## 4. アプリケーションの起動・操作

### Dev スタック（`:8080`）

```bash
# Dev スタックのビルド・起動（app :8080, postgres :5434, mailpit :8025, swagger-ui :8081）
make up

# 複数部門・10 ペルソナ・P1〜P10 全状態の US-23 デモデータを冪等投入（APP_ENV=production では厳格に実行拒否）
make demo-seed

# Dev スタックの停止
make down
```

### 分離 QA スタック（`:8090`）

```bash
# QA スタック（ringi-qa）のビルド・起動（http://localhost:8090/readyz 応答まで待機）
make qa-up

# 統合ジャーニーエンジン経由で QA アカウント + US-23 マルチ部門デモデータ（--preset=demo）を冪等投入
make qa-seed

# ringi_qa DB の破棄・再作成、goose マイグレーション再適用、およびテストデータ再生成
make qa-reset

# QA スタックの停止
make qa-down
```

### 任意：フロントエンド Vite HMR 開発（`:5173`）

Vue コンポーネントをホットリロード（HMR）で編集する場合：

```bash
# Vite の /api プロキシ先を Dev（:8080）に設定
make fe-dev

# または Vite の /api プロキシ先を QA（:8090 — 朱色の QA ENVIRONMENT バナー表示）に設定
make fe-qa

# Vite 開発サーバーを http://localhost:5173 で起動
cd web && npm run dev
```

---

## 5. テスト・品質ゲートの実行

Ringi は 3 層テストピラミッドと機械的スキルチェックを採用している：

```bash
# 第 1 層 — 高速 Go（-short -race）＋ Vue（Vitest）単体テスト
make test-unit

# 第 2 層 — 実 PostgreSQL 結合・OpenAPI スキーマ契約テスト（testcontainers-go 使用）
make test-endpoint

# 第 3 層 — 稼働中の QA スタック（:8090 + Mailpit :8026）に対する並列 Playwright Chromium E2E テスト（retries=0・フレーク検知時は即失敗）
# （事前に `make qa-up && make qa-seed` を実行しておくこと）
make test-e2e

# 全 3 層のテストを一括実行（CI 必須マージゲート）
make test-all

# コミット後・プッシュ前の必須 lint ゲート（gofmt -> go vet -> golangci-lint v2 -> go test -short -race -> docs 整合 -> トークン監査 -> vue-tsc -> Vitest）
make lint

# Go 標準ライブラリ・依存モジュールの脆弱性スキャン（govulncheck — CI 必須マージゲート）
make vulncheck
```

### 必須 Lint ゲートとバージョン管理された Pre-Push フック

クローン後に一度、Git の `pre-push` フックを有効化する：

```bash
make hooks
```

- `make hooks` は `scripts/hooks/pre-push` に実行権限を付与し、`git config core.hooksPath scripts/hooks` を設定する。
- すべての `git push` 実行時に自動で `make lint` が走り、1 件でも違反があればプッシュを遮断する。
- 分割コミット（Installment）開発では **すべてのコミット直後** にも `make lint` を実行する。失敗した場合は次のチャンクへ進まず、リンタ設定を緩めることなく独立した `fix(lint): ...` コミットで修正する。

### コード生成コマンド

```bash
# api/openapi.yaml から TypeScript 型定義（web/src/api/schema.d.ts）を再生成
make gen-api

# migrations/ に対する SQL 検証（sqlc vet）と internal/store/dbgen の再生成
make sqlc
```

---

## 6. トラブルシューティング

### VPN 接続時に `docker compose` ビルドで `npm error code ECONNRESET` が発生する場合
- **原因**: VPN トンネルの実効 MTU（通常 `1360`〜`1420` バイト）に対し、Docker 仮想ブリッジのデフォルト MTU が `1500` バイトであるため、小さなパケット（`ping` や HTTP ヘッダ）は通過する一方、npm パッケージの大きな TLS データフレームが破棄され約 20 秒後に `ECONNRESET` となる。
- **対処**: **Docker Desktop → Settings → Docker Engine** の JSON 設定に `"mtu": 1280` を追加し、**Apply & Restart** を実行する：
  ```json
  {
    "mtu": 1280
  }
  ```
  `1280` は RFC 8200 で保証された最小 MTU であり、本リポジトリおよび他プロジェクトのアプリケーション動作に悪影響を与えない。

### ホストポートが競合する場合
- コミット対象ファイルを変更せず、`.gitignore` 対象の `.env.local` または `.env.qa` 内で `HTTP_PORT`、`POSTGRES_PORT`、`MAILPIT_UI_PORT`、`SWAGGER_PORT` を上書きできる。

[English](README.md) | [日本語](README.ja.md)

# Ringi（稟議システム）

**Ringi (`v1.0.0`)** は、日本の企業組織における多段階の意思決定（上長 → 課長 → 部長 → 経理）を想定して設計された、セルフホスト型・監査対応の社内承認ワークフローエンジン（稟議システム）です。メールスレッドや共有スプレッドシートによる場当たり的な回覧を、データ駆動の承認ルート制御・必須二要素認証（2FA）・厳格な部門チェーン IDOR 隔離・改ざん不能な追記専用監査証跡へと置き換えます。

---

## 解決する課題

多くの企業では、多段階の社内承認が依然としてメールや共有スプレッドシート上で運用されており、次の 3 つの構造的な問題が繰り返されています。

- **滞留（The stall）**: 承認者の会議や休暇中に申請が受信トレイやシートの奥で埋もれる。滞留時間の長い順に並んだ共通キューも、数日間放置されたステップを自動通知する仕組みもない。
- **証跡の欠落（The missing trail）**: 却下ではなく修正を求める「差し戻し」や休暇中の「代理承認」が行われた際、判断理由や経緯が個別メールやチャットに散逸し、数か月後の監査で「誰が・いつ・なぜ承認したのか」を証明できない。
- **答えられない「自分の申請はいまどこにあるのか？」**: 発注を待つ申請者も月次締めを行う経理も、いま誰の手元で何時間止まっているかを一箇所で把握できない。

Ringi はこれらを PostgreSQL 17 と単一静的バイナリ（Go 1.26 + 埋め込み Vue 3 SPA）で一貫して解決します。

---

## `v1.0.0` 提供機能一覧

- **複数部門階層と部門チェーン IDOR 防御（`404` 非列挙）**: 複数部門（プロダクト部、営業部、カスタマーサービス部、経理・管理部、内部監査室）および 3 段階の役職階層（`employee` 一般社員／`manager` 課長／`department_head` 部長 — **同一部門内の複数部門長** および日英カスタム階層ラベルに対応）を管理します。すべての ID 指定アクセスは同一部門の上位管理チェーン・明示的な承認ステップ・有効期間内の代理承認・閲覧専用ウォッチャーのみに限定され、同僚・部下・他部門からの横断プローブは一律 `404 Not Found` で遮断します。
- **必須二要素認証（2FA）と特権部分集合 RBAC**: `argon2id` パスワード検証直後は全業務 API から隔離された `ringi_2fa_pending` チャレンジ Cookie のみを発行し、**メール OTP**（RFC 5322 `multipart/alternative` HTML＋テキスト、ローカルでは Mailpit 連携）または **WebAuthn パスキー**（単調増加 `sign_count` によるクローン検知付き）の検証完了後に初めて `httpOnly`・`SameSite=Lax` セッション Cookie と HMAC 導出 `X-CSRF-Token` を発行します。DB 管理型 RBAC（`applicant`, `approver`, `workflow_admin`, `auditor`, `admin`＋カスタムロール）は操作者の保持権限を超える対象操作を拒否する特権部分集合ルール、PostgreSQL アドバイザリロックによる最後の有効管理者保護、および緊急復旧 CLI（`ringi admin:recover`）を備えます。
- **申請種別カタログとデータ駆動の金額しきい値ルート**: 経費精算（`EXPENSE`）・購買稟議（`PURCHASE`）・休暇申請（`LEAVE`）・汎用稟議（`GENERAL`）およびカスタム種別に、型付き JSON フィールド定義（`text`, `number`, `date`, `select`）と金額ポリシー（`required`, `optional`, `none`）を設定できます。各承認ステップは指名ユーザーまたは組織ロール（`applicant_section_chief`, `applicant_department_head`, `finance_approver`）を対象とし、`min_amount_yen`（例：`100,000` 円以上で自動的に所属部門の部長承認を挿入）をハンドラ内の分岐ではなくルートデータとして評価します。リアルタイム経路プレビューと自己承認の厳格禁止（`422`、`Q2=B`）を実装しています。
- **マルチサイクル審査：直接再開（`Q1=B`）・10文字以上の理由必須・申請者取り下げ（`US-13B`）**: 申請は `draft`（下書き）→ `in_review`（審査中）→ `approved`（承認済）／`rejected`（却下）／`returned`（差し戻し）／`withdrawn`（申請者による終端取り下げ）を遷移します。差し戻し・却下・取り下げはいずれも制御文字・ゼロ幅文字を除去した上で **10 文字以上** の具体的理由を必須とし、UI・Go ドメイン・PostgreSQL `CHECK` 制約の 3 層で強制します。差し戻し後の再提出では過去サイクルの履歴を保持したままサイクル番号を進め、金額変更により承認経路構造が変わらない限り **差し戻したステップから直接審査を再開** します。同時決裁競合は `SELECT ... FOR UPDATE` 行ロックで直列化されます。
- **期間指定の代理承認（Delegation）と 72 時間滞留リマインダー**: 半開区間 `[starts_at, ends_at)` で代理承認者を指定でき、代理決裁時には実行者と委任元（`acted_on_behalf_of`）の双方をタイムライン・稟議書印刷ビュー・監査ログに刻印します。申請者本人による代理自己承認は `403` で禁止され、期間満了または取消と同時に未操作案件への参照権は即座に `404` へ失効します。`testing/synctest` で決定論的に検証されたバックグラウンドワーカーが、72 時間以上滞留したステップへべき等なリマインダーを送出します。
- **参考共有（Watchers / CC）とアプリ内通知**: 提出後の案件に関係者を閲覧専用で共有でき、「参考共有（CC）」一覧およびアプリ内通知（割当・進捗・差し戻し・決裁結果・コメント・代理承認・滞留リマインダー）と連動します（承認権限は一切付与されず、SMTP はログイン 2FA 用 OTP 専用です）。
- **最古順の承認待ちダッシュボードと決裁済 A4 稟議書印刷ビュー**: `/pending` は滞留時間の長い順（`activated_at ASC`）に経過時間バッジ（72 時間超は `▲` 警告）付きで表示します。決裁済（`approved`／`rejected`）案件は `/requests/:id/print` にて `@media print` A4 帳票レイアウトと **決裁欄** スタンプグリッドを提供し、未決裁案件は `409` でガードします。
- **追記専用監査ログ・安全な CSV 出力・運用コマンドダッシュボード**: すべての操作は PostgreSQL トリガー `trg_audit_events_immutable`（`UPDATE`/`DELETE` 例外拒否）と FK 非依存 UUID スナップショットで保護された `audit_events` に同一トランザクションで記録されます。`/admin/audit` はフィルタ検索と数式インジェクション無害化済み（`FuzzSanitizeCSVCell` 検証）の UTF-8 BOM 付き CSV ストリーミング出力を提供し、`/admin` は滞留ステップ・リーダー未設定部署の警告と手動リマインダースイープを、`/admin/docs` はバイナリ埋め込みの `docs/{jp,en}` 設計書ビューアーを提供します。

**`v1.0.0` スコープ外（明示的除外）**: ドラッグ＆ドロップ式キャンバスビルダー（構造化フォームを採用）、ファイル添付、外部メール／チャットへのワークフロー通知、マルチテナント、ネイティブモバイルアプリ（Web SPA は `375px` モバイル幅までレスポンシブ対応）。

---

## 画面ツアー（`1280×800` 分離 QA 環境キャプチャ）

| 最古順の承認待ちダッシュボード（`/pending`） | 決裁済 A4 稟議書印刷ビュー・決裁欄（`/requests/:id/print`） |
| --- | --- |
| ![承認待ちダッシュボード](docs/assets/jp/pending-dashboard.png) | ![稟議書印刷ビュー](docs/assets/jp/request-print.png) |

| データ駆動の金額しきい値・承認経路ビルダー（`/admin/request-types/:id/chain`） | 必須二要素認証（`/login/2fa`） |
| --- | --- |
| ![承認経路ビルダー](docs/jp/screens/admin/images/chain-builder.png) | ![二要素認証](docs/jp/screens/user/images/two-factor-email.png) |

| 運用コマンドダッシュボード（`/admin`） | 追記専用・監査ログエクスプローラー＆CSV出力（`/admin/audit`） |
| --- | --- |
| ![運用コマンドダッシュボード](docs/assets/jp/ops-dashboard.png) | ![監査ログエクスプローラー](docs/assets/jp/audit-explorer.png) |

---

## システムアーキテクチャと技術スタック

```mermaid
flowchart LR
    Browser["ブラウザ SPA<br/>Vue 3 + Pinia + vue-i18n (JA/EN)<br/>3層 WCAG AA CSS トークン"] -->|"同一オリジン HTTPS<br/>httpOnly Cookie + X-CSRF-Token"| HTTP["単一静的 Go 1.26 バイナリ (Echo v5)<br/>CSP + 1 MiB MaxBytes + 3階層レート制限<br/>//go:embed web/dist + migrations + docs/{jp,en}"]
    HTTP --> Domain["純粋ドメインサービス層<br/>internal/{auth,org,catalog,workflow,notify,audit,opsdash}"]
    Domain --> Store["PostgreSQL ストア層 (pgx/v5 + sqlc)<br/>SELECT ... FOR UPDATE + アドバイザリロック<br/>PII 非出力 pgx.QueryTracer"]
    Store --> PG[("PostgreSQL 17<br/>9本の goose マイグレーション<br/>不変 audit_events トリガー")]
    HTTP -->|"2FA ログイン OTP 専用<br/>TLS 1.2+ / Mailpit"| SMTP["SMTP / Mailpit"]
    Scraper["内部 Prometheus スクレイパー"] -->|"METRICS_ADDR 専用<br/>公開 HTTP_ADDR は 404"| Metrics["RED メトリクス Mux (/metrics)"]
```

- **バックエンド**: Go `1.26` + `github.com/labstack/echo/v5`、標準ライブラリ優先（`context`, `errors`, `log/slog`）、CI の `depguard` による厳格なパッケージ境界強制（配線は `cmd/ringi` のみ、ドメイン層からの `net/http` / `internal/store` 参照禁止、`internal/mail`・`internal/reason` は `$gostd` のみ許可）。
- **データベース**: PostgreSQL `17`（`pgx/v5` + `sqlc` v2、ORM 不使用）、バイナリ埋め込みの連番 `goose` マイグレーション全 9 本（`00001_init_system_meta.sql` 〜 `00009_audit_indexes.sql`）。
- **スキーマ駆動 REST API**: [`api/openapi.yaml`](api/openapi.yaml)（OpenAPI 3.1、全 `89` 操作）、Docker Swagger UI（`:8081`）、`openapi-typescript` 型生成、および IPv6 `/64` プレフィックス単位にも対応した 3 階層トークンバケット制限（`auth` / `mutation` / `read`）。
- **セキュリティ＆可観測性**: `'unsafe-inline'`・`'unsafe-eval'` ゼロの厳格な `Content-Security-Policy`、全 JSON エンドポイントの `1 MiB` `http.MaxBytesReader` 上限、`X-Request-Id` による `slog` と PII 非出力 `pgx.QueryTracer` の一貫相関、`METRICS_ADDR` 専用内部リスナーでの低カーディナリティ Prometheus RED メトリクス、および `CGO_ENABLED=0` `gcr.io/distroless/static-debian12:nonroot` コンテナ配信。
- **デザインシステム**: 和紙と墨を基調とした 3 層 CSS トークン体系（paper `#F6F2EA`、ink `#1C2321`、pine `#2F4A3C`、moss `#71835C`、WCAG AA 深朱色 `#9E2D0D`、sand `#E4DCC6`；フォントは `Fraunces`・`Plus Jakarta Sans`・`IBM Plex Mono` `tabular-nums`）。グラデーションやコンポーネント内の直書き色コードを禁止（`validate-tokens.cjs` で検査）し、すべての状態表示は色と非色グリフ（`●`, `◐`, `↩`, `✓`, `✕`, `⊘`, `▲`）を併記します。

---

## スキル主導エンジニアリング（Skill Attribution）

Ringi は場当たり的なコード生成ではなく、明文化されたエンジニアリングスキル群の規律に基づいて設計・検証されました。

### バックエンド — [`spiderb59/go-agent-skills`](https://github.com/spiderb59/go-agent-skills)（`v1.2.1`・全20スキル）

| スキル領域 | 適用スキル | Ringi の設計・実装への具体的な反映 |
| --- | --- | --- |
| **モジュール・境界設計** | `go-project-layout`, `go-interfaces-and-design`, `go-style-and-naming` | `cmd/ringi` + `internal/*` の段階的構成（`pkg/` や DI フレームワーク、`init()` グローバル状態を排除）、消費者側 1〜2 メソッドの小規模インターフェース、`.golangci.yml` の `depguard` による境界強制（`$gostd` 限定の `internal/mail`・`internal/reason` を含む）。 |
| **PostgreSQL・`goose`・`sqlc`** | `go-migrations-goose`, `go-sqlc-workflow`, `go-pgx-deep`, `go-postgres-testing` | `migrations/` を単一スキーマ源とする追記専用 `goose` 9 本＋`sqlc` v2 自動生成、ストア境界での `PgError` 変換、`SELECT ... FOR UPDATE` 行ロック、最後の管理者保護用トランザクションアドバイザリロック、`testcontainers-go`（`postgres:17-alpine`）実 DB 結合テスト。 |
| **HTTP・Echo v5・SPA 統合** | `go-http-production`, `go-echo`, `go-vue-spa-integration`, `go-config` | `http.Server` 4 種タイムアウト＋`SIGTERM` ドレイン、`/healthz`・`/readyz`、`rl.route(...)` による OpenAPI `89` 操作とのルート・レート制限ティア一致検証、`//go:embed` 同一オリジン SPA 配信＋`httpOnly` Cookie & CSRF、`internal/config` でのフェイルファスト環境変数検証。 |
| **並行処理・Context・エラー・ログ** | `go-concurrency`, `go-context`, `go-error-handling`, `go-logging` | Argon2id・SMTP の同時実行セマフォ、`testing/synctest` による滞留リマインダーワーカーの決定論的検証、`check_ctx.py` による第一引数 `ctx` 検査、`%w` センチネルから全 38 種 `ErrorReason` への変換、構造化 JSON `log/slog`。 |
| **セキュリティ・可観測性・品質ゲート** | `go-security`, `go-observability`, `go-testing`, `go-quality-gates`, `go-docker-delivery` | 一括除外なしの `gosec`、`govulncheck` CI マージゲート、チャンク転送を含む `http.MaxBytesReader` 強制、`testing.F` ファジング（`FuzzSanitizeCSVCell`, `FuzzValidateSubstantiveComment`）、`request_id` 相関 `slog`＋PII 非出力 `pgx` トレーサー＋内部 `METRICS_ADDR` RED メトリクス、distroless 非 root バイナリ配信。 |

### フロントエンド＆UX — デザインシステム・コンポーネントスキル群

- **`design-system`, `brand`, `design`, `ui-styling`**: 3 層 CSS カスタムプロパティ（`primitive → semantic → component`、`web/src/styles/tokens.css`）を構築し、`validate-tokens.cjs` で全 SFC のハードコード値ゼロを強制。メールテンプレートのライト／ダーク配色同期テスト（`TestPaletteMatchesTokensCSS`）および `@media print` A4 稟議書スタイルを確立しました。
- **`ui-ux-pro-max` & `vue-components`**: `<script setup lang="ts">` の薄いルートビューと単一責務 Composable の分離（`any` ゼロ）、WCAG 2.1 AA コントラスト（`4.5:1` 以上）、モーダルのキーボードフォーカストラップとトリガー復帰、非色ステータスグリフ検証（`a11y-status.spec.ts`）、日英翻訳キー＆`{placeholder}` 完全一致検証（`i18n-placeholder-parity.spec.ts`）を実現しました。

---

## クイックスタート（ローカル Dev ＆ 分離 QA 環境）

詳細な手順・環境変数リファレンス・VPN 環境でのトラブルシューティングは [docs/jp/operations/local-setup.md](docs/jp/operations/local-setup.md) および [docs/jp/operations/configuration.md](docs/jp/operations/configuration.md) を参照してください。

```bash
# 1. .env.local / .env.qa を自動初期化（256-bit SESSION_SECRET 生成）し、Dev スタック（:8080, Postgres :5434, Mailpit :8025, Swagger UI :8081）を起動
make up

# 2. 5部門・10ペルソナ・P1〜P10 全ライフサイクル状態の US-23 企業デモデータを投入（APP_ENV=production では厳格に実行拒否）
make demo-seed

# 3. 任意：Dev と並行して分離 QA スタック（:8090, Postgres :5435, Mailpit :8026）を起動・シード投入
make qa-up
make qa-seed
```

### `US-23` デモアカウント一覧（`make demo-seed` / `make qa-seed`）

全デモアカウントの初期パスワードは **`RingiQA-Local-2026!`** です。サインイン時の必須 2FA コードは **Mailpit**（Dev `:8080` は `http://localhost:8025`、QA `:8090` は `http://localhost:8026`）で確認するか、アカウント画面から登録した WebAuthn パスキーで認証できます。

| 氏名 | メールアドレス | 所属部門・役職階層 | RBAC ロール | 主な確認シナリオ |
| --- | --- | --- | --- | --- |
| **小林 拓海** | `takumi.kobayashi@ringi.local` | プロダクト部 (`PROD`)・課長 | `admin`, `approver`, `applicant` | `/admin` 運用コマンドダッシュボード、`/admin/docs`、ユーザー/RBAC 管理、`P3` |
| **田中 蓮** | `ren.tanaka@ringi.local` | プロダクト部 (`PROD`)・部長 #1 | `approver`, `applicant` | プロダクト部 主部門長（10万円以上の高額決裁） |
| **渡辺 結衣** | `yui.watanabe@ringi.local` | プロダクト部 (`PROD`)・部長 #2 | `approver`, `applicant` | 複数部門長構成での部門内監督閲覧・他部門 `404` 隔離 |
| **鈴木 大翔** | `hiroto.suzuki@ringi.local` | プロダクト部 (`PROD`)・一般社員 | `applicant` | 決裁済 `P3`（24万円 GPU 調達稟議）の A4 稟議書印刷ビュー |
| **佐藤 健太** | `kenta.sato@ringi.local` | 営業部 (`SALES`)・一般社員 | `applicant` | `P1`〜`P6`, `P8`, `P10` 申請者、`Q1=B` 差し戻し直接再開 |
| **高橋 美咲** | `misaki.takahashi@ringi.local` | 営業部 (`SALES`)・課長 | `approver`, `applicant` | 営業課長承認キュー＋森 大地への有効期間内代理承認委任 |
| **森 大地** | `daichi.mori@ringi.local` | 営業部 (`SALES`)・課長 | `approver`, `applicant` | 代理承認者（`P8` `acted_on_behalf_of` 刻印）＆ `P10` 参考共有 |
| **山本 誠一** | `seiichi.yamamoto@ringi.local` | 営業部 (`SALES`)・部長 | `approver`, `applicant` | 10万円以上の営業部長決裁（`P4` 却下、`P6`、`P10`） |
| **吉田 芽衣** | `mei.yoshida@ringi.local` | カスタマーサービス部 (`CS`)・課長 | `approver`, `applicant` | `P9` 72時間超の滞留バッジ（`▲`）＆滞留リマインダー通知 |
| **加藤 宙** | `sora.kato@ringi.local` | カスタマーサービス部 (`CS`)・一般社員 | `applicant` | `P7` 申請者取り下げ ＆ `P9` 滞留休暇申請 |
| **伊藤 遥** | `haruka.ito@ringi.local` | 経理・管理部 (`FIN`)・課長 | `approver`, `applicant` | `finance_approver` 最終経理決裁 ＆ `P2` 事前参考共有（CC） |
| **中村 彩香** | `ayaka.nakamura@ringi.local` | 経理・管理部 (`FIN`)・課長 | `workflow_admin`, `applicant` | 申請種別・承認経路ビルダー管理（`catalog:manage`） |
| **藤本 賢治** | `kenji.fujimoto@ringi.local` | 内部監査室 (`AUDIT`)・室長 | `auditor` | 全社提出済案件の読み取り専用監査＋`/admin/audit` CSV エクスポート |

---

## テスト・品質検証ゲート

```bash
make lint           # gofmt、Go バージョン同期、ctx 検査、設定/画面設計書バリデータ、go vet、golangci-lint (depguard + gosec)、go test -short -race、日英ファイル対称性、CSS トークン、vue-tsc、Vitest (20ファイル / 93テスト)
make vulncheck      # govulncheck ./... による標準ライブラリ・依存モジュールの脆弱性検査
make test-unit      # ドメイン単体テスト＋フロントエンド単体テスト
make test-endpoint  # testcontainers-go (postgres:17-alpine) 上の全 Go -race 結合・並行競合・OpenAPI 89/89 検証スイート
make test-e2e       # 分離 QA 環境 (:8090) に対する並列 26 テスト Playwright マルチペルソナ E2E (retries: 0 / --fail-on-flaky-tests)
make test-all       # CI 必須マージゲート一括実行 (test-unit + test-endpoint + test-e2e)
```

---

## 日英リビング設計ドキュメント（`docs/jp/` & `docs/en/`）

以下の全ドキュメントは日英 1 対 1 のファイル対称性を CI で強制し、Go バイナリに埋め込んで `/admin/docs` から直接閲覧できます。

- **システムアーキテクチャ・セキュリティ／可観測性設計**: [日本語](docs/jp/architecture/system-architecture.md) · [English](docs/en/architecture/system-architecture.md)
- **REST API・ページネーション・レート制限標準（全 `89` 操作）**: [日本語](docs/jp/architecture/api.md) · [English](docs/en/architecture/api.md)
- **データベーススキーマ・不変トリガー定義（`00001`〜`00009`）**: [日本語](docs/jp/database/schema.md) · [English](docs/en/database/schema.md)
- **画面設計書インデックス（全 `24` 設計書・自動照合済）**: [日本語](docs/jp/screens/README.md) · [English](docs/en/screens/README.md)
- **ローカル環境構築・運用手順・設定リファレンス**: [環境構築 (JP)](docs/jp/operations/local-setup.md) · [設定リファレンス (JP)](docs/jp/operations/configuration.md) · [Local Setup (EN)](docs/en/operations/local-setup.md) · [Configuration (EN)](docs/en/operations/configuration.md)
- **QA E2E ハーネス・管理者復旧・メールテンプレート手順**: [QA E2E (JP)](docs/jp/operations/qa-e2e.md) · [管理者復旧 (JP)](docs/jp/operations/admin-recovery.md) · [メールテンプレート追加 (JP)](docs/jp/operations/adding-an-email.md)
- **アーキテクチャ決定記録（`ADR-001`〜`ADR-020`）**: [aidlc-docs/inception/decisions.md](aidlc-docs/inception/decisions.md)

---

## `v1.0.0` 完成ロードマップ（`U0`〜`U10`）

- [x] **Bootstrap** — パブリックリポジトリ初期化、MIT `LICENSE`、`.gitignore`、計画版 README（日英）配置。
- [x] **U0 — Inception パック** — 5部門・10ペルソナ、`US-01`〜`US-25`＋`US-13B`、`NFR-1`〜`NFR-10`、スキーマ駆動 API カタログ、`ADR-001`〜`ADR-020`、Gate 0 著者レビュー承認。
- [x] **U1 + U1-QA — Walking Skeleton ＆ QA 基盤** — Go 1.26 + Echo v5 + `pgx/v5` + `sqlc` + `goose`（`00001`–`00002`）、埋め込み Vue 3 SPA、分離 `ringi-qa` スタック、`Clock` 注入型 `internal/testgen` ジャーニーエンジン＋台帳、CI ゲート構築。
- [x] **U2 + U2.1 — 認証・必須 2FA・複数部門組織・管理型 RBAC ＆ 管理 UX 基盤** — `argon2id`、Mailpit OTP＋WebAuthn パスキー、`httpOnly` Cookie＋HMAC CSRF、3階層レート制限、SMTP TLS 1.2+、38種 `ErrorReason` ローカライズ、サイドバー＆ページネーション管理画面。
- [x] **U3 — 申請種別カタログ＆データ駆動の承認経路ビルダー** — 構造化フィールド定義、`min_amount_yen` 金額しきい値ルール、リアルタイム経路プレビュー、`Q2=B` 自己承認禁止。
- [x] **U4 — ワークフローライフサイクル中核＆部門チェーン IDOR** — マルチサイクル状態機械、`Q1=B` 直接再開、10文字以上の理由強制、`US-13B` 取り下げ、参考共有、コメント、決裁済 `/print`、`P1`〜`P7`・`P10` ジャーニー。
- [x] **U5 — 主要業務画面＆A4 稟議書印刷ビュー** — 最古順 `/pending` ダッシュボード、スコープ別申請一覧、承認経路プレビュー付き申請フォーム、マルチサイクルタイムライン、`@media print` A4 稟議書。
- [x] **U6 — 代理承認・通知ドロワー・72時間滞留リマインダー** — `[starts_at, ends_at)` 代理ルーティング、`acted_on_behalf_of` 刻印、アプリ内通知ファンアウト、`testing/synctest` 検証済ワーカー、`P8`・`P9` ジャーニー。
- [x] **U7 — 監査エクスプローラー・安全 CSV 出力・運用ダッシュボード＆`/admin/docs`** — 監査複合インデックス、数式インジェクション対策済 UTF-8 BOM CSV、`/admin` 運用コマンド画面、`/admin/docs` 埋め込み設計書ビューアー（全 `89` OpenAPI 操作到達）。
- [x] **U8 — デザインシステム＆日英 i18n 仕上げ** — 3層 CSS トークン完全準拠（違反 `0`）、WCAG 2.1 AA コントラスト（`4.5:1` 以上）、キーボードフォーカストラップ、非色ステータスグリフ、日英 `{placeholder}` 完全一致。
- [x] **U9 — セキュリティ／並行競合ハードニング・`US-23` デモシード＆完全 CI ゲート** — 全ルート CSP／`1 MiB` 上限／`2fa_pending`／CSRF 監査、5部門 IDOR・`SELECT ... FOR UPDATE` 競合スイート、`testing.F` ファジング、`request_id` 相関 `slog`＋PII 非出力 `pgx` トレーサー＋内部 `METRICS_ADDR` RED メトリクス、`--preset=demo`、並列 26 テスト Playwright E2E（`retries: 0`）。
- [x] **U10 — 製品版ドキュメント・`CHANGELOG.md`＆`v1.0.0` クローズアウト** — 全 24 画面設計書・アーキテクチャ仕様の最終照合、日英ローカライズ QA スクリーンショット、スキル貢献明記、`CHANGELOG.md` 作成、最終 AIDLC 監査完了。

---

## 著者について

**Shital Mainali** — 大阪を拠点とするバックエンドエンジニア。[Travel & Transit](https://travel-transit.com) を開発・運営しています。

- GitHub: https://github.com/spiderb59
- LinkedIn: https://www.linkedin.com/in/shitalmainali

## ライセンス

[MIT](LICENSE)

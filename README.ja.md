[English](README.md) | [日本語](README.ja.md)

# Ringi

Ringi — メールやスプレッドシートで運用され続けている社内承認のための承認ワークフローエンジン（稟議システム）。

## 解決する課題

多くの企業では、多段階の社内承認（上長 → 課長 → 部長 → 経理）が依然としてメールスレッドや共有スプレッドシート上で回覧されており、次の 3 つの問題が日常的に発生している。

- **滞留（The stall）**: 承認者の会議や休暇中に申請が受信トレイやシートの奥で埋もれる。経過時間順の共通キューも、数日間放置されたステップを自動で知らせる仕組みもない。
- **証跡の欠落（The missing trail）**: 却下ではなく修正を求める「差し戻し」や休暇中の代理承認が行われた際、コメントや経緯が個別メールやチャットに散逸する。数か月後に、なぜ例外承認されたのか、各ステップで誰がいつ承認したのかを証明できない。
- **答えられない「自分の申請はいまどこにあるのか？」**: 発注を待つ申請者も月次締めを行う経理も、いま誰の手元で何日間止まっているかを一箇所で確認できない。

Ringi は、日本の企業実務における稟議フローに合わせて、メールとスプレッドシートによる場当たり的な回覧を明示的かつ監査可能な承認エンジンに置き換える。

## 構築する機能（v1）

- **複数部門構成と部門チェーン IDOR 防御**: 複数の部門（プロダクト部、営業部、カスタマーサービス部、経理・管理部、内部監査室など）および複数の部門長（部長）に対応し、全ユーザーを部門および階層（`employee` 一般社員／`manager` 課長／`department_head` 部長）で分類する。申請の閲覧権限は同一部門の上位管理チェーンおよび明示的な承認ステップに厳格に従い、同僚・部下・他部門からの ID 指定アクセス（IDOR）を `404` で遮断する。
- **必須二要素認証（2FA）と管理可能な RBAC**: ログイン時に **メール OTP**（ローカル開発では **Mailpit** 連携）または自身のアカウント／管理者アカウントから登録可能な **パスキー（WebAuthn）** による 2FA を必須とし、ロールと細粒度権限をデータベースで管理する RBAC（`applicant`、`approver`、`workflow_admin`、`auditor`、`admin` およびカスタムロール）を備える。
- **管理者が設定可能な申請種別**: 経費、休暇、購買、および汎用申請。各種別はタイトル、共通項目（件名・金額・理由／詳細）、種別固有項目、および承認ルートを持つ。
- **順序付き承認ルート**: 各ステップには特定のユーザーまたは組織ロール（`applicant_section_chief`、`applicant_department_head`、`finance_approver`）を指定でき、自己承認は厳格に禁止する。
- **データ駆動の金額条件ルール**: 承認ルートにしきい値条件を持たせることができる（例：100,000 円以上の申請では自動的に所属部門の部長承認ステップを挿入する）。条件分岐はハンドラ内の `if` 文ではなく、ルート定義データとして保持・評価する。
- **差し戻しと具体的な理由必須の却下**: 申請ライフサイクルは `draft`（下書き） → `submitted`（提出済） → `in review`（審査中） → `approved`（承認済）／`rejected`（却下）／`returned`（差し戻し）を辿る。却下と差し戻しはいずれも具体的な記述コメント（10 文字以上）を必須とする。差し戻しは却下ではなく、申請者が修正して再提出すると（金額変更でルート構造が変わらない限り）差し戻したステップから直接審査を再開する。
- **代理承認（Delegation）**: 休暇に入る承認者が代理承認者と有効期間を指定すると、期間中の承認待ちステップは代理承認者へルーティングされ、誰の代理として行動したかが監査ログに記録される。
- **参考共有（Watchers / CC）**: 承認ルート外の関係者（例：購買を事前把握する経理担当者や、休暇時の引き継ぎメンバー）を閲覧専用のウォッチャーとして共有でき、「参考共有された申請」一覧・ナビバー通知・監査ログと統合する（承認権限は一切付与されない）。
- **承認待ちダッシュボードと決裁済稟議書の印刷ビュー**: ログイン直後のホーム画面。「自分が承認すべき申請」を滞留時間の長い順（最古順）に経過時間・部門バッジ付きで表示する。**自分の申請一覧**・**参考共有**・管理職向けの同一部門 **部門内申請一覧** と複数サイクル対応タイムラインに加え、決裁済（承認済／却下）申請を紙や PDF で保管するための `@media print` A4 対応 **稟議書印刷ビュー（決裁欄・代理承認表記付き）** を提供する。
- **常設ナビバー通知バーと滞留リマインダー**: 画面上部ナビバーに未読件数バッジと展開式通知バーを常設し、**あらゆる更新イベント**（承認割当、再提出、中間ステップ承認の進捗、最終承認、差し戻し、却下、コメント投稿、代理承認変更、デフォルト 3 日超の滞留リマインダー）をリアルタイムに通知する（ワークフロー通知はアプリ内専用、SMTP/Mailpit はログイン 2FA 用 OTP 専用）。
- **追記専用の監査ログと CSV エクスポート**: 認証／2FA、状態遷移、承認アクション、参考共有、代理承認、RBAC／管理者変更のすべてを追記専用テーブルに記録する。行の更新・削除は DB トリガーとコードの双方で禁止し、部門・申請・実行者・期間で絞り込める監査エクスプローラおよび **監査ログ CSV エクスポート**（Excel 文字化け防止 UTF-8 BOM 付き・CSV 数式インジェクション対策済）を提供する。
- **実運用型のシステム管理者ダッシュボードと明示的デモシード**: `/admin` は単なる数値表示画面ではなく、部門横断の滞留・ブロック中ワークフローのトリアージ（緊急代理承認設定・手動リマインダー即時実行）、組織・承認ルートの設定不備診断、部門別フロー状況、2FA／パスキーリセット・セッション失効操作、重要監査ストリームを備えた運用コマンドダッシュボードとする。さらに複数部門・複数部門長・多様な申請状態を投入する明示的 CLI デモシード（本番経路では非実行）を提供する。

**v1 スコープ外（明示的除外）**: ドラッグ＆ドロップ式ワークフロービルダー（ルート設定は管理フォームで行う）、ファイル添付／領収書アップロード、メール・LINE 通知、マルチテナント（複数企業対応）、ネイティブモバイルアプリ（Web SPA のレスポンシブ対応のみ）。

## 構築方法

### 技術スタック

- **バックエンド**: Go（1.25+ 現行安定版）+ Echo v5、標準ライブラリ優先のイディオム（`context`、`errors`、`log/slog`）。
- **データベース**: PostgreSQL（`pgx` v5 + `sqlc`）、`//go:embed` でバイナリに埋め込む `goose` 連番・追記専用マイグレーション。ORM は使用しない。
- **フロントエンド**: Vue 3 + Vite SPA を `//go:embed` で Go バイナリに統合し、単一バイナリで API と UI を配信する。`vue-i18n` により日本語（`ja`）をデフォルト、英語（`en`）を第 2 言語とする。
- **認証・2FA・RBAC**: 同一オリジン `httpOnly` セッション Cookie + CSRF 保護、`argon2id` パスワード＋必須 2FA（ローカル Mailpit SMTP 経由の **メール OTP** または **WebAuthn パスキー**）、DB 管理型 RBAC ＋ 部門チェーン IDOR 防御。
- **スキーマ駆動 REST API と Docker Swagger UI**: すべての機能が専用の REST エンドポイント（`GET` / `POST` / `PUT` / `DELETE` — 監査ログは設計上 `GET` 専用）を持ち、ユニットごとに `api/openapi.yaml`（OpenAPI 3.1）を拡張して Docker 上の **Swagger UI（`:8081`）** で対話的に検証可能とし、`openapi-typescript` でフロントエンド型を自動生成する。
- **デリバリ**: マルチステージ Docker ビルド + `docker-compose` ローカル開発スタック（`app :8080` + `postgres :5434` + `mailpit :8025` + `swagger-ui :8081`）。
- **デザインシステム**: トークン駆動 UI — paper `#F6F2EA`、ink `#1C2321`、pine `#2F4A3C`、moss `#71835C`、vermillion `#D9481C`、sand `#E4DCC6`、フォントは `Fraunces`（見出し）、`Plus Jakarta Sans`（UI）、`IBM Plex Mono`（数値・データ）。グラデーション、グラスモーフィズム、汎用管理画面テンプレートを排し、状態を色だけで表現しない。

### 開発プロセス

- **Inception ゲート付きフル AIDLC**: `aidlc-docs/` で状態・設計成果物・監査履歴を管理する AIDLC（AI-Driven Development Lifecycle）で開発する。Unit 0 は独立した Inception フェーズとし、日本の企業実務に即したペルソナとユーザーストーリーを著者自身がレビュー・編集して承認するまで、スキャフォールドや実装コードは一切書かない。
- **スキル主導のエンジニアリング**: Go・バックエンド実装はすべて著者の [go-agent-skills](https://github.com/spiderb59/go-agent-skills)（`go-style-and-naming`、`go-error-handling`、`go-context`、`go-concurrency`、`go-http-production`、`go-echo`、`go-pgx-deep`、`go-sqlc-workflow`、`go-migrations-goose`、`go-postgres-testing`、`go-vue-spa-integration`、`go-docker-delivery`、`go-observability`、`go-quality-gates`、`go-security`、`go-config`、`go-logging`、`go-testing`、`go-project-layout`、`go-interfaces-and-design`）に従う。フロントエンドのトークン設計と UX／アクセシビリティ監査は著者のフロントエンドスキル群に従う。
- **テスト駆動開発（TDD）とエッジケース単体テスト**: 各実装ユニット（`U1`〜`U9`）は `Red → Green → Refactor` の TDD で進め、実装前に失敗するテストを先に記述し、金額しきい値境界・認可／IDOR 境界・並行競合・不正入力などのエッジケースをテーブル駆動 Go 単体テスト（`t.Run` + `go-cmp`、`testing/synctest`、`testing.F`）および Vitest で網羅する。
- **ブランチ／PR 規律**: `main` への直接コミットはこの初期ブートストラップのみとする。以降の全ユニット（`U0`〜`U10`）はユニットごとに 1 つのフィーチャーブランチと 1 つの Pull Request で進め、レビューとマージはすべて著者自身が行う。
- **日英バイリンガル設計ドキュメント規律（`docs/jp` & `docs/en`）**: すべてのユニットで（1）アーキテクチャ図（ローカル開発構成＋本番想定構成と全体フロー）、（2）マイグレーションごとに更新するデータベーススキーマ図、（3）ユーザー側・管理者側双方の画面設計書を日本語（`docs/jp/`）・英語（`docs/en/`）の両方で維持し、`//go:embed` でバイナリに埋め込んで管理画面内（`/admin/docs`）から直接閲覧可能とする。

## クイックスタート（ローカル Dev & QA）

環境構築・ポート構成・テスト実行・VPN 利用時の Docker トラブルシューティングの詳細は [docs/jp/operations/local-setup.md](docs/jp/operations/local-setup.md) を参照。

```bash
# 1. .env.local / .env.qa を初期化（256-bit SESSION_SECRET 自動生成）し、Dev スタック（:8080）を起動
make up

# 1b. 任意（development/QA 専用・production では実行拒否）：5部門・10ペルソナ・P1〜P10 全状態の US-23 デモデータを投入
make demo-seed

# 1c. 任意（development 環境専用）：環境変数でシステム管理者を 1 名シード
DEV_ADMIN_EMAIL=<email> DEV_ADMIN_PASSWORD=<12+-char-password> make dev-seed-admin

# 2. Dev と並行して分離 QA 環境（:8090, PostgreSQL :5435, Mailpit :8026）を起動・シード投入
make qa-up
make qa-seed

# 3. 任意：ローカル Vite HMR（:5173）の接続先を QA（:8090）／Dev（:8080）間で切り替え
make fe-qa   # または make fe-dev

# 4. 単体テスト、testcontainers PostgreSQL エンドポイントテスト、Playwright E2E の実行
make test-unit
make test-endpoint
make test-e2e
```

## ロードマップ

- [x] **Bootstrap** — 空リポジトリ作成、MIT `LICENSE`、`.gitignore`、計画版 `README.md` / `README.ja.md` を `main` に配置。
- [x] **U0** — Inception パック（ペルソナ、ユーザーストーリー、受入基準、非機能要件、アーキテクチャ概要、エンティティモデル案、v1 スコープ境界）。著者承認までハードストップ。
- [x] **U1** — スキャフォールド ＋ QA 基盤（`U1-QA`）：`go-project-layout` 準拠構成、CI（`go vet` → `golangci-lint` → `go test -race`、`sqlc` 乖離チェック、フロントエンド型チェック＋ビルド＋Playwright スモーク）、`docker-compose`（Dev ＋ 分離された `ringi-qa` スタック）、バックエンド駆動 QA バナー付き埋め込み SPA スケルトン、`goose` + `sqlc` Walking Skeleton、ジャーニーテストデータ生成エンジン＋台帳。
- [x] **U2** — 認証、必須 2FA（Mailpit OTP ＋ WebAuthn パスキー）、複数部門ユーザー、管理可能な RBAC、および `U2.1` 管理画面 UX 基盤（サイドバー構成・ページネーション・専用ページ化・マージ前ハードニング）。
- [x] **U3** — 申請種別＋承認ルート設定（管理画面）、データとしての金額しきい値ルール（OpenAPI `55/55` 操作、`ADM-CAT-01`..`03` 設計書＆スクリーンショット完備）。
- [x] **U4** — ライフサイクル中核：提出 → ステップエンジン → 承認／却下／差し戻し／取り下げ、`Q1=B` 直接再開、参考共有（CC）、コメント、決裁済み専用 `/print`、部門チェーン IDOR（`404`）、OpenAPI `75/75` 結合テスト（`-race`）。
- [x] **U5** — 主要画面：承認待ちダッシュボード、申請一覧（自分／参考共有／部署）、リアルタイム承認経路プレビュー付き申請作成フォーム、マルチサイクルタイムライン・コメント、決裁済み A4 印刷ビュー、Playwright E2E、`USR-WF-01`..`05` 設計書＆スクリーンショット。
- [x] **U6** — 代理承認、通知ドロワー、`testing/synctest` 検証済み 72 時間滞留リマインダーワーカー（OpenAPI `83/83` 操作）。
- [x] **U7** — 監査ログ：複合インデックス、読み取り専用監査エクスプローラー、数式インジェクション対策付き UTF-8 BOM CSV 出力、運用コマンドダッシュボード、手動リマインダー実行、トラバーサル防御付き `/admin/docs` ビューア（OpenAPI `89/89` 操作）。
- [x] **U8** — デザイン＋ i18n 仕上げパス：3層 CSS トークン厳守（`lint:tokens` = `0`、`tabular-nums`、A4 `@media print`）、WCAG 2.1 AA コントラスト（`4.5:1` 以上）、モーダルフォーカストラップ、色非依存ステータスグリフ、日英コピー・`{placeholder}` 完全一致、Playwright ロケール／a11y／レスポンシブ E2E（`18/18` 合格）。
- [x] **U9** — ハードニング：`go-security` 全ルート CSP／`1 MiB` ボディ上限／`2fa_pending`／CSRF 監査、5部門 `testcontainers` IDOR・`SELECT ... FOR UPDATE` 並行競合スイート、`testing.F` CSV／コメントファジング、`X-Request-Id` `slog`＋PII 非出力 `pgx` トレーサー＋内部 `METRICS_ADDR` RED メトリクス、`--preset=demo`（`US-23`）、並列 26 テスト Playwright ペルソナマトリクス（`retries: 0`）、`make test-all`＋`make vulncheck` CI 必須マージゲート。
- [ ] **U10** — ドキュメント＋クローズアウト：計画版 README を製品版 `README.md` + `README.ja.md` へ進化（概要、課題、スクリーンショット、アーキテクチャ、適用した `go-agent-skills` の解説）、`CHANGELOG.md`、最終 AIDLC 監査。

## ステータス

Status: Unit 9 (Security/IDOR Hardening, Observability, Multi-Department Demo Seed & Full E2E CI Gate) complete on `unit/9-hardening-and-demo-seed` — ready for PR review/merge (Unit 8 merged in PR #10 at `ddf9a2e`). Next: Unit 10.（Unit 9 セキュリティ・可観測性・デモシード・E2E CI ゲート完了 — PR レビュー待ち。次フェーズ：Unit 10 製品ドキュメント＆クローズアウト）

## 著者について

**Shital Mainali** — 大阪を拠点とするバックエンドエンジニア。[Travel & Transit](https://travel-transit.com) を開発・運営している。

- GitHub: https://github.com/spiderb59
- LinkedIn: https://www.linkedin.com/in/shitalmainali

## ライセンス

[MIT](LICENSE)

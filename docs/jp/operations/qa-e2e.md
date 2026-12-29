# QA 環境・Playwright E2E 運用手順書

## 1. QA スタック構成（`compose.qa.yaml`、プロジェクト `ringi-qa`）

| サービス | ホストポート | 備考 |
|---|---:|---|
| Ringi アプリ（BE + 埋込 SPA） | `8090` | `APP_ENV=qa`、`TESTDATA_ENABLED=on` |
| PostgreSQL（`ringi_qa` ボリューム） | `5435` | 開発環境（`:5434`）から完全分離 |
| Mailpit Web UI | `8026` | 6桁メール OTP の確認 |
| Mailpit SMTP | `1026` | QA アプリからの OTP メール受信 |

## 2. ライフサイクルコマンド

```bash
make qa-up      # 分離された ringi-qa スタックをビルド・起動（/readyz 待機）
make qa-seed    # /ringi app:generate-test-data --preset=demo を実行（冪等・US-23 全ペルソナ投入）
make qa-reset   # ringi_qa DB を再作成し、自動マイグレーション・SeedRBAC 後に qa-seed 実行
make test-e2e   # retries=0 & --fail-on-flaky-tests で全 26 件の並列 Playwright E2E を実行（:8090 対象）
make qa-down    # ringi-qa コンテナを停止・削除
```

## 3. シード済み QA & `US-23` マルチ部門デモデータ（`--preset=demo`）

`TESTDATA_ENABLED=on` のときのみ有効化される（`APP_ENV=production` では起動時検証と CLI 実行前ガードの二重チェックで厳格に拒否）。冪等設計であり、`make qa-seed`（または Dev 向けの `make demo-seed`）を再実行しても重複せずパスワードも変更されない。

| 区分 | 主なシード内容 | ロール / 構成 | 共通パスワード（QA/ローカル専用） |
|---|---|---|---|
| QA 専用アカウント | 部署 `QA`、`admin@qa.local`、`applicant@qa.local` | `admin` / `applicant` | `RingiQA-Local-2026!` |
| 5 業務部門 | `PROD`（部長 2 名：`ren.tanaka` / `yui.watanabe`）、`SALES`、`CS`、`FIN`、`AUDIT` | 階層＋上長リンク設定済 | `RingiQA-Local-2026!` |
| 10 ペルソナ（14 名） | `kenta.sato`, `misaki.takahashi`, `seiichi.yamamoto`, `daichi.mori`, `ren.tanaka`, `yui.watanabe`, `takumi.kobayashi`, `hiroto.suzuki`, `naoki.shimizu`, `mei.yoshida`, `sora.kato`, `haruka.ito` (`is_finance_approver`), `ayaka.nakamura` (`workflow_admin`), `kenji.fujimoto` (`auditor`) | 全 5 組込 RBAC ロール網羅 | `RingiQA-Local-2026!` |
| 申請種別 & `P1`–`P10` | `EXPENSE`, `PURCHASE`, `LEAVE`, `GENERAL`（10 万円以上部長承認ルール）＋ `P1`〜`P10` 全状態稟議・有効な代理承認・72h 超滞留リマインド | 全 37 台帳レコード記録済 | — |

これらの認証情報はローカル・CI の隔離 QA スタック専用である。

## 4. Mailpit OTP 取得と並列ワーカー制御

- `web/e2e/fixtures.ts` は `http://localhost:8026/api/v1/search?query=to:<recipient>` をポーリングする。
- `snapshotMessageIDs` で `/login` 送信前に既存の Mailpit メッセージ ID を記録するため、`waitForOTP` が過去ログインの古いコードを拾うことはない。
- `loginWithEmailOTP` は同一メールアドレスのログイン処理を一時ファイルロック（`os.tmpdir()` の `wx` ロック）で直列化し、並列 Playwright ワーカーが 5 回失敗ロックアウトを消費し合うのを防ぐ。

## 5. パスキー E2E のステータス

- **ステータス: 合格（スキップなし）**。
- `web/e2e/auth.spec.ts` は `http://localhost:8090` 上で Chromium CDP 仮想オーセンティケータ（`WebAuthn.enable` + `WebAuthn.addVirtualAuthenticator`、`ctap2` / `internal`、resident key + user verification）を有効化し、新規作成したユーザーへのパスキー登録・サインアウト・パスキー 2FA ログインを検証する。

## 6. E2E カバレッジ（`web/e2e/` — 全 13 スペック・26 テスト、`retries: 0`）

- `smoke.spec.ts` — バックエンド駆動の深朱色（`#9E2D0D`）`QA ENVIRONMENT` バナー、`(QA)` タイトル接尾辞、ログインシェル。
- `auth.spec.ts` — 管理者メール OTP ログイン、不正 OTP 拒否＋正しい OTP での再試行、仮想オーセンティケータによるパスキー登録・ログイン。
- `admin-departments.spec.ts` — 部署の作成・編集・確認付き削除、役職階層表示名の上書き・リロード永続化・リセット（`finally` で既定値へ復帰）。
- `admin-users.spec.ts` — ユーザー追加・編集、セッション失効のキャンセル＋確定、パスキー初期化のキャンセル＋確定、無効化の確認。
- `admin-roles.spec.ts` — 権限チェックボックス付きカスタムロールの作成・編集・確認付き削除。
- `unauthorized.spec.ts` — 未認証の `/login` リダイレクト、非管理者の管理ナビ非表示および `/admin/*` ルートのアクセス拒否リダイレクト。
- `pending-dashboard.spec.ts` — ワークフローサイドバーリンクとスコープ別申請一覧・検索フィルタ。
- `lifecycle-decisions.spec.ts` — 申請作成画面とリアルタイム承認ルートプレビュー、未知 ID の `404` ガード。
- `print-view.spec.ts` — 未決裁・未知申請の印刷不可ガード（`print-undecided-guard`）。
- `delegation-notifications.spec.ts` — サイドバーからの代理承認設定画面遷移とフォーム描画。
- `admin-ops-audit.spec.ts` — 運用コマンドダッシュボード（`/admin`）、監査エクスプローラ（`/admin/audit`）、設計ドキュメントビューア（`/admin/docs` `JP`/`EN` 切替）。
- `i18n-a11y.spec.ts` — `JA` ↔ `EN` ライブ切替・リロード永続化・`<html lang>` 同期、モーダル `Escape` キーフォーカス復帰、デスクトップ／モバイル（`375×812`）ドロワー検証。
- `persona-matrix.spec.ts` — `US-23` 全 10 ペルソナおよび `P1`〜`P10` 全ライフサイクル状態・10 万円閾値プレビュー・プロダクト部共同部長監督可視性・他部門 IDOR `404`・代理承認帰属・72 時間超滞留リマインド通知・決裁済 A4 印刷ビュー・読み取り専用内部監査人 UTF-8 BOM CSV エクスポートの並列横断検証。

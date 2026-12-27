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
make qa-seed    # /ringi app:generate-test-data --all を実行（冪等）
make qa-reset   # ringi_qa DB を再作成し、自動マイグレーション・SeedRBAC 後に qa-seed 実行
make test-e2e   # cd web && npx playwright test（:8090 対象、:8080 指定時は例外）
make qa-down    # ringi-qa コンテナを停止・削除
```

## 3. シード済み QA アカウント（`qa-accounts` ジャーニー）

`TESTDATA_ENABLED=on` のときのみ登録される（本番では起動時に `TESTDATA_ENABLED=on` を拒否する）。冪等設計であり、`make qa-seed` を再実行しても重複せずパスワードも変更されない。

| エンティティ | 識別子 | ロール / 階層 | QA 専用パスワード |
|---|---|---|---|
| 部署 | コード `QA`（`QA部門` / `QA`） | 有効 | — |
| 管理者 | `admin@qa.local` | `admin` / `department_head` | `RingiQA-Local-2026!` |
| 申請者 | `applicant@qa.local` | `applicant` / `employee` | `RingiQA-Local-2026!` |

これらの認証情報はローカル・CI の隔離 QA スタック専用である。

## 4. Mailpit OTP 取得と並列ワーカー制御

- `web/e2e/fixtures.ts` は `http://localhost:8026/api/v1/search?query=to:<recipient>` をポーリングする。
- `snapshotMessageIDs` で `/login` 送信前に既存の Mailpit メッセージ ID を記録するため、`waitForOTP` が過去ログインの古いコードを拾うことはない。
- `loginWithEmailOTP` は同一メールアドレスのログイン処理を一時ファイルロック（`os.tmpdir()` の `wx` ロック）で直列化し、並列 Playwright ワーカーが 5 回失敗ロックアウトを消費し合うのを防ぐ。

## 5. パスキー E2E のステータス

- **ステータス: 合格（スキップなし）**。
- `web/e2e/auth.spec.ts` は `http://localhost:8090` 上で Chromium CDP 仮想オーセンティケータ（`WebAuthn.enable` + `WebAuthn.addVirtualAuthenticator`、`ctap2` / `internal`、resident key + user verification）を有効化し、新規作成したユーザーへのパスキー登録・サインアウト・パスキー 2FA ログインを検証する。

## 6. E2E カバレッジ（`web/e2e/`）

- `smoke.spec.ts` — バックエンド駆動の朱色 `QA ENVIRONMENT` バナー、`(QA)` タイトル接尾辞、ログインシェル。
- `auth.spec.ts` — 管理者メール OTP ログイン、不正 OTP 拒否＋正しい OTP での再試行、仮想オーセンティケータによるパスキー登録・ログイン。
- `admin-departments.spec.ts` — 部署の作成・編集・確認付き削除、役職階層表示名の上書き・リロード永続化・リセット（`finally` で既定値へ復帰）。
- `admin-users.spec.ts` — ユーザー追加・編集、セッション失効のキャンセル＋確定、パスキー初期化のキャンセル＋確定、無効化の確認。
- `admin-roles.spec.ts` — 権限チェックボックス付きカスタムロールの作成・編集・確認付き削除。
- `unauthorized.spec.ts` — 未認証の `/login` リダイレクト、非管理者の管理ナビ非表示および `/admin/*` 全3ルートの `/account/security` リダイレクト。

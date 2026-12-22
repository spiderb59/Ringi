# ユーザー画面設計 — Ringi

## 1. ルートシェルおよびバックエンド駆動 QA バナー

- **QA 環境バナー（`ADR-016`）**:
  - フロントエンドのビルドフラグではなく、`GET /api/v1/meta`（`environment === "qa"`）の応答のみを根拠に表示する。
  - 上部に朱色のランドマークバー（`data-testid="qa-banner"`）と警告記号＋`"QA ENVIRONMENT"` 文言を表示し（色だけに依存しない）、`document.title` に `" (QA)"` を付与する。
  - `development` / `production` 接続時は一切表示されない。
- **ナビゲーション・言語切替**:
  - `JA` / `EN` 切替ボタン（`data-testid="locale-toggle"`）は認証済み時に `PUT /api/v1/auth/me/preferences` で設定を永続化する。
  - 管理メニュー（部署・ユーザー・ロール）は対応する権限を持つユーザーのみに表示する。

## 2. 二段階サインイン（`/login`）

- メールアドレス（`#login-email`）とパスワード（`#login-password`）を入力し、`POST /api/v1/auth/login` を送信する。
- 成功時（`200`）はメモリ上の Pinia 認証ストアを `preauth`（`ringi_2fa_pending` `httpOnly` Cookie）へ遷移させ、`/login/2fa` へ移動する。二要素認証完了前に認証済み画面は描画しない。
- 認証失敗時はアカウント存在を漏洩しないエラーを `data-testid="login-error"` に表示する。

![サインイン画面](images/login.png)

## 3. 必須二要素認証（`/login/2fa`）

- **メール認証コード（`data-testid="mode-email-otp"`）**:
  - 6桁数字コード（`data-testid="otp-input"`、`inputmode="numeric"`、`autocomplete="one-time-code"`）で `POST /api/v1/auth/2fa/email/verify` を実行する。
  - 再送信ボタン（`data-testid="resend-otp-button"`、`POST /api/v1/auth/2fa/email/resend`）は 60 秒クールダウン（`429`）を遵守する。
  - 不正なコードは `data-testid="two-factor-error"` に表示され、正しいコードでの再試行は成功する。
- **パスキー（`data-testid="mode-passkey"`）**:
  - ブラウザの WebAuthn API（`navigator.credentials.get`）を用い、`POST /api/v1/auth/2fa/passkey/begin` → `.../finish` を実行する。
  - メール OTP とパスキーは自由に切り替え可能で、`data-testid="back-to-login"` で `/login` に戻れる。

![二要素認証画面（メール OTP）](images/two-factor-email.png)

## 4. アカウント・セキュリティ（`/account/security`）

- `GET /api/v1/auth/me` からプロフィール（所属部署・役職階層・認証方式・付与ロール）を表示する。CSRF トークンはメモリ内のみで保持し、`localStorage` / `sessionStorage` には保存しない。
- **セルフサービス・パスキー管理**:
  - 一覧（`GET /api/v1/auth/me/passkeys`）、登録（`POST .../begin` + `.../finish`）、名前変更（`PUT .../{passkeyId}`）、確認付き削除（`DELETE .../{passkeyId}`）。
- **パスワード変更**:
  - `PUT /api/v1/auth/me/password` を実行し、現在のセッションを維持したまま他端末の有効セッションを即座に失効させる。

![アカウント・セキュリティ画面](images/account-security.png)

## 5. 未認証・権限不足時のリダイレクト

- 未認証での保護ルート（`/admin/*` を含む）アクセスは `/login`（`login-shell`）へリダイレクトする。
- `preauth` 状態のユーザーは `/login/2fa` 以外に遷移できない。
- 必要な管理権限を持たない認証済みユーザーの `/admin/*` アクセスは `/account/security` へリダイレクトする。

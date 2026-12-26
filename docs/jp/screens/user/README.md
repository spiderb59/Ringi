# ユーザー画面 — エンジニアリング仕様書

> **ステータス**: 実装済み（`U2` + `U2.1`） · **構成**: Vue 3（`<script setup lang="ts">`）、Pinia、Vue Router、`vue-i18n`（`ja` 既定・`en` 対応）、3層 CSS デザイントークン。

## 1. シェルとルーティング構成

| ルート | ルート名 | シェル | 認証フェーズ | 用途 |
|---|---|---|---|---|
| `/login` | `login` | `CenteredAuthShell`（サイドバーなし） | `anonymous` | 第1段階：メール・パスワード認証。 |
| `/login/2fa` | `two-factor` | `CenteredAuthShell`（サイドバーなし） | `preauth` | 第2段階：必須二要素認証（メール OTP または WebAuthn パスキー）。 |
| `/account/security` | `account-security` | `AuthenticatedShell`（左サイドバー） | `authenticated` | プロフィール確認、パスキー管理、パスワード変更。 |
| `/:pathMatch(.*)*` | `not-found` | `AuthenticatedShell` / リダイレクト | `authenticated` | 未知の認証済みパス向け 404 ページ。 |

### ルートガード状態遷移

```mermaid
stateDiagram-v2
    [*] --> Anonymous
    Anonymous --> PreAuth: POST /api/v1/auth/login (200)
    PreAuth --> Authenticated: POST /api/v1/auth/2fa/email/verify または /passkey/finish (200)
    PreAuth --> Anonymous: 別アカウントでサインイン / チャレンジ期限切れ
    Authenticated --> Anonymous: POST /api/v1/auth/logout (204) または 401
```

## 2. 画面別仕様

### 2.1 サインイン（`/login`）

- **コンポーネント**: `web/src/views/LoginView.vue`（`CenteredAuthShell.vue` 内）。
- **API**: `POST /api/v1/auth/login` → 短命の `ringi_2fa_pending` `HttpOnly` Cookie を発行し、認証ストアを `preauth` へ遷移。
- **セキュリティ・UX**:
  - `401` 時は汎用エラーメッセージを表示し、アカウント列挙を防止。
  - 二要素認証完了前に認証済みコンテンツを一切描画しません。
  - `GET /api/v1/meta` が `environment === "qa"` の場合、画面最上部に朱色の `QA ENVIRONMENT` バナーを表示。
- **主な `data-testid`**: `login-shell`, `login-email`, `login-password`, `login-submit`, `locale-toggle`, `qa-banner`。

![サインイン画面](images/login.png)

### 2.2 必須二要素認証（`/login/2fa`）

- **コンポーネント**: `web/src/views/TwoFactorView.vue`（`CenteredAuthShell.vue` 内）。
- **認証方式**（画面上で切り替え可能）:
  - **メール OTP**: `POST /api/v1/auth/2fa/email/verify`（6桁数字、有効期限5分、5回試行ロック）、`POST /api/v1/auth/2fa/email/resend`（60秒クールダウン）。
  - **パスキー（WebAuthn）**: `POST /api/v1/auth/2fa/passkey/begin` → ネイティブ `navigator.credentials.get` → `POST /api/v1/auth/2fa/passkey/finish`。
- **成功時**: サーバーが `ringi_session` `HttpOnly` Cookie を発行。SPA は `GET /api/v1/auth/me` でプロフィール・権限・メモリ内 `X-CSRF-Token` を取得。
- **主な `data-testid`**: `two-factor-view`, `mode-email`, `mode-passkey`, `otp-input`, `verify-otp-submit`, `resend-otp-button`, `two-factor-error`, `use-passkey-button`。

![二要素認証（メール OTP）画面](images/two-factor-email.png)

### 2.3 アカウントとセキュリティ（`/account/security`）

- **コンポーネント**: `web/src/views/AccountSecurityView.vue` + `useAccountSecurity.ts`（`AuthenticatedShell.vue` 内）。
- **シェル機能**: 左サイドバー（`アカウント` セクション＋権限連動の `管理` セクション。非管理者には管理リンク非表示）、フッターのメール・言語切替・サインアウト・コンパクトなステータス行、スキップリンク、`56.25em` 未満でのモバイルドロワー収納（`nav-toggle`）。
- **主な機能**:
  - **プロフィール表示**: メール、表示名、所属部署、役職階層、今回の認証方式、付与ロール。
  - **パスキー管理**: 一覧（`GET /api/v1/auth/me/passkeys`）、登録（WebAuthn `begin`/`finish`）、表示名変更（`PUT .../{id}`）、削除（`DELETE .../{id}`・二段階確認）。
  - **パスワード変更**: `PUT /api/v1/auth/me/password`（12文字以上。現在のセッション以外を即時失効）。
- **主な `data-testid`**: `account-security-view`, `app-sidebar`, `nav-account-security`, `new-passkey-label`, `register-passkey-button`, `passkey-list`, `passkey-notice`, `signout-button`。

![アカウント・セキュリティ画面](images/account-security.png)

## 3. アクセシビリティ・セキュリティ不変条件

- CSRF トークンおよび認証状態は Pinia のメモリ内のみに保持（`localStorage` / `sessionStorage` 不使用）。
- すべての入力要素にラベルと適切な `autocomplete` を設定し、エラーは `aria-live` 領域で通知。
- 色・余白・タイポグラフィはすべて CSS デザイントークン参照（`npm run lint:tokens` 違反 `0`）。
- `ja`/`en` 翻訳キーの完全一致を `tokens-i18n.spec.ts` で強制。

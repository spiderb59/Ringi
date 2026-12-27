---
screen_id: AUTH-02
routes:
  - /login/2fa
components:
  - web/src/views/TwoFactorView.vue
  - web/src/components/layout/CenteredAuthShell.vue
  - web/src/stores/auth.ts
  - web/src/composables/useWebAuthn.ts
  - web/src/composables/useRetryCooldown.ts
permissions: []
operations:
  - verifyEmailOTP
  - resendEmailOTP
  - beginPasskeyLogin
  - finishPasskeyLogin
  - getMe
testids:
  - two-factor-view
  - mode-email-otp
  - mode-passkey
  - two-factor-error
  - two-factor-notice
  - otp-input
  - verify-otp-submit
  - resend-otp-button
  - passkey-login-panel
  - passkey-verify-button
  - back-to-login
i18n_prefix: twoFactor
audit_events:
  - auth.login_succeeded
  - auth.2fa_failed
  - auth.otp_resent
---

# `AUTH-02` 二要素認証（OTP / パスキー）

## 1. 概要

一次認証（`AUTH-01`）を通過した `preauth` 状態の利用者に対し、メール OTP またはパスキー（WebAuthn）による必須の二要素認証を完了させる画面です。

## 2. アクセス条件・遷移

| 項目 | 内容 |
| --- | --- |
| ルート | `/login/2fa` |
| 認証要件 | 事前認証（`preauth`）のみ。未認証は `/login`、認証済みは `postLoginLocation` へ自動遷移 |
| 必要権限 | なし |
| 遷移元 | `AUTH-01` 一次認証成功時 |
| 遷移先 | 成功時: `postLoginLocation`（ロール別ランディングまたは安全な `redirect`）。戻る操作: `AUTH-01` |

## 3. 画面レイアウト

`CenteredAuthShell`（`SYS-02`）内にモード切替（メール OTP / パスキー）、エラー／通知領域、検証フォーム、再送ボタン、「ログインに戻る」ボタンを配置します。

![AUTH-02 二要素認証（メール OTP）](../user/images/two-factor-email.png)

## 4. 項目定義

| 項目名 | 種別 | `mode` | 必須 | 初期値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 認証方式タブ（メールOTP） | `button` | both | — | 選択可 | OTP 検証パネル表示 | `mode-email-otp` | `twoFactor.emailOtpTab` |
| 認証方式タブ（パスキー） | `button` | both | — | 登録済み時有効 | パスキー検証パネル表示 | `mode-passkey` | `twoFactor.passkeyTab` |
| OTP コード | `input` | both | ○ | 空 | 6桁数字、`autocomplete="one-time-code"` | `otp-input` | `twoFactor.otpLabel` |
| OTP 検証ボタン | `button[type=submit]` | both | — | 有効 | 送信中／`429` クールダウン中無効 | `verify-otp-submit` | `twoFactor.verifyButton` |
| OTP 再送ボタン | `button` | both | — | 有効 | 再送クールダウン中無効 | `resend-otp-button` | `twoFactor.resendButton` |
| パスキー検証ボタン | `button` | both | — | 有効 | `navigator.credentials.get` 実行 | `passkey-verify-button` | `twoFactor.passkeyButton` |
| ログインに戻る | `button` | both | — | 有効 | `preauth` を破棄し `/login` へ | `back-to-login` | `twoFactor.backToLogin` |

## 5. アクション定義

| 操作 | トリガー | `mode` | 事前条件 | 実行内容 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| OTP 検証 | `verify-otp-submit` | both | 6桁入力 | `verifyEmailOTP` → `getMe` | セッション確立し `postLoginLocation` へ遷移 | `two-factor-error` 表示（`429` クールダウン対応） |
| OTP 再送 | `resend-otp-button` | both | クールダウン外 | `resendEmailOTP` | `two-factor-notice` 表示 | `two-factor-error` 表示 |
| パスキー検証 | `passkey-verify-button` | both | WebAuthn 対応 | `beginPasskeyLogin` → `finishPasskeyLogin` → `getMe` | セッション確立し `postLoginLocation` へ遷移 | `two-factor-error` 表示 |

## 6. API マッピング

| `operationId` | メソッド / パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `verifyEmailOTP` | `POST /api/v1/auth/2fa/email/verify` | `VerifyEmailOTPRequest` | `200 OK` | `401`, `422`, `429` |
| `resendEmailOTP` | `POST /api/v1/auth/2fa/email/resend` | なし | `200 OK` | `401`, `429` |
| `beginPasskeyLogin` | `POST /api/v1/auth/2fa/passkey/begin` | なし | `200 OK` | `401`, `409`, `429` |
| `finishPasskeyLogin` | `POST /api/v1/auth/2fa/passkey/finish` | `WebAuthnAssertionRequest` | `200 OK` | `401`, `422`, `429` |
| `getMe` | `GET /api/v1/auth/me` | なし | `200 OK` | `401` |

## 7. 画面状態

| 状態 | 表示内容 | 操作可否 |
| --- | --- | --- |
| OTP 入力 | 6桁入力・再送ボタン | 有効 |
| パスキー待機 | `passkey-login-panel` | 検証ボタン有効 |
| 検証エラー | `two-factor-error` | 再試行可 |
| レート制限（`429`） | 秒数カウントダウン | クールダウン中無効 |

## 8. メッセージ一覧

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| エラー | `errors.unknown` | 想定外エラー |
| 通知 | `twoFactor.resentNotice` | OTP 再送完了 |

## 9. 権限・セキュリティ

- `preauth` Cookie は全保護 API で拒否（`HashSessionToken` がプレフィックス検証）。
- OTP は SHA-256 ハッシュ保存・試行回数上限（5回）・再送クールダウンを適用。
- 関連監査イベント: `auth.login_succeeded`, `auth.2fa_failed`, `auth.otp_resent`。

## 10. i18n・アクセシビリティ

- `twoFactor.*` を `ja.json` / `en.json` で完全同期。
- エラー・通知は `role="alert"` / `aria-live` で通知。

## 11. テストトレーサビリティ

| テスト種別 | ファイル | 検証内容 |
| --- | --- | --- |
| Go エンドポイント | `internal/endpoint/otp_lockout_postgres_test.go` | OTP 上限・再送制限・監査 |
| Vitest | `web/src/__tests__/auth-flow.spec.ts` | OTP / パスキー切替・成功／失敗 |
| Playwright E2E | `web/e2e/auth.spec.ts` | 実ブラウザでの 2FA 完了 |

## 12. 制約・改訂履歴

### 制約事項

- ページリロード時はインメモリ `preauth` 状態がリセットされ `/login` へ戻ります。

### 改訂履歴

| 日付 | コミット | 内容 |
| --- | --- | --- |
| 2026-12-27 | `D2` | 初版作成 |

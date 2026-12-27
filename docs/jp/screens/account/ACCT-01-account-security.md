---
screen_id: ACCT-01
routes:
  - /account/security
components:
  - web/src/views/AccountSecurityView.vue
  - web/src/composables/useAccountSecurity.ts
  - web/src/composables/useWebAuthn.ts
  - web/src/composables/useRetryCooldown.ts
permissions: []
operations:
  - listMyPasskeys
  - beginPasskeyRegistration
  - finishPasskeyRegistration
  - updateMyPasskeyLabel
  - deleteMyPasskey
  - updateMyPassword
testids:
  - account-security-view
  - passkey-error
  - passkey-notice
  - new-passkey-label
  - register-passkey-button
  - passkey-unsupported
  - retry-passkeys
  - passkeys-empty
  - passkey-list
  - rename-passkey-button
  - rename-passkey-input
  - save-rename-button
  - delete-passkey-button
  - confirm-delete-passkey
  - password-error
  - password-notice
  - update-password-button
i18n_prefix: security
audit_events:
  - security.passkey_registered
  - security.passkey_updated
  - security.passkey_deleted
  - auth.password_changed
  - auth.password_change_failed
---

# `ACCT-01` アカウントとセキュリティ

## 1. 概要

認証済みユーザー自身のプロフィール確認、パスキー（WebAuthn）の登録・名称変更・削除、およびパスワード変更を行う画面です。

## 2. アクセス条件・遷移

| 項目 | 内容 |
| --- | --- |
| ルート | `/account/security` |
| 認証要件 | 認証済み |
| 必要権限 | なし（本人のみ操作可能） |
| 遷移元 | サイドバー `nav-account-security`、非管理者のログイン後ランディング |
| 遷移先 | 同一画面（通知・状態更新） |

## 3. 画面レイアウト

`AuthenticatedShell`（`SYS-01`）内にプロフィールカード、パスキー管理セクション、パスワード変更フォームを縦に配置します。

![ACCT-01 アカウントとセキュリティ](../user/images/account-security.png)

## 4. 項目定義

| 項目名 | 種別 | `mode` | 必須 | 初期値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 新規パスキーラベル | `input` | both | ○ | 空 | 1〜100文字 | `new-passkey-label` | `security.labelPlaceholder` |
| パスキー登録ボタン | `button` | both | — | 有効 | WebAuthn 対応時のみ実行 | `register-passkey-button` | `security.registerButton` |
| パスキー一覧 | `ul` | both | — | 読込結果 | 名前変更・削除（確認付き） | `passkey-list` | `security.passkeysHeading` |
| パスワード更新ボタン | `button` | both | — | 有効 | 12文字以上・一致チェック・`429` クールダウン | `update-password-button` | `security.updatePasswordButton` |

## 5. アクション定義

| 操作 | トリガー | `mode` | 事前条件 | 実行内容 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| パスキー登録 | `register-passkey-button` | both | ラベル1〜100文字 | `beginPasskeyRegistration` → `finishPasskeyRegistration` | 一覧追加・通知表示 | `passkey-error` 表示 |
| パスキー名称変更 | `save-rename-button` | both | ラベル1〜100文字 | `updateMyPasskeyLabel` | 行更新・通知表示 | `passkey-error` 表示 |
| パスキー削除 | `confirm-delete-passkey` | both | 確認操作後 | `deleteMyPasskey` | 行削除・通知表示 | `passkey-error` 表示 |
| パスワード変更 | `update-password-button` | both | 現パスワード・12文字以上・確認一致 | `updateMyPassword` | フォームクリア・通知表示 | `password-error` 表示（`429` 対応） |

## 6. API マッピング

| `operationId` | メソッド / パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `listMyPasskeys` | `GET /api/v1/auth/me/passkeys` | なし | `200 OK` | `401`, `429` |
| `beginPasskeyRegistration` | `POST /api/v1/auth/me/passkeys/begin` | なし | `200 OK` | `401`, `429` |
| `finishPasskeyRegistration` | `POST /api/v1/auth/me/passkeys/finish` | `PasskeyRegistrationFinishRequest` | `201 Created` | `401`, `409`, `422`, `429` |
| `updateMyPasskeyLabel` | `PUT /api/v1/auth/me/passkeys/{passkeyId}` | `UpdatePasskeyLabelRequest` | `200 OK` | `401`, `404`, `422`, `429` |
| `deleteMyPasskey` | `DELETE /api/v1/auth/me/passkeys/{passkeyId}` | なし | `204 No Content` | `401`, `404`, `429` |
| `updateMyPassword` | `PUT /api/v1/auth/me/password` | `UpdatePasswordRequest` | `204 No Content` | `401`, `422`, `429` |

## 7. 画面状態

| 状態 | 表示内容 | 操作可否 |
| --- | --- | --- |
| 読込中 | ローディング表示 | 無効 |
| 空状態 | `passkeys-empty` | 登録可 |
| WebAuthn 非対応 | `passkey-unsupported` | 登録無効 |
| 読込エラー | `retry-passkeys` | 再試行可 |

## 8. メッセージ一覧

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| 通知 | `security.passkeyRegisteredNotice` | パスキー登録完了 |
| 通知 | `security.passwordUpdatedNotice` | パスワード更新完了 |
| エラー | `security.passwordMismatch` | 確認パスワード不一致 |

## 9. 権限・セキュリティ

- 所有者以外のパスキー操作は `404 Not Found`（IDOR 非列挙）。
- 全更新系 API は CSRF ヘッダ必須。`401` は中央フック（`B4`）が一元処理。
- 関連監査イベント: `security.passkey_registered`, `security.passkey_updated`, `security.passkey_deleted`, `auth.password_changed`, `auth.password_change_failed`。

## 10. i18n・アクセシビリティ

- `security.*` を `ja.json` / `en.json` で対称管理。
- エラー・通知領域は `role="alert"` / `aria-live` で通知。

## 11. テストトレーサビリティ

| テスト種別 | ファイル | 検証内容 |
| --- | --- | --- |
| Go エンドポイント | `internal/endpoint/auth_passkey_postgres_test.go` | パスキー登録・更新・削除・IDOR拒否 |
| Vitest | `web/src/__tests__/auth-flow.spec.ts` | パスキー一覧／登録／変更／削除・パスワード変更 |
| Playwright E2E | `web/e2e/auth.spec.ts` | 仮想認証器でのパスキー登録→サインイン |

## 12. 制約・改訂履歴

### 制約事項

- なし。

### 改訂履歴

| 日付 | コミット | 内容 |
| --- | --- | --- |
| 2026-12-27 | `D2` | 初版作成 |

---
screen_id: AUTH-01
routes:
  - /login
components:
  - web/src/views/LoginView.vue
  - web/src/components/layout/CenteredAuthShell.vue
  - web/src/stores/auth.ts
  - web/src/composables/useRetryCooldown.ts
  - web/src/router/navigation.ts
permissions: []
operations:
  - login
testids:
  - login-shell
  - login-error
  - login-submit
i18n_prefix: login
audit_events:
  - auth.challenge_issued
  - auth.login_failed
  - auth.login_throttled
---

# `AUTH-01` サインイン（Sign In）

## 1. 概要

メールアドレスとパスワードによる一次認証を行い、必須の二要素認証（`AUTH-02`）へ遷移する利用者向けサインイン画面です。アカウント存在有無を漏らさない汎用エラー表示、`429 Retry-After` クールダウン制御、およびディープリンク（`?redirect=...`）保持を備えます。

## 2. アクセス条件・遷移

| 項目 | 内容 |
| --- | --- |
| ルート | `/login` |
| 認証要件 | 未認証（`anonymous`）のみ表示。事前認証は `/login/2fa`、認証済みは `postLoginLocation` へ自動リダイレクト |
| 必要権限 | なし |
| 遷移元 | 初回アクセス、保護ルート未認証リダイレクト（`?redirect=...` 付与）、サインアウト、`AUTH-02` からの「ログインに戻る」、セッション失効（`401`） |
| 遷移先 | 成功時: `AUTH-02`（`/login/2fa`、`redirect` クエリを検証・引き継ぎ） |

## 3. 画面レイアウト

`CenteredAuthShell`（`SYS-02`）の中央カード内に見出し・説明・エラー領域（`role="alert"`）・入力フォーム（メール、パスワード、送信ボタン）を縦一列で配置します。

- デフォルト状態: `docs/jp/screens/user/images/login.png`

![AUTH-01 サインイン（デフォルト状態）](../user/images/login.png)

- バリデーションエラー状態: `docs/jp/screens/user/images/login-error.png`

![AUTH-01 サインイン（バリデーションエラー状態）](../user/images/login-error.png)

## 4. 項目定義

| 項目名 | 種別 | `mode` | 必須 | 初期値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| メールアドレス | `input[type=email]` | both | ○ | 空 | `#login-email`、`autocomplete="username"`、前後空白トリム、空送信時は `login.validationRequired` | （`#login-email`） | `login.emailLabel` / `login.emailPlaceholder` |
| パスワード | `input[type=password]` | both | ○ | 空 | `#login-password`、`autocomplete="current-password"`、`maxlength="256"`、送信成功後にメモリから消去 | （`#login-password`） | `login.passwordLabel` |
| サインインボタン | `button[type=submit]` | both | — | 有効 | `submitting` / `rateLimited` / クールダウン中は `disabled` | `login-submit` | `login.submitButton` / `login.submittingButton` |
| エラー領域 | `div[role=alert]` | both | — | 非表示 | `aria-live="assertive"`、`tabindex="-1"`、エラー発生時にフォーカス移動 | `login-error` | `login.validationRequired` 等 |

## 5. アクション定義

| 操作 | トリガー | `mode` | 事前条件 | 実行内容 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| 一次認証送信 | フォーム送信 / `login-submit` 押下 | both | メール・パスワード入力あり | `auth.startLogin(trimmedEmail, password)`（`POST /api/v1/auth/login`） | パスワード消去後、安全な `redirect` を引き継いで `/login/2fa` へ遷移 | `429` は秒数付きクールダウン表示、`401`/`422` は汎用認証エラー、その他は汎用エラーを `login-error` に表示しフォーカス移動 |

## 6. API マッピング

| `operationId` | メソッド / パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `login` | `POST /api/v1/auth/login` | `LoginRequest`（`email`, `password`） | `200 OK` `LoginChallengeResponse`（`pre_auth` Cookie 発行） | `401`（認証失敗）、`422`（形式不正）、`429`（`Retry-After` 付きレート制限 / スロットル） |

## 7. 画面状態

| 状態 | 表示内容 | 操作可否 |
| --- | --- | --- |
| 通常表示 | 空フォーム（メール入力に初期フォーカス） | 入力・送信可 |
| 送信中 | ボタン文言を `login.submittingButton` へ切替 | 入力・送信無効 |
| バリデーションエラー | `login.validationRequired` を表示しフォーカス移動 | 再入力・再送信可 |
| 認証失敗（`401` / `422`） | `login.invalidCredentials`（汎用文言） | 再入力・再送信可 |
| レート制限（`429`） | `Retry-After` 秒数ありはカウントダウン表示、なしは `login.rateLimited` | クールダウン中無効 |

## 8. メッセージ一覧

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| 見出し | `login.heading` | 常時 |
| 説明 | `login.description` | 常時 |
| エラー | `login.validationRequired` | メールまたはパスワードが空 |
| エラー | `login.invalidCredentials` | API `401` または `422` |
| エラー | `login.rateLimitedSeconds` | API `429`（`Retry-After` ヘッダあり） |
| エラー | `login.rateLimited` | API `429`（`Retry-After` なし／満了後フォールバック） |
| エラー | `login.genericError` | その他のエラー（通信・タイムアウト等） |

## 9. 権限・セキュリティ

- **RBAC**: 公開画面のため権限不要。認証済みユーザーの再アクセスはルーターガードが阻止。
- **CSRF**: ログイン前エンドポイントのため CSRF ヘッダ不要（中央 `401` フックからもオプトアウト）。
- **アカウント列挙防止**: メール未存在・パスワード不一致・非アクティブユーザーをすべて同一の汎用メッセージ（`login.invalidCredentials`）で表示。
- **オープンリダイレクト防止**: `sanitizeRedirect(route.query.redirect)` で外部URL・`//`・`\`・制御文字・`/login`・`/login/2fa` を拒否。
- **メモリ衛生**: 一次認証成功直後に `password.value = ''` でクリア。`localStorage`/`sessionStorage` に認証情報を保存しない。
- **関連監査イベント**: `auth.challenge_issued`、`auth.login_failed`、`auth.login_throttled`（ロック開始時に1回のみ）。

## 10. i18n・アクセシビリティ

- 全文言を `web/src/i18n/{ja,en}.json` の `login.*` で対称管理。
- 初期フォーカスを `#login-email` へ設定（`useInitialFocus`）。
- エラー領域は `role="alert"` / `aria-live="assertive"` / `tabindex="-1"` とし、エラー表示時にスクリーンリーダーへ即座に通知・フォーカス移動。
- `autocomplete="username"` / `autocomplete="current-password"` を設定。

## 11. テストトレーサビリティ

| テスト種別 | ファイル | 検証内容 |
| --- | --- | --- |
| Go 単体 | `internal/httpapi/auth_login_test.go` | Cookie 属性、エラー形式、入力検証 |
| Go エンドポイント | `internal/endpoint/auth_throttle_postgres_test.go` | アカウントロック・`auth.login_throttled` 監査1回発火 |
| Vitest | `web/src/__tests__/auth-flow.spec.ts` | バリデーション、認証成功／失敗遷移 |
| Vitest | `web/src/__tests__/retry-after.spec.ts` | `429 Retry-After` カウントダウンと送信無効化 |
| Vitest | `web/src/__tests__/navigation-flow.spec.ts` | ディープリンク引き継ぎ・オープンリダイレクト拒否 |
| Playwright E2E | `web/e2e/auth.spec.ts` | 実ブラウザでの一次認証→2FA遷移 |

## 12. 制約・改訂履歴

### 制約事項

- パスワード表示切替トグルは未実装（将来の UX 改善候補）。
- `#login-email` / `#login-password` は `data-testid` ではなく要素 ID で E2E 参照。

### 改訂履歴

| 日付 | コミット | 内容 |
| --- | --- | --- |
| 2026-12-27 | `D1` | 初版作成（例示ドキュメント・チェッカー導入） |

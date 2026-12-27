---
screen_id: ADM-USR-01
routes:
  - /admin/users
components:
  - web/src/views/admin/UsersView.vue
  - web/src/components/admin/users/UserTable.vue
  - web/src/components/admin/users/UserFilterBar.vue
  - web/src/composables/useAdminUsers.ts
  - web/src/composables/useAdminList.ts
permissions:
  - users:manage
  - rbac:manage
  - users:manage_2fa
operations:
  - listAdminUsers
  - deactivateAdminUser
  - revokeUserSessions
  - resetUserPasskeys
testids:
  - admin-users-view
  - user-new-button
  - users-filter-form
  - users-filter-search
  - users-filter-department
  - users-filter-tier
  - users-filter-status
  - users-filter-clear
  - users-sort-email
  - users-sort-name
  - users-loading
  - users-error
  - users-empty
i18n_prefix: admin
audit_events:
  - admin.user_deactivated
  - security.sessions_revoked
  - security.passkeys_reset
  - admin.action_denied
---

# `ADM-USR-01` ユーザー一覧

## 1. 概要

全ユーザーの検索・絞り込み（部署・階層・状態）・ソート・ページネーション表示、およびオーバーフローメニュー（`manageable` 時のみ表示）経由でのセッション失効・パスキーリセット・無効化を提供する管理画面です。

## 2. アクセス条件・遷移

| 項目 | 内容 |
| --- | --- |
| ルート | `/admin/users` |
| 認証要件 | 認証済み |
| 必要権限 | `users:manage` / `rbac:manage` / `users:manage_2fa`（いずれか） |
| 遷移元 | サイドバー `nav-admin-users` |
| 遷移先 | `ADM-USR-02`（新規／編集） |

## 3. 画面レイアウト

ヘッダー行、フィルターバー、テーブル（編集ボタン＋オーバーフローメニュー `⋯`）、ページネーションバーで構成されます。

![ADM-USR-01 ユーザー一覧](./images/users.png)

## 4. 項目定義

| 項目名 | 種別 | `mode` | 必須 | 初期値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 検索入力 | `input` | both | — | 空 | 最大100文字 | `users-filter-search` | `admin.users.heading` |
| 新規ユーザー | `button` | both | — | 有効 | `users:manage` 時表示 | `user-new-button` | `admin.users.newButton` |

## 5. アクション定義

| 操作 | トリガー | `mode` | 事前条件 | 実行内容 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| セッション失効 | オーバーフローメニュー→確認 | both | `manageable` | `revokeUserSessions` | トースト表示 | エラートースト |
| パスキーリセット | オーバーフローメニュー→確認 | both | `manageable` | `resetUserPasskeys` | トースト表示 | エラートースト |
| 無効化 | オーバーフローメニュー→確認 | both | `manageable` & 有効 | `deactivateAdminUser` | トースト＋再取得 | `403`/`409` トースト |

## 6. API マッピング

| `operationId` | メソッド / パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `listAdminUsers` | `GET /api/v1/admin/users` | query | `200 OK` | `401`, `403`, `422`, `429` |
| `deactivateAdminUser` | `DELETE /api/v1/admin/users/{userId}` | なし | `204 No Content` | `401`, `403`, `404`, `409`, `429` |
| `revokeUserSessions` | `DELETE /api/v1/admin/users/{userId}/sessions` | なし | `200 OK` | `401`, `403`, `404`, `429` |
| `resetUserPasskeys` | `DELETE /api/v1/admin/users/{userId}/passkeys` | なし | `200 OK` | `401`, `403`, `404`, `429` |

## 7. 画面状態

| 状態 | 表示内容 | 操作可否 |
| --- | --- | --- |
| 読込中 | `users-loading` | 無効 |
| 空状態 | `users-empty` | 条件クリア／新規可 |
| エラー | `users-error` | 再試行可 |

## 8. メッセージ一覧

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| トースト | `admin.users.deactivatedToast` | 無効化完了 |

## 9. 権限・セキュリティ

- `B1` の特権権限サブセット規則により、操作者が上位権限を持つ対象を操作不可（`manageable: false` で破壊的操作を非表示、API は `403`＋`admin.action_denied` 監査）。
- 関連監査イベント: `admin.user_deactivated`, `security.sessions_revoked`, `security.passkeys_reset`, `admin.action_denied`。

## 10. i18n・アクセシビリティ

- オーバーフローメニューは `ArrowUp`/`ArrowDown`/`Home`/`End`/`Esc` キー操作とフォーカス復帰に対応。

## 11. テストトレーサビリティ

| テスト種別 | ファイル | 検証内容 |
| --- | --- | --- |
| Go エンドポイント | `internal/endpoint/admin_authz_postgres_test.go` | `manageable`・`403`・`admin.action_denied` |
| Vitest | `web/src/__tests__/tier-labels-and-confirms.spec.ts` | 確認モーダル・フォーカス・`manageable: false` 非表示 |
| Playwright E2E | `web/e2e/admin-users.spec.ts` | 作成・検索・編集・失効・リセット・無効化 |

## 12. 制約・改訂履歴

### 制約事項

- なし。

### 改訂履歴

| 日付 | コミット | 内容 |
| --- | --- | --- |
| 2026-12-27 | `D4` | 初版作成 |

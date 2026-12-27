---
screen_id: ADM-USR-02
routes:
  - /admin/users/new
  - /admin/users/:id/edit
components:
  - web/src/views/admin/UserEditView.vue
  - web/src/components/admin/users/UserForm.vue
  - web/src/components/admin/users/UserCredentialsSection.vue
  - web/src/components/admin/users/UserOrgRolesSection.vue
  - web/src/composables/useAdminUsers.ts
permissions:
  - users:manage
  - rbac:manage
  - users:manage_2fa
operations:
  - createAdminUser
  - updateAdminUser
  - getAdminUser
  - replaceUserRoles
testids:
  - admin-user-edit-view
  - user-form
  - user-form-error
  - user-not-found
  - user-input-email
  - user-input-password
  - user-toggle-password
  - user-input-name-ja
  - user-input-name-en
  - user-select-department
  - user-select-tier
  - user-submit
  - user-cancel
i18n_prefix: admin
audit_events:
  - admin.user_created
  - admin.user_updated
  - admin.user_roles_updated
---

# `ADM-USR-02` ユーザー作成・編集

## 1. 概要

ユーザーの新規プロビジョニング（`create`）と既存ユーザーの属性・ロール更新（`edit`）を共用フォームで扱う画面です。

## 2. アクセス条件・遷移

| 項目 | 内容 |
| --- | --- |
| ルート | `/admin/users/new`（`create`, `users:manage`）, `/admin/users/:id/edit`（`edit`） |
| 認証要件 | 認証済み |
| 必要権限 | `users:manage` / `rbac:manage` / `users:manage_2fa` |
| 遷移元 | `ADM-USR-01` |
| 遷移先 | 保存／キャンセル時: `ADM-USR-01` |

## 3. 画面レイアウト

パンくず、認証情報セクション（作成時）、表示名・部署・階層・ロールセクション、保存・キャンセルボタン。

![ADM-USR-02 ユーザー作成](./images/user-new.png)

## 4. 項目定義

| 項目名 | 種別 | `mode` | 必須 | 初期値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| メール | `input[type=email]` | create | ○ | 空 | RFC形式 | `user-input-email` | `admin.users.emailLabel` |
| 初期パスワード | `input[type=password]` | create | ○ | 空 | `autocomplete="new-password"`、12文字以上 | `user-input-password` | `admin.users.passwordLabel` |
| 表示名（JA） | `input` | both | ○ | 空 / 既存値 | 必須 | `user-input-name-ja` | `admin.users.nameJaLabel` |
| 表示名（EN） | `input` | both | ○ | 空 / 既存値 | 必須 | `user-input-name-en` | `admin.users.nameEnLabel` |
| 部署 | `select` | both | ○ | 選択値 | 有効部署 | `user-select-department` | `admin.users.departmentLabel` |
| 階層 | `select` | both | ○ | 選択値 | `employee`/`manager`/`department_head` | `user-select-tier` | `admin.users.tierLabel` |

## 5. アクション定義

| 操作 | トリガー | `mode` | 事前条件 | 実行内容 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| 保存 | `user-submit` | create / edit | 入力妥当 | `createAdminUser` / `updateAdminUser` (+ `replaceUserRoles`) | トースト＋一覧 | `user-form-error` 表示 |

## 6. API マッピング

| `operationId` | メソッド / パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `createAdminUser` | `POST /api/v1/admin/users` | `CreateUserRequest` | `201 Created` | `401`, `403`, `409`, `422`, `429` |
| `updateAdminUser` | `PUT /api/v1/admin/users/{userId}` | `UpdateUserRequest` | `200 OK` | `401`, `403`, `404`, `409`, `422`, `429` |
| `getAdminUser` | `GET /api/v1/admin/users/{userId}` | なし | `200 OK` | `401`, `403`, `404`, `429` |
| `replaceUserRoles` | `PUT /api/v1/admin/users/{userId}/roles` | `ReplaceUserRolesRequest` | `200 OK` | `401`, `403`, `404`, `409`, `422`, `429` |

## 7. 画面状態

| 状態 | 表示内容 | 操作可否 |
| --- | --- | --- |
| 通常表示 | 入力フォーム | 保存可 |
| 未検出（`edit`） | `user-not-found` | 戻るのみ |

## 8. メッセージ一覧

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| トースト | `admin.users.createdToast` | 作成完了 |
| トースト | `admin.users.updatedToast` | 更新完了 |

## 9. 権限・セキュリティ

- パスワード入力は `autocomplete="new-password"`。
- 関連監査イベント: `admin.user_created`, `admin.user_updated`, `admin.user_roles_updated`。

## 10. i18n・アクセシビリティ

- パスワード表示切替（`user-toggle-password`）、未保存離脱ガード対応。

## 11. テストトレーサビリティ

| テスト種別 | ファイル | 検証内容 |
| --- | --- | --- |
| Vitest | `web/src/__tests__/tier-labels-and-confirms.spec.ts` | `autocomplete="new-password"` |
| Playwright E2E | `web/e2e/admin-users.spec.ts` | 新規作成・編集 |

## 12. 制約・改訂履歴

### 制約事項

- なし。

### 改訂履歴

| 日付 | コミット | 内容 |
| --- | --- | --- |
| 2026-12-27 | `D4` | 初版作成 |

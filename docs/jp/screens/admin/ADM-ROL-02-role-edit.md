---
screen_id: ADM-ROL-02
routes:
  - /admin/roles/new
  - /admin/roles/:id/edit
components:
  - web/src/views/admin/RoleEditView.vue
  - web/src/components/admin/roles/RoleForm.vue
  - web/src/composables/useAdminRoles.ts
permissions:
  - rbac:manage
operations:
  - listPermissions
  - getRole
  - createRole
  - updateRole
testids:
  - admin-role-edit-view
  - role-form
  - role-form-error
  - role-not-found
  - role-input-code
  - role-input-name-ja
  - role-input-name-en
  - role-perm-search
  - role-permission-matrix
  - role-selected-count
  - role-submit
  - role-cancel
i18n_prefix: admin
audit_events:
  - admin.role_saved
  - admin.action_denied
---

# `ADM-ROL-02` ロール作成・編集

## 1. 概要

RBAC ロールの新規作成（`create`）と編集（`edit`）、およびグループ化権限マトリクスによる権限付与を行う共用画面です。

## 2. アクセス条件・遷移

| 項目 | 内容 |
| --- | --- |
| ルート | `/admin/roles/new`（`create`）, `/admin/roles/:id/edit`（`edit`） |
| 認証要件 | 認証済み |
| 必要権限 | `rbac:manage` |
| 遷移元 | `ADM-ROL-01` |
| 遷移先 | 保存／キャンセル時: `ADM-ROL-01` |

## 3. 画面レイアウト

パンくず、基本情報フォーム（コード・名称JA/EN）、検索可能な権限マトリクス（選択件数表示付き）、保存・キャンセルボタン。

![ADM-ROL-02 ロール作成](./images/role-new.png)

## 4. 項目定義

| 項目名 | 種別 | `mode` | 必須 | 初期値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| ロールコード | `input` | create（システムロールは固定） | ○ | 空 / 既存値 | 1〜64文字 | `role-input-code` | `admin.roles.codeLabel` |
| 名称（JA） | `input` | both | ○ | 空 / 既存値 | 必須 | `role-input-name-ja` | `admin.roles.nameJaLabel` |
| 名称（EN） | `input` | both | ○ | 空 / 既存値 | 必須 | `role-input-name-en` | `admin.roles.nameEnLabel` |
| 権限検索 | `input` | both | — | 空 | クライアント側フィルタ | `role-perm-search` | `admin.roles.permissionsLabel` |

## 5. アクション定義

| 操作 | トリガー | `mode` | 事前条件 | 実行内容 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| 保存 | `role-submit` | create / edit | 入力妥当 | `createRole` / `updateRole` | トースト＋一覧 | `role-form-error` 表示 |

## 6. API マッピング

| `operationId` | メソッド / パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `listPermissions` | `GET /api/v1/admin/rbac/permissions` | なし | `200 OK` | `401`, `403`, `429` |
| `getRole` | `GET /api/v1/admin/rbac/roles/{roleId}` | なし | `200 OK` | `401`, `403`, `404`, `429` |
| `createRole` | `POST /api/v1/admin/rbac/roles` | `CreateRoleRequest` | `201 Created` | `401`, `403`, `409`, `422`, `429` |
| `updateRole` | `PUT /api/v1/admin/rbac/roles/{roleId}` | `UpdateRoleRequest` | `200 OK` | `401`, `403`, `404`, `409`, `422`, `429` |

## 7. 画面状態

| 状態 | 表示内容 | 操作可否 |
| --- | --- | --- |
| 通常表示 | 入力フォーム＋権限マトリクス | 保存可 |
| 未検出（`edit`） | `role-not-found` | 戻るのみ |

## 8. メッセージ一覧

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| トースト | `admin.roles.createdToast` | 作成完了 |
| トースト | `admin.roles.updatedToast` | 更新完了 |

## 9. 権限・セキュリティ

- `rbac:manage` 必須。自身が持たない特権権限の付与は API が `403`＋`admin.action_denied` 監査で拒否。
- 関連監査イベント: `admin.role_saved`, `admin.action_denied`。

## 10. i18n・アクセシビリティ

- グループ単位一括切替・選択件数表示（`role-selected-count`）・未保存離脱ガード対応。

## 11. テストトレーサビリティ

| テスト種別 | ファイル | 検証内容 |
| --- | --- | --- |
| Vitest | `web/src/__tests__/admin-rbac.spec.ts` | カスタムロール作成・権限付与 |
| Playwright E2E | `web/e2e/admin-roles.spec.ts` | 作成・編集フロー |

## 12. 制約・改訂履歴

### 制約事項

- なし。

### 改訂履歴

| 日付 | コミット | 内容 |
| --- | --- | --- |
| 2026-12-27 | `D5` | 初版作成 |

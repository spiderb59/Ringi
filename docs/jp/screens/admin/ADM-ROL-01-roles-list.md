---
screen_id: ADM-ROL-01
routes:
  - /admin/roles
components:
  - web/src/views/admin/RolesView.vue
  - web/src/components/admin/roles/RoleTable.vue
  - web/src/composables/useAdminRoles.ts
  - web/src/composables/useAdminList.ts
permissions:
  - rbac:manage
operations:
  - listRoles
  - deleteRole
testids:
  - admin-roles-view
  - role-new-button
  - roles-search-form
  - roles-search-input
  - roles-sort-code
  - roles-sort-name
  - roles-loading
  - roles-error
  - roles-empty
i18n_prefix: admin
audit_events:
  - admin.role_deleted
  - admin.action_denied
---

# `ADM-ROL-01` ロール一覧

## 1. 概要

システムロールおよびカスタムロールを検索・ソート・ページネーション表示し、作成・編集およびカスタムロール削除（モーダル確認付き）を提供する管理画面です。

## 2. アクセス条件・遷移

| 項目 | 内容 |
| --- | --- |
| ルート | `/admin/roles` |
| 認証要件 | 認証済み |
| 必要権限 | `rbac:manage` |
| 遷移元 | サイドバー `nav-admin-roles` |
| 遷移先 | `ADM-ROL-02`（新規／編集） |

## 3. 画面レイアウト

ヘッダー行、検索バー、ロール一覧テーブル、ページネーションバーで構成されます。

![ADM-ROL-01 ロール一覧](./images/roles.png)

## 4. 項目定義

| 項目名 | 種別 | `mode` | 必須 | 初期値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 検索入力 | `input` | both | — | 空 | 最大100文字 | `roles-search-input` | `admin.roles.heading` |
| 新規ロール | `button` | both | — | 有効 | `/admin/roles/new` へ遷移 | `role-new-button` | `admin.roles.newButton` |

## 5. アクション定義

| 操作 | トリガー | `mode` | 事前条件 | 実行内容 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| 削除 | 確認モーダル確定 | both | カスタムロール・未割当 | `deleteRole` | トースト＋再取得 | `409`/`403` トースト |

## 6. API マッピング

| `operationId` | メソッド / パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `listRoles` | `GET /api/v1/admin/rbac/roles` | query | `200 OK` | `401`, `403`, `422`, `429` |
| `deleteRole` | `DELETE /api/v1/admin/rbac/roles/{roleId}` | なし | `204 No Content` | `401`, `403`, `404`, `409`, `429` |

## 7. 画面状態

| 状態 | 表示内容 | 操作可否 |
| --- | --- | --- |
| 読込中 | `roles-loading` | 無効 |
| 空状態 | `roles-empty` | 新規可 |
| エラー | `roles-error` | 再試行可 |

## 8. メッセージ一覧

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| トースト | `admin.roles.deletedToast` | 削除完了 |

## 9. 権限・セキュリティ

- `rbac:manage` 必須。システムロールは削除保護（`409 system_role_protected`）。
- 関連監査イベント: `admin.role_deleted`, `admin.action_denied`。

## 10. i18n・アクセシビリティ

- `aria-sort` および `ConfirmDialog` フォーカス復帰対応。

## 11. テストトレーサビリティ

| テスト種別 | ファイル | 検証内容 |
| --- | --- | --- |
| Vitest | `web/src/__tests__/admin-rbac.spec.ts` | システムロール保護・一覧 |
| Playwright E2E | `web/e2e/admin-roles.spec.ts` | 作成・検索・編集・削除 |

## 12. 制約・改訂履歴

### 制約事項

- なし。

### 改訂履歴

| 日付 | コミット | 内容 |
| --- | --- | --- |
| 2026-12-27 | `D5` | 初版作成 |

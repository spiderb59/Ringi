---
screen_id: ADM-DEP-01
routes:
  - /admin/departments
components:
  - web/src/views/admin/DepartmentsView.vue
  - web/src/components/admin/departments/DepartmentTable.vue
  - web/src/composables/useAdminDepartments.ts
  - web/src/composables/useAdminList.ts
permissions:
  - departments:manage
operations:
  - listAdminDepartments
  - deleteDepartment
testids:
  - admin-departments-view
  - dept-new-button
  - tier-labels-button
  - depts-search-form
  - depts-search-input
  - depts-sort-code
  - depts-sort-name
  - departments-loading
  - departments-error
  - departments-empty
i18n_prefix: admin
audit_events:
  - admin.department_deleted
---

# `ADM-DEP-01` 部署一覧

## 1. 概要

組織の部署一覧を検索・ソート・ページネーション表示し、新規作成・編集・階層ラベル設定への遷移および削除（モーダル確認付き）を提供する管理画面です。

## 2. アクセス条件・遷移

| 項目 | 内容 |
| --- | --- |
| ルート | `/admin/departments` |
| 認証要件 | 認証済み |
| 必要権限 | `departments:manage` |
| 遷移元 | サイドバー `nav-admin-departments`、管理者のログイン後既定ランディング |
| 遷移先 | `ADM-DEP-02`（新規／編集）、`ADM-DEP-03`（階層ラベル） |

## 3. 画面レイアウト

ヘッダー行（タイトル＋新規部署ボタン＋階層ラベルボタン）、検索バー、一覧テーブル、ページネーションバーで構成されます。

![ADM-DEP-01 部署一覧](./images/departments.png)

## 4. 項目定義

| 項目名 | 種別 | `mode` | 必須 | 初期値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 検索入力 | `input` | both | — | 空 | 最大100文字 | `depts-search-input` | `admin.departments.heading` |
| 新規作成ボタン | `button` | both | — | 有効 | `/admin/departments/new` へ遷移 | `dept-new-button` | `admin.departments.newButton` |
| 階層ラベルボタン | `button` | both | — | 有効 | `/admin/departments/tier-labels` へ遷移 | `tier-labels-button` | `admin.departments.tierLabelsButton` |

## 5. アクション定義

| 操作 | トリガー | `mode` | 事前条件 | 実行内容 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| 検索／ソート | `depts-search-form` / ヘッダー | both | — | `listAdminDepartments` | テーブル更新 | `departments-error` 表示 |
| 削除 | 確認モーダル確定 | both | 所属ユーザーなし | `deleteDepartment` | トースト＋再取得 | `409 department_in_use` エラートースト |

## 6. API マッピング

| `operationId` | メソッド / パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `listAdminDepartments` | `GET /api/v1/admin/departments` | query (`search`, `sort`, `limit`, `offset`) | `200 OK` | `401`, `403`, `422`, `429` |
| `deleteDepartment` | `DELETE /api/v1/admin/departments/{departmentId}` | なし | `204 No Content` | `401`, `403`, `404`, `409`, `429` |

## 7. 画面状態

| 状態 | 表示内容 | 操作可否 |
| --- | --- | --- |
| 読込中 | `departments-loading` | 無効 |
| 空状態 | `departments-empty` | 新規作成可 |
| エラー | `departments-error` | 再試行可 |

## 8. メッセージ一覧

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| 成功トースト | `admin.departments.deletedToast` | 削除完了 |

## 9. 権限・セキュリティ

- `departments:manage` をクライアント／サーバー双方で強制。
- 関連監査イベント: `admin.department_deleted`。

## 10. i18n・アクセシビリティ

- `aria-sort` 対応、`ConfirmDialog` フォーカストラップ・復帰。

## 11. テストトレーサビリティ

| テスト種別 | ファイル | 検証内容 |
| --- | --- | --- |
| Vitest | `web/src/__tests__/admin-rbac.spec.ts` | 一覧・削除競合エラー |
| Playwright E2E | `web/e2e/admin-departments.spec.ts` | 作成・検索・編集・削除 |

## 12. 制約・改訂履歴

### 制約事項

- なし。

### 改訂履歴

| 日付 | コミット | 内容 |
| --- | --- | --- |
| 2026-12-27 | `D3` | 初版作成 |

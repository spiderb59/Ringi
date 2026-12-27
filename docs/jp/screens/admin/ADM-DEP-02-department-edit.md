---
screen_id: ADM-DEP-02
routes:
  - /admin/departments/new
  - /admin/departments/:id/edit
components:
  - web/src/views/admin/DepartmentEditView.vue
  - web/src/components/admin/departments/DepartmentForm.vue
  - web/src/composables/useAdminDepartments.ts
permissions:
  - departments:manage
operations:
  - createDepartment
  - updateDepartment
  - getAdminDepartment
  - listUserDirectory
testids:
  - admin-department-edit-view
  - department-form
  - department-form-error
  - department-not-found
  - dept-input-code
  - dept-input-name-ja
  - dept-input-name-en
  - dept-select-chief
  - dept-select-head
  - dept-submit
  - dept-cancel
i18n_prefix: admin
audit_events:
  - admin.department_created
  - admin.department_updated
---

# `ADM-DEP-02` 部署作成・編集

## 1. 概要

部署の新規作成（`create`）と既存部署の更新（`edit`）を単一ドキュメント・共用フォームで扱う画面です。

## 2. アクセス条件・遷移

| 項目 | 内容 |
| --- | --- |
| ルート | `/admin/departments/new`（`create`）, `/admin/departments/:id/edit`（`edit`） |
| 認証要件 | 認証済み |
| 必要権限 | `departments:manage` |
| 遷移元 | `ADM-DEP-01` |
| 遷移先 | 保存／キャンセル時: `ADM-DEP-01` |

## 3. 画面レイアウト

パンくず、見出し、エラー領域、フォーム（コード・名称JA/EN・課長／部長選択）、保存・キャンセルボタン。

![ADM-DEP-02 部署作成](./images/department-new.png)

## 4. 項目定義

| 項目名 | 種別 | `mode` | 必須 | 初期値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 部署コード | `input` | create（edit 読取専用） | ○ | 空 / 既存値 | 1〜64文字 | `dept-input-code` | `admin.departments.codeLabel` |
| 名称（JA） | `input` | both | ○ | 空 / 既存値 | 必須 | `dept-input-name-ja` | `admin.departments.nameJaLabel` |
| 名称（EN） | `input` | both | ○ | 空 / 既存値 | 必須 | `dept-input-name-en` | `admin.departments.nameEnLabel` |
| 主担当課長 | `select` | both | — | 未選択 | 同一部署・階層一致 | `dept-select-chief` | `admin.departments.chiefLabel` |
| 主担当部長 | `select` | both | — | 未選択 | 同一部署・階層一致 | `dept-select-head` | `admin.departments.headLabel` |

## 5. アクション定義

| 操作 | トリガー | `mode` | 事前条件 | 実行内容 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| 保存 | `dept-submit` | create / edit | 入力妥当 | `createDepartment` / `updateDepartment` | トースト＋一覧へ遷移 | `department-form-error` 表示 |
| キャンセル | `dept-cancel` | both | 未保存確認 | 一覧へ遷移 | `/admin/departments` | — |

## 6. API マッピング

| `operationId` | メソッド / パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `createDepartment` | `POST /api/v1/admin/departments` | `CreateDepartmentRequest` | `201 Created` | `401`, `403`, `409`, `422`, `429` |
| `updateDepartment` | `PUT /api/v1/admin/departments/{departmentId}` | `UpdateDepartmentRequest` | `200 OK` | `401`, `403`, `404`, `422`, `429` |
| `getAdminDepartment` | `GET /api/v1/admin/departments/{departmentId}` | なし | `200 OK` | `401`, `403`, `404`, `429` |
| `listUserDirectory` | `GET /api/v1/users/directory` | query | `200 OK` | `401`, `422`, `429` |

## 7. 画面状態

| 状態 | 表示内容 | 操作可否 |
| --- | --- | --- |
| 通常表示 | 入力フォーム | 保存可 |
| 未検出（`edit`） | `department-not-found` | 一覧へ戻るのみ |

## 8. メッセージ一覧

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| 成功トースト | `admin.departments.createdToast` | 作成完了 |
| 成功トースト | `admin.departments.updatedToast` | 更新完了 |

## 9. 権限・セキュリティ

- `departments:manage` 必須、CSRF ヘッダ必須。
- 関連監査イベント: `admin.department_created`, `admin.department_updated`。

## 10. i18n・アクセシビリティ

- 未保存離脱ガード・パンくず `aria-label` 対応。

## 11. テストトレーサビリティ

| テスト種別 | ファイル | 検証内容 |
| --- | --- | --- |
| Playwright E2E | `web/e2e/admin-departments.spec.ts` | 作成・編集フロー |

## 12. 制約・改訂履歴

### 制約事項

- ドロップダウン候補は最大100件まで取得。

### 改訂履歴

| 日付 | コミット | 内容 |
| --- | --- | --- |
| 2026-12-27 | `D3` | 初版作成 |

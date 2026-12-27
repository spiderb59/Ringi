---
screen_id: ADM-CAT-02
routes:
  - /admin/request-types/new
  - /admin/request-types/:id/edit
components:
  - web/src/views/admin/RequestTypeEditView.vue
  - web/src/components/admin/request-types/RequestTypeForm.vue
  - web/src/composables/useAdminRequestTypes.ts
permissions:
  - catalog:manage
operations:
  - createRequestType
  - updateRequestType
  - getAdminRequestType
testids:
  - admin-request-type-edit-view
  - request-type-form
  - request-type-form-error
  - request-type-not-found
  - rt-input-code
  - rt-select-amount-policy
  - rt-input-name-ja
  - rt-input-name-en
  - rt-input-desc-ja
  - rt-input-desc-en
  - rt-checkbox-active
  - rt-cancel
  - rt-submit
i18n_prefix: admin
audit_events:
  - catalog.request_type_created
  - catalog.request_type_updated
---

# `ADM-CAT-02` 申請種別作成・編集

## 1. 概要

申請種別の基本情報、日英名称・説明、金額ポリシー（`required` / `optional` / `none`）、有効状態を単一画面（`create` / `edit` 共用）で設定する管理画面です。

## 2. アクセス条件・遷移

| 項目 | 内容 |
| --- | --- |
| ルート | `/admin/request-types/new`（`create`）, `/admin/request-types/:id/edit`（`edit`） |
| 認証要件 | 認証済み |
| 必要権限 | `catalog:manage` |
| 遷移元 | `ADM-CAT-01` |
| 遷移先 | 保存／キャンセル時: `ADM-CAT-01` |

## 3. 画面レイアウト

パンくず、見出し、エラー領域、2列フォーム（コード・金額ポリシー・日英名称／説明・有効チェック）、キャンセル／保存ボタンで構成されます。

![ADM-CAT-02 申請種別作成](./images/request-type-new.png)

## 4. 項目定義

| 項目名 | 種別 | `mode` | 必須 | 初期値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| コード | `input[type=text]` | create（edit 読取専用） | ○ | 空 / 既存値 | 前後空白なし・1〜64文字・一意（`409`） | `rt-input-code` | `admin.requestTypes.codeLabel` |
| 金額ポリシー | `select` | both | ○ | `required` | `required` / `optional` / `none` | `rt-select-amount-policy` | `admin.requestTypes.amountPolicyLabel` |
| 名称（日本語） | `input[type=text]` | both | ○ | 空 / 既存値 | 必須 | `rt-input-name-ja` | `admin.requestTypes.nameJaLabel` |
| 名称（英語） | `input[type=text]` | both | ○ | 空 / 既存値 | 必須 | `rt-input-name-en` | `admin.requestTypes.nameEnLabel` |
| 説明（日本語） | `textarea` | both | — | 空 / 既存値 | 任意 | `rt-input-desc-ja` | `admin.requestTypes.descJaLabel` |
| 説明（英語） | `textarea` | both | — | 空 / 既存値 | 任意 | `rt-input-desc-en` | `admin.requestTypes.descEnLabel` |
| 有効状態 | `input[type=checkbox]` | both | — | `true` | 新規申請画面での選択可否 | `rt-checkbox-active` | `admin.requestTypes.activeLabel` |

## 5. アクション定義

| 操作 | トリガー | `mode` | 事前条件 | 実行内容 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| 保存 | `rt-submit` | create / edit | 必須入力済み | `createRequestType` / `updateRequestType` | トースト＋一覧遷移 | `request-type-form-error` 表示 |
| キャンセル | `rt-cancel` | both | — | 一覧へ遷移 | `/admin/request-types` | — |

## 6. API マッピング

| `operationId` | メソッド / パス | リクエスト | レスポンス | 主なエラー |
| --- | --- | --- | --- | --- |
| `createRequestType` | `POST /api/v1/admin/request-types` | `CreateRequestTypeRequest` | `201 Created` | `401`, `403`, `409`, `422`, `429` |
| `updateRequestType` | `PUT /api/v1/admin/request-types/{typeId}` | `UpdateRequestTypeRequest` | `200 OK` | `401`, `403`, `404`, `422`, `429` |
| `getAdminRequestType` | `GET /api/v1/admin/request-types/{typeId}` | なし | `200 OK` | `401`, `403`, `404`, `429` |

## 7. 画面状態

| 状態 | 表示内容 | 操作可否 |
| --- | --- | --- |
| 初期表示 | 編集可能フォーム | 保存可能 |
| 保存中 | ボタン文言 `savingButton` | 無効 |
| 未存在（`edit`） | `request-type-not-found` | 一覧リンクのみ |

## 8. メッセージ定義

| 種別 | i18n キー | 表示条件 |
| --- | --- | --- |
| エラー | `admin.requestTypes.validationRequired` | 必須未入力 |
| 成功トースト | `admin.requestTypes.createdToast` | 作成完了時 |
| 成功トースト | `admin.requestTypes.updatedToast` | 更新完了時 |

## 9. 権限・セキュリティ

- `catalog:manage` 権限と CSRF ヘッダーが必須です。
- 関連監査イベント: `catalog.request_type_created`, `catalog.request_type_updated`。

## 10. i18n・アクセシビリティ

- 全入力に `label` を紐づけ、`role="alert"` / `aria-live="assertive"` でエラーを通知します。

## 11. テスト対応

| テスト層 | ファイル | 検証内容 |
| --- | --- | --- |
| Go エンドポイント | `internal/endpoint/catalog_postgres_test.go` | 作成、重複 `409`、取得、更新、監査ログ |

## 12. 制約・変更履歴

### 制約

- 編集時は既存の `field_defs` を保持します。項目定義の対話エディタは将来拡張です。

### 変更履歴

| 日付 | コミット | 内容 |
| --- | --- | --- |
| 2026-12-27 | `U3` | 初版作成（`ADM-CAT-02`） |

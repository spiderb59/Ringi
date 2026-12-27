---
screen_id: ADM-CAT-01
routes:
  - /admin/request-types
components:
  - web/src/views/admin/RequestTypesView.vue
  - web/src/components/admin/request-types/RequestTypeTable.vue
  - web/src/composables/useAdminRequestTypes.ts
  - web/src/composables/useAdminList.ts
permissions:
  - catalog:manage
operations:
  - listAdminRequestTypes
  - deleteRequestType
testids:
  - admin-request-types-view
  - request-type-new-button
  - request-types-search-form
  - request-types-search-input
  - request-types-sort-code
  - request-types-sort-name
  - request-types-loading
  - request-types-error
  - request-types-empty
  - request-type-confirm-delete
i18n_prefix: admin
audit_events:
  - catalog.request_type_deleted
---

# `ADM-CAT-01` 申請種別一覧

## 1. 概要

申請種別の一覧を検索・ソート・ページネーション表示し、新規作成・編集・承認経路ビルダーへの遷移および削除（モーダル確認付き）を提供する管理画面です。

## 2. アクセス条件・遷移

| 項目 | 内容 |
| --- | --- |
| ルート | `/admin/request-types` |
| 認証要件 | 認証済み |
| 必要権限 | `catalog:manage` |
| 遷移元 | サイドバー `nav-admin-request-types` |
| 遷移先 | `ADM-CAT-02`（新規／編集）、`ADM-CAT-03`（承認経路ビルダー） |

## 3. 画面レイアウト

ヘッダー行（タイトル＋新規申請種別ボタン）、検索バー、一覧テーブル（編集・承認経路・削除ボタン）、ページネーションバーで構成されます。

![ADM-CAT-01 申請種別一覧](./images/request-types.png)

## 4. 項目定義

| 項目名 | 種別 | `mode` | 必須 | 初期値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 検索入力 | `input[type=search]` | both | — | 空 | 最大100文字 | `request-types-search-input` | `admin.requestTypes.searchPlaceholder` |
| 新規ボタン | `button` | both | — | 有効 | `/admin/request-types/new` へ遷移 | `request-type-new-button` | `admin.requestTypes.newButton` |

## 5. アクション定義

| 操作 | トリガー | `mode` | 事前条件 | 実行内容 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| 検索・ソート | `request-types-search-form` / ヘッダー | both | — | `listAdminRequestTypes` | 一覧・URLクエリ更新 | `request-types-error` 表示 |
| 削除 | モーダル確認（`request-type-confirm-delete`） | both | 未使用 | `deleteRequestType` | トースト＋再読込 | `409` / エラートースト |

## 6. API マッピング

| `operationId` | メソッド / パス | リクエスト | レスポンス | 主なエラー |
| --- | --- | --- | --- | --- |
| `listAdminRequestTypes` | `GET /api/v1/admin/request-types` | query（`search`, `sort`, `limit`, `offset`） | `200 OK` | `401`, `403`, `422`, `429` |
| `deleteRequestType` | `DELETE /api/v1/admin/request-types/{typeId}` | なし | `204 No Content` | `401`, `403`, `404`, `409`, `429` |

## 7. 画面状態

| 状態 | 表示内容 | 操作可否 |
| --- | --- | --- |
| 読込中 | `request-types-loading` | 無効 |
| 空状態 | `request-types-empty` | 新規可能 |
| エラー | `request-types-error` | 再試行可能 |

## 8. メッセージ定義

| 種別 | i18n キー | 表示条件 |
| --- | --- | --- |
| 成功トースト | `admin.requestTypes.deletedToast` | 削除完了時 |
| エラートースト | `admin.requestTypes.deleteError` | 削除失敗時 |

## 9. 権限・セキュリティ

- クライアント・サーバー双方で `catalog:manage` を強制し、変更系リクエストには CSRF ヘッダーが必須です。
- 関連監査イベント: `catalog.request_type_deleted`。

## 10. i18n・アクセシビリティ

- コード・名称列に `aria-sort` を付与し、`ConfirmDialog` でフォーカストラップ・復帰を行います。

## 11. テスト対応

| テスト層 | ファイル | 検証内容 |
| --- | --- | --- |
| Go エンドポイント | `internal/endpoint/catalog_postgres_test.go` | ページネーション、不正ソート `422`、RBAC `403`、CSRF `403`、削除 |
| Vitest | `web/src/__tests__/chain-builder.spec.ts` | 一覧表示とモーダル確認付き削除 |

## 12. 制約・変更履歴

### 制約

- なし。

### 変更履歴

| 日付 | コミット | 内容 |
| --- | --- | --- |
| 2026-12-27 | `U3` | 初版作成（`ADM-CAT-01`） |

---
screen_id: USR-WF-03
routes:
  - /requests/new
  - /requests/:id/edit
components:
  - web/src/views/RequestComposeView.vue
  - web/src/composables/useWorkflow.ts
permissions:
  - requests:create
operations:
  - listRequestTypes
  - previewRequestTypeChain
  - createRequestDraft
  - updateRequestDraft
  - submitRequest
  - resubmitRequest
testids:
  - request-compose-view
  - compose-type-select
  - compose-title-input
  - compose-amount-input
  - compose-details-input
  - compose-save-draft-btn
  - compose-submit-btn
  - chain-preview-panel
i18n_prefix: workflow
audit_events:
  - request.draft_created
  - request.draft_updated
  - request.submitted
  - request.resubmitted
---

# `USR-WF-03` 申請作成・編集・再提出

## 1. 概要

下書き作成・編集および差し戻し案件の再提出を行うフォーム画面。金額しきい値に応じたリアルタイム承認経路プレビューパネルを備えます。

## 2. アクセス・遷移

| 項目 | 値 |
| --- | --- |
| ルート | `/requests/new`, `/requests/:id/edit` |
| 認証要件 | 認証済み |
| 必要権限 | `requests:create` |
| 遷移元 | サイドバー `nav-requests-new`、`USR-WF-04` 編集／再申請ボタン |
| 遷移先 | `USR-WF-04`（`/requests/:id`） |

## 3. レイアウト

デスクトップは 2 カラム（左：申請フォーム、右：`chain-preview-panel`）。

![USR-WF-03 申請作成・編集・再提出](./images/request-compose.png)

## 4. 項目定義

| 項目 | 種別 | `mode` | 必須 | 既定値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 申請種別 | `select` | new | 必須 | 先頭の有効種別 | 編集時は固定 | `compose-type-select` | `workflow.fieldType` |
| 件名 | `text` | both | 必須 | 空 | トリム処理 | `compose-title-input` | `workflow.colTitle` |
| 金額（円） | `number` | both | 種別依存 | 空 | 0 以上の整数 | `compose-amount-input` | `workflow.colAmount` |

## 5. 操作

| 操作 | トリガー | `mode` | 前提条件 | 挙動 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| 下書き保存 | `compose-save-draft-btn` | new/edit | 入力妥当 | `createRequestDraft`/`updateRequestDraft` | 詳細へ遷移 | エラートースト |
| 提出／再提出 | `compose-submit-btn` | both | 入力妥当 | `submitRequest`/`resubmitRequest` | トースト＋詳細へ遷移 | エラートースト |

## 6. API 対応

| `operationId` | メソッド／パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `previewRequestTypeChain` | `POST /api/v1/request-types/{typeId}/preview-chain` | `{ amount_yen }` | `200 OK` | `401`, `422`, `429` |
| `createRequestDraft` | `POST /api/v1/requests` | 下書き | `201 Created` | `401`, `422`, `429` |
| `updateRequestDraft` | `PUT /api/v1/requests/{requestId}` | 下書き | `200 OK` | `401`, `404`, `409`, `422`, `429` |
| `submitRequest` | `POST /api/v1/requests/{requestId}/submit` | なし | `200 OK` | `401`, `404`, `409`, `422`, `429` |
| `resubmitRequest` | `POST /api/v1/requests/{requestId}/resubmit` | 修正内容 | `200 OK` | `401`, `404`, `409`, `422`, `429` |

## 7. 状態

| 状態 | 表示 | 操作可否 |
| --- | --- | --- |
| 再提出モード | 種別固定、下書き保存非表示 | 送信で `Q1=B` 再提出 |

## 8. メッセージ

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| 成功トースト | `workflow.toastSubmitted` | 提出完了 |
| 成功トースト | `workflow.toastResubmitted` | 再提出完了 |

## 9. 権限・セキュリティ

- `requests:create` が必要。自己承認禁止（`Q2=B`）はサーバー側で強制。

## 10. i18n・アクセシビリティ

- 動的項目ラベルは現在の表示言語（`ja`/`en`）で描画。

## 11. テストトレーサビリティ

| テスト層 | ファイル | 対象 |
| --- | --- | --- |
| Playwright E2E | `web/e2e/lifecycle-decisions.spec.ts` | 作成画面と経路プレビュー |

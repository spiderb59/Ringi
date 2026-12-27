---
screen_id: USR-WF-05
routes:
  - /requests/:id/print
components:
  - web/src/views/RequestPrintView.vue
  - web/src/components/ui/StatusBadge.vue
  - web/src/composables/useWorkflow.ts
permissions: []
operations:
  - getRequestPrint
testids:
  - request-print-view
  - print-undecided-guard
  - print-sheet
  - print-trigger-btn
i18n_prefix: workflow
audit_events: []
---

# `USR-WF-05` 稟議書印刷ビュー（決裁済み専用）

## 1. 概要

`@media print` 対応の A4 稟議書印刷画面。最終サイクルの決裁欄スタンプグリッドを表示し、未決裁・アクセス不可の申請はガード表示（`409` / `404`）します。

## 2. アクセス・遷移

| 項目 | 値 |
| --- | --- |
| ルート | `/requests/:id/print` |
| 認証要件 | 認証済み |
| 必要権限 | `USR-WF-04` と同じ可視性＋決裁済み（`approved`/`rejected`） |
| 遷移元 | `USR-WF-04` 印刷用表示ボタン |
| 遷移先 | `USR-WF-04` 戻るボタン |

## 3. レイアウト

ツールバー（`no-print`）、A4 稟議書シート（ヘッダー、メタ情報、内容、決裁欄）。

## 4. 項目定義

| 項目 | 種別 | `mode` | 必須 | 既定値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 印刷ボタン | `button` | both | — | 決裁済みで有効 | `window.print()` 実行 | `print-trigger-btn` | `workflow.printNow` |

## 5. 操作

| 操作 | トリガー | `mode` | 前提条件 | 挙動 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| 印刷 | `print-trigger-btn` | both | 決裁済み | ブラウザ印刷ダイアログ | A4 印刷出力 | — |

## 6. API 対応

| `operationId` | メソッド／パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `getRequestPrint` | `GET /api/v1/requests/{requestId}/print` | なし | `200 OK` | `401`, `404`, `409`, `429` |

## 7. 状態

| 状態 | 表示 | 操作可否 |
| --- | --- | --- |
| 未決裁（`409`） | `print-undecided-guard` | 戻るのみ |
| 決裁済み（`200`） | `print-sheet` | 印刷可 |

## 8. メッセージ

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| ガード見出し | `workflow.printUnavailableTitle` | 未決裁・未検出 |

## 9. 権限・セキュリティ

- バックエンドが決裁済み（`approved`/`rejected`）のみ許可し、それ以外は `409 Conflict`。

## 10. i18n・アクセシビリティ

- `@media print` 時はツールバーを非表示。

## 11. テストトレーサビリティ

| テスト層 | ファイル | 対象 |
| --- | --- | --- |
| Vitest | `web/src/__tests__/print-guard.spec.ts` | 未決裁 `409` と決裁済み `200` |
| Playwright E2E | `web/e2e/print-view.spec.ts` | 未決裁ガード |

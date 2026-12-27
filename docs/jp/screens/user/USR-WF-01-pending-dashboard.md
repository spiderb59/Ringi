---
screen_id: USR-WF-01
routes:
  - /pending
components:
  - web/src/views/PendingDashboardView.vue
  - web/src/components/ui/DecisionModal.vue
  - web/src/components/ui/StatusBadge.vue
  - web/src/composables/useWorkflow.ts
permissions:
  - steps:act_assigned
operations:
  - listPendingDashboard
  - approveRequestStep
  - returnRequestStep
  - rejectRequestStep
testids:
  - pending-dashboard-view
  - pending-new-request-btn
  - pending-error
  - pending-empty
i18n_prefix: workflow
audit_events:
  - step.approved
  - step.returned
  - step.rejected
---

# `USR-WF-01` 承認待ちダッシュボード

## 1. 概要

サインイン中の承認者の決裁待ち申請を滞留時間の長い順（`activated_at ASC`）に表示します。72 時間以上の滞留強調および承認／差し戻し／却下モーダルを備えます。

## 2. アクセス・遷移

| 項目 | 値 |
| --- | --- |
| ルート | `/pending` |
| 認証要件 | 認証済み |
| 必要権限 | `steps:act_assigned` |
| 遷移元 | サイドバー `nav-pending` |
| 遷移先 | `USR-WF-03`（`/requests/new`）、`USR-WF-04`（`/requests/:id`） |

## 3. レイアウト

ヘッダー（新規申請ボタン）、ページネーション付き承認待ち一覧テーブル、`DecisionModal`。

> スクリーンショットは QA `approver` アカウント（`steps:act_assigned`）のシード追加後に取得予定。

## 4. 項目定義

| 項目 | 種別 | `mode` | 必須 | 既定値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 新規申請ボタン | `button` | both | — | 有効 | `/requests/new` へ遷移 | `pending-new-request-btn` | `workflow.newRequest` |

## 5. 操作

| 操作 | トリガー | `mode` | 前提条件 | 挙動 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| 承認／差し戻し／却下 | 行ボタン + `DecisionModal` | both | 担当承認者 | ステップ決裁 API 呼び出し | トースト＋再読込 | エラートースト |

## 6. API 対応

| `operationId` | メソッド／パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `listPendingDashboard` | `GET /api/v1/dashboard/pending` | query（`limit`, `offset`） | `200 OK` | `401`, `403`, `429` |
| `approveRequestStep` | `POST /api/v1/requests/{requestId}/steps/{stepId}/approve` | 任意コメント | `200 OK` | `401`, `403`, `409`, `429` |
| `returnRequestStep` | `POST /api/v1/requests/{requestId}/steps/{stepId}/return` | コメント（10文字以上） | `200 OK` | `401`, `403`, `409`, `422`, `429` |
| `rejectRequestStep` | `POST /api/v1/requests/{requestId}/steps/{stepId}/reject` | コメント（10文字以上） | `200 OK` | `401`, `403`, `409`, `422`, `429` |

## 7. 状態

| 状態 | 表示 | 操作可否 |
| --- | --- | --- |
| 読込中 | `aria-busy` メッセージ | 無効 |
| 空 | `pending-empty` CTA | `/requests` へ遷移可 |
| エラー | `pending-error` パネル | 再試行可 |

## 8. メッセージ

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| 成功トースト | `workflow.toastStep_approve` | 承認完了 |
| 成功トースト | `workflow.toastStep_return` | 差し戻し完了 |
| 成功トースト | `workflow.toastStep_reject` | 却下完了 |

## 9. 権限・セキュリティ

- `steps:act_assigned` が必要。
- 差し戻し／却下はクライアント・サーバー双方でトリム後 10 文字以上を強制。

## 10. i18n・アクセシビリティ

- 色に依存しない記号付き `StatusBadge` と 72 時間超過の滞留強調表示。

## 11. テストトレーサビリティ

| テスト層 | ファイル | 対象 |
| --- | --- | --- |
| Vitest | `web/src/__tests__/wait-time.spec.ts` | 滞留時間境界と整列 |
| Vitest | `web/src/__tests__/decision-modal.spec.ts` | 10 文字コメント検証 |
| Playwright E2E | `web/e2e/pending-dashboard.spec.ts` | ナビゲーションと描画 |

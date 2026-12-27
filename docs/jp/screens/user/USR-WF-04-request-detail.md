---
screen_id: USR-WF-04
routes:
  - /requests/:id
components:
  - web/src/views/RequestDetailView.vue
  - web/src/components/ui/DecisionModal.vue
  - web/src/components/ui/StatusBadge.vue
  - web/src/composables/useWorkflow.ts
permissions: []
operations:
  - getRequestDetail
  - submitRequest
  - withdrawRequest
  - approveRequestStep
  - returnRequestStep
  - rejectRequestStep
  - listRequestWatchers
  - removeRequestWatcher
  - listRequestComments
  - createRequestComment
testids:
  - request-detail-view
  - detail-timeline
  - detail-watchers
  - detail-comments
  - comment-input
  - comment-submit-btn
i18n_prefix: workflow
audit_events:
  - request.withdrawn
  - comment.created
  - watcher.removed
---

# `USR-WF-04` 申請詳細・マルチサイクルタイムライン

## 1. 概要

申請内容、複数サイクルの承認履歴（Cycle 1 の差し戻しと Cycle 2 の直接再開履歴を保持）、取り下げ操作、参考共有（CC）一覧、コメント、決裁済み印刷画面へのリンクを表示します。

## 2. アクセス・遷移

| 項目 | 値 |
| --- | --- |
| ルート | `/requests/:id` |
| 認証要件 | 認証済み（サーバー側で IDOR 検証） |
| 必要権限 | 部門チェーン／承認ステップ／参考共有／監査役権限による可視性制御 |
| 遷移元 | `USR-WF-01`、`USR-WF-02`、`USR-WF-03` |
| 遷移先 | `USR-WF-03`（編集／再申請）、`USR-WF-05`（決裁済みの `/print`） |

## 3. レイアウト

ヘッダー（状態・操作ボタン）、承認アクションバー、詳細パネル、タイムライン、参考共有パネル、コメントパネル。

## 4. 項目定義

| 項目 | 種別 | `mode` | 必須 | 既定値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| コメント入力 | `textarea` | both | — | 空 | トリム後空不可 | `comment-input` | `workflow.commentPlaceholder` |

## 5. 操作

| 操作 | トリガー | `mode` | 前提条件 | 挙動 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| 取り下げ | `DecisionModal` | both | 申請者、`in_review`/`returned` | `withdrawRequest`（10文字以上） | トースト＋再描画 | エラートースト |
| コメント投稿 | `comment-submit-btn` | both | 提出済み・監査役以外 | `createRequestComment` | コメント追記 | 監査役は `403` |

## 6. API 対応

| `operationId` | メソッド／パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `getRequestDetail` | `GET /api/v1/requests/{requestId}` | なし | `200 OK` | `401`, `404`, `429` |
| `withdrawRequest` | `POST /api/v1/requests/{requestId}/withdraw` | `{ reason }` | `200 OK` | `401`, `403`, `409`, `422`, `429` |
| `createRequestComment` | `POST /api/v1/requests/{requestId}/comments` | `{ body }` | `201 Created` | `401`, `403`, `404`, `422`, `429` |

## 7. 状態

| 状態 | 表示 | 操作可否 |
| --- | --- | --- |
| 未検出／IDOR | エラーパネル | 一覧リンク |

## 8. メッセージ

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| 成功トースト | `workflow.toastWithdrawn` | 取り下げ完了 |
| 成功トースト | `workflow.toastCommentAdded` | コメント投稿完了 |

## 9. 権限・セキュリティ

- 無関係なユーザーには `404 Not Found` を返し存在を漏洩させない。
- 監査役は閲覧可能だがコメント投稿は `403`。

## 10. i18n・アクセシビリティ

- サイクル単位のブロック分けと記号付きステータスバッジ。

## 11. テストトレーサビリティ

| テスト層 | ファイル | 対象 |
| --- | --- | --- |
| Go Endpoint | `internal/endpoint/workflow_postgres_test.go` | ライフサイクル・競合・IDOR |
| Playwright E2E | `web/e2e/lifecycle-decisions.spec.ts` | 詳細表示 |

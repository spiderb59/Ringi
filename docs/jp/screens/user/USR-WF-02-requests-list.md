---
screen_id: USR-WF-02
routes:
  - /requests
  - /requests/watched
  - /requests/department
components:
  - web/src/views/RequestsListView.vue
  - web/src/components/ui/StatusBadge.vue
  - web/src/components/ui/PaginationBar.vue
  - web/src/composables/useWorkflow.ts
permissions:
  - requests:read_own
  - requests:read_department_subordinates
operations:
  - listMyRequests
  - listWatchedRequests
  - listDepartmentRequests
testids:
  - requests-new-btn
  - requests-search-input
  - requests-status-filter
  - requests-empty
i18n_prefix: workflow
audit_events: []
---

# `USR-WF-02` 申請一覧（自分／参考共有／部署）

## 1. 概要

**自分の申請**（`/requests`）、**参考共有（CC）**（`/requests/watched`）、**部署の申請**（`/requests/department`）を共有する一覧画面。Rule #9 サーバーサイドページネーションと検索／状態絞り込みを備えます。

## 2. アクセス・遷移

| 項目 | 値 |
| --- | --- |
| ルート | `/requests`, `/requests/watched`, `/requests/department` |
| 認証要件 | 認証済み |
| 必要権限 | `requests:read_own`（`/requests`）、認証済み（`/requests/watched`）、`requests:read_department_subordinates`（`/requests/department`） |
| 遷移元 | サイドバー `nav-requests-my`、`nav-requests-watched`、`nav-requests-department` |
| 遷移先 | `USR-WF-03`（`/requests/new`）、`USR-WF-04`（`/requests/:id`） |

## 3. レイアウト

ヘッダー、統一検索・状態バー、ページネーション付き一覧テーブル、空状態 CTA。

![USR-WF-02 申請一覧](./images/requests-list.png)

## 4. 項目定義

| 項目 | 種別 | `mode` | 必須 | 既定値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 検索入力 | `search` | both | — | 空 | クエリ `search` | `requests-search-input` | `workflow.searchLabel` |
| 状態選択 | `select` | both | — | すべて | ワークフローステータス | `requests-status-filter` | `workflow.colStatus` |

## 5. 操作

| 操作 | トリガー | `mode` | 前提条件 | 挙動 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| 絞り込み | フォーム送信 | both | — | `offset=0` で再取得 | 一覧更新 | エラートースト |

## 6. API 対応

| `operationId` | メソッド／パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `listMyRequests` | `GET /api/v1/requests` | query（`search`, `status`, `limit`, `offset`） | `200 OK` | `401`, `403`, `422`, `429` |
| `listWatchedRequests` | `GET /api/v1/requests/watched` | query（`search`, `status`, `limit`, `offset`） | `200 OK` | `401`, `422`, `429` |
| `listDepartmentRequests` | `GET /api/v1/requests/department` | query（`search`, `status`, `limit`, `offset`） | `200 OK` | `401`, `403`, `422`, `429` |

## 7. 状態

| 状態 | 表示 | 操作可否 |
| --- | --- | --- |
| 空 | `requests-empty` | 条件クリア可 |

## 8. メッセージ

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| 空表示 | `workflow.listEmpty` | 該当件数 0 |

## 9. 権限・セキュリティ

- 他部署・下書きの閲覧制限はサーバー側で `404` マスキング。

## 10. i18n・アクセシビリティ

- ラベル付き入力と記号付きステータスバッジ。

## 11. テストトレーサビリティ

| テスト層 | ファイル | 対象 |
| --- | --- | --- |
| Playwright E2E | `web/e2e/pending-dashboard.spec.ts` | 3 スコープ描画 |

---
screen_id: ADM-AUD-01
routes:
  - /admin/audit
components:
  - web/src/views/admin/AuditExplorerView.vue
  - web/src/composables/useAuditExplorer.ts
  - web/src/components/ui/PaginationBar.vue
permissions:
  - audit:read
operations:
  - listAuditEvents
  - exportAuditEventsCSV
testids:
  - audit-explorer-view
  - audit-export-btn
  - audit-event-filter
  - nav-admin-audit
  - pagination-bar
i18n_prefix: audit
audit_events:
  - audit.exported_csv
---

# `ADM-AUD-01` 監査ログエクスプローラー

## 1. 概要

追記専用（append-only トリガー保護）の `audit_events` をサーバーサイドページネーションおよびイベント種別フィルタで横断検索し、数式インジェクション対策済みの UTF-8 BOM 付き CSV としてストリーミング出力（`US-22` / `ADR-019`）する読み取り専用画面です。

## 2. アクセス条件・遷移

| 項目 | 内容 |
| --- | --- |
| ルート | `/admin/audit` |
| 認証要件 | 認証済み |
| 必要権限 | `audit:read`（内部監査人 `auditor`、運用管理者 `system_manager`、管理者 `admin`） |
| 遷移元 | サイドバー `nav-admin-audit`、運用ダッシュボード `/admin` |
| 遷移先 | 同一画面、または CSV ダウンロード（`/api/v1/admin/audit-events/export.csv`） |

## 3. 画面レイアウト

`AuthenticatedShell`（`SYS-01`）内にヘッダー（CSV エクスポートボタン `audit-export-btn`）、イベント種別フィルタバー（`audit-event-filter`）、5列の監査イベントテーブル、および共通 `PaginationBar`（`pagination-bar`）を配置します。

## 4. 項目定義

| 項目名 | 種別 | `mode` | 必須 | 初期値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| CSV エクスポート | `button` | both | — | 有効 | 現在の `event_type` フィルタを引き継ぐ | `audit-export-btn` | `audit.exportCsv` |
| イベント種別フィルタ | `input[type=search]` | both | — | 空 | トリム後に完全一致フィルタ、適用時1ページ目へ戻す | `audit-event-filter` | `audit.eventTypeLabel` |
| 監査ログ一覧テーブル | `table` | both | — | 読込結果 | 日時・イベント種別・実行主体・対象種別・申請ID | — | `audit.colTime` ほか |
| ページネーション | `PaginationBar` | both | — | `limit=20, offset=0` | `limit` 上限 `100` | `pagination-bar` | `pagination.*` |

## 5. アクション定義

| 操作 | トリガー | `mode` | 事前条件 | 実行内容 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| 一覧取得・フィルタ適用 | 初期表示 / 検索送信 / ページ変更 | both | `audit:read` 保持 | `listAuditEvents` | テーブルと総件数を更新 | エラーパネル＋エラートースト表示 |
| フィルタ解除 | クリアボタン | both | — | 入力を空にし `offset=0` で `listAuditEvents` | 全件表示へ復帰 | エラーパネル表示 |
| CSV エクスポート | `audit-export-btn` | both | `audit:read` 保持 | `exportAuditEventsCSV` | UTF-8 BOM CSV をダウンロードし `audit.exported_csv` を記録 | `401` / `403` / `429` エラー応答 |

## 6. API マッピング

| `operationId` | メソッド / パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `listAuditEvents` | `GET /api/v1/admin/audit-events` | `event_type`, `limit`, `offset` ほか | `200 OK` (`AuditEventListResponse`) | `401`, `403`, `422`, `429` |
| `exportAuditEventsCSV` | `GET /api/v1/admin/audit-events/export.csv` | `event_type` ほか | `200 OK` (`text/csv` ストリーム) | `401`, `403`, `429` |

## 7. 画面状態

| 状態 | 表示内容 | 操作可否 |
| --- | --- | --- |
| 読込中 | `workflow.loading`（`aria-busy="true"`） | フィルタ操作可 |
| 空状態 | `audit.empty`（フィルタ適用中は解除ボタン表示） | 解除・再検索可 |
| 読込エラー | `role="alert"` エラーパネル＋再試行ボタン | 再試行可 |
| 通常表示 | 等幅日時・イベント名テーブル＋`PaginationBar` | ページ移動・CSV 出力可 |

## 8. メッセージ一覧

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| 空状態 | `audit.empty` | 該当する監査イベントが0件 |

## 9. 権限・セキュリティ

- `audit_events` API は **厳格に `GET` 専用** であり、PostgreSQL トリガー `trg_audit_events_immutable` により `UPDATE` / `DELETE` が拒否されます。
- CSV 出力は先頭空白を含む `=`, `+`, `-`, `@`, `\t`, `\r`, `\n` セルを `'` プレフィックスで無害化（`FuzzSanitizeCSVCell` でファジング検証済み）し、エクスポート操作自体も `audit.exported_csv` として記録します。

## 10. i18n・アクセシビリティ

- `audit.*` キーを `ja.json` / `en.json` で対称管理。
- テーブル日時・識別子は `IBM Plex Mono` 等幅表示、エラー時は `role="alert"` で通知。

## 11. テストトレーサビリティ

| テスト種別 | ファイル | 検証内容 |
| --- | --- | --- |
| Go ユニット / ファジング | `internal/audit/csv_test.go`, `internal/audit/csv_fuzz_test.go` | UTF-8 BOM・RFC 4180・数式インジェクション無害化 |
| Go エンドポイント | `internal/endpoint/ops_audit_postgres_test.go` | フィルタ・ページネーション・CSV 出力・追記専用不変性 |
| Playwright E2E | `web/e2e/admin-ops-audit.spec.ts`, `web/e2e/persona-matrix.spec.ts` | 内部監査人（`auditor`）による横断監査と CSV 出力 |

## 12. 制約・改訂履歴

### 制約事項

- 監査ログの変更・削除機能は一切提供しません（コンプライアンス要件）。

### 改訂履歴

| 日付 | コミット | 内容 |
| --- | --- | --- |
| 2026-12-29 | `U10-C1` | 初版作成（Unit 7 / Unit 9 実装との完全同期） |

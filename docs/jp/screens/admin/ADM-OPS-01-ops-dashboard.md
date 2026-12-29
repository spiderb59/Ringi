---
screen_id: ADM-OPS-01
routes:
  - /admin
components:
  - web/src/views/admin/OpsDashboardView.vue
  - web/src/composables/useAdminOps.ts
permissions:
  - admin:dashboard
operations:
  - getOpsSummary
  - triggerReminderSweep
testids:
  - ops-dashboard-view
  - ops-sweep-btn
  - ops-metrics
  - nav-admin-ops
i18n_prefix: ops
audit_events:
  - step.stale_reminded
---

# `ADM-OPS-01` 運用コマンドダッシュボード

## 1. 概要

システム運用管理者（`system_manager` / `admin`）が審査中案件数、72時間以上滞留している承認ステップ数、部門長未設定の部署数、有効ユーザー数、および監査イベント総数を一覧把握し、滞留リマインダーの手動スイープや監査ログ画面への遷移を行う画面です。

## 2. アクセス条件・遷移

| 項目 | 内容 |
| --- | --- |
| ルート | `/admin` |
| 認証要件 | 認証済み |
| 必要権限 | `admin:dashboard` |
| 遷移元 | サイドバー `nav-admin-ops` |
| 遷移先 | 監査ログ検索 `/admin/audit` |

## 3. 画面レイアウト

`AuthenticatedShell`（`SYS-01`）内にヘッダーアクション（滞留リマインダー手動スイープ `ops-sweep-btn`、監査ログを開くボタン）と、5枚のメトリクスカードグリッド（`ops-metrics`）を配置します。

## 4. 項目定義

| 項目名 | 種別 | `mode` | 必須 | 初期値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 滞留リマインダー実行 | `button` | both | — | 有効 | スイープ実行中は `disabled` | `ops-sweep-btn` | `ops.sweepReminders` |
| 審査中案件数 | `card` | both | — | 読込値 | `tabular-nums` 等幅数値 | — | `ops.inReview` |
| 滞留ステップ数（72h超） | `card` | both | — | 読込値 | `> 0` の場合は警告枠＋記号 `▲` | — | `ops.staleSteps` |
| リーダー未設定部署数 | `card` | both | — | 読込値 | `> 0` の場合は警告枠＋記号 `▲` | — | `ops.missingLeaders` |
| 有効ユーザー数 / 監査件数 | `card` | both | — | 読込値 | `tabular-nums` 等幅数値 | — | `ops.activeUsers` / `ops.auditCount` |

## 5. アクション定義

| 操作 | トリガー | `mode` | 事前条件 | 実行内容 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| サマリー取得 | 画面初期表示 / 再試行 | both | `admin:dashboard` 保持 | `getOpsSummary` | 5指標カードを更新 | エラーパネル＋エラートースト表示 |
| 滞留リマインダースイープ | `ops-sweep-btn` | both | `admin:dashboard` 保持 | `triggerReminderSweep` | 送信件数トースト表示＋サマリー再取得 | ローカライズ済みエラートースト表示 |

## 6. API マッピング

| `operationId` | メソッド / パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `getOpsSummary` | `GET /api/v1/admin/ops/summary` | なし | `200 OK` (`OpsSummaryResponse`) | `401`, `403`, `429` |
| `triggerReminderSweep` | `POST /api/v1/admin/ops/reminders/sweep` | なし（CSRF 必須） | `200 OK` (`ReminderSweepResponse`) | `401`, `403`, `429` |

## 7. 画面状態

| 状態 | 表示内容 | 操作可否 |
| --- | --- | --- |
| 初回読込中 | `workflow.loading`（`aria-busy="true"`） | ヘッダー操作可 |
| 読込エラー | `role="alert"` エラーパネル＋再試行ボタン | 再試行可 |
| 正常表示 | `ops-metrics`（異常値 `> 0` のカードは `▲`＋警告枠） | スイープ・遷移可 |

## 8. メッセージ一覧

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| トースト（成功） | `ops.sweepDone` | リマインダースイープ完了（`{count}` 件） |

## 9. 権限・セキュリティ

- `admin:dashboard` を持たないロール（一般社員・承認者・ワークフロー管理者・内部監査人）はルートガードおよび API の双方で `403 Forbidden` 拒否。
- `triggerReminderSweep` は `step_instances.reminded_at IS NULL` を条件とするべき等処理であり、二重通知を防止しつつ `step.stale_reminded` 監査イベントを記録します。

## 10. i18n・アクセシビリティ

- 異常指標（`stale_steps > 0`、`departments_missing_leaders > 0`）は色だけでなく非色記号 `▲` を併記（WCAG 1.4.1 準拠）。
- `ops.*` キーを `ja.json` / `en.json` で対称管理。

## 11. テストトレーサビリティ

| テスト種別 | ファイル | 検証内容 |
| --- | --- | --- |
| Go エンドポイント | `internal/endpoint/ops_audit_postgres_test.go` | サマリー集計・べき等スイープ・RBAC `403` |
| Vitest | `web/src/__tests__/a11y-status.spec.ts` | 警告メトリクスの非色記号 `▲` 表示 |
| Playwright E2E | `web/e2e/admin-ops-audit.spec.ts`, `web/e2e/persona-matrix.spec.ts` | 運用管理者による滞留検知とスイープ操作 |

## 12. 制約・改訂履歴

### 制約事項

- 案件本文の閲覧・承認操作は本画面からは行えず、職務分掌（SoD）を維持します。

### 改訂履歴

| 日付 | コミット | 内容 |
| --- | --- | --- |
| 2026-12-29 | `U10-C1` | 初版作成（Unit 7 / Unit 8 実装との完全同期） |

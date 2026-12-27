---
screen_id: ADM-DEP-03
routes:
  - /admin/departments/tier-labels
components:
  - web/src/views/admin/TierLabelsView.vue
  - web/src/components/admin/departments/TierLabelsForm.vue
  - web/src/composables/useAdminDepartments.ts
permissions:
  - departments:manage
operations:
  - getTierLabels
  - updateTierLabels
testids:
  - admin-tier-labels-view
  - tier-labels-form
  - tier-labels-error
  - tier-labels-notice
  - tier-labels-submit
i18n_prefix: admin
audit_events:
  - admin.tier_labels_updated
---

# `ADM-DEP-03` 階層ラベル設定

## 1. 概要

部署階層（一般社員／課長／部長）の表示ラベル（日英）を上書き・既定値復帰させる管理画面です。楽観ロック（`version`）により同時更新衝突を検知します。

## 2. アクセス条件・遷移

| 項目 | 内容 |
| --- | --- |
| ルート | `/admin/departments/tier-labels` |
| 認証要件 | 認証済み |
| 必要権限 | `departments:manage` |
| 遷移元 | サイドバー `nav-admin-tier-labels`、`ADM-DEP-01` |
| 遷移先 | 同一画面（保存・再読込） |

## 3. 画面レイアウト

パンくず、見出し、エラー／通知領域、3階層の入力行（既定値表示＋JA/EN 入力＋既定値へ戻すボタン）、保存ボタン。

![ADM-DEP-03 階層ラベル設定](./images/tier-labels.png)

## 4. 項目定義

| 項目名 | 種別 | `mode` | 必須 | 初期値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 保存ボタン | `button[type=submit]` | both | — | 無効（変更なし時） | 送信中無効 | `tier-labels-submit` | `admin.departments.saveTierLabels` |

## 5. アクション定義

| 操作 | トリガー | `mode` | 事前条件 | 実行内容 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| 保存 | `tier-labels-submit` | both | 変更あり | `updateTierLabels` | 通知＋トースト | `409` 衝突時は最新値再取得 |

## 6. API マッピング

| `operationId` | メソッド / パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `getTierLabels` | `GET /api/v1/tier-labels` | なし | `200 OK` | `401`, `429` |
| `updateTierLabels` | `PUT /api/v1/admin/tier-labels` | `UpdateTierLabelsRequest` | `200 OK` | `401`, `403`, `409`, `422`, `429` |

## 7. 画面状態

| 状態 | 表示内容 | 操作可否 |
| --- | --- | --- |
| 通常表示 | 3階層入力フォーム | 変更時のみ保存可 |
| 保存通知 | `tier-labels-notice` | 有効 |
| エラー | `tier-labels-error` | 再試行可 |

## 8. メッセージ一覧

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| 通知 | `admin.departments.tierLabelsSavedNotice` | 保存成功 |

## 9. 権限・セキュリティ

- `departments:manage` 必須、楽観ロックで上書き防止。
- 関連監査イベント: `admin.tier_labels_updated`。

## 10. i18n・アクセシビリティ

- 各「既定値に戻す」ボタンに階層名付き `aria-label` を付与。

## 11. テストトレーサビリティ

| テスト種別 | ファイル | 検証内容 |
| --- | --- | --- |
| Go エンドポイント | `internal/endpoint/tier_labels_concurrency_postgres_test.go` | 楽観ロック `409` 競合 |
| Vitest | `web/src/__tests__/tier-labels-and-confirms.spec.ts` | 既定値復帰・`aria-label` 識別 |
| Playwright E2E | `web/e2e/admin-departments.spec.ts` | 上書き保存・リロード永続化・復帰 |

## 12. 制約・改訂履歴

### 制約事項

- なし。

### 改訂履歴

| 日付 | コミット | 内容 |
| --- | --- | --- |
| 2026-12-27 | `D3` | 初版作成 |

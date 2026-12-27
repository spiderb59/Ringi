---
screen_id: ADM-CAT-03
routes:
  - /admin/request-types/:id/chain
components:
  - web/src/views/admin/ChainBuilderView.vue
  - web/src/components/admin/request-types/ChainStepList.vue
  - web/src/composables/useAdminRequestTypes.ts
permissions:
  - catalog:manage
operations:
  - getAdminRequestType
  - listUserDirectory
  - replaceRequestTypeSteps
testids:
  - admin-chain-builder-view
  - chain-builder-error
  - chain-builder-form
  - chain-steps-empty
  - chain-step-list
  - chain-add-step
  - chain-save
i18n_prefix: admin
audit_events:
  - catalog.workflow_steps_replaced
---

# `ADM-CAT-03` 承認経路ビルダー

## 1. 概要

申請種別の順序付き承認ステップ、組織ロールターゲット（`Q3=A`）、指定ユーザーターゲット、および任意の適用下限金額（`min_amount_yen` 以上条件）を設定する管理画面です。

## 2. アクセス条件・遷移

| 項目 | 内容 |
| --- | --- |
| ルート | `/admin/request-types/:id/chain` |
| 認証要件 | 認証済み |
| 必要権限 | `catalog:manage` |
| 遷移元 | `ADM-CAT-01`「承認経路」ボタン |
| 遷移先 | 保存時: `ADM-CAT-01` |

## 3. 画面レイアウト

パンくず、対象申請種別名を含む見出し、エラー領域、ステップカード一覧（↑/↓並替・削除・日英名・対象種別／ロール／ユーザー・任意の下限金額）、ステップ追加／保存ボタンで構成されます。

![ADM-CAT-03 承認経路ビルダー](./images/chain-builder.png)

## 4. 項目定義

| 項目名 | 種別 | `mode` | 必須 | 初期値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| ステップ追加 | `button` | both | — | 有効 | 末尾にロール対象ステップを追加 | `chain-add-step` | `admin.requestTypes.addStep` |
| 承認経路保存 | `button[type=submit]` | both | — | 有効 | 順序付きステップを一括置換保存 | `chain-save` | `admin.requestTypes.saveSteps` |

## 5. アクション定義

| 操作 | トリガー | `mode` | 事前条件 | 実行内容 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| 追加・並替・削除 | カード内操作 | both | — | ローカル配列更新 | `ステップ {position}` 再採番 | — |
| 保存 | `chain-save` | both | 有効なステップ定義 | `replaceRequestTypeSteps` | トースト＋一覧遷移 | `chain-builder-error` 表示 |

## 6. API マッピング

| `operationId` | メソッド / パス | リクエスト | レスポンス | 主なエラー |
| --- | --- | --- | --- | --- |
| `getAdminRequestType` | `GET /api/v1/admin/request-types/{typeId}` | なし | `200 OK` | `401`, `403`, `404`, `429` |
| `listUserDirectory` | `GET /api/v1/users/directory` | query（`limit=100`） | `200 OK` | `401`, `422`, `429` |
| `replaceRequestTypeSteps` | `PUT /api/v1/admin/request-types/{typeId}/steps` | `ReplaceWorkflowStepsRequest` | `200 OK` | `401`, `403`, `404`, `422`, `429` |

## 7. 画面状態

| 状態 | 表示内容 | 操作可否 |
| --- | --- | --- |
| 空状態 | `chain-steps-empty` | ステップ追加可能 |
| 設定済み | `chain-step-list` | 並替・編集・削除・保存可能 |
| エラー | `chain-builder-error` | 再試行可能 |

## 8. メッセージ定義

| 種別 | i18n キー | 表示条件 |
| --- | --- | --- |
| 成功トースト | `admin.requestTypes.stepsSavedToast` | 承認経路保存完了時 |

## 9. 権限・セキュリティ

- `catalog:manage` 権限と CSRF ヘッダーが必須です。サーバー側で指定ユーザーの存在・有効性を検証し、単一トランザクションで原子的に置換します。
- 関連監査イベント: `catalog.workflow_steps_replaced`。

## 10. i18n・アクセシビリティ

- 各ステップ入力に `label` を紐づけ、`aria-live="assertive"` でエラーを通知します。

## 11. テスト対応

| テスト層 | ファイル | 検証内容 |
| --- | --- | --- |
| Go 単体 | `internal/catalog/chain_test.go` | 金額境界（`99_999`/`100_000`/`100_001`）・`Q2=B` 自己承認禁止 |
| Go エンドポイント | `internal/endpoint/catalog_postgres_test.go` | 原子置換、取得、`preview-chain`、監査ログ |
| Vitest | `web/src/__tests__/chain-builder.spec.ts` | 下限金額ステップ追加と保存 |

## 12. 制約・変更履歴

### 制約

- 指定ユーザー選択肢は有効ディレクトリ先頭 100 件まで取得します。

### 変更履歴

| 日付 | コミット | 内容 |
| --- | --- | --- |
| 2026-12-27 | `U3` | 初版作成（`ADM-CAT-03`） |

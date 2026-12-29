---
screen_id: ACCT-02
routes:
  - /account/delegations
components:
  - web/src/views/DelegationSettingsView.vue
  - web/src/composables/useDelegations.ts
permissions: []
operations:
  - listDelegations
  - createDelegation
  - revokeDelegation
  - listUserDirectory
testids:
  - delegation-settings-view
  - delegation-form
  - nav-delegations
i18n_prefix: delegations
audit_events:
  - delegation.created
  - delegation.revoked
---

# `ACCT-02` 代理承認設定

## 1. 概要

認証済みユーザーが自身の不在期間（`[starts_at, ends_at)`、開始時刻を含む・終了時刻を含まない）を指定して他の有効ユーザーへ代理承認権限を委任し、既存の委任を一覧表示または即時失効（取消）する画面です。

## 2. アクセス条件・遷移

| 項目 | 内容 |
| --- | --- |
| ルート | `/account/delegations` |
| 認証要件 | 認証済み |
| 必要権限 | なし（本人の委任設定・委任先としての参照のみ） |
| 遷移元 | サイドバー `nav-delegations` |
| 遷移先 | 同一画面（一覧再読込・トースト通知） |

## 3. 画面レイアウト

`AuthenticatedShell`（`SYS-01`）内にページヘッダー、2カラム構成の新規委任作成フォーム（`delegation-form`）、および登録済み代理承認一覧パネルを縦に配置します。

## 4. 項目定義

| 項目名 | 種別 | `mode` | 必須 | 初期値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 代理人 | `select` | both | ○ | 未選択 | 有効ユーザー一覧（自己委任は `422` 拒否） | — | `delegations.delegateLabel` |
| 開始日時 | `input[type=datetime-local]` | both | ○ | 空 | ISO 8601 変換（`starts_at < ends_at`） | — | `delegations.startsAtLabel` |
| 終了日時 | `input[type=datetime-local]` | both | ○ | 空 | `ends_at <= starts_at` は `422` 拒否 | — | `delegations.endsAtLabel` |
| 理由 | `input[type=text]` | both | — | 空 | 最大500文字（前後空白トリム） | — | `delegations.reasonLabel` |

## 5. アクション定義

| 操作 | トリガー | `mode` | 事前条件 | 実行内容 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| 代理承認登録 | `delegation-form` 送信 | both | 代理人・開始・終了日時入力済み | `createDelegation` | フォーム初期化・一覧再読込・トースト表示 | ローカライズ済みエラートースト表示 |
| 代理承認取消 | 各行の取消ボタン | both | `revoked_at == null` | `revokeDelegation` | 一覧再読込・失効表示へ更新 | ローカライズ済みエラートースト表示 |

## 6. API マッピング

| `operationId` | メソッド / パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `listDelegations` | `GET /api/v1/delegations` | `limit`, `offset` | `200 OK` (`DelegationListResponse`) | `401`, `422`, `429` |
| `listUserDirectory` | `GET /api/v1/users/directory` | `limit`, `offset` | `200 OK` (`UserDirectoryListResponse`) | `401`, `422`, `429` |
| `createDelegation` | `POST /api/v1/delegations` | `CreateDelegationRequest` | `201 Created` (`DelegationItem`) | `401`, `403`, `422`, `429` |
| `revokeDelegation` | `DELETE /api/v1/delegations/{delegationId}` | なし | `204 No Content` | `401`, `403`, `404`, `429` |

## 7. 画面状態

| 状態 | 表示内容 | 操作可否 |
| --- | --- | --- |
| 読込中 | `workflow.loading`（`aria-busy="true"`） | 送信可 |
| 空状態 | `delegations.empty` | 新規作成可 |
| 読込エラー | `role="alert"` エラーパネル＋再試行ボタン | 再試行可 |
| 一覧表示 | 期間（等幅フォント）・理由・取消ボタンまたは失効ラベル | 取消可（未失効行） |

## 8. メッセージ一覧

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| トースト（成功） | `delegations.toastCreated` | 代理承認の作成成功 |
| トースト（成功） | `delegations.toastRevoked` | 代理承認の取消成功 |

## 9. 権限・セキュリティ

- 自己委任（`principal_id == delegate_id`）および `ends_at <= starts_at` はサーバー側で `422` 拒否。
- 代理人が申請者本人である案件は自己承認防止（`Q2=B`）により代理決裁不可（`403`）。期間終了または取消後は未操作案件の参照権限が即座に `404` へ戻ります。
- 関連監査イベント: `delegation.created`, `delegation.revoked`。

## 10. i18n・アクセシビリティ

- `delegations.*` キーを `ja.json` / `en.json` で対称管理し、ユーザー名は `useLocalized().pick` で現在ロケール表示。
- エラー領域は `role="alert"`、一覧パネルは `:aria-busy` を付与。

## 11. テストトレーサビリティ

| テスト種別 | ファイル | 検証内容 |
| --- | --- | --- |
| Go ドメイン / エンドポイント | `internal/notify/delegation_test.go`, `internal/endpoint/notify_postgres_test.go` | `[starts_at, ends_at)` 境界・自己承認防止・失効時 IDOR `404` |
| Playwright E2E | `web/e2e/delegation-notifications.spec.ts`, `web/e2e/persona-matrix.spec.ts` | 代理承認の作成・代理決裁・`acted_on_behalf_of` 表示 |

## 12. 制約・改訂履歴

### 制約事項

- 期間変更を行う場合は既存委任を取り消して新規作成します（API 上は `PUT /api/v1/delegations/{delegationId}` も提供）。

### 改訂履歴

| 日付 | コミット | 内容 |
| --- | --- | --- |
| 2026-12-29 | `U10-C1` | 初版作成（Unit 6 実装との完全同期） |

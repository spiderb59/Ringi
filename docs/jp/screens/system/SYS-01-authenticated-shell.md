---
screen_id: SYS-01
routes:
  - /* (authenticated-shell)
components:
  - web/src/components/layout/AuthenticatedShell.vue
  - web/src/components/layout/AppSidebar.vue
permissions: []
operations:
  - getMeta
  - updateMyPreferences
  - logout
testids:
  - authenticated-shell
  - app-sidebar
  - nav-toggle
  - nav-backdrop
  - nav-workflow-section
  - nav-pending
  - nav-requests-my
  - nav-requests-watched
  - nav-requests-department
  - nav-requests-new
  - nav-account-security
  - nav-delegations
  - nav-admin-section
  - nav-admin-departments
  - nav-admin-users
  - nav-admin-roles
  - nav-admin-tier-labels
  - nav-admin-request-types
  - nav-admin-ops
  - nav-admin-audit
  - nav-admin-docs
  - sidebar-user-email
  - locale-toggle
  - signout-button
  - sidebar-status-line
i18n_prefix: app
audit_events:
  - user.preferences_updated
  - auth.logout
---

# `SYS-01` 認証済み共通シェル

## 1. 概要

認証後の全画面を包む左サイドバー付きアプリケーションシェルです。権限連動ナビゲーション、言語切替、サインアウト、コンパクトなシステムステータス行、モバイルドロワーを提供します。

## 2. アクセス条件・遷移

| 項目 | 内容 |
| --- | --- |
| ルート | 認証済み全ルート（`meta.layout !== 'auth'`） |
| 認証要件 | 認証済み |
| 必要権限 | なし（管理項目は権限ごとに表示制御） |
| 遷移元 | `AUTH-02` 認証完了後 |
| 遷移先 | サイドバー各項目、またはサインアウトで `/login` |

## 3. 画面レイアウト

左固定サイドバー（`AppSidebar`）＋右メインコンテンツ領域（`main#main-content`）。`900px` 以下では上部バー＋開閉ドロワーへ切替。

![SYS-01 認証済み共通シェル（部署一覧表示）](../admin/images/departments.png)

## 4. 項目定義

| 項目名 | 種別 | `mode` | 必須 | 初期値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| スキップリンク | `a` | both | — | 非表示 | フォーカス時表示 | — | `app.skipToContent` |
| モバイルメニュー | `button` | both | — | 閉 | `aria-expanded`、`Esc` で閉じフォーカス復帰 | `nav-toggle` | `app.openMenu` / `app.closeMenu` |
| 言語切替 | `button` | both | — | 現在ロケール | `ja` / `en` 切替 | `locale-toggle` | `app.name` |
| サインアウト | `button` | both | — | 有効 | セッション破棄後 `/login` | `signout-button` | `app.signOut` |

## 5. アクション定義

| 操作 | トリガー | `mode` | 事前条件 | 実行内容 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| 言語切替 | `locale-toggle` | both | 認証済み | `updateMyPreferences` | UI 言語更新 | エラー無視／フォールバック |
| サインアウト | `signout-button` | both | 認証済み | `logout` | 状態クリアし `/login` | 状態クリアし `/login` |

## 6. API マッピング

| `operationId` | メソッド / パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `getMeta` | `GET /api/v1/meta` | なし | `200 OK` | `500` |
| `updateMyPreferences` | `PUT /api/v1/auth/me/preferences` | `UpdatePreferencesRequest` | `200 OK` | `401`, `422`, `429` |
| `logout` | `DELETE /api/v1/auth/session` | なし | `204 No Content` | `401`, `429` |

## 7. 画面状態

| 状態 | 表示内容 | 操作可否 |
| --- | --- | --- |
| 通常表示（デスクトップ） | 固定サイドバー＋コンテンツ | 有効 |
| モバイルドロワー開 | `nav-backdrop`＋ドロワー | `Esc`・背景クリックで閉 |

## 8. メッセージ一覧

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| ステータス | `app.skeletonReady` | API 正常 |
| ステータス | `app.skeletonOffline` | API 接続不可 |

## 9. 権限・セキュリティ

- 管理セクション（`nav-admin-section`）は権限保持時のみ表示。ルートガード側でも二重検証。
- 関連監査イベント: `user.preferences_updated`, `auth.logout`。

## 10. i18n・アクセシビリティ

- スキップリンク、`aria-current`、ルート遷移時の `h1` フォーカス移動を実装。

## 11. テストトレーサビリティ

| テスト種別 | ファイル | 検証内容 |
| --- | --- | --- |
| Vitest | `web/src/__tests__/app-shell.spec.ts` | 権限別メニュー・モバイルドロワー・フォーカス復帰 |
| Playwright E2E | `web/e2e/unauthorized.spec.ts` | 非管理者で管理メニュー非表示 |

## 12. 制約・改訂履歴

### 制約事項

- なし。

### 改訂履歴

| 日付 | コミット | 内容 |
| --- | --- | --- |
| 2026-12-27 | `D2` | 初版作成 |

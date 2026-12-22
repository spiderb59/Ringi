# 管理画面 — エンジニアリング仕様書

> **ステータス**: 実装済み（`U2` + `U2.1`） · **構成**: 左サイドバーシェル（`AuthenticatedShell.vue`）、サーバーサイドページネーション・検索・ソート（URL クエリ同期）を備えた**一覧専用ページ**、パンくず・未保存変更ガード付きの作成/編集専用ルート、キュー型トースト（`ToastRegion.vue`）、破壊的操作向けモーダル確認（`ConfirmDialog.vue`）。

## 1. ルート・RBAC 権限マトリクス

すべてのルートは `AuthenticatedShell.vue` 内で描画されます。権限不足の認証済みユーザーは `/account/security` へ、未認証ユーザーは `/login` へリダイレクトされます。

| ルート | コンポーネント | 必要権限（いずれか） | 画面種別 |
|---|---|---|---|
| `/admin/departments` | `DepartmentsView.vue` | `departments:manage` | 一覧専用（ページネーション） |
| `/admin/departments/new` | `DepartmentEditView.vue` | `departments:manage` | 作成フォーム＋パンくず |
| `/admin/departments/:id/edit` | `DepartmentEditView.vue` | `departments:manage` | 編集フォーム＋責任者選択 |
| `/admin/departments/tier-labels` | `TierLabelsView.vue` | `departments:manage` | 役職階層ラベル上書き |
| `/admin/users` | `UsersView.vue` | `users:manage`, `rbac:manage`, `users:manage_2fa` | 一覧専用（ページネーション） |
| `/admin/users/new` | `UserEditView.vue` | `users:manage` | ユーザー追加＋PW表示切替 |
| `/admin/users/:id/edit` | `UserEditView.vue` | `users:manage`, `rbac:manage`, `users:manage_2fa` | プロフィール・ロール編集 |
| `/admin/roles` | `RolesView.vue` | `rbac:manage` | 一覧専用（チップ表示） |
| `/admin/roles/new` | `RoleEditView.vue` | `rbac:manage` | 作成＋グループ化権限マトリクス |
| `/admin/roles/:id/edit` | `RoleEditView.vue` | `rbac:manage` | 編集＋組込ロール保護 |

## 2. 共通インタラクション契約

- **サーバーサイド一覧標準**: `limit`（`10`/`20`/`50`、API 上限 `100`）、`offset`、`search`（300ms デバウンス）、ホワイトリスト `sort`（`aria-sort`）。状態は URL クエリに同期し、検索・絞り込み・ソート・件数変更時は 1 ページ目に戻ります。詳細は [API アーキテクチャ](../../architecture/api.md) を参照してください。
- **フィードバック**: 更新結果は右上キュー型トースト（`toast-success` `aria-live="polite"`、`toast-error` `aria-live="assertive"`）。破壊的操作は `ConfirmDialog.vue` で確認（フォーカストラップ、Esc/背景クリックで閉じる、トリガーへフォーカス復帰）。
- **未保存変更ガード**: すべての作成/編集ページでダーティ状態を追跡し、`onBeforeRouteLeave` + `ConfirmDialog` で離脱確認します。
- **状態表示**: 読み込み中スケルトン（`aria-busy="true"`）、エラー時リトライボタン、空状態 CTA（条件クリア / 新規作成）を統一実装。

## 3. 部署管理・役職階層ラベル

### 3.1 部署一覧（`/admin/departments`）

- **API**: `GET /api/v1/admin/departments`、`DELETE /api/v1/admin/departments/{id}`。
- **ソート許可値**: `code`, `-code`, `name`, `-name`（タイブレーカー `id ASC`）。
- **削除安全策**: 所属メンバーがいる部署の `409` 競合エラーはエラートーストで通知。
- **主な `data-testid`**: `admin-departments-view`, `dept-new-button`, `tier-labels-button`, `depts-search-input`, `depts-sort-code`, `depts-sort-name`, `dept-row-<code>`, `dept-edit-<code>`, `dept-delete-<code>`, `pagination-bar`。

![部署一覧画面](images/departments.png)

### 3.2 部署作成・編集（`/admin/departments/new`, `/admin/departments/:id/edit`）

- **API**: `POST /api/v1/admin/departments`、`PUT /api/v1/admin/departments/{id}`、`GET /api/v1/users/directory`。
- **検証**: `code`, `name_ja`, `name_en` の必須マークとインラインエラー。編集画面では同一部署・該当階層の責任者候補（`primary_section_chief_id`, `primary_department_head_id`）を選択可能。
- **主な `data-testid`**: `admin-department-edit-view`, `department-form`, `dept-input-code`, `dept-input-name-ja`, `dept-input-name-en`, `dept-select-chief`, `dept-select-head`, `dept-submit`, `dept-cancel`。

![部署作成画面](images/department-new.png)

### 3.3 役職階層ラベル（`/admin/departments/tier-labels`）

- **API**: `GET /api/v1/tier-labels`（認証済み閲覧・固定カタログ例外）、`PUT /api/v1/admin/tier-labels`（`departments:manage` 必須、全体 **REPLACE** 方式）。
- **動作**: 既定値と `overridden` 状態を表示。未変更の既定値を上書き保存で固定化しない設計。リセットボタンごとに固有の `:aria-label` を付与。制御文字・行区切り文字・`40` 文字超過を拒否（`422`）。
- **主な `data-testid`**: `admin-tier-labels-view`, `tier-labels-form`, `tier-input-<tier>-{ja,en}`, `tier-reset-<tier>`, `tier-overridden-<tier>`, `tier-labels-submit`, `tier-labels-notice`。

![役職階層ラベル画面](images/tier-labels.png)

## 4. ユーザー管理

### 4.1 ユーザー一覧（`/admin/users`）

- **API**: `GET /api/v1/admin/users`、`DELETE /api/v1/admin/users/{id}/sessions`、`DELETE /api/v1/admin/users/{id}/passkeys`、`DELETE /api/v1/admin/users/{id}`。
- **絞り込み**: デバウンス `search`、部署、役職階層、状態（有効/無効）、条件クリアボタン。
- **ソート許可値**: `email`, `-email`, `name`, `-name`（タイブレーカー `id ASC`）。
- **モーダル確認**: セッション失効、パスキー初期化、アカウント無効化はすべて対象メールと影響範囲を明示した `ConfirmDialog` で確認。
- **補足**: 部署・ロール選択肢の取得は `limit: 100`（`MaxListLimit` と一致）でリクエストします。
- **主な `data-testid`**: `admin-users-view`, `user-new-button`, `users-filter-search`, `users-filter-department`, `users-filter-tier`, `users-filter-status`, `users-filter-clear`, `users-sort-email`, `users-sort-name`, `user-row-<email>`, `user-edit-<email>`, `user-revoke-sessions-<email>`, `user-reset-passkeys-<email>`, `user-deactivate-<email>`, `pagination-bar`。

![ユーザー一覧画面](images/users.png)

### 4.2 ユーザー追加・編集（`/admin/users/new`, `/admin/users/:id/edit`）

- **API**: `POST /api/v1/admin/users`、`PUT /api/v1/admin/users/{id}`、`PUT /api/v1/admin/users/{id}/roles`。
- **UX**: 作成時の `autocomplete="new-password"` とパスワード表示切替（`aria-pressed`）。ロール割当は `rbac:manage` でゲート。`loadFormContext` は `total > 100` の場合もページ送りしてディープリンク編集を解決。
- **主な `data-testid`**: `admin-user-edit-view`, `user-form`, `user-input-email`, `user-input-password`, `user-toggle-password`, `user-input-name-ja`, `user-input-name-en`, `user-select-department`, `user-select-tier`, `user-role-checkbox-<code>`, `user-submit`, `user-cancel`。

![ユーザー追加画面](images/user-new.png)

## 5. ロール・権限管理（RBAC）

### 5.1 ロール一覧（`/admin/roles`）

- **API**: `GET /api/v1/admin/rbac/roles`、`DELETE /api/v1/admin/rbac/roles/{id}`。
- **表示**: 権限コードは**チップ（ピル）**形式で表示。組込ロールは `システム` バッジを表示し削除ボタンを非表示化。割当ユーザーがいるカスタムロール（`user_count > 0`）は削除ボタンを無効化し理由ツールチップを表示。
- **ソート許可値**: `code`, `-code`, `name`, `-name`（既定 `is_system DESC, code ASC, id ASC`）。
- **主な `data-testid`**: `admin-roles-view`, `role-new-button`, `roles-search-input`, `roles-sort-code`, `roles-sort-name`, `role-row-<code>`, `role-edit-<code>`, `role-delete-<code>`, `pagination-bar`。

![ロール一覧画面](images/roles.png)

### 5.2 ロール作成・編集とグループ化権限マトリクス（`/admin/roles/new`, `/admin/roles/:id/edit`）

- **API**: `POST /api/v1/admin/rbac/roles`、`PUT /api/v1/admin/rbac/roles/{id}`、`GET /api/v1/admin/rbac/permissions`（固定カタログ例外・16権限）。
- **グループ化権限マトリクス**: 権限コードのプレフィックス（`admin`, `audit`, `catalog`, `delegations`, `departments`, `jobs`, `rbac`, `requests`, `steps`, `users`）で自動グルーピング。各グループに `indeterminate` 対応の全選択チェックボックスと選択件数（`X/Y`）を備え、上部ヘッダーに合計選択数と権限検索ボックスを配置。組込ロールは編集時にコード入力をロック。
- **主な `data-testid`**: `admin-role-edit-view`, `role-form`, `role-input-code`, `role-input-name-ja`, `role-input-name-en`, `role-permission-matrix`, `role-perm-search`, `role-selected-count`, `role-perm-group-<prefix>`, `role-perm-group-toggle-<prefix>`, `role-perm-<code>`, `role-submit`, `role-cancel`。

![ロール作成・権限マトリクス画面](images/role-new.png)

## 6. 既知の課題・運用メモ

- `PUT /api/v1/admin/tier-labels` は楽観ロック用のバージョンを持たない全体 REPLACE 方式（同時更新時は後勝ち）。
- Dev-Tools エンドポイント（`/api/v1/admin/dev-tools/testdata/*`）は `TESTDATA_ENABLED=on`（QA 環境）のみ登録され、Dev・本番では `404`。
- 一部の非クリティカルな監査ログ記録はベストエフォートであり、`internal/store/testdata_store.go` は `insertAuditEntry` とは別の `insertAudit` を使用。
- 本ドキュメントのスクリーンショットは `make qa-reset` 直後のクリーンシード（`QA` 部署、`admin@qa.local`、`applicant@qa.local`）で撮影し、E2E の残骸を含みません。

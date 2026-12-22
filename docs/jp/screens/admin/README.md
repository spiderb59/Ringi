# 管理画面設計 — Ringi

## 1. 実装済み Unit 2 管理画面

すべての管理画面ルートは、`web/src/views/admin/` の薄いルートビューが composable（`useAdminDepartments`、`useAdminUsers`、`useAdminRoles`）を呼び、表示専用の子コンポーネント（`web/src/components/admin/`）を組み立てる構成である。

### 部署・役職階層表示名管理（`/admin/departments`）
- **部署 CRUD**（`GET/POST /api/v1/admin/departments`、`GET/PUT/DELETE /api/v1/admin/departments/{departmentId}`）:
  - 有効/無効状態、所属人数、部長数（1部署に複数の部長を許容）を一覧表示する。
  - 作成/編集フォームで所属メンバーから主担当課長・主担当部長を任意選択できる。
  - 削除はインライン 2 段階確認。所属ユーザーがいる部署は `409 Conflict` を返しエラーバナーに表示する。
- **役職階層表示名**（`TierLabelsForm.vue`）:
  - **参照**: `GET /api/v1/tier-labels` — **すべての認証済みユーザー**が利用可能（権限・CSRF 不要）。`{ employee, manager, department_head }` の各要素に `{ label, default, overridden }` を返す。
  - **更新**: `PUT /api/v1/admin/tier-labels` — `departments:manage` + CSRF 必須。**全体置換（REPLACE）セマンティクス**: 省略された階層、または前後空白除去後に `ja`/`en` の両方が空の階層は既定値へ戻る。片方の言語のみ空の場合はその言語だけ既定値にフォールバックする。
  - DB 書込および監査記録の前に、`<= 40` ルーン長および Unicode 制御文字（`Cc`）・書式文字（`Cf`: `U+202E`、`U+200B` 等）・行/段落区切り（`Zl`/`Zp`: `U+2028`、`U+2029`）を拒否する（`422`）。
  - 既定値の補助表示、文字による `"上書き中"` バッジ、固有の `aria-label` 付き `"既定値に戻す"` ボタンを備え、既定値と同じ言語は `""` として送信することで既定値が上書き保存されないようにする。

![部署・役職階層表示名管理画面](images/departments.png)

### ユーザー・セキュリティ管理（`/admin/users`）
- 絞り込みバー（`search`、`department_id`、`department_tier`、`is_active`）。
- ユーザー追加・編集（`POST /api/v1/admin/users`、`PUT /api/v1/admin/users/{userId}`）。新規作成パスワード入力に `autocomplete="new-password"`、テキスト入力に `autocomplete="off"` を設定。
- ロール割当チェックボックス（`PUT /api/v1/admin/users/{userId}/roles`、`rbac:manage`）。
- key 付きテンプレート ref によるフォーカス移動・復帰を備えたインライン 2 段階確認（確認クリック前は API 呼び出しゼロ）:
  - **セッション失効**（`DELETE /api/v1/admin/users/{userId}/sessions`）: 全端末からサインアウト。
  - **パスキー初期化**（`DELETE /api/v1/admin/users/{userId}/passkeys`、`users:manage_2fa`）: 登録済みパスキーをすべて削除。
  - **無効化**（`DELETE /api/v1/admin/users/{userId}`）: 有効セッションを即座に失効し再ログインを拒否（最後の有効な管理者は `409` で保護）。

![ユーザー管理画面](images/users.png)

### ロール・権限管理（`/admin/roles`）
- 組込システムロール（`is_system` バッジ表示、削除ボタン非表示、バックエンドは `409` で保護）とカスタムロールを割当人数・権限コード付きで一覧表示する。
- `GET /api/v1/admin/rbac/permissions` のチェックボックスを用いたカスタムロールの作成・編集（`POST/PUT /api/v1/admin/rbac/roles`）。
- カスタムロール削除はインライン 2 段階確認（`DELETE /api/v1/admin/rbac/roles/{roleId}`）。

![ロール・権限管理画面](images/roles.png)

## 2. 権限マトリクス（`web/src/router/index.ts`）

| ルート | 必要権限 | 権限不足の認証済みユーザーの挙動 |
|---|---|---|
| `/admin/departments` | `departments:manage` | `/account/security` へリダイレクト（ナビ非表示） |
| `/admin/users` | `users:manage` \| `rbac:manage` \| `users:manage_2fa` | `/account/security` へリダイレクト（ナビ非表示） |
| `/admin/roles` | `rbac:manage` | `/account/security` へリダイレクト（ナビ非表示） |

未認証での `/admin/*` アクセスは `/login` へリダイレクトする。

## 3. ゲート付き開発ツール API（`QA Foundation` → UI は `U7`）

- `/api/v1/admin/dev-tools/testdata/*`（`POST /generate`、`GET /jobs/{jobId}`、`GET /batches`、`DELETE /batches/{batchId}`）は `TESTDATA_ENABLED=on` かつ `admin` ロールが必須。
- `TESTDATA_ENABLED` がオフ（開発・本番の既定）のとき、すべての dev-tools エンドポイントは `404 Not Found` を返す。

## 4. 既知の課題

- **役職階層表示名のロストアップデート**: `PUT /api/v1/admin/tier-labels` はバージョン番号を持たない全体置換（REPLACE）セマンティクスであるため、2 人の管理者が同時に異なる階層を編集すると後から保存した内容で上書きされる（last write wins）。
- **監査ログ記録の境界**: 一部の監査記録はドメイン処理全体の分散トランザクションではなく best-effort 的に記録される経路がある。
- **`testdata` 監査ヘルパーの分離**: `internal/store/testdata_store.go` の `insertAudit` は `insertAuditEntry`（`internal/store/store_audit.go`）を通さず `q.InsertAuditEvent` を直接呼ぶため、HTTP `reqid` コンテキストのフォールバックを受けない。

## 5. 今後の管理画面（`U3`〜`U7`）

- 申請種別・承認ルートビルダー（`U3`）、システム運用ダッシュボード、監査エクスプローラー、埋め込み日英設計ドキュメントビューア、開発ツールパネル（`U7`）。

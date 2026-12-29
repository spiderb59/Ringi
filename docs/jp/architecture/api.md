# API アーキテクチャ・一覧標準 — Ringi

## 1. コントラクトファースト運用

- 単一の真実のソースは `api/openapi.yaml`（OpenAPI 3.1.0）であり、起動中の各バックエンドバイナリが `GET /api/openapi.yaml` で配信します。
- TypeScript の型定義は `make gen-api` により `web/src/api/schema.d.ts` へ自動生成され、CI でドリフトがないことを検証します。
- 開発用 Swagger UI は `http://localhost:8081` で稼働し、Dev（`:8080`）と QA（`:8090`）の両方を参照できます。

## 2. 認証・CSRF・リクエスト相関

| 機構 | 名称 | 動作 |
|---|---|---|
| セッション Cookie | `ringi_session` | `HttpOnly`、`SameSite=Lax`、`Path=/`（本番では `Secure`）。 |
| 二要素認証前 Cookie | `ringi_2fa_pending` | パスワード検証後に発行される短命チャレンジ Cookie。 |
| CSRF シンクロナイザ | `X-CSRF-Token` | 更新系の認証済みリクエストで必須。`GET /api/v1/auth/me` でメモリ内のみ保持（`localStorage`/`sessionStorage` 不使用）。 |
| リクエスト相関 ID | `X-Request-Id` | 正規化された小文字 UUID v4（`internal/reqid`）。`Recover()` より前に生成し、全レスポンスヘッダー、`slog`、`audit_events.request_id` に統一記録。 |

## 3. サーバーサイド一覧標準（必須ルール）

行数が増えうるすべての一覧エンドポイント（ユーザー、部署、ロール、および今後の申請・代理・監査・ジョブ等）は初日から **サーバーサイドのページネーション・検索・ホワイトリストソート** を実装します（`internal/org/list_query.go` + SQL `COUNT(*)` + `LIMIT`/`OFFSET`）。

### クエリパラメータ

| パラメータ | 型 | 既定値 | 制約 |
|---|---|---|---|
| `limit` | integer | `20` | `1..100`（範囲外・非整数は `422 Unprocessable Entity`） |
| `offset` | integer | `0` | `>= 0`（負数・非整数は `422 Unprocessable Entity`） |
| `search` | string | `""` | トリム後最大 `100` 文字（ルーン）。`ILIKE ... ESCAPE '\'` で `%`、`_`、`\` をエスケープ |
| `sort` | string | エンドポイント既定 | リソース別ホワイトリスト。`-` 接頭辞で降順（未知の値は `422 Unprocessable Entity`） |

### レスポンス形式

既存のリソース配列キーを維持しつつ、`total`・`limit`・`offset` を必須で返却します。

```json
{
  "users": [],
  "total": 25,
  "limit": 20,
  "offset": 0
}
```

| エンドポイント | 配列キー | 許可された `sort` / フィルタ | タイブレーカー |
|---|---|---|---|
| `GET /api/v1/admin/users` | `users` | `email`, `-email`, `name`, `-name`（既定 `email`） | `id ASC` |
| `GET /api/v1/admin/departments` | `departments` | `code`, `-code`, `name`, `-name`（既定 `code`） | `id ASC` |
| `GET /api/v1/admin/rbac/roles` | `roles` | `code`, `-code`, `name`, `-name`（既定 `is_system DESC, code ASC`） | `id ASC` |
| `GET /api/v1/request-types` | `request_types` | `code`, `-code`, `name`, `-name`（既定 `code`） | `id ASC` |
| `GET /api/v1/admin/request-types` | `request_types` | `code`, `-code`, `name`, `-name`（既定 `code`） | `id ASC` |
| `GET /api/v1/dashboard/pending` | `requests` | `activated_at ASC`（滞留時間の長い順） | `id ASC` |
| `GET /api/v1/requests` | `requests` | `status`, `request_type_id` フィルタ（`created_at DESC`） | `id DESC` |
| `GET /api/v1/requests/watched` | `requests` | `status`, `request_type_id` フィルタ（`created_at DESC`） | `id DESC` |
| `GET /api/v1/requests/department` | `requests` | `status`, `request_type_id` フィルタ（`created_at DESC`） | `id DESC` |
| `GET /api/v1/delegations` | `delegations` | `created_at DESC` | `id DESC` |
| `GET /api/v1/notifications` | `notifications` | `unread_only` フィルタ（`created_at DESC`） | `id DESC` |
| `GET /api/v1/admin/audit-events` | `events` | `event_type`, `entity_type`, `actor_id`, `department_id`（`occurred_at DESC`） | `id DESC` |

### 固定カタログの例外

件数がコードで固定されたカタログのみページネーションを免除します（`api/openapi.yaml` に明記）。

- `GET /api/v1/tier-labels`（3つの固定役職階層：`employee`, `manager`, `department_head`）
- `GET /api/v1/admin/rbac/permissions`（16個の固定権限コード）

## 4. 監査ログ整合性ポリシー

- ストア層のすべての監査ログ書き込み（`testdata_store.go` を含む）は `insertAuditEntry` に統一され、`context.Context` から `audit_events.request_id` を伝播し、エラーを呼び出し元トランザクションへ返します。
- 認証セレモニーおよび認証失敗時の監査書き込み（`internal/auth/service_helpers.go`）は、一時的な監査台帳障害によるユーザーロックアウトや誤パスワード時の `500` 化を防ぐため **フェイルオープン** としますが、サイレント失敗は禁止します。すべてのエラーは構造化 `slog` エラーログを出力し、`auth.Service.AuditFailureCount()` を加算します。

## 5. アカウント単位スロットリングとパスワード変更 CAS

- `auth_throttles(scope, key_hash, failures, window_start, locked_until)` は、インプロセス HTTP レートリミッター（`A2`）のマルチインスタンス向けバックストップとして PostgreSQL 上にスロットル状態を保持します。
- スコープは `login_email`（小文字化・トリム済みメールアドレスの SHA-256。未登録メールも同一挙動）と `password_change_user`（ユーザー ID の SHA-256）。既定値は 15 分間で 10 回失敗すると 15 分間ロック（`AUTH_THROTTLE_MAX_FAILURES` / `AUTH_THROTTLE_WINDOW` / `AUTH_THROTTLE_LOCK_DURATION`）。
- ロック状態はパスワード検証の **前** に検査し、同一形式の `429` `rate_limited` 応答を返します。誤パスワードおよび無効アカウントで失敗を加算し、成功時にリセットします。ロック時はメールアドレスや秘密情報を含めない `auth.login_throttled` 監査イベントを記録します。
- **ロック DoS のトレードオフ**: メールアドレスを知る攻撃者が一時的な 15 分ロックを誘発し得るため、IP 単位の `auth` レート制限（`A2`）と自動解除で影響を制限します。
- パスワード変更は CAS（`UPDATE users SET password_hash = $2 ... WHERE id = $1 AND password_hash = $3`）を使用し、同時変更時はセッションを失効させずに `409 Conflict` を返します。

## 6. OpenAPI 3.1 エンドポイント全体像（全 89 操作）とレート制限ティア

- **全 89 操作**（プローブ・契約配信 3 操作 + `/api/v1` 配下 86 操作）は `internal/httpapi/ratelimit_test.go`（`TestRateLimiter_RouteCoverage` / `TestOpenAPI_RateLimit429Coverage`）と `internal/endpoint/endpoint_postgres_test.go`（`TestOpenAPIEndpointChecklistAndQAWorkflow`）で 100% 機械検証されています。
- **3 段階トークンバケットレート制限**（`/healthz`・`/readyz` のみ免除）:
  - `auth`（既定 10 req/min、バースト 20、クライアント IP／IPv6 `/64` 単位）: ログイン、メール OTP 検証・再送、パスキー開始・完了、パスワード変更。
  - `mutation`（60 req/min、バースト 30、ユーザー ID 単位）: すべての業務・アカウント・管理系の更新エンドポイント（`POST`/`PUT`/`DELETE`）。
  - `read`（300 req/min、バースト 100、ユーザー ID または IP 単位）: `/api/v1/meta` およびすべての参照系 `GET` エンドポイント。

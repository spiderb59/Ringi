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

| エンドポイント | 配列キー | 許可された `sort` 値 | タイブレーカー |
|---|---|---|---|
| `GET /api/v1/admin/users` | `users` | `email`, `-email`, `name`, `-name`（既定 `email`） | `id ASC` |
| `GET /api/v1/admin/departments` | `departments` | `code`, `-code`, `name`, `-name`（既定 `code`） | `id ASC` |
| `GET /api/v1/admin/rbac/roles` | `roles` | `code`, `-code`, `name`, `-name`（既定 `is_system DESC, code ASC`） | `id ASC` |

### 固定カタログの例外

件数がコードで固定されたカタログのみページネーションを免除します（`api/openapi.yaml` に明記）。

- `GET /api/v1/tier-labels`（3つの固定役職階層：`employee`, `manager`, `department_head`）
- `GET /api/v1/admin/rbac/permissions`（16個の固定権限コード）

## 4. 監査ログ整合性ポリシー

- ストア層のすべての監査ログ書き込み（`testdata_store.go` を含む）は `insertAuditEntry` に統一され、`context.Context` から `audit_events.request_id` を伝播し、エラーを呼び出し元トランザクションへ返します。
- 認証セレモニーおよび認証失敗時の監査書き込み（`internal/auth/service_helpers.go`）は、一時的な監査台帳障害によるユーザーロックアウトや誤パスワード時の `500` 化を防ぐため **フェイルオープン** としますが、サイレント失敗は禁止します。すべてのエラーは構造化 `slog` エラーログを出力し、`auth.Service.AuditFailureCount()` を加算します。

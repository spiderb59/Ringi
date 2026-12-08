---
name: go-sqlc-workflow
description: sqlc v2 + pgx/v5 のエンドツーエンドワークフロー（D2, D3）を適用する：goose マイグレーションディレクトリをスキーマ源とする sqlc.yaml v2 設定、クエリアノテーション（:one/:many/:exec/:execrows）、CI での乖離チェック、Queries.WithTx によるトランザクション境界、およびストア境界での pgx.ErrNoRows 変換。SQL クエリ・ストア層・sqlc 設定の作成時に使用する。pgxpool/PgError の調整には使用しない（go-pgx-deep を参照）。goose マイグレーション作成には使用しない（go-migrations-goose を参照）。
---

# Go sqlc ワークフロー

ベースライン: **Go 1.25+**、**`sqlc` v2**、**`pgx/v5`**（ハウス決定 **D2**, **D3**）。データ三部作（`go-pgx-deep` + `go-sqlc-workflow` + `go-migrations-goose`）の 1 つ。

## ルール

### 1. `sqlc.yaml` v2 の `schema` に `goose` マイグレーションディレクトリを直接指定し、`sql_package: "pgx/v5"` を設定する
`schema: "migrations"` として `sqlc` が `goose` の SQL ファイルを直接読むようにし（`go-migrations-goose` を参照）、`database/sql` ではなく `sql_package: "pgx/v5"` を設定する。
*理由:* `goose` ディレクトリを単一のスキーマ源にすることでスキーマとコードの乖離が起きなくなり、`pgx/v5` により `database/sql` ラッパのオーバーヘッドも避けられるためである。

```yaml
version: "2"
sql:
  - engine: "postgresql"
    queries: "internal/store/queries"
    schema: "migrations"
    gen:
      go:
        package: "dbgen"
        out: "internal/store/dbgen"
        sql_package: "pgx/v5"
        emit_json_tags: false
```

### 2. すべてのクエリに `:one`、`:many`、`:exec`、`:execrows` を明示的に付与する
「0 行更新」と成功を区別する必要がある場合は `:execrows` を選び、複数パラメータがある場合は `sqlc.arg(name)` で明確に命名する。
*理由:* 明示的なアノテーションにより最小限で型安全なシグネチャが生成され、`sqlc generate` 時に基数の不一致を検出できるためである。

```sql
-- name: GetOrderByID :one
SELECT id, customer_id, status, total_cents, created_at
FROM orders
WHERE id = $1;

-- name: MarkOrderPaid :execrows
UPDATE orders SET status = 'paid' WHERE id = $1 AND status = 'pending';
```

### 3. CI で `sqlc generate` + `sqlc vet` + 生成コードの乖離チェックを強制する
生成された Go ファイルをコミットし、CI で `sqlc vet` と `sqlc generate` を実行したうえで、`git diff --exit-code` によりコミット済み出力との一致を検証する。
*理由:* 手書き SQL の変更後に古い生成コードのまま出荷される事故を防ぐためである。

```bash
sqlc vet
sqlc generate
git diff --exit-code internal/store/dbgen
```

### 4. ストア層で `pgx.BeginTxFunc` と `Queries.WithTx(tx)` によりトランザクションを管理する
トランザクションはストア内で開始して `q := s.q.WithTx(tx)` を渡し、`pgx.ErrNoRows` -> ドメイン `ErrNotFound`（および `go-pgx-deep` の `PgError` 変換）もストア内で完結させる。真に動的なクエリのみ素の `pgx` へフォールバックする（D2）。
*理由:* `WithTx` とエラー変換をストアに閉じ込めることで、ドメインサービスから SQL やドライバの詳細を隠蔽できるためである。

```go
func (s *OrderStore) FindByID(ctx context.Context, id uuid.UUID) (Order, error) {
	row, err := s.q.GetOrderByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Order{}, ErrNotFound
	}
	if err != nil {
		return Order{}, fmt.Errorf("get order %s: %w", id, err)
	}
	return toDomainOrder(row), nil
}
```

## チェックリスト

- [ ] `sqlc.yaml` v2 が `sql_package: "pgx/v5"` を使い、`schema` が `goose` マイグレーションを指している。
- [ ] すべての SQL クエリに `:one`/`:many`/`:exec`/`:execrows` アノテーションがある。
- [ ] CI で `sqlc vet`、`sqlc generate`、`git diff --exit-code` 乖離チェックを実行している。
- [ ] `pgx.ErrNoRows` と `PgError` がストアでドメインエラーに変換されている。
- [ ] 複数ステップの更新がトランザクション境界内で `Queries.WithTx(tx)` を使っている。

## リファレンス

- [sqlc Dynamic Queries Exception and Type Overrides](references/sqlc-patterns.md)

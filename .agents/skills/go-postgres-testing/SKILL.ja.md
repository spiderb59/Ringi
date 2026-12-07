---
name: go-postgres-testing
description: sqlc/pgx ストア向けのリアルな PostgreSQL 結合テストを適用する：testcontainers-go + goose-up + sqlc の統合ワークフロー、テストごとの DB 分離による並列安全性、ビルドタグではなく testing.Short() によるスキップ戦略。Postgres ストアやマイグレーションのテスト作成時に使用する。単体テスト構造やモックには使用しない（go-testing を参照）。sqlc クエリ作成には使用しない（go-sqlc-workflow を参照）。
---

# Go Postgres テスト

ベースライン: **Go 1.25+**、**`testcontainers-go`**、**`goose/v3`**、および **`pgx/v5`**。

## ルール

### 1. ビルドタグではなく `testing.Short()` で結合テストを制御する
`//go:build integration` の背後にファイルを隠すのではなく、DB テストヘルパーの冒頭で `if testing.Short() { t.Skip("skipping postgres integration test") }` を検査する。
*理由:* ビルドタグ付きテストは忘れられて静かに腐敗しやすいためである。`go test ./...` は CI で全テストを実行し、`go test -short ./...` はローカルで高速に単体テストを回せる。

```go
func openTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping postgres integration test in -short mode")
	}
	return createIsolatedDB(t)
}
```

### 2. `TestMain` でパッケージにつき 1 つの Postgres コンテナを起動し、テストごとに DB を作成する
`TestMain` で `testcontainers-go` により `postgres:17-alpine` コンテナを 1 つ起動し、`t.Parallel()` を使う各 `Test*` には `goose` up を適用した独立データベース（`CREATE DATABASE ...`）を割り当てる。
*理由:* パッケージ単位のコンテナ共有によりテストごとの起動遅延を避けつつ、テストごとの DB 分離により `t.Parallel()` 実行時の行干渉を完全に防げるためである。

```go
func createIsolatedDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := t.Context()
	dbName := fmt.Sprintf("test_%d", time.Now().UnixNano())
	if _, err := adminPool.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{dbName}.Sanitize()); err != nil {
		t.Fatalf("create db: %v", err)
	}
	t.Cleanup(func() {
		_, _ = adminPool.Exec(context.Background(), "DROP DATABASE IF EXISTS "+pgx.Identifier{dbName}.Sanitize()+" WITH (FORCE)")
	})
	pool := connectAndMigrateUp(t, dbName) // Runs embedded goose Up (go-migrations-goose).
	t.Cleanup(pool.Close)
	return pool
}
```

### 3. 実際の `sqlc` クエリと `PgError` / `ErrNoRows` 変換をエンドツーエンドでテストする
`pgx` や `sqlc` のインターフェースをモックするのではなく、マイグレーション済み Postgres に対して `OrderStore` のメソッド（`23505` -> `ErrConflict` などの制約違反や `ErrNotFound` を含む）を実行する。
*理由:* SQL 構文、`ON CONFLICT`、インデックス、Postgres エラーコードは本物の Postgres エンジンに対してのみ検証できるためである。

## チェックリスト

- [ ] 結合テストが `//go:build` タグではなく `testing.Short()` スキップを使用している。
- [ ] `TestMain` がパッケージごとに 1 つの `testcontainers-go` Postgres インスタンスを起動している。
- [ ] 各テストが `goose` マイグレーション適用済みの独立 DB と `t.Cleanup` 後処理を持っている。
- [ ] ストアテストが実際の Postgres に対して `ErrNotFound` と `PgError` 変換を検証している。

## リファレンス

- [TestMain Container Setup and Template DB Optimization](references/postgres-testing-setup.md)

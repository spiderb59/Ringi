---
name: go-migrations-goose
description: goose による PostgreSQL マイグレーションワークフロー（D3）を適用する：連番ファイル命名、-- +goose Up/Down アノテーション、//go:embed と goose プロバイダ API、追記専用規律（マージ済みマイグレーションの編集禁止）、無停止変更のための拡張・縮小パターン、および sqlc とのスキーマ連携。DB マイグレーションの作成・レビュー・実行時に使用する。sqlc コード生成には使用しない（go-sqlc-workflow を参照）。pgx プールやエラー処理には使用しない（go-pgx-deep を参照）。
---

# Go マイグレーション（goose）

ベースライン: **Go 1.25+** および **`github.com/pressly/goose/v3`**（ハウス決定 **D3**）。データ三部作（`go-pgx-deep` + `go-sqlc-workflow` + `go-migrations-goose`）の 1 つ。

## ルール

### 1. マイグレーションファイルは連番命名し、`-- +goose Up` と `-- +goose Down` を必ず記述する
ゼロ埋め連番（`00001_create_orders.sql`, `00002_add_order_status.sql`）または `goose create <name> sql` を使用し、PL/pgSQL ブロックには `-- +goose StatementBegin` / `StatementEnd` を付ける。
*理由:* 連番管理と明示的な `Down` ブロックにより、ローカルでのロールバックと `sqlc` のスキーマ解析が決定的になるためである。

```sql
-- +goose Up
CREATE TABLE orders (
    id UUID PRIMARY KEY,
    status TEXT NOT NULL,
    total_cents BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE orders;
```

### 2. `//go:embed` でマイグレーションを埋め込み、`goose.NewProvider` で実行する
`embed.FS` を使って `migrations/*.sql` を Go バイナリに埋め込み、`goose.NewProvider(goose.DialectPostgres, db, embedFS)`（`pgx/v5` では `stdlib.OpenDBFromPool(pool)` を併用）へ渡して自己完結型バイナリにする。
*理由:* 埋め込みにより、`distroless` や `scratch` コンテナでファイル欠落によるデプロイ失敗を防げるためである。

```go
//go:embed migrations/*.sql
var embedMigrations embed.FS

func MigrateUp(ctx context.Context, pool *pgxpool.Pool) error {
	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()
	fsys, err := fs.Sub(embedMigrations, "migrations")
	if err != nil {
		return fmt.Errorf("sub migrations fs: %w", err)
	}
	p, err := goose.NewProvider(goose.DialectPostgres, db, fsys)
	if err != nil {
		return fmt.Errorf("init goose provider: %w", err)
	}
	_, err = p.Up(ctx)
	return err
}
```

### 3. マージ済みマイグレーションは厳格に追記専用とし、適用済みファイルを編集しない
`main` にマージされた、または共有環境へ適用されたマイグレーションファイルは絶対に編集してはならない。スキーマ修正は必ず新しい連番ファイルとして追加する。
*理由:* `goose` は適用済みバージョン番号のみを記録するため、既存ファイルを編集するとステージング／本番スキーマが `main` と乖離するためである。

### 4. 無停止の破壊的スキーマ変更には拡張・縮小（expand/contract）パターンを使う
リネーム、列削除、`NOT NULL` 追加は 2 リリースに分割する。まず拡張（NULL 許容列追加・二重書き込み）してコードをデプロイ・バックフィルし、次に縮小（制約付与・旧列削除）を行う。
*理由:* ローリングデプロイ中は新旧アプリケーション Pod が同じデータベーススキーマに対して同時に稼働するためである。

### 5. `migrations/` を `sqlc` の単一スキーマ源として維持する
`migrations/` と並行して別個の `schema.sql` を管理してはならない。マイグレーション追加後は同一 PR 内で `sqlc generate`（`go-sqlc-workflow` を参照）を再実行する。
*理由:* `goose` と `sqlc` を同じディレクトリに結合することで、生成される Go 型とマイグレーション済み DB の一致が保証されるためである。

## チェックリスト

- [ ] `00001_...sql` の連番命名で、`-- +goose Up` と `-- +goose Down` がある。
- [ ] マイグレーションが `//go:embed` で埋め込まれ、`goose.NewProvider` で実行されている。
- [ ] マージ済み・適用済みマイグレーションファイルへの編集がゼロである。
- [ ] 破壊的変更がデプロイを跨いだ拡張・縮小パターンに従っている。
- [ ] マイグレーション変更後に `sqlc generate` を再実行している（`go-sqlc-workflow` を参照）。

## リファレンス

- [Zero-Downtime Expand/Contract Pattern](references/expand-contract.md)

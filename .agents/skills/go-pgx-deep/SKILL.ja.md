---
name: go-pgx-deep
description: pgx/v5 PostgreSQL ドライバのパターン（D2）を適用する：main での単一 pgxpool.Pool 構築、DB 容量に基づくプールサイジング、pgtype マッピング、pgx.Batch と CopyFrom、ストア境界での PgError コード変換、専用コネクションでの LISTEN/NOTIFY、クエリ単位のタイムアウト。pgxpool 設定、Postgres エラー処理、一括処理・PubSub 実装時に使用する。sqlc コード生成ワークフローには使用しない（go-sqlc-workflow を参照）。スキーママイグレーションには使用しない（go-migrations-goose を参照）。
---

# Go pgx 実践（v5）

ベースライン: **Go 1.25+** および **`github.com/jackc/pgx/v5`**。データ三部作（`go-pgx-deep` + `go-sqlc-workflow` + `go-migrations-goose`）の 1 つ。

## ルール

### 1. `main` で単一の `pgxpool.Pool` を構築し、`MaxConns` はアプリ側ではなく DB 容量に合わせて決める
`main` で `pgxpool.NewWithConfig` により 1 つの `*pgxpool.Pool` を生成してストアへ注入し、`defer pool.Close()` する。`MaxConns` は `(DB max_connections - 管理予約枠) / レプリカ数` で算出する。
*理由:* 複数のプールは Postgres の `max_connections` を枯渇させ、Pod ごとの過剰設定はオートスケール時に接続ストームを起こすためである。

```go
cfg, err := pgxpool.ParseConfig(dsn)
if err != nil {
	return nil, fmt.Errorf("parse pgx config: %w", err)
}
cfg.MaxConns = 16
cfg.MaxConnLifetime = 30 * time.Minute
pool, err := pgxpool.NewWithConfig(ctx, cfg)
```

### 2. ストア境界で `pgconn.PgError` コードをドメインセンチネルへ変換する
ストアパッケージ内で `errors.As` により `*pgconn.PgError` を検査し、SQLSTATE コード（一意制約違反 `23505` -> `ErrConflict`、外部キー違反 `23503` -> `ErrInvalidReference`）をドメインエラーへ変換してから返す。
*理由:* 呼び出し側や HTTP ハンドラが Postgres の SQLSTATE 文字列に依存してはならないためである。

```go
var pgErr *pgconn.PgError
if errors.As(err, &pgErr) && pgErr.Code == "23505" {
	return ErrConflict
}
```

### 3. NULL 許容・UUID・数値型には `pgtype` を明示し、一括 I/O には `pgx.Batch` / `CopyFrom` を使う
NULL 許容列や Postgres 固有型には `pgtype.UUID`、`pgtype.Timestamptz`、`pgtype.Numeric` を用い（`sqlc.yaml` で設定、`go-sqlc-workflow` を参照）、複数文の往復には `pgx.Batch`、大量挿入には `pool.CopyFrom` を使う。
*理由:* バッチ処理と `COPY` は 1 行ずつの `INSERT` ループに比べネットワーク往復を桁違いに削減するためである。

```go
batch := &pgx.Batch{}
for _, id := range ids {
	batch.Queue("UPDATE orders SET status = 'archived' WHERE id = $1", id)
}
br := pool.SendBatch(ctx, batch)
defer br.Close()
```

### 4. クエリ単位の `ctx` タイムアウトを設定し、`LISTEN/NOTIFY` には専用コネクションを確保する
上位のデッドラインがないか長い場合はクエリごとに短い `context.WithTimeout` で囲む。`LISTEN` には `conn, err := pool.Acquire(ctx)` を使い、`WaitForNotification` 専用に保持する。
*理由:* `LISTEN` 中のコネクションをプールへ返却すると、無関係なクエリに購読状態が漏洩するためである。

## チェックリスト

- [ ] `pgxpool.Pool` が `main` で 1 つだけ生成され、終了時にクローズされている。
- [ ] `MaxConns` が全レプリカ合計で Postgres の容量内に収まっている。
- [ ] `*pgconn.PgError` コード（`23505`, `23503`）がストアでドメインセンチネルに変換されている。
- [ ] 一括挿入・更新に `CopyFrom` または `pgx.Batch` を使用している。
- [ ] `LISTEN/NOTIFY` が専用の `pool.Acquire` コネクションを使用している。

## リファレンス

- [pgxpool Tuning, PgError Codes, and LISTEN/NOTIFY](references/pgx-patterns.md)

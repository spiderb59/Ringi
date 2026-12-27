---
name: go-http-production
description: 本番品質の Go HTTP サーバ設定を適用する：http.Server の 4 つのタイムアウト（ReadHeader, Read, Write, Idle）、SIGTERM によるグレースフルシャットダウンと処理中リクエストのドレイン、/healthz と /readyz プローブ、ミドルウェア順序（recover -> request-id -> logging -> timeout）、および OpenAPI コントラクト。Go HTTP サーバの構築・監査時に使用する。Echo v5 固有の仕様には使用しない（go-echo を参照）。Prometheus/OTel 計装には使用しない（go-observability を参照）。
---

# Go 本番 HTTP サーバ

ベースライン: **Go 1.25+**。タイムアウトが `0`（無制限）のままになる `http.ListenAndServe` は使用しない。

## ルール

### 1. `http.Server` の 4 つのタイムアウトを明示的に設定する
`&http.Server{}` に `ReadHeaderTimeout`、`ReadTimeout`、`WriteTimeout`、`IdleTimeout` をすべて設定する（`http.ListenAndServe` を直接呼ばない）。
*理由:* デフォルトの 0 タイムアウトはソケットを無期限に開いたままにし、Slowloris 攻撃やコネクション枯渇を招くためである。

```go
srv := &http.Server{
	Addr:              ":8080",
	Handler:           handler,
	ReadHeaderTimeout: 5 * time.Second,
	ReadTimeout:       15 * time.Second,
	WriteTimeout:      30 * time.Second,
	IdleTimeout:       60 * time.Second,
}
```

### 2. `SIGTERM`/`SIGINT` 時に上限付きドレインタイムアウトでグレースフルシャットダウンする
`signal.NotifyContext` で OS シグナルを待ち受け、ゴルーチンで `srv.ListenAndServe()` を起動し、終了時は上限付きタイムアウト（例: `10s`）の `srv.Shutdown(drainCtx)` を呼んでから DB プールを閉じる。
*理由:* 強制終了すると処理中リクエストのレスポンスが欠損し、中途半端なトランザクションが残るためである。

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()

errCh := make(chan error, 1)
go func() { errCh <- srv.ListenAndServe() }()

select {
case err := <-errCh:
	return err
case <-ctx.Done():
	drainCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(drainCtx)
}
```

### 3. `/healthz`（Liveness）と `/readyz`（Readiness）を分離して公開する
`/healthz` は外部依存を叩かず即座に `200 OK` を返し、`/readyz` は短いタイムアウトで DB/キャッシュ接続を確認して異常時に `503 Service Unavailable` を返す。
*理由:* `/healthz` に DB チェックを入れると、一時的な DB 瞬断時にオーケストレータが正常な Pod まで再起動してしまうためである。

```go
mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
})
mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
	pctx, cancel := context.WithTimeout(r.Context(), 1*time.Second)
	defer cancel()
	if err := db.Ping(pctx); err != nil {
		http.Error(w, "unready", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
})
```

### 4. ミドルウェアを厳密な順序で適用する：`recover -> request-id -> logging -> timeout`
最外層でパニックをリカバリし、次にリクエスト ID を付与・伝播し、その ID 付きでログ出力し、ハンドラ直前の最内層でリクエストコンテキストのタイムアウトを適用する。
*理由:* ログ出力はリクエスト ID とリカバリ後の 500 ステータスの両方を観測する必要があり、タイムアウトはログ出力を中断させずハンドラ処理だけを囲むべきであるためである。

### 5. HTTP API の信頼できる唯一の情報源として OpenAPI 3.1 コントラクトを維持する
リポジトリに `api/openapi.yaml` を配置し、サーバ型やフロントエンドの TypeScript 型生成（`go-vue-spa-integration` を参照）の基準とする。
*理由:* 明示的なコントラクトにより、フロントエンドやモバイルクライアントが壊れる前に CI で破壊的変更を検出できるためである。

### 6. ハンドラはトランスポート変換のみ行う（ポインタ: `go-interfaces-and-design` ルール 8 を参照）

## チェックリスト

- [ ] `ReadHeaderTimeout`、`ReadTimeout`、`WriteTimeout`、`IdleTimeout` がすべて非ゼロである。
- [ ] `SIGTERM` で依存リソースのクローズ前に `srv.Shutdown(drainCtx)` が呼ばれる。
- [ ] `/healthz` に外部チェックがなく、`/readyz` が短いタイムアウトで主要依存を ping している。
- [ ] ミドルウェア順が `recover -> request-id -> logging -> timeout` である。
- [ ] `api/openapi.yaml` がすべての公開エンドポイントを反映している。
- [ ] ハンドラは解析・呼び出し・応答のみを行う（`go-interfaces-and-design` ルール 8 を参照）。

## リファレンス

- [Production HTTP Server Checklist](references/http-checklist.md)

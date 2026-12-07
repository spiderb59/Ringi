---
name: go-echo
description: Echo v5（github.com/labstack/echo/v5, Go 1.25+）の規約（D4）を適用する：ルートグループ、ミドルウェアモデル、一元化された HTTPErrorHandler、バインドとバリデーションの分離、下流への c.Request().Context() 伝播、および StartConfig によるグレースフルシャットダウン。Echo v5 の HTTP ハンドラやミドルウェア実装時に使用する。一般的な http.Server タイムアウト・プローブには使用しない（go-http-production を参照）。Vue SPA 埋め込みには使用しない（go-vue-spa-integration を参照）。
---

# Go Echo（v5 固定）

ベースライン: **Go 1.25+** および **`github.com/labstack/echo/v5`**（ハウス決定 **D4**）。注意: Echo v5 は v4 の `echo.Context` インターフェースを廃止し、`*echo.Context`（構造体ポインタ）と `echo.StartConfig` を採用している。

## ルール

### 1. ルートをバージョン付き `Group` にまとめ、`*echo.Context` ハンドラを登録する
エンドポイントは `e.Group("/api/v1")` 配下にマウントし、認証やレート制限などのミドルウェアはグローバルではなくグループ単位で適用する。
*理由:* ルートグループによりミドルウェア境界が明確になり、`/healthz` や `/readyz` を未認証のまま保てるためである。

```go
v1 := e.Group("/api/v1")
v1.POST("/orders", h.CreateOrder)
```

### 2. 下流には必ず `c.Request().Context()` を渡す — `context.Background()` を渡さない
すべての Echo ハンドラ冒頭で `c.Request().Context()` から標準ライブラリのコンテキストを取り出し、サービス層やストア層へ渡す。
*理由:* Echo の `*echo.Context` は HTTP ラッパであり、`c.Request().Context()` を渡すことでクライアント切断・デッドライン・トレース ID が維持されるためである。

```go
func (h *OrderHandler) CreateOrder(c *echo.Context) error {
	ctx := c.Request().Context()
	var req createOrderReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := req.Validate(); err != nil {
		return err
	}
	out, err := h.svc.Create(ctx, req.ToInput())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, out)
}
```

### 3. `c.Bind(&req)` と明示的な `req.Validate()` を分離する
まず非公開またはハンドラローカルなリクエスト構造体へ JSON／パス／クエリをバインドし、サービス層を呼ぶ前に明示的な `Validate() error` メソッドを実行する。
*理由:* デシリアライズとドメイン検証を分離することで、構造体タグの暗黙的挙動を防ぎ、検証エラーを構造化して返せるためである。

### 4. ドメインエラーは一元化された `e.HTTPErrorHandler` で変換する
ハンドラからはドメインエラー（`ErrNotFound`、`*ValidationError`）をそのまま返し、`e.HTTPErrorHandler` で HTTP ステータスコードと安全な JSON へ変換する。書き込み前に `echo.UnwrapResponse(c.Response())` でコミット済みか確認する。
*理由:* エラー変換を一箇所に集約することで、各ハンドラの重複したエラーレスポンス記述をなくし、内部エラー漏洩を防げるためである。

```go
e.HTTPErrorHandler = func(c *echo.Context, err error) {
	if resp, uErr := echo.UnwrapResponse(c.Response()); uErr == nil && resp.Committed {
		return
	}
	code, msg := mapDomainError(err) // errors.Is -> 404/409/422, fallback 500
	if code >= 500 {
		slog.ErrorContext(c.Request().Context(), "http internal error", slog.Any("err", err))
	}
	_ = c.JSON(code, map[string]string{"error": msg})
}
```

### 5. `echo.StartConfig` と `signal.NotifyContext` で起動・シャットダウンする
シグナルでキャンセルされる `ctx` とともに `echo.StartConfig{Address: addr, GracefulTimeout: 10 * time.Second}.Start(ctx, e)` を使用する（`http.Server` のタイムアウトは `BeforeServeFunc` で設定する）。
*理由:* Echo v5 では `StartConfig.Start` が `SIGTERM` によるグレースフルシャットダウンをネイティブに統合しているためである。

## チェックリスト

- [ ] `github.com/labstack/echo/v5` をインポートし、ハンドラ・ミドルウェアで `*echo.Context` を使用している。
- [ ] すべてのハンドラが下流呼び出しへ `c.Request().Context()` を渡している。
- [ ] `c.Bind` と `Validate()` が別ステップに分かれている。
- [ ] ドメインエラーが各ハンドラではなく一元化された `e.HTTPErrorHandler` で変換されている。
- [ ] `StartConfig` が `SIGTERM` でのグレースフルシャットダウンを処理している。

## リファレンス

- [Echo v5 Migration and Middleware Ordering](references/echo-v5-guide.md)

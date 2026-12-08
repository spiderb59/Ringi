---
name: go-context
description: Go の context.Context ルールを適用する：すべての I/O 関数の第1引数に ctx を渡す、構造体に格納しない、nil を渡さない、キャンセル・デッドライン伝播、型付き context.Value キー。I/O 関数・HTTP/DB 境界・バックグラウンドワーカー作成時に使用する。ゴルーチン寿命やチャネルには使用しない（go-concurrency を参照）。Echo のリクエストコンテキスト取得には使用しない（go-echo を参照）。
---

# Go コンテキスト

ベースライン: **Go 1.25+**。`context.Context` は API 境界を越えてキャンセル、デッドライン、およびリクエストスコープのメタデータを伝播する。

## ルール

### 1. すべての I/O 関数の第 1 引数に `ctx context.Context` を渡す
`ctx` は必ず第 1 引数（`func Do(ctx context.Context, ...)`）に置き、第 2 引数以降や省略可能にしてはならない。`nil` は渡さず、エントリポイントでは `context.Background()`、一時的なプレースホルダには `context.TODO()` を使用する。
*理由:* 引数順を統一することで、呼び出しチェーン全体で一貫したキャンセル伝播が可能になるためである。

```go
func FetchOrder(ctx context.Context, id string) (Order, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/orders/"+id, nil)
	if err != nil {
		return Order{}, err
	}
	_ = req
	return Order{}, nil
}
```

### 2. 構造体の中に `context.Context` を格納しない
構造体フィールド（`type Service struct { ctx context.Context }`）として保持せず、コンテキストを必要とする各メソッドへ明示的に `ctx` を渡す。
*理由:* 構造体は単一リクエストより長く生存するため、`ctx` を保持すると古いまたはキャンセル済みの寿命に束縛されるためである。

```go
type OrderService struct {
	store OrderStore
}

func (s *OrderService) Create(ctx context.Context, id string) error {
	return s.store.Insert(ctx, id)
}
```

### 3. デッドラインを伝播し、必ず `defer cancel()` を呼ぶ
`context.WithTimeout`（または診断向上のため `WithTimeoutCause`）でタイムアウトを派生させたら直後に `defer cancel()` を記述する。クライアント切断後も完了させるべき後処理には `context.WithoutCancel(ctx)` を使用する。
*理由:* `cancel()` を呼び忘れると、親コンテキストが期限切れになるまで内部タイマーがリークするためである。

```go
func queryWithTimeout(ctx context.Context, fn func(context.Context) error) error {
	qctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return fn(qctx)
}
```

### 4. `context.Value` は非公開の型付きキーでリクエストスコープのメタデータに限定する
必須の関数引数や DB ハンドルを `context.Value` で渡してはならない。非公開のキー型（`type ctxKey struct{}`）と型付きヘルパー関数を定義する。
*理由:* 非公開の型付きキーによりパッケージ間のキー衝突を防ぎ、関数シグネチャを明確に保てるためである。

```go
type requestIDKey struct{}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

func RequestIDFrom(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDKey{}).(string)
	return id, ok
}
```

## チェックリスト

- [ ] すべての I/O・RPC 関数が第 1 引数に `ctx context.Context` を受け取っている。
- [ ] `context.Context` フィールドを持つ構造体がゼロである。
- [ ] すべての `context.WithTimeout`/`WithCancel`/`WithDeadline` の直後に `defer cancel()` がある。
- [ ] `context.Value` が非公開の構造体キーを使い、リクエストスコープのメタデータのみを保持している。
- [ ] `python3 scripts/check_ctx.py <dir>` を実行し、構造体への `ctx` 格納を機械的に検出している。

## リファレンス

- [Context Propagation and Detachment](references/context-rules.md)
- [Mechanical Checker](scripts/check_ctx.py)

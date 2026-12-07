---
name: go-concurrency
description: Go の並行処理ルール（D9）を適用する：チャネルバッファサイズ 0 または 1、WaitGroup ファンアウトより errgroup.WithContext + SetLimit、ゴルーチン寿命の明文化、ゼロ値利用・非コピー・非埋め込みミューテックス、型付きアトミック、testing/synctest の指針。ゴルーチン起動、ワーカー実装、共有状態の同期時に使用する。コンテキスト伝播には使用しない（go-context を参照）。テスト構造全般には使用しない（go-testing を参照）。
---

# Go 並行処理

ベースライン: **Go 1.25+**。ハウス決定 **D9**: チャネルサイズは `0` または `1`、標準で `errgroup` を使用し、停止手段のないゴルーチンを起動しない。

## ルール

### 1. チャネルのバッファサイズは `0` または `1` に保つ
バッファなし（`make(chan T)`）またはサイズ 1（`make(chan T, 1)`）のチャネルを使用する。2 以上のサイズには、正確な上限の根拠を示すコメントを宣言箇所に記述する。
*理由:* 根拠のないバッファサイズは背圧のバグを隠し、デッドロックを防ぐのではなく遅延させるだけであるためである。

```go
// Size 1 lets the sender exit without blocking if the receiver already timed out.
done := make(chan error, 1)
```

### 2. 制限付き並行処理には `errgroup.WithContext` + `SetLimit` を使用する
ファンアウト／ファンイン処理では、手書きの `sync.WaitGroup` + セマフォチャネルではなく `golang.org/x/sync/errgroup` と `g.SetLimit(n)` を優先する。
*理由:* `errgroup` は最初のエラーを伝播し、コンテキスト経由で兄弟タスクをキャンセルし、並行数を簡潔に制限できるためである。

```go
func ProcessUploads(ctx context.Context, ids []string, fn func(context.Context, string) error) error {
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(8)
	for _, id := range ids {
		g.Go(func() error {
			return fn(gctx, id)
		})
	}
	return g.Wait()
}
```

### 3. 停止方法を明文化せずにゴルーチンを起動しない
すべての `go func()` は `ctx.Done()` のクローズまたは明示的な `stop`/`close` シグナルで終了でき、呼び出し側が終了を待機できなければならない。
*理由:* 起動しっぱなしのゴルーチンはシャットダウン時にメモリ、DB 接続、ファイルディスクリプタをリークさせるためである。

```go
// Start runs the worker until ctx is cancelled; callers wait on the returned channel.
func StartWorker(ctx context.Context, jobs <-chan string) <-chan struct{} {
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		for {
			select {
			case <-ctx.Done():
				return
			case job, ok := <-jobs:
				if !ok {
					return
				}
				_ = job
			}
		}
	}()
	return stopped
}
```

### 4. `sync.Mutex` はゼロ値で利用可能・非コピー・非埋め込みにする
エクスポートされた構造体に `sync.Mutex` や `sync.RWMutex` を埋め込んではならない（`Lock`/`Unlock` が公開 API に露出する）。また、初回使用後にミューテックスを含む構造体を値コピーしてはならない。
*理由:* ロック済みミューテックスのコピーは同期状態を破壊し、埋め込みは内部のロック不変条件を外部へ漏洩させるためである。

```go
type Cache struct {
	mu    sync.Mutex // Zero value is ready to use.
	items map[string]string
}
```

### 5. 型付きアトミック（`atomic.Bool`, `atomic.Int64`）と `testing/synctest` を使用する
単純なフラグやカウンタには `atomic.LoadInt64(&x)` ではなく型付きラッパ（`atomic.Bool`, `atomic.Int64`, `atomic.Pointer[T]`）を使用し、並行タイミングの決定論的テストには `testing/synctest`（Go 1.25+）を使用する。
*理由:* 型付きアトミックはアライメントや非アトミックアクセスのバグを防ぎ、`synctest` は不安定な `time.Sleep` テストを排除するためである。

```go
var ready atomic.Bool
ready.Store(true)
```

## チェックリスト

- [ ] すべてのチャネルがサイズ `0` または `1`、あるいは上限根拠コメント付きである。
- [ ] 制限付きファンアウトに `errgroup.WithContext` + `SetLimit` を使用している。
- [ ] すべてのゴルーチンに `ctx.Done()` / チャネルクローズによる終了経路と待機手段がある。
- [ ] エクスポート構造体が `sync.Mutex` / `sync.RWMutex` を埋め込んでいない。
- [ ] 並行テストが `time.Sleep` を避けている（Go 1.25+ では `testing/synctest` を優先）。

## リファレンス

- [Goroutine Lifetimes and synctest](references/concurrency-patterns.md)

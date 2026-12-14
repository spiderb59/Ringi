---
name: go-interfaces-and-design
description: Go のインターフェースと設計ルール（D8, D10）を適用する：利用側の小さなインターフェース（1〜2 メソッド）、インターフェースを受け取り具象型を返す、手動コンストラクタ注入（Wire/dig/fx/グローバル/init 禁止）、Functional Options パターンの基準、埋め込みルール、安易な依存より小さなコピー。パッケージ・コンストラクタ・インターフェース設計時に使用する。ディレクトリ構成には使用しない（go-project-layout を参照）。エラー型には使用しない（go-error-handling を参照）。
---

# Go インターフェースと設計

ベースライン: **Go 1.25+**。ハウス決定 **D8**（手動依存性注入）および **D10**（利用側インターフェース）。

## ルール

### 1. 小さなインターフェース（`1`〜`2` メソッド）を利用側で定義する
提供側パッケージにミラーインターフェースを作るのではなく、それを *利用する* パッケージ内で、呼び出し側が実際に使うメソッドだけを定義する。
*理由:* 利用側インターフェースは循環インポートをなくし、肥大なモックスタブを防ぎ、具象実装との結合を疎に保つためである。

```go
package checkout

import "context"

type OrderFinder interface {
	FindByID(ctx context.Context, id string) (Order, error)
}
```

### 2. インターフェースを受け取り、具象型を返す
ポリモーフィズムやテストが必要な場合、関数・コンストラクタの引数には狭いインターフェースを取る。戻り値は具象構造体またはポインタ（`*Service`）を返す。
*理由:* 具象型を返すことで、呼び出し側は型アサーションなしで全フィールド・メソッドにアクセスでき、メソッド追加時の破壊的変更も防げるためである。

```go
func NewService(finder OrderFinder) *Service {
	return &Service{finder: finder}
}
```

### 3. `main` で手動コンストラクタ注入により依存関係を配線する
依存関係は `New...(...)` コンストラクタで明示的に渡す。`google/wire`, `uber-go/dig`, `uber-go/fx`、パッケージグローバル変数、`init()` による配線は使用しない。
*理由:* 明示的なコンストラクタ呼び出しはコンパイル時チェックが効き、上から下へ読みやすく、リフレクションやコード生成が不要なためである。

```go
func buildApp(pool *pgxpool.Pool) *Service {
	store := NewOrderStore(pool)
	return NewService(store)
}
```

### 4. Functional Options パターンは任意設定が 3 つ以上ある場合のみ使う
引数が 1〜2 個なら直接引数または小さな `Config` 構造体を使い、拡張可能な任意上書きが必要な場合のみ `type Option func(*Client)` を導入する。
*理由:* Functional Options パターンはボイラープレートと間接層を増やすため、任意設定が多い場合にのみ見合うためである。

```go
type Option func(*Client)

func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.timeout = d }
}
```

### 5. 埋め込みは真の「is-a」委譲に限定し、タイプ数削減のためだけに公開構造体へ埋め込まない
埋め込み型の全メソッドを公開 API へ昇格させたくない場合は明示的な転送メソッドを書き、重い依存を取り込むくらいなら小さなコピーを選ぶ。
*理由:* 構造体の埋め込みはすべてのエクスポートメソッドを昇格させるため、内部ロックや意図しない API が漏洩するおそれがあるためである。

```go
type InstrumentedStore struct {
	inner *OrderStore // Explicit field, not embedded.
}

func (s *InstrumentedStore) FindByID(ctx context.Context, id string) (Order, error) {
	return s.inner.FindByID(ctx, id)
}
```

### 6. 型アサーションは comma-ok を使い、型 switch の `default` を明示的に処理する
常に `v, ok := x.(T)` を使用する（パニックし得る裸のアサーション `x.(T)` には不変条件を証明するコメントが必須）。ドメイン型には `any` + 型 switch ではなくメソッド付きインターフェースや明確な具象型を優先し、型 switch はデコーダや `fmt` 風フォーマットなど真に開いた集合に限定して `default` を必ず明示的に処理する。
*理由:* 裸のアサーションは想定外の具象型でパニックを起こし、`any` + 型 switch はドメイン型に対するコンパイル時のメソッド検証を回避してしまうためである。

```go
func formatValue(v any) (string, error) {
	switch x := v.(type) {
	case string:
		return x, nil
	case fmt.Stringer:
		return x.String(), nil
	default:
		return "", fmt.Errorf("unsupported value type %T", v)
	}
}
```

### 7. ジェネリクスは必要な場合のみ採用する — 具象型が第 1、インターフェースが第 2、型パラメータは最後
型パラメータは、同一ロジックが真に複数型へ跨がりインターフェースでは表現できない場合（型付きスライス／マップ、結果コンテナ）にのみ使用する。制約は単純（`comparable` や小さなローカルインターフェース）に保ち、制約階層を作らず、実体化が 1 つしかなければ型パラメータを削除する。
*理由:* 早すぎるジェネリクスは再利用性を生まず、制約のボイラープレートでシグネチャを難読化するだけであるためである。

```go
func IndexBy[T any, K comparable](items []T, key func(T) K) map[K]T {
	out := make(map[K]T, len(items))
	for _, it := range items {
		out[key(it)] = it
	}
	return out
}
```

## チェックリスト

- [ ] インターフェースが `1`〜`2` メソッドで、利用側パッケージに定義されている。
- [ ] コンストラクタがインターフェースではなく具象型（`*Service`）を返している。
- [ ] `init()`、グローバルシングルトン、DI コンテナ（`wire`/`dig`/`fx`）がゼロである。
- [ ] Functional Options パターンが 3 つ以上の任意設定がある場合にのみ使われている。
- [ ] 公開構造体が不要なメソッドを漏洩させるヘルパー型を埋め込んでいない。
- [ ] 型アサーションが comma-ok（`v, ok := x.(T)`）を使い、型 switch が `default` を明示的に処理している。
- [ ] ジェネリクスは具象型とインターフェースで表現できない場合に限り、単純な制約と 2 つ以上の実体化があるときのみ使われている。

## リファレンス

- [Interface Design and Dependency Boundaries](references/design-principles.md)

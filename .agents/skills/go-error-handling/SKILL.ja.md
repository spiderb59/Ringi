---
name: go-error-handling
description: 標準ライブラリのみを用いた Go のエラーハンドリング（D5）を適用する：%w と %v の使い分け、センチネル Err / Error 型、errors.Is/As/Join、1回処理原則（ログ出力と return の併用禁止）、型付き nil の罠、panic の境界。エラー設計やレビュー時に使用する。ログ出力形式には使用しない（go-logging を参照）。HTTP エラー変換には使用しない（go-echo を参照）。
---

# Go エラーハンドリング

ベースライン: **Go 1.25+**。ハウス決定 **D5**: 標準ライブラリの `errors` と `fmt.Errorf` のみを使用し、サードパーティ製エラーライブラリは使用しない。

## ルール

### 1. エラーは 1 回だけ処理する — ログ出力と return を併用しない
エラーを処理する（ログ出力・フォールバック・境界での変換）か、ラップして呼び出し元に返すかのどちらか一方のみを行い、両方を行ってはならない。
*理由:* 各層でログを出すと重複ノイズが発生し、真の発生箇所が分かりにくくなるためである。

```go
func loadOrder(ctx context.Context, id string) (Order, error) {
	o, err := store.Find(ctx, id)
	if err != nil {
		return Order{}, fmt.Errorf("load order %s: %w", id, err)
	}
	return o, nil
}
```

### 2. 内部では `%w`、信頼境界では `%v` を使用する
同一モジュール内の呼び出し元が原因を判定（`errors.Is`/`errors.As`）する場合は `%w` でラップし、外部 API や権限境界を越える場合は `%v` に切り替える。
*理由:* 信頼境界を越えて `%w` を公開すると、内部エラー型が公開 API の一部として漏洩するためである。

```go
// Internal store boundary: preserve cause for errors.Is.
return fmt.Errorf("insert order: %w", err)
// Public RPC/HTTP boundary message: redact internal chain.
return fmt.Errorf("order unavailable: %v", err)
```

### 3. センチネルは `Err...`、カスタム型は `...Error` と命名する
固定条件には `var ErrNotFound = errors.New(...)`、呼び出し元が `errors.As` で構造化フィールドを参照する必要がある場合は `type ValidationError struct{...}` を使用する。
*理由:* 予測可能な命名により、呼び出し側が `errors.Is` や `errors.As` でイディオマティックに判定できるためである。

```go
var ErrNotFound = errors.New("order not found")

type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Msg)
}
```

### 4. エラー文字列は小文字で始め、末尾の句読点を付けない
`"Open config: permission denied."` ではなく `"open config: permission denied"` と記述する。
*理由:* エラーはラップされて長い文（`"start server: open config: permission denied"`）に連結されるためである。

```go
if id == "" {
	return errors.New("order id must not be empty")
}
```

### 5. 独立した複数エラーには `errors.Join` を使い、型付き nil を返さない
独立したクリーンアップやバッチ処理のエラーは `errors.Join(err1, err2)` で結合する。正常時は型付き `(*MyError)(nil)` ではなく、必ず型なしの `nil` を返す。
*理由:* `error` インターフェースに包まれた型付き `nil` は非 nil（`err != nil` が `true`）になるためである。

```go
func validate(id string) error {
	if id == "" {
		return &ValidationError{Field: "id", Msg: "required"}
	}
	return nil // Never return var err *ValidationError = nil.
}
```

### 6. `panic` は本当に回復不能なプログラマのバグに限定する
不正入力・ネットワークタイムアウト・行未検出などの想定内エラーに `panic` を使ってはならない。不変条件違反や起動時の `Must...` ヘルパーにのみ使用する。
*理由:* Go の通常制御フローは明示的な `error` 値によって回復とクリーンアップを行うためである。

```go
func MustParseTemplate(s string) string {
	if s == "" {
		panic("template must not be empty")
	}
	return s
}
```

## チェックリスト

- [ ] エラーをログ出力しつつ return している関数がない。
- [ ] 呼び出し側が判定する場合のみ `%w` を使い、外部境界では `%v` を使っている。
- [ ] エラー文字列が小文字で始まり、末尾にピリオドがない。
- [ ] `error` として型付き nil ポインタではなく型なし `nil` を返している。
- [ ] リクエスト処理やドメイン制御フローに `panic` が含まれていない。

## リファレンス

- [Error Decision Tree and Pitfalls](references/error-patterns.md)

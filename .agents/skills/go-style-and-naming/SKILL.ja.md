---
name: go-style-and-naming
description: Go 1.25+ のフォーマット、MixedCaps 命名、頭字語、レシーバ名、パッケージ名、およびドキュメントコメントを Google Go Style Guide と Code Review Comments に基づき適用する。Go コード、識別子、コメントの作成・レビュー・リファクタリング時に使用する。エラー文字列・型には使用しない（go-error-handling を参照）。ディレクトリ構成には使用しない（go-project-layout を参照）。リンター設定には使用しない（go-quality-gates を参照）。
---

# Go スタイルと命名規則

ベースライン: **Go 1.25+**。フォーマットと命名は Google Go Style Guide および Go Code Review Comments に準拠する。

## ルール

### 1. すべてのファイルに `gofmt` と `goimports` を適用する
未フォーマットの Go コードや手動で並べ替えたインポートグループをコミットしてはならない。
*理由:* コードレビューでのフォーマット差分をなくし、エディタ間でインポート順序を一貫させるためである。

```go
package order

import (
	"context"
	"fmt"

	"github.com/example/order-service/internal/store"
)
```

### 2. `MixedCaps` と一貫した頭字語を使用する
`MixedCaps` または `mixedCaps` を使用し（`snake_case` は禁止）、頭字語（`ID`, `URL`, `HTTP`, `SQL`, `JSON`）はすべて大文字またはすべて小文字で統一する（`userID`, `UserID`, `httpClient`, `HTTPClient`）。
*理由:* Go 標準ライブラリと表記を揃え、`Id` と `ID` の混在を防ぐためである。

```go
type OrderClient struct {
	baseURL string
	httpDo  func() error
}

func (c *OrderClient) FetchOrderByID(ctx context.Context, orderID string) error {
	return nil
}
```

### 3. レシーバ名は 1〜2 文字の小文字で全メソッド統一する
型名の短い略称（`Order` なら `o`、`Client` なら `c`）を選び、すべてのメソッドで同じ名前を使う。`this` や `self` は使用しない。
*理由:* メソッド本体を簡潔に保ち、値レシーバとポインタレシーバの一貫性を明確にするためである。

```go
type Order struct {
	ID string
}

func (o *Order) Validate() error { return nil }
func (o *Order) Summary() string { return o.ID }
```

### 4. パッケージ名は短く・単数形・小文字・アンダースコアなしにする
パッケージには提供する機能を表す名前（`order`, `auth`, `retry`）を付け、汎用的な名前（`util`, `common`, `helpers`, `models`）を避ける。エクスポート識別子にはパッケージ名を重複させない（`order.OrderService` ではなく `order.Service`）。
*理由:* 呼び出し側の冗長な重複を避け、無関係なコードが集まる汎用パッケージの肥大化を防ぐためである。

```go
// Package order models customer orders and state transitions.
package order

type Service struct{} // Callers write order.Service, not order.OrderService.
```

### 5. ドキュメントコメントは識別子名で始まる完全な文で書く
エクスポートされたすべての型・関数・定数・パッケージコメントは正確な識別子名から書き始め、ピリオドで終える。パッケージコメント `// Package <name> ...` は 1 パッケージにつき 1 ファイルに記述する。
*理由:* `pkgsite` や `go doc` が最初の文を要約行として索引化するためである。

```go
// CalculateTotal returns the sum of line items in minor currency units.
func CalculateTotal(items []int64) int64 {
	var sum int64
	for _, v := range items {
		sum += v
	}
	return sum
}
```

### 6. 閉じた集合（列挙値）は型付き文字列定数と `Valid() bool` で表現する
Go には `enum` キーワードがない。コード出荷時のみ変化する閉じた集合（階層ティア、権限コード、ステータス値）は、プレフィックス付き定数と `Valid() bool` メソッドを持つ型付き `string` として定義し、DB 保存・JSON 送信・ログ出力される値には `iota` 整数より文字列定数を優先する。管理者が実行時に変更できる集合（部署、ロール）は列挙値ではなくテーブル上のデータとして扱い、DB の `CHECK` 制約・Go 型付き定数・OpenAPI `enum` の 3 者を同期させる。
*理由:* 文字列定数はログ・JSON・SQL 上で自己記述的であり、脆い `iota` 番号ずれを防げるためである。

```go
type Tier string

const (
	TierEmployee       Tier = "employee"
	TierManager        Tier = "manager"
	TierDepartmentHead Tier = "department_head"
)

func (t Tier) Valid() bool {
	switch t {
	case TierEmployee, TierManager, TierDepartmentHead:
		return true
	default:
		return false
	}
}
```

### 7. ブランク識別子 `_` は意図的な破棄・インターフェース検証・副作用インポートに限定する
`_` は意図的な戻り値破棄、コンパイル時のインターフェース実装検証（`var _ Iface = (*T)(nil)`）、副作用のみのインポートに限定する。安全な理由をコメントで明記しない限り、`error` を `_` に捨ててはならない。
*理由:* 無言の `_ = fn()` によるエラー握りつぶしは、本番障害が起きるまで失敗を隠蔽するためである。

```go
var _ io.Reader = (*OrderReader)(nil) // Compile-time interface check.

_, err := fmt.Fprintln(w, "ok")
if err != nil {
	return err
}
```

## チェックリスト

- [ ] `gofmt -s -w .` と `goimports` の差分がゼロである。
- [ ] Go 識別子に `snake_case` がなく、頭字語の大文字・小文字が統一されている。
- [ ] 同一型のすべてのメソッドが同じ 1〜2 文字のレシーバ名を使用している。
- [ ] エクスポートされた識別子がパッケージ名と重複していない。
- [ ] エクスポートされたすべての識別子に識別子名で始まるドキュメントコメントがある。
- [ ] 閉じた集合が型付き `string` + `Valid() bool` を使い（DB/JSON/ログに `iota` 不使用、実行時変更対象はテーブル）、DB `CHECK` と OpenAPI `enum` に一致している。
- [ ] コメントなしの `_` によるエラー破棄がなく、インターフェース検証に `var _ Iface = (*T)(nil)` を使っている。

## リファレンス

- [Naming, Initialisms, and Doc Comments](references/naming-and-comments.md)

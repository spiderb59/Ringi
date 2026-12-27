---
name: go-interfaces-and-design
description: Go のインターフェースと設計ルール（D8, D10）を適用する：利用側が呼ぶメソッドで決まる小さなインターフェース（通常 1〜2 メソッド）、ハンドラとサービスの分離（ハンドラは解析・呼び出し・応答のみ、オーケストレーションは具象ドメインサービス）、インターフェースを受け取り具象型を返す、手動コンストラクタ注入（Wire/dig/fx/グローバル/init 禁止）、Functional Options パターンの基準、埋め込みルール、安易な依存より小さなコピー。パッケージ・コンストラクタ・インターフェース設計時に使用する。ディレクトリ構成には使用しない（go-project-layout を参照）。エラー型には使用しない（go-error-handling を参照）。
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

### 8. ハンドラは解析・呼び出し・応答に徹し、オーケストレーションは具象ドメインサービスに置く
トランスポートのハンドラ（HTTP、gRPC、CLI）は、トランスポートとドメインの相互変換のみを行う。入力のデコードと検証、ドメイン呼び出し、結果やエラーのレスポンスへの変換である。操作が複数のドメインステップや副作用（検証、チャレンジ発行、メール送信、監査）を持つ場合は、その手順をドメインパッケージ内の素の具象型（`auth.Service`）に置いて 1 回だけ呼ぶ。ドメイン呼び出しが 1 つだけのハンドラにサービスは不要である。ハンドラは、呼び出す 1〜2 個のサービスメソッド用に、利用側の狭いインターフェースを受け取ってよい。禁止: `services/` 層、またはサービス全体のメソッド集合を再宣言するインターフェース。許可: ハンドラのパッケージ内で宣言する、呼び出すメソッドだけの 1〜2 メソッドのインターフェース（`go-project-layout` ルール 4、ルール 5 を参照）。
*理由:* オーケストレーションするハンドラはすべての依存を必要とするため、23 メソッドのインターフェースや 900 行のハンドラファイルが生まれるためである。

```go
// Wrong: the handler holds store, mailer, and audit, and orchestrates inline.
type badHandler struct {
	store  AccountStore
	mailer Mailer
	audit  AuditLog
}

func (h *badHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	acct, err := h.store.Verify(ctx, r.FormValue("email"), r.FormValue("code")) // verify
	err = h.store.IssueChallenge(ctx, acct.ID)                                  // challenge (per-step err checks elided)
	err = h.mailer.Send(ctx, acct.Email, "code")                                // mail
	err = h.audit.Record(ctx, "login", acct.ID)                                 // audit
	http.SetCookie(w, &http.Cookie{Name: "session", Value: acct.ID})            // cookie
	if err != nil {
		writeError(w, err)
	}
}

// Right: the handler holds one narrow consumer-side interface (a 1-method
// interface declared here, satisfied by *auth.Service) and only translates.
// Holding *auth.Service directly is equally valid.
type loginer interface {
	Login(ctx context.Context, email, code string) (auth.Result, error)
}

type Handler struct{ auth loginer }

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	res, err := h.auth.Login(r.Context(), req.Email, req.Code)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toLoginResponse(res))
}
```

### 9. インターフェースの大きさは利用側が実際に呼ぶメソッドで決める
ルール 1 の拡張。判定基準: テスト対象コード用のフェイクが、そのコードが呼ばないメソッドまで実装させられてはならない。メソッド数の多さはこの基準が破られている症状であり、ルールそのものではない。ルール 8 の後は永続化の利用側はドメインサービスとなるため、ストア用インターフェースはドメインパッケージに定義し、`store` が暗黙的に実装する。`LoginStore` のようなインターフェースをトランスポートパッケージに定義しない。`D10`（`1`〜`2` メソッド）は引き続き目標であり、サービスが本当に多くを必要とする場合は、1 つのインターフェースを肥大化させず関心事（ログイン、OTP、パスキー、セッション）で分割する。読み取り・書き込みの分割は、どの利用側も両方を必要とするペアを生むが、関心事による分割は実際の使われ方に一致する。
*理由:* 利用側に合わせたインターフェースはフェイクを小さく保ち、インターフェースの肥大化は利用側が多くを抱えすぎていることを示すためである。

```go
package auth

// Defined where consumed; the store package satisfies these implicitly.
type AccountFinder interface {
	FindByEmail(ctx context.Context, email string) (Account, error)
}

type AuditRecorder interface {
	Record(ctx context.Context, e Event) error
}

type Service struct {
	accounts AccountFinder
	audit    AuditRecorder
}
```

## チェックリスト

- [ ] インターフェースは小さく（通常 1〜2 メソッド）、利用側が実際に呼ぶメソッドで大きさが決まっている。フェイクは、テスト対象コードが呼ばないメソッドを実装しなくてよい。
- [ ] コンストラクタがインターフェースではなく具象型（`*Service`）を返している。
- [ ] `init()`、グローバルシングルトン、DI コンテナ（`wire`/`dig`/`fx`）がゼロである。
- [ ] Functional Options パターンが 3 つ以上の任意設定がある場合にのみ使われている。
- [ ] 公開構造体が不要なメソッドを漏洩させるヘルパー型を埋め込んでいない。
- [ ] 型アサーションが comma-ok（`v, ok := x.(T)`）を使い、型 switch が `default` を明示的に処理している。
- [ ] ジェネリクスは具象型とインターフェースで表現できない場合に限り、単純な制約と 2 つ以上の実体化があるときのみ使われている。
- [ ] ハンドラは解析・ドメイン呼び出し 1 回・応答に徹し、複数ステップのオーケストレーションは具象ドメインサービスにある（`services/` 層なし）。
- [ ] どの利用側のフェイクも、その利用側が呼ぶメソッドだけを実装すればよく、ストア用インターフェースはトランスポートではなくドメインパッケージにある。

## リファレンス

- [Interface Design and Dependency Boundaries](references/design-principles.md)

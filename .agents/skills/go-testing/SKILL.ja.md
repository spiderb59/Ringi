---
name: go-testing
description: 標準ライブラリの Go テスト規約（D7）を適用する：t.Run サブテストによるテーブル駆動テスト、差分比較に google/go-cmp（testify は非デフォルト）、テスト命名、t.Helper()、ベンチマーク、ファジング、testing/synctest、および診断情報としてのカバレッジ（80% ルール不採用）。単体テスト・ベンチマーク・ファズターゲット作成時に使用する。Postgres/testcontainers 結合テストには使用しない（go-postgres-testing を参照）。リンター/CI ゲートには使用しない（go-quality-gates を参照）。
---

# Go テスト

ベースライン: **Go 1.25+**。ハウス決定 **D7**: 標準ライブラリ `testing` + テーブル駆動サブテスト + `google/go-cmp` をデフォルトとする。

## ルール

### 1. 標準形として `t.Run` サブテストによるテーブル駆動テストを使う
名前付きテストケースのスライス（またはマップ）を定義し、`t.Run(tc.name, func(t *testing.T) { ... })` で実行する。構造体・スライスの差分には `github.com/google/go-cmp/cmp` の `cmp.Diff(want, got)` を使用する（すでに `testify` を標準採用しているチームはそのまま維持してよい）。
*理由:* テーブル駆動サブテストにより 1 行でケースを追加でき、`-run TestFoo/case_name` で個別実行し、明確な構造差分を確認できるためである。

```go
func TestCalculateTotal(t *testing.T) {
	cases := []struct {
		name  string
		items []int64
		want  int64
	}{
		{name: "empty", items: nil, want: 0},
		{name: "two_items", items: []int64{100, 250}, want: 350},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CalculateTotal(tc.items)
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Fatalf("CalculateTotal() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
```

### 2. テスト名は `Test<Symbol>_<Scenario>` とし、ヘルパーには `t.Helper()` を付ける
すべてのテストヘルパーの先頭行で `t.Helper()` を呼び、一時ファイルの片付けには手動削除ではなく `t.TempDir()` / `t.Cleanup()` を使用する。
*理由:* `t.Helper()` により、失敗時の行番号がヘルパー内部ではなく呼び出し元のテスト行を指すためである。

```go
func mustLoadFixture(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	return b
}
```

### 3. パーサには `Fuzz...` ターゲット、ホットパスには `b.Loop()` ベンチマークを追加する
信頼できないバイト列や文字列を解析する関数には `testing.F` を使い、ベンチマークでは `for i := 0; i < b.N; i++` ではなく `for b.Loop()`（Go 1.24+）を優先する（Go 1.24 未満をサポートする場合のみ `b.N` にフォールバックする）。
*理由:* ファジングは境界ケースのパニックを検出し、`b.Loop()` はコンパイラの不要コード削除やタイマー設定ミスを防ぐためである。

```go
func BenchmarkParseID(b *testing.B) {
	for b.Loop() {
		_, _ = ParseID("ord_123456")
	}
}
```

### 4. コードカバレッジは数値目標ではなく診断情報として扱う
任意のカバー率閾値（80% 以上など）を強制してはならない。`go test -coverprofile` を確認し、重要な分岐やエラー経路の未テスト箇所を発見するために用いる。
*理由:* パーセンテージの強制は、バグを検出しない形式的なゲッターテストを増やすだけになりやすいためである。

### 5. CI で `-race` を実行し、並行コードには `goleak` / `testing/synctest` を使う
常に `go test -race ./...` を実行する。バックグラウンドゴルーチンを起動するパッケージでは `TestMain` に `go.uber.org/goleak` を組み込み、時間依存の並行テストには `testing/synctest`（Go 1.25+）を使用する。
*理由:* データ競合やゴルーチンリークはシングルスレッドの単体テストでは表面化しにくいためである。

## チェックリスト

- [ ] 複数ケースのテストがテーブル駆動 `t.Run` サブテストを使っている。
- [ ] 差分比較に `(-want +got)` 形式の `cmp.Diff(want, got)` を使っている。
- [ ] すべてのテストヘルパーが先頭で `t.Helper()` を呼んでいる。
- [ ] パーサやデコーダに `Fuzz...` ターゲットがある。
- [ ] `go test -race ./...` がデータ競合なしで通る。

## リファレンス

- [Testing Patterns, Fuzzing, and Coverage Philosophy](references/testing-patterns.md)

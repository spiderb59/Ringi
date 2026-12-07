---
name: go-testing
description: Enforces stdlib Go testing conventions (D7): table-driven tests with t.Run subtests, google/go-cmp for diffs (testify not default), test naming, t.Helper(), benchmarks, fuzzing, testing/synctest, and diagnostic coverage (no mandated 80% rule). Use when writing unit tests, benchmarks, or fuzz targets. Not for Postgres/testcontainers integration tests (see go-postgres-testing) or linter/CI gates (see go-quality-gates).
---

# Go Testing

Baseline: **Go 1.25+**. House decision **D7**: stdlib `testing` + table-driven subtests + `google/go-cmp` by default.

## Rules

### 1. Default to table-driven tests with `t.Run` subtests
Define a slice (or map) of named test cases and run each with `t.Run(tc.name, func(t *testing.T) { ... })`; use `cmp.Diff(want, got)` from `github.com/google/go-cmp/cmp` for struct/slice diffs (teams already standardized on `testify` may keep it).
*Why:* Table-driven subtests let you add cases in one line, run `-run TestFoo/case_name`, and read clear structural diffs.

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

### 2. Name tests `Test<Symbol>_<Scenario>` and mark helpers with `t.Helper()`
Call `t.Helper()` on the first line of every test helper and use `t.TempDir()` / `t.Cleanup()` instead of manual temp-file teardown.
*Why:* `t.Helper()` makes failure output point to the calling test line rather than inside the helper.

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

### 3. Add `Fuzz...` targets for parsers and `b.Loop()` benchmarks for hot paths
Use `testing.F` for any function parsing untrusted bytes/strings, and prefer `for b.Loop()` (Go 1.24+) in benchmarks instead of `for i := 0; i < b.N; i++` (fall back to `b.N` only when supporting Go < 1.24).
*Why:* Fuzzing catches edge-case panics; `b.Loop()` prevents compiler dead-code elimination and timer setup mistakes.

```go
func BenchmarkParseID(b *testing.B) {
	for b.Loop() {
		_, _ = ParseID("ord_123456")
	}
}
```

### 4. Treat code coverage as diagnostic information, not a percentage gate
Never enforce an arbitrary coverage threshold (such as 80%); inspect `go test -coverprofile` to find untested branches and error paths that actually matter.
*Why:* Percentage mandates incentivize trivial getter tests that inflate numbers without catching real bugs.

### 5. Run `-race` in CI and use `goleak` / `testing/synctest` for concurrent code
Always run `go test -race ./...`; add `go.uber.org/goleak` in `TestMain` for packages spawning background goroutines, and `testing/synctest` (Go 1.25+) for time-dependent concurrency.
*Why:* Race conditions and leaked goroutines rarely surface in single-threaded unit runs.

## Checklist

- [ ] Multi-case tests use table-driven `t.Run` subtests.
- [ ] Diffs use `cmp.Diff(want, got)` with `(-want +got)` formatting.
- [ ] All test helpers call `t.Helper()` first.
- [ ] Parsers and decoders have `Fuzz...` targets.
- [ ] `go test -race ./...` passes without data races.

## References

- [Testing Patterns, Fuzzing, and Coverage Philosophy](references/testing-patterns.md)

---
name: go-concurrency
description: Enforces Go concurrency rules (D9): channel buffer sizes 0 or 1, errgroup.WithContext + SetLimit over WaitGroup fan-out, documented goroutine lifetimes, zero-value/non-copied/non-embedded mutexes, typed atomics, and testing/synctest pointers. Use when spawning goroutines, writing workers, or synchronizing shared state. Not for context propagation (see go-context) or test suite structure (see go-testing).
---

# Go Concurrency

Baseline: **Go 1.25+**. House decision **D9**: channel size `0` or `1`, `errgroup` by default, and no goroutine without a stop path.

## Rules

### 1. Keep channel buffer sizes at `0` or `1`
Use unbuffered (`make(chan T)`) or size-1 (`make(chan T, 1)`) channels; any buffer > 1 requires a written justification comment explaining the exact bound.
*Why:* Arbitrary buffer sizes mask backpressure bugs and delay deadlocks rather than preventing them.

```go
// Size 1 lets the sender exit without blocking if the receiver already timed out.
done := make(chan error, 1)
```

### 2. Use `errgroup.WithContext` + `SetLimit` for bounded concurrent work
Prefer `golang.org/x/sync/errgroup` with `g.SetLimit(n)` over hand-rolled `sync.WaitGroup` + semaphore channels for fan-out/fan-in tasks.
*Why:* `errgroup` propagates the first error, cancels sibling tasks via context, and caps concurrency cleanly.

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

### 3. Never start a goroutine without documenting how it stops
Every `go func()` must terminate when `ctx.Done()` closes or an explicit `stop`/`close` signal fires, and the caller must be able to wait for exit.
*Why:* Fire-and-forget goroutines leak memory, DB connections, and file descriptors across shutdowns.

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

### 4. Keep `sync.Mutex` zero-value usable, uncopied, and unembedded
Never embed `sync.Mutex` or `sync.RWMutex` in an exported struct (it exposes `Lock`/`Unlock` in the public API), and never copy a struct containing a mutex after first use.
*Why:* Copying a locked mutex corrupts synchronization state; embedding leaks internal locking invariants.

```go
type Cache struct {
	mu    sync.Mutex // Zero value is ready to use.
	items map[string]string
}
```

### 5. Use typed atomics (`atomic.Bool`, `atomic.Int64`) and `testing/synctest`
Prefer `sync/atomic` typed wrappers (`atomic.Bool`, `atomic.Int64`, `atomic.Pointer[T]`) over `atomic.LoadInt64(&x)` for simple counters/flags, and use `testing/synctest` (Go 1.25+) to test concurrent timing deterministically.
*Why:* Typed atomics prevent alignment and non-atomic access bugs; `synctest` eliminates flaky `time.Sleep` tests.

```go
var ready atomic.Bool
ready.Store(true)
```

## Checklist

- [ ] Every channel has size `0` or `1`, or a comment justifying a larger bound.
- [ ] Bounded fan-out uses `errgroup.WithContext` + `SetLimit`.
- [ ] Every goroutine has a `ctx.Done()` / channel-close exit path and wait mechanism.
- [ ] No exported struct embeds `sync.Mutex` or `sync.RWMutex`.
- [ ] Concurrency tests avoid `time.Sleep` (prefer `testing/synctest` on Go 1.25+).

## References

- [Goroutine Lifetimes and synctest](references/concurrency-patterns.md)

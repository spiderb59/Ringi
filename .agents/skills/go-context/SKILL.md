---
name: go-context
description: Enforces Go context.Context rules: ctx as first parameter of every I/O function, never stored in structs, never nil, cancellation/deadline propagation, and typed context.Value keys. Use when writing I/O functions, HTTP/DB boundaries, or background workers. Not for goroutine lifecycles or channels (see go-concurrency) or Echo request context extraction (see go-echo).
---

# Go Context

Baseline: **Go 1.25+**. `context.Context` carries cancellation, deadlines, and request-scoped metadata across API boundaries.

## Rules

### 1. Pass `ctx context.Context` as the first parameter of every I/O function
Put `ctx` first (`func Do(ctx context.Context, ...)`), never second, never optional, and never pass `nil` (use `context.Background()` at entrypoints or `context.TODO()` as a temporary placeholder).
*Why:* Consistent parameter order enables uniform cancellation propagation across every call chain.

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

### 2. Never store `context.Context` inside a struct
Pass `ctx` explicitly to each method that needs it rather than embedding it as a struct field (`type Service struct { ctx context.Context }`).
*Why:* Structs outlive individual requests; storing `ctx` binds long-lived objects to a stale or cancelled lifetime.

```go
type OrderService struct {
	store OrderStore
}

func (s *OrderService) Create(ctx context.Context, id string) error {
	return s.store.Insert(ctx, id)
}
```

### 3. Propagate deadlines and always `defer cancel()`
Create derived timeouts with `context.WithTimeout` (or `WithTimeoutCause` for clearer diagnostics) and immediately `defer cancel()`; use `context.WithoutCancel(ctx)` when post-request cleanup must survive client disconnect.
*Why:* Forgetting `cancel()` leaks the internal timer until the parent context expires.

```go
func queryWithTimeout(ctx context.Context, fn func(context.Context) error) error {
	qctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return fn(qctx)
}
```

### 4. Restrict `context.Value` to request-scoped metadata with unexported typed keys
Never pass required function parameters, loggers-as-service-locators, or DB handles via `context.Value`; define an unexported key type (`type ctxKey struct{}`) with typed getter/setter helpers.
*Why:* Unexported typed keys prevent cross-package key collisions and keep function signatures honest.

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

## Checklist

- [ ] Every I/O or RPC function takes `ctx context.Context` as parameter 1.
- [ ] Zero structs contain a `context.Context` field.
- [ ] Every `context.WithTimeout`/`WithCancel`/`WithDeadline` has an immediate `defer cancel()`.
- [ ] `context.Value` uses unexported struct keys and carries only request-scoped metadata.
- [ ] Run `python3 scripts/check_ctx.py <dir>` to catch stored `ctx` fields mechanically.

## References

- [Context Propagation and Detachment](references/context-rules.md)
- [Mechanical Checker](scripts/check_ctx.py)

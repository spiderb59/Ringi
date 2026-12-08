---
name: go-error-handling
description: Enforces stdlib-only Go error handling (D5): %w vs %v wrapping, sentinel Err/Error types, errors.Is/As/Join, handle-once rule (never log and return), typed-nil trap, and panic boundaries. Use when designing error returns, wrapping errors, or reviewing error handling. Not for logging format/attrs (see go-logging) or HTTP error mapping (see go-echo).
---

# Go Error Handling

Baseline: **Go 1.25+**. House decision **D5**: stdlib `errors` and `fmt.Errorf` only; no third-party error packages.

## Rules

### 1. Handle every error once — never log and return
Either handle the error (log, fallback, or translate at a boundary) OR wrap and return it to the caller; never do both.
*Why:* Logging at every layer produces duplicate noise and obscures the true failure site.

```go
func loadOrder(ctx context.Context, id string) (Order, error) {
	o, err := store.Find(ctx, id)
	if err != nil {
		return Order{}, fmt.Errorf("load order %s: %w", id, err)
	}
	return o, nil
}
```

### 2. Use `%w` internally and `%v` at trust boundaries
Wrap with `%w` when callers in your module may inspect the cause (`errors.Is`/`errors.As`); switch to `%v` when crossing an external API or privilege boundary.
*Why:* `%w` leaks internal error types as part of your API surface if exposed across trust boundaries.

```go
// Internal store boundary: preserve cause for errors.Is.
return fmt.Errorf("insert order: %w", err)
// Public RPC/HTTP boundary message: redact internal chain.
return fmt.Errorf("order unavailable: %v", err)
```

### 3. Name sentinels `Err...` and custom types `...Error`
Use `var ErrNotFound = errors.New(...)` for fixed conditions and `type ValidationError struct{...}` when callers need structured fields via `errors.As`.
*Why:* Predictable naming lets callers match errors idiomatically with `errors.Is` and `errors.As`.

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

### 4. Format error strings lowercase without trailing punctuation
Write `"open config: permission denied"`, not `"Open config: permission denied."`.
*Why:* Errors are frequently wrapped into longer sentences (`"start server: open config: permission denied"`).

```go
if id == "" {
	return errors.New("order id must not be empty")
}
```

### 5. Use `errors.Join` for independent failures and avoid typed-nil returns
Combine independent cleanup/batch errors with `errors.Join(err1, err2)`; always return an explicit untyped `nil` when no error occurred, never a typed `(*MyError)(nil)`.
*Why:* A typed `nil` wrapped in an `error` interface is non-nil (`err != nil` evaluates to `true`).

```go
func validate(id string) error {
	if id == "" {
		return &ValidationError{Field: "id", Msg: "required"}
	}
	return nil // Never return var err *ValidationError = nil.
}
```

### 6. Reserve `panic` for truly unrecoverable programmer bugs
Never use `panic` for expected runtime failures (bad input, network timeouts, missing rows); use it only for impossible invariant violations or `Must...` startup helpers.
*Why:* Normal control flow in Go relies on explicit `error` values so callers can recover and clean up.

```go
func MustParseTemplate(s string) string {
	if s == "" {
		panic("template must not be empty")
	}
	return s
}
```

## Checklist

- [ ] No function both logs an error and returns it.
- [ ] `%w` used only where callers should match; `%v` at external boundaries.
- [ ] Error strings start lowercase and have no trailing period.
- [ ] Functions return untyped `nil`, never a typed nil pointer as `error`.
- [ ] `panic` is absent from request/domain control flow.

## References

- [Error Decision Tree and Pitfalls](references/error-patterns.md)

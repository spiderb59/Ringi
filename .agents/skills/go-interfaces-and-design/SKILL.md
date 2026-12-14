---
name: go-interfaces-and-design
description: Enforces Go interface and API design rules (D8, D10): consumer-side small interfaces (1-2 methods), accept interfaces / return concrete types, manual constructor injection (no Wire/dig/fx/globals/init), functional options threshold, embedding rules, and copying over premature dependencies. Use when designing packages, constructors, or interfaces. Not for directory layout (see go-project-layout) or error types (see go-error-handling).
---

# Go Interfaces and Design

Baseline: **Go 1.25+**. House decisions **D8** (manual DI) and **D10** (consumer-side interfaces).

## Rules

### 1. Define small interfaces (`1`–`2` methods) on the consumer side
Declare an interface in the package that *uses* it, containing only the methods that caller actually invokes, rather than creating a mirror interface in the provider package.
*Why:* Consumer-side interfaces eliminate import cycles, prevent fat mock stubs, and keep concrete implementations decoupled.

```go
package checkout

import "context"

type OrderFinder interface {
	FindByID(ctx context.Context, id string) (Order, error)
}
```

### 2. Accept interfaces, return concrete types
Function and constructor parameters take narrow interfaces when polymorphism or testing is needed; constructors and functions return concrete structs or pointers (`*Service`).
*Why:* Returning concrete types lets callers access all fields/methods without type assertions or breaking changes when adding methods.

```go
func NewService(finder OrderFinder) *Service {
	return &Service{finder: finder}
}
```

### 3. Wire dependencies with manual constructor injection in `main`
Pass dependencies explicitly via `New...(...)` constructors; never use `google/wire`, `uber-go/dig`, `uber-go/fx`, package-level globals, or `init()` for wiring.
*Why:* Explicit constructor calls are compile-checked, readable top-to-bottom, and require zero reflection or codegen.

```go
func buildApp(pool *pgxpool.Pool) *Service {
	store := NewOrderStore(pool)
	return NewService(store)
}
```

### 4. Use functional options only when configuration has 3+ optional settings
For 1–2 parameters, use direct arguments or a small `Config` struct; introduce `type Option func(*Client)` only when callers need extensible optional overrides.
*Why:* Functional options add boilerplate and indirection that only pay off when optionality grows.

```go
type Option func(*Client)

func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.timeout = d }
}
```

### 5. Embed types only for true "is-a" delegation, never in exported structs just to save typing
Prefer explicit forwarding methods over embedding when you do not want every method of the embedded type promoted into your public API, and prefer a little copying over pulling in a heavy dependency.
*Why:* Struct embedding promotes all exported methods, which can accidentally leak internal locks, buffers, or breaking API changes.

```go
type InstrumentedStore struct {
	inner *OrderStore // Explicit field, not embedded.
}

func (s *InstrumentedStore) FindByID(ctx context.Context, id string) (Order, error) {
	return s.inner.FindByID(ctx, id)
}
```

### 6. Use comma-ok type assertions and explicit `default` branches in type switches
Always write `v, ok := x.(T)` (any bare assertion `x.(T)` that can panic needs a comment proving it cannot); prefer a typed design (interfaces with methods or distinct types) over `any` + type switch, reserving type switches for genuinely open sets (decoders, `fmt`-style formatting) and always handling `default` explicitly.
*Why:* Bare assertions crash on unexpected concrete types, and `any` + type switch bypasses compile-time method checks for domain types.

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

### 7. Introduce generics only when earned — concrete first, interface second, type parameter last
Use a type parameter only when identical logic genuinely spans multiple types and an interface cannot express it (typed slices/maps, result containers); keep constraints simple (`comparable` or a small local interface), never build a constraint hierarchy, and delete the type parameter if only one instantiation exists.
*Why:* Premature generics obscure signatures with constraint boilerplate without adding reuse.

```go
func IndexBy[T any, K comparable](items []T, key func(T) K) map[K]T {
	out := make(map[K]T, len(items))
	for _, it := range items {
		out[key(it)] = it
	}
	return out
}
```

## Checklist

- [ ] Interfaces are `1`–`2` methods and live in the consumer package.
- [ ] Constructors return concrete types (`*Service`), not interfaces.
- [ ] Zero `init()`, global singletons, or DI containers (`wire`/`dig`/`fx`).
- [ ] Functional options used only when 3+ optional knobs exist.
- [ ] Exported structs do not embed helper types that leak unwanted methods.
- [ ] Type assertions use comma-ok (`v, ok := x.(T)`) and type switches handle `default` explicitly.
- [ ] Generics are used only when concrete types and interfaces cannot express the abstraction, with simple constraints and 2+ instantiations.

## References

- [Interface Design and Dependency Boundaries](references/design-principles.md)

---
name: go-interfaces-and-design
description: Enforces Go interface and API design rules (D8, D10): consumer-side small interfaces sized by what the consumer calls (typically 1-2 methods), handler/service separation (handlers parse-call-respond, orchestration in a concrete domain service), accept interfaces / return concrete types, manual constructor injection (no Wire/dig/fx/globals/init), functional options threshold, embedding rules, and copying over premature dependencies. Use when designing packages, constructors, or interfaces. Not for directory layout (see go-project-layout) or error types (see go-error-handling).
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

### 8. Keep handlers to parse, call, respond; orchestration lives in a concrete domain service
A transport handler (HTTP, gRPC, CLI) only translates transport to domain and back: decode and validate input, make the domain call, map the result or error to a response. When an operation has more than one domain step or side effect (verify, issue a challenge, send mail, audit), put that sequence in a plain concrete type in the domain package (`auth.Service`) and call it once; a handler making a single domain call needs no service. The handler may take a narrow consumer-side interface for its one or two service calls. Banned: a services/ layer, or an interface that re-declares the whole service's method set. Allowed: a 1-2 method interface declared in the handler's package for the calls it makes (see `go-project-layout` Rule 4, Rule 5).
*Why:* A handler that orchestrates needs every dependency, which is how 23-method interfaces and 900-line handler files appear.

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

### 9. Size an interface by what its consumer actually calls
Extends Rule 1. The test: a fake for the code under test must not have to implement methods that code never calls. A large method count is a symptom of that test failing, not the rule. After Rule 8 the consumer of persistence is the domain service, so its store interfaces are defined in the domain package and `store` implements them implicitly; do not define `LoginStore`-style interfaces in the transport package. `D10` (`1`–`2` methods) stays the target; if a service truly needs more, split by concern (login, OTP, passkey, session) instead of growing one interface; reader/writer splits produce pairs every consumer needs together, while concern splits match actual use.
*Why:* Interfaces sized to the consumer keep fakes tiny and make a growing interface point at a consumer doing too much.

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

## Checklist

- [ ] Interfaces are small (typically 1-2 methods), sized by what the consumer actually calls; a fake must not implement methods the code under test never calls.
- [ ] Constructors return concrete types (`*Service`), not interfaces.
- [ ] Zero `init()`, global singletons, or DI containers (`wire`/`dig`/`fx`).
- [ ] Functional options used only when 3+ optional knobs exist.
- [ ] Exported structs do not embed helper types that leak unwanted methods.
- [ ] Type assertions use comma-ok (`v, ok := x.(T)`) and type switches handle `default` explicitly.
- [ ] Generics are used only when concrete types and interfaces cannot express the abstraction, with simple constraints and 2+ instantiations.
- [ ] Handlers parse, make one domain call, and respond; multi-step orchestration is in a concrete domain service (no `services/` layer).
- [ ] A fake for any consumer implements only methods that consumer calls; store interfaces live in the domain package, not transport.

## References

- [Interface Design and Dependency Boundaries](references/design-principles.md)

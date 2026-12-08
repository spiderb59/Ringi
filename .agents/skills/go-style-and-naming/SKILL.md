---
name: go-style-and-naming
description: Enforces Go 1.25+ formatting, MixedCaps naming, initialisms, receiver names, package naming, and doc comments per Google Go Style Guide and Code Review Comments. Use when writing, reviewing, or refactoring Go code, identifiers, or comments. Not for error strings/types (see go-error-handling), project directory layout (see go-project-layout), or linter setup (see go-quality-gates).
---

# Go Style and Naming

Baseline: **Go 1.25+**. Formatting and naming follow Google Go Style Guide and Go Code Review Comments.

## Rules

### 1. Run `gofmt` and `goimports` on every file
Never commit unformatted Go code or hand-sorted import groups.
*Why:* Eliminates formatting diffs in code review and keeps import grouping deterministic across editors.

```go
package order

import (
	"context"
	"fmt"

	"github.com/example/order-service/internal/store"
)
```

### 2. Use `MixedCaps` and consistent initialisms
Write `MixedCaps` or `mixedCaps` (never `snake_case`), and keep initialisms (`ID`, `URL`, `HTTP`, `SQL`, `JSON`) all-caps or all-lowercase (`userID`, `UserID`, `httpClient`, `HTTPClient`).
*Why:* Preserves casing consistency with the Go standard library and avoids mixed `Id`/`Url` identifiers.

```go
type OrderClient struct {
	baseURL string
	httpDo  func() error
}

func (c *OrderClient) FetchOrderByID(ctx context.Context, orderID string) error {
	return nil
}
```

### 3. Name receivers 1–2 lowercase letters consistently across all methods
Pick a short abbreviation of the type (`o` for `Order`, `c` for `Client`) and use it on every method; never name a receiver `this` or `self`.
*Why:* Keeps method bodies concise and signals value/pointer consistency at a glance.

```go
type Order struct {
	ID string
}

func (o *Order) Validate() error { return nil }
func (o *Order) Summary() string { return o.ID }
```

### 4. Keep package names short, singular, lowercase, without underscores
Name packages after what they provide (`order`, `auth`, `retry`), never generic nouns (`util`, `common`, `helpers`, `models`), and omit the package name from exported identifiers (`order.Service`, not `order.OrderService`).
*Why:* Avoids stutter at call sites and prevents catch-all utility packages from accumulating unrelated code.

```go
// Package order models customer orders and state transitions.
package order

type Service struct{} // Callers write order.Service, not order.OrderService.
```

### 5. Write doc comments as complete sentences starting with the identifier
Begin every exported type, function, constant, and package comment with its exact name, ending with a period; use `// Package <name> ...` on one file per package.
*Why:* `pkgsite` and `go doc` index the first sentence as the summary line.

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

## Checklist

- [ ] `gofmt -s -w .` and `goimports` produce zero diff.
- [ ] No `snake_case` Go identifiers; initialisms use uniform case (`ID`, `URL`, `HTTP`).
- [ ] Every method on a type uses the same 1–2 letter receiver name.
- [ ] Exported symbols do not stutter their package name.
- [ ] Every exported symbol has a doc comment starting with its exact name.

## References

- [Naming, Initialisms, and Doc Comments](references/naming-and-comments.md)

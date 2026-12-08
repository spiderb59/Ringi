---
name: go-project-layout
description: Enforces progressive Go module layout (D1): start flat, add internal/ for privacy, cmd/ only when a real binary exists, no pkg/ by default, main wires and libraries never import main. Use when scaffolding a Go module or organizing packages. Not for interface boundaries (see go-interfaces-and-design) or Docker build layout (see go-docker-delivery).
---

# Go Project Layout

Baseline: **Go 1.25+**. House decision **D1**: progressive layout per `go.dev/doc/modules/layout`; `golang-standards/project-layout` is never scaffolded.

## Rules

### 1. Start flat at the module root; add folders only as complexity earns them
Place `go.mod`, `main.go`, and domain files at the repository root for small tools/services; split into subpackages only when a boundary becomes unclear or files crowd.
*Why:* Premature directory trees create empty folders and import-cycle friction before boundaries are known.

```text
order-service/
├── go.mod
├── main.go
├── order.go
└── order_test.go
```

### 2. Put private application packages in `internal/` and omit `pkg/` by default
Move non-exported domain/store/http packages under `internal/` once a project grows beyond the root; do not create a `pkg/` directory by default.
*Why:* The Go compiler enforces `internal/` privacy; `pkg/` is a non-standard convention that adds nesting without compiler protection.

```text
order-service/
├── go.mod
├── cmd/api/main.go
├── internal/
│   ├── order/
│   ├── store/
│   └── httpapi/
└── migrations/
```

### 3. Add `cmd/<binary>/main.go` only when a real executable exists
Keep `main` thin: parse config, construct dependencies, start servers/workers, and handle signals; library packages under `internal/` must never depend on `cmd/` or `main`.
*Why:* Separating wiring (`cmd/`) from behaviour (`internal/`) makes packages testable without booting the process.

```go
// cmd/api/main.go
package main

import "os"

func main() {
	os.Exit(run())
}
```

### 4. Organize packages by domain capability, not technical layer stereotypes
Name packages `internal/order`, `internal/billing`, `internal/postgres` rather than `internal/models`, `internal/controllers`, `internal/utils`.
*Why:* Grouping by capability keeps cohesive types, SQL, and tests together instead of scattering one feature across five folders.

## Checklist

- [ ] No `pkg/`, `src/`, or `golang-standards/project-layout` boilerplate directories.
- [ ] `internal/` holds private service packages; `cmd/<bin>/` exists only for real binaries.
- [ ] `main` contains only wiring and lifecycle; domain logic lives in library packages.
- [ ] Packages are named by domain/capability, not `models`/`utils`/`common`.

## References

- [Addressing the project-layout Myth](references/layout-guide.md)

---
name: go-project-layout
description: Enforces progressive Go module layout (D1): start flat, add internal/ for privacy, cmd/ only when a real binary exists, no pkg/ by default, package dependency direction toward the domain, one concern per file, thin main (entry, dispatch, wiring), libraries never import main. Use when scaffolding a Go module or organizing packages. Not for interface boundaries (see go-interfaces-and-design) or Docker build layout (see go-docker-delivery).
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

### 5. One idea per package; dependencies point one way, toward the domain
Transport (`httpapi`) and persistence (`store`) import the domain package; the domain imports neither, adapters never import each other (`main` wires them), and import cycles are never worked around. Once code is split into packages (Rule 1 still decides *when*), this graph is the separation of concerns. How sqlc-generated types and database tags are kept out of the domain stays governed by `go-sqlc-workflow` Rule 4 and D2; this rule does not override them.
*Why:* A one-way graph lets you test the domain without HTTP or a database and makes cycles structurally impossible.

```text
httpapi ──▶ auth ◀── store      (auth = domain; imports neither)
   └──────── wired together only in cmd/api/main.go
```

### 6. One concern per file inside a package
Files are free in Go: use them as chapters (as `net/http` does with `server.go`, `client.go`, `cookie.go`). Interface definitions, DTOs, one handler flow each, and helpers do not share a file just because they were written together. Test: you can name the file's concern in one phrase without "and"; `_test.go` files follow the same rule. A file that keeps growing is a signal to re-run this test, never the principle itself.
*Why:* Reviewers and agents navigate by file name; a file per concern keeps diffs local and prevents grab-bag files.

```text
internal/httpapi/
├── routes.go            ├── auth_login.go      ├── auth_login_test.go
├── dto.go               ├── auth_otp.go        ├── auth_otp_test.go
└── errors.go            └── profile.go         └── profile_test.go
```

### 7. Keep `main` to entry, dispatch, wiring, and exit
Extends Rule 3: `main` parses arguments, dispatches subcommands, wires dependencies, and exits. Subcommand implementations (`serve.go`, `migrate.go`) and infrastructure setup (pool, migration runner) live in sibling files of `package main` or in internal packages; "main wires" means wiring only, not logic.
*Why:* A `main` that also holds subcommand bodies and setup code cannot be tested or read as a wiring diagram.

```go
func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	if len(args) == 0 {
		return 2
	}
	switch args[0] {
	case "serve":
		return serve(args[1:]) // serve.go
	case "migrate":
		return migrate(args[1:]) // migrate.go
	default:
		return 2
	}
}
```

## Checklist

- [ ] No `pkg/`, `src/`, or `golang-standards/project-layout` boilerplate directories.
- [ ] `internal/` holds private service packages; `cmd/<bin>/` exists only for real binaries.
- [ ] `main` contains only wiring and lifecycle; domain logic lives in library packages.
- [ ] Packages are named by domain/capability, not `models`/`utils`/`common`.
- [ ] The domain package imports neither transport nor persistence; adapters do not import each other.
- [ ] Every file (and `_test.go`) has a one-phrase concern without "and".
- [ ] `main.go` only dispatches and wires; subcommand bodies live in sibling files or internal packages.

## References

- [Addressing the project-layout Myth](references/layout-guide.md)

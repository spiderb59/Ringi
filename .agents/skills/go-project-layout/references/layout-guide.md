# Addressing the `project-layout` Myth

## Why `golang-standards/project-layout` Is Rejected

Despite its repository name, `golang-standards/project-layout` is **not** an official Go standard. The Go team's official guide (`go.dev/doc/modules/layout`) recommends starting as flat as possible and introducing `internal/` or `cmd/` only when multiple binaries or package privacy actually require them.

## Progressive Growth Path

1. **Single binary, small scope**: `go.mod` + `main.go` + domain `.go` files at root.
2. **Growing service**: Move private packages into `internal/<domain>/`; keep `cmd/<app>/main.go` when shipping a binary or multiple commands (`cmd/api`, `cmd/worker`).
3. **Reusable public library**: Exported packages live at the module root (or named subpackages like `retry/`), never hidden under `pkg/`.

## Sources

- `docs/decisions.md` (D1)
- Official Go Modules Layout (`go.dev/doc/modules/layout`)
- Google Go Style Guide: Best Practices (`google.github.io/styleguide/go/best-practices`)

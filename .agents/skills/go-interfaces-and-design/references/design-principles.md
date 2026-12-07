# Interface Design and Dependency Boundaries

## Why Consumer-Side Interfaces Work

In Go, interfaces are satisfied implicitly. Defining `OrderFinder` in `package checkout` means:

- `package store` does not import `package checkout` (zero dependency cycle).
- `checkout` tests can pass a 5-line stub implementing just `FindByID`.
- If `store.OrderStore` gains 10 new methods, `checkout` is unaffected.

## Design Pressure: Copying vs Dependency

"A little copying is better than a little dependency" (Go Proverb, rationale only): pulling a third-party library for a 10-line helper couples your release cycle, security surface, and `go.mod` to an external maintainer. Copy small pure helpers; import libraries for complex protocols or algorithms.

## Sources

- `docs/decisions.md` (D8, D10)
- Google Go Style Guide: Interfaces (`google.github.io/styleguide/go/decisions#interfaces`)
- Go Code Review Comments: Interfaces (`go.dev/wiki/CodeReviewComments#interfaces`)

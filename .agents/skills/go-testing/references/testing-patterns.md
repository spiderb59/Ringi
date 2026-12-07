# Testing Patterns, Fuzzing, and Coverage Philosophy

## Why No 80% Coverage Gate

Coverage measures which lines executed, not whether assertions verified behaviour. A test suite at 85% coverage with missing error-path assertions gives false confidence, while 65% coverage focused on state transitions, boundary conditions, and error mapping catches real regressions.

## `cmp.Diff` Options

- Compare unexported fields only when intentional: `cmp.AllowUnexported(Order{})`.
- Ignore nondeterministic timestamps/IDs: `cmpopts.IgnoreFields(Order{}, "CreatedAt")`.

## Sources

- `docs/decisions.md` (D7)
- Google Go Style Guide: Best Practices — Testing (`google.github.io/styleguide/go/best-practices`)
- Go Code Review Comments: Useful Test Failures (`go.dev/wiki/CodeReviewComments`)

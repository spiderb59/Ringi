# Error Decision Tree and Pitfalls

## Decision Tree

1. **Caller needs to branch on condition without extra data?** -> Export a sentinel `var Err... = errors.New(...)` and match with `errors.Is`.
2. **Caller needs structured fields (field name, retry-after, code)?** -> Export a struct `type ...Error struct` implementing `Error() string` and match with `errors.As`.
3. **Adding context on the way up the call stack?** -> `fmt.Errorf("operation %s: %w", arg, err)`.
4. **Crossing a trust/service boundary?** -> Translate to a domain sentinel or redact with `%v`.
5. **Multiple independent operations failed (e.g. closing resources)?** -> `errors.Join(errs...)`.

## Common Pitfalls (100 Go Mistakes)

- **Comparing with `==` or type assertions**: Fails when an error is wrapped with `%w`. Always use `errors.Is` and `errors.As`.
- **Wrapping `nil`**: `fmt.Errorf("op: %w", nil)` does not return `nil` — always guard with `if err != nil`.
- **Logging and returning**: Causes duplicate alerts across call layers; log only at the handling boundary.

## Sources

- `docs/decisions.md` (D5)
- Google Go Style Guide: Errors (`google.github.io/styleguide/go`)
- Go Code Review Comments: Error Strings, Handle Errors (`go.dev/wiki/CodeReviewComments`)
- 100 Go Mistakes (Harsanyi, 2022): Error Management

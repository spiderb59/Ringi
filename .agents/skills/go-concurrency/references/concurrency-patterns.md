# Goroutine Lifetimes and `testing/synctest`

## Documenting Goroutine Lifetimes

Before writing `go fn()`, answer three questions in a comment or function doc:

1. **When does it exit?** (`ctx.Done()`, input channel closed, bounded work complete)
2. **Who waits for it?** (`g.Wait()`, `<-stopped`, `wg.Wait()`)
3. **What happens on panic?** (recovered or fatal, never silent)

## Deterministic Concurrency Tests (`testing/synctest`, Go 1.25+)

`testing/synctest` runs a goroutine group inside an isolated bubble with a fake clock:

- Time advances automatically when all goroutines in the bubble are durably blocked.
- `synctest.Wait()` blocks until all bubble goroutines are idle, replacing `time.Sleep` in tests.
- On Go < 1.25, fall back to explicit synchronization channels (`chan struct{}`) instead of `time.Sleep`.

## Sources

- `docs/decisions.md` (D9)
- Uber Go Style Guide: Goroutine Lifetimes, Channel Size
- 100 Go Mistakes (Harsanyi, 2022): Concurrency Practice
- Go 1.25 Release Notes: `testing/synctest`

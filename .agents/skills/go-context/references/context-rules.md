# Context Propagation and Detachment

## Detaching Cancellation Safely

When an HTTP handler needs to trigger async audit/cleanup work that should keep trace/request values without aborting when the client disconnects:

```go
auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
defer cancel()
```

`context.WithoutCancel` (Go 1.21+) preserves `Value` lookups while detaching `Done` and `Deadline`.

## Sources

- Google Go Style Guide: Contexts (`google.github.io/styleguide/go/decisions#contexts`)
- Go Code Review Comments: Contexts (`go.dev/wiki/CodeReviewComments#contexts`)
- `go.dev/blog/context`

# Structured `slog` Handlers and Context Enrichment

## Attaching Request/Trace Metadata Automatically

Wrap `slog.JSONHandler` so `InfoContext`/`ErrorContext` automatically pull `request_id` (and trace IDs in `go-observability`) from `ctx`:

```go
type ContextHandler struct {
	slog.Handler
}

func (h *ContextHandler) Handle(ctx context.Context, r slog.Record) error {
	if id, ok := RequestIDFrom(ctx); ok {
		r.AddAttrs(slog.String("request_id", id))
	}
	return h.Handler.Handle(ctx, r)
}
```

## Secret Redaction

Implement `slog.LogValuer` on config or credential types to prevent accidental secret leakage (`return slog.StringValue("[REDACTED]")`).

## Sources

- `docs/decisions.md` (D6)
- Go `log/slog` package documentation (`pkg.go.dev/log/slog`)
- Go Blog: Structured Logging with `slog` (`go.dev/blog/slog`)

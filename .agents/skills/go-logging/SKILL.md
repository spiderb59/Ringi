---
name: go-logging
description: Enforces stdlib log/slog structured logging (D6): JSON to stderr in containers, structured attrs instead of format strings, errors logged as slog.Any/slog.String attrs, context-aware logging (InfoContext/ErrorContext), and no zap/zerolog by default. Use when configuring loggers or emitting logs. Not for error-handling policy / handle-once rule (see go-error-handling) or OpenTelemetry/Prometheus setup (see go-observability).
---

# Go Logging

Baseline: **Go 1.25+**. House decision **D6**: `log/slog` only; structured JSON to `os.Stderr` in containers.

## Rules

### 1. Use `log/slog` with JSON handler writing to `os.Stderr` in containers
Initialize a `slog.New(slog.NewJSONHandler(os.Stderr, opts))` in `main` and inject `*slog.Logger` into components (or set `slog.SetDefault` once in `main`); never use `zap`, `zerolog`, `logrus`, or `fmt.Println`.
*Why:* Stdlib `log/slog` outputs machine-parseable JSON to `stderr` without third-party dependencies or adapter wrappers.

```go
logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
	Level: slog.LevelInfo,
}))
slog.SetDefault(logger)
```

### 2. Emit structured `slog` attributes, never `fmt.Sprintf` log messages
Keep the message string a static constant (`"order created"`) and pass dynamic values as typed `slog.String`, `slog.Int`, or `slog.Duration` attributes.
*Why:* Static messages let log aggregators group events cleanly and index fields without regex parsing.

```go
logger.InfoContext(ctx, "order created",
	slog.String("order_id", orderID),
	slog.Int64("total_cents", total),
)
```

### 3. Log errors as structured attributes, never interpolated in the message
Pass errors using `slog.Any("err", err)` (or `slog.String("err", err.Error())` at redacted boundaries), and obey `go-error-handling` (never log and return the same error).
*Why:* Keeping the error in a dedicated field preserves searchable messages and avoids double-logging.

```go
if err := worker.Run(ctx); err != nil {
	logger.ErrorContext(ctx, "worker stopped with error", slog.Any("err", err))
}
```

### 4. Use `InfoContext`/`ErrorContext` and choose appropriate log levels
Use `Debug` for high-volume diagnostics, `Info` for normal lifecycle/request milestones, `Warn` for degraded but recoverable states, and `Error` for failed operations requiring attention.
*Why:* Context-aware methods allow custom `slog.Handler` wrappers to attach trace/request IDs automatically.

## Checklist

- [ ] Logger is `log/slog` writing JSON to `os.Stderr` (no `zap`/`zerolog`/`fmt.Println`).
- [ ] Log messages are static strings; variables are typed `slog.Attr`s.
- [ ] Errors are passed as `slog.Any("err", err)`, not `fmt.Sprintf`.
- [ ] `*Context` variants (`InfoContext`, `ErrorContext`) are used when `ctx` is in scope.

## References

- [Structured slog Handlers and Context Enrichment](references/slog-patterns.md)

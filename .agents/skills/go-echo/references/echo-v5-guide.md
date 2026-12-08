# Echo v5 Migration and Middleware Ordering

## Key v4 -> v5 Changes

- **Minimum Go version**: Go 1.25+.
- **`*echo.Context`**: Changed from interface `echo.Context` to struct pointer `*echo.Context`.
- **`echo.StartConfig`**: Replaces `e.Start` + manual `e.Shutdown`; accepts `ctx` from `signal.NotifyContext`.
- **Native `log/slog`**: `middleware.RequestLogger()` integrates with `log/slog` without third-party logger adapters.

## Setting `http.Server` Timeouts with `StartConfig`

Use `BeforeServeFunc` inside `echo.StartConfig` to apply the four `http.Server` timeouts from `go-http-production`:

```go
sc := echo.StartConfig{
	Address:         ":8080",
	GracefulTimeout: 10 * time.Second,
	BeforeServeFunc: func(s *http.Server) error {
		s.ReadHeaderTimeout = 5 * time.Second
		s.ReadTimeout = 15 * time.Second
		s.WriteTimeout = 30 * time.Second
		s.IdleTimeout = 60 * time.Second
		return nil
	},
}
```

## Sources

- `docs/decisions.md` (D4)
- Echo v5 Official Documentation (`echo.labstack.com`)

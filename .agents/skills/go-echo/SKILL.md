---
name: go-echo
description: Enforces Echo v5 (github.com/labstack/echo/v5, Go 1.25+) conventions (D4): route groups, middleware model, central HTTPErrorHandler, binding vs validation separation, c.Request().Context() propagation downstream, and StartConfig graceful shutdown. Use when building Echo v5 HTTP handlers or middleware. Not for general http.Server timeouts/probes (see go-http-production) or Vue SPA embedding (see go-vue-spa-integration).
---

# Go Echo (Pinned to v5)

Baseline: **Go 1.25+** and **`github.com/labstack/echo/v5`** (house decision **D4**). Note: Echo v5 uses `*echo.Context` (struct pointer) and `echo.StartConfig`, breaking v4's `echo.Context` interface.

## Rules

### 1. Organize routes into versioned `Group`s with `*echo.Context` handlers
Mount endpoints under `e.Group("/api/v1")` and attach group-scoped middleware (auth, rate limits) to the group rather than globally.
*Why:* Route groups keep middleware boundaries explicit and keep `/healthz` and `/readyz` unauthenticated.

```go
v1 := e.Group("/api/v1")
v1.POST("/orders", h.CreateOrder)
```

### 2. Always pass `c.Request().Context()` downstream — never `context.Background()`
Extract the stdlib request context with `c.Request().Context()` at the top of every Echo handler and pass it to services and stores.
*Why:* Echo's `*echo.Context` is an HTTP wrapper; passing `c.Request().Context()` preserves client cancellation, deadlines, and trace IDs.

```go
func (h *OrderHandler) CreateOrder(c *echo.Context) error {
	ctx := c.Request().Context()
	var req createOrderReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := req.Validate(); err != nil {
		return err
	}
	out, err := h.svc.Create(ctx, req.ToInput())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, out)
}
```

### 3. Separate `c.Bind(&req)` from explicit `req.Validate()`
Bind JSON/path/query fields into an unexported or handler-local request struct first, then run an explicit `Validate() error` method before calling the service layer.
*Why:* Separating deserialization from domain validation prevents struct-tag magic and keeps validation errors structured.

### 4. Map domain errors in one central `e.HTTPErrorHandler`
Return domain errors (`ErrNotFound`, `*ValidationError`) directly from handlers and translate them to HTTP status codes + safe JSON in `e.HTTPErrorHandler`; check `echo.UnwrapResponse(c.Response())` before writing.
*Why:* Centralizing error mapping removes repetitive `if err != nil { return c.JSON(...) }` boilerplate and prevents internal error leaks.

```go
e.HTTPErrorHandler = func(c *echo.Context, err error) {
	if resp, uErr := echo.UnwrapResponse(c.Response()); uErr == nil && resp.Committed {
		return
	}
	code, msg := mapDomainError(err) // errors.Is -> 404/409/422, fallback 500
	if code >= 500 {
		slog.ErrorContext(c.Request().Context(), "http internal error", slog.Any("err", err))
	}
	_ = c.JSON(code, map[string]string{"error": msg})
}
```

### 5. Start and shut down Echo v5 with `echo.StartConfig` and `signal.NotifyContext`
Use `echo.StartConfig{Address: addr, GracefulTimeout: 10 * time.Second}.Start(ctx, e)` with a signal-cancelled `ctx` (or configure `http.Server` timeouts via `BeforeServeFunc`).
*Why:* `StartConfig.Start` integrates `SIGTERM` graceful shutdown natively in Echo v5.

## Checklist

- [ ] Imports `github.com/labstack/echo/v5` and uses `*echo.Context` in handlers/middleware.
- [ ] Every handler passes `c.Request().Context()` to downstream calls.
- [ ] `c.Bind` and `Validate()` are separate steps.
- [ ] Domain errors are translated in one central `e.HTTPErrorHandler`, never per-handler.
- [ ] `StartConfig` handles graceful shutdown on `SIGTERM`.

## References

- [Echo v5 Migration and Middleware Ordering](references/echo-v5-guide.md)

---
name: go-http-production
description: Enforces production Go HTTP server setup: all four http.Server timeouts (ReadHeader, Read, Write, Idle), graceful SIGTERM shutdown with in-flight drain, /healthz and /readyz probes, middleware order (recover -> request-id -> logging -> timeout), and OpenAPI contract. Use when setting up or auditing any Go HTTP server. Not for Echo v5 framework specifics (see go-echo) or Prometheus/OTel instrumentation (see go-observability).
---

# Go HTTP Production

Baseline: **Go 1.25+**. Never use `http.ListenAndServe` (which leaves timeouts at `0` / infinite).

## Rules

### 1. Set all four `http.Server` timeouts explicitly
Configure `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, and `IdleTimeout` on `&http.Server{}` (never call `http.ListenAndServe`).
*Why:* Default zero timeouts leave sockets open indefinitely, exposing the server to Slowloris and connection exhaustion.

```go
srv := &http.Server{
	Addr:              ":8080",
	Handler:           handler,
	ReadHeaderTimeout: 5 * time.Second,
	ReadTimeout:       15 * time.Second,
	WriteTimeout:      30 * time.Second,
	IdleTimeout:       60 * time.Second,
}
```

### 2. Shut down gracefully on `SIGTERM`/`SIGINT` with a bounded drain timeout
Listen for OS signals with `signal.NotifyContext`, run `srv.ListenAndServe()` in a goroutine, and call `srv.Shutdown(drainCtx)` with a bounded timeout (e.g. `10s`) before closing DB pools.
*Why:* Abrupt process exit drops in-flight HTTP responses and leaves half-written transactions.

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()

errCh := make(chan error, 1)
go func() { errCh <- srv.ListenAndServe() }()

select {
case err := <-errCh:
	return err
case <-ctx.Done():
	drainCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(drainCtx)
}
```

### 3. Expose separate `/healthz` (liveness) and `/readyz` (readiness) endpoints
Return `200 OK` immediately on `/healthz` without hitting external dependencies; check DB/cache connectivity with a short timeout on `/readyz` and return `503 Service Unavailable` when degraded.
*Why:* Putting DB checks in `/healthz` causes orchestrators to restart healthy pods during transient DB blips.

```go
mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
})
mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
	pctx, cancel := context.WithTimeout(r.Context(), 1*time.Second)
	defer cancel()
	if err := db.Ping(pctx); err != nil {
		http.Error(w, "unready", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
})
```

### 4. Apply middleware in strict order: `recover -> request-id -> logging -> timeout`
Recover panics at the outermost layer, assign/propagate the request ID next, log the request with that ID, and enforce a request context timeout innermost before the handler.
*Why:* Logging must observe both the request ID and any panic-recovered 500 status, while timeouts must wrap handler work without aborting log emission.

### 5. Maintain an OpenAPI 3.1 contract as the HTTP API source of truth
Keep `api/openapi.yaml` in the repository and validate/generate server types or client TypeScript types (see `go-vue-spa-integration`) from it.
*Why:* An explicit contract catches breaking payload changes in CI before frontend or mobile clients break.

### 6. Handlers translate transport only (pointer: see `go-interfaces-and-design` Rule 8)

## Checklist

- [ ] `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, and `IdleTimeout` are all non-zero.
- [ ] `SIGTERM` triggers `srv.Shutdown(drainCtx)` before closing dependencies.
- [ ] `/healthz` has zero external checks; `/readyz` pings critical dependencies with a short timeout.
- [ ] Middleware order is `recover -> request-id -> logging -> timeout`.
- [ ] `api/openapi.yaml` reflects all public endpoints.
- [ ] Handlers only parse, call, and respond (see `go-interfaces-and-design` Rule 8).

## References

- [Production HTTP Server Checklist](references/http-checklist.md)

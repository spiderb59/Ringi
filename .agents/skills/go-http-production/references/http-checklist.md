# Production HTTP Server Checklist

## Timeout Tuning Guidance

- `ReadHeaderTimeout`: `5s` — protects against Slowloris header stalls.
- `ReadTimeout`: `15s` — caps full request body read (increase only for dedicated upload endpoints).
- `WriteTimeout`: `30s` — caps response write (omit or raise on SSE/streaming routes via `http.ResponseController`).
- `IdleTimeout`: `60s` — keeps keep-alive connections bounded.

## Shutdown Order

1. Stop accepting new connections (`srv.Shutdown(drainCtx)`).
2. Wait for background workers (`errgroup.Wait()`).
3. Close DB pools (`pool.Close()`) and flush telemetry exporters.

## Sources

- Go `net/http` `Server` documentation (`pkg.go.dev/net/http#Server`)
- Cloudflare Blog: The complete guide to Go net/http timeouts

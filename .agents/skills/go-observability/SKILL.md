---
name: go-observability
description: Enforces unified Go observability: slog + OpenTelemetry traces + Prometheus RED metrics, end-to-end request/trace ID correlation, pgx tracer hooks, pprof behind auth/admin port in production, and separated metrics/health endpoints. Use when adding tracing, metrics, or profiling to a Go service. Not for basic slog setup (see go-logging) or /healthz + /readyz probes (see go-http-production).
---

# Go Observability

Baseline: **Go 1.25+**. Unifies `log/slog` logs, OpenTelemetry traces, and Prometheus RED metrics.

## Rules

### 1. Correlate `slog` logs, HTTP requests, and OpenTelemetry traces end-to-end
Attach `trace_id` and `span_id` from `trace.SpanFromContext(ctx).SpanContext()` (plus `request_id`) inside a `slog.Handler` wrapper so every log line links directly to its trace.
*Why:* Correlated IDs let operators jump from a 500 log line straight to the slow DB span without timestamp guesswork.

```go
func extractTraceAttrs(ctx context.Context) []slog.Attr {
	sc := trace.SpanFromContext(ctx).SpanContext()
	if !sc.IsValid() {
		return nil
	}
	return []slog.Attr{
		slog.String("trace_id", sc.TraceID().String()),
		slog.String("span_id", sc.SpanID().String()),
	}
}
```

### 2. Instrument `pgxpool` with `QueryTracer` hooks
Attach a `pgx.QueryTracer` (such as `otelpgx.NewTracer()`) to `pgxpool.Config.ConnConfig.Tracer` in `main` so SQL spans and slow-query durations appear in traces automatically.
*Why:* Database latency is the most common bottleneck in web services and must be visible in every request trace.

```go
cfg.ConnConfig.Tracer = otelpgx.NewTracer()
```

### 3. Emit Prometheus RED metrics (Rate, Errors, Duration) per route template
Record HTTP request count (`http_requests_total`) and latency histogram (`http_request_duration_seconds`) labeled by `method`, `route` (the matched pattern like `/api/v1/orders/:id`, NEVER raw URLs), and `status_class` (`2xx`/`4xx`/`5xx`).
*Why:* Using raw URL paths or full error strings as metric labels causes unbounded Prometheus cardinality explosions.

### 4. Serve `/metrics` and `net/http/pprof` on a separate internal/admin listener or behind auth
Bind Prometheus `/metrics` and `net/http/pprof` to an internal admin port (e.g. `:9090` on `127.0.0.1` or cluster-internal network) or protect them with auth middleware; never expose `pprof` on the public internet mux.
*Why:* `pprof` exposes heap contents, goroutine stacks, and CPU profiles that aid attackers and allow CPU-heavy DoS.

## Checklist

- [ ] `slog` records include `trace_id`/`span_id` when a span is active.
- [ ] `pgxpool` attaches a `QueryTracer` (`otelpgx`).
- [ ] Prometheus RED metrics use route templates, never raw IDs in labels.
- [ ] `/metrics` and `pprof` are isolated on an internal port or authenticated.

## References

- [OTel Shutdown and Cardinality Guardrails](references/observability-setup.md)

# OTel Shutdown and Cardinality Guardrails

## Graceful TracerProvider Flush

Flush buffered spans during shutdown with a bounded timeout (`5s`), right after HTTP server drain and before process exit:

```go
shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
_ = tracerProvider.Shutdown(shutdownCtx)
```

## Sources

- OpenTelemetry Go SDK (`opentelemetry.io/docs/languages/go`)
- Prometheus Instrumentation Best Practices (`prometheus.io/docs/practices/instrumentation`)

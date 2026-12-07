# System Architecture — Ringi

## Local Development Topology (`compose.yaml`)

```mermaid
flowchart LR
    Browser["Browser (JA/EN)"] -->|"Vite Dev :5173 -> Proxy"| App["Go Echo v5 (:8080)"]
    Swagger["Swagger UI (:8081)"] -->|"api/openapi.yaml"| App
    App -->|"pgxpool (:5434)"| PG[("PostgreSQL 17")]
    App -->|"SMTP (:1025)"| Mailpit["Mailpit (:8025 Web UI)"]
```

## Production Topology

- Single static `CGO_ENABLED=0` Go binary (`gcr.io/distroless/static-debian12:nonroot`) embedding `web/dist`, `migrations/*.sql`, and `docs/{en,jp}` behind TLS ingress.
- Managed PostgreSQL 17 with `goose` migrations applied on startup.

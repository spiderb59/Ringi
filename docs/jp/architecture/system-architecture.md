# システムアーキテクチャ — Ringi

## ローカル開発構成（`compose.yaml`）

```mermaid
flowchart LR
    Browser["ブラウザ（JA/EN）"] -->|"Vite Dev :5173 -> プロキシ"| App["Go Echo v5 (:8080)"]
    Swagger["Swagger UI (:8081)"] -->|"api/openapi.yaml"| App
    App -->|"pgxpool (:5434)"| PG[("PostgreSQL 17")]
    App -->|"SMTP (:1025)"| Mailpit["Mailpit (:8025 Web UI)"]
```

## 本番想定構成

- `web/dist`、`migrations/*.sql`、`docs/{en,jp}` を `//go:embed` で埋め込んだ単一静的 Go バイナリ（`gcr.io/distroless/static-debian12:nonroot`）を TLS イングレス配下で稼働。
- マネージド PostgreSQL 17 に対し起動時に `goose` マイグレーションを適用。

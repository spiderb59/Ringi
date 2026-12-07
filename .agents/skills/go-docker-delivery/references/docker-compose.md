# Compose Dev Stack and `scratch` CA Certs

## `compose.yaml` Example

```yaml
services:
  postgres:
    image: postgres:17-alpine
    environment:
      POSTGRES_USER: app
      POSTGRES_PASSWORD: app
      POSTGRES_DB: app
    ports: ["5432:5432"]
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U app -d app"]
      interval: 5s
      timeout: 3s
      retries: 5
    volumes:
      - pgdata:/var/lib/postgresql/data

  app:
    build: .
    ports: ["8080:8080"]
    environment:
      DATABASE_URL: postgres://app:app@postgres:5432/app?sslmode=disable
    depends_on:
      postgres:
        condition: service_healthy

volumes:
  pgdata:
```

## Sources

- Docker BuildKit Cache Mounts (`docs.docker.com/build/cache`)
- GoogleContainerTools Distroless (`github.com/GoogleContainerTools/distroless`)

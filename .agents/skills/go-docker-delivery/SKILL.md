---
name: go-docker-delivery
description: Enforces production Go Docker delivery: multi-stage builds with BuildKit module-cache mounts, CGO_ENABLED=0 static binary, distroless/scratch runtime with CA certs and non-root user, -trimpath and -ldflags version stamping, and docker-compose dev stack (app + postgres). Use when writing Dockerfiles or compose dev environments for Go. Not for Go version sync CI checks (see go-quality-gates) or Vue build bundling (see go-vue-spa-integration).
---

# Go Docker Delivery

Baseline: **Go 1.25+** with Docker BuildKit. Produces minimal, reproducible, non-root static container images.

## Rules

### 1. Use a multi-stage `Dockerfile` with BuildKit cache mounts and `CGO_ENABLED=0`
Download `go.mod`/`go.sum` first for layer caching, mount `--mount=type=cache,target=/go/pkg/mod` and `/root/.cache/go-build`, and compile with `CGO_ENABLED=0` (and `-trimpath` + `-ldflags="-s -w -X main.version=${VERSION}"`).
*Why:* Cache mounts speed up rebuilds dramatically, `-trimpath` removes local filesystem paths, and `CGO_ENABLED=0` yields a self-contained static binary.

```dockerfile
FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/app ./cmd/api
```

### 2. Run in `gcr.io/distroless/static-debian12:nonroot` (or `scratch` with CA certs + non-root UID)
Never ship the `golang:` SDK image or `alpine` with a shell in production unless debugging requires it; copy only `/out/app` into `distroless/static-debian12:nonroot` (`USER nonroot:nonroot` is built in, plus CA certificates).
*Why:* Distroless removes shells and package managers, shrinking the image to ~20 MB and eliminating OS-level CVEs.

```dockerfile
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/app /app
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/app"]
```

### 3. Provide a `compose.yaml` local dev stack with `postgres` healthcheck
Pair the `app` service with `postgres:17-alpine` using `condition: service_healthy` (`pg_isready`) and a named volume for local persistence.
*Why:* Healthcheck-gated startup prevents race-condition crash loops while Postgres initializes.

### 4. Include a `.dockerignore` excluding `.git`, `tmp/`, and local `.env`
Keep build contexts small and prevent accidental secret or `.git` leakage into image layers.
*Why:* Copying `.git` invalidates Docker build cache on every commit and bloats context upload.

## Checklist

- [ ] Multi-stage `Dockerfile` uses `CGO_ENABLED=0`, `-trimpath`, `-ldflags`, and BuildKit cache mounts.
- [ ] Runtime stage is `distroless/static-debian12:nonroot` (or `scratch` + `ca-certificates` + non-root user).
- [ ] `compose.yaml` gates `app` on `postgres` `service_healthy`.
- [ ] `.dockerignore` excludes `.git`, `.env`, and build artifacts.

## References

- [Compose Dev Stack and Scratch CA Certs](references/docker-compose.md)

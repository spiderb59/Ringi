---
name: go-vue-spa-integration
description: Enforces Vue SPA + Go API integration: Vite dev proxy, //go:embed production serving, SPA fallback routing (non-API -> index.html, /api/* -> JSON 404), dev-only CORS policy, httpOnly cookie + CSRF auth over bearer tokens, and OpenAPI-to-TypeScript type generation. Use when embedding or integrating a Vue frontend with a Go/Echo backend. Not for Echo API routing internals (see go-echo) or Docker build stages (see go-docker-delivery).
---

# Go + Vue SPA Integration

Baseline: **Go 1.25+**, **Echo v5** (or `net/http`), and **Vue 3 + Vite**.

## Rules

### 1. Proxy `/api` in Vite dev and embed `dist/` with `//go:embed` in production
Configure `server.proxy` in `vite.config.ts` during development, and embed the built `web/dist` directory into the Go binary via `//go:embed all:dist` for single-binary production deployment.
*Why:* Same-origin serving in both dev (via Vite proxy) and production (via `go:embed`) eliminates split-deploy drift and cross-origin headaches.

```go
//go:embed all:dist
var distFS embed.FS

func spaFS() fs.FS {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}
```

### 2. Route unknown `/api/*` paths to JSON `404` and non-API paths to `index.html`
Serve static assets from `spaFS()`; if a path is missing and starts with `/api/`, return `404` JSON (`{"error":"not found"}`); otherwise serve `index.html` with `200 OK` for Vue Router history mode.
*Why:* Returning `index.html` for missing `/api/*` routes masks backend typos as silent frontend HTML parse errors.

```go
func registerSPA(e *echo.Echo, fsys fs.FS) {
	fileServer := http.FileServer(http.FS(fsys))
	e.GET("/*", func(c *echo.Context) error {
		p := strings.TrimPrefix(c.Request().URL.Path, "/")
		if strings.HasPrefix(p, "api/") || p == "api" {
			return echo.NewHTTPError(http.StatusNotFound, "not found")
		}
		if _, err := fs.Stat(fsys, p); err == nil {
			fileServer.ServeHTTP(c.Response(), c.Request())
			return nil
		}
		return c.FileFS("index.html", fsys)
	})
}
```

### 3. Keep CORS dev-only (or disabled) when serving same-origin
Because production serves both the Vue SPA and `/api` from the same origin, do not enable permissive wildcard CORS (`*`) in production; rely on Vite's dev proxy instead.
*Why:* Same-origin deployment makes cross-origin browser requests unnecessary, shrinking the attack surface.

### 4. Use `httpOnly`, `Secure`, `SameSite=Lax` cookies + CSRF protection over `localStorage` bearer tokens
Store session/auth tokens in `httpOnly` cookies rather than `localStorage` bearer tokens, paired with `SameSite=Lax` and a CSRF token/header check on state-changing requests (`POST`/`PUT`/`PATCH`/`DELETE`).
*Why:* Any XSS vulnerability can read `localStorage` bearer tokens, whereas `httpOnly` cookies are inaccessible to JavaScript.

### 5. Generate TypeScript types from `api/openapi.yaml`
Run `openapi-typescript api/openapi.yaml -o web/src/api/schema.d.ts` in CI/build scripts so Vue components type-check against the exact Go API contract.
*Why:* Catches backend/frontend payload mismatches at compile time instead of in production browsers.

## Checklist

- [ ] `vite.config.ts` proxies `/api` to Go during local dev.
- [ ] Production binary embeds `dist/` via `//go:embed all:dist`.
- [ ] Unknown `/api/*` routes return JSON `404`; unknown non-API routes return `index.html`.
- [ ] Production has no wildcard CORS; auth uses `httpOnly` cookies + CSRF.
- [ ] TypeScript API types are generated from `api/openapi.yaml`.

## References

- [Vite Proxy, Cookie Auth, and Asset Caching](references/vue-spa-guide.md)

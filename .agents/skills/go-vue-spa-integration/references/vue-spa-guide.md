# Vite Proxy, Cookie Auth, and Asset Caching

## `vite.config.ts` Dev Proxy

```ts
export default defineConfig({
  server: {
    proxy: {
      "/api": {
        target: "http://localhost:8080",
        changeOrigin: true,
      },
    },
  },
});
```

## Cache Headers for Embedded Assets

- Hashed Vite assets (`/assets/*`): `Cache-Control: public, max-age=31536000, immutable`
- `index.html`: `Cache-Control: no-cache` so browsers always pick up the latest asset manifest after a deploy.

## Sources

- Go `embed` package (`pkg.go.dev/embed`)
- Vite Server Proxy Options (`vite.dev/config/server-options.html`)
- OWASP Cross-Site Request Forgery Prevention Cheat Sheet

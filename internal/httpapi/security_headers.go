package httpapi

import "github.com/labstack/echo/v5"

// securityHeadersMiddleware sets baseline defense-in-depth HTTP response headers on every response.
// Content-Security-Policy is intentionally deferred to Unit 9 hardening so policy directives can be
// tuned and verified against both the embedded Vue SPA and Docker Swagger UI without breaking assets.
func securityHeadersMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			h := c.Response().Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
			h.Set("X-Frame-Options", "DENY")
			return next(c)
		}
	}
}

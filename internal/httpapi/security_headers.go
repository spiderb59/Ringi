package httpapi

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
)

// Baseline defense-in-depth HTTP security header policies (Unit 9 go-security hardening).
const (
	// DefaultContentSecurityPolicy locks scripts and styles to same-origin (+ Google Fonts stylesheets/glyphs
	// declared in web/index.html) with zero 'unsafe-inline' and zero 'unsafe-eval'.
	DefaultContentSecurityPolicy = "default-src 'self'; " +
		"base-uri 'self'; " +
		"object-src 'none'; " +
		"frame-ancestors 'none'; " +
		"form-action 'self'; " +
		"script-src 'self'; " +
		"style-src 'self' https://fonts.googleapis.com; " +
		"font-src 'self' https://fonts.gstatic.com data:; " +
		"img-src 'self' data:; " +
		"connect-src 'self'"

	// DefaultPermissionsPolicy disables unused sensitive browser capabilities while leaving
	// WebAuthn publickey-credentials-* available for Passkey 2FA ceremonies.
	DefaultPermissionsPolicy = "camera=(), microphone=(), geolocation=(), payment=(), usb=()"

	// DefaultHSTSHeaderValue enforces 1-year HTTPS transport security in production or behind TLS termination.
	DefaultHSTSHeaderValue = "max-age=31536000; includeSubDomains"
)

// securityHeadersMiddleware sets baseline defense-in-depth HTTP response headers on every response.
func securityHeadersMiddleware(env string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			req := c.Request()
			h := c.Response().Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
			h.Set("X-Frame-Options", "DENY")
			h.Set("Content-Security-Policy", DefaultContentSecurityPolicy)
			h.Set("Permissions-Policy", DefaultPermissionsPolicy)
			h.Set("Cross-Origin-Opener-Policy", "same-origin")

			if shouldUseSecureCookie(env, req) {
				h.Set("Strict-Transport-Security", DefaultHSTSHeaderValue)
			}
			if req != nil && (req.URL.Path == "/api/v1" || strings.HasPrefix(req.URL.Path, "/api/v1/")) {
				h.Set("Cache-Control", "no-store")
			}
			return next(c)
		}
	}
}

// bodyLimitMiddleware enforces an absolute request body byte cap via both upfront Content-Length check
// and stdlib http.MaxBytesReader (protecting against chunked/unknown-length oversized streams).
func bodyLimitMiddleware(maxBytes int64) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			req := c.Request()
			if req.ContentLength > maxBytes {
				return echo.NewHTTPError(http.StatusRequestEntityTooLarge, "request body exceeds maximum allowed size")
			}
			if req.Body != nil {
				req.Body = http.MaxBytesReader(c.Response(), req.Body, maxBytes)
			}
			return next(c)
		}
	}
}

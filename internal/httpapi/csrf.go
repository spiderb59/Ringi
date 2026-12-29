package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
)

// Cookie and CSRF header names matching api/openapi.yaml securitySchemes.
const (
	SessionCookieName    = "ringi_session"
	PreAuthCookieName    = "ringi_2fa_pending"
	Passkey2FACookieName = "ringi_2fa_passkey" //nolint:gosec // G101: cookie name constant, not a credential.
	PasskeyRegCookieName = "ringi_passkey_reg" //nolint:gosec // G101: cookie name constant, not a credential.
	CSRFHeaderName       = "X-CSRF-Token"

	sessionCookiePath    = "/"
	preAuthCookiePath    = "/api/v1/auth/2fa"
	passkey2FACookiePath = "/api/v1/auth/2fa/passkey" //nolint:gosec // G101: HTTP cookie path constant, not a credential.
	passkeyRegCookiePath = "/api/v1/auth/me/passkeys" //nolint:gosec // G101: HTTP cookie path constant, not a credential.
)

// ErrInvalidCSRF indicates a mutating authenticated request omitted or failed X-CSRF-Token verification.
var ErrInvalidCSRF = errors.New("missing or invalid csrf token")

type principalCtxKey struct{}

func withPrincipal(ctx context.Context, p auth.Principal) context.Context {
	return context.WithValue(ctx, principalCtxKey{}, p)
}

func principalFromContext(ctx context.Context) (auth.Principal, bool) {
	p, ok := ctx.Value(principalCtxKey{}).(auth.Principal)
	return p, ok
}

func mustPrincipal(c *echo.Context) (auth.Principal, error) {
	p, ok := principalFromContext(c.Request().Context())
	if !ok || p.UserID == "" {
		return auth.Principal{}, auth.ErrUnauthenticated
	}
	return p, nil
}

// SessionVerifier resolves a raw session cookie token to an authenticated domain Principal.
type SessionVerifier interface {
	AuthenticateSession(ctx context.Context, rawToken string) (auth.Principal, error)
}

// SessionAuthenticator extracts the httpOnly ringi_session cookie and delegates validation to SessionVerifier.
type SessionAuthenticator struct {
	verifier SessionVerifier
}

var _ Authenticator = (*SessionAuthenticator)(nil)

// NewSessionAuthenticator constructs a cookie-backed SessionAuthenticator.
func NewSessionAuthenticator(verifier SessionVerifier) *SessionAuthenticator {
	return &SessionAuthenticator{verifier: verifier}
}

// Authenticate extracts ringi_session from r and delegates session + active-user resolution to the domain service.
func (a *SessionAuthenticator) Authenticate(r *http.Request) (auth.Principal, error) {
	if a == nil || a.verifier == nil {
		return auth.Principal{}, auth.ErrUnauthenticated
	}
	ck, err := r.Cookie(SessionCookieName)
	if err != nil || strings.TrimSpace(ck.Value) == "" {
		return auth.Principal{}, auth.ErrUnauthenticated
	}
	p, err := a.verifier.AuthenticateSession(r.Context(), ck.Value)
	if err != nil {
		return auth.Principal{}, auth.ErrUnauthenticated
	}
	return p, nil
}

func requireSessionMiddleware(authn Authenticator) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if authn == nil {
				return auth.ErrUnauthenticated
			}
			p, err := authn.Authenticate(c.Request())
			if err != nil {
				return auth.ErrUnauthenticated
			}
			c.SetRequest(c.Request().WithContext(withPrincipal(c.Request().Context(), p)))
			return next(c)
		}
	}
}

func requireCSRFMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if isSafeHTTPMethod(c.Request().Method) {
				return next(c)
			}
			p, err := mustPrincipal(c)
			if err != nil {
				return err
			}
			provided := c.Request().Header.Get(CSRFHeaderName)
			if !auth.VerifyCSRFTokenHash(p.CSRFTokenHash, provided) {
				return ErrInvalidCSRF
			}
			return next(c)
		}
	}
}

func requirePermissionMiddleware(perm org.Permission) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			p, err := mustPrincipal(c)
			if err != nil {
				return err
			}
			if !p.HasPermission(perm) {
				return ErrForbidden
			}
			return next(c)
		}
	}
}

func requireRoleMiddleware(roleCode string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			p, err := mustPrincipal(c)
			if err != nil {
				return err
			}
			if !p.HasRole(roleCode) {
				return ErrForbidden
			}
			return next(c)
		}
	}
}

func isSafeHTTPMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
		return true
	default:
		return false
	}
}

func shouldUseSecureCookie(env string, r *http.Request) bool {
	if env == "production" {
		return true
	}
	if r != nil {
		if r.TLS != nil {
			return true
		}
		if strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
			return true
		}
	}
	return false
}

func writeCookie(c *echo.Context, env, name, value, path string, expiresAt, now time.Time) {
	maxAge := int(expiresAt.Sub(now).Seconds())
	if maxAge < 1 {
		maxAge = 1
	}
	//nolint:gosec // G124: Secure is set dynamically via shouldUseSecureCookie (true in qa/production or HTTPS; false for HTTP localhost dev).
	c.SetCookie(&http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		Expires:  expiresAt.UTC(),
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   shouldUseSecureCookie(env, c.Request()),
		SameSite: http.SameSiteLaxMode,
	})
}

func writeSessionCookie(c *echo.Context, env string, issued auth.SessionIssued) {
	writeCookie(c, env, SessionCookieName, string(issued.Token), sessionCookiePath, issued.ExpiresAt, issued.IssuedAt)
}

func clearCookie(c *echo.Context, env, name, path string) {
	//nolint:gosec // G124: Secure is set dynamically via shouldUseSecureCookie (true in qa/production or HTTPS; false for HTTP localhost dev).
	c.SetCookie(&http.Cookie{
		Name:     name,
		Value:    "",
		Path:     path,
		Expires:  time.Unix(0, 0).UTC(),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   shouldUseSecureCookie(env, c.Request()),
		SameSite: http.SameSiteLaxMode,
	})
}

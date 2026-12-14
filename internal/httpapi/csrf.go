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
	Passkey2FACookieName = "ringi_2fa_passkey"
	PasskeyRegCookieName = "ringi_passkey_reg"
	CSRFHeaderName       = "X-CSRF-Token"

	sessionCookiePath    = "/"
	preAuthCookiePath    = "/api/v1/auth/2fa"
	passkey2FACookiePath = "/api/v1/auth/2fa/passkey"
	passkeyRegCookiePath = "/api/v1/auth/me/passkeys"
)

// ErrInvalidCSRF indicates a mutating authenticated request omitted or failed X-CSRF-Token verification.
var ErrInvalidCSRF = errors.New("missing or invalid csrf token")

type principalCtxKey struct{}

func withPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalCtxKey{}, p)
}

func principalFromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalCtxKey{}).(Principal)
	return p, ok
}

func mustPrincipal(c *echo.Context) (Principal, error) {
	p, ok := principalFromContext(c.Request().Context())
	if !ok || p.UserID == "" {
		return Principal{}, ErrUnauthenticated
	}
	return p, nil
}

// SessionAuthenticator resolves an authenticated Principal from the httpOnly ringi_session cookie.
type SessionAuthenticator struct {
	backend AuthBackend
	clock   auth.Clock
}

var _ Authenticator = (*SessionAuthenticator)(nil)

// NewSessionAuthenticator constructs a cookie-backed SessionAuthenticator.
func NewSessionAuthenticator(backend AuthBackend, clock auth.Clock) *SessionAuthenticator {
	if clock == nil {
		clock = time.Now
	}
	return &SessionAuthenticator{
		backend: backend,
		clock:   clock,
	}
}

// Authenticate validates the ringi_session cookie against stored sessions and active user status.
// Pre-auth tokens (r2fa_*) are rejected by construction inside auth.HashSessionToken.
func (a *SessionAuthenticator) Authenticate(r *http.Request) (Principal, error) {
	if a == nil || a.backend == nil {
		return Principal{}, ErrUnauthenticated
	}
	ck, err := r.Cookie(SessionCookieName)
	if err != nil || strings.TrimSpace(ck.Value) == "" {
		return Principal{}, ErrUnauthenticated
	}

	ctx := r.Context()
	sess, userActive, err := a.backend.GetSessionByToken(ctx, ck.Value)
	if err != nil {
		return Principal{}, ErrUnauthenticated
	}
	if err := auth.ValidateSession(sess, userActive, a.clock()); err != nil {
		return Principal{}, ErrUnauthenticated
	}

	profile, err := a.backend.GetAuthenticatedProfile(ctx, sess.UserID)
	if err != nil || !profile.IsActive {
		return Principal{}, ErrUnauthenticated
	}

	// Deliberately ignore telemetry touch failure so transient write contention does not drop valid requests.
	_ = a.backend.TouchSession(ctx, sess.ID)

	return Principal{
		UserID:      profile.ID,
		SessionID:   sess.ID,
		CSRFToken:   sess.CSRFToken,
		AuthMethod:  sess.AuthMethod,
		Roles:       profile.Roles,
		Permissions: profile.Permissions,
	}, nil
}

func requireSessionMiddleware(authn Authenticator) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if authn == nil {
				return ErrUnauthenticated
			}
			p, err := authn.Authenticate(c.Request())
			if err != nil {
				return ErrUnauthenticated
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
			if !auth.VerifyCSRFToken(p.CSRFToken, provided) {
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

func clearCookie(c *echo.Context, env, name, path string) {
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

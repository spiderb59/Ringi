package httpapi

import (
	"log/slog"
	"net/url"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/spiderb59/ringi/internal/reqid"
)

// requestIDMiddleware validates an inbound X-Request-Id or generates a canonical lowercase UUIDv4,
// writes it to the response header, and attaches it to the request context for downstream middleware,
// structured logging, audit rows, and pgx query tracer hooks.
func requestIDMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			req := c.Request()
			id, ok := reqid.Parse(req.Header.Get(echo.HeaderXRequestID))
			if !ok {
				id = reqid.New()
			}
			c.Response().Header().Set(echo.HeaderXRequestID, id)
			c.SetRequest(req.WithContext(reqid.WithID(req.Context(), id)))
			return next(c)
		}
	}
}

// requestLoggerMiddleware emits structured request logs using the canonical X-Request-Id from the
// response header after the handler runs, redacting sensitive query parameters so tokens or PII
// accidentally supplied on a URL query string never leak into access logs.
func requestLoggerMiddleware() echo.MiddlewareFunc {
	cfg := middleware.RequestLoggerConfig{
		HandleError:     true,
		LogMethod:       true,
		LogURI:          true,
		LogStatus:       true,
		LogLatency:      true,
		LogHost:         true,
		LogResponseSize: true,
		LogUserAgent:    true,
		LogRemoteIP:     true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			logger := c.Logger()
			if logger == nil {
				logger = slog.Default()
			}
			reqID := c.Response().Header().Get(echo.HeaderXRequestID)
			safeURI := v.URI
			if req := c.Request(); req != nil && req.URL != nil {
				safeURI = sanitizeLogURI(req.URL)
			}
			attrs := []slog.Attr{
				slog.String("method", v.Method),
				slog.String("uri", safeURI),
				slog.Int("status", v.Status),
				slog.Duration("latency", v.Latency),
				slog.String("host", v.Host),
				slog.Int64("bytes_out", v.ResponseSize),
				slog.String("user_agent", v.UserAgent),
				slog.String("remote_ip", v.RemoteIP),
				slog.String(reqid.AttrKey, reqID),
			}
			ctx := c.Request().Context()
			if v.Error != nil {
				attrs = append(attrs, slog.Any("error", v.Error))
				logger.LogAttrs(ctx, slog.LevelError, "REQUEST_ERROR", attrs...)
			} else {
				logger.LogAttrs(ctx, slog.LevelInfo, "REQUEST", attrs...)
			}
			return nil
		},
	}
	mw, err := cfg.ToMiddleware()
	if err != nil {
		panic(err)
	}
	return mw
}

func sanitizeLogURI(u *url.URL) string {
	if u == nil {
		return ""
	}
	if u.RawQuery == "" {
		return u.Path
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return u.Path + "?[REDACTED]"
	}
	for k := range q {
		if isSensitiveQueryKey(k) {
			q.Set(k, "[REDACTED]")
		}
	}
	return u.Path + "?" + q.Encode()
}

func isSensitiveQueryKey(key string) bool {
	lower := strings.ToLower(strings.TrimSpace(key))
	for _, marker := range []string{
		"token", "secret", "password", "passwd", "pwd", "code", "otp",
		"session", "csrf", "email", "key", "auth", "credential",
	} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

package httpapi

import (
	"log/slog"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/spiderb59/ringi/internal/reqid"
)

// requestIDMiddleware validates an inbound X-Request-Id or generates a canonical lowercase UUIDv4,
// writes it to the response header, and attaches it to the request context for downstream middleware
// and audit logging. It must be registered before middleware.Recover so every response carries the ID.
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
// response header after the handler runs, ensuring log lines and audit rows share one identifier.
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
			attrs := []slog.Attr{
				slog.String("method", v.Method),
				slog.String("uri", v.URI),
				slog.Int("status", v.Status),
				slog.Duration("latency", v.Latency),
				slog.String("host", v.Host),
				slog.Int64("bytes_out", v.ResponseSize),
				slog.String("user_agent", v.UserAgent),
				slog.String("remote_ip", v.RemoteIP),
				slog.String("request_id", reqID),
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

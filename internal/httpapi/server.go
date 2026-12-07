// Package httpapi wires Echo v5 routes, production middleware, error mapping, and embedded SPA serving.
package httpapi

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

const maxRequestBodyBytes int64 = 1 << 20 // 1 MiB cap per go-security.

// MetaInfo is the walking-skeleton payload returned by GET /api/v1/meta.
type MetaInfo struct {
	ProductName   string `json:"product_name"`
	Version       string `json:"version"`
	DefaultLocale string `json:"default_locale"`
}

// MetaStore is the narrow consumer-side interface required by the HTTP server in Unit 1.
type MetaStore interface {
	Ping(ctx context.Context) error
	GetMeta(ctx context.Context) (MetaInfo, error)
}

// Config configures HTTP middleware behavior without global state.
type Config struct {
	Version        string
	RequestTimeout time.Duration
	DevCORSOrigin  string
}

type apiErrorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// NewServer constructs the Echo v5 router with probes, /api/v1, and embedded SPA fallback.
func NewServer(store MetaStore, spaFS fs.FS, cfg Config) *echo.Echo {
	if cfg.Version == "" {
		cfg.Version = "dev"
	}
	if cfg.RequestTimeout <= 0 {
		cfg.RequestTimeout = 15 * time.Second
	}

	e := echo.New()
	e.HTTPErrorHandler = centralErrorHandler

	// Strict middleware order per go-http-production: recover -> request-id -> logging -> timeout.
	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(middleware.RequestLogger())
	e.Use(middleware.ContextTimeout(cfg.RequestTimeout))
	e.Use(middleware.BodyLimit(maxRequestBodyBytes))

	// Dev-only explicit CORS for Docker Swagger UI (:8081); disabled in production (same-origin).
	if cfg.DevCORSOrigin != "" && cfg.DevCORSOrigin != "*" {
		e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
			AllowOrigins:     []string{cfg.DevCORSOrigin},
			AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
			AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, "X-CSRF-Token"},
			AllowCredentials: true,
		}))
	}

	e.GET("/healthz", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	e.GET("/readyz", func(c *echo.Context) error {
		pctx, cancel := context.WithTimeout(c.Request().Context(), 1*time.Second)
		defer cancel()
		if err := store.Ping(pctx); err != nil {
			return echo.NewHTTPError(http.StatusServiceUnavailable, "unready")
		}
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	v1 := e.Group("/api/v1")
	v1.GET("/meta", func(c *echo.Context) error {
		ctx := c.Request().Context()
		meta, err := store.GetMeta(ctx)
		if err != nil {
			return err
		}
		if meta.Version == "" {
			meta.Version = cfg.Version
		}
		if meta.DefaultLocale == "" {
			meta.DefaultLocale = "ja"
		}
		return c.JSON(http.StatusOK, meta)
	})

	registerSPA(e, spaFS)
	return e
}

func centralErrorHandler(c *echo.Context, err error) {
	if resp, uErr := echo.UnwrapResponse(c.Response()); uErr == nil && resp.Committed {
		return
	}
	code := http.StatusInternalServerError
	errCode := "internal_error"
	msg := "internal server error"

	if sc := echo.StatusCode(err); sc != 0 {
		code = sc
		switch code {
		case http.StatusNotFound:
			errCode = "not_found"
			msg = "resource not found"
		case http.StatusRequestEntityTooLarge:
			errCode = "payload_too_large"
			msg = "request body exceeds maximum allowed size"
		case http.StatusServiceUnavailable:
			errCode = "unready"
			msg = "service unavailable"
		default:
			errCode = "http_error"
			msg = http.StatusText(code)
			var httpErr *echo.HTTPError
			if errors.As(err, &httpErr) && httpErr.Message != "" {
				msg = httpErr.Message
			}
		}
	} else {
		slog.ErrorContext(c.Request().Context(), "http internal error", slog.Any("err", err))
	}

	var body apiErrorBody
	body.Error.Code = errCode
	body.Error.Message = msg
	_ = c.JSON(code, body)
}

func registerSPA(e *echo.Echo, fsys fs.FS) {
	if fsys == nil {
		return
	}
	fileServer := http.FileServer(http.FS(fsys))
	e.GET("/*", func(c *echo.Context) error {
		p := strings.TrimPrefix(c.Request().URL.Path, "/")
		if strings.HasPrefix(p, "api/") || p == "api" {
			return echo.NewHTTPError(http.StatusNotFound, "not found")
		}
		if p != "" {
			if _, err := fs.Stat(fsys, p); err == nil {
				fileServer.ServeHTTP(c.Response(), c.Request())
				return nil
			}
		}
		return c.FileFS("index.html", fsys)
	})
}

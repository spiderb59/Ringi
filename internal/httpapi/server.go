// Package httpapi wires Echo v5 routes, production middleware, error mapping, and embedded SPA serving.
package httpapi

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/spiderb59/ringi/api"
)

const maxRequestBodyBytes int64 = 1 << 20 // 1 MiB cap per go-security.

var (
	// ErrUnauthenticated indicates the request lacks a valid authenticated session.
	ErrUnauthenticated = errors.New("unauthenticated")
	// ErrForbidden indicates the authenticated principal lacks the required role/permission.
	ErrForbidden = errors.New("forbidden")
	// ErrNotFound indicates a requested resource does not exist or is hidden by IDOR/gating rules.
	ErrNotFound = errors.New("not found")
)

// ValidationError represents a 422 Unprocessable Entity input validation failure.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e.Field == "" {
		return e.Message
	}
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Message)
}

// Principal represents the authenticated caller resolved by Authenticator.
type Principal struct {
	UserID string
	Roles  []string
}

// HasRole reports whether the principal holds the named role.
func (p Principal) HasRole(role string) bool {
	return slices.Contains(p.Roles, role)
}

// Authenticator resolves the calling Principal from an incoming HTTP request.
type Authenticator interface {
	Authenticate(r *http.Request) (Principal, error)
}

// MetaInfo is the payload returned by GET /api/v1/meta.
type MetaInfo struct {
	ProductName   string `json:"product_name"`
	Version       string `json:"version"`
	DefaultLocale string `json:"default_locale"`
	Environment   string `json:"environment"`
}

// MetaStore is the narrow consumer-side interface required for health and metadata endpoints.
type MetaStore interface {
	Ping(ctx context.Context) error
	GetMeta(ctx context.Context) (MetaInfo, error)
}

// GenerateTestdataInput is the validated input to DevToolsService.EnqueueGenerate.
type GenerateTestdataInput struct {
	Pattern string
	Count   int
	Seed    int64
	Clean   bool
	ActorID string
}

// GenerateTestdataOutput is returned with HTTP 202 Accepted when a generation job is enqueued.
type GenerateTestdataOutput struct {
	JobID   string `json:"job_id"`
	BatchID string `json:"batch_id"`
	Status  string `json:"status"`
}

// TestdataJobView represents an asynchronous generation job's status and progress.
type TestdataJobView struct {
	ID          string         `json:"id"`
	Type        string         `json:"type"`
	Status      string         `json:"status"`
	Progress    map[string]any `json:"progress"`
	Error       *string        `json:"error"`
	CreatedAt   time.Time      `json:"created_at"`
	StartedAt   *time.Time     `json:"started_at"`
	CompletedAt *time.Time     `json:"completed_at"`
}

// TestdataBatchView represents a single test-data generation batch.
type TestdataBatchView struct {
	ID             string         `json:"id"`
	JobID          *string        `json:"job_id"`
	Pattern        string         `json:"pattern"`
	Seed           int64          `json:"seed"`
	RequestedCount int            `json:"requested_count"`
	Counts         map[string]int `json:"counts"`
	Status         string         `json:"status"`
	CreatedAt      time.Time      `json:"created_at"`
	CompletedAt    *time.Time     `json:"completed_at"`
}

// DevToolsService executes gated admin test-data generation and batch cleanup operations.
type DevToolsService interface {
	EnqueueGenerate(ctx context.Context, in GenerateTestdataInput) (GenerateTestdataOutput, error)
	GetJob(ctx context.Context, jobID string) (TestdataJobView, error)
	ListBatches(ctx context.Context) ([]TestdataBatchView, error)
	DeleteBatch(ctx context.Context, batchID, actorID string) (int, error)
}

// Config configures HTTP middleware and gated routes without global state.
type Config struct {
	Environment     string
	Version         string
	RequestTimeout  time.Duration
	DevCORSOrigin   string
	TestdataEnabled bool
	DevTools        DevToolsService
	Authenticator   Authenticator
}

type apiErrorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type generateTestdataReq struct {
	Pattern string `json:"pattern"`
	Count   *int   `json:"count"`
	Seed    *int64 `json:"seed"`
	Clean   bool   `json:"clean"`
}

func (r generateTestdataReq) Validate() error {
	if strings.TrimSpace(r.Pattern) == "" {
		return &ValidationError{Field: "pattern", Message: "pattern is required"}
	}
	if r.Count != nil && *r.Count < 1 {
		return &ValidationError{Field: "count", Message: "count must be at least 1"}
	}
	return nil
}

// NewServer constructs the Echo v5 router with probes, /api/openapi.yaml, /api/v1, and embedded SPA fallback.
func NewServer(store MetaStore, spaFS fs.FS, cfg Config) *echo.Echo {
	if cfg.Environment == "" {
		cfg.Environment = "development"
	}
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

	// Each binary serves its embedded OpenAPI 3.1 contract per ADR-018 / QA Q4.
	e.GET("/api/openapi.yaml", func(c *echo.Context) error {
		return c.Blob(http.StatusOK, "application/yaml; charset=utf-8", api.OpenAPIYAML)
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
		meta.Environment = cfg.Environment
		return c.JSON(http.StatusOK, meta)
	})

	// Dev-Tools surface exists ONLY when TESTDATA_ENABLED=on; otherwise /api/* falls through to 404.
	if cfg.TestdataEnabled && cfg.DevTools != nil {
		registerDevToolsRoutes(v1, cfg.DevTools, cfg.Authenticator)
	}

	registerSPA(e, spaFS)
	return e
}

func registerDevToolsRoutes(v1 *echo.Group, svc DevToolsService, auth Authenticator) {
	devGroup := v1.Group("/admin/dev-tools/testdata")

	requireAdmin := func(c *echo.Context) (Principal, error) {
		if auth == nil {
			return Principal{}, ErrUnauthenticated
		}
		p, err := auth.Authenticate(c.Request())
		if err != nil {
			return Principal{}, ErrUnauthenticated
		}
		if !p.HasRole("admin") {
			return Principal{}, ErrForbidden
		}
		return p, nil
	}

	devGroup.POST("/generate", func(c *echo.Context) error {
		ctx := c.Request().Context()
		p, err := requireAdmin(c)
		if err != nil {
			return err
		}
		var req generateTestdataReq
		if err := c.Bind(&req); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
		}
		if err := req.Validate(); err != nil {
			return err
		}
		count := 1
		if req.Count != nil {
			count = *req.Count
		}
		seed := time.Now().UnixNano()
		if req.Seed != nil {
			seed = *req.Seed
		}
		out, err := svc.EnqueueGenerate(ctx, GenerateTestdataInput{
			Pattern: strings.TrimSpace(req.Pattern),
			Count:   count,
			Seed:    seed,
			Clean:   req.Clean,
			ActorID: p.UserID,
		})
		if err != nil {
			return err
		}
		return c.JSON(http.StatusAccepted, out)
	})

	devGroup.GET("/jobs/:jobId", func(c *echo.Context) error {
		ctx := c.Request().Context()
		if _, err := requireAdmin(c); err != nil {
			return err
		}
		job, err := svc.GetJob(ctx, c.Param("jobId"))
		if err != nil {
			return err
		}
		return c.JSON(http.StatusOK, job)
	})

	devGroup.GET("/batches", func(c *echo.Context) error {
		ctx := c.Request().Context()
		if _, err := requireAdmin(c); err != nil {
			return err
		}
		batches, err := svc.ListBatches(ctx)
		if err != nil {
			return err
		}
		if batches == nil {
			batches = []TestdataBatchView{}
		}
		return c.JSON(http.StatusOK, map[string]any{"batches": batches})
	})

	devGroup.DELETE("/batches/:batchId", func(c *echo.Context) error {
		ctx := c.Request().Context()
		p, err := requireAdmin(c)
		if err != nil {
			return err
		}
		deleted, err := svc.DeleteBatch(ctx, c.Param("batchId"), p.UserID)
		if err != nil {
			return err
		}
		return c.JSON(http.StatusOK, map[string]any{
			"batch_id":        c.Param("batchId"),
			"deleted_records": deleted,
		})
	})
}

func centralErrorHandler(c *echo.Context, err error) {
	if resp, uErr := echo.UnwrapResponse(c.Response()); uErr == nil && resp.Committed {
		return
	}
	code := http.StatusInternalServerError
	errCode := "internal_error"
	msg := "internal server error"

	var valErr *ValidationError
	switch {
	case errors.Is(err, ErrUnauthenticated):
		code = http.StatusUnauthorized
		errCode = "unauthenticated"
		msg = "authentication required"
	case errors.Is(err, ErrForbidden):
		code = http.StatusForbidden
		errCode = "forbidden"
		msg = "insufficient permissions"
	case errors.Is(err, ErrNotFound):
		code = http.StatusNotFound
		errCode = "not_found"
		msg = "resource not found"
	case errors.As(err, &valErr):
		code = http.StatusUnprocessableEntity
		errCode = "validation_error"
		msg = valErr.Error()
	default:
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
	}

	var body apiErrorBody
	body.Error.Code = errCode
	body.Error.Message = msg
	_ = c.JSON(code, body)
}

func registerSPA(e *echo.Echo, fsys fs.FS) {
	notFoundHandler := func(c *echo.Context) error {
		return echo.NewHTTPError(http.StatusNotFound, "not found")
	}
	e.Any("/api", notFoundHandler)
	e.Any("/api/*", notFoundHandler)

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

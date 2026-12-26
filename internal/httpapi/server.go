// Package httpapi wires Echo v5 routes, production middleware, error mapping, and embedded SPA serving.
package httpapi

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/spiderb59/ringi/api"
	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/testgen"
)

const maxRequestBodyBytes int64 = 1 << 20 // 1 MiB cap per go-security.

// ErrForbidden indicates the authenticated principal lacks the required role or RBAC permission.
var ErrForbidden = errors.New("forbidden")

// ValidationError represents a 422 Unprocessable Entity transport input validation failure.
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

// Authenticator resolves the calling Principal from an incoming HTTP request.
type Authenticator interface {
	Authenticate(r *http.Request) (auth.Principal, error)
}

// MetaStore is the narrow consumer-side interface required for readiness and system metadata endpoints.
type MetaStore interface {
	Ping(ctx context.Context) error
	GetMeta(ctx context.Context) (config.MetaInfo, error)
}

// DevToolsService executes gated admin test-data generation and batch cleanup operations.
type DevToolsService interface {
	EnqueueGenerate(ctx context.Context, in testgen.GenerateTestdataInput) (testgen.GenerateTestdataOutput, error)
	GetJob(ctx context.Context, jobID string) (testgen.TestdataJobView, error)
	ListBatches(ctx context.Context) ([]testgen.TestdataBatchView, error)
	DeleteBatch(ctx context.Context, batchID, actorID string) (int, error)
}

// Config configures HTTP middleware, narrow route handlers, and gated routes without global state.
type Config struct {
	Environment     string
	Version         string
	RequestTimeout  time.Duration
	DevCORSOrigin   string
	TestdataEnabled bool
	DevTools        DevToolsService
	Authenticator   Authenticator
	SessionVerifier SessionVerifier
	Handler         *Handler
	RateLimiter     *RateLimiter
}

type metaResp struct {
	ProductName   string `json:"product_name"`
	Version       string `json:"version"`
	DefaultLocale string `json:"default_locale"`
	Environment   string `json:"environment"`
}

type generateTestdataResp struct {
	JobID   string `json:"job_id"`
	BatchID string `json:"batch_id"`
	Status  string `json:"status"`
}

type testdataJobResp struct {
	ID          string         `json:"id"`
	Type        string         `json:"type"`
	Status      string         `json:"status"`
	Progress    map[string]any `json:"progress"`
	Error       *string        `json:"error"`
	CreatedAt   time.Time      `json:"created_at"`
	StartedAt   *time.Time     `json:"started_at"`
	CompletedAt *time.Time     `json:"completed_at"`
}

type testdataBatchResp struct {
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

type apiErrorDetail struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type apiErrorBody struct {
	Error struct {
		Code    string           `json:"code"`
		Message string           `json:"message"`
		Details []apiErrorDetail `json:"details,omitempty"`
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
	if cfg.Authenticator == nil && cfg.SessionVerifier != nil {
		cfg.Authenticator = NewSessionAuthenticator(cfg.SessionVerifier)
	}

	e := echo.New()
	e.HTTPErrorHandler = centralErrorHandler

	// Strict middleware order per go-http-production: request-id -> recover -> logging -> timeout.
	// Request ID and security headers sit before Recover so 401/404/5xx, timeouts, and recovered panics carry them.
	e.Use(requestIDMiddleware())
	e.Use(securityHeadersMiddleware())
	e.Use(middleware.Recover())
	e.Use(requestLoggerMiddleware())
	e.Use(middleware.ContextTimeout(cfg.RequestTimeout))
	e.Use(middleware.BodyLimit(maxRequestBodyBytes))

	if cfg.DevCORSOrigin != "" && cfg.DevCORSOrigin != "*" {
		e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
			AllowOrigins:     []string{cfg.DevCORSOrigin},
			AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
			AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, CSRFHeaderName},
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
	cfg.RateLimiter.recordRouteTier(http.MethodGet, "/api/v1/meta", RateLimitTierRead)
	v1.GET("/meta", func(c *echo.Context) error {
		ctx := c.Request().Context()
		meta, err := store.GetMeta(ctx)
		if err != nil {
			return err
		}
		ver := meta.Version
		if ver == "" {
			ver = cfg.Version
		}
		locale := meta.DefaultLocale
		if locale == "" {
			locale = "ja"
		}
		return c.JSON(http.StatusOK, metaResp{
			ProductName:   meta.ProductName,
			Version:       ver,
			DefaultLocale: locale,
			Environment:   cfg.Environment,
		})
	}, cfg.RateLimiter.Middleware(RateLimitTierRead))

	sessionGuard := requireSessionMiddleware(cfg.Authenticator)
	csrfGuard := requireCSRFMiddleware()

	if cfg.Handler != nil {
		h := *cfg.Handler
		h.env = cfg.Environment
		if h.hasAuthRoutes() {
			registerAuthRoutes(v1, &h, sessionGuard, csrfGuard, cfg.RateLimiter)
		}
		if h.hasOrgRoutes() {
			registerOrgRBACRoutes(v1, &h, sessionGuard, csrfGuard, cfg.RateLimiter)
		}
	}

	// Dev-Tools surface exists ONLY when TESTDATA_ENABLED=on; otherwise /api/* falls through to 404.
	if cfg.TestdataEnabled && cfg.DevTools != nil {
		registerDevToolsRoutes(v1, cfg.DevTools, cfg.Authenticator, cfg.RateLimiter)
	}

	registerSPA(e, spaFS)
	return e
}

func registerDevToolsRoutes(v1 *echo.Group, svc DevToolsService, authn Authenticator, rl *RateLimiter) {
	devGroup := v1.Group("/admin/dev-tools/testdata")
	mutLimit := rl.Middleware(RateLimitTierMutation)
	readLimit := rl.Middleware(RateLimitTierRead)

	requireAdmin := func(c *echo.Context, checkCSRF bool) (auth.Principal, error) {
		if authn == nil {
			return auth.Principal{}, auth.ErrUnauthenticated
		}
		p, err := authn.Authenticate(c.Request())
		if err != nil {
			return auth.Principal{}, auth.ErrUnauthenticated
		}
		if !p.HasRole("admin") {
			return auth.Principal{}, ErrForbidden
		}
		if checkCSRF {
			_, hasSessionCookie := readCookieValue(c.Request(), SessionCookieName)
			if len(p.CSRFTokenHash) > 0 || hasSessionCookie {
				if !auth.VerifyCSRFTokenHash(p.CSRFTokenHash, c.Request().Header.Get(CSRFHeaderName)) {
					return auth.Principal{}, ErrInvalidCSRF
				}
			}
		}
		return p, nil
	}

	rl.recordRouteTier(http.MethodPost, "/api/v1/admin/dev-tools/testdata/generate", RateLimitTierMutation)
	devGroup.POST("/generate", func(c *echo.Context) error {
		ctx := c.Request().Context()
		p, err := requireAdmin(c, true)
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
		out, err := svc.EnqueueGenerate(ctx, testgen.GenerateTestdataInput{
			Pattern: strings.TrimSpace(req.Pattern),
			Count:   count,
			Seed:    seed,
			Clean:   req.Clean,
			ActorID: p.UserID,
		})
		if err != nil {
			return err
		}
		return c.JSON(http.StatusAccepted, generateTestdataResp{
			JobID:   out.JobID,
			BatchID: out.BatchID,
			Status:  out.Status,
		})
	}, mutLimit)

	rl.recordRouteTier(http.MethodGet, "/api/v1/admin/dev-tools/testdata/jobs/:jobId", RateLimitTierRead)
	devGroup.GET("/jobs/:jobId", func(c *echo.Context) error {
		ctx := c.Request().Context()
		if _, err := requireAdmin(c, false); err != nil {
			return err
		}
		job, err := svc.GetJob(ctx, c.Param("jobId"))
		if err != nil {
			return err
		}
		return c.JSON(http.StatusOK, testdataJobResp{
			ID:          job.ID,
			Type:        job.Type,
			Status:      job.Status,
			Progress:    job.Progress,
			Error:       job.Error,
			CreatedAt:   job.CreatedAt,
			StartedAt:   job.StartedAt,
			CompletedAt: job.CompletedAt,
		})
	}, readLimit)

	rl.recordRouteTier(http.MethodGet, "/api/v1/admin/dev-tools/testdata/batches", RateLimitTierRead)
	devGroup.GET("/batches", func(c *echo.Context) error {
		ctx := c.Request().Context()
		if _, err := requireAdmin(c, false); err != nil {
			return err
		}
		batches, err := svc.ListBatches(ctx)
		if err != nil {
			return err
		}
		items := make([]testdataBatchResp, 0, len(batches))
		for _, b := range batches {
			items = append(items, testdataBatchResp{
				ID:             b.ID,
				JobID:          b.JobID,
				Pattern:        b.Pattern,
				Seed:           b.Seed,
				RequestedCount: b.RequestedCount,
				Counts:         b.Counts,
				Status:         b.Status,
				CreatedAt:      b.CreatedAt,
				CompletedAt:    b.CompletedAt,
			})
		}
		return c.JSON(http.StatusOK, map[string]any{"batches": items})
	}, readLimit)

	rl.recordRouteTier(http.MethodDelete, "/api/v1/admin/dev-tools/testdata/batches/:batchId", RateLimitTierMutation)
	devGroup.DELETE("/batches/:batchId", func(c *echo.Context) error {
		ctx := c.Request().Context()
		p, err := requireAdmin(c, true)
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
	}, mutLimit)
}

func readCookieValue(r *http.Request, name string) (string, bool) {
	if r == nil {
		return "", false
	}
	ck, err := r.Cookie(name)
	if err != nil || strings.TrimSpace(ck.Value) == "" {
		return "", false
	}
	return ck.Value, true
}

func centralErrorHandler(c *echo.Context, err error) {
	if resp, uErr := echo.UnwrapResponse(c.Response()); uErr == nil && resp.Committed {
		return
	}

	var tierConflictErr *org.TierLabelsConflictError
	if errors.As(err, &tierConflictErr) {
		_ = c.JSON(http.StatusConflict, map[string]any{
			"error": map[string]any{
				"code":            "conflict",
				"message":         tierConflictErr.Error(),
				"current_version": tierConflictErr.CurrentVersion,
			},
		})
		return
	}

	code, errCode, msg, details, logInternal := mapDomainError(err)
	if logInternal {
		slog.ErrorContext(c.Request().Context(), "http internal error", slog.Any("err", err))
	}

	var body apiErrorBody
	body.Error.Code = errCode
	body.Error.Message = msg
	body.Error.Details = details
	// Best-effort JSON error write; client socket disconnect cannot be recovered inside error handler.
	_ = c.JSON(code, body)
}

func mapDomainError(err error) (int, string, string, []apiErrorDetail, bool) {
	var httpValErr *ValidationError
	var orgValErr *org.ValidationError
	var authValErr *auth.ValidationError
	var testgenValErr *testgen.ValidationError

	switch {
	// --- 401 Unauthorized ---
	case errors.Is(err, auth.ErrInvalidCredentials):
		return http.StatusUnauthorized, "unauthenticated", "invalid email or password", nil, false
	case errors.Is(err, auth.ErrInvalidOTP):
		return http.StatusUnauthorized, "unauthenticated", "invalid verification code", nil, false
	case errors.Is(err, auth.ErrUnauthenticated),
		errors.Is(err, auth.ErrInvalidChallenge),
		errors.Is(err, auth.ErrChallengeExpired),
		errors.Is(err, auth.ErrChallengeConsumed),
		errors.Is(err, auth.ErrInvalidSessionToken),
		errors.Is(err, auth.ErrSessionExpired),
		errors.Is(err, auth.ErrSessionRevoked),
		errors.Is(err, auth.ErrUserInactive),
		errors.Is(err, auth.ErrPasskeyVerificationFailed),
		errors.Is(err, auth.ErrPasskeyCloned),
		errors.Is(err, auth.ErrPasskeyBackupInconsistent):
		return http.StatusUnauthorized, "unauthenticated", "authentication required", nil, false

	// --- 403 Forbidden (CSRF & RBAC) ---
	case errors.Is(err, ErrInvalidCSRF), errors.Is(err, auth.ErrInvalidCSRFToken):
		return http.StatusForbidden, "csrf_invalid", "missing or invalid csrf token", nil, false
	case errors.Is(err, ErrForbidden):
		return http.StatusForbidden, "forbidden", "insufficient permissions", nil, false

	// --- 404 Not Found (including owner/IDOR non-enumeration) ---
	case errors.Is(err, auth.ErrNotFound), errors.Is(err, auth.ErrPasskeyNotFound):
		return http.StatusNotFound, "not_found", "resource not found", nil, false

	// --- 429 Too Many Requests (OTP lockout & resend cooldown) ---
	case errors.Is(err, auth.ErrChallengeLockedOut):
		return http.StatusTooManyRequests, "rate_limited", "maximum verification attempts exceeded", nil, false
	case errors.Is(err, auth.ErrResendCooldown), errors.Is(err, auth.ErrResendRateLimited):
		return http.StatusTooManyRequests, "rate_limited", "verification code resend rate limit active", nil, false
	case errors.Is(err, auth.ErrAccountThrottled):
		return http.StatusTooManyRequests, "rate_limited", "too many requests", nil, false

	// --- 409 Conflict (uniqueness, in-use RESTRICT, system role, last active admin, zero passkeys) ---
	case errors.Is(err, auth.ErrDuplicateEmail):
		return http.StatusConflict, "conflict", "email already exists", nil, false
	case errors.Is(err, org.ErrDuplicateDepartmentCode):
		return http.StatusConflict, "conflict", "department code already exists", nil, false
	case errors.Is(err, org.ErrDuplicateRoleCode):
		return http.StatusConflict, "conflict", "role code already exists", nil, false
	case errors.Is(err, auth.ErrDuplicatePasskeyCredential):
		return http.StatusConflict, "conflict", "passkey credential already registered", nil, false
	case errors.Is(err, org.ErrDepartmentInUse):
		return http.StatusConflict, "conflict", "department cannot be deleted while users belong to it", nil, false
	case errors.Is(err, org.ErrRoleInUse):
		return http.StatusConflict, "conflict", "role cannot be deleted while assigned to users", nil, false
	case errors.Is(err, org.ErrSystemRoleProtected):
		return http.StatusConflict, "conflict", "system role is protected", nil, false
	case errors.Is(err, org.ErrLastActiveAdmin):
		return http.StatusConflict, "conflict", "cannot remove or deactivate the last active rbac administrator", nil, false
	case errors.Is(err, auth.ErrNoPasskeysEnrolled):
		return http.StatusConflict, "conflict", "no passkeys enrolled for user", nil, false
	case errors.Is(err, auth.ErrPasswordConflict):
		return http.StatusConflict, "conflict", "password was changed concurrently", nil, false
	case errors.Is(err, org.ErrConflict):
		return http.StatusConflict, "conflict", "resource conflict", nil, false

	// --- 422 Unprocessable Entity (structured validation & hierarchy invariants) ---
	case errors.As(err, &httpValErr):
		return http.StatusUnprocessableEntity, "validation_error", httpValErr.Error(), singleFieldDetail(httpValErr.Field, httpValErr.Message), false
	case errors.As(err, &orgValErr):
		return http.StatusUnprocessableEntity, "validation_error", orgValErr.Error(), singleFieldDetail(orgValErr.Field, orgValErr.Message), false
	case errors.As(err, &authValErr):
		return http.StatusUnprocessableEntity, "validation_error", authValErr.Error(), singleFieldDetail(authValErr.Field, authValErr.Message), false
	case errors.As(err, &testgenValErr):
		return http.StatusUnprocessableEntity, "validation_error", testgenValErr.Error(), singleFieldDetail(testgenValErr.Field, testgenValErr.Message), false
	case errors.Is(err, org.ErrInvalidTier):
		return http.StatusUnprocessableEntity, "validation_error", "invalid department tier", singleFieldDetail("department_tier", "invalid department tier"), false
	case errors.Is(err, org.ErrSelfReport):
		return http.StatusUnprocessableEntity, "validation_error", "user cannot report to themselves", singleFieldDetail("reports_to_id", "user cannot report to themselves"), false
	case errors.Is(err, org.ErrManagerNotFound):
		return http.StatusUnprocessableEntity, "validation_error", "manager not found", singleFieldDetail("reports_to_id", "manager not found"), false
	case errors.Is(err, org.ErrInactiveManager):
		return http.StatusUnprocessableEntity, "validation_error", "manager must be active", singleFieldDetail("reports_to_id", "manager must be active"), false
	case errors.Is(err, org.ErrCrossDepartmentManager):
		return http.StatusUnprocessableEntity, "validation_error", "manager must belong to the same department", singleFieldDetail("reports_to_id", "manager must belong to the same department"), false
	case errors.Is(err, org.ErrInvalidTierOrder):
		return http.StatusUnprocessableEntity, "validation_error", "manager tier must rank strictly above user tier", singleFieldDetail("reports_to_id", "manager tier must rank strictly above user tier"), false
	case errors.Is(err, org.ErrHierarchyCycle):
		return http.StatusUnprocessableEntity, "validation_error", "reports_to relationship creates a cycle", singleFieldDetail("reports_to_id", "reports_to relationship creates a cycle"), false
	case errors.Is(err, org.ErrInvalidPrimaryLeader):
		return http.StatusUnprocessableEntity, "validation_error", "primary leader must be an active member of the department with the required tier", nil, false
	case errors.Is(err, org.ErrInvalidReference):
		return http.StatusUnprocessableEntity, "validation_error", "referenced resource does not exist", nil, false
	case errors.Is(err, auth.ErrInvalidChallengeKind), errors.Is(err, auth.ErrInvalidAuthMethod):
		return http.StatusUnprocessableEntity, "validation_error", "invalid authentication parameters", nil, false

	// --- 503 Service Unavailable ---
	case errors.Is(err, auth.ErrPasskeysUnavailable):
		return http.StatusServiceUnavailable, "unready", "service unavailable", nil, false
	case errors.Is(err, auth.ErrPasswordHashBusy):
		return http.StatusServiceUnavailable, "service_busy", "authentication service busy", nil, false
	}

	if sc := echo.StatusCode(err); sc != 0 {
		switch sc {
		case http.StatusBadRequest:
			return sc, "bad_request", "invalid request body", nil, false
		case http.StatusNotFound:
			return sc, "not_found", "resource not found", nil, false
		case http.StatusTooManyRequests:
			return sc, "rate_limited", "too many requests", nil, false
		case http.StatusRequestEntityTooLarge:
			return sc, "payload_too_large", "request body exceeds maximum allowed size", nil, false
		case http.StatusServiceUnavailable:
			return sc, "unready", "service unavailable", nil, false
		default:
			msg := http.StatusText(sc)
			var httpErr *echo.HTTPError
			if errors.As(err, &httpErr) && httpErr.Message != "" {
				msg = httpErr.Message
			}
			return sc, "http_error", msg, nil, sc >= 500
		}
	}

	return http.StatusInternalServerError, "internal_error", "internal server error", nil, true
}

func singleFieldDetail(field, message string) []apiErrorDetail {
	if field == "" {
		return nil
	}
	return []apiErrorDetail{{Field: field, Message: message}}
}

func registerSPA(e *echo.Echo, fsys fs.FS) {
	notFoundHandler := func(_ *echo.Context) error {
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

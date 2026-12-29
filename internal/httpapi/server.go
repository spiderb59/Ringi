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
	"github.com/spiderb59/ringi/internal/catalog"
	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/locale"
	"github.com/spiderb59/ringi/internal/notify"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/reason"
	"github.com/spiderb59/ringi/internal/testgen"
	"github.com/spiderb59/ringi/internal/workflow"
)

const maxRequestBodyBytes int64 = 1 << 20 // 1 MiB cap per go-security.

// ErrForbidden indicates the authenticated principal lacks the required role or RBAC permission.
var ErrForbidden = errors.New("forbidden")

// ValidationError represents a 422 Unprocessable Entity transport input validation failure.
type ValidationError struct {
	Field   string
	Reason  reason.Reason
	Params  reason.Params
	Message string
}

// EffectiveReason returns Reason when set, otherwise reason.InvalidValue.
func (e *ValidationError) EffectiveReason() reason.Reason {
	if e.Reason != "" {
		return e.Reason
	}
	return reason.InvalidValue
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
	Metrics         *MetricsCollector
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
	Field   string        `json:"field"`
	Reason  reason.Reason `json:"reason"`
	Params  reason.Params `json:"params,omitempty"`
	Message string        `json:"message"`
}

type apiErrorBody struct {
	Error struct {
		Code    string           `json:"code"`
		Reason  reason.Reason    `json:"reason"`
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
		return &ValidationError{Field: "pattern", Reason: reason.Required, Message: "pattern is required"}
	}
	if r.Count != nil && *r.Count < 1 {
		return &ValidationError{Field: "count", Reason: reason.OutOfRange, Params: reason.Params{"min": 1}, Message: "count must be at least 1"}
	}
	return nil
}

// readyzPingTimeout bounds the database ping performed by GET /readyz.
const readyzPingTimeout = 1 * time.Second

// NewServer constructs the Echo v5 router with probes, /api/openapi.yaml, /api/v1, and embedded SPA fallback.
func NewServer(store MetaStore, spaFS fs.FS, cfg Config) *echo.Echo {
	if cfg.Environment == "" {
		cfg.Environment = "development"
	}
	if cfg.Version == "" {
		cfg.Version = "dev"
	}
	if cfg.RequestTimeout <= 0 {
		cfg.RequestTimeout = config.DefaultRequestTimeout
	}
	if cfg.Authenticator == nil && cfg.SessionVerifier != nil {
		cfg.Authenticator = NewSessionAuthenticator(cfg.SessionVerifier)
	}

	e := echo.New()
	e.HTTPErrorHandler = centralErrorHandler

	// Strict middleware order per go-http-production: request-id -> recover -> logging -> timeout.
	// Request ID, security headers, and RED metrics sit before Recover so 401/404/5xx, timeouts,
	// and recovered panics carry them.
	e.Use(requestIDMiddleware())
	e.Use(securityHeadersMiddleware(cfg.Environment))
	if cfg.Metrics != nil {
		e.Use(cfg.Metrics.Middleware())
	}
	e.Use(middleware.Recover())
	e.Use(requestLoggerMiddleware())
	e.Use(blockPublicMetricsMiddleware())
	e.Use(middleware.ContextTimeout(cfg.RequestTimeout))
	e.Use(bodyLimitMiddleware(maxRequestBodyBytes))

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
		pctx, cancel := context.WithTimeout(c.Request().Context(), readyzPingTimeout)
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
	cfg.RateLimiter.route(v1, "/api/v1", http.MethodGet, "/meta", RateLimitTierRead, func(c *echo.Context) error {
		ctx := c.Request().Context()
		meta, err := store.GetMeta(ctx)
		if err != nil {
			return err
		}
		ver := meta.Version
		if ver == "" {
			ver = cfg.Version
		}
		defLocale := meta.DefaultLocale
		if defLocale == "" {
			defLocale = string(locale.Default)
		}
		return c.JSON(http.StatusOK, metaResp{
			ProductName:   meta.ProductName,
			Version:       ver,
			DefaultLocale: defLocale,
			Environment:   cfg.Environment,
		})
	})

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
		if h.hasCatalogRoutes() {
			registerCatalogRoutes(v1, &h, sessionGuard, csrfGuard, cfg.RateLimiter)
		}
		if h.hasWorkflowRoutes() {
			registerWorkflowRoutes(v1, &h, sessionGuard, csrfGuard, cfg.RateLimiter)
		}
		if h.hasNotifyRoutes() {
			registerNotifyRoutes(v1, &h, sessionGuard, csrfGuard, cfg.RateLimiter)
		}
		if h.hasOpsAuditRoutes() {
			registerOpsAuditRoutes(v1, &h, sessionGuard, csrfGuard, cfg.RateLimiter)
		}
	}

	// Dev-Tools surface exists ONLY when TESTDATA_ENABLED=on; otherwise /api/* falls through to 404.
	if cfg.TestdataEnabled && cfg.DevTools != nil {
		registerDevToolsRoutes(v1, cfg.DevTools, sessionGuard, csrfGuard, cfg.RateLimiter)
	}

	registerSPA(e, spaFS)
	return e
}

func registerDevToolsRoutes(v1 *echo.Group, svc DevToolsService, sessionGuard, csrfGuard echo.MiddlewareFunc, rl *RateLimiter) {
	devGroup := v1.Group("/admin/dev-tools/testdata")
	const devPrefix = "/api/v1/admin/dev-tools/testdata"
	adminGuard := requireRoleMiddleware(org.RoleCodeAdmin)

	rl.route(devGroup, devPrefix, http.MethodPost, "/generate", RateLimitTierMutation, func(c *echo.Context) error {
		ctx := c.Request().Context()
		p, err := mustPrincipal(c)
		if err != nil {
			return err
		}
		var req generateTestdataReq
		if err := bindJSON(c, &req); err != nil {
			return err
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
	}, sessionGuard, csrfGuard, adminGuard)

	rl.route(devGroup, devPrefix, http.MethodGet, "/jobs/:jobId", RateLimitTierRead, func(c *echo.Context) error {
		ctx := c.Request().Context()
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
	}, sessionGuard, adminGuard)

	rl.route(devGroup, devPrefix, http.MethodGet, "/batches", RateLimitTierRead, func(c *echo.Context) error {
		ctx := c.Request().Context()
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
	}, sessionGuard, adminGuard)

	rl.route(devGroup, devPrefix, http.MethodDelete, "/batches/:batchId", RateLimitTierMutation, func(c *echo.Context) error {
		ctx := c.Request().Context()
		p, err := mustPrincipal(c)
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
	}, sessionGuard, csrfGuard, adminGuard)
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
				"reason":          reason.Conflict,
				"message":         tierConflictErr.Error(),
				"current_version": tierConflictErr.CurrentVersion,
			},
		})
		return
	}

	code, errCode, errReason, msg, details, logInternal := mapDomainError(err)
	if logInternal {
		slog.ErrorContext(c.Request().Context(), "http internal error", slog.Any("err", err))
	}

	var body apiErrorBody
	body.Error.Code = errCode
	body.Error.Reason = errReason
	body.Error.Message = msg
	body.Error.Details = details
	// Best-effort JSON error write; client socket disconnect cannot be recovered inside error handler.
	_ = c.JSON(code, body)
}

type sentinelErrorRule struct {
	target error
	status int
	code   string
	reason reason.Reason
	msg    string
	field  string
}

// sentinelMappings is the single table mapping domain/transport sentinel errors to HTTP responses.
// Checked in order via errors.Is; security-sensitive auth checks deliberately map to generic reasons.
var sentinelMappings = []sentinelErrorRule{
	// --- 401 Unauthorized ---
	{auth.ErrInvalidCredentials, http.StatusUnauthorized, "unauthenticated", reason.InvalidCredentials, "invalid email or password", ""},
	{auth.ErrInvalidOTP, http.StatusUnauthorized, "unauthenticated", reason.InvalidCode, "invalid verification code", ""},
	{auth.ErrUnauthenticated, http.StatusUnauthorized, "unauthenticated", reason.Unauthenticated, "authentication required", ""},
	{auth.ErrInvalidChallenge, http.StatusUnauthorized, "unauthenticated", reason.Unauthenticated, "authentication required", ""},
	{auth.ErrChallengeExpired, http.StatusUnauthorized, "unauthenticated", reason.Unauthenticated, "authentication required", ""},
	{auth.ErrChallengeConsumed, http.StatusUnauthorized, "unauthenticated", reason.Unauthenticated, "authentication required", ""},
	{auth.ErrInvalidSessionToken, http.StatusUnauthorized, "unauthenticated", reason.Unauthenticated, "authentication required", ""},
	{auth.ErrSessionExpired, http.StatusUnauthorized, "unauthenticated", reason.Unauthenticated, "authentication required", ""},
	{auth.ErrSessionRevoked, http.StatusUnauthorized, "unauthenticated", reason.Unauthenticated, "authentication required", ""},
	{auth.ErrUserInactive, http.StatusUnauthorized, "unauthenticated", reason.Unauthenticated, "authentication required", ""},
	{auth.ErrPasskeyVerificationFailed, http.StatusUnauthorized, "unauthenticated", reason.Unauthenticated, "authentication required", ""},
	{auth.ErrPasskeyCloned, http.StatusUnauthorized, "unauthenticated", reason.Unauthenticated, "authentication required", ""},
	{auth.ErrPasskeyBackupInconsistent, http.StatusUnauthorized, "unauthenticated", reason.Unauthenticated, "authentication required", ""},

	// --- 403 Forbidden (CSRF & RBAC) ---
	{ErrInvalidCSRF, http.StatusForbidden, "csrf_invalid", reason.Forbidden, "missing or invalid csrf token", ""},
	{auth.ErrInvalidCSRFToken, http.StatusForbidden, "csrf_invalid", reason.Forbidden, "missing or invalid csrf token", ""},
	{ErrForbidden, http.StatusForbidden, "forbidden", reason.Forbidden, "insufficient permissions", ""},
	{org.ErrForbidden, http.StatusForbidden, "forbidden", reason.Forbidden, "insufficient permissions", ""},
	{catalog.ErrForbidden, http.StatusForbidden, "forbidden", reason.Forbidden, "insufficient permissions", ""},
	{workflow.ErrForbidden, http.StatusForbidden, "forbidden", reason.Forbidden, "insufficient permissions", ""},
	{notify.ErrForbidden, http.StatusForbidden, "forbidden", reason.Forbidden, "insufficient permissions", ""},
	{workflow.ErrNotActiveAssignee, http.StatusForbidden, "forbidden", reason.Forbidden, "caller is not the active step assignee", ""},

	// --- 404 Not Found (including owner/IDOR non-enumeration) ---
	{auth.ErrNotFound, http.StatusNotFound, "not_found", reason.NotFound, "resource not found", ""},
	{auth.ErrPasskeyNotFound, http.StatusNotFound, "not_found", reason.NotFound, "resource not found", ""},
	{catalog.ErrNotFound, http.StatusNotFound, "not_found", reason.NotFound, "resource not found", ""},
	{workflow.ErrNotFound, http.StatusNotFound, "not_found", reason.NotFound, "resource not found", ""},
	{notify.ErrNotFound, http.StatusNotFound, "not_found", reason.NotFound, "resource not found", ""},

	// --- 429 Too Many Requests (OTP lockout & resend cooldown) ---
	{auth.ErrChallengeLockedOut, http.StatusTooManyRequests, "rate_limited", reason.TooManyAttempts, "maximum verification attempts exceeded", ""},
	{auth.ErrResendCooldown, http.StatusTooManyRequests, "rate_limited", reason.ResendCooldown, "verification code resend rate limit active", ""},
	{auth.ErrResendRateLimited, http.StatusTooManyRequests, "rate_limited", reason.ResendLimitReached, "verification code resend rate limit active", ""},
	{auth.ErrAccountThrottled, http.StatusTooManyRequests, "rate_limited", reason.RateLimited, "too many requests", ""},

	// --- 409 Conflict ---
	{auth.ErrDuplicateEmail, http.StatusConflict, "conflict", reason.EmailTaken, "email already exists", ""},
	{org.ErrDuplicateDepartmentCode, http.StatusConflict, "conflict", reason.DepartmentCodeTaken, "department code already exists", ""},
	{org.ErrDuplicateRoleCode, http.StatusConflict, "conflict", reason.RoleCodeTaken, "role code already exists", ""},
	{auth.ErrDuplicatePasskeyCredential, http.StatusConflict, "conflict", reason.PasskeyAlreadyRegistered, "passkey credential already registered", ""},
	{org.ErrDepartmentInUse, http.StatusConflict, "conflict", reason.DepartmentInUse, "department cannot be deleted while users belong to it", ""},
	{org.ErrRoleInUse, http.StatusConflict, "conflict", reason.RoleInUse, "role cannot be deleted while assigned to users", ""},
	{org.ErrSystemRoleProtected, http.StatusConflict, "conflict", reason.SystemRoleProtected, "system role is protected", ""},
	{org.ErrLastActiveAdmin, http.StatusConflict, "conflict", reason.LastActiveAdmin, "cannot remove or deactivate the last active rbac administrator", ""},
	{auth.ErrNoPasskeysEnrolled, http.StatusConflict, "conflict", reason.NoPasskeysEnrolled, "no passkeys enrolled for user", ""},
	{auth.ErrPasswordConflict, http.StatusConflict, "conflict", reason.Conflict, "password was changed concurrently", ""},
	{org.ErrConflict, http.StatusConflict, "conflict", reason.Conflict, "resource conflict", ""},
	{catalog.ErrConflict, http.StatusConflict, "conflict", reason.Conflict, "resource conflict", ""},
	{catalog.ErrRequestTypeInUse, http.StatusConflict, "conflict", reason.Conflict, "request type cannot be deleted while referenced", ""},
	{workflow.ErrConflict, http.StatusConflict, "conflict", reason.Conflict, "workflow conflict", ""},
	{notify.ErrConflict, http.StatusConflict, "conflict", reason.Conflict, "conflict", ""},
	{workflow.ErrInvalidTransition, http.StatusConflict, "conflict", reason.Conflict, "invalid workflow transition", ""},
	{workflow.ErrNotDecided, http.StatusConflict, "conflict", reason.Conflict, "request is not decided yet", ""},

	// --- 422 Unprocessable Entity (domain & hierarchy sentinels) ---
	{catalog.ErrSelfApproval, http.StatusUnprocessableEntity, "validation_error", reason.InvalidValue, "resolved approver matches applicant", "steps"},
	{catalog.ErrNoEligibleApprover, http.StatusUnprocessableEntity, "validation_error", reason.InvalidValue, "no eligible active approver found", "steps"},
	{org.ErrInvalidTier, http.StatusUnprocessableEntity, "validation_error", reason.InvalidTier, "invalid department tier", "department_tier"},
	{org.ErrSelfReport, http.StatusUnprocessableEntity, "validation_error", reason.SelfReport, "user cannot report to themselves", "reports_to_id"},
	{org.ErrManagerNotFound, http.StatusUnprocessableEntity, "validation_error", reason.ManagerNotFound, "manager not found", "reports_to_id"},
	{org.ErrInactiveManager, http.StatusUnprocessableEntity, "validation_error", reason.ManagerInactive, "manager must be active", "reports_to_id"},
	{org.ErrCrossDepartmentManager, http.StatusUnprocessableEntity, "validation_error", reason.ManagerOtherDepartment, "manager must belong to the same department", "reports_to_id"},
	{org.ErrInvalidTierOrder, http.StatusUnprocessableEntity, "validation_error", reason.ManagerTierTooLow, "manager tier must rank strictly above user tier", "reports_to_id"},
	{org.ErrHierarchyCycle, http.StatusUnprocessableEntity, "validation_error", reason.ReportsToCycle, "reports_to relationship creates a cycle", "reports_to_id"},
	{org.ErrInvalidPrimaryLeader, http.StatusUnprocessableEntity, "validation_error", reason.InvalidPrimaryLeader, "primary leader must be an active member of the department with the required tier", ""},
	{org.ErrInvalidReference, http.StatusUnprocessableEntity, "validation_error", reason.InvalidReference, "referenced resource does not exist", ""},
	{auth.ErrInvalidChallengeKind, http.StatusUnprocessableEntity, "validation_error", reason.InvalidValue, "invalid authentication parameters", ""},
	{auth.ErrInvalidAuthMethod, http.StatusUnprocessableEntity, "validation_error", reason.InvalidValue, "invalid authentication parameters", ""},

	// --- 503 Service Unavailable ---
	{auth.ErrPasskeysUnavailable, http.StatusServiceUnavailable, "unready", reason.InternalError, "service unavailable", ""},
	{auth.ErrPasswordHashBusy, http.StatusServiceUnavailable, "service_busy", reason.InternalError, "authentication service busy", ""},
}

func mapDomainError(err error) (int, string, reason.Reason, string, []apiErrorDetail, bool) {
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		return http.StatusRequestEntityTooLarge, "payload_too_large", reason.PayloadTooLarge, "request body exceeds maximum allowed size", nil, false
	}

	var httpValErr *ValidationError
	if errors.As(err, &httpValErr) {
		r := httpValErr.EffectiveReason()
		return http.StatusUnprocessableEntity, "validation_error", r, httpValErr.Error(), singleFieldDetail(httpValErr.Field, r, httpValErr.Params, httpValErr.Message), false
	}
	var orgValErr *org.ValidationError
	if errors.As(err, &orgValErr) {
		r := orgValErr.EffectiveReason()
		return http.StatusUnprocessableEntity, "validation_error", r, orgValErr.Error(), singleFieldDetail(orgValErr.Field, r, orgValErr.Params, orgValErr.Message), false
	}
	var authValErr *auth.ValidationError
	if errors.As(err, &authValErr) {
		r := authValErr.EffectiveReason()
		return http.StatusUnprocessableEntity, "validation_error", r, authValErr.Error(), singleFieldDetail(authValErr.Field, r, authValErr.Params, authValErr.Message), false
	}
	var testgenValErr *testgen.ValidationError
	if errors.As(err, &testgenValErr) {
		r := testgenValErr.EffectiveReason()
		return http.StatusUnprocessableEntity, "validation_error", r, testgenValErr.Error(), singleFieldDetail(testgenValErr.Field, r, testgenValErr.Params, testgenValErr.Message), false
	}
	var catalogValErr *catalog.ValidationError
	if errors.As(err, &catalogValErr) {
		r := reason.InvalidValue
		return http.StatusUnprocessableEntity, "validation_error", r, catalogValErr.Error(), singleFieldDetail(catalogValErr.Field, r, nil, catalogValErr.Message), false
	}
	var nValErr *notify.ValidationError
	if errors.As(err, &nValErr) {
		r := reason.InvalidValue
		return http.StatusUnprocessableEntity, "validation_error", r, nValErr.Error(), singleFieldDetail(nValErr.Field, r, nil, nValErr.Message), false
	}
	var wfValErr *workflow.ValidationError
	if errors.As(err, &wfValErr) {
		r := reason.InvalidValue
		return http.StatusUnprocessableEntity, "validation_error", r, wfValErr.Error(), singleFieldDetail(wfValErr.Field, r, nil, wfValErr.Message), false
	}

	for _, rule := range sentinelMappings {
		if errors.Is(err, rule.target) {
			return rule.status, rule.code, rule.reason, rule.msg, singleFieldDetail(rule.field, rule.reason, nil, rule.msg), false
		}
	}

	if sc := echo.StatusCode(err); sc != 0 {
		switch sc {
		case http.StatusBadRequest:
			return sc, "bad_request", reason.InvalidValue, "invalid request body", nil, false
		case http.StatusNotFound:
			return sc, "not_found", reason.NotFound, "resource not found", nil, false
		case http.StatusTooManyRequests:
			return sc, "rate_limited", reason.RateLimited, "too many requests", nil, false
		case http.StatusRequestEntityTooLarge:
			return sc, "payload_too_large", reason.PayloadTooLarge, "request body exceeds maximum allowed size", nil, false
		case http.StatusServiceUnavailable:
			return sc, "unready", reason.InternalError, "service unavailable", nil, false
		default:
			msg := http.StatusText(sc)
			var httpErr *echo.HTTPError
			if errors.As(err, &httpErr) && httpErr.Message != "" {
				msg = httpErr.Message
			}
			r := reason.InternalError
			if sc < 500 {
				r = reason.InvalidValue
			}
			return sc, "http_error", r, msg, nil, sc >= 500
		}
	}

	return http.StatusInternalServerError, "internal_error", reason.InternalError, "internal server error", nil, true
}

func singleFieldDetail(field string, r reason.Reason, params reason.Params, message string) []apiErrorDetail {
	if field == "" {
		return nil
	}
	return []apiErrorDetail{{Field: field, Reason: r, Params: params, Message: message}}
}

func blockPublicMetricsMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			p := c.Request().URL.Path
			if p == "/metrics" || strings.HasPrefix(p, "/metrics/") {
				return echo.NewHTTPError(http.StatusNotFound, "not found")
			}
			return next(c)
		}
	}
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

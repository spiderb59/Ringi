package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/docs"
	"github.com/spiderb59/ringi/internal/audit"
	"github.com/spiderb59/ringi/internal/opsdash"
	"github.com/spiderb59/ringi/internal/org"
)

// OpsAuditFlow defines the consumer-side interface for Audit Explorer, Ops Dashboard, and Reminder sweep.
type OpsAuditFlow interface {
	ListAuditEvents(ctx context.Context, eventType, entityType, actorID, departmentID string, limit, offset int) (opsdash.AuditEventPage, error)
	ExportAuditEvents(ctx context.Context, actorID, eventType, entityType, filterActorID, departmentID string) ([]audit.EventRow, error)
	GetOpsSummary(ctx context.Context) (opsdash.OpsSummary, error)
	TriggerReminderSweep(ctx context.Context) (int, error)
}

var embeddedDocsReader = opsdash.NewDocsReader(docs.FS)

func (h *Handler) listAuditEvents(c *echo.Context) error {
	limit, offset := parsePageParams(c)
	page, err := h.OpsAudit.ListAuditEvents(
		c.Request().Context(),
		c.QueryParam("event_type"),
		c.QueryParam("entity_type"),
		c.QueryParam("actor_id"),
		c.QueryParam("department_id"),
		limit,
		offset,
	)
	if err != nil {
		return err
	}
	items := make([]map[string]any, 0, len(page.Events))
	for _, e := range page.Events {
		var meta map[string]any
		if e.MetadataJSON != "" {
			if err := json.Unmarshal([]byte(e.MetadataJSON), &meta); err != nil {
				return errors.Join(errors.New("decode audit event metadata"), err)
			}
		}
		if meta == nil {
			meta = map[string]any{}
		}
		var actorPtr, onBehalfPtr, deptPtr, reqPtr *string
		if e.ActorID != "" {
			v := e.ActorID
			actorPtr = &v
		}
		if e.OnBehalfOfID != "" {
			v := e.OnBehalfOfID
			onBehalfPtr = &v
		}
		if e.DepartmentID != "" {
			v := e.DepartmentID
			deptPtr = &v
		}
		if e.RequestID != "" {
			v := e.RequestID
			reqPtr = &v
		}
		items = append(items, map[string]any{
			"public_id":       e.PublicID,
			"occurred_at":     e.OccurredAt,
			"actor_kind":      e.ActorKind,
			"actor_id":        actorPtr,
			"on_behalf_of_id": onBehalfPtr,
			"department_id":   deptPtr,
			"event_type":      e.EventType,
			"entity_type":     e.EntityType,
			"entity_id":       e.EntityID,
			"request_id":      reqPtr,
			"metadata":        meta,
		})
	}
	return c.JSON(http.StatusOK, map[string]any{
		"events": items,
		"total":  page.Total,
		"limit":  page.Limit,
		"offset": page.Offset,
	})
}

func (h *Handler) exportAuditEventsCSV(c *echo.Context) error {
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	rows, err := h.OpsAudit.ExportAuditEvents(
		c.Request().Context(),
		p.UserID,
		c.QueryParam("event_type"),
		c.QueryParam("entity_type"),
		c.QueryParam("actor_id"),
		c.QueryParam("department_id"),
	)
	if err != nil {
		return err
	}
	res := c.Response()
	res.Header().Set(echo.HeaderContentType, "text/csv; charset=utf-8")
	res.Header().Set(echo.HeaderContentDisposition, `attachment; filename="audit-events.csv"`)
	res.WriteHeader(http.StatusOK)
	return audit.WriteCSV(res, rows)
}

func (h *Handler) getOpsSummary(c *echo.Context) error {
	summary, err := h.OpsAudit.GetOpsSummary(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{
		"in_review_requests":          summary.InReviewRequests,
		"stale_steps":                 summary.StaleSteps,
		"departments_missing_leaders": summary.DepartmentsMissingLeaders,
		"active_users":                summary.ActiveUsers,
		"audit_event_count":           summary.AuditEventCount,
	})
}

func (h *Handler) triggerReminderSweep(c *echo.Context) error {
	dispatched, err := h.OpsAudit.TriggerReminderSweep(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"dispatched": dispatched})
}

func (h *Handler) listAdminDocs(c *echo.Context) error {
	lang := c.QueryParam("lang")
	entries, err := embeddedDocsReader.ListDocs(lang)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid lang")
	}
	out := make([]map[string]any, 0, len(entries))
	for _, e := range entries {
		out = append(out, map[string]any{"lang": e.Lang, "path": e.Path})
	}
	return c.JSON(http.StatusOK, map[string]any{"docs": out})
}

func (h *Handler) getAdminDocContent(c *echo.Context) error {
	lang := c.QueryParam("lang")
	relPath := c.QueryParam("path")
	content, err := embeddedDocsReader.ReadDoc(lang, relPath)
	if err != nil {
		if errors.Is(err, opsdash.ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "document not found")
		}
		return echo.NewHTTPError(http.StatusBadRequest, "invalid document path")
	}
	return c.JSON(http.StatusOK, map[string]any{
		"lang":    lang,
		"path":    relPath,
		"content": string(content),
	})
}

// registerOpsAuditRoutes registers Unit 7 read-only audit explorer, CSV export, ops summary, reminder sweep, and embedded docs routes.
func registerOpsAuditRoutes(v1 *echo.Group, h *Handler, sessionGuard, csrfGuard echo.MiddlewareFunc, rl *RateLimiter) {
	auditRead := requirePermissionMiddleware(org.PermAuditRead)
	adminDash := requirePermissionMiddleware(org.PermAdminDashboard)
	jobsTrigger := requirePermissionMiddleware(org.PermJobsTrigger)
	adminDocs := requirePermissionMiddleware(org.PermAdminDocs)

	rl.route(v1, "/api/v1", http.MethodGet, "/admin/audit-events", RateLimitTierRead, h.listAuditEvents, sessionGuard, auditRead)
	rl.route(v1, "/api/v1", http.MethodGet, "/admin/audit-events/export.csv", RateLimitTierRead, h.exportAuditEventsCSV, sessionGuard, auditRead)
	rl.route(v1, "/api/v1", http.MethodGet, "/admin/ops/summary", RateLimitTierRead, h.getOpsSummary, sessionGuard, adminDash)
	rl.route(v1, "/api/v1", http.MethodPost, "/admin/ops/reminders/sweep", RateLimitTierMutation, h.triggerReminderSweep, sessionGuard, csrfGuard, jobsTrigger)
	rl.route(v1, "/api/v1", http.MethodGet, "/admin/docs", RateLimitTierRead, h.listAdminDocs, sessionGuard, adminDocs)
	rl.route(v1, "/api/v1", http.MethodGet, "/admin/docs/content", RateLimitTierRead, h.getAdminDocContent, sessionGuard, adminDocs)
}

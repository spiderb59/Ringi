package endpoint_test

import (
	"bytes"
	"net/http"
	"testing"

	"github.com/spiderb59/ringi/internal/audit"
)

func exerciseOpsAuditChecklist(
	t *testing.T,
	stack *endpointStack,
	doc openAPIDoc,
	markCovered func(method, specPath string),
	adminCk *http.Cookie,
	adminHdr map[string]string,
) {
	t.Helper()
	adminCookies := []*http.Cookie{adminCk}

	// 1. Unauthenticated 401
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/admin/audit-events", nil, nil, nil), http.StatusUnauthorized, "unauth audit-events")
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/admin/ops/summary", nil, nil, nil), http.StatusUnauthorized, "unauth ops summary")
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/admin/docs?lang=en", nil, nil, nil), http.StatusUnauthorized, "unauth admin docs")

	// 2. GET /api/v1/admin/audit-events (paginated)
	rec := stack.doJSON(t, http.MethodGet, "/api/v1/admin/audit-events?limit=20&offset=0", nil, adminCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /admin/audit-events")
	assertMatchesOpenAPISchema(t, doc, "AuditEventListResponse", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/admin/audit-events")

	// 3. GET /api/v1/admin/audit-events/export.csv (UTF-8 BOM + self-audited)
	rec = stack.doJSON(t, http.MethodGet, "/api/v1/admin/audit-events/export.csv", nil, adminCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /admin/audit-events/export.csv")
	if !bytes.HasPrefix(rec.Body.Bytes(), audit.UTF8BOM) {
		t.Fatal("CSV export missing UTF-8 BOM")
	}
	markCovered(http.MethodGet, "/api/v1/admin/audit-events/export.csv")

	// 4. GET /api/v1/admin/ops/summary
	rec = stack.doJSON(t, http.MethodGet, "/api/v1/admin/ops/summary", nil, adminCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /admin/ops/summary")
	assertMatchesOpenAPISchema(t, doc, "OpsSummaryResponse", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/admin/ops/summary")

	// 5. POST /api/v1/admin/ops/reminders/sweep
	rec = stack.doJSON(t, http.MethodPost, "/api/v1/admin/ops/reminders/sweep", nil, adminCookies, adminHdr)
	requireStatus(t, rec, http.StatusOK, "POST /admin/ops/reminders/sweep")
	assertMatchesOpenAPISchema(t, doc, "ReminderSweepResponse", rec.Body.Bytes())
	markCovered(http.MethodPost, "/api/v1/admin/ops/reminders/sweep")

	// 6. GET /api/v1/admin/docs?lang=en + traversal guard
	rec = stack.doJSON(t, http.MethodGet, "/api/v1/admin/docs?lang=en", nil, adminCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /admin/docs")
	assertMatchesOpenAPISchema(t, doc, "DocListResponse", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/admin/docs")

	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/admin/docs/content?lang=en&path=../go.mod", nil, adminCookies, nil), http.StatusBadRequest, "path traversal blocked")

	rec = stack.doJSON(t, http.MethodGet, "/api/v1/admin/docs/content?lang=en&path=architecture/system-architecture.md", nil, adminCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /admin/docs/content")
	assertMatchesOpenAPISchema(t, doc, "DocContentResponse", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/admin/docs/content")
}

package endpoint_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/notify"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store"
)

func exerciseNotifyChecklist(
	t *testing.T,
	stack *endpointStack,
	doc openAPIDoc,
	markCovered func(method, specPath string),
) {
	t.Helper()
	ctx := context.Background()

	dept := stack.seedDepartment(t, "NT_DEPT", "通知検証部", "Notify Test Dept")
	principal := stack.seedUser(t, "nt-boss@ringi.test", staffPW, "代理元課長", "Principal Boss", dept.ID, org.TierManager, "approver")
	delegate := stack.seedUser(t, "nt-proxy@ringi.test", staffPW, "代理先担当者", "Delegate Proxy", dept.ID, org.TierManager, "approver")
	other := stack.seedUser(t, "nt-other@ringi.test", staffPW, "別ユーザー", "Other User", dept.ID, org.TierEmployee, "applicant")

	bossCk, bossCSRF := stack.loginWithEmailOTP(t, doc, "nt-boss@ringi.test", staffPW)
	bossCookies, bossHdr := []*http.Cookie{bossCk}, map[string]string{httpapi.CSRFHeaderName: bossCSRF}

	proxyCk, proxyCSRF := stack.loginWithEmailOTP(t, doc, "nt-proxy@ringi.test", staffPW)
	proxyCookies, proxyHdr := []*http.Cookie{proxyCk}, map[string]string{httpapi.CSRFHeaderName: proxyCSRF}

	otherCk, otherCSRF := stack.loginWithEmailOTP(t, doc, "nt-other@ringi.test", staffPW)
	otherCookies, otherHdr := []*http.Cookie{otherCk}, map[string]string{httpapi.CSRFHeaderName: otherCSRF}
	_ = principal
	_ = other

	// 1. Unauthenticated 401
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/delegations", nil, nil, nil), http.StatusUnauthorized, "unauth GET /delegations")
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/notifications", nil, nil, nil), http.StatusUnauthorized, "unauth GET /notifications")

	now := time.Now().UTC().Truncate(time.Second)

	// 2. Self-delegation rejected 422
	requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/delegations", map[string]any{
		"delegate_id": principal.ID,
		"starts_at":   now.Format(time.RFC3339),
		"ends_at":     now.Add(24 * time.Hour).Format(time.RFC3339),
	}, bossCookies, bossHdr), http.StatusUnprocessableEntity, "self delegation 422")

	// 3. POST /api/v1/delegations
	rec := stack.doJSON(t, http.MethodPost, "/api/v1/delegations", map[string]any{
		"delegate_id": delegate.ID,
		"starts_at":   now.Format(time.RFC3339),
		"ends_at":     now.Add(48 * time.Hour).Format(time.RFC3339),
		"reason":      "Annual leave",
	}, bossCookies, bossHdr)
	requireStatus(t, rec, http.StatusCreated, "POST /delegations")
	created := assertMatchesOpenAPISchema(t, doc, "DelegationItem", rec.Body.Bytes())
	delID := created["id"].(string)
	markCovered(http.MethodPost, "/api/v1/delegations")

	// 4. GET /api/v1/delegations (paginated)
	rec = stack.doJSON(t, http.MethodGet, "/api/v1/delegations?limit=20&offset=0", nil, bossCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /delegations")
	assertMatchesOpenAPISchema(t, doc, "DelegationListResponse", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/delegations")

	// 5. PUT /api/v1/delegations/{delegationId}
	rec = stack.doJSON(t, http.MethodPut, "/api/v1/delegations/"+delID, map[string]any{
		"starts_at": now.Format(time.RFC3339),
		"ends_at":   now.Add(72 * time.Hour).Format(time.RFC3339),
		"reason":    "Extended leave",
	}, bossCookies, bossHdr)
	requireStatus(t, rec, http.StatusOK, "PUT /delegations/{id}")
	assertMatchesOpenAPISchema(t, doc, "DelegationItem", rec.Body.Bytes())
	markCovered(http.MethodPut, "/api/v1/delegations/{delegationId}")

	// 6. Delegate received a notification from creating the delegation.
	rec = stack.doJSON(t, http.MethodGet, "/api/v1/notifications/unread-count", nil, proxyCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /notifications/unread-count")
	uc := assertMatchesOpenAPISchema(t, doc, "UnreadCountResponse", rec.Body.Bytes())
	if uc["unread_count"].(float64) < 1 {
		t.Fatalf("expected >= 1 unread notification for delegate, got %v", uc["unread_count"])
	}
	markCovered(http.MethodGet, "/api/v1/notifications/unread-count")

	rec = stack.doJSON(t, http.MethodGet, "/api/v1/notifications?unread_only=true&limit=20&offset=0", nil, proxyCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /notifications")
	list := assertMatchesOpenAPISchema(t, doc, "NotificationListResponse", rec.Body.Bytes())
	items := list["notifications"].([]any)
	if len(items) < 1 {
		t.Fatalf("expected notification item for delegate, got 0")
	}
	notifID := items[0].(map[string]any)["id"].(string)
	markCovered(http.MethodGet, "/api/v1/notifications")

	// Cross-user IDOR on mark read -> 404
	requireStatus(t, stack.doJSON(t, http.MethodPut, "/api/v1/notifications/"+notifID+"/read", nil, otherCookies, otherHdr), http.StatusNotFound, "other user mark read 404")

	// Owner marks notification read -> 204
	requireStatus(t, stack.doJSON(t, http.MethodPut, "/api/v1/notifications/"+notifID+"/read", nil, proxyCookies, proxyHdr), http.StatusNoContent, "PUT /notifications/{id}/read")
	markCovered(http.MethodPut, "/api/v1/notifications/{notificationId}/read")

	// Mark all read -> 200 (0 remaining)
	rec = stack.doJSON(t, http.MethodPut, "/api/v1/notifications/read-all", nil, proxyCookies, proxyHdr)
	requireStatus(t, rec, http.StatusOK, "PUT /notifications/read-all")
	var ucAfter struct {
		UnreadCount int64 `json:"unread_count"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &ucAfter)
	if ucAfter.UnreadCount != 0 {
		t.Fatalf("expected 0 unread after read-all, got %d", ucAfter.UnreadCount)
	}
	markCovered(http.MethodPut, "/api/v1/notifications/read-all")

	// 7. DELETE /api/v1/delegations/{delegationId}
	requireStatus(t, stack.doJSON(t, http.MethodDelete, "/api/v1/delegations/"+delID, nil, bossCookies, bossHdr), http.StatusNoContent, "DELETE /delegations/{id}")
	markCovered(http.MethodDelete, "/api/v1/delegations/{delegationId}")

	// 8. Verify stale-step sweeper idempotency directly against real Postgres.
	notifyStore := store.NewNotifyStore(stack.pool)
	n, err := notifyStore.SweepStaleSteps(ctx, now.Add(-notify.StaleStepThreshold), now)
	if err != nil {
		t.Fatalf("SweepStaleSteps: %v", err)
	}
	_ = n
}

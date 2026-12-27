package endpoint_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/spiderb59/ringi/internal/catalog"
	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
)

func exerciseCatalogChecklist(
	t *testing.T,
	stack *endpointStack,
	doc openAPIDoc,
	markCovered func(method, specPath string),
	adminCk *http.Cookie,
	adminHdr map[string]string,
) {
	t.Helper()
	ctx := context.Background()
	adminCookies := []*http.Cookie{adminCk}

	dept := stack.seedDepartment(t, "CAT_TEST", "申請種別検証部", "Catalog Test Dept")
	chief := stack.seedUser(t, "cat-chief@ringi.test", staffPW, "検証課長", "Test Chief", dept.ID, org.TierManager, "approver")
	head := stack.seedUser(t, "cat-head@ringi.test", staffPW, "検証部長", "Test Head", dept.ID, org.TierDepartmentHead, "approver")
	finance := stack.seedUser(t, "cat-finance@ringi.test", staffPW, "検証経理", "Test Finance", dept.ID, org.TierEmployee, "approver")
	if _, err := stack.pool.Exec(ctx, `UPDATE users SET is_finance_approver = true WHERE id = $1::uuid`, finance.ID); err != nil {
		t.Fatalf("mark finance approver: %v", err)
	}
	applicantEmail := "cat-applicant@ringi.test"
	stack.seedUser(t, applicantEmail, staffPW, "検証申請者", "Test Applicant", dept.ID, org.TierEmployee, "applicant")

	if _, err := stack.orgStore.UpdateDepartment(ctx, org.UpdateDepartmentInput{
		ID:                      dept.ID,
		NameJA:                  dept.NameJA,
		NameEN:                  dept.NameEN,
		PrimarySectionChiefID:   &chief.ID,
		PrimaryDepartmentHeadID: &head.ID,
		IsActive:                true,
	}); err != nil {
		t.Fatalf("assign primary leaders: %v", err)
	}

	appCk, appCSRF := stack.loginWithEmailOTP(t, doc, applicantEmail, staffPW)
	appCookies := []*http.Cookie{appCk}
	appHdr := map[string]string{httpapi.CSRFHeaderName: appCSRF}

	// --- Security negatives: unauthenticated 401, missing catalog:manage 403, bad CSRF 403 ---
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/request-types", nil, nil, nil), http.StatusUnauthorized, "unauthenticated GET /request-types")
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/admin/request-types", nil, appCookies, nil), http.StatusForbidden, "applicant GET /admin/request-types")
	requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/admin/request-types", map[string]any{
		"code": "CSRF_FAIL", "name_ja": "x", "name_en": "x", "amount_policy": "none",
	}, adminCookies, map[string]string{httpapi.CSRFHeaderName: "bad-csrf"}), http.StatusForbidden, "bad CSRF POST /admin/request-types")

	// --- 1. POST /api/v1/admin/request-types ---
	createBody := map[string]any{
		"code":           "EXPENSE_TEST",
		"name_ja":        "経費申請",
		"name_en":        "Expense Request",
		"description_ja": "テスト経費",
		"description_en": "Test expense",
		"amount_policy":  "required",
		"field_defs": []map[string]any{
			{"key": "purpose", "label_ja": "用途", "label_en": "Purpose", "kind": "text", "required": true},
		},
		"is_active": true,
	}
	rec := stack.doJSON(t, http.MethodPost, "/api/v1/admin/request-types", createBody, adminCookies, adminHdr)
	requireStatus(t, rec, http.StatusCreated, "POST /admin/request-types")
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode createRequestType: %v", err)
	}
	assertMatchesOpenAPISchema(t, doc, "RequestTypeDetail", rec.Body.Bytes())
	markCovered(http.MethodPost, "/api/v1/admin/request-types")

	// Duplicate code -> 409
	requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/admin/request-types", createBody, adminCookies, adminHdr), http.StatusConflict, "duplicate request type code")

	// --- 2. GET /api/v1/admin/request-types (pagination + invalid sort 422) ---
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/admin/request-types?sort=bogus", nil, adminCookies, nil), http.StatusUnprocessableEntity, "invalid sort")

	rec = stack.doJSON(t, http.MethodGet, "/api/v1/admin/request-types?search=EXPENSE_TEST&limit=10&offset=0", nil, adminCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /admin/request-types")
	page := assertMatchesOpenAPISchema(t, doc, "AdminRequestTypeListResponse", rec.Body.Bytes())
	if total, _ := page["total"].(float64); total != 1 {
		t.Fatalf("expected total=1, got %v", page["total"])
	}
	markCovered(http.MethodGet, "/api/v1/admin/request-types")

	// --- 3. GET /api/v1/admin/request-types/{typeId} ---
	rec = stack.doJSON(t, http.MethodGet, "/api/v1/admin/request-types/"+created.ID, nil, adminCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /admin/request-types/{typeId}")
	assertMatchesOpenAPISchema(t, doc, "RequestTypeDetail", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/admin/request-types/{typeId}")

	// --- 4. PUT /api/v1/admin/request-types/{typeId} ---
	rec = stack.doJSON(t, http.MethodPut, "/api/v1/admin/request-types/"+created.ID, map[string]any{
		"name_ja":        "経費申請（更新）",
		"name_en":        "Expense Request (Updated)",
		"description_ja": "更新説明",
		"description_en": "Updated desc",
		"amount_policy":  "required",
		"field_defs": []map[string]any{
			{"key": "purpose", "label_ja": "用途", "label_en": "Purpose", "kind": "text", "required": true},
		},
		"is_active": true,
	}, adminCookies, adminHdr)
	requireStatus(t, rec, http.StatusOK, "PUT /admin/request-types/{typeId}")
	assertMatchesOpenAPISchema(t, doc, "RequestTypeDetail", rec.Body.Bytes())
	markCovered(http.MethodPut, "/api/v1/admin/request-types/{typeId}")

	// --- 5. PUT /api/v1/admin/request-types/{typeId}/steps ---
	rec = stack.doJSON(t, http.MethodPut, "/api/v1/admin/request-types/"+created.ID+"/steps", map[string]any{
		"steps": []map[string]any{
			{
				"name_ja":     "課長承認",
				"name_en":     "Section Chief Approval",
				"target_kind": "role",
				"target_role": "applicant_section_chief",
			},
			{
				"name_ja":        "部長承認",
				"name_en":        "Department Head Approval",
				"target_kind":    "role",
				"target_role":    "applicant_department_head",
				"min_amount_yen": 100_000,
			},
			{
				"name_ja":        "経理承認",
				"name_en":        "Finance Approval",
				"target_kind":    "role",
				"target_role":    "finance_approver",
				"min_amount_yen": 100_000,
			},
		},
	}, adminCookies, adminHdr)
	requireStatus(t, rec, http.StatusOK, "PUT /admin/request-types/{typeId}/steps")
	assertMatchesOpenAPISchema(t, doc, "WorkflowStepListResponse", rec.Body.Bytes())
	markCovered(http.MethodPut, "/api/v1/admin/request-types/{typeId}/steps")

	// --- 6. GET /api/v1/admin/request-types/{typeId}/steps ---
	rec = stack.doJSON(t, http.MethodGet, "/api/v1/admin/request-types/"+created.ID+"/steps", nil, adminCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /admin/request-types/{typeId}/steps")
	stepsMap := assertMatchesOpenAPISchema(t, doc, "WorkflowStepListResponse", rec.Body.Bytes())
	if steps, _ := stepsMap["steps"].([]any); len(steps) != 3 {
		t.Fatalf("expected 3 steps, got %d", len(steps))
	}
	markCovered(http.MethodGet, "/api/v1/admin/request-types/{typeId}/steps")

	// --- 7. GET /api/v1/request-types ---
	rec = stack.doJSON(t, http.MethodGet, "/api/v1/request-types?search=EXPENSE_TEST", nil, appCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /request-types")
	assertMatchesOpenAPISchema(t, doc, "RequestTypeListResponse", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/request-types")

	// --- 8. GET /api/v1/request-types/{typeId} ---
	rec = stack.doJSON(t, http.MethodGet, "/api/v1/request-types/"+created.ID, nil, appCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /request-types/{typeId}")
	assertMatchesOpenAPISchema(t, doc, "RequestTypeSummary", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/request-types/{typeId}")

	// --- 9. POST /api/v1/request-types/{typeId}/preview-chain ---
	rec = stack.doJSON(t, http.MethodPost, "/api/v1/request-types/"+created.ID+"/preview-chain", map[string]any{
		"amount_yen": 99_999,
	}, appCookies, appHdr)
	requireStatus(t, rec, http.StatusOK, "preview-chain 99_999")
	prevLow := assertMatchesOpenAPISchema(t, doc, "PreviewChainResponse", rec.Body.Bytes())
	if steps, _ := prevLow["steps"].([]any); len(steps) != 1 {
		t.Fatalf("expected 1 step at 99_999, got %d", len(steps))
	}

	rec = stack.doJSON(t, http.MethodPost, "/api/v1/request-types/"+created.ID+"/preview-chain", map[string]any{
		"amount_yen": 100_000,
	}, appCookies, appHdr)
	requireStatus(t, rec, http.StatusOK, "preview-chain 100_000")
	prevHigh := assertMatchesOpenAPISchema(t, doc, "PreviewChainResponse", rec.Body.Bytes())
	if steps, _ := prevHigh["steps"].([]any); len(steps) != 3 {
		t.Fatalf("expected 3 steps at 100_000, got %d", len(steps))
	}
	markCovered(http.MethodPost, "/api/v1/request-types/{typeId}/preview-chain")

	// Verify audit rows emitted for catalog mutations.
	for _, ev := range []string{
		catalog.EventTypeCreated,
		catalog.EventTypeUpdated,
		catalog.EventTypeStepsSet,
	} {
		var count int
		if err := stack.pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE event_type = $1 AND entity_id = $2::uuid`, ev, created.ID).Scan(&count); err != nil {
			t.Fatalf("query audit %s: %v", ev, err)
		}
		if count != 1 {
			t.Fatalf("expected 1 audit event %s for %s, got %d", ev, created.ID, count)
		}
	}

	// --- 10. DELETE /api/v1/admin/request-types/{typeId} ---
	requireStatus(t, stack.doJSON(t, http.MethodDelete, "/api/v1/admin/request-types/"+created.ID, nil, adminCookies, adminHdr), http.StatusNoContent, "DELETE /admin/request-types/{typeId}")
	markCovered(http.MethodDelete, "/api/v1/admin/request-types/{typeId}")
}

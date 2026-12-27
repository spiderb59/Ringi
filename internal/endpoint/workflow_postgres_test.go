package endpoint_test

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/workflow"
)

func exerciseWorkflowChecklist(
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

	// Seed two departments: Product (primary workflow) and Sales (cross-dept IDOR probes).
	prod := stack.seedDepartment(t, "WF_PROD", "商品部", "Product Dept")
	sales := stack.seedDepartment(t, "WF_SALES", "営業部", "Sales Dept")

	chief := stack.seedUser(t, "wf-chief@ringi.test", staffPW, "商品課長", "Product Chief", prod.ID, org.TierManager, "approver")
	head := stack.seedUser(t, "wf-head@ringi.test", staffPW, "商品部長", "Product Head", prod.ID, org.TierDepartmentHead, "approver")
	finance := stack.seedUser(t, "wf-fin@ringi.test", staffPW, "経理承認者", "Finance Approver", sales.ID, org.TierEmployee, "approver")
	if _, err := stack.pool.Exec(ctx, `UPDATE users SET is_finance_approver = false WHERE is_finance_approver = true`); err != nil {
		t.Fatalf("reset finance approvers: %v", err)
	}
	if _, err := stack.pool.Exec(ctx, `UPDATE users SET is_finance_approver = true WHERE id = $1::uuid`, finance.ID); err != nil {
		t.Fatalf("mark finance approver: %v", err)
	}
	applicant := stack.seedUser(t, "wf-app@ringi.test", staffPW, "商品申請者", "Product Applicant", prod.ID, org.TierEmployee, "applicant")
	peer := stack.seedUser(t, "wf-peer@ringi.test", staffPW, "商品同僚", "Product Peer", prod.ID, org.TierEmployee, "applicant")
	salesUser := stack.seedUser(t, "wf-sales@ringi.test", staffPW, "営業部員", "Sales Staff", sales.ID, org.TierEmployee, "applicant")
	watcher := stack.seedUser(t, "wf-watch@ringi.test", staffPW, "参考共有者", "Watcher User", sales.ID, org.TierEmployee, "applicant")
	auditor := stack.seedUser(t, "wf-audit@ringi.test", staffPW, "監査役", "Auditor User", sales.ID, org.TierDepartmentHead, "auditor")

	if _, err := stack.orgStore.UpdateDepartment(ctx, org.UpdateDepartmentInput{
		ID:                      prod.ID,
		NameJA:                  prod.NameJA,
		NameEN:                  prod.NameEN,
		PrimarySectionChiefID:   &chief.ID,
		PrimaryDepartmentHeadID: &head.ID,
		IsActive:                true,
	}); err != nil {
		t.Fatalf("assign prod leaders: %v", err)
	}

	// Create a request type with amount threshold at 100_000 Yen.
	rec := stack.doJSON(t, http.MethodPost, "/api/v1/admin/request-types", map[string]any{
		"code":          "WF_PURCHASE",
		"name_ja":       "購買稟議",
		"name_en":       "Purchase Request",
		"amount_policy": "required",
		"field_defs": []map[string]any{
			{"key": "vendor", "label_ja": "取引先", "label_en": "Vendor", "kind": "text", "required": true},
		},
		"is_active": true,
	}, adminCookies, adminHdr)
	requireStatus(t, rec, http.StatusCreated, "create WF_PURCHASE type")
	var rt struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &rt); err != nil {
		t.Fatalf("decode request type: %v", err)
	}

	rec = stack.doJSON(t, http.MethodPut, "/api/v1/admin/request-types/"+rt.ID+"/steps", map[string]any{
		"steps": []map[string]any{
			{"name_ja": "課長承認", "name_en": "Chief Approval", "target_kind": "role", "target_role": "applicant_section_chief"},
			{"name_ja": "部長承認", "name_en": "Head Approval", "target_kind": "role", "target_role": "applicant_department_head", "min_amount_yen": 100_000},
			{"name_ja": "経理承認", "name_en": "Finance Approval", "target_kind": "role", "target_role": "finance_approver", "min_amount_yen": 100_000},
		},
	}, adminCookies, adminHdr)
	requireStatus(t, rec, http.StatusOK, "set WF_PURCHASE steps")

	// Login users.
	appCk, appCSRF := stack.loginWithEmailOTP(t, doc, "wf-app@ringi.test", staffPW)
	appCookies, appHdr := []*http.Cookie{appCk}, map[string]string{httpapi.CSRFHeaderName: appCSRF}

	chiefCk, chiefCSRF := stack.loginWithEmailOTP(t, doc, "wf-chief@ringi.test", staffPW)
	chiefCookies, chiefHdr := []*http.Cookie{chiefCk}, map[string]string{httpapi.CSRFHeaderName: chiefCSRF}

	headCk, headCSRF := stack.loginWithEmailOTP(t, doc, "wf-head@ringi.test", staffPW)
	headCookies, headHdr := []*http.Cookie{headCk}, map[string]string{httpapi.CSRFHeaderName: headCSRF}

	finCk, finCSRF := stack.loginWithEmailOTP(t, doc, "wf-fin@ringi.test", staffPW)
	finCookies, finHdr := []*http.Cookie{finCk}, map[string]string{httpapi.CSRFHeaderName: finCSRF}

	peerCk, _ := stack.loginWithEmailOTP(t, doc, "wf-peer@ringi.test", staffPW)
	peerCookies := []*http.Cookie{peerCk}

	salesCk, _ := stack.loginWithEmailOTP(t, doc, "wf-sales@ringi.test", staffPW)
	salesCookies := []*http.Cookie{salesCk}

	watchCk, _ := stack.loginWithEmailOTP(t, doc, "wf-watch@ringi.test", staffPW)
	watchCookies := []*http.Cookie{watchCk}

	auditCk, auditCSRF := stack.loginWithEmailOTP(t, doc, "wf-audit@ringi.test", staffPW)
	auditCookies, auditHdr := []*http.Cookie{auditCk}, map[string]string{httpapi.CSRFHeaderName: auditCSRF}

	// Silence unused var compiler errors for seeded IDs used in assertions.
	_ = applicant
	_ = peer
	_ = salesUser
	_ = auditor

	// --- 1. Unauthenticated 401 ---
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests", nil, nil, nil), http.StatusUnauthorized, "unauth GET /requests")

	// --- 2. Draft CRUD (create, update, delete) ---
	rec = stack.doJSON(t, http.MethodPost, "/api/v1/requests", map[string]any{
		"request_type_id": rt.ID,
		"title":           "テスト一時保存",
		"amount_yen":      50_000,
		"field_values":    map[string]any{"vendor": "Acme Corp"},
	}, appCookies, appHdr)
	requireStatus(t, rec, http.StatusCreated, "POST /requests (draft to delete)")
	var tempDraft struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &tempDraft); err != nil {
		t.Fatalf("decode temp draft: %v", err)
	}
	assertMatchesOpenAPISchema(t, doc, "RequestDetail", rec.Body.Bytes())
	markCovered(http.MethodPost, "/api/v1/requests")

	// Draft privacy: chief, peer, salesUser, auditor all get 404.
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+tempDraft.ID, nil, chiefCookies, nil), http.StatusNotFound, "chief cannot read draft")
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+tempDraft.ID, nil, peerCookies, nil), http.StatusNotFound, "peer cannot read draft")
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+tempDraft.ID, nil, salesCookies, nil), http.StatusNotFound, "sales cannot read draft")
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+tempDraft.ID, nil, auditCookies, nil), http.StatusNotFound, "auditor cannot read draft")

	// PUT /api/v1/requests/{requestId}
	rec = stack.doJSON(t, http.MethodPut, "/api/v1/requests/"+tempDraft.ID, map[string]any{
		"title":        "テスト一時保存（更新）",
		"amount_yen":   60_000,
		"field_values": map[string]any{"vendor": "Acme Inc"},
	}, appCookies, appHdr)
	requireStatus(t, rec, http.StatusOK, "PUT /requests/{id}")
	assertMatchesOpenAPISchema(t, doc, "RequestDetail", rec.Body.Bytes())
	markCovered(http.MethodPut, "/api/v1/requests/{requestId}")

	// DELETE /api/v1/requests/{requestId}
	requireStatus(t, stack.doJSON(t, http.MethodDelete, "/api/v1/requests/"+tempDraft.ID, nil, appCookies, appHdr), http.StatusNoContent, "DELETE /requests/{id}")
	markCovered(http.MethodDelete, "/api/v1/requests/{requestId}")

	// --- 3. Create 150,000 Yen request (3 steps), submit, test IDOR, return/Q1=B, approve race, print ---
	rec = stack.doJSON(t, http.MethodPost, "/api/v1/requests", map[string]any{
		"request_type_id": rt.ID,
		"title":           "クラウドサーバー契約",
		"amount_yen":      150_000,
		"field_values":    map[string]any{"vendor": "CloudCo"},
	}, appCookies, appHdr)
	requireStatus(t, rec, http.StatusCreated, "create main request")
	var mainReq struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &mainReq); err != nil {
		t.Fatalf("decode mainReq: %v", err)
	}

	// POST /api/v1/requests/{requestId}/submit
	rec = stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+mainReq.ID+"/submit", nil, appCookies, appHdr)
	requireStatus(t, rec, http.StatusOK, "POST /submit")
	submitted := assertMatchesOpenAPISchema(t, doc, "RequestDetail", rec.Body.Bytes())
	markCovered(http.MethodPost, "/api/v1/requests/{requestId}/submit")
	steps := extractSteps(t, submitted)
	if len(steps) != 3 {
		t.Fatalf("expected 3 steps on 150k request, got %d", len(steps))
	}

	// GET /api/v1/requests (My Requests)
	rec = stack.doJSON(t, http.MethodGet, "/api/v1/requests?limit=20&offset=0", nil, appCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /requests")
	assertMatchesOpenAPISchema(t, doc, "RequestListResponse", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/requests")

	// GET /api/v1/dashboard/pending (Chief sees step 1)
	rec = stack.doJSON(t, http.MethodGet, "/api/v1/dashboard/pending?limit=20&offset=0", nil, chiefCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /dashboard/pending")
	assertMatchesOpenAPISchema(t, doc, "PendingRequestListResponse", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/dashboard/pending")

	// GET /api/v1/requests/department (Chief sees subordinate request)
	rec = stack.doJSON(t, http.MethodGet, "/api/v1/requests/department?limit=20&offset=0", nil, chiefCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /requests/department")
	assertMatchesOpenAPISchema(t, doc, "RequestListResponse", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/requests/department")

	// IDOR: peer and cross-dept sales user get 404; auditor can read.
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+mainReq.ID, nil, peerCookies, nil), http.StatusNotFound, "peer 404 on submitted")
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+mainReq.ID, nil, salesCookies, nil), http.StatusNotFound, "sales 404 on submitted")
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+mainReq.ID, nil, auditCookies, nil), http.StatusOK, "auditor can read submitted")
	// Finance assignee from Sales CAN read cross-dept because they are on the step chain.
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+mainReq.ID, nil, finCookies, nil), http.StatusOK, "finance assignee can read cross-dept")

	// Print on undecided request -> 409 Conflict.
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+mainReq.ID+"/print", nil, appCookies, nil), http.StatusConflict, "print undecided 409")

	// --- 4. Watchers / CC ---
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+mainReq.ID, nil, watchCookies, nil), http.StatusNotFound, "non-watcher 404")
	rec = stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+mainReq.ID+"/watchers", map[string]any{
		"user_id": watcher.ID,
	}, appCookies, appHdr)
	requireStatus(t, rec, http.StatusCreated, "POST /watchers")
	assertMatchesOpenAPISchema(t, doc, "WatcherListResponse", rec.Body.Bytes())
	markCovered(http.MethodPost, "/api/v1/requests/{requestId}/watchers")

	rec = stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+mainReq.ID+"/watchers", nil, watchCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /watchers")
	assertMatchesOpenAPISchema(t, doc, "WatcherListResponse", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/requests/{requestId}/watchers")

	rec = stack.doJSON(t, http.MethodGet, "/api/v1/requests/watched?limit=20&offset=0", nil, watchCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /requests/watched")
	assertMatchesOpenAPISchema(t, doc, "RequestListResponse", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/requests/watched")

	// Active watcher can view request.
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+mainReq.ID, nil, watchCookies, nil), http.StatusOK, "active watcher can read")

	// DELETE /api/v1/requests/{requestId}/watchers/{userId}
	requireStatus(t, stack.doJSON(t, http.MethodDelete, "/api/v1/requests/"+mainReq.ID+"/watchers/"+watcher.ID, nil, appCookies, appHdr), http.StatusNoContent, "DELETE /watchers/{userId}")
	markCovered(http.MethodDelete, "/api/v1/requests/{requestId}/watchers/{userId}")
	// Removed watcher loses access -> 404.
	requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+mainReq.ID, nil, watchCookies, nil), http.StatusNotFound, "removed watcher 404")

	// --- 5. Comments ---
	// Auditor is read-only -> 403.
	requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+mainReq.ID+"/comments", map[string]any{
		"body": "監査コメントテスト",
	}, auditCookies, auditHdr), http.StatusForbidden, "auditor cannot comment")

	rec = stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+mainReq.ID+"/comments", map[string]any{
		"body": "見積書を添付しました。",
	}, appCookies, appHdr)
	requireStatus(t, rec, http.StatusCreated, "POST /comments")
	assertMatchesOpenAPISchema(t, doc, "CommentItem", rec.Body.Bytes())
	markCovered(http.MethodPost, "/api/v1/requests/{requestId}/comments")

	rec = stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+mainReq.ID+"/comments?limit=20&offset=0", nil, chiefCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /comments")
	assertMatchesOpenAPISchema(t, doc, "CommentListResponse", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/requests/{requestId}/comments")

	// --- 6. Approve step 1, return step 2 (<10 runes 422, >=10 Japanese runes 200), resubmit Q1=B direct-resume ---
	step1ID := steps[0]["id"].(string)
	rec = stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+mainReq.ID+"/steps/"+step1ID+"/approve", map[string]any{
		"comment": "問題ありません。",
	}, chiefCookies, chiefHdr)
	requireStatus(t, rec, http.StatusOK, "approve step 1")
	afterS1 := assertMatchesOpenAPISchema(t, doc, "RequestDetail", rec.Body.Bytes())
	markCovered(http.MethodPost, "/api/v1/requests/{requestId}/steps/{stepId}/approve")
	step2ID := extractSteps(t, afterS1)[1]["id"].(string)

	// Return comment < 10 runes -> 422.
	requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+mainReq.ID+"/steps/"+step2ID+"/return", map[string]any{
		"comment": "短いコメント",
	}, headCookies, headHdr), http.StatusUnprocessableEntity, "return comment < 10 runes 422")

	// Return comment >= 10 Japanese runes -> 200.
	rec = stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+mainReq.ID+"/steps/"+step2ID+"/return", map[string]any{
		"comment": "見積明細と納期を追記して再申請してください",
	}, headCookies, headHdr)
	requireStatus(t, rec, http.StatusOK, "return step 2")
	assertMatchesOpenAPISchema(t, doc, "RequestDetail", rec.Body.Bytes())
	markCovered(http.MethodPost, "/api/v1/requests/{requestId}/steps/{stepId}/return")

	// Resubmit with same amount (150k) -> Q1=B direct resume at step 2!
	rec = stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+mainReq.ID+"/resubmit", map[string]any{
		"title":        "クラウドサーバー契約（更新）",
		"amount_yen":   150_000,
		"field_values": map[string]any{"vendor": "CloudCo"},
	}, appCookies, appHdr)
	requireStatus(t, rec, http.StatusOK, "resubmit direct-resume")
	resubmitted := assertMatchesOpenAPISchema(t, doc, "RequestDetail", rec.Body.Bytes())
	markCovered(http.MethodPost, "/api/v1/requests/{requestId}/resubmit")
	if resubmitted["cycle"] != float64(2) {
		t.Fatalf("expected cycle=2, got %v", resubmitted["cycle"])
	}
	resubSteps := extractSteps(t, resubmitted)
	var cycle2Step2ID string
	for _, st := range resubSteps {
		if st["cycle"] == float64(2) && st["position"] == float64(1) && st["status"] != "approved" {
			t.Fatalf("Q1=B violation: cycle 2 step 1 should be pre-approved, got %v", st["status"])
		}
		if st["cycle"] == float64(2) && st["position"] == float64(2) {
			if st["status"] != "active" {
				t.Fatalf("Q1=B violation: cycle 2 step 2 should be active, got %v", st["status"])
			}
			cycle2Step2ID = st["id"].(string)
		}
	}

	// Head approves cycle 2 step 2 -> Finance gets step 3.
	rec = stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+mainReq.ID+"/steps/"+cycle2Step2ID+"/approve", map[string]any{}, headCookies, headHdr)
	requireStatus(t, rec, http.StatusOK, "head approve cycle 2 step 2")
	afterS2 := assertMatchesOpenAPISchema(t, doc, "RequestDetail", rec.Body.Bytes())
	var cycle2Step3ID string
	for _, st := range extractSteps(t, afterS2) {
		if st["cycle"] == float64(2) && st["position"] == float64(3) {
			cycle2Step3ID = st["id"].(string)
		}
	}

	// --- 7. 50-way parallel double-approve race on final step ---
	var okCount, conflictCount atomic.Int32
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+mainReq.ID+"/steps/"+cycle2Step3ID+"/approve", map[string]any{}, finCookies, finHdr)
			switch r.Code {
			case http.StatusOK:
				okCount.Add(1)
			case http.StatusConflict:
				conflictCount.Add(1)
			default:
				t.Errorf("unexpected concurrent approve status %d: %s", r.Code, r.Body.String())
			}
		}()
	}
	wg.Wait()
	if okCount.Load() != 1 || conflictCount.Load() != 49 {
		t.Fatalf("expected 1 OK / 49 Conflict in 50-way approve race, got %d OK / %d Conflict", okCount.Load(), conflictCount.Load())
	}

	// GET /api/v1/requests/{requestId}
	rec = stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+mainReq.ID, nil, appCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /requests/{id} approved")
	approvedDetail := assertMatchesOpenAPISchema(t, doc, "RequestDetail", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/requests/{requestId}")
	if approvedDetail["status"] != "approved" {
		t.Fatalf("expected approved status, got %v", approvedDetail["status"])
	}

	// GET /api/v1/requests/{requestId}/print now succeeds.
	rec = stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+mainReq.ID+"/print", nil, appCookies, nil)
	requireStatus(t, rec, http.StatusOK, "GET /requests/{id}/print")
	assertMatchesOpenAPISchema(t, doc, "RequestDetail", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/requests/{requestId}/print")

	// --- 8. Reject flow ---
	rec = stack.doJSON(t, http.MethodPost, "/api/v1/requests", map[string]any{
		"request_type_id": rt.ID,
		"title":           "却下テスト申請",
		"amount_yen":      20_000,
		"field_values":    map[string]any{"vendor": "BadCo"},
	}, appCookies, appHdr)
	requireStatus(t, rec, http.StatusCreated, "create reject test req")
	var rejReq struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &rejReq)
	rec = stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+rejReq.ID+"/submit", nil, appCookies, appHdr)
	requireStatus(t, rec, http.StatusOK, "submit reject test req")
	rejStepID := extractSteps(t, assertMatchesOpenAPISchema(t, doc, "RequestDetail", rec.Body.Bytes()))[0]["id"].(string)

	rec = stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+rejReq.ID+"/steps/"+rejStepID+"/reject", map[string]any{
		"comment": "予算超過のため今回は見送り却下とします。",
	}, chiefCookies, chiefHdr)
	requireStatus(t, rec, http.StatusOK, "reject step")
	rejDetail := assertMatchesOpenAPISchema(t, doc, "RequestDetail", rec.Body.Bytes())
	markCovered(http.MethodPost, "/api/v1/requests/{requestId}/steps/{stepId}/reject")
	if rejDetail["status"] != "rejected" {
		t.Fatalf("expected rejected status, got %v", rejDetail["status"])
	}

	// --- 9. Withdraw flow ---
	rec = stack.doJSON(t, http.MethodPost, "/api/v1/requests", map[string]any{
		"request_type_id": rt.ID,
		"title":           "取り下げテスト申請",
		"amount_yen":      20_000,
		"field_values":    map[string]any{"vendor": "SelfCancel"},
	}, appCookies, appHdr)
	requireStatus(t, rec, http.StatusCreated, "create withdraw test req")
	var wdReq struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &wdReq)
	requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+wdReq.ID+"/submit", nil, appCookies, appHdr), http.StatusOK, "submit withdraw test req")

	rec = stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+wdReq.ID+"/withdraw", map[string]any{
		"reason": "申請内容に誤りがあったため取り下げます。",
	}, appCookies, appHdr)
	requireStatus(t, rec, http.StatusOK, "withdraw request")
	wdDetail := assertMatchesOpenAPISchema(t, doc, "RequestDetail", rec.Body.Bytes())
	markCovered(http.MethodPost, "/api/v1/requests/{requestId}/withdraw")
	if wdDetail["status"] != "withdrawn" {
		t.Fatalf("expected withdrawn status, got %v", wdDetail["status"])
	}

	// --- 10. Audit events recorded ---
	for _, ev := range []string{
		workflow.EventTypeDraftCreated,
		workflow.EventTypeDraftUpdated,
		workflow.EventTypeDraftDeleted,
		workflow.EventTypeSubmitted,
		workflow.EventTypeResubmitted,
		workflow.EventTypeWithdrawn,
		workflow.EventTypeStepApproved,
		workflow.EventTypeStepReturned,
		workflow.EventTypeStepRejected,
		workflow.EventTypeRequestApproved,
		workflow.EventTypeRequestRejected,
		workflow.EventTypeWatcherAdded,
		workflow.EventTypeWatcherRemoved,
		workflow.EventTypeCommentCreated,
	} {
		var count int
		if err := stack.pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE event_type = $1`, ev).Scan(&count); err != nil {
			t.Fatalf("query audit %s: %v", ev, err)
		}
		if count < 1 {
			t.Fatalf("expected at least 1 audit event %s, got %d", ev, count)
		}
	}
}

func extractSteps(t *testing.T, payload map[string]any) []map[string]any {
	t.Helper()
	raw, ok := payload["steps"].([]any)
	if !ok {
		t.Fatalf("steps field missing or not array: %+v", payload["steps"])
	}
	out := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		m, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("step item not object: %T", item)
		}
		out = append(out, m)
	}
	return out
}

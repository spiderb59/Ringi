package endpoint_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
)

type matrixSession struct {
	user    org.AdminUser
	cookies []*http.Cookie
	csrfHdr map[string]string
}

func (s *endpointStack) seedAndLoginMatrixUser(
	t *testing.T,
	doc openAPIDoc,
	email, nameJA, nameEN, deptID string,
	tier org.Tier,
	roleCodes ...string,
) matrixSession {
	t.Helper()
	u := s.seedUser(t, email, staffPW, nameJA, nameEN, deptID, tier, roleCodes...)
	ck, csrf := s.loginWithEmailOTP(t, doc, email, staffPW)
	return matrixSession{
		user:    u,
		cookies: []*http.Cookie{ck},
		csrfHdr: map[string]string{httpapi.CSRFHeaderName: csrf},
	}
}

func TestCrossDepartmentSecurityAndIDORMatrix(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping postgres integration test in -short mode")
	}

	doc := loadOpenAPIDoc(t)
	stack := newEndpointStack(t)
	ctx := t.Context()

	// Seed the 5 corporate departments required by the Unit 9 IDOR matrix:
	// Product (with TWO Department Heads), Sales, Customer Service, Finance & Admin, and Internal Audit.
	prod := stack.seedDepartment(t, "MTX_PROD", "プロダクト部", "Product")
	sales := stack.seedDepartment(t, "MTX_SALES", "営業部", "Sales")
	cs := stack.seedDepartment(t, "MTX_CS", "カスタマーサービス部", "Customer Service")
	fin := stack.seedDepartment(t, "MTX_FIN", "経理・管理部", "Finance & Admin")
	auditDept := stack.seedDepartment(t, "MTX_AUDIT", "内部監査室", "Internal Audit")

	// Provision system admin + full multi-department roster.
	sysAdmin := stack.seedAndLoginMatrixUser(t, doc, "mtx-sysadmin@ringi.test", "小林 拓海", "Takumi Kobayashi", prod.ID, org.TierManager, org.RoleCodeAdmin, "applicant")

	prodHeadA := stack.seedAndLoginMatrixUser(t, doc, "mtx-prod-head-a@ringi.test", "田中 蓮", "Ren Tanaka", prod.ID, org.TierDepartmentHead, "approver", "applicant")
	prodHeadB := stack.seedAndLoginMatrixUser(t, doc, "mtx-prod-head-b@ringi.test", "佐々木 翼", "Tsubasa Sasaki", prod.ID, org.TierDepartmentHead, "approver", "applicant")
	prodMgr := stack.seedAndLoginMatrixUser(t, doc, "mtx-prod-mgr@ringi.test", "プロダクト課長", "Product Manager", prod.ID, org.TierManager, "approver", "applicant")
	prodEmp1 := stack.seedAndLoginMatrixUser(t, doc, "mtx-prod-emp1@ringi.test", "プロダクト社員1", "Product Employee 1", prod.ID, org.TierEmployee, "applicant")
	prodEmp2 := stack.seedAndLoginMatrixUser(t, doc, "mtx-prod-emp2@ringi.test", "プロダクト同僚2", "Product Peer 2", prod.ID, org.TierEmployee, "applicant")

	salesHead := stack.seedAndLoginMatrixUser(t, doc, "mtx-sales-head@ringi.test", "山本 誠一", "Seiichi Yamamoto", sales.ID, org.TierDepartmentHead, "approver", "applicant")
	salesMgr := stack.seedAndLoginMatrixUser(t, doc, "mtx-sales-mgr@ringi.test", "高橋 美咲", "Misaki Takahashi", sales.ID, org.TierManager, "approver", "applicant")
	salesProxyMgr := stack.seedAndLoginMatrixUser(t, doc, "mtx-sales-proxy@ringi.test", "森 大地", "Daichi Mori", sales.ID, org.TierManager, "approver", "applicant")
	salesEmp1 := stack.seedAndLoginMatrixUser(t, doc, "mtx-sales-emp1@ringi.test", "佐藤 健太", "Kenta Sato", sales.ID, org.TierEmployee, "applicant")
	salesEmp2 := stack.seedAndLoginMatrixUser(t, doc, "mtx-sales-emp2@ringi.test", "営業同僚", "Sales Peer", sales.ID, org.TierEmployee, "applicant")

	csHead := stack.seedAndLoginMatrixUser(t, doc, "mtx-cs-head@ringi.test", "CS部長", "CS Head", cs.ID, org.TierDepartmentHead, "approver", "applicant")
	csMgr := stack.seedAndLoginMatrixUser(t, doc, "mtx-cs-mgr@ringi.test", "吉田 芽衣", "Mei Yoshida", cs.ID, org.TierManager, "approver", "applicant")
	csEmp := stack.seedAndLoginMatrixUser(t, doc, "mtx-cs-emp@ringi.test", "加藤 宙", "Sora Kato", cs.ID, org.TierEmployee, "applicant")

	finHead := stack.seedAndLoginMatrixUser(t, doc, "mtx-fin-head@ringi.test", "経理部長", "Finance Head", fin.ID, org.TierDepartmentHead, "approver", "applicant")
	finApprover := stack.seedAndLoginMatrixUser(t, doc, "mtx-fin-approver@ringi.test", "伊藤 遥", "Haruka Ito", fin.ID, org.TierManager, "approver", "applicant")
	wfAdmin := stack.seedAndLoginMatrixUser(t, doc, "mtx-wf-admin@ringi.test", "中村 彩香", "Ayaka Nakamura", fin.ID, org.TierManager, "workflow_admin", "applicant")

	auditor := stack.seedAndLoginMatrixUser(t, doc, "mtx-auditor@ringi.test", "藤本 賢治", "Kenji Fujimoto", auditDept.ID, org.TierDepartmentHead, "auditor")

	// Mark Haruka Ito as sole active finance_approver and wire primary department leaders.
	if _, err := stack.pool.Exec(ctx, `UPDATE users SET is_finance_approver = false WHERE is_finance_approver = true`); err != nil {
		t.Fatalf("clear finance approvers: %v", err)
	}
	if _, err := stack.pool.Exec(ctx, `UPDATE users SET is_finance_approver = true WHERE id = $1::uuid`, finApprover.user.ID); err != nil {
		t.Fatalf("set finance approver: %v", err)
	}

	assignLeaders := func(d org.AdminDepartment, chiefID, headID string) {
		t.Helper()
		if _, err := stack.orgStore.UpdateDepartment(ctx, org.UpdateDepartmentInput{
			ID:                      d.ID,
			NameJA:                  d.NameJA,
			NameEN:                  d.NameEN,
			PrimarySectionChiefID:   &chiefID,
			PrimaryDepartmentHeadID: &headID,
			IsActive:                true,
			ActorID:                 sysAdmin.user.ID,
		}); err != nil {
			t.Fatalf("UpdateDepartment(%s): %v", d.Code, err)
		}
	}
	assignLeaders(prod, prodMgr.user.ID, prodHeadA.user.ID)
	assignLeaders(sales, salesMgr.user.ID, salesHead.user.ID)
	assignLeaders(cs, csMgr.user.ID, csHead.user.ID)
	assignLeaders(fin, finApprover.user.ID, finHead.user.ID)
	_ = auditDept

	// Verify Product department reports BOTH Department Heads (prodHeadA & prodHeadB).
	prodAdminView, err := stack.orgStore.GetAdminDepartment(ctx, prod.ID)
	if err != nil {
		t.Fatalf("GetAdminDepartment(prod): %v", err)
	}
	if len(prodAdminView.DepartmentHeads) != 2 {
		t.Fatalf("expected 2 Department Heads in Product, got %d", len(prodAdminView.DepartmentHeads))
	}

	// Create 3 request types via workflow_admin (Ayaka Nakamura — catalog:manage):
	// 1. MTX_LEAVE (amount_policy=none): 1 step -> applicant_section_chief (strictly department-internal, no Finance step!)
	// 2. MTX_PURCHASE (amount_policy=required): chief -> head (>=100,000) -> finance_approver
	// 3. MTX_MGR_EXPENSE (amount_policy=required): head -> finance_approver (for managers submitting own requests under Q2=B)
	createTypeWithSteps := func(code, nameJA, nameEN, amountPolicy string, steps []map[string]any) string {
		t.Helper()
		rec := stack.doJSON(t, http.MethodPost, "/api/v1/admin/request-types", map[string]any{
			"code":          code,
			"name_ja":       nameJA,
			"name_en":       nameEN,
			"amount_policy": amountPolicy,
			"field_defs":    []map[string]any{},
			"is_active":     true,
		}, wfAdmin.cookies, wfAdmin.csrfHdr)
		requireStatus(t, rec, http.StatusCreated, "wfAdmin create request type "+code)
		var out struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode request type %s: %v", code, err)
		}
		stepRec := stack.doJSON(t, http.MethodPut, "/api/v1/admin/request-types/"+out.ID+"/steps", map[string]any{
			"steps": steps,
		}, wfAdmin.cookies, wfAdmin.csrfHdr)
		requireStatus(t, stepRec, http.StatusOK, "wfAdmin set steps "+code)
		return out.ID
	}

	leaveTypeID := createTypeWithSteps("MTX_LEAVE", "有給休暇申請", "Paid Leave", "none", []map[string]any{
		{"name_ja": "課長承認", "name_en": "Manager Approval", "target_kind": "role", "target_role": "applicant_section_chief"},
	})
	purchaseTypeID := createTypeWithSteps("MTX_PURCHASE", "購買稟議", "Purchase", "required", []map[string]any{
		{"name_ja": "課長承認", "name_en": "Manager Approval", "target_kind": "role", "target_role": "applicant_section_chief"},
		{"name_ja": "部長承認", "name_en": "Department Head Approval", "target_kind": "role", "target_role": "applicant_department_head", "min_amount_yen": 100_000},
		{"name_ja": "経理承認", "name_en": "Finance Approval", "target_kind": "role", "target_role": "finance_approver"},
	})
	mgrExpenseTypeID := createTypeWithSteps("MTX_MGR_EXP", "管理職経費申請", "Manager Expense", "required", []map[string]any{
		{"name_ja": "部長承認", "name_en": "Department Head Approval", "target_kind": "role", "target_role": "applicant_department_head"},
		{"name_ja": "経理承認", "name_en": "Finance Approval", "target_kind": "role", "target_role": "finance_approver"},
	})

	// =========================================================================
	// 1. REAL DB-BACKED 2FA_PENDING PRE-AUTH TOKEN ISOLATION + CSRF ENFORCEMENT
	// =========================================================================
	t.Run("real_2fa_pending_cookie_rejected_on_all_privileged_surfaces", func(t *testing.T) {
		loginRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email":    sysAdmin.user.Email,
			"password": staffPW,
		}, nil, nil)
		requireStatus(t, loginRec, http.StatusOK, "stage-1 login for 2fa_pending probe")
		preCk := findCookie(loginRec.Result().Cookies(), httpapi.PreAuthCookieName)
		if preCk == nil || preCk.Value == "" {
			t.Fatal("expected ringi_2fa_pending cookie from stage-1 login")
		}
		// Present pre-auth token BOTH under ringi_2fa_pending AND forged into ringi_session.
		forgedSessionCk := &http.Cookie{Name: httpapi.SessionCookieName, Value: preCk.Value} //nolint:gosec // G124: synthetic attack cookie.
		probeCookies := []*http.Cookie{preCk, forgedSessionCk}

		for _, probe := range []struct {
			method string
			path   string
			body   any
		}{
			{http.MethodGet, "/api/v1/auth/me", nil},
			{http.MethodGet, "/api/v1/requests", nil},
			{http.MethodPost, "/api/v1/requests", map[string]any{"request_type_id": leaveTypeID, "title": "Bypass"}},
			{http.MethodGet, "/api/v1/admin/users", nil},
			{http.MethodGet, "/api/v1/admin/audit-events", nil},
			{http.MethodPost, "/api/v1/admin/dev-tools/testdata/generate", map[string]any{"pattern": "all"}},
		} {
			rec := stack.doJSON(t, probe.method, probe.path, probe.body, probeCookies, sysAdmin.csrfHdr)
			requireStatus(t, rec, http.StatusUnauthorized, "2fa_pending must fail closed on "+probe.method+" "+probe.path)
		}
	})

	t.Run("csrf_enforced_against_cross_session_token_swap", func(t *testing.T) {
		// sysAdmin cookie paired with salesEmp1's valid CSRF token must be rejected with 403 csrf_invalid.
		rec := stack.doJSON(t, http.MethodPost, "/api/v1/requests", map[string]any{
			"request_type_id": leaveTypeID,
			"title":           "Cross-session CSRF probe",
		}, sysAdmin.cookies, salesEmp1.csrfHdr)
		requireStatus(t, rec, http.StatusForbidden, "cross-session CSRF token swap must return 403")
	})

	// =========================================================================
	// 2. DRAFT PRIVACY ACROSS ALL 5 DEPARTMENTS & ALL TIERS (INCLUDING AUDITOR)
	// =========================================================================
	t.Run("draft_strictly_private_to_applicant_across_all_departments_and_roles", func(t *testing.T) {
		createRec := stack.doJSON(t, http.MethodPost, "/api/v1/requests", map[string]any{
			"request_type_id": purchaseTypeID,
			"title":           "営業部 未提出ドラフト",
			"amount_yen":      180_000,
		}, salesEmp1.cookies, salesEmp1.csrfHdr)
		requireStatus(t, createRec, http.StatusCreated, "salesEmp1 create draft")
		var draft struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(createRec.Body.Bytes(), &draft); err != nil {
			t.Fatalf("decode draft: %v", err)
		}

		// Owner can read draft.
		requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+draft.ID, nil, salesEmp1.cookies, nil), http.StatusOK, "owner reads own draft")

		// Every other persona across all 5 departments gets 404 Not Found on read, edit, submit, delete, watchers, comments.
		nonOwners := []struct {
			label string
			sess  matrixSession
		}{
			{"sales peer", salesEmp2},
			{"sales manager", salesMgr},
			{"sales proxy manager", salesProxyMgr},
			{"sales head", salesHead},
			{"product head A", prodHeadA},
			{"product head B", prodHeadB},
			{"cs manager", csMgr},
			{"cs employee", csEmp},
			{"finance approver", finApprover},
			{"workflow admin", wfAdmin},
			{"internal auditor", auditor},
			{"system admin", sysAdmin},
		}
		for _, caller := range nonOwners {
			requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+draft.ID, nil, caller.sess.cookies, nil), http.StatusNotFound, caller.label+" GET draft")
			requireStatus(t, stack.doJSON(t, http.MethodPut, "/api/v1/requests/"+draft.ID, map[string]any{"title": "Tamper", "amount_yen": 1000}, caller.sess.cookies, caller.sess.csrfHdr), http.StatusNotFound, caller.label+" PUT draft")
			requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+draft.ID+"/submit", nil, caller.sess.cookies, caller.sess.csrfHdr), http.StatusNotFound, caller.label+" submit draft")
			requireStatus(t, stack.doJSON(t, http.MethodDelete, "/api/v1/requests/"+draft.ID, nil, caller.sess.cookies, caller.sess.csrfHdr), http.StatusNotFound, caller.label+" DELETE draft")
			requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+draft.ID+"/watchers", nil, caller.sess.cookies, nil), http.StatusNotFound, caller.label+" GET draft watchers")
			requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+draft.ID+"/comments", map[string]any{"body": "peek"}, caller.sess.cookies, caller.sess.csrfHdr), http.StatusNotFound, caller.label+" POST draft comment")
		}
	})

	// =========================================================================
	// 3. PRODUCT MULTI-HEAD VISIBILITY VS CROSS-DEPT & STEP-ORACLE IDOR (404)
	// =========================================================================
	t.Run("product_two_department_heads_and_cross_department_idor_matrix", func(t *testing.T) {
		createRec := stack.doJSON(t, http.MethodPost, "/api/v1/requests", map[string]any{
			"request_type_id": leaveTypeID,
			"title":           "プロダクト部 私用有給休暇",
		}, prodEmp1.cookies, prodEmp1.csrfHdr)
		requireStatus(t, createRec, http.StatusCreated, "prodEmp1 create leave")
		var leaveReq struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(createRec.Body.Bytes(), &leaveReq); err != nil {
			t.Fatalf("decode leaveReq: %v", err)
		}
		subRec := stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+leaveReq.ID+"/submit", nil, prodEmp1.cookies, prodEmp1.csrfHdr)
		requireStatus(t, subRec, http.StatusOK, "prodEmp1 submit leave")
		leavePayload := assertMatchesOpenAPISchema(t, doc, "RequestDetail", subRec.Body.Bytes())
		step1ID := extractSteps(t, leavePayload)[0]["id"].(string)

		// Authorized viewers: applicant, prodMgr (step assignee + upward), BOTH Product Department Heads (prodHeadA & prodHeadB), and auditor.
		for _, allowed := range []struct {
			label string
			sess  matrixSession
		}{
			{"applicant prodEmp1", prodEmp1},
			{"assignee prodMgr", prodMgr},
			{"Product Head A (primary)", prodHeadA},
			{"Product Head B (co-head)", prodHeadB},
			{"Internal Auditor", auditor},
		} {
			requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+leaveReq.ID, nil, allowed.sess.cookies, nil), http.StatusOK, allowed.label+" can view Product leave")
		}

		// Both Product co-Department Heads see prodEmp1's request in GET /api/v1/requests/department.
		for _, coHead := range []matrixSession{prodHeadA, prodHeadB} {
			deptRec := stack.doJSON(t, http.MethodGet, "/api/v1/requests/department?limit=20&offset=0", nil, coHead.cookies, nil)
			requireStatus(t, deptRec, http.StatusOK, "co-head GET /requests/department")
			if !jsonListContainsID(t, deptRec.Body.Bytes(), "requests", leaveReq.ID) {
				t.Fatalf("expected co-head %s to see subordinate request %s in /requests/department", coHead.user.Email, leaveReq.ID)
			}
		}

		// Unauthorized callers across peer, Sales (including Sales Head!), Customer Service, and Finance (not on Leave chain!): ALL 404!
		deniedIDOR := []struct {
			label      string
			sess       matrixSession
			isApprover bool
		}{
			{"Product peer prodEmp2", prodEmp2, false},
			{"Sales Head Yamamoto (proves dept_head is not global)", salesHead, true},
			{"Sales Manager Takahashi", salesMgr, true},
			{"Sales Employee Sato", salesEmp1, false},
			{"CS Head", csHead, true},
			{"CS Manager Yoshida", csMgr, true},
			{"CS Employee Kato", csEmp, false},
			{"Finance Approver Ito (not on Leave chain)", finApprover, true},
			{"Workflow Admin Nakamura", wfAdmin, false},
		}
		for _, caller := range deniedIDOR {
			requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+leaveReq.ID, nil, caller.sess.cookies, nil), http.StatusNotFound, caller.label+" GET /requests/{id} IDOR 404")
			requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+leaveReq.ID+"/watchers", nil, caller.sess.cookies, nil), http.StatusNotFound, caller.label+" GET /watchers IDOR 404")
			requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+leaveReq.ID+"/comments", nil, caller.sess.cookies, nil), http.StatusNotFound, caller.label+" GET /comments IDOR 404")
			requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+leaveReq.ID+"/comments", map[string]any{"body": "unauthorized"}, caller.sess.cookies, caller.sess.csrfHdr), http.StatusNotFound, caller.label+" POST /comments IDOR 404")
			requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+leaveReq.ID+"/watchers", map[string]any{"user_id": caller.sess.user.ID}, caller.sess.cookies, caller.sess.csrfHdr), http.StatusNotFound, caller.label+" POST /watchers IDOR 404")
			requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+leaveReq.ID+"/withdraw", map[string]any{"reason": "無権限の取り下げ試行です。"}, caller.sess.cookies, caller.sess.csrfHdr), http.StatusNotFound, caller.label+" POST /withdraw IDOR 404")

			if caller.isApprover {
				// Step-decision non-enumeration: cross-department approver probing active step MUST get 404 (not 403/409!).
				requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+leaveReq.ID+"/steps/"+step1ID+"/approve", map[string]any{}, caller.sess.cookies, caller.sess.csrfHdr), http.StatusNotFound, caller.label+" POST /approve active step IDOR 404")
				requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+leaveReq.ID+"/steps/"+step1ID+"/reject", map[string]any{"comment": "他部署からの不正な却下試行です"}, caller.sess.cookies, caller.sess.csrfHdr), http.StatusNotFound, caller.label+" POST /reject active step IDOR 404")
			}
		}

		// Visible non-assignee (prodHeadA can view prodEmp1's request, but step 1 is assigned to prodMgr) gets 403 Forbidden.
		requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+leaveReq.ID+"/steps/"+step1ID+"/approve", map[string]any{}, prodHeadA.cookies, prodHeadA.csrfHdr), http.StatusForbidden, "visible non-assignee prodHeadA approve -> 403")

		// Auditor is strictly read-only on submitted requests (403 on comments, watchers, step approve; 404 on withdraw).
		requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+leaveReq.ID+"/comments", map[string]any{"body": "監査コメント試行"}, auditor.cookies, auditor.csrfHdr), http.StatusForbidden, "auditor POST /comments -> 403")
		requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+leaveReq.ID+"/watchers", map[string]any{"user_id": csEmp.user.ID}, auditor.cookies, auditor.csrfHdr), http.StatusForbidden, "auditor POST /watchers -> 403")
		requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+leaveReq.ID+"/steps/"+step1ID+"/approve", map[string]any{}, auditor.cookies, auditor.csrfHdr), http.StatusForbidden, "auditor POST /approve -> 403")
		requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+leaveReq.ID+"/withdraw", map[string]any{"reason": "監査役による取り下げ試行です"}, auditor.cookies, auditor.csrfHdr), http.StatusNotFound, "auditor POST /withdraw -> 404")

		// Now prodMgr approves step 1 -> request becomes approved.
		requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+leaveReq.ID+"/steps/"+step1ID+"/approve", map[string]any{"comment": "承認いたします。"}, prodMgr.cookies, prodMgr.csrfHdr), http.StatusOK, "prodMgr approves leave")

		// Even AFTER decision, cross-department approver probing POST /steps/{stepId}/approve MUST still get 404 (not 409 Conflict!).
		requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+leaveReq.ID+"/steps/"+step1ID+"/approve", map[string]any{}, salesHead.cookies, salesHead.csrfHdr), http.StatusNotFound, "salesHead POST /approve decided step IDOR 404 (no 409 status leak)")
		requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+leaveReq.ID+"/print", nil, salesHead.cookies, nil), http.StatusNotFound, "salesHead GET /print IDOR 404")
		requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+leaveReq.ID+"/print", nil, prodHeadB.cookies, nil), http.StatusOK, "prodHeadB GET /print 200")
	})

	// =========================================================================
	// 4. SUBORDINATE & PEER-MANAGER UPWARD ISOLATION + FINANCE STEP VISIBILITY
	// =========================================================================
	t.Run("manager_own_request_hidden_from_subordinates_and_peer_managers", func(t *testing.T) {
		createRec := stack.doJSON(t, http.MethodPost, "/api/v1/requests", map[string]any{
			"request_type_id": mgrExpenseTypeID,
			"title":           "営業課長 出張精算",
			"amount_yen":      120_000,
		}, salesMgr.cookies, salesMgr.csrfHdr)
		requireStatus(t, createRec, http.StatusCreated, "salesMgr create own expense")
		var mgrReq struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(createRec.Body.Bytes(), &mgrReq); err != nil {
			t.Fatalf("decode mgrReq: %v", err)
		}
		subRec := stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+mgrReq.ID+"/submit", nil, salesMgr.cookies, salesMgr.csrfHdr)
		requireStatus(t, subRec, http.StatusOK, "salesMgr submit own expense")
		step1ID := extractSteps(t, assertMatchesOpenAPISchema(t, doc, "RequestDetail", subRec.Body.Bytes()))[0]["id"].(string)

		// Upward Sales Head and cross-dept Step 2 Finance Approver can view.
		requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+mgrReq.ID, nil, salesHead.cookies, nil), http.StatusOK, "salesHead views salesMgr request")
		requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+mgrReq.ID, nil, finApprover.cookies, nil), http.StatusOK, "finApprover views instantiated cross-dept request")
		// Finance Approver cannot jump ahead and approve Step 1 while Step 1 belongs to salesHead -> 403.
		requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+mgrReq.ID+"/steps/"+step1ID+"/approve", map[string]any{}, finApprover.cookies, finApprover.csrfHdr), http.StatusForbidden, "finApprover cannot approve step 1 early -> 403")

		// Sales subordinate (salesEmp1) and peer Sales manager (salesProxyMgr) get 404!
		requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+mgrReq.ID, nil, salesEmp1.cookies, nil), http.StatusNotFound, "subordinate salesEmp1 cannot view manager request -> 404")
		requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+mgrReq.ID, nil, salesProxyMgr.cookies, nil), http.StatusNotFound, "peer manager salesProxyMgr cannot view peer manager request -> 404")
		peerDeptRec := stack.doJSON(t, http.MethodGet, "/api/v1/requests/department?limit=20&offset=0", nil, salesProxyMgr.cookies, nil)
		requireStatus(t, peerDeptRec, http.StatusOK, "salesProxyMgr GET /requests/department")
		if jsonListContainsID(t, peerDeptRec.Body.Bytes(), "requests", mgrReq.ID) {
			t.Fatalf("peer manager must not see peer manager's request %s in /requests/department", mgrReq.ID)
		}
	})

	// =========================================================================
	// 5. PROXY DELEGATION ROUTING, SELF-APPROVAL BAN & EXPIRY IDOR REVOCATION
	// =========================================================================
	t.Run("proxy_delegation_routing_attribution_expiry_and_self_approval_ban", func(t *testing.T) {
		// Create two submitted Sales employee requests waiting on salesMgr (Step 1).
		submitSalesPurchase := func(applicant matrixSession, title string) (string, string) {
			t.Helper()
			cRec := stack.doJSON(t, http.MethodPost, "/api/v1/requests", map[string]any{
				"request_type_id": purchaseTypeID,
				"title":           title,
				"amount_yen":      45_000,
			}, applicant.cookies, applicant.csrfHdr)
			requireStatus(t, cRec, http.StatusCreated, "create "+title)
			var r struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(cRec.Body.Bytes(), &r); err != nil {
				t.Fatalf("decode %s: %v", title, err)
			}
			sRec := stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+r.ID+"/submit", nil, applicant.cookies, applicant.csrfHdr)
			requireStatus(t, sRec, http.StatusOK, "submit "+title)
			st1 := extractSteps(t, assertMatchesOpenAPISchema(t, doc, "RequestDetail", sRec.Body.Bytes()))[0]["id"].(string)
			return r.ID, st1
		}

		actedReqID, actedStep1ID := submitSalesPurchase(salesEmp1, "代理承認される申請")
		untouchedReqID, untouchedStep1ID := submitSalesPurchase(salesEmp2, "代理期間終了後にアクセス不能となる未処理申請")
		proxyOwnReqID, proxyOwnStep1ID := submitSalesPurchase(salesProxyMgr, "代理承認者自身の自己承認禁止テスト申請")

		// Note: salesProxyMgr is a manager, while salesEmp1/salesEmp2 are employees in Sales,
		// so to test pure cross-department proxy delegation without upward-tier overlap, also delegate to csMgr!
		now := stack.clock.Now()
		delRec := stack.doJSON(t, http.MethodPost, "/api/v1/delegations", map[string]any{
			"delegate_id": csMgr.user.ID,
			"starts_at":   now.Add(-1 * time.Hour).Format(time.RFC3339),
			"ends_at":     now.Add(2 * time.Hour).Format(time.RFC3339),
			"reason":      "出張中の代理承認",
		}, salesMgr.cookies, salesMgr.csrfHdr)
		requireStatus(t, delRec, http.StatusCreated, "salesMgr delegates to csMgr")
		var delItem struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(delRec.Body.Bytes(), &delItem); err != nil {
			t.Fatalf("decode delegation: %v", err)
		}

		// Also create delegation from salesMgr -> salesProxyMgr to verify proxy self-approval ban!
		selfBanDelRec := stack.doJSON(t, http.MethodPost, "/api/v1/delegations", map[string]any{
			"delegate_id": salesProxyMgr.user.ID,
			"starts_at":   now.Add(-1 * time.Hour).Format(time.RFC3339),
			"ends_at":     now.Add(2 * time.Hour).Format(time.RFC3339),
			"reason":      "課長間の相互代理",
		}, salesMgr.cookies, salesMgr.csrfHdr)
		requireStatus(t, selfBanDelRec, http.StatusCreated, "salesMgr delegates to salesProxyMgr")

		// Proxy self-approval ban: salesProxyMgr submitted proxyOwnReqID (assigned to salesMgr).
		// Even with an active delegation from salesMgr, salesProxyMgr MUST NOT see proxyOwnReqID in /dashboard/pending
		// and MUST get 403 Forbidden if attempting POST /approve!
		proxyPending := stack.doJSON(t, http.MethodGet, "/api/v1/dashboard/pending?limit=50&offset=0", nil, salesProxyMgr.cookies, nil)
		requireStatus(t, proxyPending, http.StatusOK, "salesProxyMgr GET /dashboard/pending")
		if jsonListContainsID(t, proxyPending.Body.Bytes(), "requests", proxyOwnReqID) {
			t.Fatalf("proxy self-approval leak: delegate's own request %s appeared in /dashboard/pending", proxyOwnReqID)
		}
		requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+proxyOwnReqID+"/steps/"+proxyOwnStep1ID+"/approve", map[string]any{}, salesProxyMgr.cookies, salesProxyMgr.csrfHdr), http.StatusForbidden, "proxy self-approval must return 403 Forbidden")

		// During active window [now-1h, now+2h): cross-dept csMgr sees BOTH actedReqID & untouchedReqID in /dashboard/pending,
		// can view both via GET /requests/{id}, and approves actedReqID on behalf of salesMgr!
		csPending := stack.doJSON(t, http.MethodGet, "/api/v1/dashboard/pending?limit=50&offset=0", nil, csMgr.cookies, nil)
		requireStatus(t, csPending, http.StatusOK, "csMgr GET /dashboard/pending during active window")
		if !jsonListContainsID(t, csPending.Body.Bytes(), "requests", actedReqID) || !jsonListContainsID(t, csPending.Body.Bytes(), "requests", untouchedReqID) {
			t.Fatalf("expected csMgr pending queue to contain delegated requests %s and %s: %s", actedReqID, untouchedReqID, csPending.Body.String())
		}
		requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+untouchedReqID, nil, csMgr.cookies, nil), http.StatusOK, "csMgr views untouched delegated request during active window")

		approveRec := stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+actedReqID+"/steps/"+actedStep1ID+"/approve", map[string]any{
			"comment": "高橋課長の代理として承認します。",
		}, csMgr.cookies, csMgr.csrfHdr)
		requireStatus(t, approveRec, http.StatusOK, "csMgr proxy-approves actedReqID")

		// Verify DB recorded acted_by_user_id = csMgr AND acted_on_behalf_of_id = salesMgr in both step_instances and audit_events!
		var actedBy, onBehalf string
		if err := stack.pool.QueryRow(ctx, `SELECT acted_by_user_id::text, acted_on_behalf_of_id::text FROM step_instances WHERE id = $1::uuid`, actedStep1ID).Scan(&actedBy, &onBehalf); err != nil {
			t.Fatalf("query proxy step_instance attribution: %v", err)
		}
		if actedBy != csMgr.user.ID || onBehalf != salesMgr.user.ID {
			t.Fatalf("step_instances proxy attribution = (acted_by=%s, on_behalf=%s), want (%s, %s)", actedBy, onBehalf, csMgr.user.ID, salesMgr.user.ID)
		}
		var auditOnBehalf string
		if err := stack.pool.QueryRow(ctx, `SELECT on_behalf_of_id::text FROM audit_events WHERE entity_id = $1::uuid AND event_type = 'step.approved'`, actedReqID).Scan(&auditOnBehalf); err != nil {
			t.Fatalf("query audit_events proxy attribution: %v", err)
		}
		if auditOnBehalf != salesMgr.user.ID {
			t.Fatalf("audit_events.on_behalf_of_id = %s, want %s", auditOnBehalf, salesMgr.user.ID)
		}

		// Advance clock past ends_at (+3 hours): csMgr IMMEDIATELY loses access to untouchedReqID (404),
		// while retaining participant read visibility on actedReqID where csMgr actually acted!
		stack.clock.Advance(3 * time.Hour)

		requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+untouchedReqID, nil, csMgr.cookies, nil), http.StatusNotFound, "expired delegate loses GET visibility on untouched request -> 404")
		requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+untouchedReqID+"/steps/"+untouchedStep1ID+"/approve", map[string]any{}, csMgr.cookies, csMgr.csrfHdr), http.StatusNotFound, "expired delegate POST /approve on untouched request -> 404")
		csPendingAfter := stack.doJSON(t, http.MethodGet, "/api/v1/dashboard/pending?limit=50&offset=0", nil, csMgr.cookies, nil)
		requireStatus(t, csPendingAfter, http.StatusOK, "csMgr GET /dashboard/pending after expiry")
		if jsonListContainsID(t, csPendingAfter.Body.Bytes(), "requests", untouchedReqID) {
			t.Fatalf("expired delegation still surfaced untouched request %s in /dashboard/pending", untouchedReqID)
		}
		requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/requests/"+actedReqID, nil, csMgr.cookies, nil), http.StatusOK, "delegate who acted retains historical participant view")

		// Cross-user delegation IDOR: csEmp cannot update or revoke salesMgr's delegation -> 404, nor create delegation for salesMgr -> 403.
		requireStatus(t, stack.doJSON(t, http.MethodDelete, "/api/v1/delegations/"+delItem.ID, nil, csEmp.cookies, csEmp.csrfHdr), http.StatusNotFound, "cross-user DELETE /delegations/{id} -> 404")
		requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/delegations", map[string]any{
			"principal_id": salesMgr.user.ID,
			"delegate_id":  csEmp.user.ID,
			"starts_at":    now.Format(time.RFC3339),
			"ends_at":      now.Add(24 * time.Hour).Format(time.RFC3339),
		}, csEmp.cookies, csEmp.csrfHdr), http.StatusForbidden, "create delegation for another principal without manage_any -> 403")
	})

	// =========================================================================
	// 6. SCOPED RBAC BOUNDARIES (WORKFLOW_ADMIN VS AUDITOR VS APPLICANT)
	// =========================================================================
	t.Run("scoped_rbac_boundaries_enforced_across_admin_surfaces", func(t *testing.T) {
		// workflow_admin (departments:manage, catalog:manage, admin:docs) -> 403 on users, rbac, audit, ops, dev-tools.
		for _, deniedPath := range []string{
			"/api/v1/admin/users",
			"/api/v1/admin/rbac/roles",
			"/api/v1/admin/rbac/permissions",
			"/api/v1/admin/audit-events",
			"/api/v1/admin/audit-events/export.csv",
			"/api/v1/admin/ops/summary",
			"/api/v1/admin/dev-tools/testdata/batches",
		} {
			requireStatus(t, stack.doJSON(t, http.MethodGet, deniedPath, nil, wfAdmin.cookies, nil), http.StatusForbidden, "wfAdmin denied GET "+deniedPath)
		}
		requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/admin/ops/reminders/sweep", nil, wfAdmin.cookies, wfAdmin.csrfHdr), http.StatusForbidden, "wfAdmin denied POST /admin/ops/reminders/sweep")

		// auditor (audit:read, requests:read_all_submitted) -> 200 on audit explorer & CSV export, 403 on every write & other admin surfaces (incl. /admin/docs).
		requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/admin/audit-events?limit=10&offset=0", nil, auditor.cookies, nil), http.StatusOK, "auditor allowed GET /admin/audit-events")
		requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/admin/audit-events/export.csv", nil, auditor.cookies, nil), http.StatusOK, "auditor allowed GET /admin/audit-events/export.csv")
		requireStatus(t, stack.doJSON(t, http.MethodGet, "/api/v1/admin/docs?lang=jp", nil, sysAdmin.cookies, nil), http.StatusOK, "sysAdmin allowed GET /admin/docs")
		for _, deniedPath := range []string{
			"/api/v1/admin/docs?lang=jp",
			"/api/v1/admin/departments",
			"/api/v1/admin/users",
			"/api/v1/admin/rbac/roles",
			"/api/v1/admin/request-types",
			"/api/v1/admin/ops/summary",
			"/api/v1/admin/dev-tools/testdata/batches",
		} {
			requireStatus(t, stack.doJSON(t, http.MethodGet, deniedPath, nil, auditor.cookies, nil), http.StatusForbidden, "auditor denied GET "+deniedPath)
		}
		requireStatus(t, stack.doJSON(t, http.MethodPost, "/api/v1/requests", map[string]any{
			"request_type_id": leaveTypeID,
			"title":           "Auditor write attempt",
		}, auditor.cookies, auditor.csrfHdr), http.StatusForbidden, "auditor denied POST /requests")
	})
}

func jsonListContainsID(t *testing.T, raw []byte, field, targetID string) bool {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("unmarshal list payload envelope: %v (body=%s)", err, string(raw))
	}
	var items []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(m[field], &items); err != nil {
		t.Fatalf("unmarshal list field %q: %v (body=%s)", field, err, string(raw))
	}
	return slices.ContainsFunc(items, func(item struct {
		ID string `json:"id"`
	}) bool {
		return item.ID == targetID
	})
}

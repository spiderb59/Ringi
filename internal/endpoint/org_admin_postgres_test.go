package endpoint_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
)

const (
	missingUUID = "00000000-0000-4000-8000-000000000099"
	adminPW     = "admin-endpoint-password-2026"
	staffPW     = "staff-endpoint-password-2026"
)

func requireStatus(t *testing.T, rec *httptest.ResponseRecorder, want int, label string) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("%s = %d, want %d (body=%s)", label, rec.Code, want, rec.Body.String())
	}
}

func stringsOf(t *testing.T, v any) []string {
	t.Helper()
	raw, ok := v.([]any)
	if !ok {
		t.Fatalf("expected JSON array, got %T (%v)", v, v)
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		s, _ := item.(string)
		out = append(out, s)
	}
	return out
}

// exerciseOrgAdminChecklist covers all 21 department, user, and RBAC OpenAPI operations against real
// PostgreSQL through the full HTTP stack and marks each covered in the shared checklist map.
func exerciseOrgAdminChecklist(
	t *testing.T,
	stack *endpointStack,
	doc openAPIDoc,
	markCovered func(method, specPath string),
	adminCk *http.Cookie,
	adminHdr map[string]string,
) {
	t.Helper()
	ck := []*http.Cookie{adminCk}
	call := func(method, path string, body any) *httptest.ResponseRecorder {
		hdr := adminHdr
		if method == http.MethodGet {
			hdr = nil
		}
		return stack.doJSON(t, method, path, body, ck, hdr)
	}

	// GET /api/v1/departments (any authenticated user)
	rec := call(http.MethodGet, "/api/v1/departments", nil)
	requireStatus(t, rec, http.StatusOK, "GET /departments")
	if depts, _ := assertMatchesOpenAPISchema(t, doc, "DepartmentListResponse", rec.Body.Bytes())["departments"].([]any); len(depts) < 1 {
		t.Fatalf("expected at least one active department, got %d", len(depts))
	}
	markCovered(http.MethodGet, "/api/v1/departments")

	// GET /api/v1/users/directory
	rec = call(http.MethodGet, "/api/v1/users/directory", nil)
	requireStatus(t, rec, http.StatusOK, "GET /users/directory")
	assertMatchesOpenAPISchema(t, doc, "UserDirectoryListResponse", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/users/directory")

	// GET /api/v1/admin/departments
	rec = call(http.MethodGet, "/api/v1/admin/departments", nil)
	requireStatus(t, rec, http.StatusOK, "GET /admin/departments")
	assertMatchesOpenAPISchema(t, doc, "AdminDepartmentListResponse", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/admin/departments")

	// GET /api/v1/tier-labels (defaults)
	rec = call(http.MethodGet, "/api/v1/tier-labels", nil)
	requireStatus(t, rec, http.StatusOK, "GET /tier-labels")
	tierDefaults := assertMatchesOpenAPISchema(t, doc, "TierLabelsResponse", rec.Body.Bytes())
	if emp, _ := tierDefaults["employee"].(map[string]any); emp["overridden"] != false {
		t.Fatalf("expected default employee overridden=false, got %+v", emp)
	}
	markCovered(http.MethodGet, "/api/v1/tier-labels")

	// PUT /api/v1/admin/tier-labels (override then verify round-trip)
	rec = call(http.MethodPut, "/api/v1/admin/tier-labels", map[string]any{
		"version": 1,
		"manager": map[string]any{"ja": "チームリーダー", "en": "Team Lead"},
	})
	requireStatus(t, rec, http.StatusOK, "PUT /admin/tier-labels")
	tierUpdated := assertMatchesOpenAPISchema(t, doc, "TierLabelsResponse", rec.Body.Bytes())
	if mgr, _ := tierUpdated["manager"].(map[string]any); mgr["overridden"] != true {
		t.Fatalf("expected updated manager overridden=true, got %+v", mgr)
	} else if lbl, _ := mgr["label"].(map[string]any); lbl["ja"] != "チームリーダー" || lbl["en"] != "Team Lead" {
		t.Fatalf("unexpected updated manager tier labels: %+v", tierUpdated)
	}
	markCovered(http.MethodPut, "/api/v1/admin/tier-labels")

	// POST /api/v1/admin/departments
	rec = call(http.MethodPost, "/api/v1/admin/departments", map[string]any{
		"code": "FIN", "name_ja": "経理部", "name_en": "Finance",
	})
	requireStatus(t, rec, http.StatusCreated, "POST /admin/departments")
	finDept := assertMatchesOpenAPISchema(t, doc, "AdminDepartmentDetail", rec.Body.Bytes())
	finID := finDept["id"].(string)
	if finDept["code"] != "FIN" || finDept["is_active"] != true || finDept["member_count"] != float64(0) {
		t.Fatalf("unexpected created department: %+v", finDept)
	}
	markCovered(http.MethodPost, "/api/v1/admin/departments")

	// GET /api/v1/admin/departments/{departmentId}
	rec = call(http.MethodGet, "/api/v1/admin/departments/"+finID, nil)
	requireStatus(t, rec, http.StatusOK, "GET /admin/departments/{id}")
	assertMatchesOpenAPISchema(t, doc, "AdminDepartmentDetail", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/admin/departments/{departmentId}")

	// POST /api/v1/admin/users (department head, then employee reporting to the head)
	applicantRoleID := stack.roleIDByCode(t, "applicant")
	rec = call(http.MethodPost, "/api/v1/admin/users", map[string]any{
		"email": "head.fin@example.com", "password": staffPW,
		"display_name_ja": "経理 部長", "display_name_en": "Finance Head",
		"department_id": finID, "department_tier": "department_head",
		"role_ids": []string{applicantRoleID},
	})
	requireStatus(t, rec, http.StatusCreated, "POST /admin/users (head)")
	head := assertMatchesOpenAPISchema(t, doc, "AdminUserDetail", rec.Body.Bytes())
	headID := head["id"].(string)

	rec = call(http.MethodPost, "/api/v1/admin/users", map[string]any{
		"email": "emp.fin@example.com", "password": staffPW,
		"display_name_ja": "経理 社員", "display_name_en": "Finance Employee",
		"department_id": finID, "department_tier": "employee",
		"reports_to_id": headID, "role_ids": []string{applicantRoleID},
	})
	requireStatus(t, rec, http.StatusCreated, "POST /admin/users (employee)")
	emp := assertMatchesOpenAPISchema(t, doc, "AdminUserDetail", rec.Body.Bytes())
	empID := emp["id"].(string)
	if emp["reports_to_id"] != headID || !slices.Contains(stringsOf(t, emp["roles"]), "applicant") {
		t.Fatalf("unexpected created employee: %+v", emp)
	}
	if _, leaked := emp["password"]; leaked {
		t.Fatalf("admin user response must never expose password material: %+v", emp)
	}
	markCovered(http.MethodPost, "/api/v1/admin/users")

	// GET /api/v1/admin/users (filtered) and GET /api/v1/admin/users/{userId}
	rec = call(http.MethodGet, "/api/v1/admin/users?department_id="+finID+"&department_tier=employee", nil)
	requireStatus(t, rec, http.StatusOK, "GET /admin/users filtered")
	listed := assertMatchesOpenAPISchema(t, doc, "AdminUserListResponse", rec.Body.Bytes())["users"].([]any)
	if len(listed) != 1 || listed[0].(map[string]any)["id"] != empID {
		t.Fatalf("department+tier filter should return only the employee, got %+v", listed)
	}
	markCovered(http.MethodGet, "/api/v1/admin/users")

	rec = call(http.MethodGet, "/api/v1/admin/users/"+empID, nil)
	requireStatus(t, rec, http.StatusOK, "GET /admin/users/{id}")
	assertMatchesOpenAPISchema(t, doc, "AdminUserDetail", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/admin/users/{userId}")

	// PUT /api/v1/admin/users/{userId}
	rec = call(http.MethodPut, "/api/v1/admin/users/"+empID, map[string]any{
		"display_name_ja": "経理 主任", "display_name_en": "Finance Senior",
		"department_id": finID, "department_tier": "employee",
		"reports_to_id": headID, "is_finance_approver": true, "is_active": true,
	})
	requireStatus(t, rec, http.StatusOK, "PUT /admin/users/{id}")
	updatedEmp := assertMatchesOpenAPISchema(t, doc, "AdminUserDetail", rec.Body.Bytes())
	if updatedEmp["display_name_en"] != "Finance Senior" || updatedEmp["is_finance_approver"] != true {
		t.Fatalf("unexpected updated employee: %+v", updatedEmp)
	}
	markCovered(http.MethodPut, "/api/v1/admin/users/{userId}")

	// PUT /api/v1/admin/departments/{departmentId} (assign primary department head)
	rec = call(http.MethodPut, "/api/v1/admin/departments/"+finID, map[string]any{
		"name_ja": "財務経理部", "name_en": "Finance & Accounting",
		"primary_department_head_id": headID, "is_active": true,
	})
	requireStatus(t, rec, http.StatusOK, "PUT /admin/departments/{id}")
	updatedDept := assertMatchesOpenAPISchema(t, doc, "AdminDepartmentDetail", rec.Body.Bytes())
	if updatedDept["primary_department_head_id"] != headID || updatedDept["member_count"] != float64(2) {
		t.Fatalf("unexpected updated department: %+v", updatedDept)
	}
	markCovered(http.MethodPut, "/api/v1/admin/departments/{departmentId}")

	// GET /api/v1/admin/rbac/permissions
	rec = call(http.MethodGet, "/api/v1/admin/rbac/permissions", nil)
	requireStatus(t, rec, http.StatusOK, "GET /admin/rbac/permissions")
	perms := assertMatchesOpenAPISchema(t, doc, "PermissionListResponse", rec.Body.Bytes())["permissions"].([]any)
	if len(perms) != len(org.AllPermissions()) {
		t.Fatalf("permission catalog size = %d, want %d", len(perms), len(org.AllPermissions()))
	}
	markCovered(http.MethodGet, "/api/v1/admin/rbac/permissions")

	// GET /api/v1/admin/rbac/roles
	rec = call(http.MethodGet, "/api/v1/admin/rbac/roles", nil)
	requireStatus(t, rec, http.StatusOK, "GET /admin/rbac/roles")
	roles := assertMatchesOpenAPISchema(t, doc, "RoleListResponse", rec.Body.Bytes())["roles"].([]any)
	if len(roles) < 5 {
		t.Fatalf("expected the 5 seeded system roles, got %d", len(roles))
	}
	markCovered(http.MethodGet, "/api/v1/admin/rbac/roles")

	// POST /api/v1/admin/rbac/roles
	rec = call(http.MethodPost, "/api/v1/admin/rbac/roles", map[string]any{
		"code": "finance_reader", "name_ja": "経理閲覧", "name_en": "Finance Reader",
		"permissions": []string{"audit:read"},
	})
	requireStatus(t, rec, http.StatusCreated, "POST /admin/rbac/roles")
	custom := assertMatchesOpenAPISchema(t, doc, "RoleDetail", rec.Body.Bytes())
	roleID := custom["id"].(string)
	if custom["is_system"] != false || custom["user_count"] != float64(0) {
		t.Fatalf("unexpected custom role: %+v", custom)
	}
	markCovered(http.MethodPost, "/api/v1/admin/rbac/roles")

	// GET /api/v1/admin/rbac/roles/{roleId}
	rec = call(http.MethodGet, "/api/v1/admin/rbac/roles/"+roleID, nil)
	requireStatus(t, rec, http.StatusOK, "GET /admin/rbac/roles/{id}")
	assertMatchesOpenAPISchema(t, doc, "RoleDetail", rec.Body.Bytes())
	markCovered(http.MethodGet, "/api/v1/admin/rbac/roles/{roleId}")

	// PUT /api/v1/admin/rbac/roles/{roleId}
	rec = call(http.MethodPut, "/api/v1/admin/rbac/roles/"+roleID, map[string]any{
		"name_ja": "経理閲覧者", "name_en": "Finance Viewer",
		"description_ja": "経理の閲覧", "description_en": "Read finance",
		"permissions": []string{"audit:read", "admin:docs"},
	})
	requireStatus(t, rec, http.StatusOK, "PUT /admin/rbac/roles/{id}")
	updatedRole := assertMatchesOpenAPISchema(t, doc, "RoleDetail", rec.Body.Bytes())
	if got := stringsOf(t, updatedRole["permissions"]); !slices.Contains(got, "admin:docs") || len(got) != 2 {
		t.Fatalf("unexpected updated role permissions: %v", got)
	}
	markCovered(http.MethodPut, "/api/v1/admin/rbac/roles/{roleId}")

	// PUT /api/v1/admin/users/{userId}/roles
	rec = call(http.MethodPut, "/api/v1/admin/users/"+empID+"/roles", map[string]any{
		"role_ids": []string{roleID},
	})
	requireStatus(t, rec, http.StatusOK, "PUT /admin/users/{id}/roles")
	withRole := assertMatchesOpenAPISchema(t, doc, "AdminUserDetail", rec.Body.Bytes())
	if got := stringsOf(t, withRole["roles"]); len(got) != 1 || got[0] != "finance_reader" {
		t.Fatalf("expected roles to be replaced with finance_reader, got %v", got)
	}
	markCovered(http.MethodPut, "/api/v1/admin/users/{userId}/roles")

	// A role assigned to users cannot be deleted (409); once unassigned it can (204).
	rec = call(http.MethodDelete, "/api/v1/admin/rbac/roles/"+roleID, nil)
	requireStatus(t, rec, http.StatusConflict, "DELETE assigned role")
	assertMatchesOpenAPISchema(t, doc, "ErrorResponse", rec.Body.Bytes())
	rec = call(http.MethodPut, "/api/v1/admin/users/"+empID+"/roles", map[string]any{"role_ids": []string{}})
	requireStatus(t, rec, http.StatusOK, "PUT /admin/users/{id}/roles (clear)")
	rec = call(http.MethodDelete, "/api/v1/admin/rbac/roles/"+roleID, nil)
	requireStatus(t, rec, http.StatusNoContent, "DELETE /admin/rbac/roles/{id}")
	markCovered(http.MethodDelete, "/api/v1/admin/rbac/roles/{roleId}")

	// DELETE /api/v1/admin/users/{userId}/passkeys (enrol a real passkey first, then reset it)
	empSess, empCSRF := stack.loginWithEmailOTP(t, doc, "emp.fin@example.com", staffPW)
	empHdr := map[string]string{httpapi.CSRFHeaderName: empCSRF}
	begin := stack.doJSON(t, http.MethodPost, "/api/v1/auth/me/passkeys/begin", nil, []*http.Cookie{empSess}, empHdr)
	requireStatus(t, begin, http.StatusOK, "employee passkey begin")
	regCk := findCookie(begin.Result().Cookies(), httpapi.PasskeyRegCookieName)
	device := newVirtualPasskeyDevice(t)
	finish := stack.doJSON(t, http.MethodPost, "/api/v1/auth/me/passkeys/finish", map[string]any{
		"label":      "Employee key",
		"credential": device.attestationPayload(t, extractCeremonyChallenge(t, begin.Body.Bytes()), testRPID, testRPOrigin, 1),
	}, []*http.Cookie{empSess, regCk}, empHdr)
	requireStatus(t, finish, http.StatusCreated, "employee passkey finish")

	rec = call(http.MethodDelete, "/api/v1/admin/users/"+empID+"/passkeys", nil)
	requireStatus(t, rec, http.StatusOK, "DELETE /admin/users/{id}/passkeys")
	if got := assertMatchesOpenAPISchema(t, doc, "RevokeCountResponse", rec.Body.Bytes())["revoked_count"]; got != float64(1) {
		t.Fatalf("expected 1 passkey removed, got %v", got)
	}
	markCovered(http.MethodDelete, "/api/v1/admin/users/{userId}/passkeys")

	// DELETE /api/v1/admin/users/{userId}/sessions (the live employee session is revoked immediately)
	rec = call(http.MethodDelete, "/api/v1/admin/users/"+empID+"/sessions", nil)
	requireStatus(t, rec, http.StatusOK, "DELETE /admin/users/{id}/sessions")
	if got := assertMatchesOpenAPISchema(t, doc, "RevokeCountResponse", rec.Body.Bytes())["revoked_count"].(float64); got < 1 {
		t.Fatalf("expected at least one session revoked, got %v", got)
	}
	if me := stack.doJSON(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{empSess}, nil); me.Code != http.StatusUnauthorized {
		t.Fatalf("revoked employee session must be 401, got %d", me.Code)
	}
	markCovered(http.MethodDelete, "/api/v1/admin/users/{userId}/sessions")

	// DELETE /api/v1/admin/users/{userId} (deactivate)
	rec = call(http.MethodDelete, "/api/v1/admin/users/"+empID, nil)
	requireStatus(t, rec, http.StatusNoContent, "DELETE /admin/users/{id}")
	rec = call(http.MethodGet, "/api/v1/admin/users/"+empID, nil)
	requireStatus(t, rec, http.StatusOK, "GET deactivated user")
	if assertMatchesOpenAPISchema(t, doc, "AdminUserDetail", rec.Body.Bytes())["is_active"] != false {
		t.Fatalf("deactivated user must report is_active=false")
	}
	markCovered(http.MethodDelete, "/api/v1/admin/users/{userId}")

	// DELETE /api/v1/admin/departments/{departmentId}: in-use -> 409, unused -> 204 then 404.
	rec = call(http.MethodDelete, "/api/v1/admin/departments/"+finID, nil)
	requireStatus(t, rec, http.StatusConflict, "DELETE department with members")
	assertMatchesOpenAPISchema(t, doc, "ErrorResponse", rec.Body.Bytes())

	rec = call(http.MethodPost, "/api/v1/admin/departments", map[string]any{
		"code": "TMP", "name_ja": "臨時", "name_en": "Temporary",
	})
	requireStatus(t, rec, http.StatusCreated, "POST temporary department")
	tmpID := assertMatchesOpenAPISchema(t, doc, "AdminDepartmentDetail", rec.Body.Bytes())["id"].(string)
	rec = call(http.MethodDelete, "/api/v1/admin/departments/"+tmpID, nil)
	requireStatus(t, rec, http.StatusNoContent, "DELETE /admin/departments/{id}")
	rec = call(http.MethodGet, "/api/v1/admin/departments/"+tmpID, nil)
	requireStatus(t, rec, http.StatusNotFound, "GET deleted department")
	markCovered(http.MethodDelete, "/api/v1/admin/departments/{departmentId}")
}

type orgRoute struct {
	method string
	path   string
	body   any
}

func orgAdminRoutes() []orgRoute {
	d := "/api/v1/admin/departments"
	u := "/api/v1/admin/users"
	r := "/api/v1/admin/rbac/roles"
	return []orgRoute{
		{http.MethodGet, d, nil},
		{http.MethodPost, d, map[string]any{"code": "X1", "name_ja": "x", "name_en": "x"}},
		{http.MethodGet, d + "/" + missingUUID, nil},
		{http.MethodPut, d + "/" + missingUUID, map[string]any{"name_ja": "x", "name_en": "x", "is_active": true}},
		{http.MethodDelete, d + "/" + missingUUID, nil},
		{http.MethodGet, u, nil},
		{http.MethodPost, u, map[string]any{"email": "x@example.com"}},
		{http.MethodGet, u + "/" + missingUUID, nil},
		{http.MethodPut, u + "/" + missingUUID, map[string]any{"display_name_ja": "x"}},
		{http.MethodDelete, u + "/" + missingUUID, nil},
		{http.MethodPut, u + "/" + missingUUID + "/roles", map[string]any{"role_ids": []string{}}},
		{http.MethodDelete, u + "/" + missingUUID + "/sessions", nil},
		{http.MethodDelete, u + "/" + missingUUID + "/passkeys", nil},
		{http.MethodGet, "/api/v1/admin/rbac/permissions", nil},
		{http.MethodGet, r, nil},
		{http.MethodPost, r, map[string]any{"code": "x"}},
		{http.MethodGet, r + "/" + missingUUID, nil},
		{http.MethodPut, r + "/" + missingUUID, map[string]any{"name_ja": "x"}},
		{http.MethodDelete, r + "/" + missingUUID, nil},
		{http.MethodPut, "/api/v1/admin/tier-labels", map[string]any{"manager": map[string]any{"ja": "x", "en": "x"}}},
	}
}

func TestOrgAdminEndpoints_AuthorizationNegatives(t *testing.T) {
	t.Parallel()
	stack := newEndpointStack(t)
	doc := loadOpenAPIDoc(t)

	dept := stack.seedDepartment(t, "HQ", "本社", "Headquarters")
	stack.seedUser(t, "root.admin@example.com", adminPW, "管理 者", "Root Admin", dept.ID, org.TierDepartmentHead, "admin")
	stack.seedUser(t, "plain.staff@example.com", staffPW, "一般 職員", "Plain Staff", dept.ID, org.TierEmployee, "applicant")

	adminCk, adminCSRF := stack.loginWithEmailOTP(t, doc, "root.admin@example.com", adminPW)
	staffCk, staffCSRF := stack.loginWithEmailOTP(t, doc, "plain.staff@example.com", staffPW)
	adminHdr := map[string]string{httpapi.CSRFHeaderName: adminCSRF}
	staffHdr := map[string]string{httpapi.CSRFHeaderName: staffCSRF}

	t.Run("unauthenticated_401_on_all_org_routes", func(t *testing.T) {
		routes := append(orgAdminRoutes(),
			orgRoute{http.MethodGet, "/api/v1/departments", nil},
			orgRoute{http.MethodGet, "/api/v1/users/directory", nil},
			orgRoute{http.MethodGet, "/api/v1/tier-labels", nil})
		if len(routes) != 23 {
			t.Fatalf("route table covers %d operations, want 23", len(routes))
		}
		for _, rt := range routes {
			rec := stack.doJSON(t, rt.method, rt.path, rt.body, nil, nil)
			requireStatus(t, rec, http.StatusUnauthorized, "unauthenticated "+rt.method+" "+rt.path)
			assertMatchesOpenAPISchema(t, doc, "ErrorResponse", rec.Body.Bytes())
		}
	})

	t.Run("authenticated_without_permission_403_on_every_admin_route", func(t *testing.T) {
		for _, rt := range orgAdminRoutes() {
			hdr := staffHdr
			if rt.method == http.MethodGet {
				hdr = nil
			}
			rec := stack.doJSON(t, rt.method, rt.path, rt.body, []*http.Cookie{staffCk}, hdr)
			requireStatus(t, rec, http.StatusForbidden, "unprivileged "+rt.method+" "+rt.path)
			assertMatchesOpenAPISchema(t, doc, "ErrorResponse", rec.Body.Bytes())
		}
	})

	t.Run("lookup_routes_open_to_any_authenticated_user_without_leaking_secrets", func(t *testing.T) {
		rec := stack.doJSON(t, http.MethodGet, "/api/v1/departments", nil, []*http.Cookie{staffCk}, nil)
		requireStatus(t, rec, http.StatusOK, "staff GET /departments")
		rec = stack.doJSON(t, http.MethodGet, "/api/v1/users/directory", nil, []*http.Cookie{staffCk}, nil)
		requireStatus(t, rec, http.StatusOK, "staff GET /users/directory")
		assertMatchesOpenAPISchema(t, doc, "UserDirectoryListResponse", rec.Body.Bytes())
		rec = stack.doJSON(t, http.MethodGet, "/api/v1/tier-labels", nil, []*http.Cookie{staffCk}, nil)
		requireStatus(t, rec, http.StatusOK, "staff GET /tier-labels")
		assertMatchesOpenAPISchema(t, doc, "TierLabelsResponse", rec.Body.Bytes())

		var dirResp struct {
			Users []map[string]any `json:"users"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &dirResp); err != nil {
			t.Fatalf("unmarshal user directory: %v", err)
		}
		wantKeys := []string{"department_id", "department_tier", "display_name_en", "display_name_ja", "id"}
		for i, item := range dirResp.Users {
			gotKeys := make([]string, 0, len(item))
			for k := range item {
				gotKeys = append(gotKeys, k)
			}
			slices.Sort(gotKeys)
			if !slices.Equal(gotKeys, wantKeys) {
				t.Fatalf("user directory item[%d] keys = %v, want exact contract keys %v", i, gotKeys, wantKeys)
			}
		}
	})

	t.Run("tier_labels_replace_fallback_and_validation", func(t *testing.T) {
		rec := stack.doJSON(t, http.MethodGet, "/api/v1/tier-labels", nil, []*http.Cookie{staffCk}, nil)
		requireStatus(t, rec, http.StatusOK, "employee GET /tier-labels default")
		initial := assertMatchesOpenAPISchema(t, doc, "TierLabelsResponse", rec.Body.Bytes())
		for _, k := range []string{"employee", "manager", "department_head"} {
			st := initial[k].(map[string]any)
			if st["overridden"] != false {
				t.Fatalf("tier %s overridden = %v, want false", k, st["overridden"])
			}
			lbl := st["label"].(map[string]any)
			def := st["default"].(map[string]any)
			if lbl["ja"] != def["ja"] || lbl["en"] != def["en"] {
				t.Fatalf("tier %s label %+v != default %+v", k, lbl, def)
			}
		}

		// Admin PUT {manager} (only EN set -> JA falls back to default).
		rec = stack.doJSON(t, http.MethodPut, "/api/v1/admin/tier-labels", map[string]any{
			"version": 1,
			"manager": map[string]any{"ja": "", "en": "Team Lead"},
		}, []*http.Cookie{adminCk}, adminHdr)
		requireStatus(t, rec, http.StatusOK, "admin PUT manager tier label")
		rec = stack.doJSON(t, http.MethodGet, "/api/v1/tier-labels", nil, []*http.Cookie{staffCk}, nil)
		requireStatus(t, rec, http.StatusOK, "employee GET after manager PUT")
		afterMgr := assertMatchesOpenAPISchema(t, doc, "TierLabelsResponse", rec.Body.Bytes())
		mgrSt := afterMgr["manager"].(map[string]any)
		mgrLbl := mgrSt["label"].(map[string]any)
		mgrDef := mgrSt["default"].(map[string]any)
		if mgrSt["overridden"] != true || mgrLbl["en"] != "Team Lead" || mgrLbl["ja"] != mgrDef["ja"] || mgrDef["en"] != "Manager" {
			t.Fatalf("unexpected manager state after partial override: %+v", mgrSt)
		}
		if afterMgr["employee"].(map[string]any)["overridden"] != false || afterMgr["department_head"].(map[string]any)["overridden"] != false {
			t.Fatalf("unrelated tiers must stay overridden=false: %+v", afterMgr)
		}

		// REPLACE semantics: PUT {employee} clears manager override.
		rec = stack.doJSON(t, http.MethodPut, "/api/v1/admin/tier-labels", map[string]any{
			"version":  2,
			"employee": map[string]any{"ja": strings.Repeat("あ", 40), "en": "Staff"},
		}, []*http.Cookie{adminCk}, adminHdr)
		requireStatus(t, rec, http.StatusOK, "admin PUT employee (40 JP runes)")
		afterReplace := assertMatchesOpenAPISchema(t, doc, "TierLabelsResponse", rec.Body.Bytes())
		if afterReplace["manager"].(map[string]any)["overridden"] != false {
			t.Fatalf("expected manager override cleared by REPLACE PUT: %+v", afterReplace["manager"])
		}
		if afterReplace["employee"].(map[string]any)["overridden"] != true {
			t.Fatalf("expected employee overridden=true: %+v", afterReplace["employee"])
		}

		// Both blank clears override.
		rec = stack.doJSON(t, http.MethodPut, "/api/v1/admin/tier-labels", map[string]any{
			"version":  3,
			"employee": map[string]any{"ja": "  ", "en": ""},
		}, []*http.Cookie{adminCk}, adminHdr)
		requireStatus(t, rec, http.StatusOK, "admin PUT clear employee")
		afterClear := assertMatchesOpenAPISchema(t, doc, "TierLabelsResponse", rec.Body.Bytes())
		if afterClear["employee"].(map[string]any)["overridden"] != false {
			t.Fatalf("expected employee override cleared by blank strings: %+v", afterClear["employee"])
		}

		// Validation 422 cases write NO audit row and NO stored change.
		auditsBefore := len(queryAuditRowsByType(t, stack, "admin.tier_labels_updated"))
		badPayloads := []map[string]any{
			{"version": 4, "manager": map[string]any{"ja": strings.Repeat("あ", 41), "en": "Too Long"}},
			{"version": 4, "manager": map[string]any{"en": "Bad\nLabel"}},
			{"version": 4, "manager": map[string]any{"en": "Bad\u202eBidi"}},
		}
		for _, body := range badPayloads {
			bad := stack.doJSON(t, http.MethodPut, "/api/v1/admin/tier-labels", body, []*http.Cookie{adminCk}, adminHdr)
			requireStatus(t, bad, http.StatusUnprocessableEntity, "invalid tier label PUT")
			assertMatchesOpenAPISchema(t, doc, "ErrorResponse", bad.Body.Bytes())
		}
		if got := len(queryAuditRowsByType(t, stack, "admin.tier_labels_updated")); got != auditsBefore {
			t.Fatalf("422 tier-label PUTs wrote audit rows: before=%d after=%d", auditsBefore, got)
		}
	})

	t.Run("csrf_required_on_every_admin_mutation_even_for_admin", func(t *testing.T) {
		for _, rt := range orgAdminRoutes() {
			if rt.method == http.MethodGet {
				continue
			}
			for _, hdr := range []map[string]string{nil, {httpapi.CSRFHeaderName: "forged-token"}, staffHdr} {
				rec := stack.doJSON(t, rt.method, rt.path, rt.body, []*http.Cookie{adminCk}, hdr)
				requireStatus(t, rec, http.StatusForbidden, "admin CSRF negative "+rt.method+" "+rt.path)
				assertMatchesOpenAPISchema(t, doc, "ErrorResponse", rec.Body.Bytes())
			}
		}
	})

	t.Run("unknown_ids_return_404", func(t *testing.T) {
		for _, rt := range orgAdminRoutes() {
			if !strings.Contains(rt.path, missingUUID) {
				continue
			}
			rec := stack.doJSON(t, rt.method, rt.path, adminBodyFor(rt), []*http.Cookie{adminCk}, adminHdrFor(rt, adminHdr))
			requireStatus(t, rec, http.StatusNotFound, "unknown id "+rt.method+" "+rt.path)
			assertMatchesOpenAPISchema(t, doc, "ErrorResponse", rec.Body.Bytes())
		}
	})
}

// adminBodyFor supplies a contract-valid body so the request reaches the not-found check.
func adminBodyFor(rt orgRoute) any {
	switch {
	case rt.method == http.MethodPut && strings.HasSuffix(rt.path, "/roles") && strings.Contains(rt.path, "/admin/users/"):
		return map[string]any{"role_ids": []string{}}
	case rt.method == http.MethodPut && strings.Contains(rt.path, "/admin/departments/"):
		return map[string]any{"name_ja": "x", "name_en": "x", "is_active": true}
	case rt.method == http.MethodPut && strings.Contains(rt.path, "/admin/users/"):
		return map[string]any{
			"display_name_ja": "x", "display_name_en": "x", "department_id": missingUUID,
			"department_tier": "employee", "is_finance_approver": false, "is_active": true,
		}
	case rt.method == http.MethodPut && strings.Contains(rt.path, "/rbac/roles/"):
		return map[string]any{
			"name_ja": "x", "name_en": "x", "description_ja": "", "description_en": "",
			"permissions": []string{},
		}
	default:
		return nil
	}
}

func adminHdrFor(rt orgRoute, hdr map[string]string) map[string]string {
	if rt.method == http.MethodGet {
		return nil
	}
	return hdr
}

func TestOrgAdminEndpoints_ValidationHierarchyAndConflictRules(t *testing.T) {
	t.Parallel()
	stack := newEndpointStack(t)
	doc := loadOpenAPIDoc(t)

	hq := stack.seedDepartment(t, "HQ-RULES", "本社", "Headquarters")
	other := stack.seedDepartment(t, "OTHER", "別部署", "Other Department")
	admin := stack.seedUser(t, "rules.admin@example.com", adminPW, "管理 者", "Rules Admin", hq.ID, org.TierDepartmentHead, "admin")
	headA := stack.seedUser(t, "rules.head@example.com", staffPW, "部長 A", "Head A", hq.ID, org.TierDepartmentHead, "applicant")
	empA := stack.seedUser(t, "rules.emp@example.com", staffPW, "社員 A", "Employee A", hq.ID, org.TierEmployee, "applicant")
	headB := stack.seedUser(t, "rules.otherhead@example.com", staffPW, "部長 B", "Head B", other.ID, org.TierDepartmentHead, "applicant")

	adminCk, adminCSRF := stack.loginWithEmailOTP(t, doc, admin.Email, adminPW)
	ck := []*http.Cookie{adminCk}
	hdr := map[string]string{httpapi.CSRFHeaderName: adminCSRF}
	call := func(tb *testing.T, method, path string, body any) *httptest.ResponseRecorder {
		tb.Helper()
		h := hdr
		if method == http.MethodGet {
			h = nil
		}
		return stack.doJSON(tb, method, path, body, ck, h)
	}
	expect := func(tb *testing.T, label string, rec *httptest.ResponseRecorder, want int) {
		tb.Helper()
		requireStatus(tb, rec, want, label)
		assertMatchesOpenAPISchema(tb, doc, "ErrorResponse", rec.Body.Bytes())
	}

	validUser := func(over map[string]any) map[string]any {
		body := map[string]any{
			"email": "new.user@example.com", "password": staffPW,
			"display_name_ja": "新人", "display_name_en": "Newcomer",
			"department_id": hq.ID, "department_tier": "employee",
		}
		for k, v := range over {
			body[k] = v
		}
		return body
	}

	t.Run("validation_errors_return_422", func(t *testing.T) {
		cases := []struct {
			name   string
			method string
			path   string
			body   any
		}{
			{"department_empty_code", http.MethodPost, "/api/v1/admin/departments", map[string]any{"code": "", "name_ja": "x", "name_en": "x"}},
			{"department_missing_name_en", http.MethodPost, "/api/v1/admin/departments", map[string]any{"code": "V1", "name_ja": "x"}},
			{"department_update_missing_is_active", http.MethodPut, "/api/v1/admin/departments/" + hq.ID, map[string]any{"name_ja": "x", "name_en": "x"}},
			{"user_weak_password", http.MethodPost, "/api/v1/admin/users", validUser(map[string]any{"password": "short"})},
			{"user_invalid_tier", http.MethodPost, "/api/v1/admin/users", validUser(map[string]any{"department_tier": "ceo"})},
			{"user_missing_email", http.MethodPost, "/api/v1/admin/users", validUser(map[string]any{"email": ""})},
			{"user_invalid_locale", http.MethodPost, "/api/v1/admin/users", validUser(map[string]any{"locale": "fr"})},
			{"user_roles_missing_role_ids", http.MethodPut, "/api/v1/admin/users/" + empA.ID + "/roles", map[string]any{}},
			{"role_unknown_permission", http.MethodPost, "/api/v1/admin/rbac/roles", map[string]any{"code": "bad", "name_ja": "x", "name_en": "x", "permissions": []string{"bogus:perm"}}},
			{"role_missing_permissions", http.MethodPost, "/api/v1/admin/rbac/roles", map[string]any{"code": "bad", "name_ja": "x", "name_en": "x"}},
			{"role_update_missing_description", http.MethodPut, "/api/v1/admin/rbac/roles/" + stack.roleIDByCode(t, "applicant"), map[string]any{"name_ja": "x", "name_en": "x", "permissions": []string{}}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				expect(t, tc.name, call(t, tc.method, tc.path, tc.body), http.StatusUnprocessableEntity)
			})
		}
	})

	t.Run("hierarchy_rules_rejected_at_api_boundary", func(t *testing.T) {
		cases := []struct {
			name string
			body map[string]any
		}{
			{"reports_to_equal_tier", validUser(map[string]any{"email": "h1@example.com", "reports_to_id": empA.ID})},
			{"reports_to_other_department_head", validUser(map[string]any{"email": "h2@example.com", "reports_to_id": headB.ID})},
			{"reports_to_unknown_manager", validUser(map[string]any{"email": "h3@example.com", "reports_to_id": missingUUID})},
			{"head_cannot_report_to_employee", validUser(map[string]any{"email": "h4@example.com", "department_tier": "department_head", "reports_to_id": empA.ID})},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				expect(t, tc.name, call(t, http.MethodPost, "/api/v1/admin/users", tc.body), http.StatusUnprocessableEntity)
			})
		}

		t.Run("update_self_report", func(t *testing.T) {
			expect(t, "self report", call(t, http.MethodPut, "/api/v1/admin/users/"+empA.ID, map[string]any{
				"display_name_ja": "社員", "display_name_en": "Employee", "department_id": hq.ID,
				"department_tier": "employee", "reports_to_id": empA.ID,
				"is_finance_approver": false, "is_active": true,
			}), http.StatusUnprocessableEntity)
		})

		leaderCases := []struct {
			name string
			body map[string]any
		}{
			{"department_head_must_be_head_tier", map[string]any{"primary_department_head_id": empA.ID}},
			{"department_head_must_belong_to_department", map[string]any{"primary_department_head_id": headB.ID}},
			{"section_chief_must_be_manager_tier", map[string]any{"primary_section_chief_id": headA.ID}},
			{"unknown_leader", map[string]any{"primary_department_head_id": missingUUID}},
		}
		for _, tc := range leaderCases {
			t.Run(tc.name, func(t *testing.T) {
				body := map[string]any{"name_ja": "本社", "name_en": "Headquarters", "is_active": true}
				for k, v := range tc.body {
					body[k] = v
				}
				expect(t, tc.name, call(t, http.MethodPut, "/api/v1/admin/departments/"+hq.ID, body), http.StatusUnprocessableEntity)
			})
		}

		t.Run("valid_primary_leader_accepted", func(t *testing.T) {
			rec := call(t, http.MethodPut, "/api/v1/admin/departments/"+hq.ID, map[string]any{
				"name_ja": "本社", "name_en": "Headquarters", "is_active": true,
				"primary_department_head_id": headA.ID,
			})
			requireStatus(t, rec, http.StatusOK, "valid primary department head")
			if assertMatchesOpenAPISchema(t, doc, "AdminDepartmentDetail", rec.Body.Bytes())["primary_department_head_id"] != headA.ID {
				t.Fatalf("primary_department_head_id not persisted: %s", rec.Body.String())
			}
		})
	})

	t.Run("conflicts_return_409", func(t *testing.T) {
		expect(t, "duplicate department code",
			call(t, http.MethodPost, "/api/v1/admin/departments", map[string]any{"code": "HQ-RULES", "name_ja": "x", "name_en": "x"}),
			http.StatusConflict)
		expect(t, "duplicate user email",
			call(t, http.MethodPost, "/api/v1/admin/users", validUser(map[string]any{"email": empA.Email})),
			http.StatusConflict)
		expect(t, "duplicate role code",
			call(t, http.MethodPost, "/api/v1/admin/rbac/roles", map[string]any{"code": "applicant", "name_ja": "x", "name_en": "x", "permissions": []string{}}),
			http.StatusConflict)
		expect(t, "delete system role",
			call(t, http.MethodDelete, "/api/v1/admin/rbac/roles/"+stack.roleIDByCode(t, "applicant"), nil),
			http.StatusConflict)
		expect(t, "delete department with members",
			call(t, http.MethodDelete, "/api/v1/admin/departments/"+hq.ID, nil),
			http.StatusConflict)
		expect(t, "deactivate last active admin",
			call(t, http.MethodDelete, "/api/v1/admin/users/"+admin.ID, nil),
			http.StatusConflict)
		expect(t, "remove last admin role",
			call(t, http.MethodPut, "/api/v1/admin/users/"+admin.ID+"/roles", map[string]any{"role_ids": []string{}}),
			http.StatusConflict)
	})
}

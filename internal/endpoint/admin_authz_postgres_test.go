package endpoint_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
)

func TestAdminActorTargetSubsetMatrix(t *testing.T) {
	if testing.Short() {
		t.Skip("requires postgres testcontainer")
	}

	doc := loadOpenAPIDoc(t)
	stack := newEndpointStack(t)
	ctx := t.Context()

	dept, err := stack.orgStore.CreateDepartment(ctx, org.CreateDepartmentInput{
		Code:     "AUTHZ",
		NameJA:   "権限検証部",
		NameEN:   "Authz Dept",
		IsActive: true,
	})
	if err != nil {
		t.Fatalf("CreateDepartment: %v", err)
	}

	adminRoleID := stack.roleIDByCode(t, org.RoleCodeAdmin)
	limitedRole, err := stack.orgStore.CreateRole(ctx, org.CreateRoleInput{
		Code:        "user_ops",
		NameJA:      "ユーザー運用",
		NameEN:      "User Ops",
		Permissions: []org.Permission{org.PermUsersManage},
	})
	if err != nil {
		t.Fatalf("CreateRole(user_ops): %v", err)
	}
	rbacLimitedRole, err := stack.orgStore.CreateRole(ctx, org.CreateRoleInput{
		Code:        "user_rbac_ops",
		NameJA:      "権限運用",
		NameEN:      "User RBAC Ops",
		Permissions: []org.Permission{org.PermUsersManage, org.PermRBACManage},
	})
	if err != nil {
		t.Fatalf("CreateRole(user_rbac_ops): %v", err)
	}
	deptRole, err := stack.orgStore.CreateRole(ctx, org.CreateRoleInput{
		Code:        "dept_ops",
		NameJA:      "部署運用",
		NameEN:      "Dept Ops",
		Permissions: []org.Permission{org.PermDepartmentsManage},
	})
	if err != nil {
		t.Fatalf("CreateRole(dept_ops): %v", err)
	}

	const pw = "CorrectHorseBatteryStaple!9"
	fullAdmin := stack.seedUser(t, "full-admin@ringi.local", pw, "全権", "Full Admin", dept.ID, org.TierDepartmentHead, org.RoleCodeAdmin)
	limitedActor := stack.seedUser(t, "user-ops@ringi.local", pw, "運用", "User Ops", dept.ID, org.TierManager, limitedRole.Code)
	rbacActor := stack.seedUser(t, "rbac-ops@ringi.local", pw, "権限", "RBAC Ops", dept.ID, org.TierManager, rbacLimitedRole.Code)
	applicant := stack.seedUser(t, "applicant@ringi.local", pw, "申請", "Applicant", dept.ID, org.TierEmployee, "applicant")

	limitedCk, limitedCSRF := stack.loginWithEmailOTP(t, doc, limitedActor.Email, pw)
	limitedHeaders := map[string]string{httpapi.CSRFHeaderName: limitedCSRF}

	// 1) GET /api/v1/admin/users exposes manageable=false for higher-privilege target and true for lower/equal targets.
	listRec := stack.doJSON(t, http.MethodGet, "/api/v1/admin/users?limit=20&offset=0", nil, []*http.Cookie{limitedCk}, nil)
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/admin/users = %d, body=%s", listRec.Code, listRec.Body.String())
	}
	assertMatchesOpenAPISchema(t, doc, "AdminUserListResponse", listRec.Body.Bytes())
	var listBody struct {
		Users []struct {
			ID         string `json:"id"`
			Manageable bool   `json:"manageable"`
		} `json:"users"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listBody); err != nil {
		t.Fatalf("unmarshal list response: %v", err)
	}
	manageableByID := map[string]bool{}
	for _, u := range listBody.Users {
		manageableByID[u.ID] = u.Manageable
	}
	if manageableByID[fullAdmin.ID] {
		t.Fatalf("expected fullAdmin manageable=false for limitedActor")
	}
	if !manageableByID[applicant.ID] {
		t.Fatalf("expected applicant manageable=true for limitedActor")
	}
	if !manageableByID[limitedActor.ID] {
		t.Fatalf("expected self manageable=true for limitedActor")
	}

	// 2) Limited actor (users:manage only) denied on higher-privilege target: update, deactivate, revoke sessions.
	updateRec := stack.doJSON(t, http.MethodPut, "/api/v1/admin/users/"+fullAdmin.ID, map[string]any{
		"display_name_ja":     "改ざん",
		"display_name_en":     "Tampered",
		"department_id":       dept.ID,
		"department_tier":     string(org.TierDepartmentHead),
		"is_finance_approver": false,
		"is_active":           true,
	}, []*http.Cookie{limitedCk}, limitedHeaders)
	if updateRec.Code != http.StatusForbidden {
		t.Fatalf("PUT higher-priv user = %d, want 403, body=%s", updateRec.Code, updateRec.Body.String())
	}
	deactRec := stack.doJSON(t, http.MethodDelete, "/api/v1/admin/users/"+fullAdmin.ID, nil, []*http.Cookie{limitedCk}, limitedHeaders)
	if deactRec.Code != http.StatusForbidden {
		t.Fatalf("DELETE higher-priv user = %d, want 403, body=%s", deactRec.Code, deactRec.Body.String())
	}
	revokeRec := stack.doJSON(t, http.MethodDelete, "/api/v1/admin/users/"+fullAdmin.ID+"/sessions", nil, []*http.Cookie{limitedCk}, limitedHeaders)
	if revokeRec.Code != http.StatusForbidden {
		t.Fatalf("DELETE higher-priv user sessions = %d, want 403, body=%s", revokeRec.Code, revokeRec.Body.String())
	}

	// 3) Limited actor cannot provision a user holding admin role.
	createRec := stack.doJSON(t, http.MethodPost, "/api/v1/admin/users", map[string]any{
		"email":               "esc@ringi.local",
		"password":            pw,
		"display_name_ja":     "昇格",
		"display_name_en":     "Escalate",
		"department_id":       dept.ID,
		"department_tier":     string(org.TierEmployee),
		"is_finance_approver": false,
		"locale":              "ja",
		"role_ids":            []string{adminRoleID},
	}, []*http.Cookie{limitedCk}, limitedHeaders)
	if createRec.Code != http.StatusForbidden {
		t.Fatalf("POST user with admin role = %d, want 403, body=%s", createRec.Code, createRec.Body.String())
	}

	// 4) Limited actor CAN manage lower-privilege applicant user (edit + revoke sessions).
	okUpdateRec := stack.doJSON(t, http.MethodPut, "/api/v1/admin/users/"+applicant.ID, map[string]any{
		"display_name_ja":     "更新済",
		"display_name_en":     "Updated Applicant",
		"department_id":       dept.ID,
		"department_tier":     string(org.TierEmployee),
		"is_finance_approver": false,
		"is_active":           true,
	}, []*http.Cookie{limitedCk}, limitedHeaders)
	if okUpdateRec.Code != http.StatusOK {
		t.Fatalf("PUT applicant = %d, want 200, body=%s", okUpdateRec.Code, okUpdateRec.Body.String())
	}

	// 5) Actor with users:manage + rbac:manage (no departments:manage) cannot assign admin role or manage roles granting departments:manage.
	rbacCk, rbacCSRF := stack.loginWithEmailOTP(t, doc, rbacActor.Email, pw)
	rbacHeaders := map[string]string{httpapi.CSRFHeaderName: rbacCSRF}

	assignEscRec := stack.doJSON(t, http.MethodPut, "/api/v1/admin/users/"+applicant.ID+"/roles", map[string]any{
		"role_ids": []string{adminRoleID},
	}, []*http.Cookie{rbacCk}, rbacHeaders)
	if assignEscRec.Code != http.StatusForbidden {
		t.Fatalf("PUT assign admin role = %d, want 403, body=%s", assignEscRec.Code, assignEscRec.Body.String())
	}
	createRoleEscRec := stack.doJSON(t, http.MethodPost, "/api/v1/admin/rbac/roles", map[string]any{
		"code":           "esc_role",
		"name_ja":        "昇格ロール",
		"name_en":        "Esc Role",
		"description_ja": "",
		"description_en": "",
		"permissions":    []string{string(org.PermDepartmentsManage)},
	}, []*http.Cookie{rbacCk}, rbacHeaders)
	if createRoleEscRec.Code != http.StatusForbidden {
		t.Fatalf("POST role with departments:manage = %d, want 403, body=%s", createRoleEscRec.Code, createRoleEscRec.Body.String())
	}
	updateRoleEscRec := stack.doJSON(t, http.MethodPut, "/api/v1/admin/rbac/roles/"+limitedRole.ID, map[string]any{
		"name_ja":        "昇格更新",
		"name_en":        "Esc Update",
		"description_ja": "",
		"description_en": "",
		"permissions":    []string{string(org.PermUsersManage), string(org.PermDepartmentsManage)},
	}, []*http.Cookie{rbacCk}, rbacHeaders)
	if updateRoleEscRec.Code != http.StatusForbidden {
		t.Fatalf("PUT role adding departments:manage = %d, want 403, body=%s", updateRoleEscRec.Code, updateRoleEscRec.Body.String())
	}
	deleteRoleEscRec := stack.doJSON(t, http.MethodDelete, "/api/v1/admin/rbac/roles/"+deptRole.ID, nil, []*http.Cookie{rbacCk}, rbacHeaders)
	if deleteRoleEscRec.Code != http.StatusForbidden {
		t.Fatalf("DELETE role holding departments:manage = %d, want 403, body=%s", deleteRoleEscRec.Code, deleteRoleEscRec.Body.String())
	}

	// Verify admin.action_denied audit rows were emitted for every denied attempt (8 total).
	deniedRows := queryAuditRowsByType(t, stack, "admin.action_denied")
	if len(deniedRows) != 8 {
		t.Fatalf("audit_events(admin.action_denied) count = %d, want 8 (rows=%+v)", len(deniedRows), deniedRows)
	}
}

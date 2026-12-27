package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
)

type (
	deactivateFunc func(ctx context.Context, targetUserID, actorID string) (int, error)
	provisionFunc  func(ctx context.Context, in org.ProvisionUserInput) (org.AdminUser, error)
)

type stubUserDirectoryLister struct {
	items []org.UserDirectoryItem
}

func (s *stubUserDirectoryLister) ListUserDirectory(context.Context, org.ListParams) ([]org.UserDirectoryItem, int, error) {
	return s.items, len(s.items), nil
}

type stubAdminDeptReader struct {
	items []org.AdminDepartment
}

func (s *stubAdminDeptReader) ListAdminDepartmentsPage(context.Context, org.ListParams) ([]org.AdminDepartment, int, error) {
	return s.items, len(s.items), nil
}

func (s *stubAdminDeptReader) GetAdminDepartment(_ context.Context, id string) (org.AdminDepartment, error) {
	for _, d := range s.items {
		if d.ID == id {
			return d, nil
		}
	}
	return org.AdminDepartment{}, auth.ErrNotFound
}

type stubAdminUserWriter struct {
	deactivateFn deactivateFunc
}

func (s *stubAdminUserWriter) UpdateUser(_ context.Context, in org.UpdateUserInput) (org.AdminUser, error) {
	return org.AdminUser{ID: in.ID}, nil
}

func (s *stubAdminUserWriter) DeactivateUser(ctx context.Context, targetUserID, actorID string) (int, error) {
	return s.deactivateFn(ctx, targetUserID, actorID)
}

type stubUserProvisioner struct {
	fn provisionFunc
}

func (s *stubUserProvisioner) ProvisionUser(ctx context.Context, in org.ProvisionUserInput) (org.AdminUser, error) {
	return s.fn(ctx, in)
}

type stubAdminRoleWriter struct {
	deleteErr error
}

func (s *stubAdminRoleWriter) CreateRole(_ context.Context, in org.CreateRoleInput) (org.RoleDetail, error) {
	return org.RoleDetail{Code: in.Code}, nil
}

func (s *stubAdminRoleWriter) UpdateRole(_ context.Context, in org.UpdateRoleInput) (org.RoleDetail, error) {
	return org.RoleDetail{ID: in.ID}, nil
}

func (s *stubAdminRoleWriter) DeleteRole(context.Context, string, string) error {
	return s.deleteErr
}

type stubPermissionLister struct {
	perms []org.PermissionItem
}

func (s *stubPermissionLister) ListPermissions(context.Context) ([]org.PermissionItem, error) {
	return s.perms, nil
}

type stubUserRoleAssigner struct{}

func (stubUserRoleAssigner) AssignUserRoles(context.Context, string, []string, string) (org.AdminUser, error) {
	return org.AdminUser{}, nil
}

type stubAdminUserSecurity struct{}

func (stubAdminUserSecurity) AdminRevokeUserSessions(context.Context, string, string) (int, error) {
	return 1, nil
}

func (stubAdminUserSecurity) AdminResetUserPasskeys(context.Context, string, string) (int, error) {
	return 1, nil
}

func TestRBACGuardsAndOrgErrorMapping(t *testing.T) {
	t.Parallel()

	aliceCSRF := "csrf-alice"
	opCSRF := "csrf-op"
	adminCSRF := "csrf-admin"
	verifier := &stubSessionVerifier{
		principals: map[string]auth.Principal{
			"rses_alice": {UserID: "u-alice", CSRFTokenHash: auth.HashCSRFToken(aliceCSRF), Permissions: []org.Permission{org.PermRequestsCreate}},
			"rses_op":    {UserID: "u-op", CSRFTokenHash: auth.HashCSRFToken(opCSRF), Permissions: []org.Permission{org.PermUsersManage}},
			"rses_admin": {
				UserID: "u-admin", CSRFTokenHash: auth.HashCSRFToken(adminCSRF),
				Permissions: []org.Permission{org.PermDepartmentsManage, org.PermUsersManage, org.PermUsersManage2FA, org.PermRBACManage},
			},
		},
	}

	srv := newHandlerTestServer(t, verifier, httpapi.NewHandler(httpapi.HandlerDeps{
		ActiveDepts:    &stubActiveDeptLister{},
		UserDirectory:  &stubUserDirectoryLister{},
		AdminDeptRead:  &stubAdminDeptReader{},
		Permissions:    &stubPermissionLister{},
		AdminRoleRead:  &stubAdminRoleReader{roles: []org.RoleDetail{{ID: "r-sys", Code: "admin", IsSystem: true}}},
		AdminRoleWrite: &stubAdminRoleWriter{deleteErr: org.ErrSystemRoleProtected},
		UserRoles:      stubUserRoleAssigner{},
		UserSecurity:   stubAdminUserSecurity{},
		AdminDeptWrite: &stubAdminDeptWriter{
			createFn: func(_ context.Context, in org.CreateDepartmentInput) (org.AdminDepartment, error) {
				return org.AdminDepartment{ID: "dept-cs", Code: in.Code, NameJA: in.NameJA, NameEN: in.NameEN, IsActive: true}, nil
			},
			deleteFn: func(context.Context, string, string) error {
				return org.ErrDepartmentInUse
			},
		},
		AdminUserRead: &stubAdminUserReader{
			users: []org.AdminUser{{ID: "u-admin", Email: "admin@ringi.local", DepartmentID: "dept-sales", Tier: org.TierDepartmentHead, IsActive: true}},
		},
		AdminUserWrite: &stubAdminUserWriter{
			deactivateFn: func(context.Context, string, string) (int, error) {
				return 0, org.ErrLastActiveAdmin
			},
		},
		UserProvision: &stubUserProvisioner{
			fn: func(_ context.Context, in org.ProvisionUserInput) (org.AdminUser, error) {
				if in.Email == "alice@ringi.local" {
					return org.AdminUser{}, auth.ErrDuplicateEmail
				}
				if in.ReportsToID != nil {
					return org.AdminUser{}, org.ErrCrossDepartmentManager
				}
				return org.AdminUser{ID: "u-new"}, nil
			},
		},
	}))

	aliceSess := &http.Cookie{Name: httpapi.SessionCookieName, Value: "rses_alice"} //nolint:gosec // G124: synthetic inbound request cookie in unit test.
	opSess := &http.Cookie{Name: httpapi.SessionCookieName, Value: "rses_op"}       //nolint:gosec // G124: synthetic inbound request cookie in unit test.
	adminSess := &http.Cookie{Name: httpapi.SessionCookieName, Value: "rses_admin"} //nolint:gosec // G124: synthetic inbound request cookie in unit test.

	for _, openPath := range []string{"/api/v1/departments", "/api/v1/users/directory"} {
		if rec := srv.do(t, http.MethodGet, openPath, nil, []*http.Cookie{aliceSess}, nil); rec.Code != http.StatusOK {
			t.Fatalf("applicant GET %s = %d, want 200", openPath, rec.Code)
		}
	}
	for _, denied := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, "/api/v1/admin/departments", nil},
		{http.MethodPost, "/api/v1/admin/departments", map[string]any{"code": "x", "name_ja": "X", "name_en": "X"}},
		{http.MethodGet, "/api/v1/admin/users", nil},
		{http.MethodGet, "/api/v1/admin/rbac/permissions", nil},
		{http.MethodGet, "/api/v1/admin/rbac/roles", nil},
	} {
		if rec := srv.do(t, denied.method, denied.path, denied.body, []*http.Cookie{aliceSess}, map[string]string{httpapi.CSRFHeaderName: aliceCSRF}); rec.Code != http.StatusForbidden {
			t.Fatalf("applicant %s %s = %d, want 403", denied.method, denied.path, rec.Code)
		}
	}

	// Granular RBAC: user_operator (users:manage only) gets 200 on GET /admin/users, 403 on PUT /roles & DELETE /passkeys.
	if rec := srv.do(t, http.MethodGet, "/api/v1/admin/users", nil, []*http.Cookie{opSess}, nil); rec.Code != http.StatusOK {
		t.Fatalf("operator GET /admin/users = %d, want 200", rec.Code)
	}
	if rec := srv.do(t, http.MethodPut, "/api/v1/admin/users/u-admin/roles", map[string]any{"role_ids": []string{}}, []*http.Cookie{opSess}, map[string]string{httpapi.CSRFHeaderName: opCSRF}); rec.Code != http.StatusForbidden {
		t.Fatalf("operator PUT /admin/users/{id}/roles = %d, want 403", rec.Code)
	}
	if rec := srv.do(t, http.MethodDelete, "/api/v1/admin/users/u-admin/passkeys", nil, []*http.Cookie{opSess}, map[string]string{httpapi.CSRFHeaderName: opCSRF}); rec.Code != http.StatusForbidden {
		t.Fatalf("operator DELETE /admin/users/{id}/passkeys = %d, want 403", rec.Code)
	}

	// Domain conflicts map to 409.
	for _, conflictCase := range []struct {
		name, method, path string
		body               any
	}{
		{"last active admin", http.MethodDelete, "/api/v1/admin/users/u-admin", nil},
		{"department in use", http.MethodDelete, "/api/v1/admin/departments/dept-sales", nil},
		{"duplicate email", http.MethodPost, "/api/v1/admin/users", map[string]any{
			"email": "alice@ringi.local", "password": "AnotherValidPassword!123",
			"display_name_ja": "重複", "display_name_en": "Dup", "department_id": "dept-sales", "department_tier": "employee",
		}},
		{"system role protected", http.MethodDelete, "/api/v1/admin/rbac/roles/r-sys", nil},
	} {
		rec := srv.do(t, conflictCase.method, conflictCase.path, conflictCase.body, []*http.Cookie{adminSess}, map[string]string{httpapi.CSRFHeaderName: adminCSRF})
		if rec.Code != http.StatusConflict {
			t.Fatalf("%s = %d, want 409; body=%s", conflictCase.name, rec.Code, rec.Body.String())
		}
	}

	// Hierarchy error maps to 422 validation_error with standard ErrorResponse JSON shape.
	crossMgrRec := srv.do(t, http.MethodPost, "/api/v1/admin/users", map[string]any{
		"email": "cs-emp@ringi.local", "password": "ValidPasswordForCS!123",
		"display_name_ja": "CS社員", "display_name_en": "CS Emp",
		"department_id": "dept-cs", "department_tier": "employee", "reports_to_id": "u-admin",
	}, []*http.Cookie{adminSess}, map[string]string{httpapi.CSRFHeaderName: adminCSRF})
	if crossMgrRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("cross-dept manager = %d, want 422; body=%s", crossMgrRec.Code, crossMgrRec.Body.String())
	}
	var errResp struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(crossMgrRec.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("unmarshal 422 ErrorResponse: %v", err)
	}
	if diff := cmp.Diff("validation_error", errResp.Error.Code); diff != "" {
		t.Fatalf("error.code mismatch (-want +got):\n%s", diff)
	}
}

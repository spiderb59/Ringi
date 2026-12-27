package httpapi_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
)

func TestCSRFMiddleware_Enforces403OnMutatingRoutesAndExemptsSafeMethods(t *testing.T) {
	t.Parallel()

	adminCSRF := "csrf-admin-secret-token"
	aliceCSRF := "csrf-alice-secret-token"
	verifier := &stubSessionVerifier{
		principals: map[string]auth.Principal{
			"rses_admin": {
				UserID:        "u-admin",
				SessionID:     "s-admin",
				CSRFTokenHash: auth.HashCSRFToken(adminCSRF),
				AuthMethod:    auth.MethodEmailOTP,
				Roles:         []string{"admin"},
				Permissions:   []org.Permission{org.PermDepartmentsManage, org.PermUsersManage},
			},
		},
	}
	srv := newHandlerTestServer(t, verifier, httpapi.NewHandler(httpapi.HandlerDeps{
		Account: &stubAccountFlow{
			profileFn: func(context.Context, string) (auth.AuthenticatedProfile, error) {
				return auth.AuthenticatedProfile{ID: "u-admin", IsActive: true}, nil
			},
		},
		ActiveDepts:   &stubActiveDeptLister{},
		AdminUserRead: &stubAdminUserReader{},
		AdminDeptWrite: &stubAdminDeptWriter{
			createFn: func(_ context.Context, in org.CreateDepartmentInput) (org.AdminDepartment, error) {
				return org.AdminDepartment{ID: "d-prod", Code: in.Code, NameJA: in.NameJA, NameEN: in.NameEN, IsActive: true}, nil
			},
		},
		Preferences: &stubPreferencesUpdater{updatedAt: time.Now().UTC()},
		Sessions:    &stubSessionRevoker{fn: func(context.Context, string, string) error { return nil }},
	}))
	adminSessCk := &http.Cookie{Name: httpapi.SessionCookieName, Value: "rses_admin"} //nolint:gosec // G124: synthetic inbound request cookie in unit test.

	for _, path := range []string{"/api/v1/auth/me", "/api/v1/departments", "/api/v1/admin/users"} {
		if rec := srv.do(t, http.MethodGet, path, nil, []*http.Cookie{adminSessCk}, nil); rec.Code != http.StatusOK {
			t.Fatalf("GET %s without CSRF = %d, want 200", path, rec.Code)
		}
	}

	mutations := []struct {
		name, method, path string
		body               any
	}{
		{"POST create department", http.MethodPost, "/api/v1/admin/departments", map[string]any{"code": "product", "name_ja": "プロダクト部", "name_en": "Product"}},
		{"PUT preferences", http.MethodPut, "/api/v1/auth/me/preferences", map[string]any{"locale": "en"}},
		{"DELETE logout", http.MethodDelete, "/api/v1/auth/session", nil},
	}
	for _, m := range mutations {
		for _, tokCase := range []struct {
			label   string
			headers map[string]string
		}{
			{"missing header", nil},
			{"wrong token", map[string]string{httpapi.CSRFHeaderName: "forged-csrf-token"}},
			{"another user's CSRF token", map[string]string{httpapi.CSRFHeaderName: aliceCSRF}},
		} {
			t.Run(m.name+"_"+tokCase.label, func(t *testing.T) {
				rec := srv.do(t, m.method, m.path, m.body, []*http.Cookie{adminSessCk}, tokCase.headers)
				if rec.Code != http.StatusForbidden {
					t.Fatalf("%s %s (%s) = %d, want 403; body=%s", m.method, m.path, tokCase.label, rec.Code, rec.Body.String())
				}
			})
		}
	}

	okRec := srv.do(t, http.MethodPost, "/api/v1/admin/departments", map[string]any{
		"code": "product", "name_ja": "プロダクト部", "name_en": "Product",
	}, []*http.Cookie{adminSessCk}, map[string]string{httpapi.CSRFHeaderName: adminCSRF})
	if okRec.Code != http.StatusCreated {
		t.Fatalf("POST /admin/departments with valid CSRF = %d, want 201", okRec.Code)
	}
}

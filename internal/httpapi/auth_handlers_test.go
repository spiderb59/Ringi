package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
)

type echoServerWrap struct {
	handler http.Handler
}

func (w *echoServerWrap) do(t *testing.T, method, path string, body any, cookies []*http.Cookie, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		switch v := body.(type) {
		case string:
			reader = bytes.NewReader([]byte(v))
		default:
			b, err := json.Marshal(v)
			if err != nil {
				t.Fatalf("marshal request body: %v", err)
			}
			reader = bytes.NewReader(b)
		}
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, ck := range cookies {
		req.AddCookie(ck)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	w.handler.ServeHTTP(rec, req)
	return rec
}

func findCookie(cookies []*http.Cookie, name string) *http.Cookie {
	for _, ck := range cookies {
		if ck.Name == name {
			return ck
		}
	}
	return nil
}

func newHandlerTestServer(t *testing.T, verifier httpapi.SessionVerifier, h *httpapi.Handler) *echoServerWrap {
	t.Helper()
	srv := httpapi.NewServer(fakeMetaStore{
		meta: config.MetaInfo{ProductName: "Ringi", Version: "0.2.0", DefaultLocale: "ja"},
	}, testSPAFS(t), httpapi.Config{
		Environment:     "development",
		Version:         "0.2.0",
		SessionVerifier: verifier,
		Handler:         h,
	})
	return &echoServerWrap{handler: srv}
}

// --- Narrow 1-3 method handler fakes (each implements strictly one consumer-side interface) ---

type stubSessionVerifier struct {
	principals map[string]auth.Principal
}

func (s *stubSessionVerifier) AuthenticateSession(_ context.Context, rawToken string) (auth.Principal, error) {
	if strings.HasPrefix(rawToken, "r2fa_") {
		return auth.Principal{}, auth.ErrUnauthenticated
	}
	p, ok := s.principals[rawToken]
	if !ok {
		return auth.Principal{}, auth.ErrUnauthenticated
	}
	return p, nil
}

type (
	loginFunc        func(ctx context.Context, email, password string) (auth.LoginResult, error)
	verifyOTPFunc    func(ctx context.Context, in auth.VerifyEmailOTPInput) (auth.SessionIssued, error)
	resendOTPFunc    func(ctx context.Context, preTok auth.PreAuthToken) (auth.ResendOTPResult, error)
	beginPkLoginFunc func(ctx context.Context, preTok auth.PreAuthToken) (auth.PasskeyCeremonyBegin, error)
	finishPkLogFunc  func(ctx context.Context, in auth.FinishPasskeyLoginInput) (auth.SessionIssued, error)
	beginPkRegFunc   func(ctx context.Context, userID string) (auth.PasskeyCeremonyBegin, error)
	finishPkRegFunc  func(ctx context.Context, in auth.FinishPasskeyRegistrationInput) (auth.PasskeyCredential, error)
	getProfileFunc   func(ctx context.Context, userID string) (auth.AuthenticatedProfile, error)
	changePwFunc     func(ctx context.Context, in auth.ChangePasswordInput) error
	revokeSessFunc   func(ctx context.Context, sessionID, actorID string) error
	createDeptFunc   func(ctx context.Context, in org.CreateDepartmentInput) (org.AdminDepartment, error)
	deleteDeptFunc   func(ctx context.Context, departmentID, actorID string) error
	deactivateFunc   func(ctx context.Context, targetUserID, actorID string) (int, error)
	provisionFunc    func(ctx context.Context, in org.ProvisionUserInput) (org.AdminUser, error)
)

type stubLoginFlow struct {
	fn loginFunc
}

func (s *stubLoginFlow) Login(ctx context.Context, email, password string) (auth.LoginResult, error) {
	return s.fn(ctx, email, password)
}

type stubOTPFlow struct {
	verifyFn verifyOTPFunc
	resendFn resendOTPFunc
}

func (s *stubOTPFlow) VerifyEmailOTP(ctx context.Context, in auth.VerifyEmailOTPInput) (auth.SessionIssued, error) {
	return s.verifyFn(ctx, in)
}

func (s *stubOTPFlow) ResendEmailOTP(ctx context.Context, preTok auth.PreAuthToken) (auth.ResendOTPResult, error) {
	return s.resendFn(ctx, preTok)
}

type stubPasskeyLoginFlow struct {
	beginFn  beginPkLoginFunc
	finishFn finishPkLogFunc
}

func (s *stubPasskeyLoginFlow) BeginPasskeyLogin(ctx context.Context, preTok auth.PreAuthToken) (auth.PasskeyCeremonyBegin, error) {
	return s.beginFn(ctx, preTok)
}

func (s *stubPasskeyLoginFlow) FinishPasskeyLogin(ctx context.Context, in auth.FinishPasskeyLoginInput) (auth.SessionIssued, error) {
	return s.finishFn(ctx, in)
}

type stubPasskeyRegFlow struct {
	beginFn  beginPkRegFunc
	finishFn finishPkRegFunc
}

func (s *stubPasskeyRegFlow) BeginPasskeyRegistration(ctx context.Context, userID string) (auth.PasskeyCeremonyBegin, error) {
	return s.beginFn(ctx, userID)
}

func (s *stubPasskeyRegFlow) FinishPasskeyRegistration(ctx context.Context, in auth.FinishPasskeyRegistrationInput) (auth.PasskeyCredential, error) {
	return s.finishFn(ctx, in)
}

type stubAccountFlow struct {
	profileFn getProfileFunc
	changeFn  changePwFunc
}

func (s *stubAccountFlow) GetActiveProfile(ctx context.Context, userID string) (auth.AuthenticatedProfile, error) {
	return s.profileFn(ctx, userID)
}

func (s *stubAccountFlow) ChangePassword(ctx context.Context, in auth.ChangePasswordInput) error {
	return s.changeFn(ctx, in)
}

type stubSessionRevoker struct {
	fn revokeSessFunc
}

func (s *stubSessionRevoker) RevokeSession(ctx context.Context, sessionID, actorID string) error {
	return s.fn(ctx, sessionID, actorID)
}

type stubPreferencesUpdater struct {
	updatedAt time.Time
	err       error
}

func (s *stubPreferencesUpdater) UpdateUserPreferences(_ context.Context, _, _ string) (time.Time, error) {
	return s.updatedAt, s.err
}

type stubPasskeyMutator struct {
	ownerByPasskey map[string]string
}

func (s *stubPasskeyMutator) UpdatePasskeyLabelForUser(_ context.Context, userID, passkeyID, label string) (auth.PasskeyCredential, error) {
	if s.ownerByPasskey[passkeyID] != userID {
		return auth.PasskeyCredential{}, auth.ErrPasskeyNotFound
	}
	return auth.PasskeyCredential{ID: passkeyID, UserID: userID, Label: label}, nil
}

func (s *stubPasskeyMutator) DeletePasskeyForUser(_ context.Context, userID, passkeyID string) error {
	if s.ownerByPasskey[passkeyID] != userID {
		return auth.ErrPasskeyNotFound
	}
	return nil
}

type stubActiveDeptLister struct {
	items []org.DepartmentSummary
}

func (s *stubActiveDeptLister) ListActiveDepartments(context.Context) ([]org.DepartmentSummary, error) {
	return s.items, nil
}

type stubUserDirectoryLister struct {
	items []org.UserDirectoryItem
}

func (s *stubUserDirectoryLister) ListUserDirectory(context.Context) ([]org.UserDirectoryItem, error) {
	return s.items, nil
}

type stubAdminDeptWriter struct {
	createFn createDeptFunc
	deleteFn deleteDeptFunc
}

func (s *stubAdminDeptWriter) CreateDepartment(ctx context.Context, in org.CreateDepartmentInput) (org.AdminDepartment, error) {
	return s.createFn(ctx, in)
}

func (s *stubAdminDeptWriter) UpdateDepartment(_ context.Context, in org.UpdateDepartmentInput) (org.AdminDepartment, error) {
	return org.AdminDepartment{ID: in.ID, NameJA: in.NameJA, NameEN: in.NameEN, IsActive: in.IsActive}, nil
}

func (s *stubAdminDeptWriter) DeleteDepartment(ctx context.Context, departmentID, actorID string) error {
	return s.deleteFn(ctx, departmentID, actorID)
}

type stubAdminDeptReader struct {
	items []org.AdminDepartment
}

func (s *stubAdminDeptReader) ListAdminDepartments(context.Context) ([]org.AdminDepartment, error) {
	return s.items, nil
}

func (s *stubAdminDeptReader) GetAdminDepartment(_ context.Context, id string) (org.AdminDepartment, error) {
	for _, d := range s.items {
		if d.ID == id {
			return d, nil
		}
	}
	return org.AdminDepartment{}, auth.ErrNotFound
}

type stubAdminUserReader struct {
	users []org.AdminUser
}

func (s *stubAdminUserReader) ListAdminUsers(context.Context, org.UserFilter) ([]org.AdminUser, error) {
	return s.users, nil
}

func (s *stubAdminUserReader) GetAdminUser(_ context.Context, id string) (org.AdminUser, error) {
	for _, u := range s.users {
		if u.ID == id {
			return u, nil
		}
	}
	return org.AdminUser{}, auth.ErrNotFound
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

type stubAdminRoleReader struct {
	roles []org.RoleDetail
}

func (s *stubAdminRoleReader) ListRoles(context.Context) ([]org.RoleDetail, error) {
	return s.roles, nil
}

func (s *stubAdminRoleReader) GetRole(_ context.Context, id string) (org.RoleDetail, error) {
	for _, r := range s.roles {
		if r.ID == id {
			return r, nil
		}
	}
	return org.RoleDetail{}, auth.ErrNotFound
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

// --- Handler-level unit tests (status mapping, cookie attributes, CSRF/RBAC guards, wire shapes) ---

func TestAuthFlow_HappyPathLoginEmailOTPMePreferencesAndLogout(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	sessTok := "rses_alicevalidtoken"
	csrfTok := "csrf-alice-token-123"

	verifier := &stubSessionVerifier{
		principals: map[string]auth.Principal{},
	}
	srv := newHandlerTestServer(t, verifier, &httpapi.Handler{
		Login: &stubLoginFlow{
			fn: func(_ context.Context, email, _ string) (auth.LoginResult, error) {
				if email != "alice@ringi.local" {
					return auth.LoginResult{}, auth.ErrInvalidCredentials
				}
				return auth.LoginResult{
					PreAuthToken:     "r2fa_alicepending",
					AvailableMethods: []auth.Method{auth.MethodEmailOTP},
					EmailOTPSent:     true,
					ExpiresAt:        now.Add(5 * time.Minute),
					IssuedAt:         now,
				}, nil
			},
		},
		OTP: &stubOTPFlow{
			verifyFn: func(_ context.Context, in auth.VerifyEmailOTPInput) (auth.SessionIssued, error) {
				if in.PreAuthToken != "r2fa_alicepending" || in.Code != "123456" {
					return auth.SessionIssued{}, auth.ErrInvalidOTP
				}
				verifier.principals[sessTok] = auth.Principal{
					UserID:     "u-alice",
					SessionID:  "s-alice",
					CSRFToken:  csrfTok,
					AuthMethod: auth.MethodEmailOTP,
					Roles:      []string{"applicant"},
				}
				return auth.SessionIssued{
					Token:      auth.SessionToken(sessTok),
					ExpiresAt:  now.Add(12 * time.Hour),
					IssuedAt:   now,
					AuthMethod: auth.MethodEmailOTP,
				}, nil
			},
		},
		Account: &stubAccountFlow{
			profileFn: func(_ context.Context, userID string) (auth.AuthenticatedProfile, error) {
				return auth.AuthenticatedProfile{
					ID:            userID,
					Email:         "alice@ringi.local",
					DisplayNameJA: "佐藤 アリス",
					DisplayNameEN: "Alice Sato",
					DepartmentID:  "dept-1",
					Tier:          org.TierEmployee,
					Locale:        "ja",
					IsActive:      true,
					Roles:         []string{"applicant"},
				}, nil
			},
		},
		Preferences: &stubPreferencesUpdater{updatedAt: now},
		Sessions: &stubSessionRevoker{
			fn: func(_ context.Context, sessionID, _ string) error {
				if sessionID == "s-alice" {
					delete(verifier.principals, sessTok)
				}
				return nil
			},
		},
	})

	loginRec := srv.do(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email": "alice@ringi.local", "password": "CorrectHorseBatteryStaple!1",
	}, nil, nil)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("POST /auth/login = %d, body=%s", loginRec.Code, loginRec.Body.String())
	}
	preCk := findCookie(loginRec.Result().Cookies(), httpapi.PreAuthCookieName)
	if preCk == nil || !preCk.HttpOnly || preCk.SameSite != http.SameSiteLaxMode {
		t.Fatalf("invalid pre-auth cookie: %+v", preCk)
	}

	verifyRec := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{"code": "123456"}, []*http.Cookie{preCk}, nil)
	if verifyRec.Code != http.StatusOK {
		t.Fatalf("POST /auth/2fa/email/verify = %d, body=%s", verifyRec.Code, verifyRec.Body.String())
	}
	sessCk := findCookie(verifyRec.Result().Cookies(), httpapi.SessionCookieName)
	if sessCk == nil || !sessCk.HttpOnly || sessCk.SameSite != http.SameSiteLaxMode {
		t.Fatalf("invalid session cookie: %+v", sessCk)
	}

	meRec := srv.do(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{sessCk}, nil)
	if meRec.Code != http.StatusOK {
		t.Fatalf("GET /auth/me = %d", meRec.Code)
	}
	if strings.Contains(meRec.Body.String(), "password_hash") || strings.Contains(meRec.Body.String(), "token_hash") {
		t.Fatalf("/auth/me leaked secret fields: %s", meRec.Body.String())
	}
	for _, ck := range meRec.Result().Cookies() {
		if strings.Contains(strings.ToLower(ck.Name), "csrf") {
			t.Fatalf("CSRF token must not be exposed in a cookie: %+v", ck)
		}
	}

	prefRec := srv.do(t, http.MethodPut, "/api/v1/auth/me/preferences", map[string]string{"locale": "en"}, []*http.Cookie{sessCk}, map[string]string{
		httpapi.CSRFHeaderName: csrfTok,
	})
	if prefRec.Code != http.StatusOK {
		t.Fatalf("PUT /auth/me/preferences = %d, body=%s", prefRec.Code, prefRec.Body.String())
	}

	logoutRec := srv.do(t, http.MethodDelete, "/api/v1/auth/session", nil, []*http.Cookie{sessCk}, map[string]string{
		httpapi.CSRFHeaderName: csrfTok,
	})
	if logoutRec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /auth/session = %d", logoutRec.Code)
	}
	if cleared := findCookie(logoutRec.Result().Cookies(), httpapi.SessionCookieName); cleared == nil || cleared.MaxAge >= 0 {
		t.Fatalf("expected cleared session cookie with MaxAge<0, got %+v", cleared)
	}

	if afterLogout := srv.do(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{sessCk}, nil); afterLogout.Code != http.StatusUnauthorized {
		t.Fatalf("GET /auth/me after logout = %d, want 401", afterLogout.Code)
	}
}

func TestPreAuthIsolation_NonEnumerationAndOTPLockout(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	attempts := 0
	srv := newHandlerTestServer(t, &stubSessionVerifier{}, &httpapi.Handler{
		Login: &stubLoginFlow{
			fn: func(_ context.Context, email, password string) (auth.LoginResult, error) {
				if email == "admin@ringi.local" && password == "CorrectHorseBatteryStaple!1" {
					return auth.LoginResult{
						PreAuthToken:     "r2fa_adminpending",
						AvailableMethods: []auth.Method{auth.MethodEmailOTP},
						EmailOTPSent:     true,
						ExpiresAt:        now.Add(5 * time.Minute),
						IssuedAt:         now,
					}, nil
				}
				return auth.LoginResult{}, auth.ErrInvalidCredentials
			},
		},
		OTP: &stubOTPFlow{
			resendFn: func(context.Context, auth.PreAuthToken) (auth.ResendOTPResult, error) {
				return auth.ResendOTPResult{}, auth.ErrResendCooldown
			},
			verifyFn: func(context.Context, auth.VerifyEmailOTPInput) (auth.SessionIssued, error) {
				attempts++
				if attempts >= 5 {
					return auth.SessionIssued{}, auth.ErrChallengeLockedOut
				}
				return auth.SessionIssued{}, auth.ErrInvalidOTP
			},
		},
		Account:       &stubAccountFlow{},
		ActiveDepts:   &stubActiveDeptLister{},
		AdminUserRead: &stubAdminUserReader{},
		AdminRoleRead: &stubAdminRoleReader{},
	})

	// 1. Account non-enumeration: all credential/inactive failures map ErrInvalidCredentials to identical 401 JSON body.
	var bodies []string
	for _, attempt := range []struct{ email, password string }{
		{"nobody@ringi.local", "CorrectHorseBatteryStaple!1"},
		{"inactive@ringi.local", "CorrectHorseBatteryStaple!1"},
		{"alice@ringi.local", "WrongPasswordAttempt!1"},
	} {
		rec := srv.do(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email": attempt.email, "password": attempt.password,
		}, nil, nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("login(%s) = %d, want 401", attempt.email, rec.Code)
		}
		bodies = append(bodies, strings.TrimSpace(rec.Body.String()))
	}
	if bodies[0] != bodies[1] || bodies[1] != bodies[2] {
		t.Fatalf("login failure bodies differ: %q vs %q vs %q", bodies[0], bodies[1], bodies[2])
	}

	// 2. Pre-auth cookie cannot authenticate protected routes even if stuffed into ringi_session.
	loginRec := srv.do(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email": "admin@ringi.local", "password": "CorrectHorseBatteryStaple!1",
	}, nil, nil)
	preCk := findCookie(loginRec.Result().Cookies(), httpapi.PreAuthCookieName)
	spoofedSessionCk := &http.Cookie{Name: httpapi.SessionCookieName, Value: preCk.Value}

	for _, path := range []string{"/api/v1/auth/me", "/api/v1/departments", "/api/v1/admin/users", "/api/v1/admin/rbac/roles"} {
		if rec := srv.do(t, http.MethodGet, path, nil, []*http.Cookie{preCk}, nil); rec.Code != http.StatusUnauthorized {
			t.Fatalf("GET %s with preAuthCookie = %d, want 401", path, rec.Code)
		}
		if rec := srv.do(t, http.MethodGet, path, nil, []*http.Cookie{spoofedSessionCk}, nil); rec.Code != http.StatusUnauthorized {
			t.Fatalf("GET %s with preAuth token in ringi_session = %d, want 401", path, rec.Code)
		}
	}

	// 3. Cooldown maps to 429; malformed OTP maps to 422; wrong OTP maps to 401; lockout maps to 429.
	if rec := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/email/resend", nil, []*http.Cookie{preCk}, nil); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("resend inside cooldown = %d, want 429", rec.Code)
	}
	if rec := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{"code": "12ab"}, []*http.Cookie{preCk}, nil); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("malformed OTP = %d, want 422", rec.Code)
	}
	for i := 1; i <= 4; i++ {
		if rec := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{"code": "000000"}, []*http.Cookie{preCk}, nil); rec.Code != http.StatusUnauthorized {
			t.Fatalf("wrong OTP %d = %d, want 401", i, rec.Code)
		}
	}
	if rec := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{"code": "000000"}, []*http.Cookie{preCk}, nil); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("5th wrong OTP = %d, want 429", rec.Code)
	}
}

func TestCSRFMiddleware_Enforces403OnMutatingRoutesAndExemptsSafeMethods(t *testing.T) {
	t.Parallel()

	adminCSRF := "csrf-admin-secret-token"
	aliceCSRF := "csrf-alice-secret-token"
	verifier := &stubSessionVerifier{
		principals: map[string]auth.Principal{
			"rses_admin": {
				UserID:      "u-admin",
				SessionID:   "s-admin",
				CSRFToken:   adminCSRF,
				AuthMethod:  auth.MethodEmailOTP,
				Roles:       []string{"admin"},
				Permissions: []org.Permission{org.PermDepartmentsManage, org.PermUsersManage},
			},
		},
	}
	srv := newHandlerTestServer(t, verifier, &httpapi.Handler{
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
	})
	adminSessCk := &http.Cookie{Name: httpapi.SessionCookieName, Value: "rses_admin"}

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

func TestPasskeyHandlers_RegistrationLoginAndCrossUserIDOR404(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	aliceCSRF := "csrf-alice"
	bobCSRF := "csrf-bob"
	verifier := &stubSessionVerifier{
		principals: map[string]auth.Principal{
			"rses_alice": {UserID: "u-alice", SessionID: "s-alice", CSRFToken: aliceCSRF, AuthMethod: auth.MethodEmailOTP},
			"rses_bob":   {UserID: "u-bob", SessionID: "s-bob", CSRFToken: bobCSRF, AuthMethod: auth.MethodEmailOTP},
		},
	}
	mutator := &stubPasskeyMutator{ownerByPasskey: map[string]string{"pk-alice-1": "u-alice"}}

	srv := newHandlerTestServer(t, verifier, &httpapi.Handler{
		PasskeyReg: &stubPasskeyRegFlow{
			beginFn: func(context.Context, string) (auth.PasskeyCeremonyBegin, error) {
				return auth.PasskeyCeremonyBegin{
					OptionsJSON:   []byte(`{"publicKey":{"challenge":"dGVzdC1jaGFsbGVuZ2U"}}`),
					CeremonyToken: "r2fa_regceremony",
					ExpiresAt:     now.Add(5 * time.Minute),
					IssuedAt:      now,
				}, nil
			},
			finishFn: func(_ context.Context, in auth.FinishPasskeyRegistrationInput) (auth.PasskeyCredential, error) {
				return auth.PasskeyCredential{
					ID:        "pk-alice-1",
					UserID:    in.UserID,
					PublicKey: []byte("secret-cose-public-key-never-serialized"),
					Label:     in.Label,
					CreatedAt: now,
				}, nil
			},
		},
		PasskeyManage: mutator,
		PasskeyLogin: &stubPasskeyLoginFlow{
			beginFn: func(context.Context, auth.PreAuthToken) (auth.PasskeyCeremonyBegin, error) {
				return auth.PasskeyCeremonyBegin{
					OptionsJSON:   []byte(`{"publicKey":{"challenge":"bG9naW4tY2hhbGxlbmdl"}}`),
					CeremonyToken: "r2fa_pk2faceremony",
					ExpiresAt:     now.Add(5 * time.Minute),
					IssuedAt:      now,
				}, nil
			},
			finishFn: func(context.Context, auth.FinishPasskeyLoginInput) (auth.SessionIssued, error) {
				return auth.SessionIssued{
					Token:      "rses_alice_passkey",
					ExpiresAt:  now.Add(12 * time.Hour),
					IssuedAt:   now,
					AuthMethod: auth.MethodPasskey,
				}, nil
			},
		},
	})

	aliceSess := &http.Cookie{Name: httpapi.SessionCookieName, Value: "rses_alice"}
	bobSess := &http.Cookie{Name: httpapi.SessionCookieName, Value: "rses_bob"}

	beginReg := srv.do(t, http.MethodPost, "/api/v1/auth/me/passkeys/begin", nil, []*http.Cookie{aliceSess}, map[string]string{httpapi.CSRFHeaderName: aliceCSRF})
	if beginReg.Code != http.StatusOK {
		t.Fatalf("POST /auth/me/passkeys/begin = %d", beginReg.Code)
	}
	regCk := findCookie(beginReg.Result().Cookies(), httpapi.PasskeyRegCookieName)

	finishReg := srv.do(t, http.MethodPost, "/api/v1/auth/me/passkeys/finish", map[string]any{
		"label":      "Alice MacBook Touch ID",
		"credential": map[string]any{"id": "cred-1", "type": "public-key"},
	}, []*http.Cookie{aliceSess, regCk}, map[string]string{httpapi.CSRFHeaderName: aliceCSRF})
	if finishReg.Code != http.StatusCreated {
		t.Fatalf("POST /auth/me/passkeys/finish = %d, body=%s", finishReg.Code, finishReg.Body.String())
	}
	if strings.Contains(finishReg.Body.String(), "public_key") {
		t.Fatalf("PasskeyItem leaked public_key: %s", finishReg.Body.String())
	}

	// Cross-user IDOR returns 404 Not Found, never 403.
	if rec := srv.do(t, http.MethodPut, "/api/v1/auth/me/passkeys/pk-alice-1", map[string]string{"label": "Hijack"}, []*http.Cookie{bobSess}, map[string]string{httpapi.CSRFHeaderName: bobCSRF}); rec.Code != http.StatusNotFound {
		t.Fatalf("cross-user PUT passkey = %d, want 404", rec.Code)
	}
	if rec := srv.do(t, http.MethodDelete, "/api/v1/auth/me/passkeys/pk-alice-1", nil, []*http.Cookie{bobSess}, map[string]string{httpapi.CSRFHeaderName: bobCSRF}); rec.Code != http.StatusNotFound {
		t.Fatalf("cross-user DELETE passkey = %d, want 404", rec.Code)
	}

	// Passkey 2FA login begin -> finish sets ringi_session and reports auth_method=passkey.
	preCk := &http.Cookie{Name: httpapi.PreAuthCookieName, Value: "r2fa_alicepending"}
	beginLogin := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/passkey/begin", nil, []*http.Cookie{preCk}, nil)
	if beginLogin.Code != http.StatusOK {
		t.Fatalf("POST /auth/2fa/passkey/begin = %d", beginLogin.Code)
	}
	pk2FACk := findCookie(beginLogin.Result().Cookies(), httpapi.Passkey2FACookieName)
	finishLogin := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/passkey/finish", map[string]any{
		"credential": map[string]any{"id": "cred-1", "type": "public-key"},
	}, []*http.Cookie{preCk, pk2FACk}, nil)
	if finishLogin.Code != http.StatusOK || !strings.Contains(finishLogin.Body.String(), `"auth_method":"passkey"`) {
		t.Fatalf("POST /auth/2fa/passkey/finish = %d, body=%s", finishLogin.Code, finishLogin.Body.String())
	}
	if findCookie(finishLogin.Result().Cookies(), httpapi.SessionCookieName) == nil {
		t.Fatal("expected ringi_session cookie after passkey 2FA")
	}
}

func TestRBACGuardsAndOrgErrorMapping(t *testing.T) {
	t.Parallel()

	aliceCSRF := "csrf-alice"
	opCSRF := "csrf-op"
	adminCSRF := "csrf-admin"
	verifier := &stubSessionVerifier{
		principals: map[string]auth.Principal{
			"rses_alice": {UserID: "u-alice", CSRFToken: aliceCSRF, Permissions: []org.Permission{org.PermRequestsCreate}},
			"rses_op":    {UserID: "u-op", CSRFToken: opCSRF, Permissions: []org.Permission{org.PermUsersManage}},
			"rses_admin": {
				UserID: "u-admin", CSRFToken: adminCSRF,
				Permissions: []org.Permission{org.PermDepartmentsManage, org.PermUsersManage, org.PermUsersManage2FA, org.PermRBACManage},
			},
		},
	}

	srv := newHandlerTestServer(t, verifier, &httpapi.Handler{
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
	})

	aliceSess := &http.Cookie{Name: httpapi.SessionCookieName, Value: "rses_alice"}
	opSess := &http.Cookie{Name: httpapi.SessionCookieName, Value: "rses_op"}
	adminSess := &http.Cookie{Name: httpapi.SessionCookieName, Value: "rses_admin"}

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

func TestPasswordChangeOTPResendSecureCookiesAndPasskeyFallback(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	csrf1 := "csrf-sess-1"
	verifier := &stubSessionVerifier{
		principals: map[string]auth.Principal{
			"rses_1": {UserID: "u-alice", SessionID: "s-1", CSRFToken: csrf1, AuthMethod: auth.MethodEmailOTP},
			"rses_2": {UserID: "u-alice", SessionID: "s-2", CSRFToken: "csrf-2", AuthMethod: auth.MethodEmailOTP},
		},
	}

	srv := newHandlerTestServer(t, verifier, &httpapi.Handler{
		Account: &stubAccountFlow{
			profileFn: func(context.Context, string) (auth.AuthenticatedProfile, error) {
				return auth.AuthenticatedProfile{ID: "u-alice", IsActive: true}, nil
			},
			changeFn: func(_ context.Context, in auth.ChangePasswordInput) error {
				if in.CurrentPassword != "CorrectHorseBatteryStaple!1" {
					return auth.ErrInvalidCredentials
				}
				delete(verifier.principals, "rses_2")
				return nil
			},
		},
		Login: &stubLoginFlow{
			fn: func(context.Context, string, string) (auth.LoginResult, error) {
				return auth.LoginResult{
					PreAuthToken:     "r2fa_httpspending",
					AvailableMethods: []auth.Method{auth.MethodPasskey, auth.MethodEmailOTP},
					EmailOTPSent:     true,
					ExpiresAt:        now.Add(5 * time.Minute),
					IssuedAt:         now,
				}, nil
			},
		},
		PasskeyLogin: &stubPasskeyLoginFlow{
			beginFn: func(context.Context, auth.PreAuthToken) (auth.PasskeyCeremonyBegin, error) {
				return auth.PasskeyCeremonyBegin{
					OptionsJSON:   []byte(`{"publicKey":{"challenge":"Y2hhbGxlbmdl"}}`),
					CeremonyToken: "r2fa_pkceremony",
					ExpiresAt:     now.Add(5 * time.Minute),
					IssuedAt:      now,
				}, nil
			},
		},
		OTP: &stubOTPFlow{
			resendFn: func(_ context.Context, preTok auth.PreAuthToken) (auth.ResendOTPResult, error) {
				if preTok != "r2fa_httpspending" {
					return auth.ResendOTPResult{}, auth.ErrInvalidChallenge
				}
				return auth.ResendOTPResult{
					EmailOTPSent:      true,
					ExpiresAt:         now.Add(5 * time.Minute),
					ResendAvailableAt: now.Add(60 * time.Second),
				}, nil
			},
			verifyFn: func(_ context.Context, in auth.VerifyEmailOTPInput) (auth.SessionIssued, error) {
				if in.PreAuthToken != "r2fa_httpspending" || in.Code != "654321" {
					return auth.SessionIssued{}, auth.ErrInvalidOTP
				}
				return auth.SessionIssued{
					Token:      "rses_fallback_ok",
					ExpiresAt:  now.Add(12 * time.Hour),
					IssuedAt:   now,
					AuthMethod: auth.MethodEmailOTP,
				}, nil
			},
		},
	})

	sess1 := &http.Cookie{Name: httpapi.SessionCookieName, Value: "rses_1"}
	sess2 := &http.Cookie{Name: httpapi.SessionCookieName, Value: "rses_2"}

	// 1. Wrong current password returns 401; valid change returns 204 and revokes other session while keeping acting session valid.
	if rec := srv.do(t, http.MethodPut, "/api/v1/auth/me/password", map[string]string{
		"current_password": "WrongCurrentPassword!1", "new_password": "BrandNewValidPassphrase!2",
	}, []*http.Cookie{sess1}, map[string]string{httpapi.CSRFHeaderName: csrf1}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong current_password = %d, want 401", rec.Code)
	}
	if rec := srv.do(t, http.MethodPut, "/api/v1/auth/me/password", map[string]string{
		"current_password": "CorrectHorseBatteryStaple!1", "new_password": "BrandNewValidPassphrase!2",
	}, []*http.Cookie{sess1}, map[string]string{httpapi.CSRFHeaderName: csrf1}); rec.Code != http.StatusNoContent {
		t.Fatalf("valid password change = %d, want 204", rec.Code)
	}
	if srv.do(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{sess1}, nil).Code != http.StatusOK {
		t.Fatal("expected acting session sess1 to remain valid")
	}
	if srv.do(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{sess2}, nil).Code != http.StatusUnauthorized {
		t.Fatal("expected other session sess2 to return 401 after revocation")
	}

	// 2. X-Forwarded-Proto: https sets Secure=true on cookies.
	httpsLogin := srv.do(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email": "alice@ringi.local", "password": "BrandNewValidPassphrase!2",
	}, nil, map[string]string{"X-Forwarded-Proto": "https"})
	preCk := findCookie(httpsLogin.Result().Cookies(), httpapi.PreAuthCookieName)
	if preCk == nil || !preCk.Secure {
		t.Fatalf("expected Secure=true over X-Forwarded-Proto=https, got %+v", preCk)
	}

	// 3. Passkey 2FA /begin does NOT overwrite ringi_2fa_pending, so Email OTP resend + verify fallback succeeds (US-01 AC #3).
	pkBegin := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/passkey/begin", nil, []*http.Cookie{preCk}, nil)
	if pkBegin.Code != http.StatusOK {
		t.Fatalf("POST /auth/2fa/passkey/begin = %d", pkBegin.Code)
	}
	if findCookie(pkBegin.Result().Cookies(), httpapi.PreAuthCookieName) != nil {
		t.Fatal("POST /auth/2fa/passkey/begin must not overwrite ringi_2fa_pending cookie")
	}
	if rec := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/email/resend", nil, []*http.Cookie{preCk}, nil); rec.Code != http.StatusOK {
		t.Fatalf("POST /auth/2fa/email/resend = %d, body=%s", rec.Code, rec.Body.String())
	}
	if rec := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{"code": "654321"}, []*http.Cookie{preCk}, nil); rec.Code != http.StatusOK {
		t.Fatalf("Email OTP fallback verify = %d, body=%s", rec.Code, rec.Body.String())
	}
}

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
	getProfileFunc   func(ctx context.Context, userID string) (auth.AuthenticatedProfile, error)
	changePwFunc     func(ctx context.Context, in auth.ChangePasswordInput) error
	revokeSessFunc   func(ctx context.Context, sessionID, actorID string) error
	createDeptFunc   func(ctx context.Context, in org.CreateDepartmentInput) (org.AdminDepartment, error)
	deleteDeptFunc   func(ctx context.Context, departmentID, actorID string) error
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

type stubActiveDeptLister struct {
	items []org.DepartmentSummary
}

func (s *stubActiveDeptLister) ListActiveDepartments(context.Context) ([]org.DepartmentSummary, error) {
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

type stubAdminUserReader struct {
	users []org.AdminUser
}

func (s *stubAdminUserReader) ListAdminUsersPage(context.Context, org.UserFilter, org.ListParams) ([]org.AdminUser, int, error) {
	return s.users, len(s.users), nil
}

func (s *stubAdminUserReader) GetAdminUser(_ context.Context, id string) (org.AdminUser, error) {
	for _, u := range s.users {
		if u.ID == id {
			return u, nil
		}
	}
	return org.AdminUser{}, auth.ErrNotFound
}

type stubAdminRoleReader struct {
	roles []org.RoleDetail
}

func (s *stubAdminRoleReader) ListAdminRolesPage(context.Context, org.ListParams) ([]org.RoleDetail, int, error) {
	return s.roles, len(s.roles), nil
}

func (s *stubAdminRoleReader) GetRole(_ context.Context, id string) (org.RoleDetail, error) {
	for _, r := range s.roles {
		if r.ID == id {
			return r, nil
		}
	}
	return org.RoleDetail{}, auth.ErrNotFound
}

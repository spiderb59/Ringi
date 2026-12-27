package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/testgen"
)

type fakeOTPMailer struct {
	mu   sync.Mutex
	sent []auth.EmailOTPMessage
}

func (m *fakeOTPMailer) SendEmailOTP(_ context.Context, msg auth.EmailOTPMessage) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, msg)
	return nil
}

func (m *fakeOTPMailer) lastCode(t *testing.T) string {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.sent) == 0 {
		t.Fatal("expected at least one sent Email OTP message")
	}
	return m.sent[len(m.sent)-1].Code
}

var testArgonParams = auth.Argon2Params{
	MemoryKiB:   8 * 1024,
	Iterations:  1,
	Parallelism: 1,
	SaltLen:     16,
	KeyLen:      32,
}

func newCharacterizeServer(t *testing.T, env string, testdataEnabled bool) (*characterizeMemStore, *fakeOTPMailer, *echo.Echo, *echoServerWrap) {
	t.Helper()
	h := &characterizeMemStore{
		now:         time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC),
		departments: make(map[string]org.AdminDepartment),
		users:       make(map[string]*memUserState),
		roles:       make(map[string]org.RoleDetail),
		emailChs:    make(map[string]auth.Challenge),
		passkeyChs:  make(map[string]auth.PasskeyChallenge),
		passkeys:    make(map[string]auth.PasskeyCredential),
		sessions:    make(map[string]auth.Session),
	}

	for _, code := range org.AllPermissions() {
		h.permissions = append(h.permissions, org.PermissionItem{
			Code:          code,
			DescriptionJA: string(code),
			DescriptionEN: string(code),
		})
	}

	deptID := h.nextUUID()
	h.departments[deptID] = org.AdminDepartment{
		ID:              deptID,
		Code:            "sales",
		NameJA:          "営業部",
		NameEN:          "Sales Department",
		IsActive:        true,
		DepartmentHeads: []org.UserDirectoryItem{},
		CreatedAt:       h.now,
		UpdatedAt:       h.now,
	}

	applicantRoleID := h.nextUUID()
	h.roles[applicantRoleID] = org.RoleDetail{
		ID:          applicantRoleID,
		Code:        "applicant",
		NameJA:      "申請者",
		NameEN:      "Applicant",
		IsSystem:    true,
		Permissions: []org.Permission{org.PermRequestsCreate, org.PermRequestsReadOwn},
		CreatedAt:   h.now,
		UpdatedAt:   h.now,
	}

	adminRoleID := h.nextUUID()
	h.roles[adminRoleID] = org.RoleDetail{
		ID:       adminRoleID,
		Code:     "admin",
		NameJA:   "システム管理者",
		NameEN:   "System Administrator",
		IsSystem: true,
		Permissions: []org.Permission{
			org.PermAdminDashboard,
			org.PermAdminDocs,
			org.PermAuditRead,
			org.PermCatalogManage,
			org.PermDelegationsManageAny,
			org.PermDepartmentsManage,
			org.PermJobsTrigger,
			org.PermRBACManage,
			org.PermUsersManage,
			org.PermUsersManage2FA,
		},
		CreatedAt: h.now,
		UpdatedAt: h.now,
	}

	pwHash, err := auth.HashPasswordWithParams("CorrectHorseBatteryStaple!1", testArgonParams)
	if err != nil {
		t.Fatalf("HashPasswordWithParams: %v", err)
	}

	aliceID := h.nextUUID()
	h.users[aliceID] = &memUserState{
		id:            aliceID,
		email:         "alice@ringi.local",
		passwordHash:  pwHash,
		displayNameJA: "佐藤 アリス",
		displayNameEN: "Alice Sato",
		departmentID:  deptID,
		tier:          org.TierEmployee,
		locale:        "ja",
		isActive:      true,
		roleIDs:       []string{applicantRoleID},
		createdAt:     h.now,
		updatedAt:     h.now,
	}

	bobID := h.nextUUID()
	h.users[bobID] = &memUserState{
		id:            bobID,
		email:         "admin@ringi.local",
		passwordHash:  pwHash,
		displayNameJA: "小林 管理者",
		displayNameEN: "Admin Kobayashi",
		departmentID:  deptID,
		tier:          org.TierDepartmentHead,
		locale:        "ja",
		isActive:      true,
		roleIDs:       []string{adminRoleID},
		createdAt:     h.now,
		updatedAt:     h.now,
	}

	inactiveID := h.nextUUID()
	h.users[inactiveID] = &memUserState{
		id:            inactiveID,
		email:         "inactive@ringi.local",
		passwordHash:  pwHash,
		displayNameJA: "退職 ユーザー",
		displayNameEN: "Inactive User",
		departmentID:  deptID,
		tier:          org.TierEmployee,
		locale:        "ja",
		isActive:      false,
		roleIDs:       []string{applicantRoleID},
		createdAt:     h.now,
		updatedAt:     h.now,
	}

	clock := func() time.Time {
		h.mu.Lock()
		defer h.mu.Unlock()
		return h.now
	}
	mailer := &fakeOTPMailer{}
	passkeySvc := mustNewTestPasskeyService(t, clock)
	fastHash := func(pw string) (string, error) {
		return auth.HashPasswordWithParams(pw, testArgonParams)
	}

	authSvc, err := auth.NewService(auth.ServiceConfig{
		Audit:             h,
		LoginUsers:        h,
		OTPChallenges:     h,
		OTPAttempts:       h,
		Throttles:         h,
		PasskeyChallenges: h,
		PasskeyReader:     h,
		PasskeyCommitter:  h,
		Sessions:          h,
		SessionIssuer:     h,
		Accounts:          h,
		Mailer:            mailer,
		Passkeys:          passkeySvc,
		Clock:             clock,
		HashPassword:      fastHash,
		Argon2DummyParams: &testArgonParams,
		CSRFSecret:        []byte("characterize-test-csrf-hmac-secret"),
	})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	orgSvc := org.NewService(org.PasswordHasherFunc(fastHash), h, h)

	devSvc := &fakeDevToolsService{
		enqueueResp: testgen.GenerateTestdataOutput{
			JobID:   "00000000-0000-4000-8000-000000000071",
			BatchID: "00000000-0000-4000-8000-000000000072",
			Status:  "queued",
		},
	}
	e := httpapi.NewServer(fakeMetaStore{
		meta: config.MetaInfo{ProductName: "Ringi", Version: "0.2.0", DefaultLocale: "ja"},
	}, testSPAFS(t), httpapi.Config{
		Environment:     env,
		Version:         "0.2.0",
		TestdataEnabled: testdataEnabled,
		DevTools:        devSvc,
		SessionVerifier: authSvc,
		Handler: httpapi.NewHandler(httpapi.HandlerDeps{
			Login:          authSvc,
			OTP:            authSvc,
			PasskeyLogin:   authSvc,
			PasskeyReg:     authSvc,
			Account:        authSvc,
			Sessions:       h,
			Preferences:    h,
			PasskeyList:    h,
			PasskeyManage:  h,
			UserSecurity:   h,
			UserProvision:  orgSvc,
			UserRoles:      orgSvc,
			AdminAuth:      orgSvc,
			ActiveDepts:    h,
			AdminDeptRead:  h,
			AdminDeptWrite: h,
			UserDirectory:  h,
			AdminUserRead:  h,
			AdminUserWrite: h,
			Permissions:    h,
			AdminRoleRead:  h,
			AdminRoleWrite: h,
			TierLabels:     h,
		}),
	})
	return h, mailer, e, &echoServerWrap{handler: e}
}
func loginViaEmailOTP(t *testing.T, srv *echoServerWrap, mailer *fakeOTPMailer, email, password string) (*http.Cookie, string) {
	t.Helper()
	loginRec := srv.do(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": password,
	}, nil, nil)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/auth/login(%s) = %d, body=%s", email, loginRec.Code, loginRec.Body.String())
	}
	preCk := findCookie(loginRec.Result().Cookies(), httpapi.PreAuthCookieName)
	if preCk == nil {
		t.Fatalf("missing %s cookie on login response", httpapi.PreAuthCookieName)
	}
	if !preCk.HttpOnly || preCk.SameSite != http.SameSiteLaxMode {
		t.Fatalf("pre-auth cookie flags invalid: HttpOnly=%v SameSite=%v", preCk.HttpOnly, preCk.SameSite)
	}

	code := mailer.lastCode(t)
	verifyRec := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{
		"code": code,
	}, []*http.Cookie{preCk}, nil)
	if verifyRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/auth/2fa/email/verify = %d, body=%s", verifyRec.Code, verifyRec.Body.String())
	}
	sessCk := findCookie(verifyRec.Result().Cookies(), httpapi.SessionCookieName)
	if sessCk == nil || sessCk.Value == "" {
		t.Fatalf("missing %s cookie after 2FA verify", httpapi.SessionCookieName)
	}
	if !sessCk.HttpOnly || sessCk.SameSite != http.SameSiteLaxMode {
		t.Fatalf("session cookie flags invalid: HttpOnly=%v SameSite=%v", sessCk.HttpOnly, sessCk.SameSite)
	}

	meRec := srv.do(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{sessCk}, nil)
	if meRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/auth/me = %d, body=%s", meRec.Code, meRec.Body.String())
	}
	var meBody struct {
		CSRFToken string `json:"csrf_token"`
	}
	if err := json.Unmarshal(meRec.Body.Bytes(), &meBody); err != nil {
		t.Fatalf("unmarshal /auth/me: %v", err)
	}
	if meBody.CSRFToken == "" {
		t.Fatal("expected non-empty csrf_token from /auth/me")
	}
	return sessCk, meBody.CSRFToken
}

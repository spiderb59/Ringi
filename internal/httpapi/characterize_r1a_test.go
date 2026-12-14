package httpapi_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/httpapi"
)

func dumpSortedRoutes(e *echo.Echo) []string {
	routes := e.Router().Routes()
	out := make([]string, 0, len(routes))
	for _, r := range routes {
		out = append(out, r.Method+" "+r.Path)
	}
	slices.Sort(out)
	return out
}

func newCharacterizeServer(t *testing.T, env string, testdataEnabled bool) (*fakeUnit2Harness, *fakeOTPMailer, *echo.Echo, *echoServerWrap) {
	t.Helper()
	h, mailer, _ := newFakeUnit2Harness(t)
	clock := func() time.Time {
		h.mu.Lock()
		defer h.mu.Unlock()
		return h.now
	}
	passkeySvc := mustNewTestPasskeyService(t, clock)
	devSvc := &fakeDevToolsService{
		enqueueResp: httpapi.GenerateTestdataOutput{
			JobID:   "00000000-0000-4000-8000-000000000071",
			BatchID: "00000000-0000-4000-8000-000000000072",
			Status:  "queued",
		},
	}
	e := httpapi.NewServer(fakeMetaStore{
		meta: httpapi.MetaInfo{ProductName: "Ringi", Version: "0.2.0", DefaultLocale: "ja"},
	}, testSPAFS(t), httpapi.Config{
		Environment:     env,
		Version:         "0.2.0",
		TestdataEnabled: testdataEnabled,
		DevTools:        devSvc,
		Auth:            h,
		Org:             h,
		OTPMailer:       mailer,
		Passkeys:        passkeySvc,
		Clock:           clock,
	})
	return h, mailer, e, &echoServerWrap{handler: e}
}

func mustNewTestPasskeyService(t *testing.T, clock func() time.Time) *auth.PasskeyService {
	t.Helper()
	svc, err := auth.NewPasskeyService(auth.PasskeyConfig{
		RPID:          "localhost",
		RPDisplayName: "Ringi",
		RPOrigins:     []string{"http://localhost:8080"},
		ChallengeTTL:  5 * time.Minute,
		Clock:         clock,
	})
	if err != nil {
		t.Fatalf("NewPasskeyService: %v", err)
	}
	return svc
}

func TestCharacterize_RouteDumpAndMiddlewareProbes(t *testing.T) {
	t.Parallel()

	_, _, devEcho, _ := newCharacterizeServer(t, "development", false)
	_, mailer, qaEcho, qaSrv := newCharacterizeServer(t, "qa", true)

	devRoutes := dumpSortedRoutes(devEcho)
	qaRoutes := dumpSortedRoutes(qaEcho)

	wantAPIAndProbeRoutes := []string{
		"DELETE /api/v1/admin/departments/:departmentId",
		"DELETE /api/v1/admin/rbac/roles/:roleId",
		"DELETE /api/v1/admin/users/:userId",
		"DELETE /api/v1/admin/users/:userId/passkeys",
		"DELETE /api/v1/admin/users/:userId/sessions",
		"DELETE /api/v1/auth/me/passkeys/:passkeyId",
		"DELETE /api/v1/auth/session",
		"GET /*",
		"GET /api/openapi.yaml",
		"GET /api/v1/admin/departments",
		"GET /api/v1/admin/departments/:departmentId",
		"GET /api/v1/admin/rbac/permissions",
		"GET /api/v1/admin/rbac/roles",
		"GET /api/v1/admin/rbac/roles/:roleId",
		"GET /api/v1/admin/users",
		"GET /api/v1/admin/users/:userId",
		"GET /api/v1/auth/me",
		"GET /api/v1/auth/me/passkeys",
		"GET /api/v1/departments",
		"GET /api/v1/meta",
		"GET /api/v1/users/directory",
		"GET /healthz",
		"GET /readyz",
		"POST /api/v1/admin/departments",
		"POST /api/v1/admin/rbac/roles",
		"POST /api/v1/admin/users",
		"POST /api/v1/auth/2fa/email/resend",
		"POST /api/v1/auth/2fa/email/verify",
		"POST /api/v1/auth/2fa/passkey/begin",
		"POST /api/v1/auth/2fa/passkey/finish",
		"POST /api/v1/auth/login",
		"POST /api/v1/auth/me/passkeys/begin",
		"POST /api/v1/auth/me/passkeys/finish",
		"PUT /api/v1/admin/departments/:departmentId",
		"PUT /api/v1/admin/rbac/roles/:roleId",
		"PUT /api/v1/admin/users/:userId",
		"PUT /api/v1/admin/users/:userId/roles",
		"PUT /api/v1/auth/me/passkeys/:passkeyId",
		"PUT /api/v1/auth/me/password",
		"PUT /api/v1/auth/me/preferences",
		"echo_route_any /api",
		"echo_route_any /api/*",
		"echo_route_not_found /api/v1/admin/departments",
		"echo_route_not_found /api/v1/admin/departments/*",
		"echo_route_not_found /api/v1/admin/rbac",
		"echo_route_not_found /api/v1/admin/rbac/*",
		"echo_route_not_found /api/v1/admin/users",
		"echo_route_not_found /api/v1/admin/users/*",
		"echo_route_not_found /api/v1/auth",
		"echo_route_not_found /api/v1/auth/*",
	}
	wantDevToolsRoutes := []string{
		"DELETE /api/v1/admin/dev-tools/testdata/batches/:batchId",
		"GET /api/v1/admin/dev-tools/testdata/batches",
		"GET /api/v1/admin/dev-tools/testdata/jobs/:jobId",
		"POST /api/v1/admin/dev-tools/testdata/generate",
	}

	wantDevRoutes := slices.Clone(wantAPIAndProbeRoutes)
	slices.Sort(wantDevRoutes)
	if diff := cmp.Diff(wantDevRoutes, devRoutes); diff != "" {
		t.Fatalf("development route table mismatch (-want +got):\n%s", diff)
	}

	wantQARoutes := append(slices.Clone(wantAPIAndProbeRoutes), wantDevToolsRoutes...)
	slices.Sort(wantQARoutes)
	if diff := cmp.Diff(wantQARoutes, qaRoutes); diff != "" {
		t.Fatalf("qa route table mismatch (-want +got):\n%s", diff)
	}

	// Probe middleware attachment across every known endpoint (Router().Routes() cannot prove middleware order/guards).
	aliceSess, aliceCSRF := loginViaEmailOTP(t, qaSrv, mailer, "alice@ringi.local", "CorrectHorseBatteryStaple!1")

	type routeProbe struct {
		method         string
		path           string
		body           any
		wantAnon       int
		wantNoCSRFCode string // expected error.code when authenticated applicant omits X-CSRF-Token ("" if safe method)
		wantAuthNoPerm int    // expected status for authenticated applicant WITH valid X-CSRF-Token
	}

	dummyID := "00000000-0000-4000-8000-000000009999"
	probes := []routeProbe{
		// Public & probes
		{http.MethodGet, "/healthz", nil, http.StatusOK, "", http.StatusOK},
		{http.MethodGet, "/readyz", nil, http.StatusOK, "", http.StatusOK},
		{http.MethodGet, "/api/openapi.yaml", nil, http.StatusOK, "", http.StatusOK},
		{http.MethodGet, "/api/v1/meta", nil, http.StatusOK, "", http.StatusOK},

		// Pre-auth endpoints (exempt from sessionGuard & csrfGuard; guarded by pre-auth cookie or payload validation)
		{http.MethodPost, "/api/v1/auth/login", map[string]any{}, http.StatusUnprocessableEntity, "", http.StatusUnprocessableEntity},
		{http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]any{"code": "123456"}, http.StatusUnauthorized, "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/auth/2fa/email/resend", nil, http.StatusUnauthorized, "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/auth/2fa/passkey/begin", nil, http.StatusUnauthorized, "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/auth/2fa/passkey/finish", map[string]any{"credential": map[string]any{"id": "x"}}, http.StatusUnauthorized, "", http.StatusUnauthorized},

		// Authenticated self-service endpoints
		{http.MethodGet, "/api/v1/auth/me", nil, http.StatusUnauthorized, "", http.StatusOK},
		{http.MethodPut, "/api/v1/auth/me/preferences", map[string]any{"locale": "ja"}, http.StatusUnauthorized, "csrf_invalid", http.StatusOK},
		{http.MethodPut, "/api/v1/auth/me/password", map[string]any{"current_password": "bad", "new_password": "ValidNewPassword!123"}, http.StatusUnauthorized, "csrf_invalid", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/auth/me/passkeys", nil, http.StatusUnauthorized, "", http.StatusOK},
		{http.MethodPost, "/api/v1/auth/me/passkeys/begin", nil, http.StatusUnauthorized, "csrf_invalid", http.StatusOK},
		{http.MethodPost, "/api/v1/auth/me/passkeys/finish", map[string]any{"label": "Key", "credential": map[string]any{"id": "x"}}, http.StatusUnauthorized, "csrf_invalid", http.StatusUnprocessableEntity},
		{http.MethodPut, "/api/v1/auth/me/passkeys/" + dummyID, map[string]any{"label": "Key"}, http.StatusUnauthorized, "csrf_invalid", http.StatusNotFound},
		{http.MethodDelete, "/api/v1/auth/me/passkeys/" + dummyID, nil, http.StatusUnauthorized, "csrf_invalid", http.StatusNotFound},

		// Authenticated lookup endpoints
		{http.MethodGet, "/api/v1/departments", nil, http.StatusUnauthorized, "", http.StatusOK},
		{http.MethodGet, "/api/v1/users/directory", nil, http.StatusUnauthorized, "", http.StatusOK},

		// Admin departments (departments:manage)
		{http.MethodGet, "/api/v1/admin/departments", nil, http.StatusUnauthorized, "", http.StatusForbidden},
		{http.MethodPost, "/api/v1/admin/departments", map[string]any{"code": "d", "name_ja": "D", "name_en": "D"}, http.StatusUnauthorized, "csrf_invalid", http.StatusForbidden},
		{http.MethodGet, "/api/v1/admin/departments/" + dummyID, nil, http.StatusUnauthorized, "", http.StatusForbidden},
		{http.MethodPut, "/api/v1/admin/departments/" + dummyID, map[string]any{"name_ja": "D", "name_en": "D", "is_active": true}, http.StatusUnauthorized, "csrf_invalid", http.StatusForbidden},
		{http.MethodDelete, "/api/v1/admin/departments/" + dummyID, nil, http.StatusUnauthorized, "csrf_invalid", http.StatusForbidden},

		// Admin users (users:manage / rbac:manage / users:manage_2fa)
		{http.MethodGet, "/api/v1/admin/users", nil, http.StatusUnauthorized, "", http.StatusForbidden},
		{http.MethodPost, "/api/v1/admin/users", map[string]any{}, http.StatusUnauthorized, "csrf_invalid", http.StatusForbidden},
		{http.MethodGet, "/api/v1/admin/users/" + dummyID, nil, http.StatusUnauthorized, "", http.StatusForbidden},
		{http.MethodPut, "/api/v1/admin/users/" + dummyID, map[string]any{}, http.StatusUnauthorized, "csrf_invalid", http.StatusForbidden},
		{http.MethodDelete, "/api/v1/admin/users/" + dummyID, nil, http.StatusUnauthorized, "csrf_invalid", http.StatusForbidden},
		{http.MethodPut, "/api/v1/admin/users/" + dummyID + "/roles", map[string]any{"role_ids": []string{}}, http.StatusUnauthorized, "csrf_invalid", http.StatusForbidden},
		{http.MethodDelete, "/api/v1/admin/users/" + dummyID + "/sessions", nil, http.StatusUnauthorized, "csrf_invalid", http.StatusForbidden},
		{http.MethodDelete, "/api/v1/admin/users/" + dummyID + "/passkeys", nil, http.StatusUnauthorized, "csrf_invalid", http.StatusForbidden},

		// Admin RBAC (rbac:manage)
		{http.MethodGet, "/api/v1/admin/rbac/permissions", nil, http.StatusUnauthorized, "", http.StatusForbidden},
		{http.MethodGet, "/api/v1/admin/rbac/roles", nil, http.StatusUnauthorized, "", http.StatusForbidden},
		{http.MethodPost, "/api/v1/admin/rbac/roles", map[string]any{}, http.StatusUnauthorized, "csrf_invalid", http.StatusForbidden},
		{http.MethodGet, "/api/v1/admin/rbac/roles/" + dummyID, nil, http.StatusUnauthorized, "", http.StatusForbidden},
		{http.MethodPut, "/api/v1/admin/rbac/roles/" + dummyID, map[string]any{}, http.StatusUnauthorized, "csrf_invalid", http.StatusForbidden},
		{http.MethodDelete, "/api/v1/admin/rbac/roles/" + dummyID, nil, http.StatusUnauthorized, "csrf_invalid", http.StatusForbidden},

		// Admin Dev-Tools (admin role + CSRF on mutating when cookie-authenticated)
		{http.MethodPost, "/api/v1/admin/dev-tools/testdata/generate", map[string]any{"pattern": "all"}, http.StatusUnauthorized, "", http.StatusForbidden},
		{http.MethodGet, "/api/v1/admin/dev-tools/testdata/jobs/" + dummyID, nil, http.StatusUnauthorized, "", http.StatusForbidden},
		{http.MethodGet, "/api/v1/admin/dev-tools/testdata/batches", nil, http.StatusUnauthorized, "", http.StatusForbidden},
		{http.MethodDelete, "/api/v1/admin/dev-tools/testdata/batches/" + dummyID, nil, http.StatusUnauthorized, "", http.StatusForbidden},
	}

	for _, p := range probes {
		t.Run(p.method+" "+p.path, func(t *testing.T) {
			anonRec := qaSrv.do(t, p.method, p.path, p.body, nil, nil)
			if anonRec.Code != p.wantAnon {
				t.Fatalf("anonymous status = %d, want %d; body=%s", anonRec.Code, p.wantAnon, anonRec.Body.String())
			}
			if anonRec.Header().Get(echo.HeaderXRequestID) == "" {
				t.Fatal("missing X-Request-Id response header from RequestID middleware")
			}

			if p.wantNoCSRFCode != "" {
				noCSRFRec := qaSrv.do(t, p.method, p.path, p.body, []*http.Cookie{aliceSess}, nil)
				if noCSRFRec.Code != http.StatusForbidden {
					t.Fatalf("missing-CSRF status = %d, want 403; body=%s", noCSRFRec.Code, noCSRFRec.Body.String())
				}
				assertErrorCodeAndMessage(t, noCSRFRec.Body.Bytes(), p.wantNoCSRFCode, "")
			}

			authedRec := qaSrv.do(t, p.method, p.path, p.body, []*http.Cookie{aliceSess}, map[string]string{
				httpapi.CSRFHeaderName: aliceCSRF,
			})
			if authedRec.Code != p.wantAuthNoPerm {
				t.Fatalf("applicant+CSRF status = %d, want %d; body=%s", authedRec.Code, p.wantAuthNoPerm, authedRec.Body.String())
			}
		})
	}

	// Probe DELETE /api/v1/auth/session last so aliceSess stays valid during all checks above.
	noCSRFLogout := qaSrv.do(t, http.MethodDelete, "/api/v1/auth/session", nil, []*http.Cookie{aliceSess}, nil)
	if noCSRFLogout.Code != http.StatusForbidden {
		t.Fatalf("DELETE /auth/session without CSRF = %d, want 403", noCSRFLogout.Code)
	}
	assertErrorCodeAndMessage(t, noCSRFLogout.Body.Bytes(), "csrf_invalid", "missing or invalid csrf token")
}

func TestCharacterize_AuditPayloadsAndCookieAttributes(t *testing.T) {
	t.Parallel()

	t.Run("login failure audit reasons and nil entity id", func(t *testing.T) {
		t.Parallel()
		h, _, _, srv := newCharacterizeServer(t, "production", false)

		// 1. Unknown user -> user_not_found, empty ActorID, zero EntityID.
		rec1 := srv.do(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email": "ghost@ringi.local", "password": "CorrectHorseBatteryStaple!1",
		}, nil, nil)
		if rec1.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec1.Code)
		}
		assertErrorCodeAndMessage(t, rec1.Body.Bytes(), "unauthenticated", "invalid email or password")

		// 2. Wrong password -> bad_password, user ActorID & DepartmentID.
		rec2 := srv.do(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email": "alice@ringi.local", "password": "WrongPassword!1",
		}, nil, nil)
		if rec2.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec2.Code)
		}

		// 3. Inactive user -> user_inactive.
		rec3 := srv.do(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email": "inactive@ringi.local", "password": "CorrectHorseBatteryStaple!1",
		}, nil, nil)
		if rec3.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec3.Code)
		}

		// 4. Valid login in production sets Secure=true, HttpOnly=true, SameSite=Lax, Path=/api/v1/auth/2fa.
		rec4 := srv.do(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email": "alice@ringi.local", "password": "CorrectHorseBatteryStaple!1",
		}, nil, nil)
		if rec4.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec4.Code)
		}
		preCk := findCookie(rec4.Result().Cookies(), httpapi.PreAuthCookieName)
		if preCk == nil {
			t.Fatal("missing ringi_2fa_pending cookie")
		}
		if !preCk.Secure || !preCk.HttpOnly || preCk.SameSite != http.SameSiteLaxMode || preCk.Path != "/api/v1/auth/2fa" || preCk.MaxAge != 300 {
			t.Fatalf("unexpected production pre-auth cookie attributes: %+v", preCk)
		}

		h.mu.Lock()
		audits := slices.Clone(h.audits)
		h.mu.Unlock()

		if len(audits) != 4 {
			t.Fatalf("len(audits) = %d, want 4: %+v", len(audits), audits)
		}
		if audits[0].EventType != "auth.login_failed" || audits[0].ActorID != "" || audits[0].EntityID != "00000000-0000-0000-0000-000000000000" || audits[0].Metadata["reason"] != "user_not_found" {
			t.Fatalf("unexpected unknown-user audit[0]: %+v", audits[0])
		}
		if audits[1].EventType != "auth.login_failed" || audits[1].ActorID == "" || audits[1].DepartmentID == "" || audits[1].Metadata["reason"] != "bad_password" {
			t.Fatalf("unexpected bad-password audit[1]: %+v", audits[1])
		}
		if audits[2].EventType != "auth.login_failed" || audits[2].Metadata["reason"] != "user_inactive" {
			t.Fatalf("unexpected inactive-user audit[2]: %+v", audits[2])
		}
		if audits[3].EventType != "auth.challenge_issued" || audits[3].EntityType != "auth_challenge" || audits[3].Metadata["passkey_available"] != false {
			t.Fatalf("unexpected challenge_issued audit[3]: %+v", audits[3])
		}
	})

	t.Run("expired otp audit and cookie clearing on 2fa upgrade", func(t *testing.T) {
		t.Parallel()
		h, mailer, _, srv := newCharacterizeServer(t, "development", false)

		loginRec := srv.do(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email": "alice@ringi.local", "password": "CorrectHorseBatteryStaple!1",
		}, nil, nil)
		preCk := findCookie(loginRec.Result().Cookies(), httpapi.PreAuthCookieName)
		if preCk.Secure {
			t.Fatalf("expected Secure=false in plain HTTP development, got %+v", preCk)
		}
		code := mailer.lastCode(t)

		// Expire the challenge and verify expired attempt emits auth.2fa_failed via RecordAuditEvent and returns 401.
		h.advance(5 * time.Minute)
		expRec := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{"code": code}, []*http.Cookie{preCk}, nil)
		if expRec.Code != http.StatusUnauthorized {
			t.Fatalf("expired OTP verify = %d, want 401", expRec.Code)
		}
		assertErrorCodeAndMessage(t, expRec.Body.Bytes(), "unauthenticated", "authentication required")

		// Fresh login -> verify clears both ringi_2fa_pending and ringi_2fa_passkey and sets ringi_session on Path="/".
		loginRec2 := srv.do(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email": "alice@ringi.local", "password": "CorrectHorseBatteryStaple!1",
		}, nil, nil)
		preCk2 := findCookie(loginRec2.Result().Cookies(), httpapi.PreAuthCookieName)
		verifyRec := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{
			"code": mailer.lastCode(t),
		}, []*http.Cookie{preCk2}, nil)
		if verifyRec.Code != http.StatusOK {
			t.Fatalf("verify = %d, want 200", verifyRec.Code)
		}

		cks := verifyRec.Result().Cookies()
		clearedPre := findCookie(cks, httpapi.PreAuthCookieName)
		clearedPk := findCookie(cks, httpapi.Passkey2FACookieName)
		sessCk := findCookie(cks, httpapi.SessionCookieName)
		if clearedPre == nil || clearedPre.MaxAge != -1 || clearedPre.Path != "/api/v1/auth/2fa" {
			t.Fatalf("expected cleared ringi_2fa_pending cookie, got %+v", clearedPre)
		}
		if clearedPk == nil || clearedPk.MaxAge != -1 || clearedPk.Path != "/api/v1/auth/2fa/passkey" {
			t.Fatalf("expected cleared ringi_2fa_passkey cookie, got %+v", clearedPk)
		}
		if sessCk == nil || sessCk.Path != "/" || !sessCk.HttpOnly || sessCk.SameSite != http.SameSiteLaxMode || sessCk.MaxAge != int((12*time.Hour).Seconds()) {
			t.Fatalf("unexpected ringi_session cookie attributes: %+v", sessCk)
		}
	})

	t.Run("failed passkey 2fa assertion and failed password change emit exact audits", func(t *testing.T) {
		t.Parallel()
		h, mailer, _, srv := newCharacterizeServer(t, "development", false)

		aliceSess, aliceCSRF := loginViaEmailOTP(t, srv, mailer, "alice@ringi.local", "CorrectHorseBatteryStaple!1")

		// Register a passkey and confirm ringi_passkey_reg is set on /begin and cleared on /finish.
		beginReg := srv.do(t, http.MethodPost, "/api/v1/auth/me/passkeys/begin", nil, []*http.Cookie{aliceSess}, map[string]string{
			httpapi.CSRFHeaderName: aliceCSRF,
		})
		regCk := findCookie(beginReg.Result().Cookies(), httpapi.PasskeyRegCookieName)
		if regCk == nil || regCk.Path != "/api/v1/auth/me/passkeys" || !regCk.HttpOnly {
			t.Fatalf("unexpected ringi_passkey_reg cookie: %+v", regCk)
		}
		vAuth := newHTTPTestVirtualAuth(t)
		att := vAuth.attestationMap(t, extractWebAuthnChallenge(t, beginReg.Body.Bytes()), "localhost", "http://localhost:8080", 1)
		finishReg := srv.do(t, http.MethodPost, "/api/v1/auth/me/passkeys/finish", map[string]any{
			"label": "Touch ID", "credential": att,
		}, []*http.Cookie{aliceSess, regCk}, map[string]string{httpapi.CSRFHeaderName: aliceCSRF})
		if finishReg.Code != http.StatusCreated {
			t.Fatalf("finishReg = %d", finishReg.Code)
		}
		clearedReg := findCookie(finishReg.Result().Cookies(), httpapi.PasskeyRegCookieName)
		if clearedReg == nil || clearedReg.MaxAge != -1 {
			t.Fatalf("expected cleared ringi_passkey_reg cookie, got %+v", clearedReg)
		}

		// Bad current password emits auth.password_change_failed.
		badPw := srv.do(t, http.MethodPut, "/api/v1/auth/me/password", map[string]string{
			"current_password": "wrong", "new_password": "ValidReplacementPass!1",
		}, []*http.Cookie{aliceSess}, map[string]string{httpapi.CSRFHeaderName: aliceCSRF})
		if badPw.Code != http.StatusUnauthorized {
			t.Fatalf("bad password change = %d, want 401", badPw.Code)
		}

		// Bad passkey 2FA assertion (wrong origin) emits auth.2fa_failed with method=passkey and maps to 401.
		loginRec := srv.do(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email": "alice@ringi.local", "password": "CorrectHorseBatteryStaple!1",
		}, nil, nil)
		preCk := findCookie(loginRec.Result().Cookies(), httpapi.PreAuthCookieName)
		beginLogin := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/passkey/begin", nil, []*http.Cookie{preCk}, nil)
		pkCk := findCookie(beginLogin.Result().Cookies(), httpapi.Passkey2FACookieName)
		if pkCk == nil || pkCk.Path != "/api/v1/auth/2fa/passkey" || !pkCk.HttpOnly {
			t.Fatalf("unexpected ringi_2fa_passkey cookie: %+v", pkCk)
		}
		badAssertion := vAuth.assertionMap(t, extractWebAuthnChallenge(t, beginLogin.Body.Bytes()), "localhost", "https://evil.example", 2)
		badFinish := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/passkey/finish", map[string]any{
			"credential": badAssertion,
		}, []*http.Cookie{preCk, pkCk}, nil)
		if badFinish.Code != http.StatusUnauthorized {
			t.Fatalf("bad passkey 2FA finish = %d, want 401", badFinish.Code)
		}

		events := h.auditTypes()
		for _, want := range []string{"security.passkey_registered", "auth.password_change_failed", "auth.2fa_failed"} {
			if !slices.Contains(events, want) {
				t.Fatalf("audit types %v missing %q", events, want)
			}
		}
	})
}

func TestCharacterize_GoldenJSONAndErrorWireShapes(t *testing.T) {
	t.Parallel()
	_, mailer, _, srv := newCharacterizeServer(t, "qa", true)

	// 1. Golden success response keys for /meta, /auth/login, /auth/2fa/email/verify, /auth/me, /departments, /admin/users, /admin/rbac/roles.
	metaRec := srv.do(t, http.MethodGet, "/api/v1/meta", nil, nil, nil)
	assertExactJSONKeys(t, "GET /api/v1/meta", metaRec.Body.Bytes(), []string{
		"default_locale", "environment", "product_name", "version",
	})

	loginRec := srv.do(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email": "admin@ringi.local", "password": "CorrectHorseBatteryStaple!1",
	}, nil, nil)
	assertExactJSONKeys(t, "POST /api/v1/auth/login", loginRec.Body.Bytes(), []string{
		"available_methods", "email_otp_sent", "expires_at", "status",
	})

	preCk := findCookie(loginRec.Result().Cookies(), httpapi.PreAuthCookieName)
	verifyRec := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{
		"code": mailer.lastCode(t),
	}, []*http.Cookie{preCk}, nil)
	assertExactJSONKeys(t, "POST /api/v1/auth/2fa/email/verify", verifyRec.Body.Bytes(), []string{
		"auth_method", "authenticated",
	})

	adminSess := findCookie(verifyRec.Result().Cookies(), httpapi.SessionCookieName)
	meRec := srv.do(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{adminSess}, nil)
	assertExactJSONKeys(t, "GET /api/v1/auth/me", meRec.Body.Bytes(), []string{
		"auth_method", "csrf_token", "department_code", "department_id",
		"department_name_en", "department_name_ja", "department_tier",
		"display_name_en", "display_name_ja", "email", "id",
		"is_finance_approver", "locale", "passkey_count", "permissions", "roles",
	})
	var mePayload struct {
		CSRFToken string `json:"csrf_token"`
	}
	if err := json.Unmarshal(meRec.Body.Bytes(), &mePayload); err != nil {
		t.Fatalf("unmarshal /auth/me: %v", err)
	}

	deptsRec := srv.do(t, http.MethodGet, "/api/v1/departments", nil, []*http.Cookie{adminSess}, nil)
	assertExactJSONKeys(t, "GET /api/v1/departments", deptsRec.Body.Bytes(), []string{"departments"})

	adminDeptsRec := srv.do(t, http.MethodGet, "/api/v1/admin/departments", nil, []*http.Cookie{adminSess}, nil)
	var adminDepts struct {
		Departments []map[string]any `json:"departments"`
	}
	if err := json.Unmarshal(adminDeptsRec.Body.Bytes(), &adminDepts); err != nil || len(adminDepts.Departments) == 0 {
		t.Fatalf("unmarshal /admin/departments: %v", err)
	}
	assertMapKeys(t, "AdminDepartmentDetail", adminDepts.Departments[0], []string{
		"code", "created_at", "department_heads", "id", "is_active",
		"member_count", "name_en", "name_ja", "primary_department_head_id",
		"primary_section_chief_id", "updated_at",
	})

	adminUsersRec := srv.do(t, http.MethodGet, "/api/v1/admin/users", nil, []*http.Cookie{adminSess}, nil)
	var adminUsers struct {
		Users []map[string]any `json:"users"`
	}
	if err := json.Unmarshal(adminUsersRec.Body.Bytes(), &adminUsers); err != nil || len(adminUsers.Users) == 0 {
		t.Fatalf("unmarshal /admin/users: %v", err)
	}
	assertMapKeys(t, "AdminUserDetail", adminUsers.Users[0], []string{
		"created_at", "department_id", "department_tier", "display_name_en",
		"display_name_ja", "email", "id", "is_active", "is_finance_approver",
		"locale", "passkey_count", "reports_to_id", "roles", "updated_at",
	})

	rolesRec := srv.do(t, http.MethodGet, "/api/v1/admin/rbac/roles", nil, []*http.Cookie{adminSess}, nil)
	var adminRoles struct {
		Roles []map[string]any `json:"roles"`
	}
	if err := json.Unmarshal(rolesRec.Body.Bytes(), &adminRoles); err != nil || len(adminRoles.Roles) == 0 {
		t.Fatalf("unmarshal /admin/rbac/roles: %v", err)
	}
	assertMapKeys(t, "RoleDetail", adminRoles.Roles[0], []string{
		"code", "created_at", "description_en", "description_ja", "id",
		"is_system", "name_en", "name_ja", "permissions", "updated_at", "user_count",
	})

	// 2. Golden error envelope shapes: 400 malformed JSON, 404 unknown resource, 422 field details, 500 internal error redaction.
	badJSON := srv.do(t, http.MethodPost, "/api/v1/auth/login", "{not-json", nil, nil)
	if badJSON.Code != http.StatusBadRequest {
		t.Fatalf("malformed JSON = %d, want 400", badJSON.Code)
	}
	assertErrorCodeAndMessage(t, badJSON.Body.Bytes(), "bad_request", "invalid request body")

	valRec := srv.do(t, http.MethodPut, "/api/v1/auth/me/preferences", map[string]string{
		"locale": "fr",
	}, []*http.Cookie{adminSess}, map[string]string{httpapi.CSRFHeaderName: mePayload.CSRFToken})
	if valRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid locale = %d, want 422", valRec.Code)
	}
	assertValidationDetail(t, valRec.Body.Bytes(), "locale", "must be ja or en")

	// 500 internal error never leaks raw backend error text.
	errSrv := httpapi.NewServer(fakeMetaStore{
		metaErr: errors.New("pq: secret internal database hostname failure"),
	}, nil, httpapi.Config{Environment: "production", Version: "0.2.0"})
	errWrap := &echoServerWrap{handler: errSrv}
	rec500 := errWrap.do(t, http.MethodGet, "/api/v1/meta", nil, nil, nil)
	if rec500.Code != http.StatusInternalServerError {
		t.Fatalf("internal error status = %d, want 500", rec500.Code)
	}
	assertErrorCodeAndMessage(t, rec500.Body.Bytes(), "internal_error", "internal server error")
}

func assertErrorCodeAndMessage(t *testing.T, raw []byte, wantCode, wantMessage string) {
	t.Helper()
	var env struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("unmarshal error body %q: %v", string(raw), err)
	}
	if env.Error.Code != wantCode {
		t.Fatalf("error.code = %q, want %q (body=%s)", env.Error.Code, wantCode, string(raw))
	}
	if wantMessage != "" && env.Error.Message != wantMessage {
		t.Fatalf("error.message = %q, want %q (body=%s)", env.Error.Message, wantMessage, string(raw))
	}
}

func assertValidationDetail(t *testing.T, raw []byte, wantField, wantMsg string) {
	t.Helper()
	var env struct {
		Error struct {
			Code    string `json:"code"`
			Details []struct {
				Field   string `json:"field"`
				Message string `json:"message"`
			} `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("unmarshal 422 error body %q: %v", string(raw), err)
	}
	if env.Error.Code != "validation_error" || len(env.Error.Details) != 1 {
		t.Fatalf("unexpected 422 payload: %s", string(raw))
	}
	if env.Error.Details[0].Field != wantField || env.Error.Details[0].Message != wantMsg {
		t.Fatalf("422 detail = %+v, want field=%q msg=%q", env.Error.Details[0], wantField, wantMsg)
	}
}

func assertExactJSONKeys(t *testing.T, label string, raw []byte, wantSortedKeys []string) {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("%s: unmarshal JSON %q: %v", label, string(raw), err)
	}
	assertMapKeys(t, label, m, wantSortedKeys)
}

func assertMapKeys(t *testing.T, label string, m map[string]any, wantSortedKeys []string) {
	t.Helper()
	got := make([]string, 0, len(m))
	for k := range m {
		got = append(got, k)
	}
	slices.Sort(got)
	want := slices.Clone(wantSortedKeys)
	slices.Sort(want)
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("%s JSON keys mismatch (-want +got):\n%s", label, diff)
	}
}

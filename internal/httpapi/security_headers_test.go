package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
)

func TestSecurityHeadersMiddleware(t *testing.T) {
	t.Parallel()

	srv := httpapi.NewServer(fakeMetaStore{}, testSPAFS(t), httpapi.Config{
		Environment: "development",
		Version:     "test",
	})

	tests := []struct {
		name           string
		path           string
		forwardedProto string
		wantStatus     int
		wantNoStore    bool
		wantHSTS       bool
	}{
		{name: "healthz", path: "/healthz", wantStatus: http.StatusOK, wantNoStore: false, wantHSTS: false},
		{name: "meta api", path: "/api/v1/meta", wantStatus: http.StatusOK, wantNoStore: true, wantHSTS: false},
		{name: "unknown api 404", path: "/api/v1/does-not-exist", wantStatus: http.StatusNotFound, wantNoStore: true, wantHSTS: false},
		{name: "spa fallback", path: "/pending", wantStatus: http.StatusOK, wantNoStore: false, wantHSTS: false},
		{name: "https proxy triggers HSTS", path: "/api/v1/meta", forwardedProto: "https", wantStatus: http.StatusOK, wantNoStore: true, wantHSTS: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			if tc.forwardedProto != "" {
				req.Header.Set("X-Forwarded-Proto", tc.forwardedProto)
			}
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			for header, want := range map[string]string{
				"X-Content-Type-Options":     "nosniff",
				"Referrer-Policy":            "strict-origin-when-cross-origin",
				"X-Frame-Options":            "DENY",
				"Cross-Origin-Opener-Policy": "same-origin",
				"Permissions-Policy":         httpapi.DefaultPermissionsPolicy,
				"Content-Security-Policy":    httpapi.DefaultContentSecurityPolicy,
			} {
				if got := rec.Header().Get(header); got != want {
					t.Errorf("%s = %q, want %q", header, got, want)
				}
			}

			csp := rec.Header().Get("Content-Security-Policy")
			if strings.Contains(csp, "'unsafe-inline'") || strings.Contains(csp, "'unsafe-eval'") {
				t.Errorf("CSP must not permit unsafe-inline or unsafe-eval: %q", csp)
			}

			gotCC := rec.Header().Get("Cache-Control")
			if tc.wantNoStore && gotCC != "no-store" {
				t.Errorf("Cache-Control on %s = %q, want %q", tc.path, gotCC, "no-store")
			}
			if !tc.wantNoStore && gotCC == "no-store" {
				t.Errorf("Cache-Control on non-API path %s unexpectedly set to no-store", tc.path)
			}

			gotHSTS := rec.Header().Get("Strict-Transport-Security")
			if tc.wantHSTS && gotHSTS != httpapi.DefaultHSTSHeaderValue {
				t.Errorf("Strict-Transport-Security = %q, want %q", gotHSTS, httpapi.DefaultHSTSHeaderValue)
			}
			if !tc.wantHSTS && gotHSTS != "" {
				t.Errorf("Strict-Transport-Security on plain HTTP dev = %q, want empty", gotHSTS)
			}
		})
	}

	t.Run("production always emits HSTS", func(t *testing.T) {
		t.Parallel()
		prodSrv := httpapi.NewServer(fakeMetaStore{}, testSPAFS(t), httpapi.Config{
			Environment: "production",
			Version:     "1.0.0",
		})
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		rec := httptest.NewRecorder()
		prodSrv.ServeHTTP(rec, req)
		if got := rec.Header().Get("Strict-Transport-Security"); got != httpapi.DefaultHSTSHeaderValue {
			t.Fatalf("production Strict-Transport-Security = %q, want %q", got, httpapi.DefaultHSTSHeaderValue)
		}
	})
}

func materializeRoutePath(echoPath string) string {
	const sampleUUID = "00000000-0000-4000-8000-000000000099"
	parts := strings.Split(echoPath, "/")
	for i, p := range parts {
		if strings.HasPrefix(p, ":") {
			parts[i] = sampleUUID
		}
	}
	return strings.Join(parts, "/")
}

func allKnownPermissions() []org.Permission {
	return org.AllPermissions()
}

func TestRouteTable_ExhaustiveSecurityAudit(t *testing.T) {
	t.Parallel()

	const validCSRF = "exhaustive-route-audit-csrf-token"
	verifier := &stubSessionVerifier{
		principals: map[string]auth.Principal{
			"rses_superadmin": {
				UserID:        "00000000-0000-4000-8000-000000000001",
				SessionID:     "00000000-0000-4000-8000-000000000002",
				CSRFTokenHash: auth.HashCSRFToken(validCSRF),
				AuthMethod:    auth.MethodEmailOTP,
				Roles:         []string{org.RoleCodeAdmin, "approver", "applicant", "auditor", "workflow_admin"},
				Permissions:   allKnownPermissions(),
			},
		},
	}

	srv := httpapi.NewServer(fakeMetaStore{}, testSPAFS(t), httpapi.Config{
		Environment:     "qa",
		Version:         "test",
		TestdataEnabled: true,
		DevTools:        &fakeDevToolsService{},
		SessionVerifier: verifier,
		Handler:         httpapi.NewHandler(validHandlerDeps(t)),
	})

	nonV1Allowed := map[string]bool{
		"GET /healthz":          true,
		"GET /readyz":           true,
		"GET /api/openapi.yaml": true,
		"GET /*":                true,
	}
	publicOrPreAuthV1 := map[string]bool{
		"GET /api/v1/meta":                     true,
		"POST /api/v1/auth/login":              true,
		"POST /api/v1/auth/2fa/email/verify":   true,
		"POST /api/v1/auth/2fa/email/resend":   true,
		"POST /api/v1/auth/2fa/passkey/begin":  true,
		"POST /api/v1/auth/2fa/passkey/finish": true,
	}

	authedCount := 0
	mutatingAuthedCount := 0

	for _, r := range srv.Router().Routes() {
		if r.Method == "echo_route_not_found" || r.Path == "/api" || r.Path == "/api/*" {
			continue
		}
		routeKey := r.Method + " " + r.Path
		if !strings.HasPrefix(r.Path, "/api/v1/") {
			if !nonV1Allowed[routeKey] {
				t.Fatalf("unexpected non-/api/v1 route registered without security classification: %s", routeKey)
			}
			continue
		}
		if publicOrPreAuthV1[routeKey] {
			continue
		}

		authedCount++
		isMutating := r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch || r.Method == http.MethodDelete
		if isMutating {
			mutatingAuthedCount++
		}
		targetPath := materializeRoutePath(r.Path)

		t.Run(routeKey, func(t *testing.T) {
			t.Parallel()

			// 1. Unauthenticated caller -> 401 + security headers + Cache-Control: no-store.
			unauthReq := httptest.NewRequest(r.Method, targetPath, strings.NewReader(`{}`))
			unauthReq.Header.Set("Content-Type", "application/json")
			unauthRec := httptest.NewRecorder()
			srv.ServeHTTP(unauthRec, unauthReq)
			if unauthRec.Code != http.StatusUnauthorized {
				t.Fatalf("unauthenticated %s = %d, want 401; body=%s", routeKey, unauthRec.Code, unauthRec.Body.String())
			}
			if got := unauthRec.Header().Get("Content-Security-Policy"); got != httpapi.DefaultContentSecurityPolicy {
				t.Fatalf("missing CSP on 401 for %s: %q", routeKey, got)
			}
			if got := unauthRec.Header().Get("Cache-Control"); got != "no-store" {
				t.Fatalf("missing Cache-Control: no-store on %s: %q", routeKey, got)
			}

			// 2. Pre-auth 2fa_pending / ceremony cookies ONLY -> must NEVER authenticate any privileged route (401).
			preAuthReq := httptest.NewRequest(r.Method, targetPath, strings.NewReader(`{}`))
			preAuthReq.Header.Set("Content-Type", "application/json")
			preAuthReq.AddCookie(&http.Cookie{Name: httpapi.PreAuthCookieName, Value: "rpre_pending_token"})     //nolint:gosec // G124: synthetic inbound test cookie.
			preAuthReq.AddCookie(&http.Cookie{Name: httpapi.Passkey2FACookieName, Value: "rpky_ceremony_token"}) //nolint:gosec // G124: synthetic inbound test cookie.
			preAuthReq.AddCookie(&http.Cookie{Name: httpapi.PasskeyRegCookieName, Value: "rreg_ceremony_token"}) //nolint:gosec // G124: synthetic inbound test cookie.
			preAuthRec := httptest.NewRecorder()
			srv.ServeHTTP(preAuthRec, preAuthReq)
			if preAuthRec.Code != http.StatusUnauthorized {
				t.Fatalf("2fa_pending isolation broken on %s: status = %d, want 401; body=%s", routeKey, preAuthRec.Code, preAuthRec.Body.String())
			}

			if !isMutating {
				return
			}

			// 3. Authenticated mutating route WITHOUT X-CSRF-Token -> 403 csrf_invalid.
			noCSRFReq := httptest.NewRequest(r.Method, targetPath, strings.NewReader(`{}`))
			noCSRFReq.Header.Set("Content-Type", "application/json")
			noCSRFReq.AddCookie(&http.Cookie{Name: httpapi.SessionCookieName, Value: "rses_superadmin"}) //nolint:gosec // G124: synthetic inbound test cookie.
			noCSRFRec := httptest.NewRecorder()
			srv.ServeHTTP(noCSRFRec, noCSRFReq)
			if noCSRFRec.Code != http.StatusForbidden {
				t.Fatalf("missing CSRF on %s = %d, want 403; body=%s", routeKey, noCSRFRec.Code, noCSRFRec.Body.String())
			}
			assertErrorCode(t, noCSRFRec.Body.Bytes(), "csrf_invalid")

			// 4. Authenticated mutating route WITH forged X-CSRF-Token -> 403 csrf_invalid.
			badCSRFReq := httptest.NewRequest(r.Method, targetPath, strings.NewReader(`{}`))
			badCSRFReq.Header.Set("Content-Type", "application/json")
			badCSRFReq.AddCookie(&http.Cookie{Name: httpapi.SessionCookieName, Value: "rses_superadmin"}) //nolint:gosec // G124: synthetic inbound test cookie.
			badCSRFReq.Header.Set(httpapi.CSRFHeaderName, "forged-csrf-token")
			badCSRFRec := httptest.NewRecorder()
			srv.ServeHTTP(badCSRFRec, badCSRFReq)
			if badCSRFRec.Code != http.StatusForbidden {
				t.Fatalf("forged CSRF on %s = %d, want 403; body=%s", routeKey, badCSRFRec.Code, badCSRFRec.Body.String())
			}
			assertErrorCode(t, badCSRFRec.Body.Bytes(), "csrf_invalid")
		})
	}

	// 89 total OpenAPI operations = 3 non-/api/v1 (/healthz, /readyz, /api/openapi.yaml)
	// + 6 public/pre-auth /api/v1 (GET /meta + 5 /auth/{login,2fa/*})
	// + 80 authenticated /api/v1 routes.
	if authedCount != 80 {
		t.Fatalf("expected 80 authenticated /api/v1 routes audited, got %d", authedCount)
	}
	if mutatingAuthedCount < 45 {
		t.Fatalf("expected >= 45 mutating authenticated /api/v1 routes audited, got %d", mutatingAuthedCount)
	}
}

type unknownLengthReader struct {
	r io.Reader
}

func (u unknownLengthReader) Read(p []byte) (int, error) {
	return u.r.Read(p)
}

func TestBodyLimit_EnforcesOnChunkedAndContentLengthStreams(t *testing.T) {
	t.Parallel()

	const validCSRF = "body-limit-csrf-token"
	verifier := &stubSessionVerifier{
		principals: map[string]auth.Principal{
			"rses_body": {
				UserID:        "00000000-0000-4000-8000-000000000001",
				SessionID:     "00000000-0000-4000-8000-000000000002",
				CSRFTokenHash: auth.HashCSRFToken(validCSRF),
				AuthMethod:    auth.MethodEmailOTP,
				Roles:         []string{org.RoleCodeAdmin, "applicant"},
				Permissions:   allKnownPermissions(),
			},
		},
	}

	srv := httpapi.NewServer(fakeMetaStore{}, testSPAFS(t), httpapi.Config{
		Environment:     "qa",
		Version:         "test",
		TestdataEnabled: true,
		DevTools:        &fakeDevToolsService{},
		SessionVerifier: verifier,
		Handler:         httpapi.NewHandler(validHandlerDeps(t)),
	})

	// Construct a valid-prefix >1 MiB JSON payload so JSON decoders read past the 1 MiB boundary.
	oversizedJSON := append([]byte(`{"email":"a@b.local","title":"`), bytes.Repeat([]byte("x"), (1<<20)+128)...)
	oversizedJSON = append(oversizedJSON, []byte(`"}`)...)

	targets := []struct {
		name   string
		path   string
		authed bool
	}{
		{name: "pre-auth login", path: "/api/v1/auth/login", authed: false},
		{name: "authenticated create request", path: "/api/v1/requests", authed: true},
		{name: "admin dev-tools generate", path: "/api/v1/admin/dev-tools/testdata/generate", authed: true},
	}

	for _, tgt := range targets {
		for _, mode := range []string{"known_content_length", "chunked_unknown_length"} {
			t.Run(tgt.name+"_"+mode, func(t *testing.T) {
				t.Parallel()
				var body io.Reader = bytes.NewReader(oversizedJSON)
				if mode == "chunked_unknown_length" {
					// Wrapping in a custom io.Reader leaves req.ContentLength == -1 (chunked stream).
					body = unknownLengthReader{r: bytes.NewReader(oversizedJSON)}
				}
				req := httptest.NewRequest(http.MethodPost, tgt.path, body)
				req.Header.Set("Content-Type", "application/json")
				if tgt.authed {
					req.AddCookie(&http.Cookie{Name: httpapi.SessionCookieName, Value: "rses_body"}) //nolint:gosec // G124: synthetic inbound test cookie.
					req.Header.Set(httpapi.CSRFHeaderName, validCSRF)
				}
				rec := httptest.NewRecorder()
				srv.ServeHTTP(rec, req)

				if rec.Code != http.StatusRequestEntityTooLarge {
					t.Fatalf("%s (%s) status = %d, want 413; body=%s", tgt.path, mode, rec.Code, rec.Body.String())
				}
				assertErrorCode(t, rec.Body.Bytes(), "payload_too_large")
			})
		}
	}
}

func assertErrorCode(t *testing.T, raw []byte, wantCode string) {
	t.Helper()
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("unmarshal error body %q: %v", string(raw), err)
	}
	if body.Error.Code != wantCode {
		t.Fatalf("error.code = %q, want %q (body=%s)", body.Error.Code, wantCode, string(raw))
	}
}

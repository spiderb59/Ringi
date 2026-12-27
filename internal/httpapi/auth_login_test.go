package httpapi_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
)

func TestAuthFlow_HappyPathLoginEmailOTPMePreferencesAndLogout(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	sessTok := "rses_alicevalidtoken"
	csrfTok := "csrf-alice-token-123"

	verifier := &stubSessionVerifier{
		principals: map[string]auth.Principal{},
	}
	srv := newHandlerTestServer(t, verifier, httpapi.NewHandler(httpapi.HandlerDeps{
		Login: &stubLoginFlow{
			fn: func(_ context.Context, email, _ string) (auth.LoginResult, error) {
				if email != "alice@ringi.local" {
					return auth.LoginResult{}, auth.ErrInvalidCredentials
				}
				//nolint:gosec // G101: synthetic test token.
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
					UserID:        "u-alice",
					SessionID:     "s-alice",
					CSRFTokenHash: auth.HashCSRFToken(csrfTok),
					AuthMethod:    auth.MethodEmailOTP,
					Roles:         []string{"applicant"},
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
	}))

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

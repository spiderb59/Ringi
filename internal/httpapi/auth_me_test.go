package httpapi_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/httpapi"
)

func TestPasswordChangeOTPResendSecureCookiesAndPasskeyFallback(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	csrf1 := "csrf-sess-1"
	verifier := &stubSessionVerifier{
		principals: map[string]auth.Principal{
			"rses_1": {UserID: "u-alice", SessionID: "s-1", CSRFTokenHash: auth.HashCSRFToken(csrf1), AuthMethod: auth.MethodEmailOTP},
			"rses_2": {UserID: "u-alice", SessionID: "s-2", CSRFTokenHash: auth.HashCSRFToken("csrf-2"), AuthMethod: auth.MethodEmailOTP},
		},
	}

	srv := newHandlerTestServer(t, verifier, httpapi.NewHandler(httpapi.HandlerDeps{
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
				//nolint:gosec // G101: synthetic test token.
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
				//nolint:gosec // G101: synthetic test token.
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
				//nolint:gosec // G101: synthetic test token.
				return auth.SessionIssued{
					Token:      "rses_fallback_ok",
					ExpiresAt:  now.Add(12 * time.Hour),
					IssuedAt:   now,
					AuthMethod: auth.MethodEmailOTP,
				}, nil
			},
		},
	}))

	sess1 := &http.Cookie{Name: httpapi.SessionCookieName, Value: "rses_1"} //nolint:gosec // G124: synthetic inbound request cookie in unit test.
	sess2 := &http.Cookie{Name: httpapi.SessionCookieName, Value: "rses_2"} //nolint:gosec // G124: synthetic inbound request cookie in unit test.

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

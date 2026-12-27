package httpapi_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/httpapi"
)

func TestPreAuthIsolation_NonEnumerationAndOTPLockout(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	attempts := 0
	srv := newHandlerTestServer(t, &stubSessionVerifier{}, httpapi.NewHandler(httpapi.HandlerDeps{
		Login: &stubLoginFlow{
			fn: func(_ context.Context, email, password string) (auth.LoginResult, error) {
				if email == "admin@ringi.local" && password == "CorrectHorseBatteryStaple!1" {
					//nolint:gosec // G101: synthetic test token.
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
	}))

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
	spoofedSessionCk := &http.Cookie{Name: httpapi.SessionCookieName, Value: preCk.Value} //nolint:gosec // G124: intentionally spoofed client cookie for negative test.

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

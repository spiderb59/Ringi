package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
)

func TestService_AuthenticateSessionAndChangePassword(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	pwHash, err := auth.HashPasswordWithParams("CorrectHorseBatteryStaple!1", fastTestArgon)
	if err != nil {
		t.Fatalf("HashPasswordWithParams: %v", err)
	}

	sessions := &stubSessionStore{
		active:   map[string]bool{"u-1": true},
		touchErr: errors.New("transient touch write contention"),
	}
	sess, rawTok, err := auth.NewSession("s-1", "u-1", auth.MethodEmailOTP, "UA", "127.0.0.1", func() time.Time { return now }, time.Hour)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	sessions.sessions = map[string]auth.Session{"s-1": sess}

	accounts := &stubAccountStore{
		profiles: map[string]auth.AuthenticatedProfile{
			"u-1": {
				ID:           "u-1",
				Email:        "u1@ringi.local",
				DepartmentID: "d-1",
				IsActive:     true,
				Roles:        []string{"admin"},
				Permissions:  []org.Permission{org.PermUsersManage},
			},
		},
	}
	audits := &stubAuditRecorder{}
	svc, err := auth.NewService(auth.ServiceConfig{
		Audit:       audits,
		LoginUsers:  &stubLoginUserStore{users: map[string]auth.UserRecord{"u1@ringi.local": {ID: "u-1", Email: "u1@ringi.local", PasswordHash: pwHash, IsActive: true}}},
		OTPAttempts: &stubOTPStore{},
		Throttles:   stubThrottleStore{},
		Sessions:    sessions,
		Accounts:    accounts,
		Clock:       func() time.Time { return now },
		HashPassword: func(pw string) (string, error) {
			return auth.HashPasswordWithParams(pw, fastTestArgon)
		},
	})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	// Pre-auth token rejected when presented to AuthenticateSession.
	if _, err := svc.AuthenticateSession(context.Background(), "r2fa_spoofedtoken"); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("AuthenticateSession(pre-auth) error = %v, want ErrUnauthenticated", err)
	}

	// Valid session resolves Principal even when TouchSession returns a transient error.
	p, err := svc.AuthenticateSession(context.Background(), string(rawTok))
	if err != nil {
		t.Fatalf("AuthenticateSession() error = %v", err)
	}
	if p.UserID != "u-1" || p.SessionID != "s-1" || !p.HasRole("admin") || !p.HasPermission(org.PermUsersManage) {
		t.Fatalf("unexpected Principal: %+v", p)
	}

	// ChangePassword with wrong current password audits auth.password_change_failed and aborts update.
	if err := svc.ChangePassword(context.Background(), auth.ChangePasswordInput{
		UserID: "u-1", CurrentSessionID: "s-1", CurrentPassword: "wrong", NewPassword: "BrandNewValidPassphrase!2",
	}); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("ChangePassword(wrong) error = %v, want ErrInvalidCredentials", err)
	}
	if accounts.changedUserID != "" || len(audits.entries) != 1 || audits.entries[0].EventType != "auth.password_change_failed" {
		t.Fatalf("unexpected audit/account state on failed password change: audits=%+v changed=%q", audits.entries, accounts.changedUserID)
	}

	// ChangePassword happy path hashes new password and passes CurrentSessionID to AccountStore.
	if err := svc.ChangePassword(context.Background(), auth.ChangePasswordInput{
		UserID: "u-1", CurrentSessionID: "s-1", CurrentPassword: "CorrectHorseBatteryStaple!1", NewPassword: "BrandNewValidPassphrase!2",
	}); err != nil {
		t.Fatalf("ChangePassword(valid) error = %v", err)
	}
	if accounts.changedUserID != "u-1" || accounts.changedKeepSID != "s-1" || accounts.changedHash == "" {
		t.Fatalf("unexpected ChangeUserPassword call: %+v", accounts)
	}

	// Deactivated user profile rejected by both GetActiveProfile and AuthenticateSession.
	inactiveProfile := accounts.profiles["u-1"]
	inactiveProfile.IsActive = false
	accounts.profiles["u-1"] = inactiveProfile
	if _, err := svc.GetActiveProfile(context.Background(), "u-1"); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("GetActiveProfile(inactive) error = %v, want ErrUnauthenticated", err)
	}
	if _, err := svc.AuthenticateSession(context.Background(), string(rawTok)); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("AuthenticateSession(inactive) error = %v, want ErrUnauthenticated", err)
	}
}

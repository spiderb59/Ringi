package auth_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
)

func TestService_VerifyAndResendEmailOTP(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	pwHash, err := auth.HashPasswordWithParams("CorrectHorseBatteryStaple!1", fastTestArgon)
	if err != nil {
		t.Fatalf("HashPasswordWithParams: %v", err)
	}

	audits := &stubAuditRecorder{}
	otpStore := &stubOTPStore{audits: audits}
	sessions := &stubSessionStore{active: map[string]bool{"u-alice": true}}
	accounts := &stubAccountStore{
		profiles: map[string]auth.AuthenticatedProfile{
			"u-alice": {ID: "u-alice", Email: "alice@ringi.local", DisplayNameJA: "アリス", DepartmentID: "d-1", Locale: "ja", IsActive: true},
		},
	}
	mailer := &stubMailer{}
	seq := 0
	svc, err := auth.NewService(auth.ServiceConfig{
		Audit:         audits,
		LoginUsers:    &stubLoginUserStore{users: map[string]auth.UserRecord{"alice@ringi.local": {ID: "u-alice", Email: "alice@ringi.local", PasswordHash: pwHash, DisplayNameJA: "アリス", IsActive: true}}},
		OTPChallenges: otpStore,
		OTPAttempts:   otpStore,
		Throttles:     stubThrottleStore{},
		SessionIssuer: sessions,
		Accounts:      accounts,
		Mailer:        mailer,
		Clock:         func() time.Time { return now },
		NewID:         func() (string, error) { seq++; return fmt.Sprintf("id-%d", seq), nil },
	})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	loginRes, err := svc.Login(context.Background(), "alice@ringi.local", "CorrectHorseBatteryStaple!1")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	// Resend inside 60s cooldown returns ErrResendCooldown.
	if _, err := svc.ResendEmailOTP(context.Background(), loginRes.PreAuthToken); !errors.Is(err, auth.ErrResendCooldown) {
		t.Fatalf("early ResendEmailOTP error = %v, want ErrResendCooldown", err)
	}

	// Wrong OTP increments attempts; 5th wrong attempt triggers ErrChallengeLockedOut.
	for i := 1; i <= 4; i++ {
		if _, err := svc.VerifyEmailOTP(context.Background(), auth.VerifyEmailOTPInput{
			PreAuthToken: loginRes.PreAuthToken, Code: "000000",
		}); !errors.Is(err, auth.ErrInvalidOTP) {
			t.Fatalf("attempt %d error = %v, want ErrInvalidOTP", i, err)
		}
	}
	if _, err := svc.VerifyEmailOTP(context.Background(), auth.VerifyEmailOTPInput{
		PreAuthToken: loginRes.PreAuthToken, Code: "000000",
	}); !errors.Is(err, auth.ErrChallengeLockedOut) {
		t.Fatalf("5th attempt error = %v, want ErrChallengeLockedOut", err)
	}

	var failedAudits int
	for _, a := range audits.entries {
		if a.EventType == "auth.2fa_failed" {
			failedAudits++
		}
	}
	if failedAudits != 5 {
		t.Fatalf("auth.2fa_failed audits = %d, want 5 (4 wrong attempts + the locking 5th)", failedAudits)
	}

	// Advance 61s -> ResendEmailOTP rotates code, resets attempts, and audits auth.otp_resent.
	now = now.Add(61 * time.Second)
	resendRes, err := svc.ResendEmailOTP(context.Background(), loginRes.PreAuthToken)
	if err != nil {
		t.Fatalf("ResendEmailOTP after 61s error = %v", err)
	}
	if !resendRes.EmailOTPSent {
		t.Fatal("expected EmailOTPSent=true")
	}

	rotatedCode := mailer.sent[len(mailer.sent)-1].Code
	issued, err := svc.VerifyEmailOTP(context.Background(), auth.VerifyEmailOTPInput{
		PreAuthToken: loginRes.PreAuthToken,
		Code:         rotatedCode,
		UserAgent:    "RingiTest/1.0",
		IPAddress:    "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("VerifyEmailOTP(rotated) error = %v", err)
	}
	if issued.Token == "" || issued.AuthMethod != auth.MethodEmailOTP || issued.RememberMe || !issued.ExpiresAt.Equal(now.Add(auth.DefaultSessionTTL)) {
		t.Fatalf("unexpected SessionIssued: %+v", issued)
	}
}

type failingOTPAttemptStore struct {
	err error
}

func (f failingOTPAttemptStore) ReserveOTPAttempt(context.Context, string) (int, int, error) {
	return 0, 0, f.err
}

func TestService_VerifyEmailOTP_ReserveErrorFailsClosed(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	pwHash, err := auth.HashPasswordWithParams("CorrectHorseBatteryStaple!1", fastTestArgon)
	if err != nil {
		t.Fatalf("HashPasswordWithParams: %v", err)
	}
	dbErr := errors.New("db unavailable")
	audits := &stubAuditRecorder{}
	otpStore := &stubOTPStore{audits: audits}
	sessions := &stubSessionStore{active: map[string]bool{"u-alice": true}}
	mailer := &stubMailer{}
	seq := 0
	svc, err := auth.NewService(auth.ServiceConfig{
		Audit:         audits,
		LoginUsers:    &stubLoginUserStore{users: map[string]auth.UserRecord{"alice@ringi.local": {ID: "u-alice", Email: "alice@ringi.local", PasswordHash: pwHash, DisplayNameJA: "アリス", IsActive: true}}},
		OTPChallenges: otpStore,
		OTPAttempts:   failingOTPAttemptStore{err: dbErr},
		Throttles:     stubThrottleStore{},
		SessionIssuer: sessions,
		Mailer:        mailer,
		Clock:         func() time.Time { return now },
		NewID:         func() (string, error) { seq++; return fmt.Sprintf("id-%d", seq), nil },
	})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	loginRes, err := svc.Login(context.Background(), "alice@ringi.local", "CorrectHorseBatteryStaple!1")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	validCode := mailer.sent[len(mailer.sent)-1].Code
	if _, err := svc.VerifyEmailOTP(context.Background(), auth.VerifyEmailOTPInput{
		PreAuthToken: loginRes.PreAuthToken,
		Code:         validCode,
	}); !errors.Is(err, dbErr) {
		t.Fatalf("VerifyEmailOTP with failing reserve error = %v, want %v", err, dbErr)
	}
	if len(sessions.sessions) != 0 {
		t.Fatalf("expected 0 sessions created when attempt reservation fails, got %d", len(sessions.sessions))
	}
}

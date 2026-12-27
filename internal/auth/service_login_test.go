package auth_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/spiderb59/ringi/internal/auth"
)

func TestService_Login(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	pwHash, err := auth.HashPasswordWithParams("CorrectHorseBatteryStaple!1", fastTestArgon)
	if err != nil {
		t.Fatalf("HashPasswordWithParams: %v", err)
	}

	audits := &stubAuditRecorder{}
	otpStore := &stubOTPStore{}
	mailer := &stubMailer{}
	loginUsers := &stubLoginUserStore{
		users: map[string]auth.UserRecord{
			"alice@ringi.local": {
				ID:            "u-alice",
				Email:         "alice@ringi.local",
				PasswordHash:  pwHash,
				DisplayNameJA: "佐藤 アリス",
				DisplayNameEN: "Alice Sato",
				DepartmentID:  "dept-sales",
				Locale:        "en",
				IsActive:      true,
				PasskeyCount:  1,
			},
			"inactive@ringi.local": {
				ID:           "u-inactive",
				Email:        "inactive@ringi.local",
				PasswordHash: pwHash,
				DepartmentID: "dept-sales",
				IsActive:     false,
			},
		},
	}

	seq := 0
	svc, err := auth.NewService(auth.ServiceConfig{
		Audit:             audits,
		LoginUsers:        loginUsers,
		OTPChallenges:     otpStore,
		OTPAttempts:       otpStore,
		Throttles:         stubThrottleStore{},
		Mailer:            mailer,
		Clock:             func() time.Time { return now },
		NewID:             func() (string, error) { seq++; return fmt.Sprintf("id-%d", seq), nil },
		Argon2DummyParams: &fastTestArgon,
	})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	// 1. Unknown email, wrong password, and inactive user all return ErrInvalidCredentials with distinct audit reasons.
	for _, tc := range []struct {
		email      string
		password   string
		wantReason string
		wantEntity string
	}{
		{"nobody@ringi.local", "CorrectHorseBatteryStaple!1", "user_not_found", auth.NilAuditEntityID},
		{"alice@ringi.local", "WrongPassword!1", "bad_password", "u-alice"},
		{"inactive@ringi.local", "CorrectHorseBatteryStaple!1", "user_inactive", "u-inactive"},
	} {
		if _, err := svc.Login(context.Background(), tc.email, tc.password); !errors.Is(err, auth.ErrInvalidCredentials) {
			t.Fatalf("Login(%s) error = %v, want ErrInvalidCredentials", tc.email, err)
		}
		last := audits.entries[len(audits.entries)-1]
		if last.EventType != "auth.login_failed" || last.EntityID != tc.wantEntity || last.Metadata["reason"] != tc.wantReason {
			t.Fatalf("Login(%s) audit = %+v, want entity=%s reason=%s", tc.email, last, tc.wantEntity, tc.wantReason)
		}
	}

	// 2. Valid login issues challenge, uses English display name when locale=en, lists passkey+email_otp, and audits challenge_issued.
	res, err := svc.Login(context.Background(), "  alice@ringi.local ", "CorrectHorseBatteryStaple!1")
	if err != nil {
		t.Fatalf("Login(alice) error = %v", err)
	}
	if !res.EmailOTPSent || res.PreAuthToken == "" {
		t.Fatalf("unexpected LoginResult: %+v", res)
	}
	if diff := cmp.Diff([]auth.Method{auth.MethodPasskey, auth.MethodEmailOTP}, res.AvailableMethods); diff != "" {
		t.Fatalf("AvailableMethods mismatch (-want +got):\n%s", diff)
	}
	if len(mailer.sent) != 1 || mailer.sent[0].DisplayName != "Alice Sato" {
		t.Fatalf("unexpected OTP mail: %+v", mailer.sent)
	}
	lastAudit := audits.entries[len(audits.entries)-1]
	if lastAudit.EventType != "auth.challenge_issued" || lastAudit.Metadata["passkey_available"] != true {
		t.Fatalf("unexpected challenge_issued audit: %+v", lastAudit)
	}
}

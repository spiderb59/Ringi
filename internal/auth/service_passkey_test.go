package auth_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
)

func TestService_PasskeyCeremoniesAndFallback(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	passkeySvc, err := auth.NewPasskeyService(auth.PasskeyConfig{
		RPID:          "localhost",
		RPDisplayName: "Ringi",
		RPOrigins:     []string{"http://localhost:8080"},
		ChallengeTTL:  5 * time.Minute,
		Clock:         func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewPasskeyService: %v", err)
	}

	pwHash, err := auth.HashPasswordWithParams("CorrectHorseBatteryStaple!1", fastTestArgon)
	if err != nil {
		t.Fatalf("HashPasswordWithParams: %v", err)
	}

	audits := &stubAuditRecorder{}
	otpStore := &stubOTPStore{}
	pkStore := &stubPasskeyStore{}
	accounts := &stubAccountStore{
		profiles: map[string]auth.AuthenticatedProfile{
			"u-alice": {ID: "u-alice", Email: "alice@ringi.local", DisplayNameJA: "アリス", DepartmentID: "d-1", IsActive: true},
		},
	}
	seq := 0
	svc, err := auth.NewService(auth.ServiceConfig{
		Audit:             audits,
		LoginUsers:        &stubLoginUserStore{users: map[string]auth.UserRecord{"alice@ringi.local": {ID: "u-alice", Email: "alice@ringi.local", PasswordHash: pwHash, DisplayNameJA: "アリス", IsActive: true}}},
		OTPChallenges:     otpStore,
		OTPAttempts:       otpStore,
		Throttles:         stubThrottleStore{},
		PasskeyChallenges: pkStore,
		PasskeyReader:     pkStore,
		PasskeyCommitter:  pkStore,
		Accounts:          accounts,
		Passkeys:          passkeySvc,
		Clock:             func() time.Time { return now },
		NewID:             func() (string, error) { seq++; return fmt.Sprintf("id-%d", seq), nil },
	})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	// Registration ceremony via Service.
	regBegin, err := svc.BeginPasskeyRegistration(context.Background(), "u-alice")
	if err != nil {
		t.Fatalf("BeginPasskeyRegistration: %v", err)
	}
	va := newVirtualAuthenticator(t)
	regResp := va.makeRegistrationResponse(t, extractChallenge(t, regBegin.OptionsJSON), "localhost", "http://localhost:8080", 1, true, false)

	savedCred, err := svc.FinishPasskeyRegistration(context.Background(), auth.FinishPasskeyRegistrationInput{
		UserID:          "u-alice",
		CeremonyToken:   regBegin.CeremonyToken,
		Label:           "MacBook Touch ID",
		AttestationJSON: regResp,
	})
	if err != nil {
		t.Fatalf("FinishPasskeyRegistration: %v", err)
	}
	if savedCred.Label != "MacBook Touch ID" {
		t.Fatalf("unexpected saved credential: %+v", savedCred)
	}

	// Primary login -> BeginPasskeyLogin -> bad origin assertion audits auth.2fa_failed -> valid assertion issues MethodPasskey session.
	loginRes, err := svc.Login(context.Background(), "alice@ringi.local", "CorrectHorseBatteryStaple!1")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	pkLoginBegin, err := svc.BeginPasskeyLogin(context.Background(), loginRes.PreAuthToken)
	if err != nil {
		t.Fatalf("BeginPasskeyLogin: %v", err)
	}
	chB64 := extractChallenge(t, pkLoginBegin.OptionsJSON)

	badAssert := va.makeLoginResponse(t, chB64, "localhost", "https://evil.example", 2, true, false)
	if _, err := svc.FinishPasskeyLogin(context.Background(), auth.FinishPasskeyLoginInput{
		PreAuthToken:  loginRes.PreAuthToken,
		CeremonyToken: pkLoginBegin.CeremonyToken,
		AssertionJSON: badAssert,
	}); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("FinishPasskeyLogin(bad origin) error = %v, want ErrUnauthenticated", err)
	}

	var auditTypes []string
	for _, a := range audits.entries {
		auditTypes = append(auditTypes, a.EventType)
	}
	if !slices.Contains(auditTypes, "auth.2fa_failed") {
		t.Fatalf("expected auth.2fa_failed in %v", auditTypes)
	}

	goodAssert := va.makeLoginResponse(t, chB64, "localhost", "http://localhost:8080", 2, true, false)
	issued, err := svc.FinishPasskeyLogin(context.Background(), auth.FinishPasskeyLoginInput{
		PreAuthToken:  loginRes.PreAuthToken,
		CeremonyToken: pkLoginBegin.CeremonyToken,
		AssertionJSON: goodAssert,
		UserAgent:     "UA",
		IPAddress:     "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("FinishPasskeyLogin(valid) error = %v", err)
	}
	if issued.AuthMethod != auth.MethodPasskey || issued.Token == "" {
		t.Fatalf("unexpected passkey SessionIssued: %+v", issued)
	}
}

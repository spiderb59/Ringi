package auth_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
)

var fastTestArgon = auth.Argon2Params{
	MemoryKiB:   8 * 1024,
	Iterations:  1,
	Parallelism: 1,
	SaltLen:     16,
	KeyLen:      32,
}

type stubAuditRecorder struct {
	entries []auth.AuditEntry
}

func (s *stubAuditRecorder) RecordAuditEvent(_ context.Context, entry auth.AuditEntry) error {
	s.entries = append(s.entries, entry)
	return nil
}

type stubLoginUserStore struct {
	users map[string]auth.UserRecord
}

func (s *stubLoginUserStore) GetAuthUserByEmail(_ context.Context, email string) (auth.UserRecord, error) {
	u, ok := s.users[strings.ToLower(strings.TrimSpace(email))]
	if !ok {
		return auth.UserRecord{}, auth.ErrNotFound
	}
	return u, nil
}

type stubOTPStore struct {
	challenges map[string]auth.Challenge
	audits     *stubAuditRecorder
}

func (s *stubOTPStore) CreateEmailOTPChallenge(_ context.Context, ch auth.Challenge) error {
	if s.challenges == nil {
		s.challenges = make(map[string]auth.Challenge)
	}
	s.challenges[ch.ID] = ch
	return nil
}

func (s *stubOTPStore) GetEmailOTPChallengeByToken(_ context.Context, token auth.PreAuthToken) (auth.Challenge, error) {
	tokHash, err := auth.HashPreAuthToken(token)
	if err != nil {
		return auth.Challenge{}, err
	}
	for _, ch := range s.challenges {
		if bytes.Equal(ch.TokenHash, tokHash) {
			return ch, nil
		}
	}
	return auth.Challenge{}, auth.ErrInvalidChallenge
}

func (s *stubOTPStore) SaveRotatedEmailOTPChallenge(_ context.Context, ch auth.Challenge) error {
	s.challenges[ch.ID] = ch
	return nil
}

func (s *stubOTPStore) RecordFailedOTPAttempt(_ context.Context, challengeID, actorID string, meta map[string]any) (int, int, error) {
	ch := s.challenges[challengeID]
	ch.Attempts++
	s.challenges[challengeID] = ch
	if s.audits != nil {
		s.audits.entries = append(s.audits.entries, auth.AuditEntry{
			ActorID:    actorID,
			EventType:  "auth.2fa_failed",
			EntityType: "auth_challenge",
			EntityID:   challengeID,
			Metadata:   meta,
		})
	}
	return ch.Attempts, ch.MaxAttempts, nil
}

type stubMailer struct {
	sent []auth.EmailOTPMessage
}

func (m *stubMailer) SendEmailOTP(_ context.Context, msg auth.EmailOTPMessage) error {
	m.sent = append(m.sent, msg)
	return nil
}

type stubSessionStore struct {
	sessions map[string]auth.Session
	active   map[string]bool
	touchErr error
	touched  []string
}

func (s *stubSessionStore) ConsumeChallengeAndCreateSession(_ context.Context, _ string, sess auth.Session, _ string) (auth.Session, error) {
	if s.sessions == nil {
		s.sessions = make(map[string]auth.Session)
	}
	s.sessions[sess.ID] = sess
	return sess, nil
}

func (s *stubSessionStore) GetSessionByToken(_ context.Context, rawToken string) (auth.Session, bool, error) {
	tokHash, err := auth.HashSessionToken(rawToken)
	if err != nil {
		return auth.Session{}, false, err
	}
	for _, sess := range s.sessions {
		if bytes.Equal(sess.TokenHash, tokHash) {
			return sess, s.active[sess.UserID], nil
		}
	}
	return auth.Session{}, false, auth.ErrInvalidSessionToken
}

func (s *stubSessionStore) TouchSession(_ context.Context, sessionID string) error {
	s.touched = append(s.touched, sessionID)
	return s.touchErr
}

type stubAccountStore struct {
	profiles       map[string]auth.AuthenticatedProfile
	changedUserID  string
	changedKeepSID string
	changedHash    string
}

func (s *stubAccountStore) GetAuthenticatedProfile(_ context.Context, userID string) (auth.AuthenticatedProfile, error) {
	p, ok := s.profiles[userID]
	if !ok {
		return auth.AuthenticatedProfile{}, auth.ErrNotFound
	}
	return p, nil
}

func (s *stubAccountStore) ChangeUserPassword(_ context.Context, userID, currentSessionID, newPasswordHash string) (int, error) {
	s.changedUserID = userID
	s.changedKeepSID = currentSessionID
	s.changedHash = newPasswordHash
	return 1, nil
}

type stubPasskeyStore struct {
	challenges map[string]auth.PasskeyChallenge
	creds      []auth.PasskeyCredential
	sessions   []auth.Session
}

func (s *stubPasskeyStore) CreatePasskeyChallenge(_ context.Context, ch auth.PasskeyChallenge) error {
	if s.challenges == nil {
		s.challenges = make(map[string]auth.PasskeyChallenge)
	}
	s.challenges[ch.ID] = ch
	return nil
}

func (s *stubPasskeyStore) GetPasskeyChallengeByToken(_ context.Context, token auth.PreAuthToken, wantKind auth.ChallengeKind) (auth.PasskeyChallenge, error) {
	tokHash, err := auth.HashPreAuthToken(token)
	if err != nil {
		return auth.PasskeyChallenge{}, err
	}
	for _, ch := range s.challenges {
		if bytes.Equal(ch.TokenHash, tokHash) {
			if ch.Kind != wantKind {
				return auth.PasskeyChallenge{}, auth.ErrInvalidChallengeKind
			}
			return ch, nil
		}
	}
	return auth.PasskeyChallenge{}, auth.ErrInvalidChallenge
}

func (s *stubPasskeyStore) GetLatestPasskeyChallengeForUser(_ context.Context, userID string, wantKind auth.ChallengeKind) (auth.PasskeyChallenge, error) {
	for _, ch := range s.challenges {
		if ch.UserID == userID && ch.Kind == wantKind && ch.ConsumedAt == nil {
			return ch, nil
		}
	}
	return auth.PasskeyChallenge{}, auth.ErrInvalidChallenge
}

func (s *stubPasskeyStore) ListPasskeysByUser(_ context.Context, userID string) ([]auth.PasskeyCredential, error) {
	var out []auth.PasskeyCredential
	for _, c := range s.creds {
		if c.UserID == userID {
			out = append(out, c)
		}
	}
	return out, nil
}

func (s *stubPasskeyStore) CompletePasskeyRegistration(_ context.Context, challengeID string, cred auth.PasskeyCredential) (auth.PasskeyCredential, error) {
	ch := s.challenges[challengeID]
	now := time.Now()
	ch.ConsumedAt = &now
	s.challenges[challengeID] = ch
	cred.ID = fmt.Sprintf("cred-%d", len(s.creds)+1)
	s.creds = append(s.creds, cred)
	return cred, nil
}

func (s *stubPasskeyStore) CompletePasskeyLoginAndCreateSession(_ context.Context, challengeID string, res auth.PasskeyLoginResult, sess auth.Session, _ string) (auth.Session, error) {
	ch := s.challenges[challengeID]
	now := time.Now()
	ch.ConsumedAt = &now
	s.challenges[challengeID] = ch
	for i := range s.creds {
		if s.creds[i].ID == res.CredentialRowID {
			s.creds[i].SignCount = res.NewSignCount
			s.creds[i].BackupState = res.BackupState
		}
	}
	s.sessions = append(s.sessions, sess)
	return sess, nil
}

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
	svc := auth.NewService(auth.ServiceConfig{
		Audit:             audits,
		LoginUsers:        loginUsers,
		OTPChallenges:     otpStore,
		Mailer:            mailer,
		Clock:             func() time.Time { return now },
		NewID:             func() (string, error) { seq++; return fmt.Sprintf("id-%d", seq), nil },
		Argon2DummyParams: &fastTestArgon,
	})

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
	svc := auth.NewService(auth.ServiceConfig{
		Audit:         audits,
		LoginUsers:    &stubLoginUserStore{users: map[string]auth.UserRecord{"alice@ringi.local": {ID: "u-alice", Email: "alice@ringi.local", PasswordHash: pwHash, DisplayNameJA: "アリス", IsActive: true}}},
		OTPChallenges: otpStore,
		OTPAttempts:   otpStore,
		SessionIssuer: sessions,
		Accounts:      accounts,
		Mailer:        mailer,
		Clock:         func() time.Time { return now },
		NewID:         func() (string, error) { seq++; return fmt.Sprintf("id-%d", seq), nil },
	})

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
	svc := auth.NewService(auth.ServiceConfig{
		Audit:      audits,
		LoginUsers: &stubLoginUserStore{users: map[string]auth.UserRecord{"u1@ringi.local": {ID: "u-1", Email: "u1@ringi.local", PasswordHash: pwHash, IsActive: true}}},
		Sessions:   sessions,
		Accounts:   accounts,
		Clock:      func() time.Time { return now },
		HashPassword: func(pw string) (string, error) {
			return auth.HashPasswordWithParams(pw, fastTestArgon)
		},
	})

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
	svc := auth.NewService(auth.ServiceConfig{
		Audit:             audits,
		LoginUsers:        &stubLoginUserStore{users: map[string]auth.UserRecord{"alice@ringi.local": {ID: "u-alice", Email: "alice@ringi.local", PasswordHash: pwHash, DisplayNameJA: "アリス", IsActive: true}}},
		OTPChallenges:     otpStore,
		PasskeyChallenges: pkStore,
		PasskeyReader:     pkStore,
		PasskeyCommitter:  pkStore,
		Accounts:          accounts,
		Passkeys:          passkeySvc,
		Clock:             func() time.Time { return now },
		NewID:             func() (string, error) { seq++; return fmt.Sprintf("id-%d", seq), nil },
	})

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

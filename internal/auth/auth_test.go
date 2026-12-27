package auth_test

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
)

func fastArgon2Params() auth.Argon2Params {
	return auth.Argon2Params{
		MemoryKiB:   16 * 1024,
		Iterations:  1,
		Parallelism: 1,
		SaltLen:     16,
		KeyLen:      32,
	}
}

func TestPassword_HashAndVerify(t *testing.T) {
	t.Parallel()

	p := fastArgon2Params()
	hash1, err := auth.HashPasswordWithParams("correct-horse-battery-staple", p)
	if err != nil {
		t.Fatalf("HashPasswordWithParams() error = %v", err)
	}
	hash2, err := auth.HashPasswordWithParams("correct-horse-battery-staple", p)
	if err != nil {
		t.Fatalf("second HashPasswordWithParams() error = %v", err)
	}
	if hash1 == hash2 {
		t.Fatal("two hashes of identical password matched; salt is not random")
	}
	if !strings.HasPrefix(hash1, "$argon2id$v=19$") {
		t.Fatalf("unexpected PHC format: %q", hash1)
	}

	ok, err := auth.VerifyPassword("correct-horse-battery-staple", hash1)
	if err != nil || !ok {
		t.Fatalf("VerifyPassword(correct) = (%v, %v), want (true, nil)", ok, err)
	}

	ok, err = auth.VerifyPassword("wrong-password-123", hash1)
	if err != nil || ok {
		t.Fatalf("VerifyPassword(wrong) = (%v, %v), want (false, nil)", ok, err)
	}
}

func TestPassword_MalformedStoredHashReturnsError(t *testing.T) {
	t.Parallel()

	malformed := []struct {
		name string
		hash string
	}{
		{name: "empty", hash: ""},
		{name: "plaintext", hash: "not-a-phc-hash"},
		{name: "wrong_algorithm", hash: "$bcrypt$v=19$m=65536,t=2,p=1$c2FsdA$aGFzaA"},
		{name: "wrong_version", hash: "$argon2id$v=18$m=65536,t=2,p=1$c2FsdA$aGFzaA"},
		{name: "bad_params", hash: "$argon2id$v=19$m=abc,t=2,p=1$c2FsdA$aGFzaA"},
		{name: "zero_parallelism", hash: "$argon2id$v=19$m=65536,t=2,p=0$c2FsdA$aGFzaA"},
		{name: "bad_base64_salt", hash: "$argon2id$v=19$m=65536,t=2,p=1$!!!$aGFzaA"},
		{name: "bad_base64_hash", hash: "$argon2id$v=19$m=65536,t=2,p=1$c2FsdA$!!!"},
		{name: "extra_segment", hash: "$argon2id$v=19$m=65536,t=2,p=1$c2FsdA$aGFzaA$extra"},
	}

	for _, tc := range malformed {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ok, err := auth.VerifyPassword("any-password", tc.hash)
			if ok {
				t.Fatalf("VerifyPassword(%q) returned ok=true, want false", tc.hash)
			}
			if !errors.Is(err, auth.ErrMalformedPasswordHash) {
				t.Fatalf("VerifyPassword(%q) error = %v, want ErrMalformedPasswordHash", tc.hash, err)
			}
		})
	}
}

func TestValidateNewPassword(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{name: "empty_rejected", password: "", wantErr: true},
		{name: "eleven_chars_rejected", password: "12345678901", wantErr: true},
		{name: "twelve_chars_accepted", password: "123456789012", wantErr: false},
		//nolint:gosec // G101: synthetic password policy test fixture.
		{name: "twelve_japanese_runes_accepted", password: "稟議承認システム安全暗号", wantErr: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := auth.ValidateNewPassword(tc.password)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateNewPassword() err = %v, wantErr = %v", err, tc.wantErr)
			}
			if err != nil {
				var valErr *auth.ValidationError
				if !errors.As(err, &valErr) {
					t.Fatalf("expected *ValidationError, got %T", err)
				}
			}
		})
	}
}

func TestClosedSets_Valid(t *testing.T) {
	t.Parallel()

	for _, k := range []auth.ChallengeKind{
		auth.ChallengeKindEmailOTP,
		auth.ChallengeKindWebAuthnLogin,
		auth.ChallengeKindWebAuthnRegister,
	} {
		if !k.Valid() {
			t.Fatalf("ChallengeKind(%q).Valid() = false, want true", k)
		}
	}
	if auth.ChallengeKind("sms").Valid() {
		t.Fatal("unknown ChallengeKind reported valid")
	}

	for _, m := range []auth.Method{
		auth.MethodEmailOTP,
		auth.MethodPasskey,
	} {
		if !m.Valid() {
			t.Fatalf("Method(%q).Valid() = false, want true", m)
		}
	}
	if auth.Method("totp").Valid() {
		t.Fatal("unknown Method reported valid")
	}
}

func TestEmailOTP_TTLBoundariesLockoutAndReplay(t *testing.T) {
	t.Parallel()

	baseNow := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	clock := func() time.Time { return baseNow }
	policy := auth.DefaultOTPPolicy()

	ch, preTok, code, err := auth.IssueEmailOTPChallenge("ch-1", "user-1", clock, policy)
	if err != nil {
		t.Fatalf("IssueEmailOTPChallenge() error = %v", err)
	}
	if len(code) != 6 {
		t.Fatalf("OTP length = %d, want 6", len(code))
	}
	if string(preTok) == "" || preTok.String() != "[REDACTED]" || preTok.LogValue().String() != "[REDACTED]" {
		t.Fatal("PreAuthToken did not redact properly")
	}

	// Valid at 4m59s.
	t.Run("valid_at_4m59s", func(t *testing.T) {
		t.Parallel()
		verified, err := auth.VerifyEmailOTP(ch, code, baseNow.Add(4*time.Minute+59*time.Second))
		if err != nil {
			t.Fatalf("VerifyEmailOTP(4m59s) error = %v", err)
		}
		if verified.ConsumedAt == nil {
			t.Fatal("verified challenge ConsumedAt = nil, want timestamp")
		}
		// Replay of consumed code rejected.
		if _, err := auth.VerifyEmailOTP(verified, code, baseNow.Add(4*time.Minute+59*time.Second)); !errors.Is(err, auth.ErrChallengeConsumed) {
			t.Fatalf("replay error = %v, want ErrChallengeConsumed", err)
		}
	})

	// Expired at exact 5m00s.
	t.Run("expired_at_exact_5m00s", func(t *testing.T) {
		t.Parallel()
		if _, err := auth.VerifyEmailOTP(ch, code, baseNow.Add(5*time.Minute)); !errors.Is(err, auth.ErrChallengeExpired) {
			t.Fatalf("VerifyEmailOTP(5m00s) error = %v, want ErrChallengeExpired", err)
		}
	})

	// Lockout at max_attempts (5 wrong tries; subsequent correct code still locked out).
	t.Run("lockout_at_max_attempts", func(t *testing.T) {
		t.Parallel()
		cur := ch
		wrongCode := "000000"
		if wrongCode == code {
			wrongCode = "999999"
		}
		for i := 1; i < policy.MaxAttempts; i++ {
			next, err := auth.VerifyEmailOTP(cur, wrongCode, baseNow.Add(1*time.Minute))
			if !errors.Is(err, auth.ErrInvalidOTP) {
				t.Fatalf("attempt %d error = %v, want ErrInvalidOTP", i, err)
			}
			cur = next
		}
		locked, err := auth.VerifyEmailOTP(cur, wrongCode, baseNow.Add(1*time.Minute))
		if !errors.Is(err, auth.ErrChallengeLockedOut) {
			t.Fatalf("final wrong attempt error = %v, want ErrChallengeLockedOut", err)
		}
		if _, err := auth.VerifyEmailOTP(locked, code, baseNow.Add(1*time.Minute)); !errors.Is(err, auth.ErrChallengeLockedOut) {
			t.Fatalf("correct code after lockout error = %v, want ErrChallengeLockedOut", err)
		}
	})
}

func TestEmailOTP_ResendCooldownAndInvalidatesOldCode(t *testing.T) {
	t.Parallel()

	baseNow := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	policy := auth.DefaultOTPPolicy()
	ch, _, oldCode, err := auth.IssueEmailOTPChallenge("ch-2", "user-1", func() time.Time { return baseNow }, policy)
	if err != nil {
		t.Fatalf("IssueEmailOTPChallenge() error = %v", err)
	}

	// Resend inside 60s cooldown (at 59s) rejected.
	if _, _, err := auth.ResendEmailOTP(ch, baseNow.Add(59*time.Second), policy); !errors.Is(err, auth.ErrResendCooldown) {
		t.Fatalf("ResendEmailOTP(59s) error = %v, want ErrResendCooldown", err)
	}

	// Resend at exact 60s succeeds, resets attempts, and invalidates old code.
	ch.Attempts = 3
	rotated, newCode, err := auth.ResendEmailOTP(ch, baseNow.Add(60*time.Second), policy)
	if err != nil {
		t.Fatalf("ResendEmailOTP(60s) error = %v", err)
	}
	if rotated.Attempts != 0 || rotated.ResendCount != 1 {
		t.Fatalf("rotated state = (attempts=%d, resends=%d), want (0, 1)", rotated.Attempts, rotated.ResendCount)
	}
	if oldCode != newCode {
		if _, err := auth.VerifyEmailOTP(rotated, oldCode, baseNow.Add(61*time.Second)); !errors.Is(err, auth.ErrInvalidOTP) {
			t.Fatalf("old code after resend error = %v, want ErrInvalidOTP", err)
		}
	}
	if _, err := auth.VerifyEmailOTP(rotated, newCode, baseNow.Add(61*time.Second)); err != nil {
		t.Fatalf("new code after resend error = %v", err)
	}

	// Exceeding max resends returns ErrResendRateLimited.
	rotated.ResendCount = policy.MaxResends
	if _, _, err := auth.ResendEmailOTP(rotated, baseNow.Add(5*time.Minute), policy); !errors.Is(err, auth.ErrResendRateLimited) {
		t.Fatalf("exceeding max resends error = %v, want ErrResendRateLimited", err)
	}
}

func TestPreAuthTokenCannotBeUsedAsSession(t *testing.T) {
	t.Parallel()

	baseNow := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	_, preTok, _, err := auth.IssueEmailOTPChallenge("ch-iso", "user-1", func() time.Time { return baseNow }, auth.DefaultOTPPolicy())
	if err != nil {
		t.Fatalf("IssueEmailOTPChallenge() error = %v", err)
	}

	// Presenting raw pre-auth token where a full session token is expected MUST fail.
	if _, err := auth.HashSessionToken(string(preTok)); !errors.Is(err, auth.ErrInvalidSessionToken) {
		t.Fatalf("HashSessionToken(preAuthToken) error = %v, want ErrInvalidSessionToken", err)
	}

	// Conversely, presenting a full session token as a pre-auth token MUST fail.
	_, sessTok, err := auth.NewSession("s-1", "user-1", auth.MethodEmailOTP, "ua", "127.0.0.1", func() time.Time { return baseNow }, auth.DefaultSessionTTL)
	if err != nil {
		t.Fatalf("NewSession() error = %v", err)
	}
	if _, err := auth.HashPreAuthToken(auth.PreAuthToken(sessTok)); !errors.Is(err, auth.ErrInvalidChallenge) {
		t.Fatalf("HashPreAuthToken(sessionToken) error = %v, want ErrInvalidChallenge", err)
	}
}

func TestSession_LifecycleValidationAndCSRF(t *testing.T) {
	t.Parallel()

	baseNow := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	sess, tok, err := auth.NewSession("s-1", "user-1", auth.MethodPasskey, "Chrome", "127.0.0.1", func() time.Time { return baseNow }, auth.DefaultSessionTTL)
	if err != nil {
		t.Fatalf("NewSession() error = %v", err)
	}
	if tok.String() != "[REDACTED]" || tok.LogValue().Kind() != slog.KindString || tok.LogValue().String() != "[REDACTED]" {
		t.Fatal("SessionToken did not redact properly")
	}
	if len(sess.CSRFTokenHash) != 32 {
		t.Fatalf("CSRFTokenHash len = %d, want 32", len(sess.CSRFTokenHash))
	}
	derived := auth.DeriveCSRFToken([]byte("test-secret-key"), "s-1")
	derivedHash := auth.HashCSRFToken(derived)
	if !auth.VerifyCSRFTokenHash(derivedHash, derived) {
		t.Fatal("VerifyCSRFTokenHash rejected valid derived token")
	}
	if auth.VerifyCSRFTokenHash(derivedHash, "wrong-csrf") {
		t.Fatal("VerifyCSRFTokenHash accepted wrong token")
	}
	if auth.VerifyCSRFTokenHash(nil, derived) {
		t.Fatal("VerifyCSRFTokenHash accepted nil hash")
	}
	if !auth.VerifyCSRFToken("tok", "tok") || auth.VerifyCSRFToken("tok", "wrong") {
		t.Fatal("VerifyCSRFToken mismatch")
	}

	// Valid 1s before expiry.
	if err := auth.ValidateSession(sess, true, baseNow.Add(auth.DefaultSessionTTL-time.Second)); err != nil {
		t.Fatalf("ValidateSession(before expiry) error = %v", err)
	}
	// Expired at exact TTL boundary.
	if err := auth.ValidateSession(sess, true, baseNow.Add(auth.DefaultSessionTTL)); !errors.Is(err, auth.ErrSessionExpired) {
		t.Fatalf("ValidateSession(at expiry) error = %v, want ErrSessionExpired", err)
	}
	// Inactive user rejected.
	if err := auth.ValidateSession(sess, false, baseNow.Add(time.Minute)); !errors.Is(err, auth.ErrUserInactive) {
		t.Fatalf("ValidateSession(inactive user) error = %v, want ErrUserInactive", err)
	}
	// Revoked session rejected.
	revoked := auth.RevokeSession(sess, baseNow.Add(time.Minute))
	if err := auth.ValidateSession(revoked, true, baseNow.Add(2*time.Minute)); !errors.Is(err, auth.ErrSessionRevoked) {
		t.Fatalf("ValidateSession(revoked) error = %v, want ErrSessionRevoked", err)
	}
	// Invalid AuthMethod rejected.
	if _, _, err := auth.NewSession("s-2", "user-1", "magic_link", "", "", func() time.Time { return baseNow }, auth.DefaultSessionTTL); !errors.Is(err, auth.ErrInvalidAuthMethod) {
		t.Fatalf("NewSession(invalid method) error = %v, want ErrInvalidAuthMethod", err)
	}
}

type fakeMailer struct {
	sent []auth.EmailOTPMessage
}

func (f *fakeMailer) SendEmailOTP(_ context.Context, msg auth.EmailOTPMessage) error {
	f.sent = append(f.sent, msg)
	return nil
}

func TestSendLoginOTP(t *testing.T) {
	t.Parallel()

	m := &fakeMailer{}
	msg := auth.EmailOTPMessage{
		ToEmail:     "tanaka@example.com",
		DisplayName: "田中",
		Locale:      "ja",
		Code:        "123456",
		ExpiresAt:   time.Date(2026, 12, 13, 9, 5, 0, 0, time.UTC),
	}
	if err := auth.SendLoginOTP(t.Context(), m, msg); err != nil {
		t.Fatalf("SendLoginOTP() error = %v", err)
	}
	if len(m.sent) != 1 || m.sent[0].Code != "123456" {
		t.Fatalf("sent messages = %+v, want 1 message", m.sent)
	}
	if err := auth.SendLoginOTP(t.Context(), m, auth.EmailOTPMessage{ToEmail: "", Code: "123456"}); err == nil {
		t.Fatal("SendLoginOTP() accepted empty recipient email, want error")
	}
}

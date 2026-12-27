package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"log/slog"
	"math/big"
	"strings"
	"time"
)

// Clock supplies the current time for deterministic TTL and cooldown evaluation.
type Clock func() time.Time

// ChallengeKind represents a closed set of auth_challenges.kind values (mirrors DB CHECK).
type ChallengeKind string

// Closed auth_challenges.kind constants.
const (
	ChallengeKindEmailOTP         ChallengeKind = "email_otp"
	ChallengeKindWebAuthnLogin    ChallengeKind = "webauthn_login"
	ChallengeKindWebAuthnRegister ChallengeKind = "webauthn_register"
)

// Valid reports whether k is a recognised ChallengeKind.
func (k ChallengeKind) Valid() bool {
	switch k {
	case ChallengeKindEmailOTP, ChallengeKindWebAuthnLogin, ChallengeKindWebAuthnRegister:
		return true
	default:
		return false
	}
}

const (
	preAuthTokenPrefix = "r2fa_"
	preAuthHashDomain  = "ringi:2fa:"
	otpHashDomain      = "ringi:otp:"
	tokenEntropyBytes  = 32
	otpUpperBound      = 1_000_000
)

// PreAuthToken is an opaque token bound strictly to a 2fa_pending challenge.
// It is distinct from SessionToken so pre-auth tokens can never be accepted as full sessions.
type PreAuthToken string

// String redacts the token value when formatted with fmt.
func (PreAuthToken) String() string { return "[REDACTED]" }

// LogValue redacts the token value in structured slog output.
func (PreAuthToken) LogValue() slog.Value { return slog.StringValue("[REDACTED]") }

// OTPPolicy configures TTL, attempt lockout, and resend cooldown limits for Email OTP challenges.
type OTPPolicy struct {
	TTL            time.Duration
	MaxAttempts    int
	ResendCooldown time.Duration
	MaxResends     int
}

// DefaultOTPPolicy returns the standard Email OTP policy (5m TTL, 5 attempts, 60s cooldown, 5 resends).
func DefaultOTPPolicy() OTPPolicy {
	return OTPPolicy{
		TTL:            5 * time.Minute,
		MaxAttempts:    5,
		ResendCooldown: 60 * time.Second,
		MaxResends:     5,
	}
}

// Challenge mirrors an auth_challenges row with hashed secrets only.
type Challenge struct {
	ID          string
	UserID      string
	Kind        ChallengeKind
	TokenHash   []byte
	OTPHash     []byte
	Attempts    int
	MaxAttempts int
	ResendCount int
	LastSentAt  *time.Time
	ExpiresAt   time.Time
	ConsumedAt  *time.Time
	CreatedAt   time.Time
}

// HashPreAuthToken validates the pre-auth token prefix and returns its domain-separated SHA-256 digest.
func HashPreAuthToken(token PreAuthToken) ([]byte, error) {
	raw := string(token)
	if !strings.HasPrefix(raw, preAuthTokenPrefix) || len(raw) <= len(preAuthTokenPrefix) {
		return nil, ErrInvalidChallenge
	}
	sum := sha256.Sum256([]byte(preAuthHashDomain + raw))
	return sum[:], nil
}

// IssueEmailOTPChallenge creates a new single-use Email OTP challenge, returning the persisted
// Challenge (hashes only), the opaque PreAuthToken for the ringi_2fa_pending cookie, and the raw 6-digit code.
func IssueEmailOTPChallenge(id, userID string, clock Clock, policy OTPPolicy) (Challenge, PreAuthToken, string, error) {
	now := resolveClock(clock)()
	if policy.TTL <= 0 {
		policy.TTL = DefaultOTPPolicy().TTL
	}
	if policy.MaxAttempts <= 0 {
		policy.MaxAttempts = DefaultOTPPolicy().MaxAttempts
	}

	tokStr, err := generatePrefixedToken(preAuthTokenPrefix)
	if err != nil {
		return Challenge{}, "", "", fmt.Errorf("generate pre-auth token: %w", err)
	}
	preTok := PreAuthToken(tokStr)
	tokHash, err := HashPreAuthToken(preTok)
	if err != nil {
		return Challenge{}, "", "", err
	}

	code, err := generateNumericOTP()
	if err != nil {
		return Challenge{}, "", "", fmt.Errorf("generate email otp: %w", err)
	}
	sentAt := now
	ch := Challenge{
		ID:          id,
		UserID:      userID,
		Kind:        ChallengeKindEmailOTP,
		TokenHash:   tokHash,
		OTPHash:     hashOTP(code),
		Attempts:    0,
		MaxAttempts: policy.MaxAttempts,
		ResendCount: 0,
		LastSentAt:  &sentAt,
		ExpiresAt:   now.Add(policy.TTL),
		CreatedAt:   now,
	}
	return ch, preTok, code, nil
}

// VerifyEmailOTP checks a 6-digit Email OTP against ch at time now.
// It returns the updated Challenge (incremented attempts on mismatch, or ConsumedAt stamped on match).
func VerifyEmailOTP(ch Challenge, code string, now time.Time) (Challenge, error) {
	if ch.Kind != ChallengeKindEmailOTP {
		return ch, ErrInvalidChallengeKind
	}
	if ch.ConsumedAt != nil {
		return ch, ErrChallengeConsumed
	}
	if !now.Before(ch.ExpiresAt) {
		return ch, ErrChallengeExpired
	}
	if ch.Attempts >= ch.MaxAttempts {
		return ch, ErrChallengeLockedOut
	}

	trimmed := strings.TrimSpace(code)
	if !isSixDigitNumeric(trimmed) || subtle.ConstantTimeCompare(hashOTP(trimmed), ch.OTPHash) != 1 {
		ch.Attempts++
		if ch.Attempts >= ch.MaxAttempts {
			return ch, ErrChallengeLockedOut
		}
		return ch, ErrInvalidOTP
	}

	consumed := now
	ch.ConsumedAt = &consumed
	return ch, nil
}

// ResendEmailOTP enforces cooldown and resend limits, rotates the OTP hash (invalidating the prior code),
// resets attempt counters, and extends ExpiresAt.
func ResendEmailOTP(ch Challenge, now time.Time, policy OTPPolicy) (Challenge, string, error) {
	if ch.Kind != ChallengeKindEmailOTP {
		return ch, "", ErrInvalidChallengeKind
	}
	if ch.ConsumedAt != nil {
		return ch, "", ErrChallengeConsumed
	}
	if policy.MaxResends > 0 && ch.ResendCount >= policy.MaxResends {
		return ch, "", ErrResendRateLimited
	}
	if ch.LastSentAt != nil && now.Sub(*ch.LastSentAt) < policy.ResendCooldown {
		return ch, "", ErrResendCooldown
	}

	code, err := generateNumericOTP()
	if err != nil {
		return ch, "", fmt.Errorf("generate rotated email otp: %w", err)
	}
	sentAt := now
	ch.OTPHash = hashOTP(code)
	ch.Attempts = 0
	ch.ResendCount++
	ch.LastSentAt = &sentAt
	ch.ExpiresAt = now.Add(policy.TTL)
	return ch, code, nil
}

func hashOTP(code string) []byte {
	sum := sha256.Sum256([]byte(otpHashDomain + code))
	return sum[:]
}

func generateNumericOTP() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(otpUpperBound))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func isSixDigitNumeric(s string) bool {
	if len(s) != 6 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func generatePrefixedToken(prefix string) (string, error) {
	buf := make([]byte, tokenEntropyBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return prefix + base64.RawURLEncoding.EncodeToString(buf), nil
}

func resolveClock(c Clock) Clock {
	if c == nil {
		return time.Now
	}
	return c
}

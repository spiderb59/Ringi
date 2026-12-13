package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

// AuthMethod represents a closed set of second-factor authentication methods (mirrors DB CHECK and OpenAPI enum).
type AuthMethod string

// Closed AuthMethod constants.
const (
	AuthMethodEmailOTP AuthMethod = "email_otp"
	AuthMethodPasskey  AuthMethod = "passkey"
)

// Valid reports whether m is a recognised AuthMethod.
func (m AuthMethod) Valid() bool {
	switch m {
	case AuthMethodEmailOTP, AuthMethodPasskey:
		return true
	default:
		return false
	}
}

const (
	sessionTokenPrefix = "rses_"
	sessionHashDomain  = "ringi:session:"
	csrfEntropyBytes   = 32
)

// DefaultSessionTTL is the default lifetime of a full post-2FA session.
const DefaultSessionTTL = 12 * time.Hour

// SessionToken is an opaque token bound strictly to a full post-2FA session.
type SessionToken string

// String redacts the token value when formatted with fmt.
func (SessionToken) String() string { return "[REDACTED]" }

// LogValue redacts the token value in structured slog output.
func (SessionToken) LogValue() slog.Value { return slog.StringValue("[REDACTED]") }

// Session mirrors a sessions row with hashed cookie token and bound CSRF synchronizer token.
type Session struct {
	ID         string
	UserID     string
	TokenHash  []byte
	CSRFToken  string
	AuthMethod AuthMethod
	UserAgent  string
	IPAddress  string
	LastSeenAt time.Time
	ExpiresAt  time.Time
	RevokedAt  *time.Time
	CreatedAt  time.Time
}

// Domain sentinel errors for authentication, 2FA challenges, and sessions (mapped by U2-C7 handlers).
var (
	ErrInvalidCredentials    = errors.New("invalid credentials")
	ErrMalformedPasswordHash = errors.New("malformed password hash")
	ErrInvalidChallenge      = errors.New("invalid auth challenge")
	ErrInvalidChallengeKind  = errors.New("invalid auth challenge kind")
	ErrChallengeExpired      = errors.New("auth challenge expired")
	ErrChallengeConsumed     = errors.New("auth challenge already consumed")
	ErrInvalidOTP            = errors.New("invalid verification code")
	ErrChallengeLockedOut    = errors.New("auth challenge locked out")
	ErrResendCooldown        = errors.New("verification code resend cooldown active")
	ErrResendRateLimited     = errors.New("verification code resend limit reached")
	ErrInvalidAuthMethod     = errors.New("invalid authentication method")
	ErrInvalidSessionToken   = errors.New("invalid session token")
	ErrSessionExpired        = errors.New("session expired")
	ErrSessionRevoked        = errors.New("session revoked")
	ErrUserInactive          = errors.New("user account is inactive")
	ErrInvalidCSRFToken      = errors.New("invalid csrf token")
)

// ValidationError represents a structured auth domain input validation failure.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e.Field == "" {
		return e.Message
	}
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Message)
}

// HashSessionToken validates the session token prefix (rejecting pre-auth tokens by construction)
// and returns its domain-separated SHA-256 digest.
func HashSessionToken(raw string) ([]byte, error) {
	if !strings.HasPrefix(raw, sessionTokenPrefix) || len(raw) <= len(sessionTokenPrefix) {
		return nil, ErrInvalidSessionToken
	}
	sum := sha256.Sum256([]byte(sessionHashDomain + raw))
	return sum[:], nil
}

// GenerateCSRFToken creates a 256-bit cryptographically random URL-safe CSRF synchronizer token.
func GenerateCSRFToken() (string, error) {
	buf := make([]byte, csrfEntropyBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate csrf token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// VerifyCSRFToken compares expected and provided CSRF tokens in constant time.
func VerifyCSRFToken(expected, provided string) bool {
	if expected == "" || provided == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(provided)) == 1
}

// NewSession constructs a full post-2FA Session with a 256-bit opaque SessionToken (stored only as TokenHash)
// and a bound CSRF token.
func NewSession(
	id, userID string,
	method AuthMethod,
	userAgent, ipAddress string,
	clock Clock,
	ttl time.Duration,
) (Session, SessionToken, error) {
	if !method.Valid() {
		return Session{}, "", fmt.Errorf("%w: %q", ErrInvalidAuthMethod, method)
	}
	if ttl <= 0 {
		ttl = DefaultSessionTTL
	}
	now := resolveClock(clock)()

	raw, err := generatePrefixedToken(sessionTokenPrefix)
	if err != nil {
		return Session{}, "", fmt.Errorf("generate session token: %w", err)
	}
	tokHash, err := HashSessionToken(raw)
	if err != nil {
		return Session{}, "", err
	}
	csrf, err := GenerateCSRFToken()
	if err != nil {
		return Session{}, "", err
	}

	sess := Session{
		ID:         id,
		UserID:     userID,
		TokenHash:  tokHash,
		CSRFToken:  csrf,
		AuthMethod: method,
		UserAgent:  userAgent,
		IPAddress:  ipAddress,
		LastSeenAt: now,
		ExpiresAt:  now.Add(ttl),
		CreatedAt:  now,
	}
	return sess, SessionToken(raw), nil
}

// ValidateSession verifies that the owning user is active and that sess is neither revoked nor expired at time now.
func ValidateSession(sess Session, userActive bool, now time.Time) error {
	if !userActive {
		return ErrUserInactive
	}
	if sess.RevokedAt != nil {
		return ErrSessionRevoked
	}
	if !now.Before(sess.ExpiresAt) {
		return ErrSessionExpired
	}
	return nil
}

// RevokeSession marks sess revoked at time now if not already revoked.
func RevokeSession(sess Session, now time.Time) Session {
	if sess.RevokedAt == nil {
		t := now
		sess.RevokedAt = &t
	}
	return sess
}

package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/spiderb59/ringi/internal/reason"
)

// Method represents a closed set of second-factor authentication methods (mirrors DB CHECK and OpenAPI enum).
type Method string

// Closed second-factor Method constants.
const (
	MethodEmailOTP Method = "email_otp"
	MethodPasskey  Method = "passkey"
)

// Valid reports whether m is a recognised Method.
func (m Method) Valid() bool {
	switch m {
	case MethodEmailOTP, MethodPasskey:
		return true
	default:
		return false
	}
}

const (
	sessionTokenPrefix = "rses_"
	sessionHashDomain  = "ringi:session:"
	csrfHashDomain     = "ringi:csrf:v1:"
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

// Session mirrors a sessions row with hashed cookie token and hashed CSRF synchronizer token.
type Session struct {
	ID            string
	UserID        string
	TokenHash     []byte
	CSRFTokenHash []byte
	AuthMethod    Method
	UserAgent     string
	IPAddress     string
	LastSeenAt    time.Time
	ExpiresAt     time.Time
	RevokedAt     *time.Time
	CreatedAt     time.Time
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
	Reason  reason.Reason
	Params  reason.Params
	Message string
}

// EffectiveReason returns Reason when set, otherwise reason.InvalidValue.
func (e *ValidationError) EffectiveReason() reason.Reason {
	if e.Reason != "" {
		return e.Reason
	}
	return reason.InvalidValue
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

// HashCSRFToken returns the domain-separated SHA-256 digest of a CSRF token for storage and verification.
func HashCSRFToken(raw string) []byte {
	if raw == "" {
		return nil
	}
	sum := sha256.Sum256([]byte(csrfHashDomain + raw))
	return sum[:]
}

// DeriveCSRFToken deterministically derives a 256-bit CSRF token for sessionID from secret via HMAC-SHA256.
// Storing only HashCSRFToken(derived) in PostgreSQL protects tokens at rest while allowing GET /auth/me to
// re-deliver the exact token across browser reloads without plaintext DB storage.
func DeriveCSRFToken(secret []byte, sessionID string) string {
	if len(secret) == 0 || sessionID == "" {
		return ""
	}
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(csrfHashDomain + sessionID))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// VerifyCSRFTokenHash hashes provided and compares it with expectedHash in constant time.
func VerifyCSRFTokenHash(expectedHash []byte, provided string) bool {
	if len(expectedHash) != sha256.Size || provided == "" {
		return false
	}
	providedHash := HashCSRFToken(provided)
	return subtle.ConstantTimeCompare(expectedHash, providedHash) == 1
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
	method Method,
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
		ID:            id,
		UserID:        userID,
		TokenHash:     tokHash,
		CSRFTokenHash: HashCSRFToken(csrf),
		AuthMethod:    method,
		UserAgent:     userAgent,
		IPAddress:     ipAddress,
		LastSeenAt:    now,
		ExpiresAt:     now.Add(ttl),
		CreatedAt:     now,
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

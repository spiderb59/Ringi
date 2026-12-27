package auth

import (
	"crypto/sha256"
	"errors"
	"strings"
	"time"
)

// ThrottleScope identifies the closed set of auth_throttles.scope values (mirrors DB CHECK).
type ThrottleScope string

// Closed auth_throttles.scope constants.
const (
	ThrottleScopeLoginEmail         ThrottleScope = "login_email"
	ThrottleScopePasswordChangeUser ThrottleScope = "password_change_user"
)

// ErrAccountThrottled indicates the account/email scope is temporarily locked after repeated failures.
var ErrAccountThrottled = errors.New("too many attempts")

// ErrPasswordConflict indicates a concurrent password change won the CAS race.
var ErrPasswordConflict = errors.New("password was changed concurrently")

// ThrottlePolicy configures failure thresholds, rolling window, and lockout duration.
type ThrottlePolicy struct {
	MaxFailures  int
	Window       time.Duration
	LockDuration time.Duration
}

// DefaultThrottlePolicy returns the default per-account throttle policy (10 failures / 15m window / 15m lock).
func DefaultThrottlePolicy() ThrottlePolicy {
	return ThrottlePolicy{
		MaxFailures:  10,
		Window:       15 * time.Minute,
		LockDuration: 15 * time.Minute,
	}
}

// HashThrottleKey returns a domain-separated SHA-256 digest so raw emails are never stored in auth_throttles.
func HashThrottleKey(scope ThrottleScope, value string) []byte {
	normalized := strings.TrimSpace(value)
	if scope == ThrottleScopeLoginEmail {
		normalized = strings.ToLower(normalized)
	}
	sum := sha256.Sum256([]byte("ringi:throttle:" + string(scope) + ":" + normalized))
	return sum[:]
}

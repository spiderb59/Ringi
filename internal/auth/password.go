// Package auth implements argon2id password hashing, mandatory Email OTP 2FA challenges,
// pre-auth vs full-session isolation, CSRF token helpers, and the OTP mailer contract.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"

	"github.com/spiderb59/ringi/internal/reason"
)

// MinPasswordRunes is the minimum accepted rune length for new passwords (matches OpenAPI minLength: 12).
const MinPasswordRunes = 12

// MaxPasswordRunes is the maximum accepted rune length for passwords (matches OpenAPI maxLength: 256).
const MaxPasswordRunes = 256

// DefaultArgon2WaitTimeout caps how long a request waits for an Argon2id worker slot before returning busy.
const DefaultArgon2WaitTimeout = 2 * time.Second

// ErrPasswordHashBusy indicates all Argon2id concurrency slots are occupied past the wait timeout.
var ErrPasswordHashBusy = errors.New("authentication service busy")

// Argon2Limiter bounds concurrent Argon2id evaluations (each ~64 MiB) via a context-aware semaphore.
type Argon2Limiter struct {
	sem     chan struct{}
	timeout time.Duration
}

// NewArgon2Limiter constructs a concurrency limiter allowing at most maxConcurrent parallel Argon2id calls.
func NewArgon2Limiter(maxConcurrent int, waitTimeout time.Duration) *Argon2Limiter {
	if maxConcurrent < 1 {
		maxConcurrent = 1
	}
	if waitTimeout <= 0 {
		waitTimeout = DefaultArgon2WaitTimeout
	}
	return &Argon2Limiter{
		sem:     make(chan struct{}, maxConcurrent),
		timeout: waitTimeout,
	}
}

// Acquire reserves a slot, blocking up to timeout or until ctx is cancelled.
func (l *Argon2Limiter) Acquire(ctx context.Context) (func(), error) {
	if l == nil {
		return func() {}, nil
	}
	select {
	case l.sem <- struct{}{}:
		return func() { <-l.sem }, nil
	default:
	}

	timer := time.NewTimer(l.timeout)
	defer timer.Stop()

	select {
	case l.sem <- struct{}{}:
		return func() { <-l.sem }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
		return nil, ErrPasswordHashBusy
	}
}

// Argon2Params defines the cost parameters for argon2id password hashing.
type Argon2Params struct {
	MemoryKiB   uint32
	Iterations  uint32
	Parallelism uint8
	SaltLen     uint32
	KeyLen      uint32
}

// DefaultArgon2Params returns OWASP-recommended argon2id parameters (64 MiB, 2 iterations, 1 thread, 16-byte salt, 32-byte key).
func DefaultArgon2Params() Argon2Params {
	return Argon2Params{
		MemoryKiB:   64 * 1024,
		Iterations:  2,
		Parallelism: 1,
		SaltLen:     16,
		KeyLen:      32,
	}
}

// ValidateNewPassword enforces minimum and maximum length requirements on newly set passwords.
func ValidateNewPassword(password string) error {
	runes := utf8.RuneCountInString(password)
	if runes < MinPasswordRunes {
		return &ValidationError{
			Field:   "password",
			Reason:  reason.TooShort,
			Params:  reason.Params{"min": MinPasswordRunes},
			Message: fmt.Sprintf("must be at least %d characters", MinPasswordRunes),
		}
	}
	if runes > MaxPasswordRunes {
		return &ValidationError{
			Field:   "password",
			Reason:  reason.TooLong,
			Params:  reason.Params{"max": MaxPasswordRunes},
			Message: fmt.Sprintf("must be at most %d characters", MaxPasswordRunes),
		}
	}
	return nil
}

// HashPassword hashes password with argon2id using DefaultArgon2Params and returns a PHC-encoded string.
func HashPassword(password string) (string, error) {
	return HashPasswordWithParams(password, DefaultArgon2Params())
}

// HashPasswordWithParams hashes password with argon2id using caller-supplied cost parameters.
func HashPasswordWithParams(password string, p Argon2Params) (string, error) {
	if p.MemoryKiB == 0 || p.Iterations == 0 || p.Parallelism == 0 || p.SaltLen < 8 || p.KeyLen < 16 {
		return "", errors.New("invalid argon2id parameters")
	}
	salt := make([]byte, p.SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}
	key := argon2.IDKey([]byte(password), salt, p.Iterations, p.MemoryKiB, p.Parallelism, p.KeyLen)
	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		p.MemoryKiB,
		p.Iterations,
		p.Parallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

// VerifyPassword compares password against a PHC-encoded argon2id hash in constant time.
// Malformed stored hashes return (false, ErrMalformedPasswordHash) and never panic.
func VerifyPassword(password, encodedHash string) (bool, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return false, ErrMalformedPasswordHash
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, ErrMalformedPasswordHash
	}

	p, err := parseArgon2ParamSegment(parts[3])
	if err != nil {
		return false, ErrMalformedPasswordHash
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) == 0 {
		return false, ErrMalformedPasswordHash
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expected) == 0 || len(expected) > math.MaxUint32 {
		return false, ErrMalformedPasswordHash
	}

	// #nosec G115 -- bounds checked against math.MaxUint32 above.
	keyLen := uint32(len(expected))
	computed := argon2.IDKey([]byte(password), salt, p.Iterations, p.MemoryKiB, p.Parallelism, keyLen)
	return subtle.ConstantTimeCompare(computed, expected) == 1, nil
}

func parseArgon2ParamSegment(seg string) (Argon2Params, error) {
	kv := strings.Split(seg, ",")
	if len(kv) != 3 {
		return Argon2Params{}, ErrMalformedPasswordHash
	}
	var out Argon2Params
	for _, pair := range kv {
		k, v, ok := strings.Cut(pair, "=")
		if !ok {
			return Argon2Params{}, ErrMalformedPasswordHash
		}
		n, err := strconv.ParseUint(v, 10, 32)
		if err != nil || n == 0 {
			return Argon2Params{}, ErrMalformedPasswordHash
		}
		switch k {
		case "m":
			out.MemoryKiB = uint32(n)
		case "t":
			out.Iterations = uint32(n)
		case "p":
			if n > 255 {
				return Argon2Params{}, ErrMalformedPasswordHash
			}
			out.Parallelism = uint8(n)
		default:
			return Argon2Params{}, ErrMalformedPasswordHash
		}
	}
	if out.MemoryKiB == 0 || out.Iterations == 0 || out.Parallelism == 0 {
		return Argon2Params{}, ErrMalformedPasswordHash
	}
	return out, nil
}

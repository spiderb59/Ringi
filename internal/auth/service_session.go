package auth

import (
	"context"
	"strings"
	"time"
)

// SessionIssued carries a newly issued session token, expiry, remember-me policy, and completed 2FA method.
type SessionIssued struct {
	Token      SessionToken
	ExpiresAt  time.Time
	IssuedAt   time.Time
	RememberMe bool
	AuthMethod Method
}

// AuthenticateSession validates a raw session token (rejecting pre-auth tokens), verifies active user status,
// touches session telemetry best-effort, and returns the caller Principal.
func (s *Service) AuthenticateSession(ctx context.Context, rawToken string) (Principal, error) {
	if s == nil || s.sessions == nil || s.accounts == nil || strings.TrimSpace(rawToken) == "" {
		return Principal{}, ErrUnauthenticated
	}
	sess, userActive, err := s.sessions.GetSessionByToken(ctx, rawToken)
	if err != nil {
		return Principal{}, ErrUnauthenticated
	}
	if err := ValidateSession(sess, userActive, s.clock()); err != nil {
		return Principal{}, ErrUnauthenticated
	}
	profile, err := s.accounts.GetAuthenticatedProfile(ctx, sess.UserID)
	if err != nil || !profile.IsActive {
		return Principal{}, ErrUnauthenticated
	}

	// Deliberately ignore telemetry touch failure so transient write contention does not drop valid requests.
	_ = s.sessions.TouchSession(ctx, sess.ID)

	return Principal{
		UserID:        profile.ID,
		SessionID:     sess.ID,
		CSRFTokenHash: sess.CSRFTokenHash,
		AuthMethod:    sess.AuthMethod,
		Roles:         profile.Roles,
		Permissions:   profile.Permissions,
	}, nil
}

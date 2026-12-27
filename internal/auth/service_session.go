package auth

import (
	"context"
	"log/slog"
	"strings"
	"time"
)

// sessionTouchInterval throttles best-effort last_seen_at updates to reduce write contention.
const sessionTouchInterval = time.Minute

// SessionIssued carries a newly issued session token, expiry, remember-me policy, and completed 2FA method.
type SessionIssued struct {
	Token      SessionToken
	ExpiresAt  time.Time
	IssuedAt   time.Time
	RememberMe bool
	AuthMethod Method
}

// AuthenticateSession validates a raw session token (rejecting pre-auth tokens), verifies active user status,
// touches session telemetry best-effort (throttled to sessionTouchInterval), and returns the caller Principal.
func (s *Service) AuthenticateSession(ctx context.Context, rawToken string) (Principal, error) {
	if s == nil || s.sessions == nil || s.accounts == nil || strings.TrimSpace(rawToken) == "" {
		return Principal{}, ErrUnauthenticated
	}
	now := s.clock()
	sess, userActive, err := s.sessions.GetSessionByToken(ctx, rawToken)
	if err != nil {
		return Principal{}, ErrUnauthenticated
	}
	if err := ValidateSession(sess, userActive, now); err != nil {
		return Principal{}, ErrUnauthenticated
	}
	profile, err := s.accounts.GetAuthenticatedProfile(ctx, sess.UserID)
	if err != nil || !profile.IsActive {
		return Principal{}, ErrUnauthenticated
	}

	// Best-effort telemetry touch: throttle writes to 1 minute and log failures structurally
	// so transient write contention never drops valid requests or fails silently.
	if sess.LastSeenAt.IsZero() || now.Sub(sess.LastSeenAt) >= sessionTouchInterval {
		if err := s.sessions.TouchSession(ctx, sess.ID); err != nil {
			slog.WarnContext(ctx, "failed to touch session last_seen_at",
				slog.String("session_id", sess.ID),
				slog.String("user_id", sess.UserID),
				slog.Any("err", err),
			)
		}
	}

	return Principal{
		UserID:        profile.ID,
		SessionID:     sess.ID,
		CSRFTokenHash: sess.CSRFTokenHash,
		AuthMethod:    sess.AuthMethod,
		Roles:         profile.Roles,
		Permissions:   profile.Permissions,
	}, nil
}

package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// LoginResult carries the 2fa_pending challenge token, expiry, and available 2FA methods after primary login.
type LoginResult struct {
	PreAuthToken     PreAuthToken
	AvailableMethods []Method
	EmailOTPSent     bool
	ExpiresAt        time.Time
	IssuedAt         time.Time
}

// Login verifies primary email/password credentials with timing parity, issues a 2fa_pending Email OTP challenge,
// delivers the verification email, and records audit events.
func (s *Service) Login(ctx context.Context, email, password string) (LoginResult, error) {
	trimmedEmail := strings.TrimSpace(email)
	now := s.clock()
	throttleKey := HashThrottleKey(ThrottleScopeLoginEmail, trimmedEmail)
	if s.throttles != nil {
		locked, _, err := s.throttles.IsThrottled(ctx, ThrottleScopeLoginEmail, throttleKey, now)
		if err != nil {
			return LoginResult{}, err
		}
		if locked {
			s.recordAuditBestEffort(ctx, AuditEntry{
				EventType:  "auth.login_throttled",
				EntityType: "user",
				EntityID:   NilAuditEntityID,
				Metadata:   map[string]any{"scope": string(ThrottleScopeLoginEmail)},
			})
			return LoginResult{}, ErrAccountThrottled
		}
	}

	recordFailure := func() {
		if s.throttles == nil {
			return
		}
		_, lockedUntil, tErr := s.throttles.RecordThrottleFailure(ctx, ThrottleScopeLoginEmail, throttleKey, now, s.throttlePolicy)
		if tErr != nil {
			s.logger.ErrorContext(ctx, "failed to record login throttle failure", "error", tErr)
			return
		}
		if lockedUntil != nil {
			s.recordAuditBestEffort(ctx, AuditEntry{
				EventType:  "auth.login_throttled",
				EntityType: "user",
				EntityID:   NilAuditEntityID,
				Metadata:   map[string]any{"scope": string(ThrottleScopeLoginEmail)},
			})
		}
	}

	user, err := s.loginUsers.GetAuthUserByEmail(ctx, trimmedEmail)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			if dummy := s.getDummyPasswordHash(); dummy != "" {
				// Deliberate dummy argon2id check (bounded by semaphore) so unknown-email timing matches known accounts.
				release, lErr := s.argon2Limiter.Acquire(ctx)
				if lErr != nil {
					return LoginResult{}, lErr
				}
				_, _ = VerifyPassword(password, dummy)
				release()
			}
			recordFailure()
			s.recordAuditBestEffort(ctx, AuditEntry{
				EventType:  "auth.login_failed",
				EntityType: "user",
				EntityID:   NilAuditEntityID,
				Metadata:   map[string]any{"reason": "user_not_found"},
			})
			return LoginResult{}, ErrInvalidCredentials
		}
		return LoginResult{}, err
	}

	release, lErr := s.argon2Limiter.Acquire(ctx)
	if lErr != nil {
		return LoginResult{}, lErr
	}
	ok, vErr := VerifyPassword(password, user.PasswordHash)
	release()
	if vErr != nil || !ok || !user.IsActive {
		reason := "bad_password"
		if !user.IsActive {
			reason = "user_inactive"
		}
		recordFailure()
		s.recordAuditBestEffort(ctx, AuditEntry{
			ActorID:      user.ID,
			DepartmentID: user.DepartmentID,
			EventType:    "auth.login_failed",
			EntityType:   "user",
			EntityID:     user.ID,
			Metadata:     map[string]any{"reason": reason},
		})
		return LoginResult{}, ErrInvalidCredentials
	}

	if s.throttles != nil {
		if err := s.throttles.ResetThrottle(ctx, ThrottleScopeLoginEmail, throttleKey); err != nil {
			s.logger.ErrorContext(ctx, "failed to reset login throttle", "error", err)
		}
	}

	chID, err := s.newID()
	if err != nil {
		return LoginResult{}, err
	}
	ch, preTok, code, err := IssueEmailOTPChallenge(chID, user.ID, s.clock, s.otpPolicy)
	if err != nil {
		return LoginResult{}, err
	}
	if err := s.otpChallenges.CreateEmailOTPChallenge(ctx, ch); err != nil {
		return LoginResult{}, err
	}

	displayName := user.DisplayNameJA
	if user.Locale == "en" && user.DisplayNameEN != "" {
		displayName = user.DisplayNameEN
	}
	if s.mailer != nil {
		if err := SendLoginOTP(ctx, s.mailer, EmailOTPMessage{
			ToEmail:     user.Email,
			DisplayName: displayName,
			Locale:      user.Locale,
			Code:        code,
			ExpiresAt:   ch.ExpiresAt,
		}); err != nil {
			return LoginResult{}, fmt.Errorf("deliver login email otp: %w", err)
		}
	}

	s.recordAuditBestEffort(ctx, AuditEntry{
		ActorID:      user.ID,
		DepartmentID: user.DepartmentID,
		EventType:    "auth.challenge_issued",
		EntityType:   "auth_challenge",
		EntityID:     ch.ID,
		Metadata: map[string]any{
			"passkey_available": user.PasskeyCount > 0,
		},
	})

	methods := make([]Method, 0, 2)
	if user.PasskeyCount > 0 {
		methods = append(methods, MethodPasskey)
	}
	methods = append(methods, MethodEmailOTP)

	return LoginResult{
		PreAuthToken:     preTok,
		AvailableMethods: methods,
		EmailOTPSent:     s.mailer != nil,
		ExpiresAt:        ch.ExpiresAt,
		IssuedAt:         s.clock(),
	}, nil
}

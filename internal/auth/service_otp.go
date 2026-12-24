package auth

import (
	"context"
	"fmt"
	"time"
)

// VerifyEmailOTPInput carries pre-auth token, 6-digit OTP code, and client metadata for session issuance.
type VerifyEmailOTPInput struct {
	PreAuthToken PreAuthToken
	Code         string
	UserAgent    string
	IPAddress    string
}

// ResendOTPResult summarizes a rotated Email OTP delivery and next cooldown timestamp.
type ResendOTPResult struct {
	EmailOTPSent      bool
	ExpiresAt         time.Time
	ResendAvailableAt time.Time
}

// VerifyEmailOTP validates a 6-digit Email OTP against the active pre-auth challenge and atomically upgrades to a session.
func (s *Service) VerifyEmailOTP(ctx context.Context, in VerifyEmailOTPInput) (SessionIssued, error) {
	ch, err := s.otpChallenges.GetEmailOTPChallengeByToken(ctx, in.PreAuthToken)
	if err != nil {
		return SessionIssued{}, ErrInvalidChallenge
	}

	now := s.clock()
	if ch.Kind != ChallengeKindEmailOTP {
		return SessionIssued{}, ErrInvalidChallengeKind
	}
	if ch.ConsumedAt != nil {
		s.recordAuditBestEffort(ctx, AuditEntry{
			ActorID:    ch.UserID,
			EventType:  "auth.2fa_failed",
			EntityType: "auth_challenge",
			EntityID:   ch.ID,
			Metadata: map[string]any{
				"method": string(MethodEmailOTP),
				"reason": ErrChallengeConsumed.Error(),
			},
		})
		return SessionIssued{}, ErrChallengeConsumed
	}
	if !now.Before(ch.ExpiresAt) {
		s.recordAuditBestEffort(ctx, AuditEntry{
			ActorID:    ch.UserID,
			EventType:  "auth.2fa_failed",
			EntityType: "auth_challenge",
			EntityID:   ch.ID,
			Metadata: map[string]any{
				"method": string(MethodEmailOTP),
				"reason": ErrChallengeExpired.Error(),
			},
		})
		return SessionIssued{}, ErrChallengeExpired
	}

	// Reserve an attempt slot atomically BEFORE comparing the code so parallel guesses cannot
	// race past MaxAttempts. Any store error fails closed.
	if s.otpAttempts != nil {
		attempts, maxAttempts, rErr := s.otpAttempts.ReserveOTPAttempt(ctx, ch.ID)
		if rErr != nil {
			s.recordAuditBestEffort(ctx, AuditEntry{
				ActorID:    ch.UserID,
				EventType:  "auth.2fa_failed",
				EntityType: "auth_challenge",
				EntityID:   ch.ID,
				Metadata: map[string]any{
					"method": string(MethodEmailOTP),
					"reason": rErr.Error(),
				},
			})
			return SessionIssued{}, rErr
		}
		ch.Attempts = attempts - 1
		ch.MaxAttempts = maxAttempts
	}

	verifiedCh, vErr := VerifyEmailOTP(ch, in.Code, now)
	if vErr != nil {
		s.recordAuditBestEffort(ctx, AuditEntry{
			ActorID:    ch.UserID,
			EventType:  "auth.2fa_failed",
			EntityType: "auth_challenge",
			EntityID:   ch.ID,
			Metadata: map[string]any{
				"method":       string(MethodEmailOTP),
				"attempts":     verifiedCh.Attempts,
				"max_attempts": verifiedCh.MaxAttempts,
				"reason":       vErr.Error(),
			},
		})
		return SessionIssued{}, vErr
	}

	sessID, err := s.newID()
	if err != nil {
		return SessionIssued{}, err
	}
	sess, rawSessTok, err := NewSession(
		sessID,
		ch.UserID,
		MethodEmailOTP,
		in.UserAgent,
		in.IPAddress,
		s.clock,
		s.sessionTTL,
	)
	if err != nil {
		return SessionIssued{}, err
	}
	if len(s.csrfSecret) > 0 {
		sess.CSRFTokenHash = HashCSRFToken(s.CSRFTokenForSession(sess.ID))
	}
	if _, err := s.sessionIssuer.ConsumeChallengeAndCreateSession(ctx, verifiedCh.ID, sess, ""); err != nil {
		return SessionIssued{}, err
	}

	return SessionIssued{
		Token:      rawSessTok,
		ExpiresAt:  sess.ExpiresAt,
		IssuedAt:   now,
		RememberMe: false,
		AuthMethod: MethodEmailOTP,
	}, nil
}

// ResendEmailOTP enforces resend cooldowns, rotates the challenge OTP digest, sends the new code, and audits the resend.
func (s *Service) ResendEmailOTP(ctx context.Context, preTok PreAuthToken) (ResendOTPResult, error) {
	ch, err := s.otpChallenges.GetEmailOTPChallengeByToken(ctx, preTok)
	if err != nil {
		return ResendOTPResult{}, ErrInvalidChallenge
	}

	now := s.clock()
	if !now.Before(ch.ExpiresAt) {
		return ResendOTPResult{}, ErrChallengeExpired
	}
	rotated, newCode, err := ResendEmailOTP(ch, now, s.otpPolicy)
	if err != nil {
		return ResendOTPResult{}, err
	}

	profile, err := s.accounts.GetAuthenticatedProfile(ctx, ch.UserID)
	if err != nil || !profile.IsActive {
		return ResendOTPResult{}, ErrUnauthenticated
	}
	if err := s.otpChallenges.SaveRotatedEmailOTPChallenge(ctx, rotated); err != nil {
		return ResendOTPResult{}, err
	}

	displayName := profile.DisplayNameJA
	if profile.Locale == "en" && profile.DisplayNameEN != "" {
		displayName = profile.DisplayNameEN
	}
	if s.mailer != nil {
		if err := SendLoginOTP(ctx, s.mailer, EmailOTPMessage{
			ToEmail:     profile.Email,
			DisplayName: displayName,
			Locale:      profile.Locale,
			Code:        newCode,
			ExpiresAt:   rotated.ExpiresAt,
		}); err != nil {
			return ResendOTPResult{}, fmt.Errorf("resend login email otp: %w", err)
		}
	}

	s.recordAuditBestEffort(ctx, AuditEntry{
		ActorID:      profile.ID,
		DepartmentID: profile.DepartmentID,
		EventType:    "auth.otp_resent",
		EntityType:   "auth_challenge",
		EntityID:     rotated.ID,
		Metadata: map[string]any{
			"resend_count": rotated.ResendCount,
		},
	})

	return ResendOTPResult{
		EmailOTPSent:      s.mailer != nil,
		ExpiresAt:         rotated.ExpiresAt,
		ResendAvailableAt: now.Add(s.otpPolicy.ResendCooldown),
	}, nil
}

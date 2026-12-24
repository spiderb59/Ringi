package auth

import "context"

// ChangePasswordInput carries the caller ID, current session ID, and current/new plaintext passwords.
type ChangePasswordInput struct {
	UserID           string
	CurrentSessionID string
	CurrentPassword  string
	NewPassword      string
}

// GetActiveProfile loads userID's authenticated profile and rejects inactive accounts with ErrUnauthenticated.
func (s *Service) GetActiveProfile(ctx context.Context, userID string) (AuthenticatedProfile, error) {
	profile, err := s.accounts.GetAuthenticatedProfile(ctx, userID)
	if err != nil {
		return AuthenticatedProfile{}, err
	}
	if !profile.IsActive {
		return AuthenticatedProfile{}, ErrUnauthenticated
	}
	return profile, nil
}

// ChangePassword verifies currentPassword (auditing failures), hashes newPassword, and updates credentials
// with CAS protection while revoking other sessions.
func (s *Service) ChangePassword(ctx context.Context, in ChangePasswordInput) error {
	if err := ValidateNewPassword(in.NewPassword); err != nil {
		return err
	}
	now := s.clock()
	throttleKey := HashThrottleKey(ThrottleScopePasswordChangeUser, in.UserID)
	if s.throttles != nil {
		locked, _, err := s.throttles.IsThrottled(ctx, ThrottleScopePasswordChangeUser, throttleKey, now)
		if err != nil {
			return err
		}
		if locked {
			s.recordAuditBestEffort(ctx, AuditEntry{
				ActorID:    in.UserID,
				EventType:  "auth.login_throttled",
				EntityType: "user",
				EntityID:   in.UserID,
				Metadata:   map[string]any{"scope": string(ThrottleScopePasswordChangeUser)},
			})
			return ErrAccountThrottled
		}
	}

	profile, err := s.accounts.GetAuthenticatedProfile(ctx, in.UserID)
	if err != nil {
		return err
	}
	userCreds, err := s.loginUsers.GetAuthUserByEmail(ctx, profile.Email)
	if err != nil {
		return err
	}
	releaseVerify, lErr := s.argon2Limiter.Acquire(ctx)
	if lErr != nil {
		return lErr
	}
	ok, vErr := VerifyPassword(in.CurrentPassword, userCreds.PasswordHash)
	releaseVerify()
	if vErr != nil || !ok {
		if s.throttles != nil {
			_, lockedUntil, tErr := s.throttles.RecordThrottleFailure(ctx, ThrottleScopePasswordChangeUser, throttleKey, now, s.throttlePolicy)
			if tErr != nil {
				s.logger.ErrorContext(ctx, "failed to record password change throttle failure", "error", tErr)
			} else if lockedUntil != nil {
				s.recordAuditBestEffort(ctx, AuditEntry{
					ActorID:      in.UserID,
					DepartmentID: profile.DepartmentID,
					EventType:    "auth.login_throttled",
					EntityType:   "user",
					EntityID:     in.UserID,
					Metadata:     map[string]any{"scope": string(ThrottleScopePasswordChangeUser)},
				})
			}
		}
		s.recordAuditBestEffort(ctx, AuditEntry{
			ActorID:      in.UserID,
			DepartmentID: profile.DepartmentID,
			EventType:    "auth.password_change_failed",
			EntityType:   "user",
			EntityID:     in.UserID,
		})
		return ErrInvalidCredentials
	}

	releaseHash, lErr := s.argon2Limiter.Acquire(ctx)
	if lErr != nil {
		return lErr
	}
	newHash, err := s.hashPassword(in.NewPassword)
	releaseHash()
	if err != nil {
		return err
	}
	if _, err := s.accounts.ChangeUserPassword(ctx, in.UserID, in.CurrentSessionID, userCreds.PasswordHash, newHash); err != nil {
		return err
	}
	if s.throttles != nil {
		if err := s.throttles.ResetThrottle(ctx, ThrottleScopePasswordChangeUser, throttleKey); err != nil {
			s.logger.ErrorContext(ctx, "failed to reset password change throttle", "error", err)
		}
	}
	return nil
}

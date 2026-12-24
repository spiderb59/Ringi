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

// ChangePassword verifies currentPassword (auditing failures), hashes newPassword, and updates credentials while revoking other sessions.
func (s *Service) ChangePassword(ctx context.Context, in ChangePasswordInput) error {
	if err := ValidateNewPassword(in.NewPassword); err != nil {
		return err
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
	_, err = s.accounts.ChangeUserPassword(ctx, in.UserID, in.CurrentSessionID, newHash)
	return err
}

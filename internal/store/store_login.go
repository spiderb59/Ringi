package store

import (
	"context"
	"fmt"
	"strings"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
)

// AuthUserRecord aliases auth.UserRecord so AuthStore satisfies domain LoginUserStore directly.
type AuthUserRecord = auth.UserRecord

// GetAuthUserByEmail looks up a user by case-insensitive email along with enrolled Passkey count.
func (s *AuthStore) GetAuthUserByEmail(ctx context.Context, email string) (AuthUserRecord, error) {
	trimmed := strings.TrimSpace(email)
	if trimmed == "" {
		return AuthUserRecord{}, ErrNotFound
	}
	u, err := s.q.GetUserByEmail(ctx, trimmed)
	if err != nil {
		return AuthUserRecord{}, translateConstraintError(err, false)
	}
	passkeys, err := s.q.CountWebAuthnCredentialsByUser(ctx, u.ID)
	if err != nil {
		return AuthUserRecord{}, fmt.Errorf("count user passkeys: %w", translateConstraintError(err, false))
	}
	return AuthUserRecord{
		ID:            u.ID.String(),
		Email:         u.Email,
		PasswordHash:  u.PasswordHash,
		DisplayNameJA: u.DisplayNameJa,
		DisplayNameEN: u.DisplayNameEn,
		DepartmentID:  u.DepartmentID.String(),
		Tier:          org.Tier(u.DepartmentTier),
		Locale:        u.Locale,
		IsActive:      u.IsActive,
		PasskeyCount:  int(passkeys),
	}, nil
}

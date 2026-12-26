package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

// Closed UI locale codes matching users.locale CHECK constraint and OpenAPI Locale enum.
const (
	LocaleJA = "ja"
	LocaleEN = "en"
)

// AuthenticatedProfile aliases auth.AuthenticatedProfile so AuthStore satisfies domain AccountStore directly.
type AuthenticatedProfile = auth.AuthenticatedProfile

// GetAuthenticatedProfile loads the full user profile, department metadata, RBAC roles/permissions, and Passkey count.
func (s *AuthStore) GetAuthenticatedProfile(ctx context.Context, userID string) (AuthenticatedProfile, error) {
	uid, err := ParseUUID(userID)
	if err != nil {
		return AuthenticatedProfile{}, ErrNotFound
	}
	u, err := s.q.GetUserByID(ctx, uid)
	if err != nil {
		return AuthenticatedProfile{}, translateConstraintError(err, false)
	}
	dept, err := s.q.GetDepartmentByID(ctx, u.DepartmentID)
	if err != nil {
		return AuthenticatedProfile{}, translateConstraintError(err, false)
	}
	roles, err := s.q.ListRolesByUser(ctx, uid)
	if err != nil {
		return AuthenticatedProfile{}, fmt.Errorf("list user roles: %w", translateConstraintError(err, false))
	}
	permCodes, err := s.q.ListPermissionCodesByUser(ctx, uid)
	if err != nil {
		return AuthenticatedProfile{}, fmt.Errorf("list user permissions: %w", translateConstraintError(err, false))
	}
	passkeys, err := s.q.CountWebAuthnCredentialsByUser(ctx, uid)
	if err != nil {
		return AuthenticatedProfile{}, fmt.Errorf("count user passkeys: %w", translateConstraintError(err, false))
	}

	roleCodes := make([]string, 0, len(roles))
	for _, r := range roles {
		roleCodes = append(roleCodes, r.Code)
	}
	perms := make([]org.Permission, 0, len(permCodes))
	for _, code := range permCodes {
		perms = append(perms, org.Permission(code))
	}

	return AuthenticatedProfile{
		ID:                u.ID.String(),
		Email:             u.Email,
		DisplayNameJA:     u.DisplayNameJa,
		DisplayNameEN:     u.DisplayNameEn,
		DepartmentID:      u.DepartmentID.String(),
		DepartmentCode:    dept.Code,
		DepartmentNameJA:  dept.NameJa,
		DepartmentNameEN:  dept.NameEn,
		Tier:              org.Tier(u.DepartmentTier),
		IsFinanceApprover: u.IsFinanceApprover,
		Locale:            u.Locale,
		IsActive:          u.IsActive,
		Roles:             roleCodes,
		Permissions:       perms,
		PasskeyCount:      int(passkeys),
	}, nil
}

// ChangeUserPassword updates password_hash with CAS protection against expectedOldHash, revokes other active sessions,
// and logs auth.password_changed atomically. Returns auth.ErrPasswordConflict without revoking sessions on mismatch.
func (s *AuthStore) ChangeUserPassword(ctx context.Context, userID, currentSessionID, expectedOldHash, newPasswordHash string) (int, error) {
	uid, err := ParseUUID(userID)
	if err != nil {
		return 0, ErrNotFound
	}
	if strings.TrimSpace(newPasswordHash) == "" {
		return 0, &auth.ValidationError{Field: "new_password", Message: "password hash is required"}
	}

	var currentSID pgtype.UUID
	var hasCurrentSession bool
	if currentSessionID != "" {
		currentSID, err = ParseUUID(currentSessionID)
		if err != nil {
			return 0, auth.ErrInvalidSessionToken
		}
		hasCurrentSession = true
	}

	var revoked int
	err = s.withTx(ctx, func(q storeQueries) error {
		affected, err := q.UpdateUserPasswordHash(ctx, dbgen.UpdateUserPasswordHashParams{
			ID:             uid,
			PasswordHash:   newPasswordHash,
			PasswordHash_2: expectedOldHash,
		})
		if err != nil {
			return err
		}
		if affected == 0 {
			return auth.ErrPasswordConflict
		}

		var count int64
		if hasCurrentSession {
			count, err = q.RevokeOtherUserSessions(ctx, dbgen.RevokeOtherUserSessionsParams{
				UserID: uid,
				ID:     currentSID,
			})
		} else {
			count, err = q.RevokeAllUserSessions(ctx, uid)
		}
		if err != nil {
			return err
		}
		revoked = int(count)

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    userID,
			EventType:  "auth.password_changed",
			EntityType: "user",
			EntityID:   userID,
			Metadata: map[string]any{
				"revoked_other_sessions": revoked,
			},
		})
	})
	if err != nil {
		return 0, translateConstraintError(err, false)
	}
	return revoked, nil
}

// UpdateUserPreferences updates the user's UI locale and logs user.preferences_updated atomically.
func (s *AuthStore) UpdateUserPreferences(ctx context.Context, userID, locale string) (time.Time, error) {
	uid, err := ParseUUID(userID)
	if err != nil {
		return time.Time{}, ErrNotFound
	}
	if !isValidLocale(locale) {
		return time.Time{}, &auth.ValidationError{Field: "locale", Message: "must be ja or en"}
	}

	var updatedAt time.Time
	err = s.withTx(ctx, func(q storeQueries) error {
		row, err := q.UpdateUserLocale(ctx, dbgen.UpdateUserLocaleParams{
			ID:     uid,
			Locale: locale,
		})
		if err != nil {
			return err
		}
		updatedAt = row.UpdatedAt.Time
		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    userID,
			EventType:  "user.preferences_updated",
			EntityType: "user",
			EntityID:   userID,
			Metadata: map[string]any{
				"locale": locale,
			},
		})
	})
	if err != nil {
		return time.Time{}, translateConstraintError(err, false)
	}
	return updatedAt, nil
}

func isValidLocale(locale string) bool {
	return locale == LocaleJA || locale == LocaleEN
}

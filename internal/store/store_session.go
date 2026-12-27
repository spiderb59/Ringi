package store

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

// ConsumeChallengeAndCreateSession atomically marks challengeID consumed, verifies user active status, inserts sess, and logs auth.login_succeeded.
func (s *AuthStore) ConsumeChallengeAndCreateSession(
	ctx context.Context,
	challengeID string,
	sess auth.Session,
	departmentID string,
) (auth.Session, error) {
	if !sess.AuthMethod.Valid() {
		return auth.Session{}, auth.ErrInvalidAuthMethod
	}
	chUUID, err := ParseUUID(challengeID)
	if err != nil {
		return auth.Session{}, auth.ErrInvalidChallenge
	}
	sessUUID, err := ParseUUID(sess.ID)
	if err != nil {
		return auth.Session{}, &auth.ValidationError{Field: "session_id", Message: "invalid uuid"}
	}
	userUUID, err := ParseUUID(sess.UserID)
	if err != nil {
		return auth.Session{}, &auth.ValidationError{Field: "user_id", Message: "invalid uuid"}
	}

	var stored auth.Session
	err = s.withTx(ctx, func(q storeQueries) error {
		affected, err := q.ConsumeAuthChallenge(ctx, chUUID)
		if err != nil {
			return err
		}
		if affected == 0 {
			return auth.ErrChallengeConsumed
		}

		u, err := q.GetUserByID(ctx, userUUID)
		if err != nil {
			return err
		}
		if !u.IsActive {
			return auth.ErrUserInactive
		}

		deptID := departmentID
		if deptID == "" {
			deptID = u.DepartmentID.String()
		}

		row, err := q.CreateSession(ctx, dbgen.CreateSessionParams{
			ID:            sessUUID,
			UserID:        userUUID,
			TokenHash:     slices.Clone(sess.TokenHash),
			CsrfTokenHash: slices.Clone(sess.CSRFTokenHash),
			AuthMethod:    string(sess.AuthMethod),
			UserAgent:     sess.UserAgent,
			IpAddress:     sess.IPAddress,
			ExpiresAt:     toTimestamptz(sess.ExpiresAt),
		})
		if err != nil {
			return err
		}
		stored = toDomainSession(row)

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:      sess.UserID,
			DepartmentID: deptID,
			EventType:    "auth.login_succeeded",
			EntityType:   "session",
			EntityID:     stored.ID,
			Metadata: map[string]any{
				"auth_method": string(sess.AuthMethod),
			},
		})
	})
	if err != nil {
		return auth.Session{}, translateConstraintError(err, false)
	}
	return stored, nil
}

// GetSessionByToken hashes rawToken (rejecting pre-auth tokens) and returns the stored session plus user active state.
func (s *AuthStore) GetSessionByToken(ctx context.Context, rawToken string) (auth.Session, bool, error) {
	tokHash, err := auth.HashSessionToken(rawToken)
	if err != nil {
		return auth.Session{}, false, err
	}
	row, err := s.q.GetSessionWithUserStatusByTokenHash(ctx, tokHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.Session{}, false, auth.ErrInvalidSessionToken
	}
	if err != nil {
		return auth.Session{}, false, translateConstraintError(err, false)
	}
	sess := auth.Session{
		ID:            row.ID.String(),
		UserID:        row.UserID.String(),
		TokenHash:     slices.Clone(row.TokenHash),
		CSRFTokenHash: slices.Clone(row.CsrfTokenHash),
		AuthMethod:    auth.Method(row.AuthMethod),
		UserAgent:     row.UserAgent,
		IPAddress:     row.IpAddress,
		LastSeenAt:    row.LastSeenAt.Time,
		ExpiresAt:     row.ExpiresAt.Time,
		RevokedAt:     timestamptzPtr(row.RevokedAt),
		CreatedAt:     row.CreatedAt.Time,
	}
	return sess, row.UserIsActive, nil
}

// TouchSession updates last_seen_at for an active session.
func (s *AuthStore) TouchSession(ctx context.Context, sessionID string) error {
	sid, err := ParseUUID(sessionID)
	if err != nil {
		return auth.ErrInvalidSessionToken
	}
	return translateConstraintError(s.q.TouchSession(ctx, sid), false)
}

// RevokeSession marks sessionID revoked and appends auth.logout atomically.
func (s *AuthStore) RevokeSession(ctx context.Context, sessionID, actorID string) error {
	sid, err := ParseUUID(sessionID)
	if err != nil {
		return auth.ErrInvalidSessionToken
	}
	err = s.withTx(ctx, func(q storeQueries) error {
		affected, err := q.RevokeSession(ctx, sid)
		if err != nil {
			return err
		}
		if affected == 0 {
			return nil
		}
		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    actorID,
			EventType:  "auth.logout",
			EntityType: "session",
			EntityID:   sessionID,
		})
	})
	return translateConstraintError(err, false)
}

// AdminRevokeUserSessions revokes all active sessions for targetUserID and logs security.sessions_revoked atomically.
func (s *AuthStore) AdminRevokeUserSessions(ctx context.Context, targetUserID, actorID string) (int, error) {
	targetUUID, err := ParseUUID(targetUserID)
	if err != nil {
		return 0, ErrNotFound
	}

	var revoked int
	err = s.withTx(ctx, func(q storeQueries) error {
		u, err := q.GetUserByID(ctx, targetUUID)
		if err != nil {
			return err
		}
		n, err := q.RevokeAllUserSessions(ctx, targetUUID)
		if err != nil {
			return err
		}
		revoked = int(n)
		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:      actorID,
			DepartmentID: u.DepartmentID.String(),
			EventType:    "security.sessions_revoked",
			EntityType:   "user",
			EntityID:     targetUserID,
			Metadata: map[string]any{
				"revoked_count": revoked,
			},
		})
	})
	if err != nil {
		return 0, translateConstraintError(err, false)
	}
	return revoked, nil
}
func toDomainSession(row dbgen.CreateSessionRow) auth.Session {
	return auth.Session{
		ID:            row.ID.String(),
		UserID:        row.UserID.String(),
		TokenHash:     slices.Clone(row.TokenHash),
		CSRFTokenHash: slices.Clone(row.CsrfTokenHash),
		AuthMethod:    auth.Method(row.AuthMethod),
		UserAgent:     row.UserAgent,
		IPAddress:     row.IpAddress,
		LastSeenAt:    row.LastSeenAt.Time,
		ExpiresAt:     row.ExpiresAt.Time,
		RevokedAt:     timestamptzPtr(row.RevokedAt),
		CreatedAt:     row.CreatedAt.Time,
	}
}

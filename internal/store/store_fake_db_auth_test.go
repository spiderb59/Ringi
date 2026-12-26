package store

import (
	"bytes"
	"context"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

func (db *fakeStoreDB) CreateWebAuthnCredential(_ context.Context, arg dbgen.CreateWebAuthnCredentialParams) (dbgen.WebauthnCredential, error) {
	for _, existing := range db.passkeys {
		if bytes.Equal(existing.CredentialID, arg.CredentialID) {
			return dbgen.WebauthnCredential{}, &pgconn.PgError{Code: "23505", ConstraintName: "webauthn_credentials_credential_id_key"}
		}
	}
	c := dbgen.WebauthnCredential{
		ID:              arg.ID,
		UserID:          arg.UserID,
		CredentialID:    slices.Clone(arg.CredentialID),
		PublicKey:       slices.Clone(arg.PublicKey),
		SignCount:       arg.SignCount,
		Aaguid:          arg.Aaguid,
		AttestationType: arg.AttestationType,
		Transports:      slices.Clone(arg.Transports),
		BackupEligible:  arg.BackupEligible,
		BackupState:     arg.BackupState,
		Label:           arg.Label,
		CreatedAt:       db.ts(db.now),
		UpdatedAt:       db.ts(db.now),
	}
	db.passkeys[arg.ID] = c
	return c, nil
}

func (db *fakeStoreDB) GetWebAuthnCredentialByIDForUser(_ context.Context, arg dbgen.GetWebAuthnCredentialByIDForUserParams) (dbgen.WebauthnCredential, error) {
	c, ok := db.passkeys[arg.ID]
	if !ok || c.UserID != arg.UserID {
		return dbgen.WebauthnCredential{}, pgx.ErrNoRows
	}
	return c, nil
}

func (db *fakeStoreDB) ListWebAuthnCredentialsByUser(_ context.Context, userID pgtype.UUID) ([]dbgen.WebauthnCredential, error) {
	var out []dbgen.WebauthnCredential
	for _, c := range db.passkeys {
		if c.UserID == userID {
			out = append(out, c)
		}
	}
	return out, nil
}

func (db *fakeStoreDB) CountWebAuthnCredentialsByUser(_ context.Context, userID pgtype.UUID) (int64, error) {
	var n int64
	for _, c := range db.passkeys {
		if c.UserID == userID {
			n++
		}
	}
	return n, nil
}

func (db *fakeStoreDB) CountWebAuthnCredentialsByUsers(_ context.Context, userIDs []pgtype.UUID) ([]dbgen.CountWebAuthnCredentialsByUsersRow, error) {
	want := make(map[pgtype.UUID]struct{}, len(userIDs))
	for _, id := range userIDs {
		want[id] = struct{}{}
	}
	counts := make(map[pgtype.UUID]int64)
	for _, c := range db.passkeys {
		if _, ok := want[c.UserID]; ok {
			counts[c.UserID]++
		}
	}
	out := make([]dbgen.CountWebAuthnCredentialsByUsersRow, 0, len(counts))
	for uid, n := range counts {
		out = append(out, dbgen.CountWebAuthnCredentialsByUsersRow{UserID: uid, PasskeyCount: n})
	}
	return out, nil
}

func (db *fakeStoreDB) UpdateWebAuthnCredentialLabelForUser(_ context.Context, arg dbgen.UpdateWebAuthnCredentialLabelForUserParams) (dbgen.UpdateWebAuthnCredentialLabelForUserRow, error) {
	c, ok := db.passkeys[arg.ID]
	if !ok || c.UserID != arg.UserID {
		return dbgen.UpdateWebAuthnCredentialLabelForUserRow{}, pgx.ErrNoRows
	}
	c.Label = arg.Label
	c.UpdatedAt = db.ts(db.now)
	db.passkeys[arg.ID] = c
	return dbgen.UpdateWebAuthnCredentialLabelForUserRow{ID: c.ID, UserID: c.UserID, Label: c.Label, UpdatedAt: c.UpdatedAt}, nil
}

func (db *fakeStoreDB) UpdateWebAuthnCredentialOnLogin(_ context.Context, arg dbgen.UpdateWebAuthnCredentialOnLoginParams) (int64, error) {
	if err := db.maybeFail("UpdateWebAuthnCredentialOnLogin"); err != nil {
		return 0, err
	}
	c, ok := db.passkeys[arg.ID]
	if !ok {
		return 0, nil
	}
	zeroToZero := c.SignCount == 0 && arg.SignCount == 0
	monotonic := c.SignCount < arg.SignCount
	if !zeroToZero && !monotonic {
		return 0, nil
	}
	c.SignCount = arg.SignCount
	c.BackupState = arg.BackupState
	c.LastUsedAt = arg.LastUsedAt
	c.UpdatedAt = db.ts(db.now)
	db.passkeys[arg.ID] = c
	return 1, nil
}

func (db *fakeStoreDB) DeleteWebAuthnCredentialForUser(_ context.Context, arg dbgen.DeleteWebAuthnCredentialForUserParams) (int64, error) {
	c, ok := db.passkeys[arg.ID]
	if !ok || c.UserID != arg.UserID {
		return 0, nil
	}
	delete(db.passkeys, arg.ID)
	return 1, nil
}

func (db *fakeStoreDB) DeleteAllWebAuthnCredentialsForUser(_ context.Context, userID pgtype.UUID) (int64, error) {
	var n int64
	for id, c := range db.passkeys {
		if c.UserID == userID {
			delete(db.passkeys, id)
			n++
		}
	}
	return n, nil
}

func (db *fakeStoreDB) CreateAuthChallenge(_ context.Context, arg dbgen.CreateAuthChallengeParams) (dbgen.AuthChallenge, error) {
	for _, existing := range db.challenges {
		if bytes.Equal(existing.TokenHash, arg.TokenHash) {
			return dbgen.AuthChallenge{}, &pgconn.PgError{Code: "23505", ConstraintName: "auth_challenges_token_hash_key"}
		}
	}
	ch := dbgen.AuthChallenge{
		ID:           arg.ID,
		UserID:       arg.UserID,
		Kind:         arg.Kind,
		TokenHash:    slices.Clone(arg.TokenHash),
		OtpHash:      slices.Clone(arg.OtpHash),
		CeremonyData: slices.Clone(arg.CeremonyData),
		Attempts:     0,
		MaxAttempts:  arg.MaxAttempts,
		ResendCount:  0,
		LastSentAt:   arg.LastSentAt,
		ExpiresAt:    arg.ExpiresAt,
		CreatedAt:    db.ts(db.now),
	}
	db.challenges[arg.ID] = ch
	return ch, nil
}

func (db *fakeStoreDB) GetAuthChallengeByTokenHash(_ context.Context, tokenHash []byte) (dbgen.AuthChallenge, error) {
	for _, ch := range db.challenges {
		if bytes.Equal(ch.TokenHash, tokenHash) {
			return ch, nil
		}
	}
	return dbgen.AuthChallenge{}, pgx.ErrNoRows
}

func (db *fakeStoreDB) GetLatestActiveAuthChallengeForUser(_ context.Context, arg dbgen.GetLatestActiveAuthChallengeForUserParams) (dbgen.AuthChallenge, error) {
	var best *dbgen.AuthChallenge
	for _, ch := range db.challenges {
		if ch.UserID == arg.UserID && ch.Kind == arg.Kind && !ch.ConsumedAt.Valid {
			c := ch
			if best == nil || !c.CreatedAt.Time.Before(best.CreatedAt.Time) {
				best = &c
			}
		}
	}
	if best == nil {
		return dbgen.AuthChallenge{}, pgx.ErrNoRows
	}
	return *best, nil
}

func (db *fakeStoreDB) GetAuthChallengeStateByID(_ context.Context, id pgtype.UUID) (dbgen.GetAuthChallengeStateByIDRow, error) {
	ch, ok := db.challenges[id]
	if !ok {
		return dbgen.GetAuthChallengeStateByIDRow{}, pgx.ErrNoRows
	}
	return dbgen.GetAuthChallengeStateByIDRow{
		ConsumedAt:  ch.ConsumedAt,
		ExpiresAt:   ch.ExpiresAt,
		Attempts:    ch.Attempts,
		MaxAttempts: ch.MaxAttempts,
	}, nil
}

func (db *fakeStoreDB) IncrementAuthChallengeAttempts(_ context.Context, id pgtype.UUID) (dbgen.IncrementAuthChallengeAttemptsRow, error) {
	ch, ok := db.challenges[id]
	if !ok || ch.ConsumedAt.Valid || !db.now.Before(ch.ExpiresAt.Time) || ch.Attempts >= ch.MaxAttempts {
		return dbgen.IncrementAuthChallengeAttemptsRow{}, pgx.ErrNoRows
	}
	ch.Attempts++
	db.challenges[id] = ch
	return dbgen.IncrementAuthChallengeAttemptsRow{Attempts: ch.Attempts, MaxAttempts: ch.MaxAttempts}, nil
}

func (db *fakeStoreDB) RotateEmailOTPChallenge(_ context.Context, arg dbgen.RotateEmailOTPChallengeParams) (dbgen.RotateEmailOTPChallengeRow, error) {
	ch, ok := db.challenges[arg.ID]
	if !ok || ch.Kind != string(auth.ChallengeKindEmailOTP) || ch.ConsumedAt.Valid {
		return dbgen.RotateEmailOTPChallengeRow{}, pgx.ErrNoRows
	}
	ch.OtpHash = slices.Clone(arg.OtpHash)
	ch.Attempts = 0
	ch.ResendCount++
	ch.LastSentAt = arg.LastSentAt
	ch.ExpiresAt = arg.ExpiresAt
	db.challenges[arg.ID] = ch
	return dbgen.RotateEmailOTPChallengeRow{
		ID:          ch.ID,
		UserID:      ch.UserID,
		Kind:        ch.Kind,
		ResendCount: ch.ResendCount,
		LastSentAt:  ch.LastSentAt,
		ExpiresAt:   ch.ExpiresAt,
	}, nil
}

func (db *fakeStoreDB) ConsumeAuthChallenge(_ context.Context, id pgtype.UUID) (int64, error) {
	if err := db.maybeFail("ConsumeAuthChallenge"); err != nil {
		return 0, err
	}
	ch, ok := db.challenges[id]
	if !ok || ch.ConsumedAt.Valid || !db.now.Before(ch.ExpiresAt.Time) || ch.Attempts > ch.MaxAttempts {
		return 0, nil
	}
	ch.ConsumedAt = db.ts(db.now)
	db.challenges[id] = ch
	return 1, nil
}

func (db *fakeStoreDB) ConsumeActiveAuthChallengesForUser(_ context.Context, arg dbgen.ConsumeActiveAuthChallengesForUserParams) (int64, error) {
	var n int64
	for id, ch := range db.challenges {
		if ch.UserID == arg.UserID && ch.Kind == arg.Kind && !ch.ConsumedAt.Valid {
			ch.ConsumedAt = db.ts(db.now)
			db.challenges[id] = ch
			n++
		}
	}
	return n, nil
}

func (db *fakeStoreDB) CreateSession(_ context.Context, arg dbgen.CreateSessionParams) (dbgen.CreateSessionRow, error) {
	if err := db.maybeFail("CreateSession"); err != nil {
		return dbgen.CreateSessionRow{}, err
	}
	for _, existing := range db.sessions {
		if bytes.Equal(existing.TokenHash, arg.TokenHash) {
			return dbgen.CreateSessionRow{}, &pgconn.PgError{Code: "23505", ConstraintName: "sessions_token_hash_key"}
		}
	}
	s := dbgen.Session{
		ID:            arg.ID,
		UserID:        arg.UserID,
		TokenHash:     slices.Clone(arg.TokenHash),
		CsrfTokenHash: slices.Clone(arg.CsrfTokenHash),
		AuthMethod:    arg.AuthMethod,
		UserAgent:     arg.UserAgent,
		IpAddress:     arg.IpAddress,
		LastSeenAt:    db.ts(db.now),
		ExpiresAt:     arg.ExpiresAt,
		CreatedAt:     db.ts(db.now),
	}
	db.sessions[arg.ID] = s
	return dbgen.CreateSessionRow{
		ID:            s.ID,
		UserID:        s.UserID,
		TokenHash:     slices.Clone(s.TokenHash),
		CsrfTokenHash: slices.Clone(s.CsrfTokenHash),
		AuthMethod:    s.AuthMethod,
		UserAgent:     s.UserAgent,
		IpAddress:     s.IpAddress,
		LastSeenAt:    s.LastSeenAt,
		ExpiresAt:     s.ExpiresAt,
		RevokedAt:     s.RevokedAt,
		CreatedAt:     s.CreatedAt,
	}, nil
}

func (db *fakeStoreDB) GetSessionWithUserStatusByTokenHash(_ context.Context, tokenHash []byte) (dbgen.GetSessionWithUserStatusByTokenHashRow, error) {
	for _, s := range db.sessions {
		if bytes.Equal(s.TokenHash, tokenHash) {
			u, ok := db.users[s.UserID]
			if !ok {
				return dbgen.GetSessionWithUserStatusByTokenHashRow{}, pgx.ErrNoRows
			}
			return dbgen.GetSessionWithUserStatusByTokenHashRow{
				ID:            s.ID,
				UserID:        s.UserID,
				TokenHash:     slices.Clone(s.TokenHash),
				CsrfTokenHash: slices.Clone(s.CsrfTokenHash),
				AuthMethod:    s.AuthMethod,
				UserAgent:     s.UserAgent,
				IpAddress:     s.IpAddress,
				LastSeenAt:    s.LastSeenAt,
				ExpiresAt:     s.ExpiresAt,
				RevokedAt:     s.RevokedAt,
				CreatedAt:     s.CreatedAt,
				UserIsActive:  u.IsActive,
			}, nil
		}
	}
	return dbgen.GetSessionWithUserStatusByTokenHashRow{}, pgx.ErrNoRows
}

func (db *fakeStoreDB) TouchSession(_ context.Context, id pgtype.UUID) error {
	s, ok := db.sessions[id]
	if ok && !s.RevokedAt.Valid {
		s.LastSeenAt = db.ts(db.now)
		db.sessions[id] = s
	}
	return nil
}

func (db *fakeStoreDB) RevokeSession(_ context.Context, id pgtype.UUID) (int64, error) {
	s, ok := db.sessions[id]
	if !ok || s.RevokedAt.Valid {
		return 0, nil
	}
	s.RevokedAt = db.ts(db.now)
	db.sessions[id] = s
	return 1, nil
}

func (db *fakeStoreDB) RevokeAllUserSessions(_ context.Context, userID pgtype.UUID) (int64, error) {
	if err := db.maybeFail("RevokeAllUserSessions"); err != nil {
		return 0, err
	}
	var n int64
	for id, s := range db.sessions {
		if s.UserID == userID && !s.RevokedAt.Valid {
			s.RevokedAt = db.ts(db.now)
			db.sessions[id] = s
			n++
		}
	}
	return n, nil
}

func (db *fakeStoreDB) RevokeOtherUserSessions(_ context.Context, arg dbgen.RevokeOtherUserSessionsParams) (int64, error) {
	var n int64
	for id, s := range db.sessions {
		if s.UserID == arg.UserID && id != arg.ID && !s.RevokedAt.Valid {
			s.RevokedAt = db.ts(db.now)
			db.sessions[id] = s
			n++
		}
	}
	return n, nil
}

func (db *fakeStoreDB) GetAuthThrottle(_ context.Context, _ dbgen.GetAuthThrottleParams) (dbgen.AuthThrottle, error) {
	return dbgen.AuthThrottle{}, pgx.ErrNoRows
}

func (db *fakeStoreDB) RecordAuthThrottleFailure(_ context.Context, _ dbgen.RecordAuthThrottleFailureParams) (dbgen.RecordAuthThrottleFailureRow, error) {
	return dbgen.RecordAuthThrottleFailureRow{Failures: 1}, nil
}

func (db *fakeStoreDB) ResetAuthThrottle(_ context.Context, _ dbgen.ResetAuthThrottleParams) error {
	return nil
}

package store

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

// CreatePasskeyChallenge consumes any prior active challenges of ch.Kind for the user and stores ch atomically.
func (s *AuthStore) CreatePasskeyChallenge(ctx context.Context, ch auth.PasskeyChallenge) error {
	if ch.Kind != auth.ChallengeKindWebAuthnLogin && ch.Kind != auth.ChallengeKindWebAuthnRegister {
		return auth.ErrInvalidChallengeKind
	}
	chID, err := ParseUUID(ch.ID)
	if err != nil {
		return &auth.ValidationError{Field: "challenge_id", Message: "invalid uuid"}
	}
	userID, err := ParseUUID(ch.UserID)
	if err != nil {
		return &auth.ValidationError{Field: "user_id", Message: "invalid uuid"}
	}

	err = s.withTx(ctx, func(q storeQueries) error {
		if _, err := q.ConsumeActiveAuthChallengesForUser(ctx, dbgen.ConsumeActiveAuthChallengesForUserParams{
			UserID: userID,
			Kind:   string(ch.Kind),
		}); err != nil {
			return err
		}
		_, err := q.CreateAuthChallenge(ctx, dbgen.CreateAuthChallengeParams{
			ID:           chID,
			UserID:       userID,
			Kind:         string(ch.Kind),
			TokenHash:    slices.Clone(ch.TokenHash),
			CeremonyData: slices.Clone(ch.CeremonyData),
			MaxAttempts:  1,
			ExpiresAt:    toTimestamptz(ch.ExpiresAt),
		})
		return err
	})
	return translateConstraintError(err, false)
}

// GetPasskeyChallengeByToken hashes token and fetches the corresponding WebAuthn ceremony challenge.
func (s *AuthStore) GetPasskeyChallengeByToken(ctx context.Context, token auth.PreAuthToken, wantKind auth.ChallengeKind) (auth.PasskeyChallenge, error) {
	tokHash, err := auth.HashPreAuthToken(token)
	if err != nil {
		return auth.PasskeyChallenge{}, err
	}
	row, err := s.q.GetAuthChallengeByTokenHash(ctx, tokHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.PasskeyChallenge{}, auth.ErrInvalidChallenge
	}
	if err != nil {
		return auth.PasskeyChallenge{}, translateConstraintError(err, false)
	}
	if auth.ChallengeKind(row.Kind) != wantKind {
		return auth.PasskeyChallenge{}, auth.ErrInvalidChallengeKind
	}
	return toDomainPasskeyChallenge(row), nil
}

// GetLatestPasskeyChallengeForUser loads the most recent unconsumed WebAuthn challenge of wantKind for userID.
func (s *AuthStore) GetLatestPasskeyChallengeForUser(ctx context.Context, userID string, wantKind auth.ChallengeKind) (auth.PasskeyChallenge, error) {
	uid, err := ParseUUID(userID)
	if err != nil {
		return auth.PasskeyChallenge{}, auth.ErrInvalidChallenge
	}
	row, err := s.q.GetLatestActiveAuthChallengeForUser(ctx, dbgen.GetLatestActiveAuthChallengeForUserParams{
		UserID: uid,
		Kind:   string(wantKind),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.PasskeyChallenge{}, auth.ErrInvalidChallenge
	}
	if err != nil {
		return auth.PasskeyChallenge{}, translateConstraintError(err, false)
	}
	return toDomainPasskeyChallenge(row), nil
}

// CompletePasskeyLoginAndCreateSession atomically consumes challengeID, updates sign_count + backup_state + last_used_at, inserts sess, and logs auth.login_succeeded.
func (s *AuthStore) CompletePasskeyLoginAndCreateSession(
	ctx context.Context,
	challengeID string,
	res auth.PasskeyLoginResult,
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
	credUUID, err := ParseUUID(res.CredentialRowID)
	if err != nil {
		return auth.Session{}, auth.ErrPasskeyNotFound
	}
	sessUUID, err := ParseUUID(sess.ID)
	if err != nil {
		return auth.Session{}, &auth.ValidationError{Field: "session_id", Message: "invalid uuid"}
	}
	userUUID, err := ParseUUID(sess.UserID)
	if err != nil {
		return auth.Session{}, &auth.ValidationError{Field: "user_id", Message: "invalid uuid"}
	}

	verifiedAt := res.VerifiedAt
	if verifiedAt.IsZero() {
		verifiedAt = s.clock()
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

		updatedCreds, err := q.UpdateWebAuthnCredentialOnLogin(ctx, dbgen.UpdateWebAuthnCredentialOnLoginParams{
			ID:          credUUID,
			SignCount:   res.NewSignCount,
			BackupState: res.BackupState,
			LastUsedAt:  toTimestamptz(verifiedAt),
		})
		if err != nil {
			return err
		}
		if updatedCreds == 0 {
			return auth.ErrPasskeyCloned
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
				"auth_method":   string(sess.AuthMethod),
				"credential_id": res.CredentialRowID,
				"backup_state":  res.BackupState,
			},
		})
	})
	if err != nil {
		return auth.Session{}, translateConstraintError(err, false)
	}
	return stored, nil
}

// CompletePasskeyRegistration atomically consumes challengeID, stores cred, and logs security.passkey_registered.
func (s *AuthStore) CompletePasskeyRegistration(
	ctx context.Context,
	challengeID string,
	cred auth.PasskeyCredential,
) (auth.PasskeyCredential, error) {
	chUUID, err := ParseUUID(challengeID)
	if err != nil {
		return auth.PasskeyCredential{}, auth.ErrInvalidChallenge
	}
	userUUID, err := ParseUUID(cred.UserID)
	if err != nil {
		return auth.PasskeyCredential{}, &auth.ValidationError{Field: "user_id", Message: "invalid uuid"}
	}
	cleanLabel, err := auth.ValidatePasskeyLabel(cred.Label)
	if err != nil {
		return auth.PasskeyCredential{}, err
	}

	var credUUID pgtype.UUID
	if cred.ID != "" {
		credUUID, err = ParseUUID(cred.ID)
		if err != nil {
			return auth.PasskeyCredential{}, &auth.ValidationError{Field: "id", Message: "invalid uuid"}
		}
	} else {
		credUUID, err = NewUUID()
		if err != nil {
			return auth.PasskeyCredential{}, err
		}
	}

	aaguid := bytesToPGUUID(cred.AAGUID)
	transports := cred.Transports
	if transports == nil {
		transports = []string{}
	}

	var saved auth.PasskeyCredential
	err = s.withTx(ctx, func(q storeQueries) error {
		affected, err := q.ConsumeAuthChallenge(ctx, chUUID)
		if err != nil {
			return err
		}
		if affected == 0 {
			return auth.ErrChallengeConsumed
		}

		row, err := q.CreateWebAuthnCredential(ctx, dbgen.CreateWebAuthnCredentialParams{
			ID:              credUUID,
			UserID:          userUUID,
			CredentialID:    slices.Clone(cred.CredentialID),
			PublicKey:       slices.Clone(cred.PublicKey),
			SignCount:       cred.SignCount,
			Aaguid:          aaguid,
			AttestationType: cred.AttestationType,
			Transports:      transports,
			BackupEligible:  cred.BackupEligible,
			BackupState:     cred.BackupState,
			Label:           cleanLabel,
		})
		if err != nil {
			return err
		}
		saved = toDomainPasskeyCredential(row)

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    cred.UserID,
			EventType:  "security.passkey_registered",
			EntityType: "passkey",
			EntityID:   saved.ID,
			Metadata: map[string]any{
				"label":           saved.Label,
				"backup_eligible": saved.BackupEligible,
				"backup_state":    saved.BackupState,
			},
		})
	})
	if err != nil {
		return auth.PasskeyCredential{}, translateConstraintError(err, false)
	}
	return saved, nil
}

// ListPasskeysByUser returns all enrolled WebAuthn credentials for userID ordered newest-first.
func (s *AuthStore) ListPasskeysByUser(ctx context.Context, userID string) ([]auth.PasskeyCredential, error) {
	uid, err := ParseUUID(userID)
	if err != nil {
		return nil, ErrNotFound
	}
	rows, err := s.q.ListWebAuthnCredentialsByUser(ctx, uid)
	if err != nil {
		return nil, translateConstraintError(err, false)
	}
	out := make([]auth.PasskeyCredential, 0, len(rows))
	for _, r := range rows {
		out = append(out, toDomainPasskeyCredential(r))
	}
	return out, nil
}

// UpdatePasskeyLabelForUser validates and updates the label on an owner-scoped passkey (ErrPasskeyNotFound on cross-user IDOR).
func (s *AuthStore) UpdatePasskeyLabelForUser(ctx context.Context, userID, passkeyID, label string) (auth.PasskeyCredential, error) {
	cleanLabel, err := auth.ValidatePasskeyLabel(label)
	if err != nil {
		return auth.PasskeyCredential{}, err
	}
	uid, err := ParseUUID(userID)
	if err != nil {
		return auth.PasskeyCredential{}, auth.ErrPasskeyNotFound
	}
	pid, err := ParseUUID(passkeyID)
	if err != nil {
		return auth.PasskeyCredential{}, auth.ErrPasskeyNotFound
	}

	var out auth.PasskeyCredential
	err = s.withTx(ctx, func(q storeQueries) error {
		existing, err := q.GetWebAuthnCredentialByIDForUser(ctx, dbgen.GetWebAuthnCredentialByIDForUserParams{
			ID:     pid,
			UserID: uid,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return auth.ErrPasskeyNotFound
		}
		if err != nil {
			return err
		}

		domainCred := toDomainPasskeyCredential(existing)
		if err := auth.CheckPasskeyOwner(&domainCred, userID); err != nil {
			return err
		}

		updated, err := q.UpdateWebAuthnCredentialLabelForUser(ctx, dbgen.UpdateWebAuthnCredentialLabelForUserParams{
			ID:     pid,
			UserID: uid,
			Label:  cleanLabel,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return auth.ErrPasskeyNotFound
		}
		if err != nil {
			return err
		}
		domainCred.Label = updated.Label
		out = domainCred

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    userID,
			EventType:  "security.passkey_updated",
			EntityType: "passkey",
			EntityID:   passkeyID,
			Metadata: map[string]any{
				"label": cleanLabel,
			},
		})
	})
	if err != nil {
		return auth.PasskeyCredential{}, translateConstraintError(err, false)
	}
	return out, nil
}

// DeletePasskeyForUser deletes an owner-scoped passkey (ErrPasskeyNotFound on cross-user IDOR) and logs security.passkey_deleted.
func (s *AuthStore) DeletePasskeyForUser(ctx context.Context, userID, passkeyID string) error {
	uid, err := ParseUUID(userID)
	if err != nil {
		return auth.ErrPasskeyNotFound
	}
	pid, err := ParseUUID(passkeyID)
	if err != nil {
		return auth.ErrPasskeyNotFound
	}

	err = s.withTx(ctx, func(q storeQueries) error {
		affected, err := q.DeleteWebAuthnCredentialForUser(ctx, dbgen.DeleteWebAuthnCredentialForUserParams{
			ID:     pid,
			UserID: uid,
		})
		if err != nil {
			return err
		}
		if affected == 0 {
			return auth.ErrPasskeyNotFound
		}
		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    userID,
			EventType:  "security.passkey_deleted",
			EntityType: "passkey",
			EntityID:   passkeyID,
		})
	})
	return translateConstraintError(err, false)
}

// AdminResetUserPasskeys removes all enrolled passkeys for targetUserID and logs security.passkeys_reset atomically.
func (s *AuthStore) AdminResetUserPasskeys(ctx context.Context, targetUserID, actorID string) (int, error) {
	targetUUID, err := ParseUUID(targetUserID)
	if err != nil {
		return 0, ErrNotFound
	}

	var deleted int
	err = s.withTx(ctx, func(q storeQueries) error {
		u, err := q.GetUserByID(ctx, targetUUID)
		if err != nil {
			return err
		}
		n, err := q.DeleteAllWebAuthnCredentialsForUser(ctx, targetUUID)
		if err != nil {
			return err
		}
		deleted = int(n)
		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:      actorID,
			DepartmentID: u.DepartmentID.String(),
			EventType:    "security.passkeys_reset",
			EntityType:   "user",
			EntityID:     targetUserID,
			Metadata: map[string]any{
				"deleted_count": deleted,
			},
		})
	})
	if err != nil {
		return 0, translateConstraintError(err, false)
	}
	return deleted, nil
}

func toDomainPasskeyChallenge(row dbgen.AuthChallenge) auth.PasskeyChallenge {
	return auth.PasskeyChallenge{
		ID:           row.ID.String(),
		UserID:       row.UserID.String(),
		Kind:         auth.ChallengeKind(row.Kind),
		TokenHash:    slices.Clone(row.TokenHash),
		CeremonyData: slices.Clone(row.CeremonyData),
		ExpiresAt:    row.ExpiresAt.Time,
		ConsumedAt:   timestamptzPtr(row.ConsumedAt),
		CreatedAt:    row.CreatedAt.Time,
	}
}
func toDomainPasskeyCredential(row dbgen.WebauthnCredential) auth.PasskeyCredential {
	var aaguid []byte
	if row.Aaguid.Valid {
		aaguid = slices.Clone(row.Aaguid.Bytes[:])
	}
	transports := slices.Clone(row.Transports)
	if transports == nil {
		transports = []string{}
	}
	return auth.PasskeyCredential{
		ID:              row.ID.String(),
		UserID:          row.UserID.String(),
		CredentialID:    slices.Clone(row.CredentialID),
		PublicKey:       slices.Clone(row.PublicKey),
		SignCount:       row.SignCount,
		AAGUID:          aaguid,
		AttestationType: row.AttestationType,
		Transports:      transports,
		BackupEligible:  row.BackupEligible,
		BackupState:     row.BackupState,
		Label:           row.Label,
		LastUsedAt:      timestamptzPtr(row.LastUsedAt),
		CreatedAt:       row.CreatedAt.Time,
	}
}

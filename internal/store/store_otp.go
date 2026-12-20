package store

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

// CreateEmailOTPChallenge consumes any prior active email_otp challenges for the user and stores ch atomically.
func (s *AuthStore) CreateEmailOTPChallenge(ctx context.Context, ch auth.Challenge) error {
	if ch.Kind != auth.ChallengeKindEmailOTP {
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
			Kind:   string(auth.ChallengeKindEmailOTP),
		}); err != nil {
			return err
		}
		_, err := q.CreateAuthChallenge(ctx, dbgen.CreateAuthChallengeParams{
			ID:          chID,
			UserID:      userID,
			Kind:        string(ch.Kind),
			TokenHash:   slices.Clone(ch.TokenHash),
			OtpHash:     slices.Clone(ch.OTPHash),
			MaxAttempts: int32(ch.MaxAttempts),
			LastSentAt:  toTimestamptzPtr(ch.LastSentAt),
			ExpiresAt:   toTimestamptz(ch.ExpiresAt),
		})
		return err
	})
	return translateConstraintError(err, false)
}

// GetEmailOTPChallengeByToken hashes token and fetches the corresponding email_otp challenge.
func (s *AuthStore) GetEmailOTPChallengeByToken(ctx context.Context, token auth.PreAuthToken) (auth.Challenge, error) {
	tokHash, err := auth.HashPreAuthToken(token)
	if err != nil {
		return auth.Challenge{}, err
	}
	row, err := s.q.GetAuthChallengeByTokenHash(ctx, tokHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.Challenge{}, auth.ErrInvalidChallenge
	}
	if err != nil {
		return auth.Challenge{}, translateConstraintError(err, false)
	}
	if auth.ChallengeKind(row.Kind) != auth.ChallengeKindEmailOTP {
		return auth.Challenge{}, auth.ErrInvalidChallengeKind
	}
	return toDomainEmailChallenge(row), nil
}

// RecordFailedOTPAttempt increments the challenge attempt counter and appends auth.2fa_failed atomically.
func (s *AuthStore) RecordFailedOTPAttempt(ctx context.Context, challengeID, actorID string, meta map[string]any) (int, int, error) {
	chID, err := ParseUUID(challengeID)
	if err != nil {
		return 0, 0, auth.ErrInvalidChallenge
	}
	var attempts, maxAttempts int
	err = s.withTx(ctx, func(q storeQueries) error {
		row, err := q.IncrementAuthChallengeAttempts(ctx, chID)
		if errors.Is(err, pgx.ErrNoRows) {
			return auth.ErrChallengeConsumed
		}
		if err != nil {
			return err
		}
		attempts = int(row.Attempts)
		maxAttempts = int(row.MaxAttempts)

		auditMeta := make(map[string]any, len(meta)+2)
		for k, v := range meta {
			auditMeta[k] = v
		}
		auditMeta["attempts"] = attempts
		auditMeta["max_attempts"] = maxAttempts

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    actorID,
			EventType:  "auth.2fa_failed",
			EntityType: "auth_challenge",
			EntityID:   challengeID,
			Metadata:   auditMeta,
		})
	})
	if err != nil {
		return 0, 0, translateConstraintError(err, false)
	}
	return attempts, maxAttempts, nil
}

// SaveRotatedEmailOTPChallenge persists a rotated OTP hash, reset attempt counter, incremented resend count, and extended expiry.
func (s *AuthStore) SaveRotatedEmailOTPChallenge(ctx context.Context, ch auth.Challenge) error {
	chID, err := ParseUUID(ch.ID)
	if err != nil {
		return auth.ErrInvalidChallenge
	}
	_, err = s.q.RotateEmailOTPChallenge(ctx, dbgen.RotateEmailOTPChallengeParams{
		ID:         chID,
		OtpHash:    slices.Clone(ch.OTPHash),
		LastSentAt: toTimestamptzPtr(ch.LastSentAt),
		ExpiresAt:  toTimestamptz(ch.ExpiresAt),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.ErrChallengeConsumed
	}
	return translateConstraintError(err, false)
}

func toDomainEmailChallenge(row dbgen.AuthChallenge) auth.Challenge {
	return auth.Challenge{
		ID:          row.ID.String(),
		UserID:      row.UserID.String(),
		Kind:        auth.ChallengeKind(row.Kind),
		TokenHash:   slices.Clone(row.TokenHash),
		OTPHash:     slices.Clone(row.OtpHash),
		Attempts:    int(row.Attempts),
		MaxAttempts: int(row.MaxAttempts),
		ResendCount: int(row.ResendCount),
		LastSentAt:  timestamptzPtr(row.LastSentAt),
		ExpiresAt:   row.ExpiresAt.Time,
		ConsumedAt:  timestamptzPtr(row.ConsumedAt),
		CreatedAt:   row.CreatedAt.Time,
	}
}

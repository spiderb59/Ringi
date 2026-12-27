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
			MaxAttempts: int32(ch.MaxAttempts), //nolint:gosec // G115: MaxAttempts is a small bounded retry count.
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

// ReserveOTPAttempt atomically increments the challenge attempt counter when unconsumed,
// unexpired, and below max_attempts. When no slot can be reserved, it distinguishes consumed,
// expired, and locked-out states before returning.
func (s *AuthStore) ReserveOTPAttempt(ctx context.Context, challengeID string) (int, int, error) {
	chID, err := ParseUUID(challengeID)
	if err != nil {
		return 0, 0, auth.ErrInvalidChallenge
	}
	row, err := s.q.IncrementAuthChallengeAttempts(ctx, chID)
	if errors.Is(err, pgx.ErrNoRows) {
		state, sErr := s.q.GetAuthChallengeStateByID(ctx, chID)
		if errors.Is(sErr, pgx.ErrNoRows) {
			return 0, 0, auth.ErrInvalidChallenge
		}
		if sErr != nil {
			return 0, 0, translateConstraintError(sErr, false)
		}
		if state.ConsumedAt.Valid {
			return 0, 0, auth.ErrChallengeConsumed
		}
		if !s.clock().Before(state.ExpiresAt.Time) {
			return 0, 0, auth.ErrChallengeExpired
		}
		return 0, 0, auth.ErrChallengeLockedOut
	}
	if err != nil {
		return 0, 0, translateConstraintError(err, false)
	}
	return int(row.Attempts), int(row.MaxAttempts), nil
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

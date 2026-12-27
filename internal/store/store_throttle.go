package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

// IsThrottled reports whether scope/keyHash has an active lockout strictly after now.
func (s *AuthStore) IsThrottled(ctx context.Context, scope auth.ThrottleScope, keyHash []byte, now time.Time) (bool, *time.Time, error) {
	row, err := s.q.GetAuthThrottle(ctx, dbgen.GetAuthThrottleParams{
		Scope:   string(scope),
		KeyHash: keyHash,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil, nil
	}
	if err != nil {
		return false, nil, translateConstraintError(err, false)
	}
	if row.LockedUntil.Valid && now.Before(row.LockedUntil.Time) {
		lu := row.LockedUntil.Time
		return true, &lu, nil
	}
	return false, nil, nil
}

// RecordThrottleFailure atomically increments failures inside the rolling window and locks on threshold.
func (s *AuthStore) RecordThrottleFailure(ctx context.Context, scope auth.ThrottleScope, keyHash []byte, now time.Time, policy auth.ThrottlePolicy) (int, *time.Time, error) {
	if policy.MaxFailures <= 0 {
		policy = auth.DefaultThrottlePolicy()
	}
	row, err := s.q.RecordAuthThrottleFailure(ctx, dbgen.RecordAuthThrottleFailureParams{
		Scope:        string(scope),
		KeyHash:      keyHash,
		WindowStart:  toTimestamptz(now),
		WindowCutoff: toTimestamptz(now.Add(-policy.Window)),
		MaxFailures:  int32(policy.MaxFailures), //nolint:gosec // G115: MaxFailures is a small bounded retry threshold.
		LockUntil:    toTimestamptz(now.Add(policy.LockDuration)),
	})
	if err != nil {
		return 0, nil, translateConstraintError(err, false)
	}
	var lockedUntil *time.Time
	if row.LockedUntil.Valid {
		lu := row.LockedUntil.Time
		lockedUntil = &lu
	}
	return int(row.Failures), lockedUntil, nil
}

// ResetThrottle clears throttle state for scope/keyHash after a successful authentication or password change.
func (s *AuthStore) ResetThrottle(ctx context.Context, scope auth.ThrottleScope, keyHash []byte) error {
	return translateConstraintError(s.q.ResetAuthThrottle(ctx, dbgen.ResetAuthThrottleParams{
		Scope:   string(scope),
		KeyHash: keyHash,
	}), false)
}

package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

// Fixed 64-bit transaction-scoped PostgreSQL advisory lock key serializing all admin-reducing mutations.
const lastAdminAdvisoryLockKey int64 = 0x52494e4749_000001

func acquireLastAdminLockTx(ctx context.Context, q storeQueries) error {
	return q.AcquireLastAdminLock(ctx, lastAdminAdvisoryLockKey)
}

// RecoverAdminResult summarizes the outcome of an operator-confirmed admin recovery.
type RecoverAdminResult struct {
	Email            string `json:"email"`
	UserID           string `json:"user_id"`
	Reactivated      bool   `json:"reactivated"`
	AdminRoleAdded   bool   `json:"admin_role_added"`
	AlreadyRecovered bool   `json:"already_recovered"`
}

// RecoverAdmin reactivates email (if inactive), grants the built-in admin role (if missing),
// never modifies or returns password hashes, and appends an admin.recovered system audit event atomically.
func (s *OrgStore) RecoverAdmin(ctx context.Context, email string) (RecoverAdminResult, error) {
	var res RecoverAdminResult
	err := s.withTx(ctx, func(q storeQueries) error {
		if err := acquireLastAdminLockTx(ctx, q); err != nil {
			return err
		}
		u, err := q.GetUserByEmail(ctx, email)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		adminRole, err := q.GetRoleByCode(ctx, org.RoleCodeAdmin)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}

		res.Email = u.Email
		res.UserID = u.ID.String()

		if !u.IsActive {
			if _, err := q.UpdateUser(ctx, dbgen.UpdateUserParams{
				ID:                u.ID,
				DisplayNameJa:     u.DisplayNameJa,
				DisplayNameEn:     u.DisplayNameEn,
				DepartmentID:      u.DepartmentID,
				DepartmentTier:    u.DepartmentTier,
				ReportsToID:       u.ReportsToID,
				IsFinanceApprover: u.IsFinanceApprover,
				IsActive:          true,
			}); err != nil {
				return err
			}
			res.Reactivated = true
		}

		roles, err := q.ListRolesByUser(ctx, u.ID)
		if err != nil {
			return err
		}
		hasAdmin := false
		for _, r := range roles {
			if r.ID == adminRole.ID || r.Code == org.RoleCodeAdmin {
				hasAdmin = true
				break
			}
		}
		if !hasAdmin {
			if err := q.AssignUserRole(ctx, dbgen.AssignUserRoleParams{
				UserID: u.ID,
				RoleID: adminRole.ID,
			}); err != nil {
				return err
			}
			res.AdminRoleAdded = true
		}

		if err := q.ResetAuthThrottle(ctx, dbgen.ResetAuthThrottleParams{
			Scope:   string(auth.ThrottleScopeLoginEmail),
			KeyHash: auth.HashThrottleKey(auth.ThrottleScopeLoginEmail, u.Email),
		}); err != nil {
			return err
		}

		res.AlreadyRecovered = !res.Reactivated && !res.AdminRoleAdded
		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:      "", // system actor
			DepartmentID: u.DepartmentID.String(),
			EventType:    "admin.recovered",
			EntityType:   "user",
			EntityID:     u.ID.String(),
			Metadata: map[string]any{
				"reactivated":       res.Reactivated,
				"admin_role_added":  res.AdminRoleAdded,
				"already_recovered": res.AlreadyRecovered,
			},
		})
	})
	if err != nil {
		return RecoverAdminResult{}, translateConstraintError(err, false)
	}
	return res, nil
}

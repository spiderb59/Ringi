package store

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/locale"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

// UserDirectoryRecord aliases org.UserDirectoryItem so OrgStore satisfies consumer interfaces directly.
type UserDirectoryRecord = org.UserDirectoryItem

// UserFilter aliases org.UserFilter so OrgStore satisfies consumer interfaces directly.
type UserFilter = org.UserFilter

// AdminUserRecord aliases org.AdminUser so OrgStore satisfies consumer interfaces directly.
type AdminUserRecord = org.AdminUser

// CreateUserInput aliases org.CreateUserInput so OrgStore satisfies consumer interfaces directly.
type CreateUserInput = org.CreateUserInput

// UpdateUserInput aliases org.UpdateUserInput so OrgStore satisfies consumer interfaces directly.
type UpdateUserInput = org.UpdateUserInput

// ListUserDirectory returns a paginated, safe active-user directory projection for pickers.
func (s *OrgStore) ListUserDirectory(ctx context.Context, page org.ListParams) ([]UserDirectoryRecord, int, error) {
	if page.Limit <= 0 {
		page.Limit = org.DefaultListLimit
	}
	var searchPattern pgtype.Text
	if pat := org.ILIKEPattern(page.Search); pat != nil {
		searchPattern = pgtype.Text{String: *pat, Valid: true}
	}
	total, err := s.q.CountUsersDirectory(ctx, searchPattern)
	if err != nil {
		return nil, 0, translateConstraintError(err, false)
	}
	rows, err := s.q.ListUsersDirectoryPage(ctx, dbgen.ListUsersDirectoryPageParams{
		SearchPattern: searchPattern,
		PageLimit:     int32(page.Limit),  //nolint:gosec // G115: ParseListParams bounds Limit to 1..100.
		PageOffset:    int32(page.Offset), //nolint:gosec // G115: ParseListParams bounds Offset >= 0.
	})
	if err != nil {
		return nil, 0, translateConstraintError(err, false)
	}
	out := make([]UserDirectoryRecord, 0, len(rows))
	for _, r := range rows {
		out = append(out, UserDirectoryRecord{
			ID:            r.ID.String(),
			DisplayNameJA: r.DisplayNameJa,
			DisplayNameEN: r.DisplayNameEn,
			DepartmentID:  r.DepartmentID.String(),
			Tier:          org.Tier(r.DepartmentTier),
		})
	}
	return out, int(total), nil
}

// ListAdminUsers returns filtered admin user records with role codes and passkey counts without N+1 queries.
func (s *OrgStore) ListAdminUsers(ctx context.Context, filter UserFilter) ([]AdminUserRecord, error) {
	var params dbgen.ListUsersFilteredParams
	if filter.DepartmentID != nil && strings.TrimSpace(*filter.DepartmentID) != "" {
		deptUUID, err := ParseUUID(strings.TrimSpace(*filter.DepartmentID))
		if err != nil {
			return nil, &org.ValidationError{Field: "department_id", Message: "invalid uuid"}
		}
		params.DepartmentID = deptUUID
	}
	if filter.Tier != nil {
		if !filter.Tier.Valid() {
			return nil, org.ErrInvalidTier
		}
		params.DepartmentTier = pgtype.Text{String: string(*filter.Tier), Valid: true}
	}
	if filter.IsActive != nil {
		params.IsActive = pgtype.Bool{Bool: *filter.IsActive, Valid: true}
	}
	if filter.RoleCode != nil && strings.TrimSpace(*filter.RoleCode) != "" {
		params.RoleCode = pgtype.Text{String: strings.TrimSpace(*filter.RoleCode), Valid: true}
	}

	rows, err := s.q.ListUsersFiltered(ctx, params)
	if err != nil {
		return nil, translateConstraintError(err, false)
	}
	if len(rows) == 0 {
		return []AdminUserRecord{}, nil
	}

	userIDs := make([]pgtype.UUID, 0, len(rows))
	for _, r := range rows {
		userIDs = append(userIDs, r.ID)
	}
	rolePairs, err := s.q.ListRoleCodesByUsers(ctx, userIDs)
	if err != nil {
		return nil, translateConstraintError(err, false)
	}
	passkeyRows, err := s.q.CountWebAuthnCredentialsByUsers(ctx, userIDs)
	if err != nil {
		return nil, translateConstraintError(err, false)
	}

	rolesByUser := make(map[pgtype.UUID][]string, len(rows))
	for _, rp := range rolePairs {
		rolesByUser[rp.UserID] = append(rolesByUser[rp.UserID], rp.Code)
	}
	passkeysByUser := make(map[pgtype.UUID]int, len(passkeyRows))
	for _, pk := range passkeyRows {
		passkeysByUser[pk.UserID] = int(pk.PasskeyCount)
	}

	out := make([]AdminUserRecord, 0, len(rows))
	for _, r := range rows {
		roles := rolesByUser[r.ID]
		if roles == nil {
			roles = []string{}
		}
		out = append(out, AdminUserRecord{
			ID:                r.ID.String(),
			Email:             r.Email,
			DisplayNameJA:     r.DisplayNameJa,
			DisplayNameEN:     r.DisplayNameEn,
			DepartmentID:      r.DepartmentID.String(),
			Tier:              org.Tier(r.DepartmentTier),
			ReportsToID:       uuidStringPtr(r.ReportsToID),
			IsFinanceApprover: r.IsFinanceApprover,
			Locale:            r.Locale,
			IsActive:          r.IsActive,
			Roles:             roles,
			PasskeyCount:      passkeysByUser[r.ID],
			CreatedAt:         r.CreatedAt.Time,
			UpdatedAt:         r.UpdatedAt.Time,
		})
	}
	return out, nil
}

// ListAdminUsersPage returns a paginated, filtered, search-matched, deterministically sorted slice of users and the total matching count.
func (s *OrgStore) ListAdminUsersPage(ctx context.Context, filter UserFilter, params org.ListParams) ([]AdminUserRecord, int, error) {
	var deptID pgtype.UUID
	if filter.DepartmentID != nil && strings.TrimSpace(*filter.DepartmentID) != "" {
		parsed, err := ParseUUID(strings.TrimSpace(*filter.DepartmentID))
		if err != nil {
			return nil, 0, &org.ValidationError{Field: "department_id", Message: "invalid uuid"}
		}
		deptID = parsed
	}
	var tierText pgtype.Text
	if filter.Tier != nil {
		if !filter.Tier.Valid() {
			return nil, 0, org.ErrInvalidTier
		}
		tierText = pgtype.Text{String: string(*filter.Tier), Valid: true}
	}
	var activeBool pgtype.Bool
	if filter.IsActive != nil {
		activeBool = pgtype.Bool{Bool: *filter.IsActive, Valid: true}
	}
	var roleText pgtype.Text
	if filter.RoleCode != nil && strings.TrimSpace(*filter.RoleCode) != "" {
		roleText = pgtype.Text{String: strings.TrimSpace(*filter.RoleCode), Valid: true}
	}
	var searchPat pgtype.Text
	if pat := org.ILIKEPattern(params.Search); pat != nil {
		searchPat = pgtype.Text{String: *pat, Valid: true}
	}

	total, err := s.q.CountAdminUsers(ctx, dbgen.CountAdminUsersParams{
		DepartmentID:   deptID,
		DepartmentTier: tierText,
		IsActive:       activeBool,
		RoleCode:       roleText,
		SearchPattern:  searchPat,
	})
	if err != nil {
		return nil, 0, translateConstraintError(err, false)
	}
	if total == 0 {
		return []AdminUserRecord{}, 0, nil
	}

	rows, err := s.q.ListAdminUsersPage(ctx, dbgen.ListAdminUsersPageParams{
		DepartmentID:   deptID,
		DepartmentTier: tierText,
		IsActive:       activeBool,
		RoleCode:       roleText,
		SearchPattern:  searchPat,
		SortBy:         params.Sort,
		PageLimit:      int32(params.Limit),  //nolint:gosec // G115: ParseListParams bounds Limit to 1..100.
		PageOffset:     int32(params.Offset), //nolint:gosec // G115: ParseListParams bounds Offset >= 0.
	})
	if err != nil {
		return nil, 0, translateConstraintError(err, false)
	}
	if len(rows) == 0 {
		return []AdminUserRecord{}, int(total), nil
	}

	userIDs := make([]pgtype.UUID, 0, len(rows))
	for _, r := range rows {
		userIDs = append(userIDs, r.ID)
	}
	rolePairs, err := s.q.ListRoleCodesByUsers(ctx, userIDs)
	if err != nil {
		return nil, 0, translateConstraintError(err, false)
	}
	passkeyRows, err := s.q.CountWebAuthnCredentialsByUsers(ctx, userIDs)
	if err != nil {
		return nil, 0, translateConstraintError(err, false)
	}
	allRoles, err := s.q.ListRoles(ctx)
	if err != nil {
		return nil, 0, translateConstraintError(err, false)
	}
	allRolePerms, err := s.q.ListAllRolePermissions(ctx)
	if err != nil {
		return nil, 0, translateConstraintError(err, false)
	}

	roleCodeByID := make(map[pgtype.UUID]string, len(allRoles))
	for _, role := range allRoles {
		roleCodeByID[role.ID] = role.Code
	}
	permsByRoleCode := make(map[string][]org.Permission, len(allRoles))
	for _, rp := range allRolePerms {
		if code, ok := roleCodeByID[rp.RoleID]; ok {
			permsByRoleCode[code] = append(permsByRoleCode[code], org.Permission(rp.PermissionCode))
		}
	}

	rolesByUser := make(map[pgtype.UUID][]string, len(rows))
	for _, rp := range rolePairs {
		rolesByUser[rp.UserID] = append(rolesByUser[rp.UserID], rp.Code)
	}
	passkeysByUser := make(map[pgtype.UUID]int, len(passkeyRows))
	for _, pk := range passkeyRows {
		passkeysByUser[pk.UserID] = int(pk.PasskeyCount)
	}

	out := make([]AdminUserRecord, 0, len(rows))
	for _, r := range rows {
		roles := rolesByUser[r.ID]
		if roles == nil {
			roles = []string{}
		}
		var perms []org.Permission
		seenPerms := make(map[org.Permission]struct{})
		for _, rc := range roles {
			for _, perm := range permsByRoleCode[rc] {
				if _, dup := seenPerms[perm]; dup {
					continue
				}
				seenPerms[perm] = struct{}{}
				perms = append(perms, perm)
			}
		}
		slices.Sort(perms)
		out = append(out, AdminUserRecord{
			ID:                r.ID.String(),
			Email:             r.Email,
			DisplayNameJA:     r.DisplayNameJa,
			DisplayNameEN:     r.DisplayNameEn,
			DepartmentID:      r.DepartmentID.String(),
			Tier:              org.Tier(r.DepartmentTier),
			ReportsToID:       uuidStringPtr(r.ReportsToID),
			IsFinanceApprover: r.IsFinanceApprover,
			Locale:            r.Locale,
			IsActive:          r.IsActive,
			Roles:             roles,
			Permissions:       perms,
			PasskeyCount:      passkeysByUser[r.ID],
			CreatedAt:         r.CreatedAt.Time,
			UpdatedAt:         r.UpdatedAt.Time,
		})
	}
	return out, int(total), nil
}

// GetAdminUser returns a single user's admin detail record.
func (s *OrgStore) GetAdminUser(ctx context.Context, userID string) (AdminUserRecord, error) {
	uid, err := ParseUUID(userID)
	if err != nil {
		return AdminUserRecord{}, ErrNotFound
	}
	return loadAdminUserTx(ctx, s.q, uid)
}

// CreateUser validates department + upward hierarchy, inserts the user, assigns initial roles, and logs admin.user_created atomically.
func (s *OrgStore) CreateUser(ctx context.Context, in CreateUserInput) (AdminUserRecord, error) {
	email := strings.TrimSpace(in.Email)
	nameJA := strings.TrimSpace(in.DisplayNameJA)
	nameEN := strings.TrimSpace(in.DisplayNameEN)
	if email == "" {
		return AdminUserRecord{}, &org.ValidationError{Field: "email", Message: "email is required"}
	}
	if strings.TrimSpace(in.PasswordHash) == "" {
		return AdminUserRecord{}, &org.ValidationError{Field: "password", Message: "password hash is required"}
	}
	if nameJA == "" {
		return AdminUserRecord{}, &org.ValidationError{Field: "display_name_ja", Message: "display_name_ja is required"}
	}
	if nameEN == "" {
		return AdminUserRecord{}, &org.ValidationError{Field: "display_name_en", Message: "display_name_en is required"}
	}
	if !in.Tier.Valid() {
		return AdminUserRecord{}, org.ErrInvalidTier
	}
	loc := in.Locale
	if loc == "" {
		loc = string(locale.Default)
	}
	if !isValidLocale(loc) {
		return AdminUserRecord{}, &org.ValidationError{Field: "locale", Message: locale.ValidationMessage()}
	}

	deptUUID, err := ParseUUID(strings.TrimSpace(in.DepartmentID))
	if err != nil {
		return AdminUserRecord{}, &org.ValidationError{Field: "department_id", Message: "invalid uuid"}
	}
	reportsToUUID, err := parseOptionalPtrUUID(in.ReportsToID, "reports_to_id")
	if err != nil {
		return AdminUserRecord{}, err
	}
	roleUUIDs, err := parseRoleIDList(in.RoleIDs)
	if err != nil {
		return AdminUserRecord{}, err
	}
	assignedByUUID, err := parseOptionalPGUUID(in.ActorID)
	if err != nil {
		return AdminUserRecord{}, &org.ValidationError{Field: "actor_id", Message: "invalid uuid"}
	}

	userUUID, err := NewUUID()
	if err != nil {
		return AdminUserRecord{}, err
	}

	var out AdminUserRecord
	err = s.withTx(ctx, func(q storeQueries) error {
		if _, err := q.GetDepartmentByID(ctx, deptUUID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrInvalidReference
			}
			return err
		}

		lookup, err := loadHierarchyLookupTx(ctx, q, deptUUID, reportsToUUID)
		if err != nil {
			return err
		}
		var reportsToStr string
		if reportsToUUID.Valid {
			reportsToStr = reportsToUUID.String()
		}
		if err := org.ValidateReportsTo(org.UserRef{
			ID:           userUUID.String(),
			DepartmentID: deptUUID.String(),
			Tier:         in.Tier,
			IsActive:     in.IsActive,
			ReportsToID:  reportsToStr,
		}, lookup); err != nil {
			return err
		}

		if _, err := q.CreateUser(ctx, dbgen.CreateUserParams{
			ID:                userUUID,
			Email:             email,
			PasswordHash:      in.PasswordHash,
			DisplayNameJa:     nameJA,
			DisplayNameEn:     nameEN,
			DepartmentID:      deptUUID,
			DepartmentTier:    string(in.Tier),
			ReportsToID:       reportsToUUID,
			IsFinanceApprover: in.IsFinanceApprover,
			Locale:            loc,
			IsActive:          in.IsActive,
		}); err != nil {
			return err
		}

		for _, rid := range roleUUIDs {
			if _, err := q.GetRoleByID(ctx, rid); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return ErrInvalidReference
				}
				return err
			}
			if err := q.AssignUserRole(ctx, dbgen.AssignUserRoleParams{
				UserID:     userUUID,
				RoleID:     rid,
				AssignedBy: assignedByUUID,
			}); err != nil {
				return err
			}
		}

		detail, err := loadAdminUserTx(ctx, q, userUUID)
		if err != nil {
			return err
		}
		out = detail

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:      in.ActorID,
			DepartmentID: out.DepartmentID,
			EventType:    "admin.user_created",
			EntityType:   "user",
			EntityID:     out.ID,
			Metadata: map[string]any{
				"department_tier":     string(out.Tier),
				"is_finance_approver": out.IsFinanceApprover,
				"is_active":           out.IsActive,
				"roles":               out.Roles,
			},
		})
	})
	if err != nil {
		return AdminUserRecord{}, translateConstraintError(err, false)
	}
	return out, nil
}

// UpdateUser validates hierarchy + last-active-admin protection, updates the user, revokes sessions if deactivated, and logs admin.user_updated atomically.
func (s *OrgStore) UpdateUser(ctx context.Context, in UpdateUserInput) (AdminUserRecord, error) {
	userUUID, err := ParseUUID(in.ID)
	if err != nil {
		return AdminUserRecord{}, ErrNotFound
	}
	nameJA := strings.TrimSpace(in.DisplayNameJA)
	nameEN := strings.TrimSpace(in.DisplayNameEN)
	if nameJA == "" {
		return AdminUserRecord{}, &org.ValidationError{Field: "display_name_ja", Message: "display_name_ja is required"}
	}
	if nameEN == "" {
		return AdminUserRecord{}, &org.ValidationError{Field: "display_name_en", Message: "display_name_en is required"}
	}
	if !in.Tier.Valid() {
		return AdminUserRecord{}, org.ErrInvalidTier
	}
	deptUUID, err := ParseUUID(strings.TrimSpace(in.DepartmentID))
	if err != nil {
		return AdminUserRecord{}, &org.ValidationError{Field: "department_id", Message: "invalid uuid"}
	}
	reportsToUUID, err := parseOptionalPtrUUID(in.ReportsToID, "reports_to_id")
	if err != nil {
		return AdminUserRecord{}, err
	}

	var out AdminUserRecord
	err = s.withTx(ctx, func(q storeQueries) error {
		if err := acquireLastAdminLockTx(ctx, q); err != nil {
			return err
		}
		existing, err := q.GetUserByID(ctx, userUUID)
		if err != nil {
			return err
		}
		if _, err := q.GetDepartmentByID(ctx, deptUUID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrInvalidReference
			}
			return err
		}

		lookup, err := loadHierarchyLookupTx(ctx, q, deptUUID, reportsToUUID)
		if err != nil {
			return err
		}
		var reportsToStr string
		if reportsToUUID.Valid {
			reportsToStr = reportsToUUID.String()
		}
		if err := org.ValidateReportsTo(org.UserRef{
			ID:           userUUID.String(),
			DepartmentID: deptUUID.String(),
			Tier:         in.Tier,
			IsActive:     in.IsActive,
			ReportsToID:  reportsToStr,
		}, lookup); err != nil {
			return err
		}

		var revokedSessions int64
		if existing.IsActive && !in.IsActive {
			if err := checkUserDeactivationAdminGuardTx(ctx, q, existing); err != nil {
				return err
			}
		}

		if _, err := q.UpdateUser(ctx, dbgen.UpdateUserParams{
			ID:                userUUID,
			DisplayNameJa:     nameJA,
			DisplayNameEn:     nameEN,
			DepartmentID:      deptUUID,
			DepartmentTier:    string(in.Tier),
			ReportsToID:       reportsToUUID,
			IsFinanceApprover: in.IsFinanceApprover,
			IsActive:          in.IsActive,
		}); err != nil {
			return err
		}

		if existing.IsActive && !in.IsActive {
			revokedSessions, err = revokeSessionsAndChallengesTx(ctx, q, userUUID)
			if err != nil {
				return err
			}
		}

		detail, err := loadAdminUserTx(ctx, q, userUUID)
		if err != nil {
			return err
		}
		out = detail

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:      in.ActorID,
			DepartmentID: out.DepartmentID,
			EventType:    "admin.user_updated",
			EntityType:   "user",
			EntityID:     out.ID,
			Metadata: map[string]any{
				"department_tier":     string(out.Tier),
				"is_finance_approver": out.IsFinanceApprover,
				"is_active":           out.IsActive,
				"revoked_sessions":    revokedSessions,
			},
		})
	})
	if err != nil {
		return AdminUserRecord{}, translateConstraintError(err, false)
	}
	return out, nil
}

// DeactivateUser enforces last-active-admin protection, marks targetUserID inactive, revokes all active sessions, and logs admin.user_deactivated atomically.
func (s *OrgStore) DeactivateUser(ctx context.Context, targetUserID, actorID string) (int, error) {
	targetUUID, err := ParseUUID(targetUserID)
	if err != nil {
		return 0, ErrNotFound
	}

	var revoked int
	err = s.withTx(ctx, func(q storeQueries) error {
		if err := acquireLastAdminLockTx(ctx, q); err != nil {
			return err
		}
		existing, err := q.GetUserByID(ctx, targetUUID)
		if err != nil {
			return err
		}
		if existing.IsActive {
			if err := checkUserDeactivationAdminGuardTx(ctx, q, existing); err != nil {
				return err
			}
			if _, err := q.DeactivateUser(ctx, targetUUID); err != nil {
				return err
			}
		}

		n, err := revokeSessionsAndChallengesTx(ctx, q, targetUUID)
		if err != nil {
			return err
		}
		revoked = int(n)

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:      actorID,
			DepartmentID: existing.DepartmentID.String(),
			EventType:    "admin.user_deactivated",
			EntityType:   "user",
			EntityID:     targetUserID,
			Metadata: map[string]any{
				"revoked_sessions": revoked,
			},
		})
	})
	if err != nil {
		return 0, translateConstraintError(err, false)
	}
	return revoked, nil
}

// ReplaceUserRoles enforces last-active-admin protection, replaces user_roles, and logs admin.user_roles_updated atomically.
func (s *OrgStore) ReplaceUserRoles(ctx context.Context, targetUserID string, roleIDs []string, actorID string) ([]string, error) {
	targetUUID, err := ParseUUID(targetUserID)
	if err != nil {
		return nil, ErrNotFound
	}
	roleUUIDs, err := parseRoleIDList(roleIDs)
	if err != nil {
		return nil, err
	}
	assignedByUUID, err := parseOptionalPGUUID(actorID)
	if err != nil {
		return nil, &org.ValidationError{Field: "actor_id", Message: "invalid uuid"}
	}

	var assignedCodes []string
	err = s.withTx(ctx, func(q storeQueries) error {
		if err := acquireLastAdminLockTx(ctx, q); err != nil {
			return err
		}
		targetUser, err := q.GetUserByID(ctx, targetUUID)
		if err != nil {
			return err
		}

		wasActiveAdmin, activeAdminCount, err := inspectActiveAdminStateTx(ctx, q, targetUser)
		if err != nil {
			return err
		}

		remainsActiveAdmin := false
		codes := make([]string, 0, len(roleUUIDs))
		for _, rid := range roleUUIDs {
			r, err := q.GetRoleByID(ctx, rid)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return ErrInvalidReference
				}
				return err
			}
			codes = append(codes, r.Code)
			if targetUser.IsActive && !remainsActiveAdmin {
				perms, err := q.ListPermissionCodesByRole(ctx, rid)
				if err != nil {
					return err
				}
				if slices.Contains(perms, string(org.PermRBACManage)) {
					remainsActiveAdmin = true
				}
			}
		}

		if err := org.ValidateLastActiveAdmin(activeAdminCount, wasActiveAdmin, remainsActiveAdmin); err != nil {
			return err
		}

		if err := q.DeleteUserRolesByUser(ctx, targetUUID); err != nil {
			return err
		}
		for _, rid := range roleUUIDs {
			if err := q.AssignUserRole(ctx, dbgen.AssignUserRoleParams{
				UserID:     targetUUID,
				RoleID:     rid,
				AssignedBy: assignedByUUID,
			}); err != nil {
				return err
			}
		}
		slices.Sort(codes)
		assignedCodes = codes

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:      actorID,
			DepartmentID: targetUser.DepartmentID.String(),
			EventType:    "admin.user_roles_updated",
			EntityType:   "user",
			EntityID:     targetUserID,
			Metadata: map[string]any{
				"roles": assignedCodes,
			},
		})
	})
	if err != nil {
		return nil, translateConstraintError(err, false)
	}
	return assignedCodes, nil
}

func loadAdminUserTx(ctx context.Context, q storeQueries, userUUID pgtype.UUID) (AdminUserRecord, error) {
	u, err := q.GetUserByID(ctx, userUUID)
	if err != nil {
		return AdminUserRecord{}, translateConstraintError(err, false)
	}
	roles, err := q.ListRolesByUser(ctx, userUUID)
	if err != nil {
		return AdminUserRecord{}, translateConstraintError(err, false)
	}
	passkeys, err := q.CountWebAuthnCredentialsByUser(ctx, userUUID)
	if err != nil {
		return AdminUserRecord{}, translateConstraintError(err, false)
	}
	permCodes, err := q.ListPermissionCodesByUser(ctx, userUUID)
	if err != nil {
		return AdminUserRecord{}, translateConstraintError(err, false)
	}
	roleCodes := make([]string, 0, len(roles))
	for _, r := range roles {
		roleCodes = append(roleCodes, r.Code)
	}
	perms := make([]org.Permission, 0, len(permCodes))
	for _, code := range permCodes {
		perms = append(perms, org.Permission(code))
	}
	slices.Sort(perms)
	return AdminUserRecord{
		ID:                u.ID.String(),
		Email:             u.Email,
		DisplayNameJA:     u.DisplayNameJa,
		DisplayNameEN:     u.DisplayNameEn,
		DepartmentID:      u.DepartmentID.String(),
		Tier:              org.Tier(u.DepartmentTier),
		ReportsToID:       uuidStringPtr(u.ReportsToID),
		IsFinanceApprover: u.IsFinanceApprover,
		Locale:            u.Locale,
		IsActive:          u.IsActive,
		Roles:             roleCodes,
		Permissions:       perms,
		PasskeyCount:      int(passkeys),
		CreatedAt:         u.CreatedAt.Time,
		UpdatedAt:         u.UpdatedAt.Time,
	}, nil
}

// GetUserPermissions returns the deduplicated effective permissions held by userID.
// Returns ErrNotFound if userID is invalid or does not exist.
func (s *OrgStore) GetUserPermissions(ctx context.Context, userID string) ([]org.Permission, error) {
	uid, err := ParseUUID(userID)
	if err != nil {
		return nil, ErrNotFound
	}
	if _, err := s.q.GetUserByID(ctx, uid); err != nil {
		return nil, translateConstraintError(err, false)
	}
	codes, err := s.q.ListPermissionCodesByUser(ctx, uid)
	if err != nil {
		return nil, translateConstraintError(err, false)
	}
	perms := make([]org.Permission, 0, len(codes))
	for _, code := range codes {
		perms = append(perms, org.Permission(code))
	}
	slices.Sort(perms)
	return perms, nil
}

// GetRolePermissions returns the deduplicated union of permissions granted by roleIDs.
// Unparseable or nonexistent role IDs are skipped so downstream validation reports 422.
func (s *OrgStore) GetRolePermissions(ctx context.Context, roleIDs []string) ([]org.Permission, error) {
	if len(roleIDs) == 0 {
		return nil, nil
	}
	seen := make(map[org.Permission]struct{})
	var perms []org.Permission
	for _, rawID := range roleIDs {
		rid, err := ParseUUID(strings.TrimSpace(rawID))
		if err != nil {
			continue
		}
		codes, err := s.q.ListPermissionCodesByRole(ctx, rid)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			return nil, translateConstraintError(err, false)
		}
		for _, code := range codes {
			p := org.Permission(code)
			if _, dup := seen[p]; dup {
				continue
			}
			seen[p] = struct{}{}
			perms = append(perms, p)
		}
	}
	slices.Sort(perms)
	return perms, nil
}

// RecordActionDenied appends an admin.action_denied audit event when an actor-vs-target check rejects an operation.
func (s *OrgStore) RecordActionDenied(ctx context.Context, actorID, targetType, targetID, action string, missing []org.Permission) error {
	missingStrs := make([]string, 0, len(missing))
	for _, p := range missing {
		missingStrs = append(missingStrs, string(p))
	}
	return translateConstraintError(insertAuditEntry(ctx, s.q, AuditEntry{
		ActorID:    actorID,
		EventType:  "admin.action_denied",
		EntityType: targetType,
		EntityID:   targetID,
		Metadata: map[string]any{
			"action":              action,
			"missing_permissions": missingStrs,
		},
	}), false)
}
func inspectActiveAdminStateTx(ctx context.Context, q storeQueries, u dbgen.User) (bool, int64, error) {
	if !u.IsActive {
		return false, 0, nil
	}
	perms, err := q.ListPermissionCodesByUser(ctx, u.ID)
	if err != nil {
		return false, 0, err
	}
	if !slices.Contains(perms, string(org.PermRBACManage)) {
		return false, 0, nil
	}
	activeAdmins, err := q.CountActiveUsersWithPermission(ctx, string(org.PermRBACManage))
	if err != nil {
		return false, 0, err
	}
	return true, activeAdmins, nil
}

func checkUserDeactivationAdminGuardTx(ctx context.Context, q storeQueries, u dbgen.User) error {
	wasActiveAdmin, activeAdminCount, err := inspectActiveAdminStateTx(ctx, q, u)
	if err != nil {
		return err
	}
	return org.ValidateLastActiveAdmin(activeAdminCount, wasActiveAdmin, false)
}

func revokeSessionsAndChallengesTx(ctx context.Context, q storeQueries, userUUID pgtype.UUID) (int64, error) {
	revoked, err := q.RevokeAllUserSessions(ctx, userUUID)
	if err != nil {
		return 0, err
	}
	for _, kind := range []auth.ChallengeKind{
		auth.ChallengeKindEmailOTP,
		auth.ChallengeKindWebAuthnLogin,
		auth.ChallengeKindWebAuthnRegister,
	} {
		if _, err := q.ConsumeActiveAuthChallengesForUser(ctx, dbgen.ConsumeActiveAuthChallengesForUserParams{
			UserID: userUUID,
			Kind:   string(kind),
		}); err != nil {
			return 0, err
		}
	}
	return revoked, nil
}
func parseRoleIDList(raw []string) ([]pgtype.UUID, error) {
	seen := make(map[pgtype.UUID]struct{}, len(raw))
	out := make([]pgtype.UUID, 0, len(raw))
	for _, idStr := range raw {
		u, err := ParseUUID(strings.TrimSpace(idStr))
		if err != nil {
			return nil, &org.ValidationError{Field: "role_ids", Message: "invalid role uuid"}
		}
		if _, dup := seen[u]; dup {
			continue
		}
		seen[u] = struct{}{}
		out = append(out, u)
	}
	return out, nil
}

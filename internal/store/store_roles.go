package store

import (
	"context"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

// PermissionRecord aliases org.PermissionItem so OrgStore satisfies consumer interfaces directly.
type PermissionRecord = org.PermissionItem

// RoleRecord aliases org.RoleDetail so OrgStore satisfies consumer interfaces directly.
type RoleRecord = org.RoleDetail

// CreateRoleInput aliases org.CreateRoleInput so OrgStore satisfies consumer interfaces directly.
type CreateRoleInput = org.CreateRoleInput

// UpdateRoleInput aliases org.UpdateRoleInput so OrgStore satisfies consumer interfaces directly.
type UpdateRoleInput = org.UpdateRoleInput

// ListPermissions returns all persisted RBAC permissions ordered by code.
func (s *OrgStore) ListPermissions(ctx context.Context) ([]PermissionRecord, error) {
	rows, err := s.q.ListPermissions(ctx)
	if err != nil {
		return nil, translateConstraintError(err, false)
	}
	out := make([]PermissionRecord, 0, len(rows))
	for _, p := range rows {
		out = append(out, PermissionRecord{
			Code:          org.Permission(p.Code),
			DescriptionJA: p.DescriptionJa,
			DescriptionEN: p.DescriptionEn,
		})
	}
	return out, nil
}

// ListRoles returns all system and custom RBAC roles with permission lists and assigned user counts without N+1 queries.
func (s *OrgStore) ListRoles(ctx context.Context) ([]RoleRecord, error) {
	roles, err := s.q.ListRoles(ctx)
	if err != nil {
		return nil, translateConstraintError(err, false)
	}
	permPairs, err := s.q.ListAllRolePermissions(ctx)
	if err != nil {
		return nil, translateConstraintError(err, false)
	}
	countRows, err := s.q.CountUsersGroupByRole(ctx)
	if err != nil {
		return nil, translateConstraintError(err, false)
	}

	permsByRole := make(map[pgtype.UUID][]org.Permission, len(roles))
	for _, pp := range permPairs {
		permsByRole[pp.RoleID] = append(permsByRole[pp.RoleID], org.Permission(pp.PermissionCode))
	}
	countsByRole := make(map[pgtype.UUID]int, len(countRows))
	for _, cr := range countRows {
		countsByRole[cr.RoleID] = int(cr.UserCount)
	}

	out := make([]RoleRecord, 0, len(roles))
	for _, r := range roles {
		perms := permsByRole[r.ID]
		if perms == nil {
			perms = []org.Permission{}
		}
		out = append(out, toRoleRecord(r, perms, countsByRole[r.ID]))
	}
	return out, nil
}

// ListAdminRolesPage returns a paginated, search-filtered, deterministically sorted slice of roles and the total matching count.
func (s *OrgStore) ListAdminRolesPage(ctx context.Context, params org.ListParams) ([]RoleRecord, int, error) {
	var searchPat pgtype.Text
	if pat := org.ILIKEPattern(params.Search); pat != nil {
		searchPat = pgtype.Text{String: *pat, Valid: true}
	}
	total, err := s.q.CountAdminRoles(ctx, searchPat)
	if err != nil {
		return nil, 0, translateConstraintError(err, false)
	}
	if total == 0 {
		return []RoleRecord{}, 0, nil
	}
	roles, err := s.q.ListAdminRolesPage(ctx, dbgen.ListAdminRolesPageParams{
		SearchPattern: searchPat,
		SortBy:        params.Sort,
		PageLimit:     int32(params.Limit),  //nolint:gosec // G115: ParseListParams bounds Limit to 1..100.
		PageOffset:    int32(params.Offset), //nolint:gosec // G115: ParseListParams bounds Offset >= 0.
	})
	if err != nil {
		return nil, 0, translateConstraintError(err, false)
	}
	if len(roles) == 0 {
		return []RoleRecord{}, int(total), nil
	}
	permPairs, err := s.q.ListAllRolePermissions(ctx)
	if err != nil {
		return nil, 0, translateConstraintError(err, false)
	}
	countRows, err := s.q.CountUsersGroupByRole(ctx)
	if err != nil {
		return nil, 0, translateConstraintError(err, false)
	}

	permsByRole := make(map[pgtype.UUID][]org.Permission, len(roles))
	for _, pp := range permPairs {
		permsByRole[pp.RoleID] = append(permsByRole[pp.RoleID], org.Permission(pp.PermissionCode))
	}
	countsByRole := make(map[pgtype.UUID]int, len(countRows))
	for _, cr := range countRows {
		countsByRole[cr.RoleID] = int(cr.UserCount)
	}

	out := make([]RoleRecord, 0, len(roles))
	for _, r := range roles {
		perms := permsByRole[r.ID]
		if perms == nil {
			perms = []org.Permission{}
		}
		out = append(out, toRoleRecord(r, perms, countsByRole[r.ID]))
	}
	return out, int(total), nil
}

// GetRole returns a single RBAC role detail by ID.
func (s *OrgStore) GetRole(ctx context.Context, roleID string) (RoleRecord, error) {
	rid, err := ParseUUID(roleID)
	if err != nil {
		return RoleRecord{}, ErrNotFound
	}
	return loadRoleTx(ctx, s.q, rid)
}

// CreateRole validates permissions, creates a custom role + role_permissions, and logs admin.role_saved atomically.
func (s *OrgStore) CreateRole(ctx context.Context, in CreateRoleInput) (RoleRecord, error) {
	code := strings.TrimSpace(in.Code)
	nameJA := strings.TrimSpace(in.NameJA)
	nameEN := strings.TrimSpace(in.NameEN)
	if code == "" {
		return RoleRecord{}, &org.ValidationError{Field: "code", Message: "code is required"}
	}
	if nameJA == "" {
		return RoleRecord{}, &org.ValidationError{Field: "name_ja", Message: "name_ja is required"}
	}
	if nameEN == "" {
		return RoleRecord{}, &org.ValidationError{Field: "name_en", Message: "name_en is required"}
	}
	if err := org.ValidatePermissions(in.Permissions); err != nil {
		return RoleRecord{}, err
	}

	roleUUID, err := NewUUID()
	if err != nil {
		return RoleRecord{}, err
	}
	dedupPerms := normalizePermissions(in.Permissions)

	var out RoleRecord
	err = s.withTx(ctx, func(q storeQueries) error {
		created, err := q.CreateRole(ctx, dbgen.CreateRoleParams{
			ID:            roleUUID,
			Code:          code,
			NameJa:        nameJA,
			NameEn:        nameEN,
			DescriptionJa: strings.TrimSpace(in.DescriptionJA),
			DescriptionEn: strings.TrimSpace(in.DescriptionEN),
			IsSystem:      false,
		})
		if err != nil {
			return err
		}
		for _, p := range dedupPerms {
			if err := q.AddRolePermission(ctx, dbgen.AddRolePermissionParams{
				RoleID:         created.ID,
				PermissionCode: string(p),
			}); err != nil {
				return err
			}
		}
		out = toRoleRecord(created, dedupPerms, 0)

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    in.ActorID,
			EventType:  "admin.role_saved",
			EntityType: "role",
			EntityID:   out.ID,
			Metadata: map[string]any{
				"action":      "created",
				"code":        out.Code,
				"permissions": permissionStrings(out.Permissions),
			},
		})
	})
	if err != nil {
		return RoleRecord{}, translateConstraintError(err, false)
	}
	return out, nil
}

// UpdateRole validates permissions + system-role code immutability + last-active-admin protection, updates role + role_permissions, and logs admin.role_saved atomically.
func (s *OrgStore) UpdateRole(ctx context.Context, in UpdateRoleInput) (RoleRecord, error) {
	rid, err := ParseUUID(in.ID)
	if err != nil {
		return RoleRecord{}, ErrNotFound
	}
	nameJA := strings.TrimSpace(in.NameJA)
	nameEN := strings.TrimSpace(in.NameEN)
	if nameJA == "" {
		return RoleRecord{}, &org.ValidationError{Field: "name_ja", Message: "name_ja is required"}
	}
	if nameEN == "" {
		return RoleRecord{}, &org.ValidationError{Field: "name_en", Message: "name_en is required"}
	}
	if err := org.ValidatePermissions(in.Permissions); err != nil {
		return RoleRecord{}, err
	}
	dedupPerms := normalizePermissions(in.Permissions)

	var out RoleRecord
	err = s.withTx(ctx, func(q storeQueries) error {
		if err := acquireLastAdminLockTx(ctx, q); err != nil {
			return err
		}
		existing, err := q.GetRoleByID(ctx, rid)
		if err != nil {
			return err
		}
		if in.NewCode != "" {
			if err := org.ValidateRenameRoleCode(org.Role{
				ID:       existing.ID.String(),
				Code:     existing.Code,
				IsSystem: existing.IsSystem,
			}, strings.TrimSpace(in.NewCode)); err != nil {
				return err
			}
		}

		beforeAdmins, err := q.CountActiveUsersWithPermission(ctx, string(org.PermRBACManage))
		if err != nil {
			return err
		}

		updated, err := q.UpdateRole(ctx, dbgen.UpdateRoleParams{
			ID:            rid,
			NameJa:        nameJA,
			NameEn:        nameEN,
			DescriptionJa: strings.TrimSpace(in.DescriptionJA),
			DescriptionEn: strings.TrimSpace(in.DescriptionEN),
		})
		if err != nil {
			return err
		}

		if err := q.DeleteRolePermissionsByRole(ctx, rid); err != nil {
			return err
		}
		for _, p := range dedupPerms {
			if err := q.AddRolePermission(ctx, dbgen.AddRolePermissionParams{
				RoleID:         rid,
				PermissionCode: string(p),
			}); err != nil {
				return err
			}
		}

		if beforeAdmins > 0 && !slices.Contains(dedupPerms, org.PermRBACManage) {
			afterAdmins, err := q.CountActiveUsersWithPermission(ctx, string(org.PermRBACManage))
			if err != nil {
				return err
			}
			if afterAdmins == 0 {
				if err := org.ValidateLastActiveAdmin(1, true, false); err != nil {
					return err
				}
			}
		}

		userCount, err := q.CountUsersWithRole(ctx, rid)
		if err != nil {
			return err
		}
		out = toRoleRecord(updated, dedupPerms, int(userCount))

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    in.ActorID,
			EventType:  "admin.role_saved",
			EntityType: "role",
			EntityID:   out.ID,
			Metadata: map[string]any{
				"action":      "updated",
				"code":        out.Code,
				"permissions": permissionStrings(out.Permissions),
			},
		})
	})
	if err != nil {
		return RoleRecord{}, translateConstraintError(err, false)
	}
	return out, nil
}

// DeleteRole enforces system-role and in-use guards, deletes custom roleID, and logs admin.role_deleted atomically.
func (s *OrgStore) DeleteRole(ctx context.Context, roleID, actorID string) error {
	rid, err := ParseUUID(roleID)
	if err != nil {
		return ErrNotFound
	}
	err = s.withTx(ctx, func(q storeQueries) error {
		if err := acquireLastAdminLockTx(ctx, q); err != nil {
			return err
		}
		existing, err := q.GetRoleByID(ctx, rid)
		if err != nil {
			return err
		}
		assignedCount, err := q.CountUsersWithRole(ctx, rid)
		if err != nil {
			return err
		}
		if err := org.ValidateDeleteRole(org.Role{
			ID:       existing.ID.String(),
			Code:     existing.Code,
			IsSystem: existing.IsSystem,
		}, assignedCount); err != nil {
			return err
		}
		affected, err := q.DeleteRoleIfCustom(ctx, rid)
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrNotFound
		}
		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    actorID,
			EventType:  "admin.role_deleted",
			EntityType: "role",
			EntityID:   roleID,
			Metadata: map[string]any{
				"code": existing.Code,
			},
		})
	})
	return translateConstraintError(err, true)
}
func loadRoleTx(ctx context.Context, q storeQueries, roleUUID pgtype.UUID) (RoleRecord, error) {
	r, err := q.GetRoleByID(ctx, roleUUID)
	if err != nil {
		return RoleRecord{}, translateConstraintError(err, false)
	}
	codes, err := q.ListPermissionCodesByRole(ctx, roleUUID)
	if err != nil {
		return RoleRecord{}, translateConstraintError(err, false)
	}
	userCount, err := q.CountUsersWithRole(ctx, roleUUID)
	if err != nil {
		return RoleRecord{}, translateConstraintError(err, false)
	}
	perms := make([]org.Permission, 0, len(codes))
	for _, c := range codes {
		perms = append(perms, org.Permission(c))
	}
	return toRoleRecord(r, perms, int(userCount)), nil
}
func toRoleRecord(r dbgen.Role, perms []org.Permission, userCount int) RoleRecord {
	return RoleRecord{
		ID:            r.ID.String(),
		Code:          r.Code,
		NameJA:        r.NameJa,
		NameEN:        r.NameEn,
		DescriptionJA: r.DescriptionJa,
		DescriptionEN: r.DescriptionEn,
		IsSystem:      r.IsSystem,
		Permissions:   perms,
		UserCount:     userCount,
		CreatedAt:     r.CreatedAt.Time,
		UpdatedAt:     r.UpdatedAt.Time,
	}
}
func normalizePermissions(in []org.Permission) []org.Permission {
	seen := make(map[org.Permission]struct{}, len(in))
	out := make([]org.Permission, 0, len(in))
	for _, p := range in {
		if _, dup := seen[p]; dup {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}

func permissionStrings(perms []org.Permission) []string {
	out := make([]string, 0, len(perms))
	for _, p := range perms {
		out = append(out, string(p))
	}
	return out
}

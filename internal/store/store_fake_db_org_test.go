package store

import (
	"context"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

func (db *fakeStoreDB) CreateDepartment(_ context.Context, arg dbgen.CreateDepartmentParams) (dbgen.Department, error) {
	for _, existing := range db.departments {
		if existing.Code == arg.Code {
			return dbgen.Department{}, &pgconn.PgError{Code: "23505", ConstraintName: "departments_code_key"}
		}
	}
	d := dbgen.Department{
		ID:                      arg.ID,
		Code:                    arg.Code,
		NameJa:                  arg.NameJa,
		NameEn:                  arg.NameEn,
		PrimarySectionChiefID:   arg.PrimarySectionChiefID,
		PrimaryDepartmentHeadID: arg.PrimaryDepartmentHeadID,
		IsActive:                arg.IsActive,
		CreatedAt:               db.ts(db.now),
		UpdatedAt:               db.ts(db.now),
	}
	db.departments[arg.ID] = d
	return d, nil
}

func (db *fakeStoreDB) GetDepartmentByID(_ context.Context, id pgtype.UUID) (dbgen.Department, error) {
	d, ok := db.departments[id]
	if !ok {
		return dbgen.Department{}, pgx.ErrNoRows
	}
	return d, nil
}

func (db *fakeStoreDB) GetDepartmentByCode(_ context.Context, code string) (dbgen.Department, error) {
	for _, d := range db.departments {
		if d.Code == code {
			return d, nil
		}
	}
	return dbgen.Department{}, pgx.ErrNoRows
}

func (db *fakeStoreDB) ListActiveDepartments(_ context.Context) ([]dbgen.Department, error) {
	var out []dbgen.Department
	for _, d := range db.departments {
		if d.IsActive {
			out = append(out, d)
		}
	}
	slices.SortFunc(out, func(a, b dbgen.Department) int { return strings.Compare(a.Code, b.Code) })
	return out, nil
}

func (db *fakeStoreDB) ListAllDepartments(_ context.Context) ([]dbgen.Department, error) {
	out := make([]dbgen.Department, 0, len(db.departments))
	for _, d := range db.departments {
		out = append(out, d)
	}
	slices.SortFunc(out, func(a, b dbgen.Department) int { return strings.Compare(a.Code, b.Code) })
	return out, nil
}

func (db *fakeStoreDB) UpdateDepartment(_ context.Context, arg dbgen.UpdateDepartmentParams) (dbgen.Department, error) {
	d, ok := db.departments[arg.ID]
	if !ok {
		return dbgen.Department{}, pgx.ErrNoRows
	}
	d.NameJa = arg.NameJa
	d.NameEn = arg.NameEn
	d.PrimarySectionChiefID = arg.PrimarySectionChiefID
	d.PrimaryDepartmentHeadID = arg.PrimaryDepartmentHeadID
	d.IsActive = arg.IsActive
	d.UpdatedAt = db.ts(db.now)
	db.departments[arg.ID] = d
	return d, nil
}

func (db *fakeStoreDB) CountUsersInDepartment(_ context.Context, departmentID pgtype.UUID) (int64, error) {
	var n int64
	for _, u := range db.users {
		if u.DepartmentID == departmentID {
			n++
		}
	}
	return n, nil
}

func (db *fakeStoreDB) CountUsersGroupByDepartment(_ context.Context) ([]dbgen.CountUsersGroupByDepartmentRow, error) {
	counts := make(map[pgtype.UUID]int64)
	for _, u := range db.users {
		counts[u.DepartmentID]++
	}
	out := make([]dbgen.CountUsersGroupByDepartmentRow, 0, len(counts))
	for id, c := range counts {
		out = append(out, dbgen.CountUsersGroupByDepartmentRow{DepartmentID: id, MemberCount: c})
	}
	return out, nil
}

func (db *fakeStoreDB) DeleteDepartment(_ context.Context, id pgtype.UUID) (int64, error) {
	for _, u := range db.users {
		if u.DepartmentID == id {
			return 0, &pgconn.PgError{Code: "23503", ConstraintName: "users_department_id_fkey"}
		}
	}
	if _, ok := db.departments[id]; !ok {
		return 0, nil
	}
	delete(db.departments, id)
	return 1, nil
}

func (db *fakeStoreDB) CreateUser(_ context.Context, arg dbgen.CreateUserParams) (dbgen.User, error) {
	if _, ok := db.departments[arg.DepartmentID]; !ok {
		return dbgen.User{}, &pgconn.PgError{Code: "23503", ConstraintName: "users_department_id_fkey"}
	}
	for _, existing := range db.users {
		if strings.EqualFold(existing.Email, arg.Email) {
			return dbgen.User{}, &pgconn.PgError{Code: "23505", ConstraintName: "uq_users_email_lower"}
		}
	}
	u := dbgen.User{
		ID:                arg.ID,
		Email:             arg.Email,
		PasswordHash:      arg.PasswordHash,
		DisplayNameJa:     arg.DisplayNameJa,
		DisplayNameEn:     arg.DisplayNameEn,
		DepartmentID:      arg.DepartmentID,
		DepartmentTier:    arg.DepartmentTier,
		ReportsToID:       arg.ReportsToID,
		IsFinanceApprover: arg.IsFinanceApprover,
		Locale:            arg.Locale,
		IsActive:          arg.IsActive,
		CreatedAt:         db.ts(db.now),
		UpdatedAt:         db.ts(db.now),
	}
	db.users[arg.ID] = u
	return u, nil
}

func (db *fakeStoreDB) GetUserByID(_ context.Context, id pgtype.UUID) (dbgen.User, error) {
	u, ok := db.users[id]
	if !ok {
		return dbgen.User{}, pgx.ErrNoRows
	}
	return u, nil
}

func (db *fakeStoreDB) GetUserByEmail(_ context.Context, lower string) (dbgen.User, error) {
	for _, u := range db.users {
		if strings.EqualFold(u.Email, lower) {
			return u, nil
		}
	}
	return dbgen.User{}, pgx.ErrNoRows
}

func (db *fakeStoreDB) GetUserRefByID(_ context.Context, id pgtype.UUID) (dbgen.GetUserRefByIDRow, error) {
	u, ok := db.users[id]
	if !ok {
		return dbgen.GetUserRefByIDRow{}, pgx.ErrNoRows
	}
	return dbgen.GetUserRefByIDRow{
		ID:             u.ID,
		DepartmentID:   u.DepartmentID,
		DepartmentTier: u.DepartmentTier,
		IsActive:       u.IsActive,
		ReportsToID:    u.ReportsToID,
	}, nil
}

func (db *fakeStoreDB) ListUserRefsByDepartment(_ context.Context, departmentID pgtype.UUID) ([]dbgen.ListUserRefsByDepartmentRow, error) {
	var out []dbgen.ListUserRefsByDepartmentRow
	for _, u := range db.users {
		if u.DepartmentID == departmentID {
			out = append(out, dbgen.ListUserRefsByDepartmentRow{
				ID:             u.ID,
				DepartmentID:   u.DepartmentID,
				DepartmentTier: u.DepartmentTier,
				IsActive:       u.IsActive,
				ReportsToID:    u.ReportsToID,
			})
		}
	}
	return out, nil
}

func (db *fakeStoreDB) ListActiveDepartmentHeads(_ context.Context) ([]dbgen.ListActiveDepartmentHeadsRow, error) {
	var out []dbgen.ListActiveDepartmentHeadsRow
	for _, u := range db.users {
		if u.IsActive && u.DepartmentTier == string(org.TierDepartmentHead) {
			out = append(out, dbgen.ListActiveDepartmentHeadsRow{
				ID:             u.ID,
				DisplayNameJa:  u.DisplayNameJa,
				DisplayNameEn:  u.DisplayNameEn,
				DepartmentID:   u.DepartmentID,
				DepartmentTier: u.DepartmentTier,
			})
		}
	}
	return out, nil
}

func (db *fakeStoreDB) ListUsersDirectory(_ context.Context) ([]dbgen.ListUsersDirectoryRow, error) {
	var out []dbgen.ListUsersDirectoryRow
	for _, u := range db.users {
		if u.IsActive {
			out = append(out, dbgen.ListUsersDirectoryRow{
				ID:             u.ID,
				DisplayNameJa:  u.DisplayNameJa,
				DisplayNameEn:  u.DisplayNameEn,
				DepartmentID:   u.DepartmentID,
				DepartmentTier: u.DepartmentTier,
			})
		}
	}
	return out, nil
}

func (db *fakeStoreDB) CountUsersDirectory(_ context.Context, _ pgtype.Text) (int64, error) {
	var n int64
	for _, u := range db.users {
		if u.IsActive {
			n++
		}
	}
	return n, nil
}

func (db *fakeStoreDB) ListUsersDirectoryPage(_ context.Context, arg dbgen.ListUsersDirectoryPageParams) ([]dbgen.ListUsersDirectoryPageRow, error) {
	var out []dbgen.ListUsersDirectoryPageRow
	for _, u := range db.users {
		if u.IsActive {
			out = append(out, dbgen.ListUsersDirectoryPageRow{
				ID:             u.ID,
				DisplayNameJa:  u.DisplayNameJa,
				DisplayNameEn:  u.DisplayNameEn,
				DepartmentID:   u.DepartmentID,
				DepartmentTier: u.DepartmentTier,
			})
		}
	}
	start := int(arg.PageOffset)
	if start >= len(out) {
		return nil, nil
	}
	end := min(start+int(arg.PageLimit), len(out))
	return out[start:end], nil
}

func (db *fakeStoreDB) ListUsersFiltered(_ context.Context, arg dbgen.ListUsersFilteredParams) ([]dbgen.ListUsersFilteredRow, error) {
	var out []dbgen.ListUsersFilteredRow
	for _, u := range db.users {
		if arg.DepartmentID.Valid && u.DepartmentID != arg.DepartmentID {
			continue
		}
		if arg.DepartmentTier.Valid && u.DepartmentTier != arg.DepartmentTier.String {
			continue
		}
		if arg.IsActive.Valid && u.IsActive != arg.IsActive.Bool {
			continue
		}
		if arg.RoleCode.Valid {
			matched := false
			for roleID := range db.userRoles[u.ID] {
				if r, ok := db.roles[roleID]; ok && r.Code == arg.RoleCode.String {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		out = append(out, dbgen.ListUsersFilteredRow{
			ID:                u.ID,
			Email:             u.Email,
			DisplayNameJa:     u.DisplayNameJa,
			DisplayNameEn:     u.DisplayNameEn,
			DepartmentID:      u.DepartmentID,
			DepartmentTier:    u.DepartmentTier,
			ReportsToID:       u.ReportsToID,
			IsFinanceApprover: u.IsFinanceApprover,
			Locale:            u.Locale,
			IsActive:          u.IsActive,
			CreatedAt:         u.CreatedAt,
			UpdatedAt:         u.UpdatedAt,
		})
	}
	slices.SortFunc(out, func(a, b dbgen.ListUsersFilteredRow) int { return strings.Compare(a.Email, b.Email) })
	return out, nil
}

func (db *fakeStoreDB) ListUsersByDepartmentAndTier(_ context.Context, arg dbgen.ListUsersByDepartmentAndTierParams) ([]dbgen.ListUsersByDepartmentAndTierRow, error) {
	var out []dbgen.ListUsersByDepartmentAndTierRow
	for _, u := range db.users {
		if u.IsActive && u.DepartmentID == arg.DepartmentID && u.DepartmentTier == arg.DepartmentTier {
			out = append(out, dbgen.ListUsersByDepartmentAndTierRow{
				ID:                u.ID,
				Email:             u.Email,
				DisplayNameJa:     u.DisplayNameJa,
				DisplayNameEn:     u.DisplayNameEn,
				DepartmentID:      u.DepartmentID,
				DepartmentTier:    u.DepartmentTier,
				ReportsToID:       u.ReportsToID,
				IsFinanceApprover: u.IsFinanceApprover,
				Locale:            u.Locale,
				IsActive:          u.IsActive,
				CreatedAt:         u.CreatedAt,
				UpdatedAt:         u.UpdatedAt,
			})
		}
	}
	return out, nil
}

func (db *fakeStoreDB) UpdateUser(_ context.Context, arg dbgen.UpdateUserParams) (dbgen.User, error) {
	u, ok := db.users[arg.ID]
	if !ok {
		return dbgen.User{}, pgx.ErrNoRows
	}
	u.DisplayNameJa = arg.DisplayNameJa
	u.DisplayNameEn = arg.DisplayNameEn
	u.DepartmentID = arg.DepartmentID
	u.DepartmentTier = arg.DepartmentTier
	u.ReportsToID = arg.ReportsToID
	u.IsFinanceApprover = arg.IsFinanceApprover
	u.IsActive = arg.IsActive
	u.UpdatedAt = db.ts(db.now)
	db.users[arg.ID] = u
	return u, nil
}

func (db *fakeStoreDB) UpdateUserLocale(_ context.Context, arg dbgen.UpdateUserLocaleParams) (dbgen.UpdateUserLocaleRow, error) {
	u, ok := db.users[arg.ID]
	if !ok {
		return dbgen.UpdateUserLocaleRow{}, pgx.ErrNoRows
	}
	u.Locale = arg.Locale
	u.UpdatedAt = db.ts(db.now)
	db.users[arg.ID] = u
	return dbgen.UpdateUserLocaleRow{ID: u.ID, Locale: u.Locale, UpdatedAt: u.UpdatedAt}, nil
}

func (db *fakeStoreDB) UpdateUserPasswordHash(_ context.Context, arg dbgen.UpdateUserPasswordHashParams) (int64, error) {
	u, ok := db.users[arg.ID]
	if !ok {
		return 0, nil
	}
	u.PasswordHash = arg.PasswordHash
	u.UpdatedAt = db.ts(db.now)
	db.users[arg.ID] = u
	return 1, nil
}

func (db *fakeStoreDB) DeactivateUser(_ context.Context, id pgtype.UUID) (int64, error) {
	if err := db.maybeFail("DeactivateUser"); err != nil {
		return 0, err
	}
	u, ok := db.users[id]
	if !ok || !u.IsActive {
		return 0, nil
	}
	u.IsActive = false
	u.UpdatedAt = db.ts(db.now)
	db.users[id] = u
	return 1, nil
}

func (db *fakeStoreDB) UpsertPermission(_ context.Context, arg dbgen.UpsertPermissionParams) (dbgen.Permission, error) {
	p := dbgen.Permission{
		Code:          arg.Code,
		DescriptionJa: arg.DescriptionJa,
		DescriptionEn: arg.DescriptionEn,
		CreatedAt:     db.ts(db.now),
	}
	db.permissions[arg.Code] = p
	return p, nil
}

func (db *fakeStoreDB) ListPermissions(_ context.Context) ([]dbgen.Permission, error) {
	out := make([]dbgen.Permission, 0, len(db.permissions))
	for _, p := range db.permissions {
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b dbgen.Permission) int { return strings.Compare(a.Code, b.Code) })
	return out, nil
}

func (db *fakeStoreDB) CreateRole(_ context.Context, arg dbgen.CreateRoleParams) (dbgen.Role, error) {
	for _, existing := range db.roles {
		if existing.Code == arg.Code {
			return dbgen.Role{}, &pgconn.PgError{Code: "23505", ConstraintName: "roles_code_key"}
		}
	}
	r := dbgen.Role{
		ID:            arg.ID,
		Code:          arg.Code,
		NameJa:        arg.NameJa,
		NameEn:        arg.NameEn,
		DescriptionJa: arg.DescriptionJa,
		DescriptionEn: arg.DescriptionEn,
		IsSystem:      arg.IsSystem,
		CreatedAt:     db.ts(db.now),
		UpdatedAt:     db.ts(db.now),
	}
	db.roles[arg.ID] = r
	return r, nil
}

func (db *fakeStoreDB) GetRoleByID(_ context.Context, id pgtype.UUID) (dbgen.Role, error) {
	r, ok := db.roles[id]
	if !ok {
		return dbgen.Role{}, pgx.ErrNoRows
	}
	return r, nil
}

func (db *fakeStoreDB) GetRoleByCode(_ context.Context, code string) (dbgen.Role, error) {
	for _, r := range db.roles {
		if r.Code == code {
			return r, nil
		}
	}
	return dbgen.Role{}, pgx.ErrNoRows
}

func (db *fakeStoreDB) ListRoles(_ context.Context) ([]dbgen.Role, error) {
	out := make([]dbgen.Role, 0, len(db.roles))
	for _, r := range db.roles {
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b dbgen.Role) int {
		if a.IsSystem != b.IsSystem {
			if a.IsSystem {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Code, b.Code)
	})
	return out, nil
}

func (db *fakeStoreDB) UpdateRole(_ context.Context, arg dbgen.UpdateRoleParams) (dbgen.Role, error) {
	r, ok := db.roles[arg.ID]
	if !ok {
		return dbgen.Role{}, pgx.ErrNoRows
	}
	r.NameJa = arg.NameJa
	r.NameEn = arg.NameEn
	r.DescriptionJa = arg.DescriptionJa
	r.DescriptionEn = arg.DescriptionEn
	r.UpdatedAt = db.ts(db.now)
	db.roles[arg.ID] = r
	return r, nil
}

func (db *fakeStoreDB) DeleteRoleIfCustom(_ context.Context, id pgtype.UUID) (int64, error) {
	r, ok := db.roles[id]
	if !ok || r.IsSystem {
		return 0, nil
	}
	for _, rolesMap := range db.userRoles {
		if _, assigned := rolesMap[id]; assigned {
			return 0, &pgconn.PgError{Code: "23503", ConstraintName: "user_roles_role_id_fkey"}
		}
	}
	delete(db.roles, id)
	delete(db.rolePerms, id)
	return 1, nil
}

func (db *fakeStoreDB) AddRolePermission(_ context.Context, arg dbgen.AddRolePermissionParams) error {
	if db.rolePerms[arg.RoleID] == nil {
		db.rolePerms[arg.RoleID] = make(map[string]struct{})
	}
	db.rolePerms[arg.RoleID][arg.PermissionCode] = struct{}{}
	return nil
}

func (db *fakeStoreDB) DeleteRolePermissionsByRole(_ context.Context, roleID pgtype.UUID) error {
	delete(db.rolePerms, roleID)
	return nil
}

func (db *fakeStoreDB) ListPermissionCodesByRole(_ context.Context, roleID pgtype.UUID) ([]string, error) {
	var out []string
	for p := range db.rolePerms[roleID] {
		out = append(out, p)
	}
	slices.Sort(out)
	return out, nil
}

func (db *fakeStoreDB) ListAllRolePermissions(_ context.Context) ([]dbgen.ListAllRolePermissionsRow, error) {
	var out []dbgen.ListAllRolePermissionsRow
	for roleID, perms := range db.rolePerms {
		for p := range perms {
			out = append(out, dbgen.ListAllRolePermissionsRow{RoleID: roleID, PermissionCode: p})
		}
	}
	slices.SortFunc(out, func(a, b dbgen.ListAllRolePermissionsRow) int {
		if c := strings.Compare(a.RoleID.String(), b.RoleID.String()); c != 0 {
			return c
		}
		return strings.Compare(a.PermissionCode, b.PermissionCode)
	})
	return out, nil
}

func (db *fakeStoreDB) AssignUserRole(_ context.Context, arg dbgen.AssignUserRoleParams) error {
	if _, ok := db.roles[arg.RoleID]; !ok {
		return &pgconn.PgError{Code: "23503", ConstraintName: "user_roles_role_id_fkey"}
	}
	if db.userRoles[arg.UserID] == nil {
		db.userRoles[arg.UserID] = make(map[pgtype.UUID]dbgen.UserRole)
	}
	db.userRoles[arg.UserID][arg.RoleID] = dbgen.UserRole{
		UserID:     arg.UserID,
		RoleID:     arg.RoleID,
		AssignedBy: arg.AssignedBy,
		AssignedAt: db.ts(db.now),
	}
	return nil
}

func (db *fakeStoreDB) DeleteUserRolesByUser(_ context.Context, userID pgtype.UUID) error {
	delete(db.userRoles, userID)
	return nil
}

func (db *fakeStoreDB) ListRolesByUser(_ context.Context, userID pgtype.UUID) ([]dbgen.Role, error) {
	var out []dbgen.Role
	for roleID := range db.userRoles[userID] {
		if r, ok := db.roles[roleID]; ok {
			out = append(out, r)
		}
	}
	slices.SortFunc(out, func(a, b dbgen.Role) int { return strings.Compare(a.Code, b.Code) })
	return out, nil
}

func (db *fakeStoreDB) ListRoleCodesByUsers(_ context.Context, userIDs []pgtype.UUID) ([]dbgen.ListRoleCodesByUsersRow, error) {
	var out []dbgen.ListRoleCodesByUsersRow
	for _, uid := range userIDs {
		for roleID := range db.userRoles[uid] {
			if r, ok := db.roles[roleID]; ok {
				out = append(out, dbgen.ListRoleCodesByUsersRow{UserID: uid, Code: r.Code})
			}
		}
	}
	slices.SortFunc(out, func(a, b dbgen.ListRoleCodesByUsersRow) int {
		if c := strings.Compare(a.UserID.String(), b.UserID.String()); c != 0 {
			return c
		}
		return strings.Compare(a.Code, b.Code)
	})
	return out, nil
}

func (db *fakeStoreDB) ListPermissionCodesByUser(_ context.Context, userID pgtype.UUID) ([]string, error) {
	seen := make(map[string]struct{})
	for roleID := range db.userRoles[userID] {
		for p := range db.rolePerms[roleID] {
			seen[p] = struct{}{}
		}
	}
	out := make([]string, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	slices.Sort(out)
	return out, nil
}

func (db *fakeStoreDB) CountUsersWithRole(_ context.Context, roleID pgtype.UUID) (int64, error) {
	var n int64
	for _, rm := range db.userRoles {
		if _, ok := rm[roleID]; ok {
			n++
		}
	}
	return n, nil
}

func (db *fakeStoreDB) CountUsersGroupByRole(_ context.Context) ([]dbgen.CountUsersGroupByRoleRow, error) {
	counts := make(map[pgtype.UUID]int64)
	for _, rm := range db.userRoles {
		for rid := range rm {
			counts[rid]++
		}
	}
	out := make([]dbgen.CountUsersGroupByRoleRow, 0, len(counts))
	for rid, c := range counts {
		out = append(out, dbgen.CountUsersGroupByRoleRow{RoleID: rid, UserCount: c})
	}
	return out, nil
}

func (db *fakeStoreDB) CountActiveUsersWithPermission(_ context.Context, permissionCode string) (int64, error) {
	var n int64
	for uid, u := range db.users {
		if !u.IsActive {
			continue
		}
		hasPerm := false
		for rid := range db.userRoles[uid] {
			if _, ok := db.rolePerms[rid][permissionCode]; ok {
				hasPerm = true
				break
			}
		}
		if hasPerm {
			n++
		}
	}
	return n, nil
}

func (db *fakeStoreDB) CountAdminDepartments(_ context.Context, _ pgtype.Text) (int64, error) {
	return int64(len(db.departments)), nil
}

func (db *fakeStoreDB) ListAdminDepartmentsPage(ctx context.Context, _ dbgen.ListAdminDepartmentsPageParams) ([]dbgen.Department, error) {
	return db.ListAllDepartments(ctx)
}

func (db *fakeStoreDB) CountAdminUsers(_ context.Context, _ dbgen.CountAdminUsersParams) (int64, error) {
	return int64(len(db.users)), nil
}

func (db *fakeStoreDB) ListAdminUsersPage(_ context.Context, _ dbgen.ListAdminUsersPageParams) ([]dbgen.ListAdminUsersPageRow, error) {
	return []dbgen.ListAdminUsersPageRow{}, nil
}

func (db *fakeStoreDB) CountAdminRoles(_ context.Context, _ pgtype.Text) (int64, error) {
	return int64(len(db.roles)), nil
}

func (db *fakeStoreDB) ListAdminRolesPage(ctx context.Context, _ dbgen.ListAdminRolesPageParams) ([]dbgen.Role, error) {
	return db.ListRoles(ctx)
}

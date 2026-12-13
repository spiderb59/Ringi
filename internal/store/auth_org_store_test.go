package store

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store/dbgen"
	"github.com/spiderb59/ringi/internal/testgen"
)

// fakeUnit2DB is an in-memory transactional implementation of unit2Queries for fast unit tests.
// Every withTx call clones state and commits ONLY when fn returns nil, proving atomic rollback semantics.
type fakeUnit2DB struct {
	now         time.Time
	meta        map[string]dbgen.SystemMetum
	departments map[pgtype.UUID]dbgen.Department
	users       map[pgtype.UUID]dbgen.User
	permissions map[string]dbgen.Permission
	roles       map[pgtype.UUID]dbgen.Role
	rolePerms   map[pgtype.UUID]map[string]struct{}
	userRoles   map[pgtype.UUID]map[pgtype.UUID]dbgen.UserRole
	passkeys    map[pgtype.UUID]dbgen.WebauthnCredential
	challenges  map[pgtype.UUID]dbgen.AuthChallenge
	sessions    map[pgtype.UUID]dbgen.Session
	audits      []dbgen.AuditEvent
	failNextOp  string
	injectedErr error
}

func newFakeUnit2DB(now time.Time) *fakeUnit2DB {
	return &fakeUnit2DB{
		now:         now,
		meta:        make(map[string]dbgen.SystemMetum),
		departments: make(map[pgtype.UUID]dbgen.Department),
		users:       make(map[pgtype.UUID]dbgen.User),
		permissions: make(map[string]dbgen.Permission),
		roles:       make(map[pgtype.UUID]dbgen.Role),
		rolePerms:   make(map[pgtype.UUID]map[string]struct{}),
		userRoles:   make(map[pgtype.UUID]map[pgtype.UUID]dbgen.UserRole),
		passkeys:    make(map[pgtype.UUID]dbgen.WebauthnCredential),
		challenges:  make(map[pgtype.UUID]dbgen.AuthChallenge),
		sessions:    make(map[pgtype.UUID]dbgen.Session),
	}
}

func (db *fakeUnit2DB) clone() *fakeUnit2DB {
	cp := &fakeUnit2DB{
		now:         db.now,
		meta:        maps.Clone(db.meta),
		departments: maps.Clone(db.departments),
		users:       maps.Clone(db.users),
		permissions: maps.Clone(db.permissions),
		roles:       maps.Clone(db.roles),
		rolePerms:   make(map[pgtype.UUID]map[string]struct{}, len(db.rolePerms)),
		userRoles:   make(map[pgtype.UUID]map[pgtype.UUID]dbgen.UserRole, len(db.userRoles)),
		passkeys:    make(map[pgtype.UUID]dbgen.WebauthnCredential, len(db.passkeys)),
		challenges:  make(map[pgtype.UUID]dbgen.AuthChallenge, len(db.challenges)),
		sessions:    make(map[pgtype.UUID]dbgen.Session, len(db.sessions)),
		audits:      slices.Clone(db.audits),
		failNextOp:  db.failNextOp,
		injectedErr: db.injectedErr,
	}
	for k, v := range db.rolePerms {
		cp.rolePerms[k] = maps.Clone(v)
	}
	for k, v := range db.userRoles {
		cp.userRoles[k] = maps.Clone(v)
	}
	for k, v := range db.passkeys {
		v.CredentialID = slices.Clone(v.CredentialID)
		v.PublicKey = slices.Clone(v.PublicKey)
		v.Transports = slices.Clone(v.Transports)
		cp.passkeys[k] = v
	}
	for k, v := range db.challenges {
		v.TokenHash = slices.Clone(v.TokenHash)
		v.OtpHash = slices.Clone(v.OtpHash)
		v.CeremonyData = slices.Clone(v.CeremonyData)
		cp.challenges[k] = v
	}
	for k, v := range db.sessions {
		v.TokenHash = slices.Clone(v.TokenHash)
		cp.sessions[k] = v
	}
	return cp
}

func (db *fakeUnit2DB) withTx(ctx context.Context, fn func(q unit2Queries) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	txCopy := db.clone()
	// One-shot fault injection applies only to this transaction attempt, not subsequent retries after rollback.
	db.failNextOp = ""
	db.injectedErr = nil
	if err := fn(txCopy); err != nil {
		return err
	}
	*db = *txCopy
	return nil
}

func (db *fakeUnit2DB) maybeFail(op string) error {
	if db.failNextOp == op {
		err := db.injectedErr
		if err == nil {
			err = errors.New("simulated failure on " + op)
		}
		db.failNextOp = ""
		return err
	}
	return nil
}

func (db *fakeUnit2DB) ts(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func (db *fakeUnit2DB) InsertAuditEvent(_ context.Context, arg dbgen.InsertAuditEventParams) (dbgen.AuditEvent, error) {
	if err := db.maybeFail("InsertAuditEvent"); err != nil {
		return dbgen.AuditEvent{}, err
	}
	ev := dbgen.AuditEvent{
		ID:           int64(len(db.audits) + 1),
		PublicID:     arg.PublicID,
		OccurredAt:   db.ts(db.now),
		ActorKind:    arg.ActorKind,
		ActorID:      arg.ActorID,
		OnBehalfOfID: arg.OnBehalfOfID,
		DepartmentID: arg.DepartmentID,
		EventType:    arg.EventType,
		EntityType:   arg.EntityType,
		EntityID:     arg.EntityID,
		RequestID:    arg.RequestID,
		Metadata:     slices.Clone(arg.Metadata),
	}
	db.audits = append(db.audits, ev)
	return ev, nil
}

func (db *fakeUnit2DB) GetSystemMetaValue(_ context.Context, key string) (string, error) {
	m, ok := db.meta[key]
	if !ok {
		return "", pgx.ErrNoRows
	}
	return m.Value, nil
}

func (db *fakeUnit2DB) UpsertSystemMetaValue(_ context.Context, arg dbgen.UpsertSystemMetaValueParams) (dbgen.SystemMetum, error) {
	if err := db.maybeFail("UpsertSystemMetaValue"); err != nil {
		return dbgen.SystemMetum{}, err
	}
	m := dbgen.SystemMetum{Key: arg.Key, Value: arg.Value, UpdatedAt: db.ts(db.now)}
	db.meta[arg.Key] = m
	return m, nil
}

func (db *fakeUnit2DB) DeleteSystemMetaValue(_ context.Context, key string) (int64, error) {
	if _, ok := db.meta[key]; !ok {
		return 0, nil
	}
	delete(db.meta, key)
	return 1, nil
}

func (db *fakeUnit2DB) CreateDepartment(_ context.Context, arg dbgen.CreateDepartmentParams) (dbgen.Department, error) {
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

func (db *fakeUnit2DB) GetDepartmentByID(_ context.Context, id pgtype.UUID) (dbgen.Department, error) {
	d, ok := db.departments[id]
	if !ok {
		return dbgen.Department{}, pgx.ErrNoRows
	}
	return d, nil
}

func (db *fakeUnit2DB) GetDepartmentByCode(_ context.Context, code string) (dbgen.Department, error) {
	for _, d := range db.departments {
		if d.Code == code {
			return d, nil
		}
	}
	return dbgen.Department{}, pgx.ErrNoRows
}

func (db *fakeUnit2DB) ListActiveDepartments(_ context.Context) ([]dbgen.Department, error) {
	var out []dbgen.Department
	for _, d := range db.departments {
		if d.IsActive {
			out = append(out, d)
		}
	}
	slices.SortFunc(out, func(a, b dbgen.Department) int { return strings.Compare(a.Code, b.Code) })
	return out, nil
}

func (db *fakeUnit2DB) ListAllDepartments(_ context.Context) ([]dbgen.Department, error) {
	out := make([]dbgen.Department, 0, len(db.departments))
	for _, d := range db.departments {
		out = append(out, d)
	}
	slices.SortFunc(out, func(a, b dbgen.Department) int { return strings.Compare(a.Code, b.Code) })
	return out, nil
}

func (db *fakeUnit2DB) UpdateDepartment(_ context.Context, arg dbgen.UpdateDepartmentParams) (dbgen.Department, error) {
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

func (db *fakeUnit2DB) CountUsersInDepartment(_ context.Context, departmentID pgtype.UUID) (int64, error) {
	var n int64
	for _, u := range db.users {
		if u.DepartmentID == departmentID {
			n++
		}
	}
	return n, nil
}

func (db *fakeUnit2DB) CountUsersGroupByDepartment(_ context.Context) ([]dbgen.CountUsersGroupByDepartmentRow, error) {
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

func (db *fakeUnit2DB) DeleteDepartment(_ context.Context, id pgtype.UUID) (int64, error) {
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

func (db *fakeUnit2DB) CreateUser(_ context.Context, arg dbgen.CreateUserParams) (dbgen.User, error) {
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

func (db *fakeUnit2DB) GetUserByID(_ context.Context, id pgtype.UUID) (dbgen.User, error) {
	u, ok := db.users[id]
	if !ok {
		return dbgen.User{}, pgx.ErrNoRows
	}
	return u, nil
}

func (db *fakeUnit2DB) GetUserByEmail(_ context.Context, lower string) (dbgen.User, error) {
	for _, u := range db.users {
		if strings.EqualFold(u.Email, lower) {
			return u, nil
		}
	}
	return dbgen.User{}, pgx.ErrNoRows
}

func (db *fakeUnit2DB) GetUserRefByID(_ context.Context, id pgtype.UUID) (dbgen.GetUserRefByIDRow, error) {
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

func (db *fakeUnit2DB) ListUserRefsByDepartment(_ context.Context, departmentID pgtype.UUID) ([]dbgen.ListUserRefsByDepartmentRow, error) {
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

func (db *fakeUnit2DB) ListActiveDepartmentHeads(_ context.Context) ([]dbgen.ListActiveDepartmentHeadsRow, error) {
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

func (db *fakeUnit2DB) ListUsersDirectory(_ context.Context) ([]dbgen.ListUsersDirectoryRow, error) {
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

func (db *fakeUnit2DB) ListUsersFiltered(_ context.Context, arg dbgen.ListUsersFilteredParams) ([]dbgen.ListUsersFilteredRow, error) {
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

func (db *fakeUnit2DB) ListUsersByDepartmentAndTier(_ context.Context, arg dbgen.ListUsersByDepartmentAndTierParams) ([]dbgen.ListUsersByDepartmentAndTierRow, error) {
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

func (db *fakeUnit2DB) UpdateUser(_ context.Context, arg dbgen.UpdateUserParams) (dbgen.User, error) {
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

func (db *fakeUnit2DB) UpdateUserLocale(_ context.Context, arg dbgen.UpdateUserLocaleParams) (dbgen.UpdateUserLocaleRow, error) {
	u, ok := db.users[arg.ID]
	if !ok {
		return dbgen.UpdateUserLocaleRow{}, pgx.ErrNoRows
	}
	u.Locale = arg.Locale
	u.UpdatedAt = db.ts(db.now)
	db.users[arg.ID] = u
	return dbgen.UpdateUserLocaleRow{ID: u.ID, Locale: u.Locale, UpdatedAt: u.UpdatedAt}, nil
}

func (db *fakeUnit2DB) UpdateUserPasswordHash(_ context.Context, arg dbgen.UpdateUserPasswordHashParams) (int64, error) {
	u, ok := db.users[arg.ID]
	if !ok {
		return 0, nil
	}
	u.PasswordHash = arg.PasswordHash
	u.UpdatedAt = db.ts(db.now)
	db.users[arg.ID] = u
	return 1, nil
}

func (db *fakeUnit2DB) DeactivateUser(_ context.Context, id pgtype.UUID) (int64, error) {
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

func (db *fakeUnit2DB) UpsertPermission(_ context.Context, arg dbgen.UpsertPermissionParams) (dbgen.Permission, error) {
	p := dbgen.Permission{
		Code:          arg.Code,
		DescriptionJa: arg.DescriptionJa,
		DescriptionEn: arg.DescriptionEn,
		CreatedAt:     db.ts(db.now),
	}
	db.permissions[arg.Code] = p
	return p, nil
}

func (db *fakeUnit2DB) ListPermissions(_ context.Context) ([]dbgen.Permission, error) {
	out := make([]dbgen.Permission, 0, len(db.permissions))
	for _, p := range db.permissions {
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b dbgen.Permission) int { return strings.Compare(a.Code, b.Code) })
	return out, nil
}

func (db *fakeUnit2DB) CreateRole(_ context.Context, arg dbgen.CreateRoleParams) (dbgen.Role, error) {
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

func (db *fakeUnit2DB) GetRoleByID(_ context.Context, id pgtype.UUID) (dbgen.Role, error) {
	r, ok := db.roles[id]
	if !ok {
		return dbgen.Role{}, pgx.ErrNoRows
	}
	return r, nil
}

func (db *fakeUnit2DB) GetRoleByCode(_ context.Context, code string) (dbgen.Role, error) {
	for _, r := range db.roles {
		if r.Code == code {
			return r, nil
		}
	}
	return dbgen.Role{}, pgx.ErrNoRows
}

func (db *fakeUnit2DB) ListRoles(_ context.Context) ([]dbgen.Role, error) {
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

func (db *fakeUnit2DB) UpdateRole(_ context.Context, arg dbgen.UpdateRoleParams) (dbgen.Role, error) {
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

func (db *fakeUnit2DB) DeleteRoleIfCustom(_ context.Context, id pgtype.UUID) (int64, error) {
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

func (db *fakeUnit2DB) AddRolePermission(_ context.Context, arg dbgen.AddRolePermissionParams) error {
	if db.rolePerms[arg.RoleID] == nil {
		db.rolePerms[arg.RoleID] = make(map[string]struct{})
	}
	db.rolePerms[arg.RoleID][arg.PermissionCode] = struct{}{}
	return nil
}

func (db *fakeUnit2DB) DeleteRolePermissionsByRole(_ context.Context, roleID pgtype.UUID) error {
	delete(db.rolePerms, roleID)
	return nil
}

func (db *fakeUnit2DB) ListPermissionCodesByRole(_ context.Context, roleID pgtype.UUID) ([]string, error) {
	var out []string
	for p := range db.rolePerms[roleID] {
		out = append(out, p)
	}
	slices.Sort(out)
	return out, nil
}

func (db *fakeUnit2DB) ListAllRolePermissions(_ context.Context) ([]dbgen.ListAllRolePermissionsRow, error) {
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

func (db *fakeUnit2DB) AssignUserRole(_ context.Context, arg dbgen.AssignUserRoleParams) error {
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

func (db *fakeUnit2DB) DeleteUserRolesByUser(_ context.Context, userID pgtype.UUID) error {
	delete(db.userRoles, userID)
	return nil
}

func (db *fakeUnit2DB) ListRolesByUser(_ context.Context, userID pgtype.UUID) ([]dbgen.Role, error) {
	var out []dbgen.Role
	for roleID := range db.userRoles[userID] {
		if r, ok := db.roles[roleID]; ok {
			out = append(out, r)
		}
	}
	slices.SortFunc(out, func(a, b dbgen.Role) int { return strings.Compare(a.Code, b.Code) })
	return out, nil
}

func (db *fakeUnit2DB) ListRoleCodesByUsers(_ context.Context, userIDs []pgtype.UUID) ([]dbgen.ListRoleCodesByUsersRow, error) {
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

func (db *fakeUnit2DB) ListPermissionCodesByUser(_ context.Context, userID pgtype.UUID) ([]string, error) {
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

func (db *fakeUnit2DB) CountUsersWithRole(_ context.Context, roleID pgtype.UUID) (int64, error) {
	var n int64
	for _, rm := range db.userRoles {
		if _, ok := rm[roleID]; ok {
			n++
		}
	}
	return n, nil
}

func (db *fakeUnit2DB) CountUsersGroupByRole(_ context.Context) ([]dbgen.CountUsersGroupByRoleRow, error) {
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

func (db *fakeUnit2DB) CountActiveUsersWithPermission(_ context.Context, permissionCode string) (int64, error) {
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

func (db *fakeUnit2DB) CreateWebAuthnCredential(_ context.Context, arg dbgen.CreateWebAuthnCredentialParams) (dbgen.WebauthnCredential, error) {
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

func (db *fakeUnit2DB) GetWebAuthnCredentialByIDForUser(_ context.Context, arg dbgen.GetWebAuthnCredentialByIDForUserParams) (dbgen.WebauthnCredential, error) {
	c, ok := db.passkeys[arg.ID]
	if !ok || c.UserID != arg.UserID {
		return dbgen.WebauthnCredential{}, pgx.ErrNoRows
	}
	return c, nil
}

func (db *fakeUnit2DB) ListWebAuthnCredentialsByUser(_ context.Context, userID pgtype.UUID) ([]dbgen.WebauthnCredential, error) {
	var out []dbgen.WebauthnCredential
	for _, c := range db.passkeys {
		if c.UserID == userID {
			out = append(out, c)
		}
	}
	return out, nil
}

func (db *fakeUnit2DB) CountWebAuthnCredentialsByUser(_ context.Context, userID pgtype.UUID) (int64, error) {
	var n int64
	for _, c := range db.passkeys {
		if c.UserID == userID {
			n++
		}
	}
	return n, nil
}

func (db *fakeUnit2DB) CountWebAuthnCredentialsByUsers(_ context.Context, userIDs []pgtype.UUID) ([]dbgen.CountWebAuthnCredentialsByUsersRow, error) {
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

func (db *fakeUnit2DB) UpdateWebAuthnCredentialLabelForUser(_ context.Context, arg dbgen.UpdateWebAuthnCredentialLabelForUserParams) (dbgen.UpdateWebAuthnCredentialLabelForUserRow, error) {
	c, ok := db.passkeys[arg.ID]
	if !ok || c.UserID != arg.UserID {
		return dbgen.UpdateWebAuthnCredentialLabelForUserRow{}, pgx.ErrNoRows
	}
	c.Label = arg.Label
	c.UpdatedAt = db.ts(db.now)
	db.passkeys[arg.ID] = c
	return dbgen.UpdateWebAuthnCredentialLabelForUserRow{ID: c.ID, UserID: c.UserID, Label: c.Label, UpdatedAt: c.UpdatedAt}, nil
}

func (db *fakeUnit2DB) UpdateWebAuthnCredentialOnLogin(_ context.Context, arg dbgen.UpdateWebAuthnCredentialOnLoginParams) (int64, error) {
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

func (db *fakeUnit2DB) DeleteWebAuthnCredentialForUser(_ context.Context, arg dbgen.DeleteWebAuthnCredentialForUserParams) (int64, error) {
	c, ok := db.passkeys[arg.ID]
	if !ok || c.UserID != arg.UserID {
		return 0, nil
	}
	delete(db.passkeys, arg.ID)
	return 1, nil
}

func (db *fakeUnit2DB) DeleteAllWebAuthnCredentialsForUser(_ context.Context, userID pgtype.UUID) (int64, error) {
	var n int64
	for id, c := range db.passkeys {
		if c.UserID == userID {
			delete(db.passkeys, id)
			n++
		}
	}
	return n, nil
}

func (db *fakeUnit2DB) CreateAuthChallenge(_ context.Context, arg dbgen.CreateAuthChallengeParams) (dbgen.AuthChallenge, error) {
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

func (db *fakeUnit2DB) GetAuthChallengeByTokenHash(_ context.Context, tokenHash []byte) (dbgen.AuthChallenge, error) {
	for _, ch := range db.challenges {
		if bytes.Equal(ch.TokenHash, tokenHash) {
			return ch, nil
		}
	}
	return dbgen.AuthChallenge{}, pgx.ErrNoRows
}

func (db *fakeUnit2DB) GetLatestActiveAuthChallengeForUser(_ context.Context, arg dbgen.GetLatestActiveAuthChallengeForUserParams) (dbgen.AuthChallenge, error) {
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

func (db *fakeUnit2DB) IncrementAuthChallengeAttempts(_ context.Context, id pgtype.UUID) (dbgen.IncrementAuthChallengeAttemptsRow, error) {
	ch, ok := db.challenges[id]
	if !ok || ch.ConsumedAt.Valid {
		return dbgen.IncrementAuthChallengeAttemptsRow{}, pgx.ErrNoRows
	}
	ch.Attempts++
	db.challenges[id] = ch
	return dbgen.IncrementAuthChallengeAttemptsRow{Attempts: ch.Attempts, MaxAttempts: ch.MaxAttempts}, nil
}

func (db *fakeUnit2DB) RotateEmailOTPChallenge(_ context.Context, arg dbgen.RotateEmailOTPChallengeParams) (dbgen.RotateEmailOTPChallengeRow, error) {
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

func (db *fakeUnit2DB) ConsumeAuthChallenge(_ context.Context, id pgtype.UUID) (int64, error) {
	if err := db.maybeFail("ConsumeAuthChallenge"); err != nil {
		return 0, err
	}
	ch, ok := db.challenges[id]
	if !ok || ch.ConsumedAt.Valid {
		return 0, nil
	}
	ch.ConsumedAt = db.ts(db.now)
	db.challenges[id] = ch
	return 1, nil
}

func (db *fakeUnit2DB) ConsumeActiveAuthChallengesForUser(_ context.Context, arg dbgen.ConsumeActiveAuthChallengesForUserParams) (int64, error) {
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

func (db *fakeUnit2DB) CreateSession(_ context.Context, arg dbgen.CreateSessionParams) (dbgen.Session, error) {
	if err := db.maybeFail("CreateSession"); err != nil {
		return dbgen.Session{}, err
	}
	for _, existing := range db.sessions {
		if bytes.Equal(existing.TokenHash, arg.TokenHash) {
			return dbgen.Session{}, &pgconn.PgError{Code: "23505", ConstraintName: "sessions_token_hash_key"}
		}
	}
	s := dbgen.Session{
		ID:         arg.ID,
		UserID:     arg.UserID,
		TokenHash:  slices.Clone(arg.TokenHash),
		CsrfToken:  arg.CsrfToken,
		AuthMethod: arg.AuthMethod,
		UserAgent:  arg.UserAgent,
		IpAddress:  arg.IpAddress,
		LastSeenAt: db.ts(db.now),
		ExpiresAt:  arg.ExpiresAt,
		CreatedAt:  db.ts(db.now),
	}
	db.sessions[arg.ID] = s
	return s, nil
}

func (db *fakeUnit2DB) GetSessionWithUserStatusByTokenHash(_ context.Context, tokenHash []byte) (dbgen.GetSessionWithUserStatusByTokenHashRow, error) {
	for _, s := range db.sessions {
		if bytes.Equal(s.TokenHash, tokenHash) {
			u, ok := db.users[s.UserID]
			if !ok {
				return dbgen.GetSessionWithUserStatusByTokenHashRow{}, pgx.ErrNoRows
			}
			return dbgen.GetSessionWithUserStatusByTokenHashRow{
				ID:           s.ID,
				UserID:       s.UserID,
				TokenHash:    slices.Clone(s.TokenHash),
				CsrfToken:    s.CsrfToken,
				AuthMethod:   s.AuthMethod,
				UserAgent:    s.UserAgent,
				IpAddress:    s.IpAddress,
				LastSeenAt:   s.LastSeenAt,
				ExpiresAt:    s.ExpiresAt,
				RevokedAt:    s.RevokedAt,
				CreatedAt:    s.CreatedAt,
				UserIsActive: u.IsActive,
			}, nil
		}
	}
	return dbgen.GetSessionWithUserStatusByTokenHashRow{}, pgx.ErrNoRows
}

func (db *fakeUnit2DB) TouchSession(_ context.Context, id pgtype.UUID) error {
	s, ok := db.sessions[id]
	if ok && !s.RevokedAt.Valid {
		s.LastSeenAt = db.ts(db.now)
		db.sessions[id] = s
	}
	return nil
}

func (db *fakeUnit2DB) RevokeSession(_ context.Context, id pgtype.UUID) (int64, error) {
	s, ok := db.sessions[id]
	if !ok || s.RevokedAt.Valid {
		return 0, nil
	}
	s.RevokedAt = db.ts(db.now)
	db.sessions[id] = s
	return 1, nil
}

func (db *fakeUnit2DB) RevokeAllUserSessions(_ context.Context, userID pgtype.UUID) (int64, error) {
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

func (db *fakeUnit2DB) RevokeOtherUserSessions(_ context.Context, arg dbgen.RevokeOtherUserSessionsParams) (int64, error) {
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

func newTestUnit2Stores(t *testing.T) (*fakeUnit2DB, *OrgStore, *AuthStore) {
	t.Helper()
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	db := newFakeUnit2DB(now)
	clock := func() time.Time { return db.now }
	return db, newOrgStoreWithQueries(db, db.withTx), newAuthStoreWithQueries(db, db.withTx, clock)
}

func TestSeedRBAC_IdempotentAndPreservesAdminEdits(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	_, orgSt, _ := newTestUnit2Stores(t)

	// Run 1: seeds all 16 closed permissions and 5 built-in system roles.
	if err := orgSt.SeedRBAC(ctx); err != nil {
		t.Fatalf("first SeedRBAC() error = %v", err)
	}

	perms, err := orgSt.ListPermissions(ctx)
	if err != nil {
		t.Fatalf("ListPermissions() error = %v", err)
	}
	wantCodes := org.AllPermissions()
	if len(perms) != len(wantCodes) {
		t.Fatalf("seeded permissions count = %d, want %d", len(perms), len(wantCodes))
	}
	for i, p := range perms {
		if p.Code != wantCodes[i] {
			t.Fatalf("permission[%d] = %q, want %q", i, p.Code, wantCodes[i])
		}
		if p.DescriptionJA == "" || p.DescriptionEN == "" {
			t.Fatalf("permission %q missing bilingual description: %+v", p.Code, p)
		}
	}

	roles1, err := orgSt.ListRoles(ctx)
	if err != nil {
		t.Fatalf("ListRoles() after first seed error = %v", err)
	}
	if len(roles1) != 5 {
		t.Fatalf("seeded roles count = %d, want 5", len(roles1))
	}

	roleIDByCode := make(map[string]string, len(roles1))
	permsByCode := make(map[string][]org.Permission, len(roles1))
	for _, r := range roles1 {
		if !r.IsSystem {
			t.Fatalf("seeded role %q must have IsSystem=true", r.Code)
		}
		roleIDByCode[r.Code] = r.ID
		permsByCode[r.Code] = r.Permissions
	}

	wantRolePerms := map[string][]org.Permission{
		"admin": {
			org.PermAdminDashboard,
			org.PermAdminDocs,
			org.PermAuditRead,
			org.PermCatalogManage,
			org.PermDelegationsManageAny,
			org.PermDepartmentsManage,
			org.PermJobsTrigger,
			org.PermRBACManage,
			org.PermUsersManage,
			org.PermUsersManage2FA,
		},
		"applicant": {
			org.PermRequestsCreate,
			org.PermRequestsReadOwn,
		},
		"approver": {
			org.PermDelegationsManageOwn,
			org.PermRequestsReadDepartmentSubordinates,
			org.PermStepsActAssigned,
		},
		"auditor": {
			org.PermAuditRead,
			org.PermRequestsReadAllSubmitted,
		},
		"workflow_admin": {
			org.PermCatalogManage,
			org.PermDepartmentsManage,
		},
	}
	if diff := cmp.Diff(wantRolePerms, permsByCode); diff != "" {
		t.Fatalf("seeded system role permissions mismatch (-want +got):\n%s", diff)
	}

	// Admin creates a custom role and customizes workflow_admin's display label/description.
	customRole, err := orgSt.CreateRole(ctx, CreateRoleInput{
		Code:          "finance_observer",
		NameJA:        "経理オブザーバー",
		NameEN:        "Finance Observer",
		DescriptionJA: "経理閲覧用カスタムロール",
		DescriptionEN: "Custom read-only observer for finance",
		Permissions:   []org.Permission{org.PermRequestsReadDepartmentSubordinates},
	})
	if err != nil {
		t.Fatalf("CreateRole(custom) error = %v", err)
	}
	if _, err := orgSt.UpdateRole(ctx, UpdateRoleInput{
		ID:            roleIDByCode["workflow_admin"],
		NameJA:        "ワークフロー統括",
		NameEN:        "Workflow Governance",
		DescriptionJA: "管理者による更新後の説明",
		DescriptionEN: "Admin customized description",
		Permissions:   []org.Permission{org.PermCatalogManage, org.PermDepartmentsManage, org.PermAuditRead},
	}); err != nil {
		t.Fatalf("UpdateRole(workflow_admin) error = %v", err)
	}

	// Run 2: SeedRBAC is re-executed (e.g., server restart).
	if err := orgSt.SeedRBAC(ctx); err != nil {
		t.Fatalf("second SeedRBAC() error = %v", err)
	}

	roles2, err := orgSt.ListRoles(ctx)
	if err != nil {
		t.Fatalf("ListRoles() after second seed error = %v", err)
	}
	if len(roles2) != 6 {
		t.Fatalf("roles count after second seed = %d, want 6 (5 system + 1 custom)", len(roles2))
	}
	for _, r := range roles2 {
		if origID, ok := roleIDByCode[r.Code]; ok && r.ID != origID {
			t.Fatalf("system role %q UUID changed on second seed: got %s, want %s", r.Code, r.ID, origID)
		}
		if r.Code == "finance_observer" {
			if r.ID != customRole.ID || r.IsSystem {
				t.Fatalf("custom role altered by SeedRBAC: %+v", r)
			}
			if diff := cmp.Diff([]org.Permission{org.PermRequestsReadDepartmentSubordinates}, r.Permissions); diff != "" {
				t.Fatalf("custom role permissions altered (-want +got):\n%s", diff)
			}
		}
		if r.Code == "workflow_admin" {
			if r.NameEN != "Workflow Governance" {
				t.Fatalf("admin display edit overwritten by SeedRBAC: got %q", r.NameEN)
			}
			wantEditedPerms := []org.Permission{org.PermAuditRead, org.PermCatalogManage, org.PermDepartmentsManage}
			if diff := cmp.Diff(wantEditedPerms, r.Permissions); diff != "" {
				t.Fatalf("admin permission edit on workflow_admin overwritten (-want +got):\n%s", diff)
			}
		}
	}
}

func TestTierLabelOverrides_SaveLoadAndFallback(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db, orgSt, _ := newTestUnit2Stores(t)

	// 1. Default fallback when system_meta has no org.tier_labels row.
	initial, err := orgSt.GetResolvedTierLabels(ctx)
	if err != nil {
		t.Fatalf("GetResolvedTierLabels(empty) error = %v", err)
	}
	if diff := cmp.Diff(org.DefaultTierLabels(), initial); diff != "" {
		t.Fatalf("default tier labels mismatch (-want +got):\n%s", diff)
	}

	// 2. Partial override saves under TierLabelsMetaKey, logs audit event, and resolves defaults for unset fields.
	resolved, err := orgSt.SaveTierLabelOverrides(ctx, map[org.Tier]org.TierLabel{
		org.TierManager: {JA: "マネージャー"},
	}, "")
	if err != nil {
		t.Fatalf("SaveTierLabelOverrides() error = %v", err)
	}
	if resolved[org.TierManager].JA != "マネージャー" || resolved[org.TierManager].EN != "Manager" {
		t.Fatalf("resolved manager labels = %+v, want JA=マネージャー EN=Manager", resolved[org.TierManager])
	}
	if _, ok := db.meta[TierLabelsMetaKey]; !ok {
		t.Fatalf("expected system_meta[%q] to be written", TierLabelsMetaKey)
	}
	loaded, err := orgSt.GetResolvedTierLabels(ctx)
	if err != nil {
		t.Fatalf("GetResolvedTierLabels(after save) error = %v", err)
	}
	if diff := cmp.Diff(resolved, loaded); diff != "" {
		t.Fatalf("reloaded tier labels mismatch (-want +got):\n%s", diff)
	}

	// 3. Unknown tier key fails validation without mutating system_meta.
	var valErr *org.ValidationError
	_, err = orgSt.SaveTierLabelOverrides(ctx, map[org.Tier]org.TierLabel{
		org.Tier("executive"): {JA: "役員", EN: "Executive"},
	}, "")
	if !errors.As(err, &valErr) {
		t.Fatalf("SaveTierLabelOverrides(invalid tier) error = %v, want *org.ValidationError", err)
	}
}

func TestOrgStore_HierarchyAndLeaderValidation(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	_, orgSt, _ := newTestUnit2Stores(t)
	if err := orgSt.SeedRBAC(ctx); err != nil {
		t.Fatalf("SeedRBAC() error = %v", err)
	}

	sales, err := orgSt.CreateDepartment(ctx, CreateDepartmentInput{
		Code:     "sales",
		NameJA:   "営業部",
		NameEN:   "Sales Department",
		IsActive: true,
	})
	if err != nil {
		t.Fatalf("CreateDepartment(sales) error = %v", err)
	}
	product, err := orgSt.CreateDepartment(ctx, CreateDepartmentInput{
		Code:     "product",
		NameJA:   "プロダクト部",
		NameEN:   "Product Department",
		IsActive: true,
	})
	if err != nil {
		t.Fatalf("CreateDepartment(product) error = %v", err)
	}

	salesMgr, err := orgSt.CreateUser(ctx, CreateUserInput{
		Email:         "mgr@sales.local",
		PasswordHash:  "hash",
		DisplayNameJA: "営業課長",
		DisplayNameEN: "Sales Manager",
		DepartmentID:  sales.ID,
		Tier:          org.TierManager,
		Locale:        "ja",
		IsActive:      true,
	})
	if err != nil {
		t.Fatalf("CreateUser(salesMgr) error = %v", err)
	}
	productHead, err := orgSt.CreateUser(ctx, CreateUserInput{
		Email:         "head@product.local",
		PasswordHash:  "hash",
		DisplayNameJA: "プロダクト部長",
		DisplayNameEN: "Product Head",
		DepartmentID:  product.ID,
		Tier:          org.TierDepartmentHead,
		Locale:        "ja",
		IsActive:      true,
	})
	if err != nil {
		t.Fatalf("CreateUser(productHead) error = %v", err)
	}

	// Valid upward same-department reports_to_id succeeds.
	emp, err := orgSt.CreateUser(ctx, CreateUserInput{
		Email:         "emp@sales.local",
		PasswordHash:  "hash",
		DisplayNameJA: "営業社員",
		DisplayNameEN: "Sales Employee",
		DepartmentID:  sales.ID,
		Tier:          org.TierEmployee,
		ReportsToID:   &salesMgr.ID,
		Locale:        "ja",
		IsActive:      true,
	})
	if err != nil {
		t.Fatalf("CreateUser(emp -> salesMgr) error = %v", err)
	}

	// Cross-department reports_to_id rejected with org.ErrCrossDepartmentManager.
	_, err = orgSt.CreateUser(ctx, CreateUserInput{
		Email:         "cross@sales.local",
		PasswordHash:  "hash",
		DisplayNameJA: "他部門参照",
		DisplayNameEN: "Cross Dept",
		DepartmentID:  sales.ID,
		Tier:          org.TierEmployee,
		ReportsToID:   &productHead.ID,
		Locale:        "ja",
		IsActive:      true,
	})
	if !errors.Is(err, org.ErrCrossDepartmentManager) {
		t.Fatalf("CreateUser(cross dept manager) error = %v, want %v", err, org.ErrCrossDepartmentManager)
	}

	// Tier-inversion / cycle attempt (salesMgr -> emp) rejected.
	_, err = orgSt.UpdateUser(ctx, UpdateUserInput{
		ID:            salesMgr.ID,
		DisplayNameJA: salesMgr.DisplayNameJA,
		DisplayNameEN: salesMgr.DisplayNameEN,
		DepartmentID:  sales.ID,
		Tier:          org.TierManager,
		ReportsToID:   &emp.ID,
		IsActive:      true,
	})
	if !errors.Is(err, org.ErrInvalidTierOrder) {
		t.Fatalf("UpdateUser(mgr -> emp) error = %v, want %v", err, org.ErrInvalidTierOrder)
	}

	// Primary leader validation: cross-department head rejected for sales department.
	_, err = orgSt.UpdateDepartment(ctx, UpdateDepartmentInput{
		ID:                      sales.ID,
		NameJA:                  sales.NameJA,
		NameEN:                  sales.NameEN,
		PrimaryDepartmentHeadID: &productHead.ID,
		IsActive:                true,
	})
	if !errors.Is(err, org.ErrInvalidPrimaryLeader) {
		t.Fatalf("UpdateDepartment(cross-dept head) error = %v, want %v", err, org.ErrInvalidPrimaryLeader)
	}

	// Deleting a department that still has members returns org.ErrDepartmentInUse.
	if err := orgSt.DeleteDepartment(ctx, sales.ID, ""); !errors.Is(err, org.ErrDepartmentInUse) {
		t.Fatalf("DeleteDepartment(sales with users) error = %v, want %v", err, org.ErrDepartmentInUse)
	}
}

func TestDeactivateUser_AtomicallyRevokesSessionsAndProtectsLastAdmin(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db, orgSt, authSt := newTestUnit2Stores(t)
	if err := orgSt.SeedRBAC(ctx); err != nil {
		t.Fatalf("SeedRBAC() error = %v", err)
	}

	dept, err := orgSt.CreateDepartment(ctx, CreateDepartmentInput{
		Code: "hq", NameJA: "本部", NameEN: "HQ", IsActive: true,
	})
	if err != nil {
		t.Fatalf("CreateDepartment() error = %v", err)
	}

	roles, _ := orgSt.ListRoles(ctx)
	var adminRoleID, applicantRoleID string
	for _, r := range roles {
		switch r.Code {
		case "admin":
			adminRoleID = r.ID
		case "applicant":
			applicantRoleID = r.ID
		}
	}

	admin1, err := orgSt.CreateUser(ctx, CreateUserInput{
		Email:         "admin1@ringi.local",
		PasswordHash:  "hash",
		DisplayNameJA: "管理者1",
		DisplayNameEN: "Admin One",
		DepartmentID:  dept.ID,
		Tier:          org.TierDepartmentHead,
		Locale:        "ja",
		IsActive:      true,
		RoleIDs:       []string{adminRoleID},
	})
	if err != nil {
		t.Fatalf("CreateUser(admin1) error = %v", err)
	}

	// Mint an active session for admin1.
	chID1, _ := NewUUID()
	ch1, _, _, err := auth.IssueEmailOTPChallenge(chID1.String(), admin1.ID, func() time.Time { return db.now }, auth.DefaultOTPPolicy())
	if err != nil {
		t.Fatalf("IssueEmailOTPChallenge() error = %v", err)
	}
	if err := authSt.CreateEmailOTPChallenge(ctx, ch1); err != nil {
		t.Fatalf("CreateEmailOTPChallenge() error = %v", err)
	}
	sessID1, _ := NewUUID()
	sess1, rawTok1, err := auth.NewSession(sessID1.String(), admin1.ID, auth.MethodEmailOTP, "test-agent", "127.0.0.1", func() time.Time { return db.now }, auth.DefaultSessionTTL)
	if err != nil {
		t.Fatalf("NewSession() error = %v", err)
	}
	if _, err := authSt.ConsumeChallengeAndCreateSession(ctx, ch1.ID, sess1, dept.ID); err != nil {
		t.Fatalf("ConsumeChallengeAndCreateSession() error = %v", err)
	}

	// 1. Last active admin CANNOT be deactivated, stripped of admin role, or have rbac:manage removed from their role.
	if _, err := orgSt.DeactivateUser(ctx, admin1.ID, admin1.ID); !errors.Is(err, org.ErrLastActiveAdmin) {
		t.Fatalf("DeactivateUser(last admin) error = %v, want %v", err, org.ErrLastActiveAdmin)
	}
	if _, err := orgSt.ReplaceUserRoles(ctx, admin1.ID, []string{applicantRoleID}, admin1.ID); !errors.Is(err, org.ErrLastActiveAdmin) {
		t.Fatalf("ReplaceUserRoles(strip last admin) error = %v, want %v", err, org.ErrLastActiveAdmin)
	}
	if _, err := orgSt.UpdateRole(ctx, UpdateRoleInput{
		ID:          adminRoleID,
		NameJA:      "管理者",
		NameEN:      "Admin",
		Permissions: []org.Permission{org.PermAdminDashboard}, // missing rbac:manage!
		ActorID:     admin1.ID,
	}); !errors.Is(err, org.ErrLastActiveAdmin) {
		t.Fatalf("UpdateRole(strip rbac:manage from last admin role) error = %v, want %v", err, org.ErrLastActiveAdmin)
	}

	// Verify admin1's session is still active after the rejected deactivation attempt.
	loadedSess, userActive, err := authSt.GetSessionByToken(ctx, string(rawTok1))
	if err != nil || !userActive || loadedSess.RevokedAt != nil {
		t.Fatalf("admin1 session should still be active: err=%v userActive=%v revoked=%v", err, userActive, loadedSess.RevokedAt)
	}

	// 2. Add a second active admin so admin1 can now be deactivated.
	admin2, err := orgSt.CreateUser(ctx, CreateUserInput{
		Email:         "admin2@ringi.local",
		PasswordHash:  "hash",
		DisplayNameJA: "管理者2",
		DisplayNameEN: "Admin Two",
		DepartmentID:  dept.ID,
		Tier:          org.TierDepartmentHead,
		Locale:        "ja",
		IsActive:      true,
		RoleIDs:       []string{adminRoleID},
	})
	if err != nil {
		t.Fatalf("CreateUser(admin2) error = %v", err)
	}

	// 3. Atomicity check: if RevokeAllUserSessions fails mid-transaction, DeactivateUser rolls back user deactivation!
	db.failNextOp = "RevokeAllUserSessions"
	if _, err := orgSt.DeactivateUser(ctx, admin1.ID, admin2.ID); err == nil {
		t.Fatal("DeactivateUser() expected simulated RevokeAllUserSessions failure, got nil")
	}
	stillActiveUser, err := orgSt.GetAdminUser(ctx, admin1.ID)
	if err != nil || !stillActiveUser.IsActive {
		t.Fatalf("expected rollback to keep admin1 active: user=%+v err=%v", stillActiveUser, err)
	}

	// 4. Clean DeactivateUser succeeds: marks user inactive, revokes active sessions, and logs admin.user_deactivated.
	revokedCount, err := orgSt.DeactivateUser(ctx, admin1.ID, admin2.ID)
	if err != nil {
		t.Fatalf("DeactivateUser(admin1) error = %v", err)
	}
	if revokedCount != 1 {
		t.Fatalf("revokedCount = %d, want 1", revokedCount)
	}
	deactivated, err := orgSt.GetAdminUser(ctx, admin1.ID)
	if err != nil || deactivated.IsActive {
		t.Fatalf("admin1 should be inactive after DeactivateUser: %+v err=%v", deactivated, err)
	}
	afterSess, afterUserActive, err := authSt.GetSessionByToken(ctx, string(rawTok1))
	if err != nil {
		t.Fatalf("GetSessionByToken() error = %v", err)
	}
	if afterUserActive || afterSess.RevokedAt == nil {
		t.Fatalf("expected session revoked and user inactive: active=%v revokedAt=%v", afterUserActive, afterSess.RevokedAt)
	}

	// 5. UpdateUser with IsActive=false on a non-last-admin user also revokes active sessions atomically,
	// and DeleteRole protects system roles + assigned custom roles.
	customRole, err := orgSt.CreateRole(ctx, CreateRoleInput{
		Code:        "temp_ops",
		NameJA:      "臨時運用",
		NameEN:      "Temp Ops",
		Permissions: []org.Permission{org.PermRequestsReadOwn},
		ActorID:     admin2.ID,
	})
	if err != nil {
		t.Fatalf("CreateRole(temp_ops) error = %v", err)
	}
	member, err := orgSt.CreateUser(ctx, CreateUserInput{
		Email:         "member@ringi.local",
		PasswordHash:  "hash",
		DisplayNameJA: "一般メンバー",
		DisplayNameEN: "Member",
		DepartmentID:  dept.ID,
		Tier:          org.TierEmployee,
		Locale:        "ja",
		IsActive:      true,
		RoleIDs:       []string{customRole.ID},
		ActorID:       admin2.ID,
	})
	if err != nil {
		t.Fatalf("CreateUser(member) error = %v", err)
	}

	// System role cannot be deleted; assigned custom role cannot be deleted.
	if err := orgSt.DeleteRole(ctx, adminRoleID, admin2.ID); !errors.Is(err, org.ErrSystemRoleProtected) {
		t.Fatalf("DeleteRole(system) error = %v, want %v", err, org.ErrSystemRoleProtected)
	}
	if err := orgSt.DeleteRole(ctx, customRole.ID, admin2.ID); !errors.Is(err, org.ErrRoleInUse) {
		t.Fatalf("DeleteRole(assigned custom) error = %v, want %v", err, org.ErrRoleInUse)
	}

	// Mint two sessions for member, test ChangeUserPassword revokes other session only, then UpdateUser(IsActive=false) revokes remaining session.
	mChUUID1, _ := NewUUID()
	mCh1, _, _, _ := auth.IssueEmailOTPChallenge(mChUUID1.String(), member.ID, func() time.Time { return db.now }, auth.DefaultOTPPolicy())
	_ = authSt.CreateEmailOTPChallenge(ctx, mCh1)
	mSessUUID1, _ := NewUUID()
	mSess1, mTok1, _ := auth.NewSession(mSessUUID1.String(), member.ID, auth.MethodEmailOTP, "ua1", "127.0.0.1", func() time.Time { return db.now }, auth.DefaultSessionTTL)
	_, _ = authSt.ConsumeChallengeAndCreateSession(ctx, mCh1.ID, mSess1, dept.ID)

	mChUUID2, _ := NewUUID()
	mCh2, _, _, _ := auth.IssueEmailOTPChallenge(mChUUID2.String(), member.ID, func() time.Time { return db.now }, auth.DefaultOTPPolicy())
	_ = authSt.CreateEmailOTPChallenge(ctx, mCh2)
	mSessUUID2, _ := NewUUID()
	mSess2, mTok2, _ := auth.NewSession(mSessUUID2.String(), member.ID, auth.MethodEmailOTP, "ua2", "127.0.0.1", func() time.Time { return db.now }, auth.DefaultSessionTTL)
	_, _ = authSt.ConsumeChallengeAndCreateSession(ctx, mCh2.ID, mSess2, dept.ID)

	otherRevoked, err := authSt.ChangeUserPassword(ctx, member.ID, mSess1.ID, "new-argon2id-hash")
	if err != nil || otherRevoked != 1 {
		t.Fatalf("ChangeUserPassword() otherRevoked=%d err=%v, want 1", otherRevoked, err)
	}
	s2AfterPw, _, _ := authSt.GetSessionByToken(ctx, string(mTok2))
	if s2AfterPw.RevokedAt == nil {
		t.Fatal("expected other session mSess2 to be revoked on password change")
	}

	if _, err := orgSt.UpdateUser(ctx, UpdateUserInput{
		ID:            member.ID,
		DisplayNameJA: member.DisplayNameJA,
		DisplayNameEN: member.DisplayNameEN,
		DepartmentID:  dept.ID,
		Tier:          org.TierEmployee,
		IsActive:      false,
		ActorID:       admin2.ID,
	}); err != nil {
		t.Fatalf("UpdateUser(IsActive=false) error = %v", err)
	}
	s1AfterDeactivate, mActive, _ := authSt.GetSessionByToken(ctx, string(mTok1))
	if mActive || s1AfterDeactivate.RevokedAt == nil {
		t.Fatalf("expected UpdateUser(IsActive=false) to revoke remaining session: active=%v revoked=%v", mActive, s1AfterDeactivate.RevokedAt)
	}
}

func TestConsumeChallengeAndCreateSession_AtomicityAndReplayRejection(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db, orgSt, authSt := newTestUnit2Stores(t)

	dept, err := orgSt.CreateDepartment(ctx, CreateDepartmentInput{
		Code: "eng", NameJA: "開発部", NameEN: "Engineering", IsActive: true,
	})
	if err != nil {
		t.Fatalf("CreateDepartment() error = %v", err)
	}
	user, err := orgSt.CreateUser(ctx, CreateUserInput{
		Email: "dev@ringi.local", PasswordHash: "hash", DisplayNameJA: "開発者", DisplayNameEN: "Developer",
		DepartmentID: dept.ID, Tier: org.TierEmployee, Locale: "ja", IsActive: true,
	})
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}

	chUUID, _ := NewUUID()
	ch, preTok, _, err := auth.IssueEmailOTPChallenge(chUUID.String(), user.ID, func() time.Time { return db.now }, auth.DefaultOTPPolicy())
	if err != nil {
		t.Fatalf("IssueEmailOTPChallenge() error = %v", err)
	}
	if err := authSt.CreateEmailOTPChallenge(ctx, ch); err != nil {
		t.Fatalf("CreateEmailOTPChallenge() error = %v", err)
	}

	// Pre-auth token rejected by GetSessionByToken before DB query.
	if _, _, err := authSt.GetSessionByToken(ctx, string(preTok)); !errors.Is(err, auth.ErrInvalidSessionToken) {
		t.Fatalf("GetSessionByToken(preTok) error = %v, want %v", err, auth.ErrInvalidSessionToken)
	}

	// 1. Atomicity: if CreateSession fails, ConsumeAuthChallenge rolls back so challenge remains unconsumed.
	sessUUID1, _ := NewUUID()
	sess1, _, _ := auth.NewSession(sessUUID1.String(), user.ID, auth.MethodEmailOTP, "ua", "127.0.0.1", func() time.Time { return db.now }, auth.DefaultSessionTTL)
	db.failNextOp = "CreateSession"
	if _, err := authSt.ConsumeChallengeAndCreateSession(ctx, ch.ID, sess1, dept.ID); err == nil {
		t.Fatal("expected simulated CreateSession error, got nil")
	}
	reloadedCh, err := authSt.GetEmailOTPChallengeByToken(ctx, preTok)
	if err != nil || reloadedCh.ConsumedAt != nil {
		t.Fatalf("challenge should remain unconsumed after tx rollback: ch=%+v err=%v", reloadedCh, err)
	}

	// 2. First clean completion succeeds and emits auth.login_succeeded.
	auditsBefore := len(db.audits)
	createdSess, err := authSt.ConsumeChallengeAndCreateSession(ctx, ch.ID, sess1, dept.ID)
	if err != nil {
		t.Fatalf("ConsumeChallengeAndCreateSession() error = %v", err)
	}
	if createdSess.ID != sess1.ID {
		t.Fatalf("createdSess.ID = %s, want %s", createdSess.ID, sess1.ID)
	}
	if len(db.audits) != auditsBefore+1 || db.audits[len(db.audits)-1].EventType != "auth.login_succeeded" {
		t.Fatalf("expected auth.login_succeeded audit event, got %+v", db.audits)
	}

	// 3. Replay of already-consumed challenge returns auth.ErrChallengeConsumed and creates zero extra sessions.
	sessUUID2, _ := NewUUID()
	sess2, _, _ := auth.NewSession(sessUUID2.String(), user.ID, auth.MethodEmailOTP, "ua", "127.0.0.1", func() time.Time { return db.now }, auth.DefaultSessionTTL)
	sessionsBeforeReplay := len(db.sessions)
	if _, err := authSt.ConsumeChallengeAndCreateSession(ctx, ch.ID, sess2, dept.ID); !errors.Is(err, auth.ErrChallengeConsumed) {
		t.Fatalf("replay ConsumeChallengeAndCreateSession() error = %v, want %v", err, auth.ErrChallengeConsumed)
	}
	if len(db.sessions) != sessionsBeforeReplay {
		t.Fatalf("replay created an extra session: count=%d, want %d", len(db.sessions), sessionsBeforeReplay)
	}
}

func TestPasskeyPersistence_BackupStateCloneGuardAndIDOR(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db, orgSt, authSt := newTestUnit2Stores(t)

	dept, _ := orgSt.CreateDepartment(ctx, CreateDepartmentInput{
		Code: "sec", NameJA: "情報セキュリティ室", NameEN: "Security", IsActive: true,
	})
	alice, _ := orgSt.CreateUser(ctx, CreateUserInput{
		Email: "alice@ringi.local", PasswordHash: "hash", DisplayNameJA: "アリス", DisplayNameEN: "Alice",
		DepartmentID: dept.ID, Tier: org.TierManager, Locale: "ja", IsActive: true,
	})
	bob, _ := orgSt.CreateUser(ctx, CreateUserInput{
		Email: "bob@ringi.local", PasswordHash: "hash", DisplayNameJA: "ボブ", DisplayNameEN: "Bob",
		DepartmentID: dept.ID, Tier: org.TierManager, Locale: "ja", IsActive: true,
	})

	// Register a passkey for Alice (initial SignCount=5, BackupEligible=true, BackupState=false).
	regChUUID, _ := NewUUID()
	regTok := auth.PreAuthToken("r2fa_test_register_token_alice_0001")
	regTokHash, _ := auth.HashPreAuthToken(regTok)
	regCh := auth.PasskeyChallenge{
		ID:           regChUUID.String(),
		UserID:       alice.ID,
		Kind:         auth.ChallengeKindWebAuthnRegister,
		TokenHash:    regTokHash,
		CeremonyData: []byte(`{"challenge":"abc"}`),
		ExpiresAt:    db.now.Add(5 * time.Minute),
		CreatedAt:    db.now,
	}
	if err := authSt.CreatePasskeyChallenge(ctx, regCh); err != nil {
		t.Fatalf("CreatePasskeyChallenge(register) error = %v", err)
	}

	savedCred, err := authSt.CompletePasskeyRegistration(ctx, regCh.ID, auth.PasskeyCredential{
		UserID:          alice.ID,
		CredentialID:    []byte("cred-raw-alice-1"),
		PublicKey:       []byte("cose-pub-key"),
		SignCount:       5,
		AttestationType: "none",
		Transports:      []string{"internal"},
		BackupEligible:  true,
		BackupState:     false,
		Label:           "MacBook Touch ID",
	})
	if err != nil {
		t.Fatalf("CompletePasskeyRegistration() error = %v", err)
	}

	// Cross-user IDOR: Bob attempting to rename or delete Alice's passkey gets auth.ErrPasskeyNotFound.
	if _, err := authSt.UpdatePasskeyLabelForUser(ctx, bob.ID, savedCred.ID, "Hijacked"); !errors.Is(err, auth.ErrPasskeyNotFound) {
		t.Fatalf("UpdatePasskeyLabelForUser(cross-user) error = %v, want %v", err, auth.ErrPasskeyNotFound)
	}
	if err := authSt.DeletePasskeyForUser(ctx, bob.ID, savedCred.ID); !errors.Is(err, auth.ErrPasskeyNotFound) {
		t.Fatalf("DeletePasskeyForUser(cross-user) error = %v, want %v", err, auth.ErrPasskeyNotFound)
	}

	// Login ceremony completion: non-monotonic sign_count (5 -> 5) rejected at SQL guard and rolls back challenge consume!
	loginChUUID, _ := NewUUID()
	loginTok := auth.PreAuthToken("r2fa_test_login_token_alice_000002")
	loginTokHash, _ := auth.HashPreAuthToken(loginTok)
	loginCh := auth.PasskeyChallenge{
		ID:           loginChUUID.String(),
		UserID:       alice.ID,
		Kind:         auth.ChallengeKindWebAuthnLogin,
		TokenHash:    loginTokHash,
		CeremonyData: []byte(`{"challenge":"def"}`),
		ExpiresAt:    db.now.Add(5 * time.Minute),
		CreatedAt:    db.now,
	}
	if err := authSt.CreatePasskeyChallenge(ctx, loginCh); err != nil {
		t.Fatalf("CreatePasskeyChallenge(login) error = %v", err)
	}

	sessUUID, _ := NewUUID()
	sess, _, _ := auth.NewSession(sessUUID.String(), alice.ID, auth.MethodPasskey, "ua", "127.0.0.1", func() time.Time { return db.now }, auth.DefaultSessionTTL)

	_, err = authSt.CompletePasskeyLoginAndCreateSession(ctx, loginCh.ID, auth.PasskeyLoginResult{
		UserID:          alice.ID,
		CredentialRowID: savedCred.ID,
		NewSignCount:    5, // stale / cloned!
		BackupState:     true,
		AuthMethod:      auth.MethodPasskey,
		VerifiedAt:      db.now.Add(10 * time.Second),
	}, sess, dept.ID)
	if !errors.Is(err, auth.ErrPasskeyCloned) {
		t.Fatalf("CompletePasskeyLoginAndCreateSession(sign_count 5->5) error = %v, want %v", err, auth.ErrPasskeyCloned)
	}

	// Valid monotonic login (5 -> 6, BackupState false -> true) updates sign_count, backup_state, and last_used_at!
	verifiedAt := db.now.Add(15 * time.Second)
	if _, err := authSt.CompletePasskeyLoginAndCreateSession(ctx, loginCh.ID, auth.PasskeyLoginResult{
		UserID:          alice.ID,
		CredentialRowID: savedCred.ID,
		NewSignCount:    6,
		BackupState:     true,
		AuthMethod:      auth.MethodPasskey,
		VerifiedAt:      verifiedAt,
	}, sess, dept.ID); err != nil {
		t.Fatalf("CompletePasskeyLoginAndCreateSession(valid 5->6) error = %v", err)
	}

	creds, err := authSt.ListPasskeysByUser(ctx, alice.ID)
	if err != nil || len(creds) != 1 {
		t.Fatalf("ListPasskeysByUser(alice) = %+v, err=%v", creds, err)
	}
	if creds[0].SignCount != 6 || !creds[0].BackupState || creds[0].LastUsedAt == nil || !creds[0].LastUsedAt.Equal(verifiedAt) {
		t.Fatalf("passkey not updated on login: got SignCount=%d BackupState=%v LastUsedAt=%v", creds[0].SignCount, creds[0].BackupState, creds[0].LastUsedAt)
	}

	// Admin 2FA passkey reset deletes all passkeys for Alice and logs security.passkeys_reset.
	deleted, err := authSt.AdminResetUserPasskeys(ctx, alice.ID, bob.ID)
	if err != nil || deleted != 1 {
		t.Fatalf("AdminResetUserPasskeys() deleted=%d err=%v, want 1", deleted, err)
	}
	if db.audits[len(db.audits)-1].EventType != "security.passkeys_reset" {
		t.Fatalf("expected security.passkeys_reset audit event, got %q", db.audits[len(db.audits)-1].EventType)
	}
}

func TestTranslateUnit2Error_ConstraintMapping(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name        string
		err         error
		deleting    bool
		wantTargets []error
	}{
		{
			name:        "no_rows",
			err:         pgx.ErrNoRows,
			wantTargets: []error{ErrNotFound},
		},
		{
			name:        "unique_email",
			err:         &pgconn.PgError{Code: "23505", ConstraintName: "uq_users_email_lower"},
			wantTargets: []error{ErrDuplicateEmail, ErrConflict},
		},
		{
			name:        "unique_department_code",
			err:         &pgconn.PgError{Code: "23505", ConstraintName: "departments_code_key"},
			wantTargets: []error{ErrDuplicateDepartmentCode, ErrConflict},
		},
		{
			name:        "unique_role_code",
			err:         &pgconn.PgError{Code: "23505", ConstraintName: "roles_code_key"},
			wantTargets: []error{ErrDuplicateRoleCode, ErrConflict},
		},
		{
			name:        "unique_passkey_credential_id",
			err:         &pgconn.PgError{Code: "23505", ConstraintName: "webauthn_credentials_credential_id_key"},
			wantTargets: []error{ErrDuplicatePasskeyCredential, ErrConflict},
		},
		{
			name:        "fk_restrict_delete_department",
			err:         &pgconn.PgError{Code: "23503", ConstraintName: "users_department_id_fkey"},
			deleting:    true,
			wantTargets: []error{org.ErrDepartmentInUse},
		},
		{
			name:        "fk_missing_department_on_user_write",
			err:         &pgconn.PgError{Code: "23503", ConstraintName: "users_department_id_fkey"},
			deleting:    false,
			wantTargets: []error{ErrInvalidReference},
		},
		{
			name:        "fk_restrict_delete_role",
			err:         &pgconn.PgError{Code: "23503", ConstraintName: "user_roles_role_id_fkey"},
			deleting:    true,
			wantTargets: []error{org.ErrRoleInUse},
		},
		{
			name:        "fk_missing_manager",
			err:         &pgconn.PgError{Code: "23503", ConstraintName: "users_reports_to_id_fkey"},
			wantTargets: []error{org.ErrManagerNotFound},
		},
		{
			name:        "check_self_report",
			err:         &pgconn.PgError{Code: "23514", ConstraintName: "users_check"},
			wantTargets: []error{org.ErrSelfReport},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := translateUnit2Error(tc.err, tc.deleting)
			for _, want := range tc.wantTargets {
				if !errors.Is(got, want) {
					t.Fatalf("translateUnit2Error(%v, deleting=%v) = %v, want errors.Is(_, %v)", tc.err, tc.deleting, got, want)
				}
			}
			var leaked *pgconn.PgError
			if errors.As(got, &leaked) {
				t.Fatalf("raw *pgconn.PgError leaked through translateUnit2Error: %v", got)
			}
		})
	}
}

func TestTestdataCoordinator_RegistersUnit2CleanersChildrenFirst(t *testing.T) {
	t.Parallel()
	st := &Store{}
	eng := testgen.NewEngine(testgen.NewRegistry(), time.Now)
	coord := NewTestdataCoordinator(st, eng)

	got := coord.RegisteredCleanerTypes()
	want := []string{TestdataEntityUser, TestdataEntityRole, TestdataEntityDepartment}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("RegisteredCleanerTypes() mismatch (-want +got):\n%s", diff)
	}
}

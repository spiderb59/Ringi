package store

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

type unit2Queries interface {
	InsertAuditEvent(ctx context.Context, arg dbgen.InsertAuditEventParams) (dbgen.AuditEvent, error)
	GetSystemMetaValue(ctx context.Context, key string) (string, error)
	UpsertSystemMetaValue(ctx context.Context, arg dbgen.UpsertSystemMetaValueParams) (dbgen.SystemMetum, error)
	DeleteSystemMetaValue(ctx context.Context, key string) (int64, error)

	CreateDepartment(ctx context.Context, arg dbgen.CreateDepartmentParams) (dbgen.Department, error)
	GetDepartmentByID(ctx context.Context, id pgtype.UUID) (dbgen.Department, error)
	GetDepartmentByCode(ctx context.Context, code string) (dbgen.Department, error)
	ListActiveDepartments(ctx context.Context) ([]dbgen.Department, error)
	ListAllDepartments(ctx context.Context) ([]dbgen.Department, error)
	UpdateDepartment(ctx context.Context, arg dbgen.UpdateDepartmentParams) (dbgen.Department, error)
	CountUsersInDepartment(ctx context.Context, departmentID pgtype.UUID) (int64, error)
	CountUsersGroupByDepartment(ctx context.Context) ([]dbgen.CountUsersGroupByDepartmentRow, error)
	DeleteDepartment(ctx context.Context, id pgtype.UUID) (int64, error)

	CreateUser(ctx context.Context, arg dbgen.CreateUserParams) (dbgen.User, error)
	GetUserByID(ctx context.Context, id pgtype.UUID) (dbgen.User, error)
	GetUserByEmail(ctx context.Context, lower string) (dbgen.User, error)
	GetUserRefByID(ctx context.Context, id pgtype.UUID) (dbgen.GetUserRefByIDRow, error)
	ListUserRefsByDepartment(ctx context.Context, departmentID pgtype.UUID) ([]dbgen.ListUserRefsByDepartmentRow, error)
	ListActiveDepartmentHeads(ctx context.Context) ([]dbgen.ListActiveDepartmentHeadsRow, error)
	ListUsersDirectory(ctx context.Context) ([]dbgen.ListUsersDirectoryRow, error)
	ListUsersFiltered(ctx context.Context, arg dbgen.ListUsersFilteredParams) ([]dbgen.ListUsersFilteredRow, error)
	ListUsersByDepartmentAndTier(ctx context.Context, arg dbgen.ListUsersByDepartmentAndTierParams) ([]dbgen.ListUsersByDepartmentAndTierRow, error)
	UpdateUser(ctx context.Context, arg dbgen.UpdateUserParams) (dbgen.User, error)
	UpdateUserLocale(ctx context.Context, arg dbgen.UpdateUserLocaleParams) (dbgen.UpdateUserLocaleRow, error)
	UpdateUserPasswordHash(ctx context.Context, arg dbgen.UpdateUserPasswordHashParams) (int64, error)
	DeactivateUser(ctx context.Context, id pgtype.UUID) (int64, error)

	UpsertPermission(ctx context.Context, arg dbgen.UpsertPermissionParams) (dbgen.Permission, error)
	ListPermissions(ctx context.Context) ([]dbgen.Permission, error)
	CreateRole(ctx context.Context, arg dbgen.CreateRoleParams) (dbgen.Role, error)
	GetRoleByID(ctx context.Context, id pgtype.UUID) (dbgen.Role, error)
	GetRoleByCode(ctx context.Context, code string) (dbgen.Role, error)
	ListRoles(ctx context.Context) ([]dbgen.Role, error)
	UpdateRole(ctx context.Context, arg dbgen.UpdateRoleParams) (dbgen.Role, error)
	DeleteRoleIfCustom(ctx context.Context, id pgtype.UUID) (int64, error)
	AddRolePermission(ctx context.Context, arg dbgen.AddRolePermissionParams) error
	DeleteRolePermissionsByRole(ctx context.Context, roleID pgtype.UUID) error
	ListPermissionCodesByRole(ctx context.Context, roleID pgtype.UUID) ([]string, error)
	ListAllRolePermissions(ctx context.Context) ([]dbgen.ListAllRolePermissionsRow, error)
	AssignUserRole(ctx context.Context, arg dbgen.AssignUserRoleParams) error
	DeleteUserRolesByUser(ctx context.Context, userID pgtype.UUID) error
	ListRolesByUser(ctx context.Context, userID pgtype.UUID) ([]dbgen.Role, error)
	ListRoleCodesByUsers(ctx context.Context, userIDs []pgtype.UUID) ([]dbgen.ListRoleCodesByUsersRow, error)
	ListPermissionCodesByUser(ctx context.Context, userID pgtype.UUID) ([]string, error)
	CountUsersWithRole(ctx context.Context, roleID pgtype.UUID) (int64, error)
	CountUsersGroupByRole(ctx context.Context) ([]dbgen.CountUsersGroupByRoleRow, error)
	CountActiveUsersWithPermission(ctx context.Context, permissionCode string) (int64, error)

	CreateWebAuthnCredential(ctx context.Context, arg dbgen.CreateWebAuthnCredentialParams) (dbgen.WebauthnCredential, error)
	GetWebAuthnCredentialByIDForUser(ctx context.Context, arg dbgen.GetWebAuthnCredentialByIDForUserParams) (dbgen.WebauthnCredential, error)
	ListWebAuthnCredentialsByUser(ctx context.Context, userID pgtype.UUID) ([]dbgen.WebauthnCredential, error)
	CountWebAuthnCredentialsByUser(ctx context.Context, userID pgtype.UUID) (int64, error)
	CountWebAuthnCredentialsByUsers(ctx context.Context, userIDs []pgtype.UUID) ([]dbgen.CountWebAuthnCredentialsByUsersRow, error)
	UpdateWebAuthnCredentialLabelForUser(ctx context.Context, arg dbgen.UpdateWebAuthnCredentialLabelForUserParams) (dbgen.UpdateWebAuthnCredentialLabelForUserRow, error)
	UpdateWebAuthnCredentialOnLogin(ctx context.Context, arg dbgen.UpdateWebAuthnCredentialOnLoginParams) (int64, error)
	DeleteWebAuthnCredentialForUser(ctx context.Context, arg dbgen.DeleteWebAuthnCredentialForUserParams) (int64, error)
	DeleteAllWebAuthnCredentialsForUser(ctx context.Context, userID pgtype.UUID) (int64, error)

	CreateAuthChallenge(ctx context.Context, arg dbgen.CreateAuthChallengeParams) (dbgen.AuthChallenge, error)
	GetAuthChallengeByTokenHash(ctx context.Context, tokenHash []byte) (dbgen.AuthChallenge, error)
	GetLatestActiveAuthChallengeForUser(ctx context.Context, arg dbgen.GetLatestActiveAuthChallengeForUserParams) (dbgen.AuthChallenge, error)
	IncrementAuthChallengeAttempts(ctx context.Context, id pgtype.UUID) (dbgen.IncrementAuthChallengeAttemptsRow, error)
	RotateEmailOTPChallenge(ctx context.Context, arg dbgen.RotateEmailOTPChallengeParams) (dbgen.RotateEmailOTPChallengeRow, error)
	ConsumeAuthChallenge(ctx context.Context, id pgtype.UUID) (int64, error)
	ConsumeActiveAuthChallengesForUser(ctx context.Context, arg dbgen.ConsumeActiveAuthChallengesForUserParams) (int64, error)

	CreateSession(ctx context.Context, arg dbgen.CreateSessionParams) (dbgen.Session, error)
	GetSessionWithUserStatusByTokenHash(ctx context.Context, tokenHash []byte) (dbgen.GetSessionWithUserStatusByTokenHashRow, error)
	TouchSession(ctx context.Context, id pgtype.UUID) error
	RevokeSession(ctx context.Context, id pgtype.UUID) (int64, error)
	RevokeAllUserSessions(ctx context.Context, userID pgtype.UUID) (int64, error)
	RevokeOtherUserSessions(ctx context.Context, arg dbgen.RevokeOtherUserSessionsParams) (int64, error)
}

var _ unit2Queries = (*dbgen.Queries)(nil)

type unit2TxFunc func(ctx context.Context, fn func(q unit2Queries) error) error

func makePoolTxFunc(st *Store) unit2TxFunc {
	if st == nil {
		return nil
	}
	return func(ctx context.Context, fn func(q unit2Queries) error) error {
		return pgx.BeginTxFunc(ctx, st.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
			return fn(st.q.WithTx(tx))
		})
	}
}

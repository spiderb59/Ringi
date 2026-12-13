package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store/dbgen"
)

// SystemConfigEntityID is the stable entity UUID recorded in audit_events for system_meta configuration mutations.
const SystemConfigEntityID = "00000000-0000-4000-8000-000000000000"

// NilEntityID is the zero UUID used in audit_events when an unauthenticated event cannot resolve an existing entity row.
const NilEntityID = "00000000-0000-0000-0000-000000000000"

// Closed UI locale codes matching users.locale CHECK constraint and OpenAPI Locale enum.
const (
	LocaleJA = "ja"
	LocaleEN = "en"
)

// Typed store-boundary sentinels translated from PostgreSQL unique/FK/check constraints.
var (
	ErrDuplicateEmail             = errors.New("email already exists")
	ErrDuplicateDepartmentCode    = errors.New("department code already exists")
	ErrDuplicateRoleCode          = errors.New("role code already exists")
	ErrDuplicatePasskeyCredential = errors.New("passkey credential already registered")
	ErrCheckViolation             = errors.New("database check constraint violated")
)

// AuditEntry describes an append-only audit_events record with FK-free UUID snapshot columns.
type AuditEntry struct {
	ActorID      string
	OnBehalfOfID string
	DepartmentID string
	RequestID    string
	EventType    string
	EntityType   string
	EntityID     string
	Metadata     map[string]any
}

// AuthUserRecord holds the user credentials and 2FA enrolment state required during primary login.
type AuthUserRecord struct {
	ID            string
	Email         string
	PasswordHash  string
	DisplayNameJA string
	DisplayNameEN string
	DepartmentID  string
	Tier          org.Tier
	Locale        string
	IsActive      bool
	PasskeyCount  int
}

// AuthenticatedProfile holds the caller's full profile, department, and effective RBAC roles/permissions for /auth/me.
type AuthenticatedProfile struct {
	ID                string
	Email             string
	DisplayNameJA     string
	DisplayNameEN     string
	DepartmentID      string
	DepartmentCode    string
	DepartmentNameJA  string
	DepartmentNameEN  string
	Tier              org.Tier
	IsFinanceApprover bool
	Locale            string
	IsActive          bool
	Roles             []string
	Permissions       []org.Permission
	PasskeyCount      int
}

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

// AuthStore persists 2FA challenges, WebAuthn credentials, post-2FA sessions, and auth audit events.
type AuthStore struct {
	q      unit2Queries
	withTx unit2TxFunc
	clock  auth.Clock
}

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

// NewAuthStore constructs an AuthStore backed by Store and an injected Clock.
func NewAuthStore(st *Store, clock auth.Clock) *AuthStore {
	if clock == nil {
		clock = time.Now
	}
	var q unit2Queries
	if st != nil {
		q = st.q
	}
	return &AuthStore{
		q:      q,
		withTx: makePoolTxFunc(st),
		clock:  clock,
	}
}

func newAuthStoreWithQueries(q unit2Queries, txFn unit2TxFunc, clock auth.Clock) *AuthStore {
	if clock == nil {
		clock = time.Now
	}
	return &AuthStore{
		q:      q,
		withTx: txFn,
		clock:  clock,
	}
}

// RecordAuditEvent appends an immutable audit_events row outside a larger domain mutation transaction.
func (s *AuthStore) RecordAuditEvent(ctx context.Context, entry AuditEntry) error {
	return translateUnit2Error(insertAuditEntry(ctx, s.q, entry), false)
}

// GetAuthUserByEmail looks up a user by case-insensitive email along with enrolled Passkey count.
func (s *AuthStore) GetAuthUserByEmail(ctx context.Context, email string) (AuthUserRecord, error) {
	trimmed := strings.TrimSpace(email)
	if trimmed == "" {
		return AuthUserRecord{}, ErrNotFound
	}
	u, err := s.q.GetUserByEmail(ctx, trimmed)
	if err != nil {
		return AuthUserRecord{}, translateUnit2Error(err, false)
	}
	passkeys, err := s.q.CountWebAuthnCredentialsByUser(ctx, u.ID)
	if err != nil {
		return AuthUserRecord{}, fmt.Errorf("count user passkeys: %w", translateUnit2Error(err, false))
	}
	return AuthUserRecord{
		ID:            u.ID.String(),
		Email:         u.Email,
		PasswordHash:  u.PasswordHash,
		DisplayNameJA: u.DisplayNameJa,
		DisplayNameEN: u.DisplayNameEn,
		DepartmentID:  u.DepartmentID.String(),
		Tier:          org.Tier(u.DepartmentTier),
		Locale:        u.Locale,
		IsActive:      u.IsActive,
		PasskeyCount:  int(passkeys),
	}, nil
}

// GetAuthenticatedProfile loads the full user profile, department metadata, RBAC roles/permissions, and Passkey count.
func (s *AuthStore) GetAuthenticatedProfile(ctx context.Context, userID string) (AuthenticatedProfile, error) {
	uid, err := ParseUUID(userID)
	if err != nil {
		return AuthenticatedProfile{}, ErrNotFound
	}
	u, err := s.q.GetUserByID(ctx, uid)
	if err != nil {
		return AuthenticatedProfile{}, translateUnit2Error(err, false)
	}
	dept, err := s.q.GetDepartmentByID(ctx, u.DepartmentID)
	if err != nil {
		return AuthenticatedProfile{}, translateUnit2Error(err, false)
	}
	roles, err := s.q.ListRolesByUser(ctx, uid)
	if err != nil {
		return AuthenticatedProfile{}, fmt.Errorf("list user roles: %w", translateUnit2Error(err, false))
	}
	permCodes, err := s.q.ListPermissionCodesByUser(ctx, uid)
	if err != nil {
		return AuthenticatedProfile{}, fmt.Errorf("list user permissions: %w", translateUnit2Error(err, false))
	}
	passkeys, err := s.q.CountWebAuthnCredentialsByUser(ctx, uid)
	if err != nil {
		return AuthenticatedProfile{}, fmt.Errorf("count user passkeys: %w", translateUnit2Error(err, false))
	}

	roleCodes := make([]string, 0, len(roles))
	for _, r := range roles {
		roleCodes = append(roleCodes, r.Code)
	}
	perms := make([]org.Permission, 0, len(permCodes))
	for _, code := range permCodes {
		perms = append(perms, org.Permission(code))
	}

	return AuthenticatedProfile{
		ID:                u.ID.String(),
		Email:             u.Email,
		DisplayNameJA:     u.DisplayNameJa,
		DisplayNameEN:     u.DisplayNameEn,
		DepartmentID:      u.DepartmentID.String(),
		DepartmentCode:    dept.Code,
		DepartmentNameJA:  dept.NameJa,
		DepartmentNameEN:  dept.NameEn,
		Tier:              org.Tier(u.DepartmentTier),
		IsFinanceApprover: u.IsFinanceApprover,
		Locale:            u.Locale,
		IsActive:          u.IsActive,
		Roles:             roleCodes,
		Permissions:       perms,
		PasskeyCount:      int(passkeys),
	}, nil
}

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

	err = s.withTx(ctx, func(q unit2Queries) error {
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
	return translateUnit2Error(err, false)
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
		return auth.Challenge{}, translateUnit2Error(err, false)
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
	err = s.withTx(ctx, func(q unit2Queries) error {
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
		return 0, 0, translateUnit2Error(err, false)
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
	return translateUnit2Error(err, false)
}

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

	err = s.withTx(ctx, func(q unit2Queries) error {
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
	return translateUnit2Error(err, false)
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
		return auth.PasskeyChallenge{}, translateUnit2Error(err, false)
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
		return auth.PasskeyChallenge{}, translateUnit2Error(err, false)
	}
	return toDomainPasskeyChallenge(row), nil
}

// ConsumeChallengeAndCreateSession atomically marks challengeID consumed, verifies user active status, inserts sess, and logs auth.login_succeeded.
func (s *AuthStore) ConsumeChallengeAndCreateSession(
	ctx context.Context,
	challengeID string,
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
	sessUUID, err := ParseUUID(sess.ID)
	if err != nil {
		return auth.Session{}, &auth.ValidationError{Field: "session_id", Message: "invalid uuid"}
	}
	userUUID, err := ParseUUID(sess.UserID)
	if err != nil {
		return auth.Session{}, &auth.ValidationError{Field: "user_id", Message: "invalid uuid"}
	}

	var stored auth.Session
	err = s.withTx(ctx, func(q unit2Queries) error {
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

		deptID := departmentID
		if deptID == "" {
			deptID = u.DepartmentID.String()
		}

		row, err := q.CreateSession(ctx, dbgen.CreateSessionParams{
			ID:         sessUUID,
			UserID:     userUUID,
			TokenHash:  slices.Clone(sess.TokenHash),
			CsrfToken:  sess.CSRFToken,
			AuthMethod: string(sess.AuthMethod),
			UserAgent:  sess.UserAgent,
			IpAddress:  sess.IPAddress,
			ExpiresAt:  toTimestamptz(sess.ExpiresAt),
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
				"auth_method": string(sess.AuthMethod),
			},
		})
	})
	if err != nil {
		return auth.Session{}, translateUnit2Error(err, false)
	}
	return stored, nil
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
	err = s.withTx(ctx, func(q unit2Queries) error {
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
			ID:         sessUUID,
			UserID:     userUUID,
			TokenHash:  slices.Clone(sess.TokenHash),
			CsrfToken:  sess.CSRFToken,
			AuthMethod: string(sess.AuthMethod),
			UserAgent:  sess.UserAgent,
			IpAddress:  sess.IPAddress,
			ExpiresAt:  toTimestamptz(sess.ExpiresAt),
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
		return auth.Session{}, translateUnit2Error(err, false)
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
	err = s.withTx(ctx, func(q unit2Queries) error {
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
		return auth.PasskeyCredential{}, translateUnit2Error(err, false)
	}
	return saved, nil
}

// GetSessionByToken hashes rawToken (rejecting pre-auth tokens) and returns the stored session plus user active state.
func (s *AuthStore) GetSessionByToken(ctx context.Context, rawToken string) (auth.Session, bool, error) {
	tokHash, err := auth.HashSessionToken(rawToken)
	if err != nil {
		return auth.Session{}, false, err
	}
	row, err := s.q.GetSessionWithUserStatusByTokenHash(ctx, tokHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.Session{}, false, auth.ErrInvalidSessionToken
	}
	if err != nil {
		return auth.Session{}, false, translateUnit2Error(err, false)
	}
	sess := auth.Session{
		ID:         row.ID.String(),
		UserID:     row.UserID.String(),
		TokenHash:  slices.Clone(row.TokenHash),
		CSRFToken:  row.CsrfToken,
		AuthMethod: auth.Method(row.AuthMethod),
		UserAgent:  row.UserAgent,
		IPAddress:  row.IpAddress,
		LastSeenAt: row.LastSeenAt.Time,
		ExpiresAt:  row.ExpiresAt.Time,
		RevokedAt:  timestamptzPtr(row.RevokedAt),
		CreatedAt:  row.CreatedAt.Time,
	}
	return sess, row.UserIsActive, nil
}

// TouchSession updates last_seen_at for an active session.
func (s *AuthStore) TouchSession(ctx context.Context, sessionID string) error {
	sid, err := ParseUUID(sessionID)
	if err != nil {
		return auth.ErrInvalidSessionToken
	}
	return translateUnit2Error(s.q.TouchSession(ctx, sid), false)
}

// RevokeSession marks sessionID revoked and appends auth.logout atomically.
func (s *AuthStore) RevokeSession(ctx context.Context, sessionID, actorID string) error {
	sid, err := ParseUUID(sessionID)
	if err != nil {
		return auth.ErrInvalidSessionToken
	}
	err = s.withTx(ctx, func(q unit2Queries) error {
		affected, err := q.RevokeSession(ctx, sid)
		if err != nil {
			return err
		}
		if affected == 0 {
			return nil
		}
		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    actorID,
			EventType:  "auth.logout",
			EntityType: "session",
			EntityID:   sessionID,
		})
	})
	return translateUnit2Error(err, false)
}

// ChangeUserPassword updates password_hash, revokes other active sessions, and logs auth.password_changed atomically.
func (s *AuthStore) ChangeUserPassword(ctx context.Context, userID, currentSessionID, newPasswordHash string) (int, error) {
	uid, err := ParseUUID(userID)
	if err != nil {
		return 0, ErrNotFound
	}
	if strings.TrimSpace(newPasswordHash) == "" {
		return 0, &auth.ValidationError{Field: "new_password", Message: "password hash is required"}
	}

	var currentSID pgtype.UUID
	var hasCurrentSession bool
	if currentSessionID != "" {
		currentSID, err = ParseUUID(currentSessionID)
		if err != nil {
			return 0, auth.ErrInvalidSessionToken
		}
		hasCurrentSession = true
	}

	var revoked int
	err = s.withTx(ctx, func(q unit2Queries) error {
		affected, err := q.UpdateUserPasswordHash(ctx, dbgen.UpdateUserPasswordHashParams{
			ID:           uid,
			PasswordHash: newPasswordHash,
		})
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrNotFound
		}

		var count int64
		if hasCurrentSession {
			count, err = q.RevokeOtherUserSessions(ctx, dbgen.RevokeOtherUserSessionsParams{
				UserID: uid,
				ID:     currentSID,
			})
		} else {
			count, err = q.RevokeAllUserSessions(ctx, uid)
		}
		if err != nil {
			return err
		}
		revoked = int(count)

		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    userID,
			EventType:  "auth.password_changed",
			EntityType: "user",
			EntityID:   userID,
			Metadata: map[string]any{
				"revoked_other_sessions": revoked,
			},
		})
	})
	if err != nil {
		return 0, translateUnit2Error(err, false)
	}
	return revoked, nil
}

// UpdateUserPreferences updates the user's UI locale and logs user.preferences_updated atomically.
func (s *AuthStore) UpdateUserPreferences(ctx context.Context, userID, locale string) (time.Time, error) {
	uid, err := ParseUUID(userID)
	if err != nil {
		return time.Time{}, ErrNotFound
	}
	if !isValidLocale(locale) {
		return time.Time{}, &auth.ValidationError{Field: "locale", Message: "must be ja or en"}
	}

	var updatedAt time.Time
	err = s.withTx(ctx, func(q unit2Queries) error {
		row, err := q.UpdateUserLocale(ctx, dbgen.UpdateUserLocaleParams{
			ID:     uid,
			Locale: locale,
		})
		if err != nil {
			return err
		}
		updatedAt = row.UpdatedAt.Time
		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:    userID,
			EventType:  "user.preferences_updated",
			EntityType: "user",
			EntityID:   userID,
			Metadata: map[string]any{
				"locale": locale,
			},
		})
	})
	if err != nil {
		return time.Time{}, translateUnit2Error(err, false)
	}
	return updatedAt, nil
}

// ListPasskeysByUser returns all enrolled WebAuthn credentials for userID ordered newest-first.
func (s *AuthStore) ListPasskeysByUser(ctx context.Context, userID string) ([]auth.PasskeyCredential, error) {
	uid, err := ParseUUID(userID)
	if err != nil {
		return nil, ErrNotFound
	}
	rows, err := s.q.ListWebAuthnCredentialsByUser(ctx, uid)
	if err != nil {
		return nil, translateUnit2Error(err, false)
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
	err = s.withTx(ctx, func(q unit2Queries) error {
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
		return auth.PasskeyCredential{}, translateUnit2Error(err, false)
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

	err = s.withTx(ctx, func(q unit2Queries) error {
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
	return translateUnit2Error(err, false)
}

// AdminResetUserPasskeys removes all enrolled passkeys for targetUserID and logs security.passkeys_reset atomically.
func (s *AuthStore) AdminResetUserPasskeys(ctx context.Context, targetUserID, actorID string) (int, error) {
	targetUUID, err := ParseUUID(targetUserID)
	if err != nil {
		return 0, ErrNotFound
	}

	var deleted int
	err = s.withTx(ctx, func(q unit2Queries) error {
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
		return 0, translateUnit2Error(err, false)
	}
	return deleted, nil
}

// AdminRevokeUserSessions revokes all active sessions for targetUserID and logs security.sessions_revoked atomically.
func (s *AuthStore) AdminRevokeUserSessions(ctx context.Context, targetUserID, actorID string) (int, error) {
	targetUUID, err := ParseUUID(targetUserID)
	if err != nil {
		return 0, ErrNotFound
	}

	var revoked int
	err = s.withTx(ctx, func(q unit2Queries) error {
		u, err := q.GetUserByID(ctx, targetUUID)
		if err != nil {
			return err
		}
		n, err := q.RevokeAllUserSessions(ctx, targetUUID)
		if err != nil {
			return err
		}
		revoked = int(n)
		return insertAuditEntry(ctx, q, AuditEntry{
			ActorID:      actorID,
			DepartmentID: u.DepartmentID.String(),
			EventType:    "security.sessions_revoked",
			EntityType:   "user",
			EntityID:     targetUserID,
			Metadata: map[string]any{
				"revoked_count": revoked,
			},
		})
	})
	if err != nil {
		return 0, translateUnit2Error(err, false)
	}
	return revoked, nil
}

func insertAuditEntry(ctx context.Context, q unit2Queries, entry AuditEntry) error {
	pubID, err := NewUUID()
	if err != nil {
		return err
	}
	entityIDStr := entry.EntityID
	if entityIDStr == "" {
		entityIDStr = NilEntityID
	}
	entityUUID, err := ParseUUID(entityIDStr)
	if err != nil {
		return fmt.Errorf("parse audit entity_id: %w", err)
	}

	actorKind := "system"
	var actorUUID pgtype.UUID
	if entry.ActorID != "" {
		actorUUID, err = ParseUUID(entry.ActorID)
		if err != nil {
			return fmt.Errorf("parse audit actor_id: %w", err)
		}
		actorKind = "user"
	}

	onBehalfUUID, err := parseOptionalPGUUID(entry.OnBehalfOfID)
	if err != nil {
		return fmt.Errorf("parse audit on_behalf_of_id: %w", err)
	}
	deptUUID, err := parseOptionalPGUUID(entry.DepartmentID)
	if err != nil {
		return fmt.Errorf("parse audit department_id: %w", err)
	}
	reqUUID, err := parseOptionalPGUUID(entry.RequestID)
	if err != nil {
		return fmt.Errorf("parse audit request_id: %w", err)
	}

	meta := entry.Metadata
	if meta == nil {
		meta = map[string]any{}
	}
	metaBytes, err := json.Marshal(meta)
	if err != nil {
		return fmt.Errorf("marshal audit metadata: %w", err)
	}

	_, err = q.InsertAuditEvent(ctx, dbgen.InsertAuditEventParams{
		PublicID:     pubID,
		ActorKind:    actorKind,
		ActorID:      actorUUID,
		OnBehalfOfID: onBehalfUUID,
		DepartmentID: deptUUID,
		EventType:    entry.EventType,
		EntityType:   entry.EntityType,
		EntityID:     entityUUID,
		RequestID:    reqUUID,
		Metadata:     metaBytes,
	})
	return err
}

func translateUnit2Error(err error, deleting bool) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			switch pgErr.ConstraintName {
			case "uq_users_email_lower":
				return fmt.Errorf("%w: %w", ErrDuplicateEmail, ErrConflict)
			case "departments_code_key":
				return fmt.Errorf("%w: %w", ErrDuplicateDepartmentCode, ErrConflict)
			case "roles_code_key":
				return fmt.Errorf("%w: %w", ErrDuplicateRoleCode, ErrConflict)
			case "webauthn_credentials_credential_id_key":
				return fmt.Errorf("%w: %w", ErrDuplicatePasskeyCredential, ErrConflict)
			default:
				return ErrConflict
			}
		case "23503":
			switch pgErr.ConstraintName {
			case "users_department_id_fkey":
				if deleting {
					return org.ErrDepartmentInUse
				}
				return ErrInvalidReference
			case "user_roles_role_id_fkey":
				if deleting {
					return org.ErrRoleInUse
				}
				return ErrInvalidReference
			case "users_reports_to_id_fkey":
				return org.ErrManagerNotFound
			case "fk_departments_primary_section_chief", "fk_departments_primary_department_head":
				return org.ErrInvalidPrimaryLeader
			default:
				return ErrInvalidReference
			}
		case "23514":
			switch pgErr.ConstraintName {
			case "users_check":
				return org.ErrSelfReport
			case "users_department_tier_check":
				return org.ErrInvalidTier
			default:
				return ErrCheckViolation
			}
		}
	}
	return err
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

func toDomainSession(row dbgen.Session) auth.Session {
	return auth.Session{
		ID:         row.ID.String(),
		UserID:     row.UserID.String(),
		TokenHash:  slices.Clone(row.TokenHash),
		CSRFToken:  row.CsrfToken,
		AuthMethod: auth.Method(row.AuthMethod),
		UserAgent:  row.UserAgent,
		IPAddress:  row.IpAddress,
		LastSeenAt: row.LastSeenAt.Time,
		ExpiresAt:  row.ExpiresAt.Time,
		RevokedAt:  timestamptzPtr(row.RevokedAt),
		CreatedAt:  row.CreatedAt.Time,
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

func toTimestamptz(t time.Time) pgtype.Timestamptz {
	if t.IsZero() {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func toTimestamptzPtr(t *time.Time) pgtype.Timestamptz {
	if t == nil || t.IsZero() {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

func parseOptionalPGUUID(raw string) (pgtype.UUID, error) {
	if raw == "" {
		return pgtype.UUID{}, nil
	}
	return ParseUUID(raw)
}

func parseOptionalPtrUUID(ptr *string, field string) (pgtype.UUID, error) {
	if ptr == nil || strings.TrimSpace(*ptr) == "" {
		return pgtype.UUID{}, nil
	}
	u, err := ParseUUID(strings.TrimSpace(*ptr))
	if err != nil {
		return pgtype.UUID{}, &org.ValidationError{Field: field, Message: "invalid uuid"}
	}
	return u, nil
}

func uuidStringPtr(u pgtype.UUID) *string {
	if !u.Valid {
		return nil
	}
	s := u.String()
	return &s
}

func bytesToPGUUID(raw []byte) pgtype.UUID {
	if len(raw) != 16 {
		return pgtype.UUID{}
	}
	var b [16]byte
	copy(b[:], raw)
	return pgtype.UUID{Bytes: b, Valid: true}
}

func isValidLocale(locale string) bool {
	return locale == LocaleJA || locale == LocaleEN
}

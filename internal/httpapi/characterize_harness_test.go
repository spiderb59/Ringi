package httpapi_test

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/testgen"
)

type fakeOTPMailer struct {
	mu   sync.Mutex
	sent []auth.EmailOTPMessage
}

func (m *fakeOTPMailer) SendEmailOTP(_ context.Context, msg auth.EmailOTPMessage) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, msg)
	return nil
}

func (m *fakeOTPMailer) lastCode(t *testing.T) string {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.sent) == 0 {
		t.Fatal("expected at least one sent Email OTP message")
	}
	return m.sent[len(m.sent)-1].Code
}

var testArgonParams = auth.Argon2Params{
	MemoryKiB:   8 * 1024,
	Iterations:  1,
	Parallelism: 1,
	SaltLen:     16,
	KeyLen:      32,
}

// characterizeMemStore is an in-memory persistence store used strictly by the R1a characterization suite
// to exercise the full integrated Handler -> auth.Service / org.Service -> Store wiring end-to-end.
type characterizeMemStore struct {
	mu          sync.Mutex
	now         time.Time
	idSeq       int
	departments map[string]org.AdminDepartment
	users       map[string]*memUserState
	permissions []org.PermissionItem
	roles       map[string]org.RoleDetail
	emailChs    map[string]auth.Challenge
	passkeyChs  map[string]auth.PasskeyChallenge
	passkeys    map[string]auth.PasskeyCredential
	sessions    map[string]auth.Session
	audits      []auth.AuditEntry
}

type memUserState struct {
	id                string
	email             string
	passwordHash      string
	displayNameJA     string
	displayNameEN     string
	departmentID      string
	tier              org.Tier
	reportsToID       *string
	isFinanceApprover bool
	locale            string
	isActive          bool
	roleIDs           []string
	createdAt         time.Time
	updatedAt         time.Time
}

func newCharacterizeServer(t *testing.T, env string, testdataEnabled bool) (*characterizeMemStore, *fakeOTPMailer, *echo.Echo, *echoServerWrap) {
	t.Helper()
	h := &characterizeMemStore{
		now:         time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC),
		departments: make(map[string]org.AdminDepartment),
		users:       make(map[string]*memUserState),
		roles:       make(map[string]org.RoleDetail),
		emailChs:    make(map[string]auth.Challenge),
		passkeyChs:  make(map[string]auth.PasskeyChallenge),
		passkeys:    make(map[string]auth.PasskeyCredential),
		sessions:    make(map[string]auth.Session),
	}

	for _, code := range org.AllPermissions() {
		h.permissions = append(h.permissions, org.PermissionItem{
			Code:          code,
			DescriptionJA: string(code),
			DescriptionEN: string(code),
		})
	}

	deptID := h.nextUUID()
	h.departments[deptID] = org.AdminDepartment{
		ID:              deptID,
		Code:            "sales",
		NameJA:          "営業部",
		NameEN:          "Sales Department",
		IsActive:        true,
		DepartmentHeads: []org.UserDirectoryItem{},
		CreatedAt:       h.now,
		UpdatedAt:       h.now,
	}

	applicantRoleID := h.nextUUID()
	h.roles[applicantRoleID] = org.RoleDetail{
		ID:          applicantRoleID,
		Code:        "applicant",
		NameJA:      "申請者",
		NameEN:      "Applicant",
		IsSystem:    true,
		Permissions: []org.Permission{org.PermRequestsCreate, org.PermRequestsReadOwn},
		CreatedAt:   h.now,
		UpdatedAt:   h.now,
	}

	adminRoleID := h.nextUUID()
	h.roles[adminRoleID] = org.RoleDetail{
		ID:       adminRoleID,
		Code:     "admin",
		NameJA:   "システム管理者",
		NameEN:   "System Administrator",
		IsSystem: true,
		Permissions: []org.Permission{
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
		CreatedAt: h.now,
		UpdatedAt: h.now,
	}

	pwHash, err := auth.HashPasswordWithParams("CorrectHorseBatteryStaple!1", testArgonParams)
	if err != nil {
		t.Fatalf("HashPasswordWithParams: %v", err)
	}

	aliceID := h.nextUUID()
	h.users[aliceID] = &memUserState{
		id:            aliceID,
		email:         "alice@ringi.local",
		passwordHash:  pwHash,
		displayNameJA: "佐藤 アリス",
		displayNameEN: "Alice Sato",
		departmentID:  deptID,
		tier:          org.TierEmployee,
		locale:        "ja",
		isActive:      true,
		roleIDs:       []string{applicantRoleID},
		createdAt:     h.now,
		updatedAt:     h.now,
	}

	bobID := h.nextUUID()
	h.users[bobID] = &memUserState{
		id:            bobID,
		email:         "admin@ringi.local",
		passwordHash:  pwHash,
		displayNameJA: "小林 管理者",
		displayNameEN: "Admin Kobayashi",
		departmentID:  deptID,
		tier:          org.TierDepartmentHead,
		locale:        "ja",
		isActive:      true,
		roleIDs:       []string{adminRoleID},
		createdAt:     h.now,
		updatedAt:     h.now,
	}

	inactiveID := h.nextUUID()
	h.users[inactiveID] = &memUserState{
		id:            inactiveID,
		email:         "inactive@ringi.local",
		passwordHash:  pwHash,
		displayNameJA: "退職 ユーザー",
		displayNameEN: "Inactive User",
		departmentID:  deptID,
		tier:          org.TierEmployee,
		locale:        "ja",
		isActive:      false,
		roleIDs:       []string{applicantRoleID},
		createdAt:     h.now,
		updatedAt:     h.now,
	}

	clock := func() time.Time {
		h.mu.Lock()
		defer h.mu.Unlock()
		return h.now
	}
	mailer := &fakeOTPMailer{}
	passkeySvc := mustNewTestPasskeyService(t, clock)
	fastHash := func(pw string) (string, error) {
		return auth.HashPasswordWithParams(pw, testArgonParams)
	}

	authSvc := auth.NewService(auth.ServiceConfig{
		Audit:             h,
		LoginUsers:        h,
		OTPChallenges:     h,
		OTPAttempts:       h,
		PasskeyChallenges: h,
		PasskeyReader:     h,
		PasskeyCommitter:  h,
		Sessions:          h,
		SessionIssuer:     h,
		Accounts:          h,
		Mailer:            mailer,
		Passkeys:          passkeySvc,
		Clock:             clock,
		HashPassword:      fastHash,
		Argon2DummyParams: &testArgonParams,
	})
	orgSvc := org.NewService(org.PasswordHasherFunc(fastHash), h, h)

	devSvc := &fakeDevToolsService{
		enqueueResp: testgen.GenerateTestdataOutput{
			JobID:   "00000000-0000-4000-8000-000000000071",
			BatchID: "00000000-0000-4000-8000-000000000072",
			Status:  "queued",
		},
	}
	e := httpapi.NewServer(fakeMetaStore{
		meta: config.MetaInfo{ProductName: "Ringi", Version: "0.2.0", DefaultLocale: "ja"},
	}, testSPAFS(t), httpapi.Config{
		Environment:     env,
		Version:         "0.2.0",
		TestdataEnabled: testdataEnabled,
		DevTools:        devSvc,
		SessionVerifier: authSvc,
		Handler:         httpapi.NewHandler(authSvc, h, orgSvc, h),
	})
	return h, mailer, e, &echoServerWrap{handler: e}
}

func (h *characterizeMemStore) nextUUID() string {
	h.idSeq++
	return fmt.Sprintf("00000000-0000-4000-8000-%012d", h.idSeq)
}

func (h *characterizeMemStore) advance(d time.Duration) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.now = h.now.Add(d)
}

func (h *characterizeMemStore) auditTypes() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]string, 0, len(h.audits))
	for _, a := range h.audits {
		out = append(out, a.EventType)
	}
	return out
}

func (h *characterizeMemStore) countPasskeys(userID string) int {
	n := 0
	for _, c := range h.passkeys {
		if c.UserID == userID {
			n++
		}
	}
	return n
}

func (h *characterizeMemStore) userRolesAndPerms(u *memUserState) ([]string, []org.Permission) {
	var codes []string
	permSet := make(map[org.Permission]struct{})
	for _, rid := range u.roleIDs {
		if r, ok := h.roles[rid]; ok {
			codes = append(codes, r.Code)
			for _, p := range r.Permissions {
				permSet[p] = struct{}{}
			}
		}
	}
	slices.Sort(codes)
	perms := make([]org.Permission, 0, len(permSet))
	for p := range permSet {
		perms = append(perms, p)
	}
	slices.Sort(perms)
	if codes == nil {
		codes = []string{}
	}
	return codes, perms
}

func (h *characterizeMemStore) RecordAuditEvent(_ context.Context, entry auth.AuditEntry) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.audits = append(h.audits, entry)
	return nil
}

func (h *characterizeMemStore) GetAuthUserByEmail(_ context.Context, email string) (auth.UserRecord, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, u := range h.users {
		if strings.EqualFold(u.email, strings.TrimSpace(email)) {
			return auth.UserRecord{
				ID:            u.id,
				Email:         u.email,
				PasswordHash:  u.passwordHash,
				DisplayNameJA: u.displayNameJA,
				DisplayNameEN: u.displayNameEN,
				DepartmentID:  u.departmentID,
				Tier:          u.tier,
				Locale:        u.locale,
				IsActive:      u.isActive,
				PasskeyCount:  h.countPasskeys(u.id),
			}, nil
		}
	}
	return auth.UserRecord{}, auth.ErrNotFound
}

func (h *characterizeMemStore) GetAuthenticatedProfile(_ context.Context, userID string) (auth.AuthenticatedProfile, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	u, ok := h.users[userID]
	if !ok {
		return auth.AuthenticatedProfile{}, auth.ErrNotFound
	}
	dept := h.departments[u.departmentID]
	roles, perms := h.userRolesAndPerms(u)
	return auth.AuthenticatedProfile{
		ID:                u.id,
		Email:             u.email,
		DisplayNameJA:     u.displayNameJA,
		DisplayNameEN:     u.displayNameEN,
		DepartmentID:      u.departmentID,
		DepartmentCode:    dept.Code,
		DepartmentNameJA:  dept.NameJA,
		DepartmentNameEN:  dept.NameEN,
		Tier:              u.tier,
		IsFinanceApprover: u.isFinanceApprover,
		Locale:            u.locale,
		IsActive:          u.isActive,
		Roles:             roles,
		Permissions:       perms,
		PasskeyCount:      h.countPasskeys(u.id),
	}, nil
}

func (h *characterizeMemStore) CreateEmailOTPChallenge(_ context.Context, ch auth.Challenge) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, existing := range h.emailChs {
		if existing.UserID == ch.UserID && existing.ConsumedAt == nil {
			now := h.now
			existing.ConsumedAt = &now
			h.emailChs[id] = existing
		}
	}
	h.emailChs[ch.ID] = ch
	return nil
}

func (h *characterizeMemStore) GetEmailOTPChallengeByToken(_ context.Context, token auth.PreAuthToken) (auth.Challenge, error) {
	tokHash, err := auth.HashPreAuthToken(token)
	if err != nil {
		return auth.Challenge{}, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, ch := range h.emailChs {
		if bytes.Equal(ch.TokenHash, tokHash) {
			return ch, nil
		}
	}
	return auth.Challenge{}, auth.ErrInvalidChallenge
}

func (h *characterizeMemStore) RecordFailedOTPAttempt(_ context.Context, challengeID, actorID string, meta map[string]any) (int, int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch, ok := h.emailChs[challengeID]
	if !ok || ch.ConsumedAt != nil {
		return 0, 0, auth.ErrChallengeConsumed
	}
	ch.Attempts++
	h.emailChs[challengeID] = ch
	h.audits = append(h.audits, auth.AuditEntry{
		ActorID:    actorID,
		EventType:  "auth.2fa_failed",
		EntityType: "auth_challenge",
		EntityID:   challengeID,
		Metadata:   meta,
	})
	return ch.Attempts, ch.MaxAttempts, nil
}

func (h *characterizeMemStore) SaveRotatedEmailOTPChallenge(_ context.Context, ch auth.Challenge) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.emailChs[ch.ID] = ch
	return nil
}

func (h *characterizeMemStore) CreatePasskeyChallenge(_ context.Context, ch auth.PasskeyChallenge) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.passkeyChs[ch.ID] = ch
	return nil
}

func (h *characterizeMemStore) GetPasskeyChallengeByToken(_ context.Context, token auth.PreAuthToken, wantKind auth.ChallengeKind) (auth.PasskeyChallenge, error) {
	tokHash, err := auth.HashPreAuthToken(token)
	if err != nil {
		return auth.PasskeyChallenge{}, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, ch := range h.passkeyChs {
		if bytes.Equal(ch.TokenHash, tokHash) {
			if ch.Kind != wantKind {
				return auth.PasskeyChallenge{}, auth.ErrInvalidChallengeKind
			}
			return ch, nil
		}
	}
	return auth.PasskeyChallenge{}, auth.ErrInvalidChallenge
}

func (h *characterizeMemStore) GetLatestPasskeyChallengeForUser(_ context.Context, userID string, wantKind auth.ChallengeKind) (auth.PasskeyChallenge, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, ch := range h.passkeyChs {
		if ch.UserID == userID && ch.Kind == wantKind && ch.ConsumedAt == nil {
			return ch, nil
		}
	}
	return auth.PasskeyChallenge{}, auth.ErrInvalidChallenge
}

func (h *characterizeMemStore) ConsumeChallengeAndCreateSession(_ context.Context, challengeID string, sess auth.Session, deptID string) (auth.Session, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch, ok := h.emailChs[challengeID]
	if !ok || ch.ConsumedAt != nil {
		return auth.Session{}, auth.ErrChallengeConsumed
	}
	now := h.now
	ch.ConsumedAt = &now
	h.emailChs[challengeID] = ch
	h.sessions[sess.ID] = sess
	h.audits = append(h.audits, auth.AuditEntry{
		ActorID:      sess.UserID,
		DepartmentID: deptID,
		EventType:    "auth.login_succeeded",
		EntityType:   "session",
		EntityID:     sess.ID,
	})
	return sess, nil
}

func (h *characterizeMemStore) CompletePasskeyLoginAndCreateSession(_ context.Context, challengeID string, res auth.PasskeyLoginResult, sess auth.Session, deptID string) (auth.Session, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch, ok := h.passkeyChs[challengeID]
	if !ok || ch.ConsumedAt != nil {
		return auth.Session{}, auth.ErrChallengeConsumed
	}
	cred := h.passkeys[res.CredentialRowID]
	now := h.now
	ch.ConsumedAt = &now
	h.passkeyChs[challengeID] = ch
	cred.SignCount = res.NewSignCount
	cred.BackupState = res.BackupState
	cred.LastUsedAt = &now
	h.passkeys[cred.ID] = cred
	h.sessions[sess.ID] = sess
	h.audits = append(h.audits, auth.AuditEntry{
		ActorID:      sess.UserID,
		DepartmentID: deptID,
		EventType:    "auth.login_succeeded",
		EntityType:   "session",
		EntityID:     sess.ID,
	})
	return sess, nil
}

func (h *characterizeMemStore) CompletePasskeyRegistration(_ context.Context, challengeID string, cred auth.PasskeyCredential) (auth.PasskeyCredential, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch := h.passkeyChs[challengeID]
	now := h.now
	ch.ConsumedAt = &now
	h.passkeyChs[challengeID] = ch
	cred.ID = h.nextUUID()
	cred.CreatedAt = now
	h.passkeys[cred.ID] = cred
	h.audits = append(h.audits, auth.AuditEntry{
		ActorID:    cred.UserID,
		EventType:  "security.passkey_registered",
		EntityType: "passkey",
		EntityID:   cred.ID,
	})
	return cred, nil
}

func (h *characterizeMemStore) GetSessionByToken(_ context.Context, rawToken string) (auth.Session, bool, error) {
	tokHash, err := auth.HashSessionToken(rawToken)
	if err != nil {
		return auth.Session{}, false, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, s := range h.sessions {
		if bytes.Equal(s.TokenHash, tokHash) {
			u, ok := h.users[s.UserID]
			if !ok {
				return auth.Session{}, false, auth.ErrInvalidSessionToken
			}
			return s, u.isActive, nil
		}
	}
	return auth.Session{}, false, auth.ErrInvalidSessionToken
}

func (h *characterizeMemStore) TouchSession(_ context.Context, sessionID string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s, ok := h.sessions[sessionID]; ok {
		s.LastSeenAt = h.now
		h.sessions[sessionID] = s
	}
	return nil
}

func (h *characterizeMemStore) RevokeSession(_ context.Context, sessionID, actorID string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s, ok := h.sessions[sessionID]; ok && s.RevokedAt == nil {
		now := h.now
		s.RevokedAt = &now
		h.sessions[sessionID] = s
		h.audits = append(h.audits, auth.AuditEntry{
			ActorID:    actorID,
			EventType:  "auth.logout",
			EntityType: "session",
			EntityID:   sessionID,
		})
	}
	return nil
}

func (h *characterizeMemStore) ChangeUserPassword(_ context.Context, userID, currentSessionID, newPasswordHash string) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	u, ok := h.users[userID]
	if !ok {
		return 0, auth.ErrNotFound
	}
	u.passwordHash = newPasswordHash
	revoked := 0
	now := h.now
	for id, s := range h.sessions {
		if s.UserID == userID && id != currentSessionID && s.RevokedAt == nil {
			s.RevokedAt = &now
			h.sessions[id] = s
			revoked++
		}
	}
	h.audits = append(h.audits, auth.AuditEntry{
		ActorID:    userID,
		EventType:  "auth.password_changed",
		EntityType: "user",
		EntityID:   userID,
	})
	return revoked, nil
}

func (h *characterizeMemStore) UpdateUserPreferences(_ context.Context, userID, locale string) (time.Time, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	u, ok := h.users[userID]
	if !ok {
		return time.Time{}, auth.ErrNotFound
	}
	u.locale = locale
	u.updatedAt = h.now
	return u.updatedAt, nil
}

func (h *characterizeMemStore) ListPasskeysByUser(_ context.Context, userID string) ([]auth.PasskeyCredential, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []auth.PasskeyCredential
	for _, c := range h.passkeys {
		if c.UserID == userID {
			out = append(out, c)
		}
	}
	return out, nil
}

func (h *characterizeMemStore) UpdatePasskeyLabelForUser(_ context.Context, userID, passkeyID, label string) (auth.PasskeyCredential, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c, ok := h.passkeys[passkeyID]
	if !ok || c.UserID != userID {
		return auth.PasskeyCredential{}, auth.ErrPasskeyNotFound
	}
	c.Label = strings.TrimSpace(label)
	h.passkeys[passkeyID] = c
	return c, nil
}

func (h *characterizeMemStore) DeletePasskeyForUser(_ context.Context, userID, passkeyID string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	c, ok := h.passkeys[passkeyID]
	if !ok || c.UserID != userID {
		return auth.ErrPasskeyNotFound
	}
	delete(h.passkeys, passkeyID)
	return nil
}

func (h *characterizeMemStore) AdminResetUserPasskeys(_ context.Context, targetUserID, _ string) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.users[targetUserID]; !ok {
		return 0, auth.ErrNotFound
	}
	return 0, nil
}

func (h *characterizeMemStore) AdminRevokeUserSessions(_ context.Context, targetUserID, _ string) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.users[targetUserID]; !ok {
		return 0, auth.ErrNotFound
	}
	return 0, nil
}

func (h *characterizeMemStore) ListActiveDepartments(_ context.Context) ([]org.DepartmentSummary, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []org.DepartmentSummary
	for _, d := range h.departments {
		if d.IsActive {
			out = append(out, org.DepartmentSummary{ID: d.ID, Code: d.Code, NameJA: d.NameJA, NameEN: d.NameEN})
		}
	}
	return out, nil
}

func (h *characterizeMemStore) ListAdminDepartments(_ context.Context) ([]org.AdminDepartment, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []org.AdminDepartment
	for _, d := range h.departments {
		out = append(out, d)
	}
	return out, nil
}

func (h *characterizeMemStore) GetAdminDepartment(_ context.Context, id string) (org.AdminDepartment, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	d, ok := h.departments[id]
	if !ok {
		return org.AdminDepartment{}, auth.ErrNotFound
	}
	return d, nil
}

func (h *characterizeMemStore) CreateDepartment(_ context.Context, in org.CreateDepartmentInput) (org.AdminDepartment, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	id := h.nextUUID()
	d := org.AdminDepartment{ID: id, Code: in.Code, NameJA: in.NameJA, NameEN: in.NameEN, IsActive: in.IsActive, CreatedAt: h.now, UpdatedAt: h.now}
	h.departments[id] = d
	return d, nil
}

func (h *characterizeMemStore) UpdateDepartment(_ context.Context, in org.UpdateDepartmentInput) (org.AdminDepartment, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	d, ok := h.departments[in.ID]
	if !ok {
		return org.AdminDepartment{}, auth.ErrNotFound
	}
	return d, nil
}

func (h *characterizeMemStore) DeleteDepartment(_ context.Context, id, _ string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.departments[id]; !ok {
		return auth.ErrNotFound
	}
	delete(h.departments, id)
	return nil
}

func (h *characterizeMemStore) ListUserDirectory(_ context.Context) ([]org.UserDirectoryItem, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []org.UserDirectoryItem
	for _, u := range h.users {
		if u.isActive {
			out = append(out, org.UserDirectoryItem{ID: u.id, DisplayNameJA: u.displayNameJA, DisplayNameEN: u.displayNameEN, DepartmentID: u.departmentID, Tier: u.tier})
		}
	}
	return out, nil
}

func (h *characterizeMemStore) toAdminUser(u *memUserState) org.AdminUser {
	roles, _ := h.userRolesAndPerms(u)
	return org.AdminUser{
		ID:                u.id,
		Email:             u.email,
		DisplayNameJA:     u.displayNameJA,
		DisplayNameEN:     u.displayNameEN,
		DepartmentID:      u.departmentID,
		Tier:              u.tier,
		ReportsToID:       u.reportsToID,
		IsFinanceApprover: u.isFinanceApprover,
		Locale:            u.locale,
		IsActive:          u.isActive,
		Roles:             roles,
		PasskeyCount:      h.countPasskeys(u.id),
		CreatedAt:         u.createdAt,
		UpdatedAt:         u.updatedAt,
	}
}

func (h *characterizeMemStore) ListAdminUsers(_ context.Context, _ org.UserFilter) ([]org.AdminUser, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []org.AdminUser
	for _, u := range h.users {
		out = append(out, h.toAdminUser(u))
	}
	return out, nil
}

func (h *characterizeMemStore) GetAdminUser(_ context.Context, id string) (org.AdminUser, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	u, ok := h.users[id]
	if !ok {
		return org.AdminUser{}, auth.ErrNotFound
	}
	return h.toAdminUser(u), nil
}

func (h *characterizeMemStore) CreateUser(_ context.Context, in org.CreateUserInput) (org.AdminUser, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	id := h.nextUUID()
	u := &memUserState{id: id, email: in.Email, passwordHash: in.PasswordHash, displayNameJA: in.DisplayNameJA, displayNameEN: in.DisplayNameEN, departmentID: in.DepartmentID, tier: in.Tier, locale: in.Locale, isActive: in.IsActive, createdAt: h.now, updatedAt: h.now}
	h.users[id] = u
	return h.toAdminUser(u), nil
}

func (h *characterizeMemStore) UpdateUser(_ context.Context, in org.UpdateUserInput) (org.AdminUser, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	u, ok := h.users[in.ID]
	if !ok {
		return org.AdminUser{}, auth.ErrNotFound
	}
	return h.toAdminUser(u), nil
}

func (h *characterizeMemStore) DeactivateUser(_ context.Context, id, _ string) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.users[id]; !ok {
		return 0, auth.ErrNotFound
	}
	return 0, nil
}

func (h *characterizeMemStore) ReplaceUserRoles(_ context.Context, id string, roleIDs []string, _ string) ([]string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	u, ok := h.users[id]
	if !ok {
		return nil, auth.ErrNotFound
	}
	u.roleIDs = slices.Clone(roleIDs)
	codes, _ := h.userRolesAndPerms(u)
	return codes, nil
}

func (h *characterizeMemStore) ListPermissions(_ context.Context) ([]org.PermissionItem, error) {
	return slices.Clone(h.permissions), nil
}

func (h *characterizeMemStore) ListRoles(_ context.Context) ([]org.RoleDetail, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []org.RoleDetail
	for _, r := range h.roles {
		out = append(out, r)
	}
	return out, nil
}

func (h *characterizeMemStore) GetRole(_ context.Context, id string) (org.RoleDetail, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r, ok := h.roles[id]
	if !ok {
		return org.RoleDetail{}, auth.ErrNotFound
	}
	return r, nil
}

func (h *characterizeMemStore) CreateRole(_ context.Context, in org.CreateRoleInput) (org.RoleDetail, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	id := h.nextUUID()
	r := org.RoleDetail{ID: id, Code: in.Code, NameJA: in.NameJA, NameEN: in.NameEN, Permissions: slices.Clone(in.Permissions), CreatedAt: h.now, UpdatedAt: h.now}
	h.roles[id] = r
	return r, nil
}

func (h *characterizeMemStore) UpdateRole(_ context.Context, in org.UpdateRoleInput) (org.RoleDetail, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r, ok := h.roles[in.ID]
	if !ok {
		return org.RoleDetail{}, auth.ErrNotFound
	}
	return r, nil
}

func (h *characterizeMemStore) DeleteRole(_ context.Context, id, _ string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.roles[id]; !ok {
		return auth.ErrNotFound
	}
	delete(h.roles, id)
	return nil
}

func loginViaEmailOTP(t *testing.T, srv *echoServerWrap, mailer *fakeOTPMailer, email, password string) (*http.Cookie, string) {
	t.Helper()
	loginRec := srv.do(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": password,
	}, nil, nil)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/auth/login(%s) = %d, body=%s", email, loginRec.Code, loginRec.Body.String())
	}
	preCk := findCookie(loginRec.Result().Cookies(), httpapi.PreAuthCookieName)
	if preCk == nil {
		t.Fatalf("missing %s cookie on login response", httpapi.PreAuthCookieName)
	}
	if !preCk.HttpOnly || preCk.SameSite != http.SameSiteLaxMode {
		t.Fatalf("pre-auth cookie flags invalid: HttpOnly=%v SameSite=%v", preCk.HttpOnly, preCk.SameSite)
	}

	code := mailer.lastCode(t)
	verifyRec := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{
		"code": code,
	}, []*http.Cookie{preCk}, nil)
	if verifyRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/auth/2fa/email/verify = %d, body=%s", verifyRec.Code, verifyRec.Body.String())
	}
	sessCk := findCookie(verifyRec.Result().Cookies(), httpapi.SessionCookieName)
	if sessCk == nil || sessCk.Value == "" {
		t.Fatalf("missing %s cookie after 2FA verify", httpapi.SessionCookieName)
	}
	if !sessCk.HttpOnly || sessCk.SameSite != http.SameSiteLaxMode {
		t.Fatalf("session cookie flags invalid: HttpOnly=%v SameSite=%v", sessCk.HttpOnly, sessCk.SameSite)
	}

	meRec := srv.do(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{sessCk}, nil)
	if meRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/auth/me = %d, body=%s", meRec.Code, meRec.Body.String())
	}
	var meBody struct {
		CSRFToken string `json:"csrf_token"`
	}
	if err := json.Unmarshal(meRec.Body.Bytes(), &meBody); err != nil {
		t.Fatalf("unmarshal /auth/me: %v", err)
	}
	if meBody.CSRFToken == "" {
		t.Fatal("expected non-empty csrf_token from /auth/me")
	}
	return sessCk, meBody.CSRFToken
}

type httpTestVirtualAuth struct {
	key    *ecdsa.PrivateKey
	credID []byte
	aaguid [16]byte
}

func newHTTPTestVirtualAuth(t *testing.T) *httpTestVirtualAuth {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate p256 key: %v", err)
	}
	credID := make([]byte, 32)
	if _, err := rand.Read(credID); err != nil {
		t.Fatalf("generate credID: %v", err)
	}
	return &httpTestVirtualAuth{key: key, credID: credID}
}

func (v *httpTestVirtualAuth) attestationMap(t *testing.T, challengeB64, rpID, origin string, signCount uint32) map[string]any {
	t.Helper()
	clientData, err := json.Marshal(map[string]any{
		"type":      "webauthn.create",
		"challenge": challengeB64,
		"origin":    origin,
	})
	if err != nil {
		t.Fatalf("marshal create clientData: %v", err)
	}
	rpHash := sha256.Sum256([]byte(rpID))
	var flags byte = 0x01 | 0x04 | 0x40 | 0x08

	xBytes := make([]byte, 32)
	yBytes := make([]byte, 32)
	v.key.X.FillBytes(xBytes)
	v.key.Y.FillBytes(yBytes)
	cosePub, err := cbor.Marshal(map[int]any{1: 2, 3: -7, -1: 1, -2: xBytes, -3: yBytes})
	if err != nil {
		t.Fatalf("marshal cose key: %v", err)
	}

	var authData []byte
	authData = append(authData, rpHash[:]...)
	authData = append(authData, flags)
	authData = binary.BigEndian.AppendUint32(authData, signCount)
	authData = append(authData, v.aaguid[:]...)
	authData = binary.BigEndian.AppendUint16(authData, uint16(len(v.credID)))
	authData = append(authData, v.credID...)
	authData = append(authData, cosePub...)

	attObj, err := cbor.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": authData})
	if err != nil {
		t.Fatalf("marshal attObj: %v", err)
	}
	rawID := base64.RawURLEncoding.EncodeToString(v.credID)
	return map[string]any{
		"id":    rawID,
		"rawId": rawID,
		"type":  "public-key",
		"response": map[string]any{
			"clientDataJSON":    base64.RawURLEncoding.EncodeToString(clientData),
			"attestationObject": base64.RawURLEncoding.EncodeToString(attObj),
			"transports":        []string{"internal"},
		},
	}
}

func (v *httpTestVirtualAuth) assertionMap(t *testing.T, challengeB64, rpID, origin string, signCount uint32) map[string]any {
	t.Helper()
	clientData, err := json.Marshal(map[string]any{
		"type":      "webauthn.get",
		"challenge": challengeB64,
		"origin":    origin,
	})
	if err != nil {
		t.Fatalf("marshal get clientData: %v", err)
	}
	rpHash := sha256.Sum256([]byte(rpID))
	var flags byte = 0x01 | 0x04 | 0x08 | 0x10

	var authData []byte
	authData = append(authData, rpHash[:]...)
	authData = append(authData, flags)
	authData = binary.BigEndian.AppendUint32(authData, signCount)

	cdHash := sha256.Sum256(clientData)
	var signed []byte
	signed = append(signed, authData...)
	signed = append(signed, cdHash[:]...)
	digest := sha256.Sum256(signed)

	sig, err := ecdsa.SignASN1(rand.Reader, v.key, digest[:])
	if err != nil {
		t.Fatalf("sign assertion: %v", err)
	}
	rawID := base64.RawURLEncoding.EncodeToString(v.credID)
	return map[string]any{
		"id":    rawID,
		"rawId": rawID,
		"type":  "public-key",
		"response": map[string]any{
			"clientDataJSON":    base64.RawURLEncoding.EncodeToString(clientData),
			"authenticatorData": base64.RawURLEncoding.EncodeToString(authData),
			"signature":         base64.RawURLEncoding.EncodeToString(sig),
		},
	}
}

func extractWebAuthnChallenge(t *testing.T, body []byte) string {
	t.Helper()
	var env struct {
		Options struct {
			PublicKey struct {
				Challenge string `json:"challenge"`
			} `json:"publicKey"`
		} `json:"options"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("unmarshal WebAuthnOptionsResponse: %v; body=%s", err, string(body))
	}
	if env.Options.PublicKey.Challenge == "" {
		t.Fatalf("empty challenge in WebAuthnOptionsResponse: %s", string(body))
	}
	return env.Options.PublicKey.Challenge
}

package httpapi_test

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
)

// characterizeMemStore is an in-memory persistence store used strictly by the HTTP characterization suite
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

func (h *characterizeMemStore) ReserveOTPAttempt(_ context.Context, challengeID string) (int, int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch, ok := h.emailChs[challengeID]
	if !ok || ch.ConsumedAt != nil {
		return 0, 0, auth.ErrChallengeConsumed
	}
	if ch.Attempts >= ch.MaxAttempts {
		return 0, 0, auth.ErrChallengeLockedOut
	}
	ch.Attempts++
	h.emailChs[challengeID] = ch
	return ch.Attempts, ch.MaxAttempts, nil
}

func (h *characterizeMemStore) IsThrottled(context.Context, auth.ThrottleScope, []byte, time.Time) (bool, *time.Time, error) {
	return false, nil, nil
}

func (h *characterizeMemStore) RecordThrottleFailure(context.Context, auth.ThrottleScope, []byte, time.Time, auth.ThrottlePolicy) (int, *time.Time, error) {
	return 1, nil, nil
}

func (h *characterizeMemStore) ResetThrottle(context.Context, auth.ThrottleScope, []byte) error {
	return nil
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

func (h *characterizeMemStore) ChangeUserPassword(_ context.Context, userID, currentSessionID, expectedOldHash, newPasswordHash string) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	u, ok := h.users[userID]
	if !ok {
		return 0, auth.ErrNotFound
	}
	if u.passwordHash != expectedOldHash {
		return 0, auth.ErrPasswordConflict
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

func (h *characterizeMemStore) ListAdminDepartmentsPage(_ context.Context, _ org.ListParams) ([]org.AdminDepartment, int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []org.AdminDepartment
	for _, d := range h.departments {
		out = append(out, d)
	}
	return out, len(out), nil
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

func (h *characterizeMemStore) ListUserDirectory(_ context.Context, page org.ListParams) ([]org.UserDirectoryItem, int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []org.UserDirectoryItem
	for _, u := range h.users {
		if u.isActive {
			out = append(out, org.UserDirectoryItem{ID: u.id, DisplayNameJA: u.displayNameJA, DisplayNameEN: u.displayNameEN, DepartmentID: u.departmentID, Tier: u.tier})
		}
	}
	total := len(out)
	if page.Limit <= 0 {
		page.Limit = org.DefaultListLimit
	}
	if page.Offset >= total {
		return []org.UserDirectoryItem{}, total, nil
	}
	end := min(page.Offset+page.Limit, total)
	return out[page.Offset:end], total, nil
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

func (h *characterizeMemStore) ListAdminUsersPage(_ context.Context, _ org.UserFilter, _ org.ListParams) ([]org.AdminUser, int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []org.AdminUser
	for _, u := range h.users {
		out = append(out, h.toAdminUser(u))
	}
	return out, len(out), nil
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

func (h *characterizeMemStore) ListAdminRolesPage(_ context.Context, _ org.ListParams) ([]org.RoleDetail, int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []org.RoleDetail
	for _, r := range h.roles {
		out = append(out, r)
	}
	return out, len(out), nil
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

func (h *characterizeMemStore) GetTierLabelOverrides(_ context.Context) (map[org.Tier]org.TierLabel, int, error) {
	return map[org.Tier]org.TierLabel{}, 1, nil
}

func (h *characterizeMemStore) SaveTierLabelOverrides(_ context.Context, overrides map[org.Tier]org.TierLabel, expectedVersion int, _ string) (map[org.Tier]org.TierLabel, int, error) {
	if err := org.ValidateTierLabelOverrides(overrides); err != nil {
		return nil, 0, err
	}
	return overrides, expectedVersion + 1, nil
}

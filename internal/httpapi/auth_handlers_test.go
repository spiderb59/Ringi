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
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/google/go-cmp/cmp"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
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

type fakeUnit2Harness struct {
	mu          sync.Mutex
	now         time.Time
	idSeq       int
	departments map[string]httpapi.AdminDepartmentView
	users       map[string]*fakeUserState
	permissions []httpapi.PermissionView
	roles       map[string]httpapi.RoleView
	emailChs    map[string]auth.Challenge
	passkeyChs  map[string]auth.PasskeyChallenge
	passkeys    map[string]auth.PasskeyCredential
	sessions    map[string]auth.Session
	audits      []httpapi.AuditEntry
}

type fakeUserState struct {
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

// Fast argon2id cost for HTTP unit tests while exercising real PHC format and constant-time verification.
var testArgonParams = auth.Argon2Params{
	MemoryKiB:   8 * 1024,
	Iterations:  1,
	Parallelism: 1,
	SaltLen:     16,
	KeyLen:      32,
}

func newFakeUnit2Harness(t *testing.T) (*fakeUnit2Harness, *fakeOTPMailer, *echoServerWrap) {
	t.Helper()
	h := &fakeUnit2Harness{
		now:         time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC),
		departments: make(map[string]httpapi.AdminDepartmentView),
		users:       make(map[string]*fakeUserState),
		roles:       make(map[string]httpapi.RoleView),
		emailChs:    make(map[string]auth.Challenge),
		passkeyChs:  make(map[string]auth.PasskeyChallenge),
		passkeys:    make(map[string]auth.PasskeyCredential),
		sessions:    make(map[string]auth.Session),
	}

	for _, code := range org.AllPermissions() {
		h.permissions = append(h.permissions, httpapi.PermissionView{
			Code:          code,
			DescriptionJA: string(code),
			DescriptionEN: string(code),
		})
	}

	// Seed default department + system roles (applicant, users_only, admin) + users (alice applicant, bob admin, charlie users_only).
	deptID := h.nextUUID()
	h.departments[deptID] = httpapi.AdminDepartmentView{
		ID:              deptID,
		Code:            "sales",
		NameJA:          "営業部",
		NameEN:          "Sales Department",
		IsActive:        true,
		DepartmentHeads: []httpapi.UserDirectoryView{},
		CreatedAt:       h.now,
		UpdatedAt:       h.now,
	}

	applicantRoleID := h.nextUUID()
	h.roles[applicantRoleID] = httpapi.RoleView{
		ID:          applicantRoleID,
		Code:        "applicant",
		NameJA:      "申請者",
		NameEN:      "Applicant",
		IsSystem:    true,
		Permissions: []org.Permission{org.PermRequestsCreate, org.PermRequestsReadOwn},
		CreatedAt:   h.now,
		UpdatedAt:   h.now,
	}

	usersOnlyRoleID := h.nextUUID()
	h.roles[usersOnlyRoleID] = httpapi.RoleView{
		ID:          usersOnlyRoleID,
		Code:        "user_operator",
		NameJA:      "ユーザー担当",
		NameEN:      "User Operator",
		IsSystem:    false,
		Permissions: []org.Permission{org.PermUsersManage},
		CreatedAt:   h.now,
		UpdatedAt:   h.now,
	}

	adminRoleID := h.nextUUID()
	h.roles[adminRoleID] = httpapi.RoleView{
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
		t.Fatalf("HashPasswordWithParams() error = %v", err)
	}

	aliceID := h.nextUUID()
	h.users[aliceID] = &fakeUserState{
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
	h.users[bobID] = &fakeUserState{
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

	charlieID := h.nextUUID()
	h.users[charlieID] = &fakeUserState{
		id:            charlieID,
		email:         "operator@ringi.local",
		passwordHash:  pwHash,
		displayNameJA: "運用 太郎",
		displayNameEN: "Operator Taro",
		departmentID:  deptID,
		tier:          org.TierManager,
		locale:        "ja",
		isActive:      true,
		roleIDs:       []string{usersOnlyRoleID},
		createdAt:     h.now,
		updatedAt:     h.now,
	}

	inactiveID := h.nextUUID()
	h.users[inactiveID] = &fakeUserState{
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
	passkeySvc, err := auth.NewPasskeyService(auth.PasskeyConfig{
		RPID:          "localhost",
		RPDisplayName: "Ringi",
		RPOrigins:     []string{"http://localhost:8080"},
		ChallengeTTL:  5 * time.Minute,
		Clock:         clock,
	})
	if err != nil {
		t.Fatalf("NewPasskeyService() error = %v", err)
	}

	srv := httpapi.NewServer(fakeMetaStore{
		meta: httpapi.MetaInfo{ProductName: "Ringi", Version: "0.2.0", DefaultLocale: "ja"},
	}, testSPAFS(t), httpapi.Config{
		Environment: "development",
		Version:     "0.2.0",
		Auth:        h,
		Org:         h,
		OTPMailer:   mailer,
		Passkeys:    passkeySvc,
		Clock:       clock,
	})
	return h, mailer, &echoServerWrap{handler: srv}
}

type echoServerWrap struct {
	handler http.Handler
}

func (w *echoServerWrap) do(t *testing.T, method, path string, body any, cookies []*http.Cookie, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		switch v := body.(type) {
		case string:
			reader = bytes.NewReader([]byte(v))
		default:
			b, err := json.Marshal(v)
			if err != nil {
				t.Fatalf("marshal request body: %v", err)
			}
			reader = bytes.NewReader(b)
		}
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, ck := range cookies {
		req.AddCookie(ck)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	w.handler.ServeHTTP(rec, req)
	return rec
}

func findCookie(cookies []*http.Cookie, name string) *http.Cookie {
	for _, ck := range cookies {
		if ck.Name == name {
			return ck
		}
	}
	return nil
}

func (h *fakeUnit2Harness) nextUUID() string {
	h.idSeq++
	return fmt.Sprintf("00000000-0000-4000-8000-%012d", h.idSeq)
}

func (h *fakeUnit2Harness) advance(d time.Duration) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.now = h.now.Add(d)
}

func (h *fakeUnit2Harness) auditTypes() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]string, 0, len(h.audits))
	for _, a := range h.audits {
		out = append(out, a.EventType)
	}
	return out
}

func (h *fakeUnit2Harness) countPasskeys(userID string) int {
	n := 0
	for _, c := range h.passkeys {
		if c.UserID == userID {
			n++
		}
	}
	return n
}

func (h *fakeUnit2Harness) userRolesAndPerms(u *fakeUserState) ([]string, []org.Permission) {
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

func (h *fakeUnit2Harness) countActiveAdmins() int64 {
	var n int64
	for _, u := range h.users {
		if !u.isActive {
			continue
		}
		_, perms := h.userRolesAndPerms(u)
		if slices.Contains(perms, org.PermRBACManage) {
			n++
		}
	}
	return n
}

func (h *fakeUnit2Harness) RecordAuditEvent(_ context.Context, entry httpapi.AuditEntry) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.audits = append(h.audits, entry)
	return nil
}

func (h *fakeUnit2Harness) GetAuthUserByEmail(_ context.Context, email string) (httpapi.AuthUserRecord, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, u := range h.users {
		if strings.EqualFold(u.email, strings.TrimSpace(email)) {
			return httpapi.AuthUserRecord{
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
	return httpapi.AuthUserRecord{}, httpapi.ErrNotFound
}

func (h *fakeUnit2Harness) GetAuthenticatedProfile(_ context.Context, userID string) (httpapi.AuthenticatedProfile, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	u, ok := h.users[userID]
	if !ok {
		return httpapi.AuthenticatedProfile{}, httpapi.ErrNotFound
	}
	dept := h.departments[u.departmentID]
	roles, perms := h.userRolesAndPerms(u)
	return httpapi.AuthenticatedProfile{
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

func (h *fakeUnit2Harness) CreateEmailOTPChallenge(_ context.Context, ch auth.Challenge) error {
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

func (h *fakeUnit2Harness) GetEmailOTPChallengeByToken(_ context.Context, token auth.PreAuthToken) (auth.Challenge, error) {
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
	for _, ch := range h.passkeyChs {
		if bytes.Equal(ch.TokenHash, tokHash) {
			return auth.Challenge{}, auth.ErrInvalidChallengeKind
		}
	}
	return auth.Challenge{}, auth.ErrInvalidChallenge
}

func (h *fakeUnit2Harness) RecordFailedOTPAttempt(_ context.Context, challengeID, actorID string, meta map[string]any) (int, int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch, ok := h.emailChs[challengeID]
	if !ok || ch.ConsumedAt != nil {
		return 0, 0, auth.ErrChallengeConsumed
	}
	ch.Attempts++
	h.emailChs[challengeID] = ch
	h.audits = append(h.audits, httpapi.AuditEntry{
		ActorID:    actorID,
		EventType:  "auth.2fa_failed",
		EntityType: "auth_challenge",
		EntityID:   challengeID,
		Metadata:   meta,
	})
	return ch.Attempts, ch.MaxAttempts, nil
}

func (h *fakeUnit2Harness) SaveRotatedEmailOTPChallenge(_ context.Context, ch auth.Challenge) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	existing, ok := h.emailChs[ch.ID]
	if !ok || existing.ConsumedAt != nil {
		return auth.ErrChallengeConsumed
	}
	h.emailChs[ch.ID] = ch
	return nil
}

func (h *fakeUnit2Harness) CreatePasskeyChallenge(_ context.Context, ch auth.PasskeyChallenge) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, existing := range h.passkeyChs {
		if existing.UserID == ch.UserID && existing.Kind == ch.Kind && existing.ConsumedAt == nil {
			now := h.now
			existing.ConsumedAt = &now
			h.passkeyChs[id] = existing
		}
	}
	h.passkeyChs[ch.ID] = ch
	return nil
}

func (h *fakeUnit2Harness) GetPasskeyChallengeByToken(_ context.Context, token auth.PreAuthToken, wantKind auth.ChallengeKind) (auth.PasskeyChallenge, error) {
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

func (h *fakeUnit2Harness) GetLatestPasskeyChallengeForUser(_ context.Context, userID string, wantKind auth.ChallengeKind) (auth.PasskeyChallenge, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var best *auth.PasskeyChallenge
	for _, ch := range h.passkeyChs {
		if ch.UserID == userID && ch.Kind == wantKind && ch.ConsumedAt == nil {
			cp := ch
			if best == nil || !cp.CreatedAt.Before(best.CreatedAt) {
				best = &cp
			}
		}
	}
	if best == nil {
		return auth.PasskeyChallenge{}, auth.ErrInvalidChallenge
	}
	return *best, nil
}

func (h *fakeUnit2Harness) ConsumeChallengeAndCreateSession(_ context.Context, challengeID string, sess auth.Session, deptID string) (auth.Session, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch, ok := h.emailChs[challengeID]
	if !ok || ch.ConsumedAt != nil {
		return auth.Session{}, auth.ErrChallengeConsumed
	}
	u, ok := h.users[sess.UserID]
	if !ok || !u.isActive {
		return auth.Session{}, auth.ErrUserInactive
	}
	now := h.now
	ch.ConsumedAt = &now
	h.emailChs[challengeID] = ch
	h.sessions[sess.ID] = sess
	h.audits = append(h.audits, httpapi.AuditEntry{
		ActorID:      sess.UserID,
		DepartmentID: deptID,
		EventType:    "auth.login_succeeded",
		EntityType:   "session",
		EntityID:     sess.ID,
	})
	return sess, nil
}

func (h *fakeUnit2Harness) CompletePasskeyLoginAndCreateSession(_ context.Context, challengeID string, res auth.PasskeyLoginResult, sess auth.Session, deptID string) (auth.Session, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch, ok := h.passkeyChs[challengeID]
	if !ok || ch.ConsumedAt != nil {
		return auth.Session{}, auth.ErrChallengeConsumed
	}
	u, ok := h.users[sess.UserID]
	if !ok || !u.isActive {
		return auth.Session{}, auth.ErrUserInactive
	}
	cred, ok := h.passkeys[res.CredentialRowID]
	if !ok {
		return auth.Session{}, auth.ErrPasskeyNotFound
	}
	if err := auth.ValidateSignCount(cred.SignCount, res.NewSignCount); err != nil {
		return auth.Session{}, err
	}
	now := h.now
	ch.ConsumedAt = &now
	h.passkeyChs[challengeID] = ch
	cred.SignCount = res.NewSignCount
	cred.BackupState = res.BackupState
	cred.LastUsedAt = &now
	h.passkeys[cred.ID] = cred
	h.sessions[sess.ID] = sess
	h.audits = append(h.audits, httpapi.AuditEntry{
		ActorID:      sess.UserID,
		DepartmentID: deptID,
		EventType:    "auth.login_succeeded",
		EntityType:   "session",
		EntityID:     sess.ID,
	})
	return sess, nil
}

func (h *fakeUnit2Harness) CompletePasskeyRegistration(_ context.Context, challengeID string, cred auth.PasskeyCredential) (auth.PasskeyCredential, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch, ok := h.passkeyChs[challengeID]
	if !ok || ch.ConsumedAt != nil {
		return auth.PasskeyCredential{}, auth.ErrChallengeConsumed
	}
	for _, existing := range h.passkeys {
		if bytes.Equal(existing.CredentialID, cred.CredentialID) {
			return auth.PasskeyCredential{}, httpapi.ErrDuplicatePasskeyCredential
		}
	}
	now := h.now
	ch.ConsumedAt = &now
	h.passkeyChs[challengeID] = ch
	if cred.ID == "" {
		cred.ID = h.nextUUID()
	}
	cred.CreatedAt = now
	h.passkeys[cred.ID] = cred
	h.audits = append(h.audits, httpapi.AuditEntry{
		ActorID:    cred.UserID,
		EventType:  "security.passkey_registered",
		EntityType: "passkey",
		EntityID:   cred.ID,
	})
	return cred, nil
}

func (h *fakeUnit2Harness) GetSessionByToken(_ context.Context, rawToken string) (auth.Session, bool, error) {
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

func (h *fakeUnit2Harness) TouchSession(_ context.Context, sessionID string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s, ok := h.sessions[sessionID]; ok {
		s.LastSeenAt = h.now
		h.sessions[sessionID] = s
	}
	return nil
}

func (h *fakeUnit2Harness) RevokeSession(_ context.Context, sessionID, actorID string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s, ok := h.sessions[sessionID]; ok && s.RevokedAt == nil {
		now := h.now
		s.RevokedAt = &now
		h.sessions[sessionID] = s
		h.audits = append(h.audits, httpapi.AuditEntry{
			ActorID:    actorID,
			EventType:  "auth.logout",
			EntityType: "session",
			EntityID:   sessionID,
		})
	}
	return nil
}

func (h *fakeUnit2Harness) ChangeUserPassword(_ context.Context, userID, currentSessionID, newPasswordHash string) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	u, ok := h.users[userID]
	if !ok {
		return 0, httpapi.ErrNotFound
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
	h.audits = append(h.audits, httpapi.AuditEntry{
		ActorID:    userID,
		EventType:  "auth.password_changed",
		EntityType: "user",
		EntityID:   userID,
	})
	return revoked, nil
}

func (h *fakeUnit2Harness) UpdateUserPreferences(_ context.Context, userID, locale string) (time.Time, error) {
	if locale != "ja" && locale != "en" {
		return time.Time{}, &auth.ValidationError{Field: "locale", Message: "must be ja or en"}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	u, ok := h.users[userID]
	if !ok {
		return time.Time{}, httpapi.ErrNotFound
	}
	u.locale = locale
	u.updatedAt = h.now
	return u.updatedAt, nil
}

func (h *fakeUnit2Harness) ListPasskeysByUser(_ context.Context, userID string) ([]auth.PasskeyCredential, error) {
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

func (h *fakeUnit2Harness) UpdatePasskeyLabelForUser(_ context.Context, userID, passkeyID, label string) (auth.PasskeyCredential, error) {
	clean, err := auth.ValidatePasskeyLabel(label)
	if err != nil {
		return auth.PasskeyCredential{}, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	c, ok := h.passkeys[passkeyID]
	if !ok || c.UserID != userID {
		return auth.PasskeyCredential{}, auth.ErrPasskeyNotFound
	}
	c.Label = clean
	h.passkeys[passkeyID] = c
	return c, nil
}

func (h *fakeUnit2Harness) DeletePasskeyForUser(_ context.Context, userID, passkeyID string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	c, ok := h.passkeys[passkeyID]
	if !ok || c.UserID != userID {
		return auth.ErrPasskeyNotFound
	}
	delete(h.passkeys, passkeyID)
	return nil
}

func (h *fakeUnit2Harness) AdminResetUserPasskeys(_ context.Context, targetUserID, actorID string) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.users[targetUserID]; !ok {
		return 0, httpapi.ErrNotFound
	}
	n := 0
	for id, c := range h.passkeys {
		if c.UserID == targetUserID {
			delete(h.passkeys, id)
			n++
		}
	}
	h.audits = append(h.audits, httpapi.AuditEntry{
		ActorID:    actorID,
		EventType:  "security.passkeys_reset",
		EntityType: "user",
		EntityID:   targetUserID,
	})
	return n, nil
}

func (h *fakeUnit2Harness) AdminRevokeUserSessions(_ context.Context, targetUserID, actorID string) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.users[targetUserID]; !ok {
		return 0, httpapi.ErrNotFound
	}
	n := 0
	now := h.now
	for id, s := range h.sessions {
		if s.UserID == targetUserID && s.RevokedAt == nil {
			s.RevokedAt = &now
			h.sessions[id] = s
			n++
		}
	}
	h.audits = append(h.audits, httpapi.AuditEntry{
		ActorID:    actorID,
		EventType:  "security.sessions_revoked",
		EntityType: "user",
		EntityID:   targetUserID,
	})
	return n, nil
}

func (h *fakeUnit2Harness) ListActiveDepartments(_ context.Context) ([]httpapi.DepartmentSummaryView, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []httpapi.DepartmentSummaryView
	for _, d := range h.departments {
		if d.IsActive {
			out = append(out, httpapi.DepartmentSummaryView{
				ID:     d.ID,
				Code:   d.Code,
				NameJA: d.NameJA,
				NameEN: d.NameEN,
			})
		}
	}
	return out, nil
}

func (h *fakeUnit2Harness) ListAdminDepartments(_ context.Context) ([]httpapi.AdminDepartmentView, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]httpapi.AdminDepartmentView, 0, len(h.departments))
	for _, d := range h.departments {
		out = append(out, d)
	}
	return out, nil
}

func (h *fakeUnit2Harness) GetAdminDepartment(_ context.Context, departmentID string) (httpapi.AdminDepartmentView, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	d, ok := h.departments[departmentID]
	if !ok {
		return httpapi.AdminDepartmentView{}, httpapi.ErrNotFound
	}
	return d, nil
}

func (h *fakeUnit2Harness) CreateDepartment(_ context.Context, in httpapi.CreateDepartmentParams) (httpapi.AdminDepartmentView, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, existing := range h.departments {
		if existing.Code == in.Code {
			return httpapi.AdminDepartmentView{}, httpapi.ErrDuplicateDepartmentCode
		}
	}
	id := h.nextUUID()
	d := httpapi.AdminDepartmentView{
		ID:                      id,
		Code:                    in.Code,
		NameJA:                  in.NameJA,
		NameEN:                  in.NameEN,
		PrimarySectionChiefID:   in.PrimarySectionChiefID,
		PrimaryDepartmentHeadID: in.PrimaryDepartmentHeadID,
		IsActive:                in.IsActive,
		DepartmentHeads:         []httpapi.UserDirectoryView{},
		CreatedAt:               h.now,
		UpdatedAt:               h.now,
	}
	h.departments[id] = d
	return d, nil
}

func (h *fakeUnit2Harness) UpdateDepartment(_ context.Context, in httpapi.UpdateDepartmentParams) (httpapi.AdminDepartmentView, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	d, ok := h.departments[in.ID]
	if !ok {
		return httpapi.AdminDepartmentView{}, httpapi.ErrNotFound
	}
	d.NameJA = in.NameJA
	d.NameEN = in.NameEN
	d.PrimarySectionChiefID = in.PrimarySectionChiefID
	d.PrimaryDepartmentHeadID = in.PrimaryDepartmentHeadID
	d.IsActive = in.IsActive
	d.UpdatedAt = h.now
	h.departments[in.ID] = d
	return d, nil
}

func (h *fakeUnit2Harness) DeleteDepartment(_ context.Context, departmentID, _ string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.departments[departmentID]; !ok {
		return httpapi.ErrNotFound
	}
	var count int64
	for _, u := range h.users {
		if u.departmentID == departmentID {
			count++
		}
	}
	if err := org.ValidateDeleteDepartment(count); err != nil {
		return err
	}
	delete(h.departments, departmentID)
	return nil
}

func (h *fakeUnit2Harness) ListUserDirectory(_ context.Context) ([]httpapi.UserDirectoryView, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []httpapi.UserDirectoryView
	for _, u := range h.users {
		if u.isActive {
			out = append(out, httpapi.UserDirectoryView{
				ID:            u.id,
				DisplayNameJA: u.displayNameJA,
				DisplayNameEN: u.displayNameEN,
				DepartmentID:  u.departmentID,
				Tier:          u.tier,
			})
		}
	}
	return out, nil
}

func (h *fakeUnit2Harness) toAdminUserView(u *fakeUserState) httpapi.AdminUserView {
	roles, _ := h.userRolesAndPerms(u)
	return httpapi.AdminUserView{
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

func (h *fakeUnit2Harness) ListAdminUsers(_ context.Context, _ httpapi.AdminUserFilter) ([]httpapi.AdminUserView, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]httpapi.AdminUserView, 0, len(h.users))
	for _, u := range h.users {
		out = append(out, h.toAdminUserView(u))
	}
	return out, nil
}

func (h *fakeUnit2Harness) GetAdminUser(_ context.Context, userID string) (httpapi.AdminUserView, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	u, ok := h.users[userID]
	if !ok {
		return httpapi.AdminUserView{}, httpapi.ErrNotFound
	}
	return h.toAdminUserView(u), nil
}

func (h *fakeUnit2Harness) GetUserRef(id string) (org.UserRef, bool) {
	u, ok := h.users[id]
	if !ok {
		return org.UserRef{}, false
	}
	var rep string
	if u.reportsToID != nil {
		rep = *u.reportsToID
	}
	return org.UserRef{
		ID:           u.id,
		DepartmentID: u.departmentID,
		Tier:         u.tier,
		IsActive:     u.isActive,
		ReportsToID:  rep,
	}, true
}

func (h *fakeUnit2Harness) CreateUser(_ context.Context, in httpapi.CreateUserParams) (httpapi.AdminUserView, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.departments[in.DepartmentID]; !ok {
		return httpapi.AdminUserView{}, httpapi.ErrInvalidReference
	}
	for _, existing := range h.users {
		if strings.EqualFold(existing.email, in.Email) {
			return httpapi.AdminUserView{}, httpapi.ErrDuplicateEmail
		}
	}
	id := h.nextUUID()
	var rep string
	if in.ReportsToID != nil {
		rep = *in.ReportsToID
	}
	if err := org.ValidateReportsTo(org.UserRef{
		ID:           id,
		DepartmentID: in.DepartmentID,
		Tier:         in.Tier,
		IsActive:     in.IsActive,
		ReportsToID:  rep,
	}, h); err != nil {
		return httpapi.AdminUserView{}, err
	}
	u := &fakeUserState{
		id:                id,
		email:             in.Email,
		passwordHash:      in.PasswordHash,
		displayNameJA:     in.DisplayNameJA,
		displayNameEN:     in.DisplayNameEN,
		departmentID:      in.DepartmentID,
		tier:              in.Tier,
		reportsToID:       in.ReportsToID,
		isFinanceApprover: in.IsFinanceApprover,
		locale:            in.Locale,
		isActive:          in.IsActive,
		roleIDs:           slices.Clone(in.RoleIDs),
		createdAt:         h.now,
		updatedAt:         h.now,
	}
	h.users[id] = u
	return h.toAdminUserView(u), nil
}

func (h *fakeUnit2Harness) UpdateUser(_ context.Context, in httpapi.UpdateUserParams) (httpapi.AdminUserView, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	u, ok := h.users[in.ID]
	if !ok {
		return httpapi.AdminUserView{}, httpapi.ErrNotFound
	}
	var rep string
	if in.ReportsToID != nil {
		rep = *in.ReportsToID
	}
	if err := org.ValidateReportsTo(org.UserRef{
		ID:           in.ID,
		DepartmentID: in.DepartmentID,
		Tier:         in.Tier,
		IsActive:     in.IsActive,
		ReportsToID:  rep,
	}, h); err != nil {
		return httpapi.AdminUserView{}, err
	}
	if u.isActive && !in.IsActive {
		_, perms := h.userRolesAndPerms(u)
		if err := org.ValidateLastActiveAdmin(h.countActiveAdmins(), slices.Contains(perms, org.PermRBACManage), false); err != nil {
			return httpapi.AdminUserView{}, err
		}
	}
	u.displayNameJA = in.DisplayNameJA
	u.displayNameEN = in.DisplayNameEN
	u.departmentID = in.DepartmentID
	u.tier = in.Tier
	u.reportsToID = in.ReportsToID
	u.isFinanceApprover = in.IsFinanceApprover
	u.isActive = in.IsActive
	u.updatedAt = h.now
	return h.toAdminUserView(u), nil
}

func (h *fakeUnit2Harness) DeactivateUser(_ context.Context, targetUserID, _ string) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	u, ok := h.users[targetUserID]
	if !ok {
		return 0, httpapi.ErrNotFound
	}
	_, perms := h.userRolesAndPerms(u)
	if err := org.ValidateLastActiveAdmin(h.countActiveAdmins(), u.isActive && slices.Contains(perms, org.PermRBACManage), false); err != nil {
		return 0, err
	}
	u.isActive = false
	revoked := 0
	now := h.now
	for id, s := range h.sessions {
		if s.UserID == targetUserID && s.RevokedAt == nil {
			s.RevokedAt = &now
			h.sessions[id] = s
			revoked++
		}
	}
	return revoked, nil
}

func (h *fakeUnit2Harness) ReplaceUserRoles(_ context.Context, targetUserID string, roleIDs []string, _ string) ([]string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	u, ok := h.users[targetUserID]
	if !ok {
		return nil, httpapi.ErrNotFound
	}
	_, oldPerms := h.userRolesAndPerms(u)
	wasAdmin := u.isActive && slices.Contains(oldPerms, org.PermRBACManage)
	remainsAdmin := false
	for _, rid := range roleIDs {
		r, exists := h.roles[rid]
		if !exists {
			return nil, httpapi.ErrInvalidReference
		}
		if u.isActive && slices.Contains(r.Permissions, org.PermRBACManage) {
			remainsAdmin = true
		}
	}
	if err := org.ValidateLastActiveAdmin(h.countActiveAdmins(), wasAdmin, remainsAdmin); err != nil {
		return nil, err
	}
	u.roleIDs = slices.Clone(roleIDs)
	codes, _ := h.userRolesAndPerms(u)
	return codes, nil
}

func (h *fakeUnit2Harness) ListPermissions(_ context.Context) ([]httpapi.PermissionView, error) {
	return slices.Clone(h.permissions), nil
}

func (h *fakeUnit2Harness) ListRoles(_ context.Context) ([]httpapi.RoleView, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]httpapi.RoleView, 0, len(h.roles))
	for _, r := range h.roles {
		out = append(out, r)
	}
	return out, nil
}

func (h *fakeUnit2Harness) GetRole(_ context.Context, roleID string) (httpapi.RoleView, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r, ok := h.roles[roleID]
	if !ok {
		return httpapi.RoleView{}, httpapi.ErrNotFound
	}
	return r, nil
}

func (h *fakeUnit2Harness) CreateRole(_ context.Context, in httpapi.CreateRoleParams) (httpapi.RoleView, error) {
	if err := org.ValidatePermissions(in.Permissions); err != nil {
		return httpapi.RoleView{}, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, existing := range h.roles {
		if existing.Code == in.Code {
			return httpapi.RoleView{}, httpapi.ErrDuplicateRoleCode
		}
	}
	id := h.nextUUID()
	r := httpapi.RoleView{
		ID:            id,
		Code:          in.Code,
		NameJA:        in.NameJA,
		NameEN:        in.NameEN,
		DescriptionJA: in.DescriptionJA,
		DescriptionEN: in.DescriptionEN,
		IsSystem:      false,
		Permissions:   slices.Clone(in.Permissions),
		CreatedAt:     h.now,
		UpdatedAt:     h.now,
	}
	h.roles[id] = r
	return r, nil
}

func (h *fakeUnit2Harness) UpdateRole(_ context.Context, in httpapi.UpdateRoleParams) (httpapi.RoleView, error) {
	if err := org.ValidatePermissions(in.Permissions); err != nil {
		return httpapi.RoleView{}, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	r, ok := h.roles[in.ID]
	if !ok {
		return httpapi.RoleView{}, httpapi.ErrNotFound
	}
	r.NameJA = in.NameJA
	r.NameEN = in.NameEN
	r.DescriptionJA = in.DescriptionJA
	r.DescriptionEN = in.DescriptionEN
	r.Permissions = slices.Clone(in.Permissions)
	r.UpdatedAt = h.now
	h.roles[in.ID] = r
	return r, nil
}

func (h *fakeUnit2Harness) DeleteRole(_ context.Context, roleID, _ string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	r, ok := h.roles[roleID]
	if !ok {
		return httpapi.ErrNotFound
	}
	var assigned int64
	for _, u := range h.users {
		if slices.Contains(u.roleIDs, roleID) {
			assigned++
		}
	}
	if err := org.ValidateDeleteRole(org.Role{ID: r.ID, Code: r.Code, IsSystem: r.IsSystem}, assigned); err != nil {
		return err
	}
	delete(h.roles, roleID)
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

func TestAuthFlow_HappyPathLoginEmailOTPMePreferencesAndLogout(t *testing.T) {
	t.Parallel()
	h, mailer, srv := newFakeUnit2Harness(t)

	sessCk, csrfTok := loginViaEmailOTP(t, srv, mailer, "alice@ringi.local", "CorrectHorseBatteryStaple!1")

	// Verify /auth/me payload matches AuthMeResponse contract without secret fields.
	meRec := srv.do(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{sessCk}, nil)
	if strings.Contains(meRec.Body.String(), "password_hash") || strings.Contains(meRec.Body.String(), "token_hash") {
		t.Fatalf("/auth/me leaked secret fields: %s", meRec.Body.String())
	}
	for _, ck := range meRec.Result().Cookies() {
		if strings.Contains(strings.ToLower(ck.Name), "csrf") {
			t.Fatalf("CSRF token must not be exposed in a cookie: %+v", ck)
		}
	}

	// Update locale preference with valid CSRF header.
	prefRec := srv.do(t, http.MethodPut, "/api/v1/auth/me/preferences", map[string]string{
		"locale": "en",
	}, []*http.Cookie{sessCk}, map[string]string{httpapi.CSRFHeaderName: csrfTok})
	if prefRec.Code != http.StatusOK {
		t.Fatalf("PUT /auth/me/preferences = %d, body=%s", prefRec.Code, prefRec.Body.String())
	}

	// Logout revokes session and clears session cookie.
	logoutRec := srv.do(t, http.MethodDelete, "/api/v1/auth/session", nil, []*http.Cookie{sessCk}, map[string]string{
		httpapi.CSRFHeaderName: csrfTok,
	})
	if logoutRec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /auth/session = %d, body=%s", logoutRec.Code, logoutRec.Body.String())
	}
	cleared := findCookie(logoutRec.Result().Cookies(), httpapi.SessionCookieName)
	if cleared == nil || cleared.MaxAge >= 0 {
		t.Fatalf("expected cleared %s cookie with MaxAge<0, got %+v", httpapi.SessionCookieName, cleared)
	}

	// Reusing the revoked session cookie returns 401.
	afterLogout := srv.do(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{sessCk}, nil)
	if afterLogout.Code != http.StatusUnauthorized {
		t.Fatalf("GET /auth/me after logout = %d, want 401", afterLogout.Code)
	}

	// Audit events recorded for challenge issuance, login success, and logout.
	events := h.auditTypes()
	for _, wantEv := range []string{"auth.challenge_issued", "auth.login_succeeded", "auth.logout"} {
		if !slices.Contains(events, wantEv) {
			t.Fatalf("audit events %v missing %q", events, wantEv)
		}
	}
}

func TestPreAuthIsolation_NonEnumerationAndOTPLockout(t *testing.T) {
	t.Parallel()
	h, _, srv := newFakeUnit2Harness(t)

	// 1. Account non-enumeration: unknown email, inactive account, and wrong password return identical 401 error body.
	var bodies []string
	for _, attempt := range []struct {
		email    string
		password string
	}{
		{"nobody@ringi.local", "CorrectHorseBatteryStaple!1"},
		{"inactive@ringi.local", "CorrectHorseBatteryStaple!1"},
		{"alice@ringi.local", "WrongPasswordAttempt!1"},
	} {
		rec := srv.do(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email":    attempt.email,
			"password": attempt.password,
		}, nil, nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("login(%s) status = %d, want 401", attempt.email, rec.Code)
		}
		bodies = append(bodies, strings.TrimSpace(rec.Body.String()))
	}
	if bodies[0] != bodies[1] || bodies[1] != bodies[2] {
		t.Fatalf("login failure responses differ (account enumeration leak): %q vs %q vs %q", bodies[0], bodies[1], bodies[2])
	}

	// 2. Valid password login yields ONLY ringi_2fa_pending — rejected on every protected route even if stuffed into ringi_session.
	loginRec := srv.do(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "admin@ringi.local",
		"password": "CorrectHorseBatteryStaple!1",
	}, nil, nil)
	preCk := findCookie(loginRec.Result().Cookies(), httpapi.PreAuthCookieName)
	if preCk == nil {
		t.Fatal("expected pre-auth cookie")
	}
	spoofedSessionCk := &http.Cookie{Name: httpapi.SessionCookieName, Value: preCk.Value}

	for _, target := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/auth/me"},
		{http.MethodGet, "/api/v1/departments"},
		{http.MethodGet, "/api/v1/admin/users"},
		{http.MethodGet, "/api/v1/admin/rbac/roles"},
	} {
		rec1 := srv.do(t, target.method, target.path, nil, []*http.Cookie{preCk}, nil)
		if rec1.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s with preAuthCookie = %d, want 401", target.method, target.path, rec1.Code)
		}
		rec2 := srv.do(t, target.method, target.path, nil, []*http.Cookie{spoofedSessionCk}, nil)
		if rec2.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s with preAuth token in ringi_session = %d, want 401", target.method, target.path, rec2.Code)
		}
	}

	// 3. Resend inside 60s cooldown returns 429 Too Many Requests.
	resendEarly := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/email/resend", nil, []*http.Cookie{preCk}, nil)
	if resendEarly.Code != http.StatusTooManyRequests {
		t.Fatalf("POST /auth/2fa/email/resend inside cooldown = %d, want 429; body=%s", resendEarly.Code, resendEarly.Body.String())
	}

	// 4. Malformed OTP returns 422; 5 wrong 6-digit attempts trigger 429 lockout and emit auth.2fa_failed.
	badFmt := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{"code": "12ab"}, []*http.Cookie{preCk}, nil)
	if badFmt.Code != http.StatusUnprocessableEntity {
		t.Fatalf("malformed OTP status = %d, want 422", badFmt.Code)
	}

	for i := 1; i <= 4; i++ {
		rec := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{"code": "000000"}, []*http.Cookie{preCk}, nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("wrong OTP attempt %d = %d, want 401", i, rec.Code)
		}
	}
	lockRec := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{"code": "000000"}, []*http.Cookie{preCk}, nil)
	if lockRec.Code != http.StatusTooManyRequests {
		t.Fatalf("5th wrong OTP attempt = %d, want 429 lockout; body=%s", lockRec.Code, lockRec.Body.String())
	}
	if !slices.Contains(h.auditTypes(), "auth.2fa_failed") {
		t.Fatalf("expected auth.2fa_failed in audit events: %v", h.auditTypes())
	}
}

func TestCSRFMiddleware_Enforces403OnMutatingRoutesAndExemptsSafeMethods(t *testing.T) {
	t.Parallel()
	_, mailer, srv := newFakeUnit2Harness(t)

	adminSessCk, adminCSRF := loginViaEmailOTP(t, srv, mailer, "admin@ringi.local", "CorrectHorseBatteryStaple!1")
	_, aliceCSRF := loginViaEmailOTP(t, srv, mailer, "alice@ringi.local", "CorrectHorseBatteryStaple!1")

	// Safe GETs succeed without X-CSRF-Token.
	for _, path := range []string{"/api/v1/auth/me", "/api/v1/departments", "/api/v1/admin/users"} {
		rec := srv.do(t, http.MethodGet, path, nil, []*http.Cookie{adminSessCk}, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s without CSRF = %d, want 200", path, rec.Code)
		}
	}

	// Mutating verbs fail with 403 when X-CSRF-Token is missing, bogus, or borrowed from another user's session.
	mutations := []struct {
		name   string
		method string
		path   string
		body   any
	}{
		{
			name:   "POST create department",
			method: http.MethodPost,
			path:   "/api/v1/admin/departments",
			body:   map[string]any{"code": "product", "name_ja": "プロダクト部", "name_en": "Product"},
		},
		{
			name:   "PUT preferences",
			method: http.MethodPut,
			path:   "/api/v1/auth/me/preferences",
			body:   map[string]any{"locale": "en"},
		},
		{
			name:   "DELETE logout",
			method: http.MethodDelete,
			path:   "/api/v1/auth/session",
			body:   nil,
		},
	}

	for _, m := range mutations {
		for _, tokCase := range []struct {
			label   string
			headers map[string]string
		}{
			{"missing header", nil},
			{"wrong token", map[string]string{httpapi.CSRFHeaderName: "forged-csrf-token"}},
			{"another user's CSRF token", map[string]string{httpapi.CSRFHeaderName: aliceCSRF}},
		} {
			t.Run(m.name+"_"+tokCase.label, func(t *testing.T) {
				rec := srv.do(t, m.method, m.path, m.body, []*http.Cookie{adminSessCk}, tokCase.headers)
				if rec.Code != http.StatusForbidden {
					t.Fatalf("%s %s (%s) = %d, want 403; body=%s", m.method, m.path, tokCase.label, rec.Code, rec.Body.String())
				}
			})
		}
	}

	// Matching session CSRF token succeeds.
	okRec := srv.do(t, http.MethodPost, "/api/v1/admin/departments", map[string]any{
		"code":    "product",
		"name_ja": "プロダクト部",
		"name_en": "Product",
	}, []*http.Cookie{adminSessCk}, map[string]string{httpapi.CSRFHeaderName: adminCSRF})
	if okRec.Code != http.StatusCreated {
		t.Fatalf("POST /api/v1/admin/departments with valid CSRF = %d, want 201; body=%s", okRec.Code, okRec.Body.String())
	}
}

func TestPasskeyHandlers_RegistrationLoginAndCrossUserIDOR404(t *testing.T) {
	t.Parallel()
	_, mailer, srv := newFakeUnit2Harness(t)

	aliceSess, aliceCSRF := loginViaEmailOTP(t, srv, mailer, "alice@ringi.local", "CorrectHorseBatteryStaple!1")
	bobSess, bobCSRF := loginViaEmailOTP(t, srv, mailer, "admin@ringi.local", "CorrectHorseBatteryStaple!1")

	// 1. Alice registers a WebAuthn Passkey via /auth/me/passkeys/begin -> /finish.
	beginRegRec := srv.do(t, http.MethodPost, "/api/v1/auth/me/passkeys/begin", nil, []*http.Cookie{aliceSess}, map[string]string{
		httpapi.CSRFHeaderName: aliceCSRF,
	})
	if beginRegRec.Code != http.StatusOK {
		t.Fatalf("POST /auth/me/passkeys/begin = %d, body=%s", beginRegRec.Code, beginRegRec.Body.String())
	}
	regCk := findCookie(beginRegRec.Result().Cookies(), httpapi.PasskeyRegCookieName)
	regChallenge := extractWebAuthnChallenge(t, beginRegRec.Body.Bytes())

	vAuth := newHTTPTestVirtualAuth(t)
	attMap := vAuth.attestationMap(t, regChallenge, "localhost", "http://localhost:8080", 1)

	regCookies := []*http.Cookie{aliceSess}
	if regCk != nil {
		regCookies = append(regCookies, regCk)
	}
	finishRegRec := srv.do(t, http.MethodPost, "/api/v1/auth/me/passkeys/finish", map[string]any{
		"label":      "Alice MacBook Touch ID",
		"credential": attMap,
	}, regCookies, map[string]string{httpapi.CSRFHeaderName: aliceCSRF})
	if finishRegRec.Code != http.StatusCreated {
		t.Fatalf("POST /auth/me/passkeys/finish = %d, want 201; body=%s", finishRegRec.Code, finishRegRec.Body.String())
	}

	var createdPasskey struct {
		ID    string `json:"id"`
		Label string `json:"label"`
	}
	if err := json.Unmarshal(finishRegRec.Body.Bytes(), &createdPasskey); err != nil {
		t.Fatalf("unmarshal PasskeyItem: %v", err)
	}
	if strings.Contains(finishRegRec.Body.String(), "public_key") {
		t.Fatalf("PasskeyItem leaked public_key: %s", finishRegRec.Body.String())
	}

	// 2. Cross-user IDOR: Bob trying to rename or delete Alice's passkey gets 404 Not Found (never 403).
	idorPut := srv.do(t, http.MethodPut, "/api/v1/auth/me/passkeys/"+createdPasskey.ID, map[string]string{
		"label": "Hijacked by Bob",
	}, []*http.Cookie{bobSess}, map[string]string{httpapi.CSRFHeaderName: bobCSRF})
	if idorPut.Code != http.StatusNotFound {
		t.Fatalf("cross-user PUT /auth/me/passkeys/{id} = %d, want 404; body=%s", idorPut.Code, idorPut.Body.String())
	}

	idorDel := srv.do(t, http.MethodDelete, "/api/v1/auth/me/passkeys/"+createdPasskey.ID, nil, []*http.Cookie{bobSess}, map[string]string{
		httpapi.CSRFHeaderName: bobCSRF,
	})
	if idorDel.Code != http.StatusNotFound {
		t.Fatalf("cross-user DELETE /auth/me/passkeys/{id} = %d, want 404; body=%s", idorDel.Code, idorDel.Body.String())
	}

	// 3. Alice performs two-stage Login -> Passkey 2FA assertion (/auth/2fa/passkey/begin -> /finish).
	loginRec := srv.do(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "alice@ringi.local",
		"password": "CorrectHorseBatteryStaple!1",
	}, nil, nil)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("POST /auth/login = %d", loginRec.Code)
	}
	var loginChallenge struct {
		AvailableMethods []string `json:"available_methods"`
	}
	if err := json.Unmarshal(loginRec.Body.Bytes(), &loginChallenge); err != nil {
		t.Fatalf("unmarshal loginChallenge: %v", err)
	}
	if !slices.Contains(loginChallenge.AvailableMethods, "passkey") || !slices.Contains(loginChallenge.AvailableMethods, "email_otp") {
		t.Fatalf("available_methods = %v, want both passkey and email_otp", loginChallenge.AvailableMethods)
	}
	preCk := findCookie(loginRec.Result().Cookies(), httpapi.PreAuthCookieName)

	beginLoginRec := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/passkey/begin", nil, []*http.Cookie{preCk}, nil)
	if beginLoginRec.Code != http.StatusOK {
		t.Fatalf("POST /auth/2fa/passkey/begin = %d, body=%s", beginLoginRec.Code, beginLoginRec.Body.String())
	}
	pk2FACk := findCookie(beginLoginRec.Result().Cookies(), httpapi.Passkey2FACookieName)
	loginChB64 := extractWebAuthnChallenge(t, beginLoginRec.Body.Bytes())
	assertionMap := vAuth.assertionMap(t, loginChB64, "localhost", "http://localhost:8080", 2)

	finishCookies := []*http.Cookie{preCk}
	if pk2FACk != nil {
		finishCookies = append(finishCookies, pk2FACk)
	}
	finishLoginRec := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/passkey/finish", map[string]any{
		"credential": assertionMap,
	}, finishCookies, nil)
	if finishLoginRec.Code != http.StatusOK {
		t.Fatalf("POST /auth/2fa/passkey/finish = %d, body=%s", finishLoginRec.Code, finishLoginRec.Body.String())
	}
	if !strings.Contains(finishLoginRec.Body.String(), `"auth_method":"passkey"`) {
		t.Fatalf("expected auth_method=passkey, got %s", finishLoginRec.Body.String())
	}
	if findCookie(finishLoginRec.Result().Cookies(), httpapi.SessionCookieName) == nil {
		t.Fatal("expected ringi_session cookie after passkey 2FA")
	}
}

func TestRBACGuardsAndOrgErrorMapping(t *testing.T) {
	t.Parallel()
	_, mailer, srv := newFakeUnit2Harness(t)

	aliceSess, aliceCSRF := loginViaEmailOTP(t, srv, mailer, "alice@ringi.local", "CorrectHorseBatteryStaple!1")
	opSess, opCSRF := loginViaEmailOTP(t, srv, mailer, "operator@ringi.local", "CorrectHorseBatteryStaple!1")
	adminSess, adminCSRF := loginViaEmailOTP(t, srv, mailer, "admin@ringi.local", "CorrectHorseBatteryStaple!1")

	// 1. Applicant can view active departments and user directory (200), but gets 403 on all admin routes.
	for _, openPath := range []string{"/api/v1/departments", "/api/v1/users/directory"} {
		rec := srv.do(t, http.MethodGet, openPath, nil, []*http.Cookie{aliceSess}, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("applicant GET %s = %d, want 200", openPath, rec.Code)
		}
	}
	for _, denied := range []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/api/v1/admin/departments", nil},
		{http.MethodPost, "/api/v1/admin/departments", map[string]any{"code": "x", "name_ja": "X", "name_en": "X"}},
		{http.MethodGet, "/api/v1/admin/users", nil},
		{http.MethodGet, "/api/v1/admin/rbac/permissions", nil},
		{http.MethodGet, "/api/v1/admin/rbac/roles", nil},
	} {
		rec := srv.do(t, denied.method, denied.path, denied.body, []*http.Cookie{aliceSess}, map[string]string{
			httpapi.CSRFHeaderName: aliceCSRF,
		})
		if rec.Code != http.StatusForbidden {
			t.Fatalf("applicant %s %s = %d, want 403", denied.method, denied.path, rec.Code)
		}
	}

	// 2. Granular RBAC separation: user_operator (users:manage ONLY) can GET /admin/users (200),
	// but gets 403 on PUT /admin/users/{id}/roles (rbac:manage) and DELETE /admin/users/{id}/passkeys (users:manage_2fa).
	usersRec := srv.do(t, http.MethodGet, "/api/v1/admin/users", nil, []*http.Cookie{opSess}, nil)
	if usersRec.Code != http.StatusOK {
		t.Fatalf("user_operator GET /admin/users = %d, want 200", usersRec.Code)
	}
	var usersList struct {
		Users []httpapi.AdminUserView `json:"users"`
	}
	if err := json.Unmarshal(usersRec.Body.Bytes(), &usersList); err != nil {
		t.Fatalf("unmarshal usersList: %v", err)
	}
	var adminUserID, deptID string
	for _, u := range usersList.Users {
		if u.Email == "admin@ringi.local" {
			adminUserID = u.ID
			deptID = u.DepartmentID
		}
	}

	rolePutDenied := srv.do(t, http.MethodPut, "/api/v1/admin/users/"+adminUserID+"/roles", map[string]any{
		"role_ids": []string{},
	}, []*http.Cookie{opSess}, map[string]string{httpapi.CSRFHeaderName: opCSRF})
	if rolePutDenied.Code != http.StatusForbidden {
		t.Fatalf("user_operator PUT /admin/users/{id}/roles = %d, want 403", rolePutDenied.Code)
	}

	pkResetDenied := srv.do(t, http.MethodDelete, "/api/v1/admin/users/"+adminUserID+"/passkeys", nil, []*http.Cookie{opSess}, map[string]string{
		httpapi.CSRFHeaderName: opCSRF,
	})
	if pkResetDenied.Code != http.StatusForbidden {
		t.Fatalf("user_operator DELETE /admin/users/{id}/passkeys = %d, want 403", pkResetDenied.Code)
	}

	// 3. Domain conflicts map to 409 (last active admin deactivation, department in use, duplicate email, system role delete).
	lastAdminDel := srv.do(t, http.MethodDelete, "/api/v1/admin/users/"+adminUserID, nil, []*http.Cookie{adminSess}, map[string]string{
		httpapi.CSRFHeaderName: adminCSRF,
	})
	if lastAdminDel.Code != http.StatusConflict {
		t.Fatalf("DELETE last active admin = %d, want 409; body=%s", lastAdminDel.Code, lastAdminDel.Body.String())
	}

	deptInUseDel := srv.do(t, http.MethodDelete, "/api/v1/admin/departments/"+deptID, nil, []*http.Cookie{adminSess}, map[string]string{
		httpapi.CSRFHeaderName: adminCSRF,
	})
	if deptInUseDel.Code != http.StatusConflict {
		t.Fatalf("DELETE department in use = %d, want 409; body=%s", deptInUseDel.Code, deptInUseDel.Body.String())
	}

	dupEmailCreate := srv.do(t, http.MethodPost, "/api/v1/admin/users", map[string]any{
		"email":           "alice@ringi.local",
		"password":        "AnotherValidPassword!123",
		"display_name_ja": "重複",
		"display_name_en": "Dup",
		"department_id":   deptID,
		"department_tier": "employee",
	}, []*http.Cookie{adminSess}, map[string]string{httpapi.CSRFHeaderName: adminCSRF})
	if dupEmailCreate.Code != http.StatusConflict {
		t.Fatalf("POST duplicate email = %d, want 409; body=%s", dupEmailCreate.Code, dupEmailCreate.Body.String())
	}

	rolesRec := srv.do(t, http.MethodGet, "/api/v1/admin/rbac/roles", nil, []*http.Cookie{adminSess}, nil)
	var rolesList struct {
		Roles []httpapi.RoleView `json:"roles"`
	}
	if err := json.Unmarshal(rolesRec.Body.Bytes(), &rolesList); err != nil {
		t.Fatalf("unmarshal rolesList: %v", err)
	}
	var sysRoleID string
	for _, r := range rolesList.Roles {
		if r.IsSystem {
			sysRoleID = r.ID
			break
		}
	}
	sysRoleDel := srv.do(t, http.MethodDelete, "/api/v1/admin/rbac/roles/"+sysRoleID, nil, []*http.Cookie{adminSess}, map[string]string{
		httpapi.CSRFHeaderName: adminCSRF,
	})
	if sysRoleDel.Code != http.StatusConflict {
		t.Fatalf("DELETE system role = %d, want 409; body=%s", sysRoleDel.Code, sysRoleDel.Body.String())
	}

	// 4. Hierarchy validation errors map to 422 (cross-department reports_to_id).
	otherDeptRec := srv.do(t, http.MethodPost, "/api/v1/admin/departments", map[string]any{
		"code":    "cs",
		"name_ja": "CS部",
		"name_en": "Customer Service",
	}, []*http.Cookie{adminSess}, map[string]string{httpapi.CSRFHeaderName: adminCSRF})
	var otherDept httpapi.AdminDepartmentView
	if err := json.Unmarshal(otherDeptRec.Body.Bytes(), &otherDept); err != nil {
		t.Fatalf("unmarshal otherDept: %v", err)
	}

	crossMgrRec := srv.do(t, http.MethodPost, "/api/v1/admin/users", map[string]any{
		"email":           "cs-emp@ringi.local",
		"password":        "ValidPasswordForCS!123",
		"display_name_ja": "CS社員",
		"display_name_en": "CS Emp",
		"department_id":   otherDept.ID,
		"department_tier": "employee",
		"reports_to_id":   adminUserID, // admin belongs to sales!
	}, []*http.Cookie{adminSess}, map[string]string{httpapi.CSRFHeaderName: adminCSRF})
	if crossMgrRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("POST user with cross-dept manager = %d, want 422; body=%s", crossMgrRec.Code, crossMgrRec.Body.String())
	}

	// Verify standard ErrorResponse JSON structure (no raw Go type/SQL leaks).
	var errResp struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(crossMgrRec.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("unmarshal 422 ErrorResponse: %v", err)
	}
	if diff := cmp.Diff("validation_error", errResp.Error.Code); diff != "" {
		t.Fatalf("error.code mismatch (-want +got):\n%s", diff)
	}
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

func TestPasswordChangeOTPResendSecureCookiesAndPasskeyFallback(t *testing.T) {
	t.Parallel()
	h, mailer, srv := newFakeUnit2Harness(t)

	// 1. Two concurrent sessions for Alice; changing password revokes the other session while keeping the acting session alive.
	sess1, csrf1 := loginViaEmailOTP(t, srv, mailer, "alice@ringi.local", "CorrectHorseBatteryStaple!1")
	sess2, _ := loginViaEmailOTP(t, srv, mailer, "alice@ringi.local", "CorrectHorseBatteryStaple!1")

	badPwRec := srv.do(t, http.MethodPut, "/api/v1/auth/me/password", map[string]string{
		"current_password": "WrongCurrentPassword!1",
		"new_password":     "BrandNewValidPassphrase!2",
	}, []*http.Cookie{sess1}, map[string]string{httpapi.CSRFHeaderName: csrf1})
	if badPwRec.Code != http.StatusUnauthorized {
		t.Fatalf("PUT /auth/me/password with wrong current_password = %d, want 401", badPwRec.Code)
	}

	okPwRec := srv.do(t, http.MethodPut, "/api/v1/auth/me/password", map[string]string{
		"current_password": "CorrectHorseBatteryStaple!1",
		"new_password":     "BrandNewValidPassphrase!2",
	}, []*http.Cookie{sess1}, map[string]string{httpapi.CSRFHeaderName: csrf1})
	if okPwRec.Code != http.StatusNoContent {
		t.Fatalf("PUT /auth/me/password = %d, want 204; body=%s", okPwRec.Code, okPwRec.Body.String())
	}

	if srv.do(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{sess1}, nil).Code != http.StatusOK {
		t.Fatal("expected acting session sess1 to remain valid after password change")
	}
	if srv.do(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{sess2}, nil).Code != http.StatusUnauthorized {
		t.Fatal("expected other session sess2 to be revoked after password change")
	}

	// 2. Register a passkey on sess1, then test OTP resend after 61s cooldown AND Email OTP fallback after /auth/2fa/passkey/begin.
	beginReg := srv.do(t, http.MethodPost, "/api/v1/auth/me/passkeys/begin", nil, []*http.Cookie{sess1}, map[string]string{httpapi.CSRFHeaderName: csrf1})
	vAuth := newHTTPTestVirtualAuth(t)
	att := vAuth.attestationMap(t, extractWebAuthnChallenge(t, beginReg.Body.Bytes()), "localhost", "http://localhost:8080", 1)
	regCk := findCookie(beginReg.Result().Cookies(), httpapi.PasskeyRegCookieName)
	finishReg := srv.do(t, http.MethodPost, "/api/v1/auth/me/passkeys/finish", map[string]any{
		"label": "Key", "credential": att,
	}, []*http.Cookie{sess1, regCk}, map[string]string{httpapi.CSRFHeaderName: csrf1})
	if finishReg.Code != http.StatusCreated {
		t.Fatalf("passkey setup = %d", finishReg.Code)
	}

	// Login over HTTPS (X-Forwarded-Proto: https) sets Secure=true on cookies.
	httpsLogin := srv.do(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "alice@ringi.local",
		"password": "BrandNewValidPassphrase!2",
	}, nil, map[string]string{"X-Forwarded-Proto": "https"})
	if httpsLogin.Code != http.StatusOK {
		t.Fatalf("login with new password = %d", httpsLogin.Code)
	}
	preCk := findCookie(httpsLogin.Result().Cookies(), httpapi.PreAuthCookieName)
	if preCk == nil || !preCk.Secure {
		t.Fatalf("expected Secure=true on preAuthCookie over X-Forwarded-Proto=https, got %+v", preCk)
	}

	// Begin passkey login, then simulate user cancelling WebAuthn prompt and falling back to Email OTP resend + verify (US-01 AC #3).
	pkBegin := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/passkey/begin", nil, []*http.Cookie{preCk}, nil)
	if pkBegin.Code != http.StatusOK {
		t.Fatalf("POST /auth/2fa/passkey/begin = %d", pkBegin.Code)
	}

	h.advance(61 * time.Second)
	resendRec := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/email/resend", nil, []*http.Cookie{preCk}, nil)
	if resendRec.Code != http.StatusOK {
		t.Fatalf("POST /auth/2fa/email/resend after 61s = %d, body=%s", resendRec.Code, resendRec.Body.String())
	}

	rotatedOTP := mailer.lastCode(t)
	fallbackVerify := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{
		"code": rotatedOTP,
	}, []*http.Cookie{preCk}, nil)
	if fallbackVerify.Code != http.StatusOK {
		t.Fatalf("Email OTP fallback after passkey/begin = %d, body=%s", fallbackVerify.Code, fallbackVerify.Body.String())
	}
}

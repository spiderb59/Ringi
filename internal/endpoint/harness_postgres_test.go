package endpoint_test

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
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/catalog"
	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store"
	"github.com/spiderb59/ringi/internal/testgen"
)

const (
	testRPID     = "localhost"
	testRPOrigin = "http://localhost:8090"
)

type adjustableClock struct {
	mu  sync.Mutex
	now time.Time
}

func newAdjustableClock(initial time.Time) *adjustableClock {
	return &adjustableClock{now: initial}
}

func (c *adjustableClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *adjustableClock) Advance(d time.Duration) time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
	return c.now
}

type capturingOTPMailer struct {
	mu       sync.Mutex
	messages []auth.EmailOTPMessage
}

func (m *capturingOTPMailer) SendEmailOTP(_ context.Context, msg auth.EmailOTPMessage) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, msg)
	return nil
}

func (m *capturingOTPMailer) lastCodeFor(t *testing.T, email string) string {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := len(m.messages) - 1; i >= 0; i-- {
		if m.messages[i].ToEmail == email {
			return m.messages[i].Code
		}
	}
	t.Fatalf("no email OTP captured for %s", email)
	return ""
}

type endpointStack struct {
	pool      *pgxpool.Pool
	store     *store.Store
	orgStore  *store.OrgStore
	authStore *store.AuthStore
	orgSvc    *org.Service
	authSvc   *auth.Service
	coord     *store.TestdataCoordinator
	mailer    *capturingOTPMailer
	clock     *adjustableClock
	server    http.Handler
}

func newEndpointStack(t *testing.T) *endpointStack {
	t.Helper()
	pool := openIsolatedTestDB(t)
	ctx := t.Context()

	st := store.New(pool, "0.2.0-qa")
	orgStore := store.NewOrgStore(st)
	if err := orgStore.SeedRBAC(ctx); err != nil {
		t.Fatalf("SeedRBAC: %v", err)
	}

	clock := newAdjustableClock(time.Now().UTC().Truncate(time.Microsecond))
	authStore := store.NewAuthStore(st, clock.Now)

	passkeySvc, err := auth.NewPasskeyService(auth.PasskeyConfig{
		RPID:          testRPID,
		RPDisplayName: "Ringi",
		RPOrigins:     []string{testRPOrigin},
		Clock:         clock.Now,
	})
	if err != nil {
		t.Fatalf("NewPasskeyService: %v", err)
	}

	mailer := &capturingOTPMailer{}
	authSvc, err := auth.NewService(auth.ServiceConfig{
		Audit:             authStore,
		LoginUsers:        authStore,
		OTPChallenges:     authStore,
		OTPAttempts:       authStore,
		PasskeyChallenges: authStore,
		PasskeyReader:     authStore,
		PasskeyCommitter:  authStore,
		Sessions:          authStore,
		SessionIssuer:     authStore,
		Accounts:          authStore,
		Throttles:         authStore,
		Mailer:            mailer,
		Passkeys:          passkeySvc,
		Clock:             clock.Now,
		CSRFSecret:        []byte("endpoint-test-csrf-hmac-secret-32b"),
	})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	orgSvc := org.NewService(org.PasswordHasherFunc(auth.HashPassword), orgStore, orgStore).
		WithAuthorization(orgStore, orgStore)
	catalogStore := store.NewCatalogStore(pool)
	catalogSvc, err := catalog.NewService(catalogStore, uuid.NewString)
	if err != nil {
		t.Fatalf("catalog.NewService: %v", err)
	}
	workflowStore := store.NewWorkflowStore(pool, catalogStore).WithClock(clock.Now)
	notifyStore := store.NewNotifyStore(pool)
	opsAuditStore := store.NewOpsAuditStore(pool, notifyStore)

	reg := testgen.NewRegistry()
	eng := testgen.NewEngine(reg, clock.Now)
	coord := store.NewTestdataCoordinator(st, eng)

	workerCtx, cancelWorker := context.WithCancel(ctx)
	w := testgen.NewWorker(coord, 25*time.Millisecond)
	coord.SetNotifier(w.Notify)
	workerDone := w.Start(workerCtx)
	t.Cleanup(func() {
		cancelWorker()
		<-workerDone
	})

	handlerDeps := httpapi.HandlerDeps{
		Login:          authSvc,
		OTP:            authSvc,
		PasskeyLogin:   authSvc,
		PasskeyReg:     authSvc,
		Account:        authSvc,
		Sessions:       authStore,
		Preferences:    authStore,
		PasskeyList:    authStore,
		PasskeyManage:  authStore,
		UserSecurity:   authStore,
		UserProvision:  orgSvc,
		UserRoles:      orgSvc,
		AdminAuth:      orgSvc,
		ActiveDepts:    orgStore,
		AdminDeptRead:  orgStore,
		AdminDeptWrite: orgStore,
		UserDirectory:  orgStore,
		AdminUserRead:  orgStore,
		AdminUserWrite: orgStore,
		Permissions:    orgStore,
		AdminRoleRead:  orgStore,
		AdminRoleWrite: orgStore,
		TierLabels:     orgStore,
		Catalog:        catalogSvc,
		Workflow:       workflowStore,
		Notify:         notifyStore,
		OpsAudit:       opsAuditStore,
	}
	if err := handlerDeps.Validate(); err != nil {
		t.Fatalf("handlerDeps.Validate(): %v", err)
	}

	spaFS := fstest.MapFS{"index.html": {Data: []byte("<html>Ringi</html>")}}
	srv := httpapi.NewServer(st, spaFS, httpapi.Config{
		Environment:     "qa",
		Version:         "0.2.0-qa",
		TestdataEnabled: true,
		DevTools:        coord,
		SessionVerifier: authSvc,
		Handler:         httpapi.NewHandler(handlerDeps),
	})

	return &endpointStack{
		pool:      pool,
		store:     st,
		orgStore:  orgStore,
		authStore: authStore,
		orgSvc:    orgSvc,
		authSvc:   authSvc,
		coord:     coord,
		mailer:    mailer,
		clock:     clock,
		server:    srv,
	}
}

func (s *endpointStack) doJSON(
	t *testing.T,
	method, path string,
	body any,
	cookies []*http.Cookie,
	headers map[string]string,
) *httptest.ResponseRecorder {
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
		if ck != nil {
			req.AddCookie(ck)
		}
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	s.server.ServeHTTP(rec, req)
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

func (s *endpointStack) roleIDByCode(t *testing.T, code string) string {
	t.Helper()
	roles, err := s.orgStore.ListRoles(t.Context())
	if err != nil {
		t.Fatalf("ListRoles: %v", err)
	}
	for _, r := range roles {
		if r.Code == code {
			return r.ID
		}
	}
	t.Fatalf("role %q not found in seeded roles", code)
	return ""
}

func (s *endpointStack) seedDepartment(t *testing.T, code, nameJA, nameEN string) org.AdminDepartment {
	t.Helper()
	dept, err := s.orgStore.CreateDepartment(t.Context(), org.CreateDepartmentInput{
		Code:     code,
		NameJA:   nameJA,
		NameEN:   nameEN,
		IsActive: true,
		ActorID:  "00000000-0000-4000-8000-000000000001",
	})
	if err != nil {
		t.Fatalf("CreateDepartment(%s): %v", code, err)
	}
	return dept
}

func (s *endpointStack) seedUser(
	t *testing.T,
	email, password, nameJA, nameEN, deptID string,
	tier org.Tier,
	roleCodes ...string,
) org.AdminUser {
	t.Helper()
	roleIDs := make([]string, 0, len(roleCodes))
	for _, code := range roleCodes {
		roleIDs = append(roleIDs, s.roleIDByCode(t, code))
	}
	user, err := s.orgSvc.ProvisionUser(t.Context(), org.ProvisionUserInput{
		Email:         email,
		Password:      password,
		DisplayNameJA: nameJA,
		DisplayNameEN: nameEN,
		DepartmentID:  deptID,
		Tier:          tier,
		Locale:        "ja",
		RoleIDs:       roleIDs,
	})
	if err != nil {
		t.Fatalf("ProvisionUser(%s): %v", email, err)
	}
	return user
}

func (s *endpointStack) loginWithEmailOTP(t *testing.T, doc openAPIDoc, email, password string) (*http.Cookie, string) {
	t.Helper()
	loginRec := s.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": password,
	}, nil, nil)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/auth/login(%s) = %d, body=%s", email, loginRec.Code, loginRec.Body.String())
	}
	assertMatchesOpenAPISchema(t, doc, "LoginChallengeResponse", loginRec.Body.Bytes())
	preCk := findCookie(loginRec.Result().Cookies(), httpapi.PreAuthCookieName)
	if preCk == nil || preCk.Value == "" {
		t.Fatalf("missing %s cookie on login", httpapi.PreAuthCookieName)
	}

	code := s.mailer.lastCodeFor(t, email)
	verifyRec := s.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{
		"code": code,
	}, []*http.Cookie{preCk}, nil)
	if verifyRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/auth/2fa/email/verify(%s) = %d, body=%s", email, verifyRec.Code, verifyRec.Body.String())
	}
	assertMatchesOpenAPISchema(t, doc, "AuthCompleteResponse", verifyRec.Body.Bytes())
	sessCk := findCookie(verifyRec.Result().Cookies(), httpapi.SessionCookieName)
	if sessCk == nil || sessCk.Value == "" {
		t.Fatalf("missing %s cookie on OTP verify", httpapi.SessionCookieName)
	}

	meRec := s.doJSON(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{sessCk}, nil)
	if meRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/auth/me(%s) = %d, body=%s", email, meRec.Code, meRec.Body.String())
	}
	mePayload := assertMatchesOpenAPISchema(t, doc, "AuthMeResponse", meRec.Body.Bytes())
	csrfToken, _ := mePayload["csrf_token"].(string)
	if csrfToken == "" {
		t.Fatalf("empty csrf_token from /api/v1/auth/me: %v", mePayload)
	}
	return sessCk, csrfToken
}

type virtualPasskeyDevice struct {
	key    *ecdsa.PrivateKey
	credID []byte
	aaguid [16]byte
}

func newVirtualPasskeyDevice(t *testing.T) *virtualPasskeyDevice {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate P-256 passkey: %v", err)
	}
	credID := make([]byte, 32)
	if _, err := rand.Read(credID); err != nil {
		t.Fatalf("generate credential id: %v", err)
	}
	return &virtualPasskeyDevice{key: key, credID: credID}
}

func (v *virtualPasskeyDevice) attestationPayload(t *testing.T, challengeB64, rpID, origin string, signCount uint32) map[string]any {
	t.Helper()
	clientData, err := json.Marshal(map[string]any{
		"type":      "webauthn.create",
		"challenge": challengeB64,
		"origin":    origin,
	})
	if err != nil {
		t.Fatalf("marshal webauthn.create clientData: %v", err)
	}
	rpHash := sha256.Sum256([]byte(rpID))
	var flags byte = 0x01 | 0x04 | 0x40 | 0x08

	xBytes := make([]byte, 32)
	yBytes := make([]byte, 32)
	v.key.X.FillBytes(xBytes)
	v.key.Y.FillBytes(yBytes)
	cosePub, err := cbor.Marshal(map[int]any{1: 2, 3: -7, -1: 1, -2: xBytes, -3: yBytes})
	if err != nil {
		t.Fatalf("marshal COSE public key: %v", err)
	}

	var authData []byte
	authData = append(authData, rpHash[:]...)
	authData = append(authData, flags)
	authData = binary.BigEndian.AppendUint32(authData, signCount)
	authData = append(authData, v.aaguid[:]...)
	authData = binary.BigEndian.AppendUint16(authData, uint16(len(v.credID))) //nolint:gosec // G115: synthetic test credential ID is 32 bytes.
	authData = append(authData, v.credID...)
	authData = append(authData, cosePub...)

	attObj, err := cbor.Marshal(map[string]any{
		"fmt":      "none",
		"attStmt":  map[string]any{},
		"authData": authData,
	})
	if err != nil {
		t.Fatalf("marshal attestationObject: %v", err)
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

func (v *virtualPasskeyDevice) assertionPayload(t *testing.T, challengeB64, rpID, origin string, signCount uint32) map[string]any {
	t.Helper()
	clientData, err := json.Marshal(map[string]any{
		"type":      "webauthn.get",
		"challenge": challengeB64,
		"origin":    origin,
	})
	if err != nil {
		t.Fatalf("marshal webauthn.get clientData: %v", err)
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
		t.Fatalf("sign webauthn assertion: %v", err)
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

func extractCeremonyChallenge(t *testing.T, rawBody []byte) string {
	t.Helper()
	var env struct {
		Options struct {
			PublicKey struct {
				Challenge string `json:"challenge"`
			} `json:"publicKey"`
		} `json:"options"`
	}
	if err := json.Unmarshal(rawBody, &env); err != nil {
		t.Fatalf("unmarshal WebAuthnOptionsResponse: %v (body=%s)", err, string(rawBody))
	}
	if env.Options.PublicKey.Challenge == "" {
		t.Fatalf("empty challenge in WebAuthnOptionsResponse: %s", string(rawBody))
	}
	return env.Options.PublicKey.Challenge
}

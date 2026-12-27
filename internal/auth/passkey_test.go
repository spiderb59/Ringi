package auth_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/fxamacker/cbor/v2"

	"github.com/spiderb59/ringi/internal/auth"
)

// virtualAuthenticator simulates a software FIDO2/WebAuthn P-256 authenticator for unit tests.
type virtualAuthenticator struct {
	key    *ecdsa.PrivateKey
	credID []byte
	aaguid [16]byte
}

func newVirtualAuthenticator(t *testing.T) *virtualAuthenticator {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate p256 key: %v", err)
	}
	credID := make([]byte, 32)
	if _, err := rand.Read(credID); err != nil {
		t.Fatalf("generate cred id: %v", err)
	}
	return &virtualAuthenticator{key: key, credID: credID}
}

func (v *virtualAuthenticator) cosePublicKey(t *testing.T) []byte {
	t.Helper()
	xBytes := make([]byte, 32)
	yBytes := make([]byte, 32)
	v.key.X.FillBytes(xBytes)
	v.key.Y.FillBytes(yBytes)
	// COSE EC2 P-256 ES256 public key map (kty=2, alg=-7, crv=1, x, y).
	coseMap := map[int]any{
		1:  2,
		3:  -7,
		-1: 1,
		-2: xBytes,
		-3: yBytes,
	}
	b, err := cbor.Marshal(coseMap)
	if err != nil {
		t.Fatalf("marshal COSE key: %v", err)
	}
	return b
}

func (v *virtualAuthenticator) makeRegistrationResponse(
	t *testing.T,
	challengeB64URL, rpID, origin string,
	signCount uint32,
	backupEligible, backupState bool,
) []byte {
	t.Helper()
	clientData, err := json.Marshal(map[string]any{
		"type":      "webauthn.create",
		"challenge": challengeB64URL,
		"origin":    origin,
	})
	if err != nil {
		t.Fatalf("marshal clientDataJSON: %v", err)
	}

	rpHash := sha256.Sum256([]byte(rpID))
	// Flags: UP (0x01) | UV (0x04) | AT (0x40), plus optional BE (0x08) and BS (0x10).
	var flags byte = 0x01 | 0x04 | 0x40
	if backupEligible {
		flags |= 0x08
	}
	if backupState {
		flags |= 0x10
	}

	cosePub := v.cosePublicKey(t)
	authData := make([]byte, 0, 37+16+2+len(v.credID)+len(cosePub))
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
	payload, err := json.Marshal(map[string]any{
		"id":    rawID,
		"rawId": rawID,
		"type":  "public-key",
		"response": map[string]any{
			"clientDataJSON":    base64.RawURLEncoding.EncodeToString(clientData),
			"attestationObject": base64.RawURLEncoding.EncodeToString(attObj),
			"transports":        []string{"internal"},
		},
	})
	if err != nil {
		t.Fatalf("marshal registration response: %v", err)
	}
	return payload
}

func (v *virtualAuthenticator) makeLoginResponse(
	t *testing.T,
	challengeB64URL, rpID, origin string,
	signCount uint32,
	backupEligible, backupState bool,
) []byte {
	t.Helper()
	clientData, err := json.Marshal(map[string]any{
		"type":      "webauthn.get",
		"challenge": challengeB64URL,
		"origin":    origin,
	})
	if err != nil {
		t.Fatalf("marshal clientDataJSON: %v", err)
	}

	rpHash := sha256.Sum256([]byte(rpID))
	// Flags: UP (0x01) | UV (0x04), plus optional BE (0x08) and BS (0x10).
	var flags byte = 0x01 | 0x04
	if backupEligible {
		flags |= 0x08
	}
	if backupState {
		flags |= 0x10
	}

	authData := make([]byte, 0, 37)
	authData = append(authData, rpHash[:]...)
	authData = append(authData, flags)
	authData = binary.BigEndian.AppendUint32(authData, signCount)

	cdHash := sha256.Sum256(clientData)
	signedPayload := make([]byte, 0, len(authData)+len(cdHash))
	signedPayload = append(signedPayload, authData...)
	signedPayload = append(signedPayload, cdHash[:]...)
	digest := sha256.Sum256(signedPayload)

	sig, err := ecdsa.SignASN1(rand.Reader, v.key, digest[:])
	if err != nil {
		t.Fatalf("sign assertion: %v", err)
	}

	rawID := base64.RawURLEncoding.EncodeToString(v.credID)
	payload, err := json.Marshal(map[string]any{
		"id":    rawID,
		"rawId": rawID,
		"type":  "public-key",
		"response": map[string]any{
			"clientDataJSON":    base64.RawURLEncoding.EncodeToString(clientData),
			"authenticatorData": base64.RawURLEncoding.EncodeToString(authData),
			"signature":         base64.RawURLEncoding.EncodeToString(sig),
		},
	})
	if err != nil {
		t.Fatalf("marshal login response: %v", err)
	}
	return payload
}

func extractChallenge(t *testing.T, optionsJSON []byte) string {
	t.Helper()
	var env struct {
		PublicKey struct {
			Challenge string `json:"challenge"`
		} `json:"publicKey"`
	}
	if err := json.Unmarshal(optionsJSON, &env); err != nil {
		t.Fatalf("unmarshal optionsJSON: %v", err)
	}
	if env.PublicKey.Challenge == "" {
		t.Fatal("empty challenge in WebAuthn options")
	}
	return env.PublicKey.Challenge
}

func TestPasskey_RegistrationAndLoginCeremonies(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	svc, err := auth.NewPasskeyService(auth.PasskeyConfig{
		RPID:          "localhost",
		RPDisplayName: "Ringi",
		RPOrigins:     []string{"http://localhost:8080"},
		ChallengeTTL:  5 * time.Minute,
		Clock:         func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewPasskeyService() error = %v", err)
	}

	va := newVirtualAuthenticator(t)
	user := auth.PasskeyUser{
		ID:          "00000000-0000-4000-8000-000000000010",
		Email:       "tanaka@example.com",
		DisplayName: "Tanaka",
	}

	// BeginLogin fails with ErrNoPasskeysEnrolled before registration.
	if _, _, _, err := svc.BeginLogin("ch-empty", user); !errors.Is(err, auth.ErrNoPasskeysEnrolled) {
		t.Fatalf("BeginLogin(0 creds) error = %v, want ErrNoPasskeysEnrolled", err)
	}

	// Registration happy path (BE=true, BS=false, signCount=0).
	regOpts, regCh, _, err := svc.BeginRegistration("ch-reg-1", user)
	if err != nil {
		t.Fatalf("BeginRegistration() error = %v", err)
	}
	if regCh.Kind != auth.ChallengeKindWebAuthnRegister {
		t.Fatalf("regCh.Kind = %q, want %q", regCh.Kind, auth.ChallengeKindWebAuthnRegister)
	}
	regChallenge := extractChallenge(t, regOpts)
	regResp := va.makeRegistrationResponse(t, regChallenge, "localhost", "http://localhost:8080", 0, true, false)

	consumedRegCh, cred, err := svc.FinishRegistration(regCh, user, "MacBook Touch ID", regResp)
	if err != nil {
		t.Fatalf("FinishRegistration() error = %v", err)
	}
	if consumedRegCh.ConsumedAt == nil || cred.Label != "MacBook Touch ID" || !cred.BackupEligible || cred.BackupState {
		t.Fatalf("unexpected registered cred: %+v", cred)
	}
	cred.ID = "00000000-0000-4000-8000-000000000099"
	user.Credentials = []auth.PasskeyCredential{cred}

	// Replay of consumed registration challenge rejected.
	if _, _, err := svc.FinishRegistration(consumedRegCh, user, "Replay", regResp); !errors.Is(err, auth.ErrChallengeConsumed) {
		t.Fatalf("replayed registration error = %v, want ErrChallengeConsumed", err)
	}

	// Login happy path with 0 -> 0 sign count (authenticators that never increment) and BS=true sync.
	loginOpts, loginCh, _, err := svc.BeginLogin("ch-login-1", user)
	if err != nil {
		t.Fatalf("BeginLogin() error = %v", err)
	}
	if loginCh.Kind != auth.ChallengeKindWebAuthnLogin {
		t.Fatalf("loginCh.Kind = %q, want %q", loginCh.Kind, auth.ChallengeKindWebAuthnLogin)
	}
	loginChallenge := extractChallenge(t, loginOpts)
	loginResp := va.makeLoginResponse(t, loginChallenge, "localhost", "http://localhost:8080", 0, true, true)

	consumedLoginCh, res, err := svc.FinishLogin(loginCh, user, loginResp)
	if err != nil {
		t.Fatalf("FinishLogin(0->0) error = %v", err)
	}
	if consumedLoginCh.ConsumedAt == nil || res.AuthMethod != auth.MethodPasskey || res.NewSignCount != 0 || !res.BackupState {
		t.Fatalf("unexpected login result: %+v", res)
	}

	// Replay of consumed login challenge rejected.
	if _, _, err := svc.FinishLogin(consumedLoginCh, user, loginResp); !errors.Is(err, auth.ErrChallengeConsumed) {
		t.Fatalf("replayed login error = %v, want ErrChallengeConsumed", err)
	}

	// Wrong origin rejected on registration and login.
	wrongOriginReg := va.makeRegistrationResponse(t, regChallenge, "localhost", "https://evil.example.com", 0, true, false)
	if _, _, err := svc.FinishRegistration(regCh, user, "Evil", wrongOriginReg); !errors.Is(err, auth.ErrPasskeyVerificationFailed) {
		t.Fatalf("wrong origin registration error = %v, want ErrPasskeyVerificationFailed", err)
	}
	wrongOriginLogin := va.makeLoginResponse(t, loginChallenge, "localhost", "https://evil.example.com", 1, true, true)
	if _, _, err := svc.FinishLogin(loginCh, user, wrongOriginLogin); !errors.Is(err, auth.ErrPasskeyVerificationFailed) {
		t.Fatalf("wrong origin login error = %v, want ErrPasskeyVerificationFailed", err)
	}

	// Wrong RP ID rejected on registration and login.
	wrongRPReg := va.makeRegistrationResponse(t, regChallenge, "evil.example.com", "http://localhost:8080", 0, true, false)
	if _, _, err := svc.FinishRegistration(regCh, user, "Wrong RP", wrongRPReg); !errors.Is(err, auth.ErrPasskeyVerificationFailed) {
		t.Fatalf("wrong RP ID registration error = %v, want ErrPasskeyVerificationFailed", err)
	}
	wrongRPLogin := va.makeLoginResponse(t, loginChallenge, "evil.example.com", "http://localhost:8080", 1, true, true)
	if _, _, err := svc.FinishLogin(loginCh, user, wrongRPLogin); !errors.Is(err, auth.ErrPasskeyVerificationFailed) {
		t.Fatalf("wrong RP ID login error = %v, want ErrPasskeyVerificationFailed", err)
	}

	// Expired challenge rejected at exact 5m00s boundary.
	expiredSvc, err := auth.NewPasskeyService(auth.PasskeyConfig{
		RPID:          "localhost",
		RPDisplayName: "Ringi",
		RPOrigins:     []string{"http://localhost:8080"},
		ChallengeTTL:  5 * time.Minute,
		Clock:         func() time.Time { return now.Add(5 * time.Minute) },
	})
	if err != nil {
		t.Fatalf("expiredSvc error = %v", err)
	}
	if _, _, err := expiredSvc.FinishLogin(loginCh, user, loginResp); !errors.Is(err, auth.ErrChallengeExpired) {
		t.Fatalf("expired login challenge error = %v, want ErrChallengeExpired", err)
	}

	// Cloned sign_count rejected during FinishLogin (stored=5, received=5 and received=4).
	user.Credentials[0].SignCount = 5
	clonedEqualResp := va.makeLoginResponse(t, loginChallenge, "localhost", "http://localhost:8080", 5, true, true)
	if _, _, err := svc.FinishLogin(loginCh, user, clonedEqualResp); !errors.Is(err, auth.ErrPasskeyCloned) {
		t.Fatalf("FinishLogin(5->5) error = %v, want ErrPasskeyCloned", err)
	}
	clonedLowerResp := va.makeLoginResponse(t, loginChallenge, "localhost", "http://localhost:8080", 4, true, true)
	if _, _, err := svc.FinishLogin(loginCh, user, clonedLowerResp); !errors.Is(err, auth.ErrPasskeyCloned) {
		t.Fatalf("FinishLogin(5->4) error = %v, want ErrPasskeyCloned", err)
	}
	// Monotonic increment 5 -> 6 succeeds.
	validIncResp := va.makeLoginResponse(t, loginChallenge, "localhost", "http://localhost:8080", 6, true, true)
	if _, res, err := svc.FinishLogin(loginCh, user, validIncResp); err != nil || res.NewSignCount != 6 {
		t.Fatalf("FinishLogin(5->6) = (%+v, %v), want NewSignCount=6, nil", res, err)
	}

	// Inconsistent BackupEligible flip (registered BE=true, asserted BE=false) rejected.
	flipBEResp := va.makeLoginResponse(t, loginChallenge, "localhost", "http://localhost:8080", 7, false, false)
	if _, _, err := svc.FinishLogin(loginCh, user, flipBEResp); !errors.Is(err, auth.ErrPasskeyBackupInconsistent) {
		t.Fatalf("FinishLogin(BE flip) error = %v, want ErrPasskeyBackupInconsistent", err)
	}
}

func TestPasskey_SignCountBoundaries(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		stored   int64
		received int64
		wantErr  error
	}{
		{name: "zero_to_zero_accepted", stored: 0, received: 0, wantErr: nil},
		{name: "zero_to_one_accepted", stored: 0, received: 1, wantErr: nil},
		{name: "five_to_six_accepted", stored: 5, received: 6, wantErr: nil},
		{name: "five_to_five_rejected_cloned", stored: 5, received: 5, wantErr: auth.ErrPasskeyCloned},
		{name: "five_to_four_rejected_cloned", stored: 5, received: 4, wantErr: auth.ErrPasskeyCloned},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := auth.ValidateSignCount(tc.stored, tc.received)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ValidateSignCount(%d, %d) = %v, want %v", tc.stored, tc.received, err, tc.wantErr)
			}
		})
	}
}

func TestPasskey_BackupFlagConsistency(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		storedEligible bool
		newEligible    bool
		newState       bool
		wantErr        error
	}{
		{name: "single_device_consistent", storedEligible: false, newEligible: false, newState: false, wantErr: nil},
		{name: "multi_device_not_synced", storedEligible: true, newEligible: true, newState: false, wantErr: nil},
		{name: "multi_device_synced", storedEligible: true, newEligible: true, newState: true, wantErr: nil},
		{name: "backed_up_without_eligible_rejected", storedEligible: false, newEligible: false, newState: true, wantErr: auth.ErrPasskeyBackupInconsistent},
		{name: "eligible_flip_false_to_true_rejected", storedEligible: false, newEligible: true, newState: true, wantErr: auth.ErrPasskeyBackupInconsistent},
		{name: "eligible_flip_true_to_false_rejected", storedEligible: true, newEligible: false, newState: false, wantErr: auth.ErrPasskeyBackupInconsistent},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := auth.ValidateBackupFlags(tc.storedEligible, tc.newEligible, tc.newState)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ValidateBackupFlags() = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestPasskey_CrossUserIDORReturnsNotFound(t *testing.T) {
	t.Parallel()

	otherUserCred := &auth.PasskeyCredential{ID: "pk-1", UserID: "user-other"}
	ownCred := &auth.PasskeyCredential{ID: "pk-2", UserID: "user-caller"}

	if err := auth.CheckPasskeyOwner(nil, "user-caller"); !errors.Is(err, auth.ErrPasskeyNotFound) {
		t.Fatalf("nil cred error = %v, want ErrPasskeyNotFound", err)
	}
	if err := auth.CheckPasskeyOwner(otherUserCred, "user-caller"); !errors.Is(err, auth.ErrPasskeyNotFound) {
		t.Fatalf("other user cred error = %v, want ErrPasskeyNotFound (not 403)", err)
	}
	if err := auth.CheckPasskeyOwner(ownCred, "user-caller"); err != nil {
		t.Fatalf("own cred unexpected error = %v", err)
	}
}

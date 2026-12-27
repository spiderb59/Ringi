package httpapi_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"testing"

	"github.com/fxamacker/cbor/v2"
)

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
	authData = binary.BigEndian.AppendUint16(authData, uint16(len(v.credID))) //nolint:gosec // G115: synthetic test credential ID is 32 bytes.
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

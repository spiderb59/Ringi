package httpapi_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/httpapi"
)

type (
	beginPkRegFunc  func(ctx context.Context, userID string) (auth.PasskeyCeremonyBegin, error)
	finishPkRegFunc func(ctx context.Context, in auth.FinishPasskeyRegistrationInput) (auth.PasskeyCredential, error)
)

type stubPasskeyRegFlow struct {
	beginFn  beginPkRegFunc
	finishFn finishPkRegFunc
}

func (s *stubPasskeyRegFlow) BeginPasskeyRegistration(ctx context.Context, userID string) (auth.PasskeyCeremonyBegin, error) {
	return s.beginFn(ctx, userID)
}

func (s *stubPasskeyRegFlow) FinishPasskeyRegistration(ctx context.Context, in auth.FinishPasskeyRegistrationInput) (auth.PasskeyCredential, error) {
	return s.finishFn(ctx, in)
}

type stubPasskeyMutator struct {
	ownerByPasskey map[string]string
}

func (s *stubPasskeyMutator) UpdatePasskeyLabelForUser(_ context.Context, userID, passkeyID, label string) (auth.PasskeyCredential, error) {
	if s.ownerByPasskey[passkeyID] != userID {
		return auth.PasskeyCredential{}, auth.ErrPasskeyNotFound
	}
	return auth.PasskeyCredential{ID: passkeyID, UserID: userID, Label: label}, nil
}

func (s *stubPasskeyMutator) DeletePasskeyForUser(_ context.Context, userID, passkeyID string) error {
	if s.ownerByPasskey[passkeyID] != userID {
		return auth.ErrPasskeyNotFound
	}
	return nil
}

func TestPasskeyHandlers_RegistrationLoginAndCrossUserIDOR404(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	aliceCSRF := "csrf-alice"
	bobCSRF := "csrf-bob"
	verifier := &stubSessionVerifier{
		principals: map[string]auth.Principal{
			"rses_alice": {UserID: "u-alice", SessionID: "s-alice", CSRFTokenHash: auth.HashCSRFToken(aliceCSRF), AuthMethod: auth.MethodEmailOTP},
			"rses_bob":   {UserID: "u-bob", SessionID: "s-bob", CSRFTokenHash: auth.HashCSRFToken(bobCSRF), AuthMethod: auth.MethodEmailOTP},
		},
	}
	mutator := &stubPasskeyMutator{ownerByPasskey: map[string]string{"pk-alice-1": "u-alice"}}

	srv := newHandlerTestServer(t, verifier, httpapi.NewHandler(httpapi.HandlerDeps{
		PasskeyReg: &stubPasskeyRegFlow{
			beginFn: func(context.Context, string) (auth.PasskeyCeremonyBegin, error) {
				//nolint:gosec // G101: synthetic test token.
				return auth.PasskeyCeremonyBegin{
					OptionsJSON:   []byte(`{"publicKey":{"challenge":"dGVzdC1jaGFsbGVuZ2U"}}`),
					CeremonyToken: "r2fa_regceremony",
					ExpiresAt:     now.Add(5 * time.Minute),
					IssuedAt:      now,
				}, nil
			},
			finishFn: func(_ context.Context, in auth.FinishPasskeyRegistrationInput) (auth.PasskeyCredential, error) {
				return auth.PasskeyCredential{
					ID:        "pk-alice-1",
					UserID:    in.UserID,
					PublicKey: []byte("secret-cose-public-key-never-serialized"),
					Label:     in.Label,
					CreatedAt: now,
				}, nil
			},
		},
		PasskeyManage: mutator,
		PasskeyLogin: &stubPasskeyLoginFlow{
			beginFn: func(context.Context, auth.PreAuthToken) (auth.PasskeyCeremonyBegin, error) {
				//nolint:gosec // G101: synthetic test token.
				return auth.PasskeyCeremonyBegin{
					OptionsJSON:   []byte(`{"publicKey":{"challenge":"bG9naW4tY2hhbGxlbmdl"}}`),
					CeremonyToken: "r2fa_pk2faceremony",
					ExpiresAt:     now.Add(5 * time.Minute),
					IssuedAt:      now,
				}, nil
			},
			finishFn: func(context.Context, auth.FinishPasskeyLoginInput) (auth.SessionIssued, error) {
				return auth.SessionIssued{
					Token:      "rses_alice_passkey",
					ExpiresAt:  now.Add(12 * time.Hour),
					IssuedAt:   now,
					AuthMethod: auth.MethodPasskey,
				}, nil
			},
		},
	}))

	aliceSess := &http.Cookie{Name: httpapi.SessionCookieName, Value: "rses_alice"} //nolint:gosec // G124: synthetic inbound request cookie in unit test.
	bobSess := &http.Cookie{Name: httpapi.SessionCookieName, Value: "rses_bob"}     //nolint:gosec // G124: synthetic inbound request cookie in unit test.

	beginReg := srv.do(t, http.MethodPost, "/api/v1/auth/me/passkeys/begin", nil, []*http.Cookie{aliceSess}, map[string]string{httpapi.CSRFHeaderName: aliceCSRF})
	if beginReg.Code != http.StatusOK {
		t.Fatalf("POST /auth/me/passkeys/begin = %d", beginReg.Code)
	}
	regCk := findCookie(beginReg.Result().Cookies(), httpapi.PasskeyRegCookieName)

	finishReg := srv.do(t, http.MethodPost, "/api/v1/auth/me/passkeys/finish", map[string]any{
		"label":      "Alice MacBook Touch ID",
		"credential": map[string]any{"id": "cred-1", "type": "public-key"},
	}, []*http.Cookie{aliceSess, regCk}, map[string]string{httpapi.CSRFHeaderName: aliceCSRF})
	if finishReg.Code != http.StatusCreated {
		t.Fatalf("POST /auth/me/passkeys/finish = %d, body=%s", finishReg.Code, finishReg.Body.String())
	}
	if strings.Contains(finishReg.Body.String(), "public_key") {
		t.Fatalf("PasskeyItem leaked public_key: %s", finishReg.Body.String())
	}

	// Cross-user IDOR returns 404 Not Found, never 403.
	if rec := srv.do(t, http.MethodPut, "/api/v1/auth/me/passkeys/pk-alice-1", map[string]string{"label": "Hijack"}, []*http.Cookie{bobSess}, map[string]string{httpapi.CSRFHeaderName: bobCSRF}); rec.Code != http.StatusNotFound {
		t.Fatalf("cross-user PUT passkey = %d, want 404", rec.Code)
	}
	if rec := srv.do(t, http.MethodDelete, "/api/v1/auth/me/passkeys/pk-alice-1", nil, []*http.Cookie{bobSess}, map[string]string{httpapi.CSRFHeaderName: bobCSRF}); rec.Code != http.StatusNotFound {
		t.Fatalf("cross-user DELETE passkey = %d, want 404", rec.Code)
	}

	// Passkey 2FA login begin -> finish sets ringi_session and reports auth_method=passkey.
	preCk := &http.Cookie{Name: httpapi.PreAuthCookieName, Value: "r2fa_alicepending"} //nolint:gosec // G124: synthetic inbound request cookie in unit test.
	beginLogin := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/passkey/begin", nil, []*http.Cookie{preCk}, nil)
	if beginLogin.Code != http.StatusOK {
		t.Fatalf("POST /auth/2fa/passkey/begin = %d", beginLogin.Code)
	}
	pk2FACk := findCookie(beginLogin.Result().Cookies(), httpapi.Passkey2FACookieName)
	finishLogin := srv.do(t, http.MethodPost, "/api/v1/auth/2fa/passkey/finish", map[string]any{
		"credential": map[string]any{"id": "cred-1", "type": "public-key"},
	}, []*http.Cookie{preCk, pk2FACk}, nil)
	if finishLogin.Code != http.StatusOK || !strings.Contains(finishLogin.Body.String(), `"auth_method":"passkey"`) {
		t.Fatalf("POST /auth/2fa/passkey/finish = %d, body=%s", finishLogin.Code, finishLogin.Body.String())
	}
	if findCookie(finishLogin.Result().Cookies(), httpapi.SessionCookieName) == nil {
		t.Fatal("expected ringi_session cookie after passkey 2FA")
	}
}

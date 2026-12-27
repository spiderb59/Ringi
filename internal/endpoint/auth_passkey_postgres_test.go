package endpoint_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
)

// exerciseAuthAndPasskeyChecklist covers all 14 auth, session, Email OTP, and self-service Passkey
// OpenAPI operations against real PostgreSQL and marks each covered in the shared checklist map.
func exerciseAuthAndPasskeyChecklist(
	t *testing.T,
	stack *endpointStack,
	doc openAPIDoc,
	markCovered func(method, specPath string),
) {
	t.Helper()

	dept := stack.seedDepartment(t, "ENG-AUTH", "技術部", "Engineering")
	const initialPassword = "correct-horse-battery-staple"
	const updatedPassword = "updated-horse-battery-staple"
	alice := stack.seedUser(t, "alice.auth@example.com", initialPassword, "佐藤 花子", "Hanako Sato", dept.ID, org.TierEmployee, "applicant")

	// 1. POST /api/v1/auth/login -> 200 LoginChallengeResponse + ringi_2fa_pending httpOnly cookie.
	loginRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    alice.Email,
		"password": initialPassword,
	}, nil, nil)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/auth/login = %d, body=%s", loginRec.Code, loginRec.Body.String())
	}
	loginBody := assertMatchesOpenAPISchema(t, doc, "LoginChallengeResponse", loginRec.Body.Bytes())
	if loginBody["email_otp_sent"] != true {
		t.Fatalf("expected email_otp_sent=true, got %+v", loginBody)
	}
	preCk := findCookie(loginRec.Result().Cookies(), httpapi.PreAuthCookieName)
	if preCk == nil || !preCk.HttpOnly {
		t.Fatalf("expected HttpOnly %s cookie, got %+v", httpapi.PreAuthCookieName, preCk)
	}
	firstOTP := stack.mailer.lastCodeFor(t, alice.Email)
	markCovered(http.MethodPost, "/api/v1/auth/login")

	// 2. POST /api/v1/auth/2fa/email/resend (after 60s resend cooldown) -> 200 ResendEmailOTPResponse.
	stack.clock.Advance(61 * time.Second)
	resendRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/email/resend", nil, []*http.Cookie{preCk}, nil)
	if resendRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/auth/2fa/email/resend = %d, body=%s", resendRec.Code, resendRec.Body.String())
	}
	resendBody := assertMatchesOpenAPISchema(t, doc, "ResendEmailOTPResponse", resendRec.Body.Bytes())
	if resendBody["email_otp_sent"] != true {
		t.Fatalf("expected email_otp_sent=true on resend, got %+v", resendBody)
	}
	freshOTP := stack.mailer.lastCodeFor(t, alice.Email)
	markCovered(http.MethodPost, "/api/v1/auth/2fa/email/resend")

	// Verify rotated-out first OTP is rejected when different from freshOTP.
	if firstOTP != freshOTP {
		staleRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{
			"code": firstOTP,
		}, []*http.Cookie{preCk}, nil)
		if staleRec.Code != http.StatusUnauthorized {
			t.Fatalf("stale OTP code status = %d, want 401", staleRec.Code)
		}
		assertMatchesOpenAPISchema(t, doc, "ErrorResponse", staleRec.Body.Bytes())
	}

	// 3. POST /api/v1/auth/2fa/email/verify -> 200 AuthCompleteResponse + full ringi_session cookie.
	verifyRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{
		"code": freshOTP,
	}, []*http.Cookie{preCk}, nil)
	if verifyRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/auth/2fa/email/verify = %d, body=%s", verifyRec.Code, verifyRec.Body.String())
	}
	verifyBody := assertMatchesOpenAPISchema(t, doc, "AuthCompleteResponse", verifyRec.Body.Bytes())
	if verifyBody["authenticated"] != true || verifyBody["auth_method"] != "email_otp" {
		t.Fatalf("unexpected verify payload: %+v", verifyBody)
	}
	sessCk := findCookie(verifyRec.Result().Cookies(), httpapi.SessionCookieName)
	if sessCk == nil || !sessCk.HttpOnly {
		t.Fatalf("expected HttpOnly %s cookie, got %+v", httpapi.SessionCookieName, sessCk)
	}
	markCovered(http.MethodPost, "/api/v1/auth/2fa/email/verify")

	// 4. GET /api/v1/auth/me -> 200 AuthMeResponse.
	meRec := stack.doJSON(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{sessCk}, nil)
	if meRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/auth/me = %d, body=%s", meRec.Code, meRec.Body.String())
	}
	meBody := assertMatchesOpenAPISchema(t, doc, "AuthMeResponse", meRec.Body.Bytes())
	if meBody["id"] != alice.ID || meBody["auth_method"] != "email_otp" || meBody["passkey_count"] != float64(0) {
		t.Fatalf("unexpected /auth/me payload: %+v", meBody)
	}
	csrf := meBody["csrf_token"].(string)
	csrfHdr := map[string]string{httpapi.CSRFHeaderName: csrf}
	markCovered(http.MethodGet, "/api/v1/auth/me")

	// 5. PUT /api/v1/auth/me/preferences -> 200 UserPreferencesResponse.
	prefRec := stack.doJSON(t, http.MethodPut, "/api/v1/auth/me/preferences", map[string]string{
		"locale": "en",
	}, []*http.Cookie{sessCk}, csrfHdr)
	if prefRec.Code != http.StatusOK {
		t.Fatalf("PUT /api/v1/auth/me/preferences = %d, body=%s", prefRec.Code, prefRec.Body.String())
	}
	prefBody := assertMatchesOpenAPISchema(t, doc, "UserPreferencesResponse", prefRec.Body.Bytes())
	if prefBody["locale"] != "en" {
		t.Fatalf("expected locale=en, got %+v", prefBody)
	}
	markCovered(http.MethodPut, "/api/v1/auth/me/preferences")

	// 6. GET /api/v1/auth/me/passkeys (empty before enrollment) -> 200 PasskeyListResponse.
	emptyPkRec := stack.doJSON(t, http.MethodGet, "/api/v1/auth/me/passkeys", nil, []*http.Cookie{sessCk}, nil)
	if emptyPkRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/auth/me/passkeys = %d, body=%s", emptyPkRec.Code, emptyPkRec.Body.String())
	}
	assertMatchesOpenAPISchema(t, doc, "PasskeyListResponse", emptyPkRec.Body.Bytes())

	// 7. POST /api/v1/auth/me/passkeys/begin -> 200 WebAuthnOptionsResponse + ringi_passkey_reg cookie.
	regBeginRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/me/passkeys/begin", nil, []*http.Cookie{sessCk}, csrfHdr)
	if regBeginRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/auth/me/passkeys/begin = %d, body=%s", regBeginRec.Code, regBeginRec.Body.String())
	}
	assertMatchesOpenAPISchema(t, doc, "WebAuthnOptionsResponse", regBeginRec.Body.Bytes())
	regCk := findCookie(regBeginRec.Result().Cookies(), httpapi.PasskeyRegCookieName)
	if regCk == nil || regCk.Value == "" {
		t.Fatalf("missing %s cookie on passkey registration begin", httpapi.PasskeyRegCookieName)
	}
	regChallenge := extractCeremonyChallenge(t, regBeginRec.Body.Bytes())
	markCovered(http.MethodPost, "/api/v1/auth/me/passkeys/begin")

	// 8. POST /api/v1/auth/me/passkeys/finish -> 201 PasskeyItem.
	device := newVirtualPasskeyDevice(t)
	regFinishRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/me/passkeys/finish", map[string]any{
		"label":      "MacBook Touch ID",
		"credential": device.attestationPayload(t, regChallenge, testRPID, testRPOrigin, 1),
	}, []*http.Cookie{sessCk, regCk}, csrfHdr)
	if regFinishRec.Code != http.StatusCreated {
		t.Fatalf("POST /api/v1/auth/me/passkeys/finish = %d, body=%s", regFinishRec.Code, regFinishRec.Body.String())
	}
	createdPk := assertMatchesOpenAPISchema(t, doc, "PasskeyItem", regFinishRec.Body.Bytes())
	passkeyID := createdPk["id"].(string)
	if createdPk["label"] != "MacBook Touch ID" {
		t.Fatalf("expected label MacBook Touch ID, got %+v", createdPk)
	}
	markCovered(http.MethodPost, "/api/v1/auth/me/passkeys/finish")

	// Re-verify GET /api/v1/auth/me/passkeys now lists the persisted PasskeyItem.
	listPkRec := stack.doJSON(t, http.MethodGet, "/api/v1/auth/me/passkeys", nil, []*http.Cookie{sessCk}, nil)
	if listPkRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/auth/me/passkeys after enroll = %d", listPkRec.Code)
	}
	listPkBody := assertMatchesOpenAPISchema(t, doc, "PasskeyListResponse", listPkRec.Body.Bytes())
	rawItems, _ := listPkBody["passkeys"].([]any)
	if len(rawItems) != 1 {
		t.Fatalf("expected 1 passkey, got %d (%+v)", len(rawItems), listPkBody)
	}
	itemJSON, _ := json.Marshal(rawItems[0])
	assertMatchesOpenAPISchema(t, doc, "PasskeyItem", itemJSON)
	markCovered(http.MethodGet, "/api/v1/auth/me/passkeys")

	// 9. PUT /api/v1/auth/me/passkeys/{passkeyId} -> 200 PasskeyItem.
	renameRec := stack.doJSON(t, http.MethodPut, "/api/v1/auth/me/passkeys/"+passkeyID, map[string]string{
		"label": "Work YubiKey",
	}, []*http.Cookie{sessCk}, csrfHdr)
	if renameRec.Code != http.StatusOK {
		t.Fatalf("PUT /api/v1/auth/me/passkeys/{passkeyId} = %d, body=%s", renameRec.Code, renameRec.Body.String())
	}
	renamedPk := assertMatchesOpenAPISchema(t, doc, "PasskeyItem", renameRec.Body.Bytes())
	if renamedPk["label"] != "Work YubiKey" {
		t.Fatalf("expected renamed label Work YubiKey, got %+v", renamedPk)
	}
	markCovered(http.MethodPut, "/api/v1/auth/me/passkeys/{passkeyId}")

	// 10 & 11. Second login flow using WebAuthn Passkey 2FA (POST /auth/2fa/passkey/begin + /finish).
	pkLoginStartRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    alice.Email,
		"password": initialPassword,
	}, nil, nil)
	if pkLoginStartRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/auth/login for passkey 2FA = %d", pkLoginStartRec.Code)
	}
	assertMatchesOpenAPISchema(t, doc, "LoginChallengeResponse", pkLoginStartRec.Body.Bytes())
	pkPreCk := findCookie(pkLoginStartRec.Result().Cookies(), httpapi.PreAuthCookieName)

	pkBeginRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/passkey/begin", nil, []*http.Cookie{pkPreCk}, nil)
	if pkBeginRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/auth/2fa/passkey/begin = %d, body=%s", pkBeginRec.Code, pkBeginRec.Body.String())
	}
	assertMatchesOpenAPISchema(t, doc, "WebAuthnOptionsResponse", pkBeginRec.Body.Bytes())
	pkCeremonyCk := findCookie(pkBeginRec.Result().Cookies(), httpapi.Passkey2FACookieName)
	if pkCeremonyCk == nil || pkCeremonyCk.Value == "" {
		t.Fatalf("missing %s cookie on passkey login begin", httpapi.Passkey2FACookieName)
	}
	loginChallenge := extractCeremonyChallenge(t, pkBeginRec.Body.Bytes())
	markCovered(http.MethodPost, "/api/v1/auth/2fa/passkey/begin")

	pkFinishRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/passkey/finish", map[string]any{
		"credential": device.assertionPayload(t, loginChallenge, testRPID, testRPOrigin, 2),
	}, []*http.Cookie{pkPreCk, pkCeremonyCk}, nil)
	if pkFinishRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/auth/2fa/passkey/finish = %d, body=%s", pkFinishRec.Code, pkFinishRec.Body.String())
	}
	pkFinishBody := assertMatchesOpenAPISchema(t, doc, "AuthCompleteResponse", pkFinishRec.Body.Bytes())
	if pkFinishBody["authenticated"] != true || pkFinishBody["auth_method"] != "passkey" {
		t.Fatalf("expected auth_method=passkey, got %+v", pkFinishBody)
	}
	pkSessCk := findCookie(pkFinishRec.Result().Cookies(), httpapi.SessionCookieName)
	if pkSessCk == nil || pkSessCk.Value == "" {
		t.Fatalf("missing %s cookie after passkey login finish", httpapi.SessionCookieName)
	}
	pkMeRec := stack.doJSON(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{pkSessCk}, nil)
	if pkMeRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/auth/me on passkey session = %d", pkMeRec.Code)
	}
	pkMeBody := assertMatchesOpenAPISchema(t, doc, "AuthMeResponse", pkMeRec.Body.Bytes())
	if pkMeBody["auth_method"] != "passkey" || pkMeBody["locale"] != "en" || pkMeBody["passkey_count"] != float64(1) {
		t.Fatalf("unexpected passkey session /auth/me payload: %+v", pkMeBody)
	}
	pkCSRF := pkMeBody["csrf_token"].(string)
	pkCSRFHdr := map[string]string{httpapi.CSRFHeaderName: pkCSRF}
	markCovered(http.MethodPost, "/api/v1/auth/2fa/passkey/finish")

	// 12. PUT /api/v1/auth/me/password -> 204 (keeps current pkSessCk active and revokes older sessCk).
	pwRec := stack.doJSON(t, http.MethodPut, "/api/v1/auth/me/password", map[string]string{
		"current_password": initialPassword,
		"new_password":     updatedPassword,
	}, []*http.Cookie{pkSessCk}, pkCSRFHdr)
	if pwRec.Code != http.StatusNoContent || pwRec.Body.Len() != 0 {
		t.Fatalf("PUT /api/v1/auth/me/password = %d, body=%s", pwRec.Code, pwRec.Body.String())
	}
	if oldSessRec := stack.doJSON(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{sessCk}, nil); oldSessRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected older session to be revoked (401) after password change, got %d", oldSessRec.Code)
	}
	markCovered(http.MethodPut, "/api/v1/auth/me/password")

	// 13. DELETE /api/v1/auth/me/passkeys/{passkeyId} -> 204.
	delPkRec := stack.doJSON(t, http.MethodDelete, "/api/v1/auth/me/passkeys/"+passkeyID, nil, []*http.Cookie{pkSessCk}, pkCSRFHdr)
	if delPkRec.Code != http.StatusNoContent || delPkRec.Body.Len() != 0 {
		t.Fatalf("DELETE /api/v1/auth/me/passkeys/{passkeyId} = %d, body=%s", delPkRec.Code, delPkRec.Body.String())
	}
	markCovered(http.MethodDelete, "/api/v1/auth/me/passkeys/{passkeyId}")

	// 14. DELETE /api/v1/auth/session -> 204 (revokes active session in PostgreSQL).
	logoutRec := stack.doJSON(t, http.MethodDelete, "/api/v1/auth/session", nil, []*http.Cookie{pkSessCk}, pkCSRFHdr)
	if logoutRec.Code != http.StatusNoContent || logoutRec.Body.Len() != 0 {
		t.Fatalf("DELETE /api/v1/auth/session = %d, body=%s", logoutRec.Code, logoutRec.Body.String())
	}
	if postLogoutRec := stack.doJSON(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{pkSessCk}, nil); postLogoutRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected revoked session to return 401 after logout, got %d", postLogoutRec.Code)
	}
	markCovered(http.MethodDelete, "/api/v1/auth/session")
}

func TestAuthAndPasskeyEndpoints_SecurityNegatives(t *testing.T) {
	t.Parallel()
	stack := newEndpointStack(t)
	doc := loadOpenAPIDoc(t)

	dept := stack.seedDepartment(t, "SEC-NEG", "情報セキュリティ部", "Information Security")
	const pw = "security-test-password-2026"
	alice := stack.seedUser(t, "alice.sec@example.com", pw, "山田 太郎", "Taro Yamada", dept.ID, org.TierEmployee, "applicant")
	bob := stack.seedUser(t, "bob.sec@example.com", pw, "鈴木 次郎", "Jiro Suzuki", dept.ID, org.TierEmployee, "applicant")

	t.Run("unauthenticated_401_across_protected_and_preauth_routes", func(t *testing.T) {
		probes := []struct {
			method string
			path   string
			body   any
		}{
			{http.MethodGet, "/api/v1/auth/me", nil},
			{http.MethodPut, "/api/v1/auth/me/preferences", map[string]string{"locale": "en"}},
			{http.MethodPut, "/api/v1/auth/me/password", map[string]string{"current_password": pw, "new_password": "another-valid-password-123"}},
			{http.MethodDelete, "/api/v1/auth/session", nil},
			{http.MethodGet, "/api/v1/auth/me/passkeys", nil},
			{http.MethodPost, "/api/v1/auth/me/passkeys/begin", nil},
			{http.MethodPost, "/api/v1/auth/me/passkeys/finish", map[string]any{"label": "Key", "credential": map[string]any{"id": "x"}}},
			{http.MethodPut, "/api/v1/auth/me/passkeys/00000000-0000-4000-8000-000000000099", map[string]string{"label": "Key"}},
			{http.MethodDelete, "/api/v1/auth/me/passkeys/00000000-0000-4000-8000-000000000099", nil},
			{http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{"code": "123456"}},
			{http.MethodPost, "/api/v1/auth/2fa/email/resend", nil},
			{http.MethodPost, "/api/v1/auth/2fa/passkey/begin", nil},
			{http.MethodPost, "/api/v1/auth/2fa/passkey/finish", map[string]any{"credential": map[string]any{"id": "x"}}},
			{http.MethodPost, "/api/v1/auth/login", map[string]string{"email": alice.Email, "password": "wrong-password"}},
		}
		for _, p := range probes {
			rec := stack.doJSON(t, p.method, p.path, p.body, nil, nil)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("unauthenticated %s %s = %d, want 401 (body=%s)", p.method, p.path, rec.Code, rec.Body.String())
			}
			assertMatchesOpenAPISchema(t, doc, "ErrorResponse", rec.Body.Bytes())
		}
	})

	t.Run("preauth_session_isolation_rejects_protected_routes", func(t *testing.T) {
		loginRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email":    alice.Email,
			"password": pw,
		}, nil, nil)
		if loginRec.Code != http.StatusOK {
			t.Fatalf("POST /api/v1/auth/login = %d", loginRec.Code)
		}
		preCk := findCookie(loginRec.Result().Cookies(), httpapi.PreAuthCookieName)
		forgedSessCk := &http.Cookie{Name: httpapi.SessionCookieName, Value: preCk.Value} //nolint:gosec // G124: intentionally forged client cookie for security negative test.

		for _, route := range []struct {
			method string
			path   string
			body   any
		}{
			{http.MethodGet, "/api/v1/auth/me", nil},
			{http.MethodPut, "/api/v1/auth/me/preferences", map[string]string{"locale": "en"}},
			{http.MethodGet, "/api/v1/auth/me/passkeys", nil},
			{http.MethodDelete, "/api/v1/auth/session", nil},
		} {
			for _, cookies := range [][]*http.Cookie{{preCk}, {forgedSessCk}} {
				rec := stack.doJSON(t, route.method, route.path, route.body, cookies, nil)
				if rec.Code != http.StatusUnauthorized {
					t.Fatalf("pre-auth isolation %s %s = %d, want 401", route.method, route.path, rec.Code)
				}
				assertMatchesOpenAPISchema(t, doc, "ErrorResponse", rec.Body.Bytes())
			}
		}
	})

	t.Run("wrong_or_missing_csrf_returns_403", func(t *testing.T) {
		aliceSess, _ := stack.loginWithEmailOTP(t, doc, alice.Email, pw)
		_, bobCSRF := stack.loginWithEmailOTP(t, doc, bob.Email, pw)

		mutations := []struct {
			method string
			path   string
			body   any
		}{
			{http.MethodPut, "/api/v1/auth/me/preferences", map[string]string{"locale": "en"}},
			{http.MethodPut, "/api/v1/auth/me/password", map[string]string{"current_password": pw, "new_password": "new-valid-password-2026"}}, //nolint:gosec // G101: synthetic endpoint test password.
			{http.MethodPost, "/api/v1/auth/me/passkeys/begin", nil},
			{http.MethodPost, "/api/v1/auth/me/passkeys/finish", map[string]any{"label": "Key", "credential": map[string]any{"id": "x"}}},
			{http.MethodPut, "/api/v1/auth/me/passkeys/00000000-0000-4000-8000-000000000099", map[string]string{"label": "Key"}},
			{http.MethodDelete, "/api/v1/auth/me/passkeys/00000000-0000-4000-8000-000000000099", nil},
			{http.MethodDelete, "/api/v1/auth/session", nil},
		}
		for _, m := range mutations {
			for _, hdr := range []map[string]string{
				nil,
				{httpapi.CSRFHeaderName: "invalid-csrf-token"},
				{httpapi.CSRFHeaderName: bobCSRF},
			} {
				rec := stack.doJSON(t, m.method, m.path, m.body, []*http.Cookie{aliceSess}, hdr)
				if rec.Code != http.StatusForbidden {
					t.Fatalf("CSRF negative %s %s (hdr=%v) = %d, want 403 (body=%s)", m.method, m.path, hdr, rec.Code, rec.Body.String())
				}
				assertMatchesOpenAPISchema(t, doc, "ErrorResponse", rec.Body.Bytes())
			}
		}
	})

	t.Run("passkey_idor_returns_404_not_403", func(t *testing.T) {
		aliceSess, aliceCSRF := stack.loginWithEmailOTP(t, doc, alice.Email, pw)
		bobSess, bobCSRF := stack.loginWithEmailOTP(t, doc, bob.Email, pw)
		aliceHdr := map[string]string{httpapi.CSRFHeaderName: aliceCSRF}
		bobHdr := map[string]string{httpapi.CSRFHeaderName: bobCSRF}

		beginRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/me/passkeys/begin", nil, []*http.Cookie{aliceSess}, aliceHdr)
		if beginRec.Code != http.StatusOK {
			t.Fatalf("Alice passkey begin = %d", beginRec.Code)
		}
		regCk := findCookie(beginRec.Result().Cookies(), httpapi.PasskeyRegCookieName)
		challenge := extractCeremonyChallenge(t, beginRec.Body.Bytes())
		aliceDev := newVirtualPasskeyDevice(t)

		finishRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/me/passkeys/finish", map[string]any{
			"label":      "Alice Private Passkey",
			"credential": aliceDev.attestationPayload(t, challenge, testRPID, testRPOrigin, 1),
		}, []*http.Cookie{aliceSess, regCk}, aliceHdr)
		if finishRec.Code != http.StatusCreated {
			t.Fatalf("Alice passkey finish = %d, body=%s", finishRec.Code, finishRec.Body.String())
		}
		alicePasskeyID := assertMatchesOpenAPISchema(t, doc, "PasskeyItem", finishRec.Body.Bytes())["id"].(string)

		// Bob attempting to rename or delete Alice's passkey MUST receive 404 (never 403).
		bobRename := stack.doJSON(t, http.MethodPut, "/api/v1/auth/me/passkeys/"+alicePasskeyID, map[string]string{
			"label": "Hijacked by Bob",
		}, []*http.Cookie{bobSess}, bobHdr)
		if bobRename.Code != http.StatusNotFound {
			t.Fatalf("cross-user PUT /auth/me/passkeys/{aliceID} = %d, want 404 (body=%s)", bobRename.Code, bobRename.Body.String())
		}
		assertMatchesOpenAPISchema(t, doc, "ErrorResponse", bobRename.Body.Bytes())

		bobDelete := stack.doJSON(t, http.MethodDelete, "/api/v1/auth/me/passkeys/"+alicePasskeyID, nil, []*http.Cookie{bobSess}, bobHdr)
		if bobDelete.Code != http.StatusNotFound {
			t.Fatalf("cross-user DELETE /auth/me/passkeys/{aliceID} = %d, want 404 (body=%s)", bobDelete.Code, bobDelete.Body.String())
		}
		assertMatchesOpenAPISchema(t, doc, "ErrorResponse", bobDelete.Body.Bytes())

		// Alice's passkey remains intact with original label.
		aliceList := stack.doJSON(t, http.MethodGet, "/api/v1/auth/me/passkeys", nil, []*http.Cookie{aliceSess}, nil)
		if aliceList.Code != http.StatusOK {
			t.Fatalf("Alice GET /auth/me/passkeys = %d", aliceList.Code)
		}
		items := assertMatchesOpenAPISchema(t, doc, "PasskeyListResponse", aliceList.Body.Bytes())["passkeys"].([]any)
		if len(items) != 1 {
			t.Fatalf("expected Alice's passkey to remain intact, got %+v", items)
		}
	})

	t.Run("invalid_expired_and_replayed_otp_or_passkey_challenges_rejected", func(t *testing.T) {
		// 1. Wrong OTP code -> 401; immediate resend within 60s cooldown -> 429; expired OTP -> 401.
		loginRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email":    alice.Email,
			"password": pw,
		}, nil, nil)
		if loginRec.Code != http.StatusOK {
			t.Fatalf("POST /api/v1/auth/login = %d", loginRec.Code)
		}
		preCk := findCookie(loginRec.Result().Cookies(), httpapi.PreAuthCookieName)
		issuedCode := stack.mailer.lastCodeFor(t, alice.Email)
		wrongCode := "000000"
		if issuedCode == wrongCode {
			wrongCode = "999999"
		}

		badOTPRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{
			"code": wrongCode,
		}, []*http.Cookie{preCk}, nil)
		if badOTPRec.Code != http.StatusUnauthorized {
			t.Fatalf("wrong OTP code = %d, want 401", badOTPRec.Code)
		}
		assertMatchesOpenAPISchema(t, doc, "ErrorResponse", badOTPRec.Body.Bytes())

		cooldownRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/email/resend", nil, []*http.Cookie{preCk}, nil)
		if cooldownRec.Code != http.StatusTooManyRequests {
			t.Fatalf("early OTP resend = %d, want 429", cooldownRec.Code)
		}
		assertMatchesOpenAPISchema(t, doc, "ErrorResponse", cooldownRec.Body.Bytes())

		// Advance past 5m OTP TTL -> even the originally valid OTP code is rejected with 401.
		stack.clock.Advance(6 * time.Minute)
		expiredOTPRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{
			"code": issuedCode,
		}, []*http.Cookie{preCk}, nil)
		if expiredOTPRec.Code != http.StatusUnauthorized {
			t.Fatalf("expired OTP code = %d, want 401", expiredOTPRec.Code)
		}
		assertMatchesOpenAPISchema(t, doc, "ErrorResponse", expiredOTPRec.Body.Bytes())

		// 2. Consumed OTP challenge replay -> 401.
		replayLoginRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email":    bob.Email,
			"password": pw,
		}, nil, nil)
		bobPreCk := findCookie(replayLoginRec.Result().Cookies(), httpapi.PreAuthCookieName)
		bobCode := stack.mailer.lastCodeFor(t, bob.Email)
		firstVerify := stack.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{
			"code": bobCode,
		}, []*http.Cookie{bobPreCk}, nil)
		if firstVerify.Code != http.StatusOK {
			t.Fatalf("first Bob OTP verify = %d", firstVerify.Code)
		}
		replayVerify := stack.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{
			"code": bobCode,
		}, []*http.Cookie{bobPreCk}, nil)
		if replayVerify.Code != http.StatusUnauthorized {
			t.Fatalf("replayed OTP verify = %d, want 401", replayVerify.Code)
		}
		assertMatchesOpenAPISchema(t, doc, "ErrorResponse", replayVerify.Body.Bytes())

		// 3. Expired passkey registration challenge -> 401.
		aliceSess, aliceCSRF := stack.loginWithEmailOTP(t, doc, alice.Email, pw)
		aliceHdr := map[string]string{httpapi.CSRFHeaderName: aliceCSRF}
		regBegin := stack.doJSON(t, http.MethodPost, "/api/v1/auth/me/passkeys/begin", nil, []*http.Cookie{aliceSess}, aliceHdr)
		if regBegin.Code != http.StatusOK {
			t.Fatalf("passkey reg begin = %d", regBegin.Code)
		}
		regCk := findCookie(regBegin.Result().Cookies(), httpapi.PasskeyRegCookieName)
		regChal := extractCeremonyChallenge(t, regBegin.Body.Bytes())
		stack.clock.Advance(6 * time.Minute)

		tempDev := newVirtualPasskeyDevice(t)
		expiredReg := stack.doJSON(t, http.MethodPost, "/api/v1/auth/me/passkeys/finish", map[string]any{
			"label":      "Expired Reg Key",
			"credential": tempDev.attestationPayload(t, regChal, testRPID, testRPOrigin, 1),
		}, []*http.Cookie{aliceSess, regCk}, aliceHdr)
		if expiredReg.Code != http.StatusUnprocessableEntity {
			t.Fatalf("expired passkey registration = %d, want 422 per contract (body=%s)", expiredReg.Code, expiredReg.Body.String())
		}
		assertMatchesOpenAPISchema(t, doc, "ErrorResponse", expiredReg.Body.Bytes())

		// 4. Expired & wrong-origin passkey 2FA login challenge -> 401 (Alice already has a passkey from IDOR subtest).
		pkLogin1 := stack.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email":    alice.Email,
			"password": pw,
		}, nil, nil)
		pkPre1 := findCookie(pkLogin1.Result().Cookies(), httpapi.PreAuthCookieName)
		pkBegin1 := stack.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/passkey/begin", nil, []*http.Cookie{pkPre1}, nil)
		if pkBegin1.Code != http.StatusOK {
			t.Fatalf("passkey login begin = %d, body=%s", pkBegin1.Code, pkBegin1.Body.String())
		}
		pkCeremony1 := findCookie(pkBegin1.Result().Cookies(), httpapi.Passkey2FACookieName)
		pkChal1 := extractCeremonyChallenge(t, pkBegin1.Body.Bytes())

		// Wrong origin / unenrolled authenticator assertion before expiry -> 401.
		rogueDev := newVirtualPasskeyDevice(t)
		badAssert := stack.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/passkey/finish", map[string]any{
			"credential": rogueDev.assertionPayload(t, pkChal1, testRPID, "https://evil.example.com", 2),
		}, []*http.Cookie{pkPre1, pkCeremony1}, nil)
		if badAssert.Code != http.StatusUnauthorized {
			t.Fatalf("rogue/wrong-origin passkey assertion = %d, want 401 (body=%s)", badAssert.Code, badAssert.Body.String())
		}
		assertMatchesOpenAPISchema(t, doc, "ErrorResponse", badAssert.Body.Bytes())

		// Expired passkey login challenge -> 401.
		pkLogin2 := stack.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email":    alice.Email,
			"password": pw,
		}, nil, nil)
		pkPre2 := findCookie(pkLogin2.Result().Cookies(), httpapi.PreAuthCookieName)
		pkBegin2 := stack.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/passkey/begin", nil, []*http.Cookie{pkPre2}, nil)
		pkCeremony2 := findCookie(pkBegin2.Result().Cookies(), httpapi.Passkey2FACookieName)
		pkChal2 := extractCeremonyChallenge(t, pkBegin2.Body.Bytes())
		stack.clock.Advance(6 * time.Minute)

		expiredAssert := stack.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/passkey/finish", map[string]any{
			"credential": rogueDev.assertionPayload(t, pkChal2, testRPID, testRPOrigin, 2),
		}, []*http.Cookie{pkPre2, pkCeremony2}, nil)
		if expiredAssert.Code != http.StatusUnauthorized {
			t.Fatalf("expired passkey assertion = %d, want 401 (body=%s)", expiredAssert.Code, expiredAssert.Body.String())
		}
		assertMatchesOpenAPISchema(t, doc, "ErrorResponse", expiredAssert.Body.Bytes())
	})
}

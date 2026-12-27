package endpoint_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/reqid"
)

type auditRow struct {
	ActorKind    string
	ActorID      *string
	DepartmentID *string
	EventType    string
	EntityType   string
	EntityID     string
	RequestID    *string
	MetadataJSON string
}

func queryAuditRowsByType(t *testing.T, stack *endpointStack, eventType string) []auditRow {
	t.Helper()
	rows, err := stack.pool.Query(t.Context(), `
		SELECT actor_kind,
		       actor_id::text,
		       department_id::text,
		       event_type,
		       entity_type,
		       entity_id::text,
		       request_id::text,
		       metadata::text
		FROM audit_events
		WHERE event_type = $1
		ORDER BY id ASC
	`, eventType)
	if err != nil {
		t.Fatalf("query audit_events(%s): %v", eventType, err)
	}
	defer rows.Close()

	var out []auditRow
	for rows.Next() {
		var r auditRow
		if err := rows.Scan(
			&r.ActorKind,
			&r.ActorID,
			&r.DepartmentID,
			&r.EventType,
			&r.EntityType,
			&r.EntityID,
			&r.RequestID,
			&r.MetadataJSON,
		); err != nil {
			t.Fatalf("scan audit_events(%s): %v", eventType, err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate audit_events(%s): %v", eventType, err)
	}
	return out
}

func assertSingleAuditEvent(
	t *testing.T,
	stack *endpointStack,
	eventType string,
	wantActorKind string,
	wantActorID string,
	wantEntityType string,
	wantEntityID string,
	secrets []string,
) auditRow {
	t.Helper()
	rows := queryAuditRowsByType(t, stack, eventType)
	if len(rows) != 1 {
		t.Fatalf("audit_events(%s) count = %d, want 1 (rows=%+v)", eventType, len(rows), rows)
	}
	row := rows[0]
	if row.ActorKind != wantActorKind {
		t.Fatalf("audit_events(%s) actor_kind = %q, want %q", eventType, row.ActorKind, wantActorKind)
	}
	if wantActorID != "" {
		if row.ActorID == nil || *row.ActorID != wantActorID {
			t.Fatalf("audit_events(%s) actor_id = %v, want %q", eventType, row.ActorID, wantActorID)
		}
	}
	if row.EntityType != wantEntityType {
		t.Fatalf("audit_events(%s) entity_type = %q, want %q", eventType, row.EntityType, wantEntityType)
	}
	if wantEntityID != "" && row.EntityID != wantEntityID {
		t.Fatalf("audit_events(%s) entity_id = %q, want %q", eventType, row.EntityID, wantEntityID)
	}
	for _, secret := range secrets {
		if secret != "" && strings.Contains(row.MetadataJSON, secret) {
			t.Fatalf("audit_events(%s) metadata leaked secret %q: %s", eventType, secret, row.MetadataJSON)
		}
	}
	return row
}

func assertAuditRequestID(t *testing.T, row auditRow, rec *httptest.ResponseRecorder) {
	t.Helper()
	wantHdr := rec.Header().Get(echo.HeaderXRequestID)
	parsed, ok := reqid.Parse(wantHdr)
	if !ok || parsed != wantHdr {
		t.Fatalf("audit_events(%s) response X-Request-Id = %q, want canonical UUIDv4", row.EventType, wantHdr)
	}
	if row.RequestID == nil || *row.RequestID != wantHdr {
		t.Fatalf("audit_events(%s) request_id = %v, want response X-Request-Id %q", row.EventType, row.RequestID, wantHdr)
	}
}

func TestAuditEvents_AllReachableOperationsAndNoSecretLeakage(t *testing.T) {
	t.Parallel()
	stack := newEndpointStack(t)
	doc := loadOpenAPIDoc(t)

	const (
		adminPass    = "audit-admin-password-2026"
		userPass     = "audit-user-password-2026"
		newUserPass  = "audit-new-user-password-2026" //nolint:gosec // G101: synthetic endpoint test password.
		wrongPass    = "audit-wrong-password-2026"
		wrongCurPass = "audit-wrong-current-2026" //nolint:gosec // G101: synthetic endpoint test password.
	)

	dept := stack.seedDepartment(t, "AUD-HQ", "監査部", "Audit HQ")
	admin := stack.seedUser(t, "audit.admin@example.com", adminPass, "監査 管理者", "Audit Admin", dept.ID, org.TierDepartmentHead, "admin")
	target := stack.seedUser(t, "audit.user@example.com", userPass, "監査 一般", "Audit User", dept.ID, org.TierEmployee, "applicant")

	secrets := []string{adminPass, userPass, newUserPass, wrongPass, wrongCurPass}

	// 1. Failure path: wrong password -> auth.login_failed only (no auth.challenge_issued, no auth.login_succeeded).
	badLogin := stack.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email": target.Email, "password": wrongPass,
	}, nil, nil)
	requireStatus(t, badLogin, http.StatusUnauthorized, "wrong password login")
	assertAuditRequestID(t, assertSingleAuditEvent(t, stack, "auth.login_failed", "user", target.ID, "user", target.ID, secrets), badLogin)
	if got := queryAuditRowsByType(t, stack, "auth.challenge_issued"); len(got) != 0 {
		t.Fatalf("wrong password must not emit auth.challenge_issued, got %d", len(got))
	}
	if got := queryAuditRowsByType(t, stack, "auth.login_succeeded"); len(got) != 0 {
		t.Fatalf("wrong password must not emit auth.login_succeeded, got %d", len(got))
	}

	// 2. Login -> auth.challenge_issued; Resend -> auth.otp_resent; Verify -> auth.login_succeeded.
	loginRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email": target.Email, "password": userPass,
	}, nil, nil)
	requireStatus(t, loginRec, http.StatusOK, "target login")
	preCk := findCookie(loginRec.Result().Cookies(), httpapi.PreAuthCookieName)
	otp1 := stack.mailer.lastCodeFor(t, target.Email)
	secrets = append(secrets, otp1)

	assertAuditRequestID(t, assertSingleAuditEvent(t, stack, "auth.challenge_issued", "user", target.ID, "auth_challenge", "", secrets), loginRec)

	stack.clock.Advance(61 * time.Second)
	resendRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/email/resend", nil, []*http.Cookie{preCk}, nil)
	requireStatus(t, resendRec, http.StatusOK, "target resend OTP")
	otp2 := stack.mailer.lastCodeFor(t, target.Email)
	secrets = append(secrets, otp2)
	assertAuditRequestID(t, assertSingleAuditEvent(t, stack, "auth.otp_resent", "user", target.ID, "auth_challenge", "", secrets), resendRec)

	verifyRec := stack.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{
		"code": otp2,
	}, []*http.Cookie{preCk}, nil)
	requireStatus(t, verifyRec, http.StatusOK, "target verify OTP")
	userSessCk := findCookie(verifyRec.Result().Cookies(), httpapi.SessionCookieName)
	secrets = append(secrets, userSessCk.Value)

	meRec := stack.doJSON(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{userSessCk}, nil)
	requireStatus(t, meRec, http.StatusOK, "target /auth/me")
	userCSRF := assertMatchesOpenAPISchema(t, doc, "AuthMeResponse", meRec.Body.Bytes())["csrf_token"].(string)
	secrets = append(secrets, userCSRF)
	userHdr := map[string]string{httpapi.CSRFHeaderName: userCSRF}

	assertAuditRequestID(t, assertSingleAuditEvent(t, stack, "auth.login_succeeded", "user", target.ID, "session", "", secrets), verifyRec)

	// 3. Preferences update -> user.preferences_updated.
	prefRec := stack.doJSON(t, http.MethodPut, "/api/v1/auth/me/preferences", map[string]string{
		"locale": "en",
	}, []*http.Cookie{userSessCk}, userHdr)
	requireStatus(t, prefRec, http.StatusOK, "update preferences")
	assertAuditRequestID(t, assertSingleAuditEvent(t, stack, "user.preferences_updated", "user", target.ID, "user", target.ID, secrets), prefRec)

	// 4. Passkey register / rename / delete -> security.passkey_registered / updated / deleted.
	pkBegin := stack.doJSON(t, http.MethodPost, "/api/v1/auth/me/passkeys/begin", nil, []*http.Cookie{userSessCk}, userHdr)
	requireStatus(t, pkBegin, http.StatusOK, "passkey begin")
	pkRegCk := findCookie(pkBegin.Result().Cookies(), httpapi.PasskeyRegCookieName)
	dev := newVirtualPasskeyDevice(t)
	pkFinish := stack.doJSON(t, http.MethodPost, "/api/v1/auth/me/passkeys/finish", map[string]any{
		"label":      "Audit Key",
		"credential": dev.attestationPayload(t, extractCeremonyChallenge(t, pkBegin.Body.Bytes()), testRPID, testRPOrigin, 1),
	}, []*http.Cookie{userSessCk, pkRegCk}, userHdr)
	requireStatus(t, pkFinish, http.StatusCreated, "passkey finish")
	pkID := assertMatchesOpenAPISchema(t, doc, "PasskeyItem", pkFinish.Body.Bytes())["id"].(string)
	assertAuditRequestID(t, assertSingleAuditEvent(t, stack, "security.passkey_registered", "user", target.ID, "passkey", pkID, secrets), pkFinish)

	pkRename := stack.doJSON(t, http.MethodPut, "/api/v1/auth/me/passkeys/"+pkID, map[string]string{
		"label": "Audit Key Renamed",
	}, []*http.Cookie{userSessCk}, userHdr)
	requireStatus(t, pkRename, http.StatusOK, "passkey rename")
	assertAuditRequestID(t, assertSingleAuditEvent(t, stack, "security.passkey_updated", "user", target.ID, "passkey", pkID, secrets), pkRename)

	pkDel := stack.doJSON(t, http.MethodDelete, "/api/v1/auth/me/passkeys/"+pkID, nil, []*http.Cookie{userSessCk}, userHdr)
	requireStatus(t, pkDel, http.StatusNoContent, "passkey delete")
	assertAuditRequestID(t, assertSingleAuditEvent(t, stack, "security.passkey_deleted", "user", target.ID, "passkey", pkID, secrets), pkDel)

	// 5. Wrong current password -> auth.password_change_failed only (no auth.password_changed).
	badPW := stack.doJSON(t, http.MethodPut, "/api/v1/auth/me/password", map[string]string{
		"current_password": wrongCurPass,
		"new_password":     newUserPass,
	}, []*http.Cookie{userSessCk}, userHdr)
	requireStatus(t, badPW, http.StatusUnauthorized, "wrong current password")
	assertAuditRequestID(t, assertSingleAuditEvent(t, stack, "auth.password_change_failed", "user", target.ID, "user", target.ID, secrets), badPW)
	if got := queryAuditRowsByType(t, stack, "auth.password_changed"); len(got) != 0 {
		t.Fatalf("failed password change must not emit auth.password_changed, got %d", len(got))
	}

	// 6. Valid password change -> auth.password_changed.
	okPW := stack.doJSON(t, http.MethodPut, "/api/v1/auth/me/password", map[string]string{
		"current_password": userPass,
		"new_password":     newUserPass,
	}, []*http.Cookie{userSessCk}, userHdr)
	requireStatus(t, okPW, http.StatusNoContent, "valid password change")
	assertAuditRequestID(t, assertSingleAuditEvent(t, stack, "auth.password_changed", "user", target.ID, "user", target.ID, secrets), okPW)

	// 7. Logout -> auth.logout.
	logoutRec := stack.doJSON(t, http.MethodDelete, "/api/v1/auth/session", nil, []*http.Cookie{userSessCk}, userHdr)
	requireStatus(t, logoutRec, http.StatusNoContent, "logout")
	assertAuditRequestID(t, assertSingleAuditEvent(t, stack, "auth.logout", "user", target.ID, "session", "", secrets), logoutRec)

	// 8. Admin actions: sign in as admin and exercise department, user, security, and RBAC mutations.
	adminSessCk, adminCSRF := stack.loginWithEmailOTP(t, doc, admin.Email, adminPass)
	secrets = append(secrets, adminSessCk.Value, adminCSRF)
	adminHdr := map[string]string{httpapi.CSRFHeaderName: adminCSRF}

	// Department create / update / delete.
	deptCreate := stack.doJSON(t, http.MethodPost, "/api/v1/admin/departments", map[string]any{
		"code": "AUD-SUB", "name_ja": "監査課", "name_en": "Audit Section",
	}, []*http.Cookie{adminSessCk}, adminHdr)
	requireStatus(t, deptCreate, http.StatusCreated, "admin create department")
	subDeptID := assertMatchesOpenAPISchema(t, doc, "AdminDepartmentDetail", deptCreate.Body.Bytes())["id"].(string)
	deptCreatedRows := queryAuditRowsByType(t, stack, "admin.department_created")
	lastDeptCreated := deptCreatedRows[len(deptCreatedRows)-1]
	if lastDeptCreated.ActorKind != "user" || lastDeptCreated.ActorID == nil || *lastDeptCreated.ActorID != admin.ID || lastDeptCreated.EntityID != subDeptID {
		t.Fatalf("unexpected admin.department_created row: %+v", lastDeptCreated)
	}
	assertAuditRequestID(t, lastDeptCreated, deptCreate)

	deptUpdate := stack.doJSON(t, http.MethodPut, "/api/v1/admin/departments/"+subDeptID, map[string]any{
		"name_ja": "監査一課", "name_en": "Audit Section 1", "is_active": true,
	}, []*http.Cookie{adminSessCk}, adminHdr)
	requireStatus(t, deptUpdate, http.StatusOK, "admin update department")
	assertAuditRequestID(t, assertSingleAuditEvent(t, stack, "admin.department_updated", "user", admin.ID, "department", subDeptID, secrets), deptUpdate)

	deptDel := stack.doJSON(t, http.MethodDelete, "/api/v1/admin/departments/"+subDeptID, nil, []*http.Cookie{adminSessCk}, adminHdr)
	requireStatus(t, deptDel, http.StatusNoContent, "admin delete department")
	assertAuditRequestID(t, assertSingleAuditEvent(t, stack, "admin.department_deleted", "user", admin.ID, "department", subDeptID, secrets), deptDel)

	// User create / update / roles / sessions / passkeys / deactivate.
	uCreate := stack.doJSON(t, http.MethodPost, "/api/v1/admin/users", map[string]any{
		"email": "created.audit@example.com", "password": userPass,
		"display_name_ja": "作成 太郎", "display_name_en": "Created Taro",
		"department_id": dept.ID, "department_tier": "employee",
		"role_ids": []string{stack.roleIDByCode(t, "applicant")},
	}, []*http.Cookie{adminSessCk}, adminHdr)
	requireStatus(t, uCreate, http.StatusCreated, "admin create user")
	createdUID := assertMatchesOpenAPISchema(t, doc, "AdminUserDetail", uCreate.Body.Bytes())["id"].(string)
	// Note: seedUser also called CreateUser, so there are 3 admin.user_created rows; assert the HTTP-created one.
	createdRows := queryAuditRowsByType(t, stack, "admin.user_created")
	lastCreated := createdRows[len(createdRows)-1]
	if lastCreated.ActorKind != "user" || lastCreated.ActorID == nil || *lastCreated.ActorID != admin.ID || lastCreated.EntityID != createdUID {
		t.Fatalf("unexpected admin.user_created row: %+v", lastCreated)
	}
	assertAuditRequestID(t, lastCreated, uCreate)

	uUpdate := stack.doJSON(t, http.MethodPut, "/api/v1/admin/users/"+createdUID, map[string]any{
		"display_name_ja": "更新 太郎", "display_name_en": "Updated Taro",
		"department_id": dept.ID, "department_tier": "employee",
		"is_finance_approver": false, "is_active": true,
	}, []*http.Cookie{adminSessCk}, adminHdr)
	requireStatus(t, uUpdate, http.StatusOK, "admin update user")
	assertAuditRequestID(t, assertSingleAuditEvent(t, stack, "admin.user_updated", "user", admin.ID, "user", createdUID, secrets), uUpdate)

	// Role create / update / delete -> admin.role_saved (2 rows), admin.role_deleted (1 row).
	rCreate := stack.doJSON(t, http.MethodPost, "/api/v1/admin/rbac/roles", map[string]any{
		"code": "audit_custom", "name_ja": "監査カスタム", "name_en": "Audit Custom",
		"permissions": []string{"audit:read"},
	}, []*http.Cookie{adminSessCk}, adminHdr)
	requireStatus(t, rCreate, http.StatusCreated, "admin create role")
	customRoleID := assertMatchesOpenAPISchema(t, doc, "RoleDetail", rCreate.Body.Bytes())["id"].(string)
	assertAuditRequestID(t, assertSingleAuditEvent(t, stack, "admin.role_saved", "user", admin.ID, "role", customRoleID, secrets), rCreate)

	rUpdate := stack.doJSON(t, http.MethodPut, "/api/v1/admin/rbac/roles/"+customRoleID, map[string]any{
		"name_ja": "監査カスタム2", "name_en": "Audit Custom 2",
		"description_ja": "説明", "description_en": "Desc",
		"permissions": []string{"audit:read", "admin:docs"},
	}, []*http.Cookie{adminSessCk}, adminHdr)
	requireStatus(t, rUpdate, http.StatusOK, "admin update role")
	saved := queryAuditRowsByType(t, stack, "admin.role_saved")
	if len(saved) != 2 {
		t.Fatalf("expected 2 admin.role_saved rows after create+update, got %d", len(saved))
	}
	assertAuditRequestID(t, saved[1], rUpdate)

	uRoles := stack.doJSON(t, http.MethodPut, "/api/v1/admin/users/"+createdUID+"/roles", map[string]any{
		"role_ids": []string{customRoleID},
	}, []*http.Cookie{adminSessCk}, adminHdr)
	requireStatus(t, uRoles, http.StatusOK, "admin replace user roles")
	assertAuditRequestID(t, assertSingleAuditEvent(t, stack, "admin.user_roles_updated", "user", admin.ID, "user", createdUID, secrets), uRoles)

	// Clear role so role can be deleted.
	uRolesClear := stack.doJSON(t, http.MethodPut, "/api/v1/admin/users/"+createdUID+"/roles", map[string]any{
		"role_ids": []string{},
	}, []*http.Cookie{adminSessCk}, adminHdr)
	requireStatus(t, uRolesClear, http.StatusOK, "admin clear user roles")

	rDel := stack.doJSON(t, http.MethodDelete, "/api/v1/admin/rbac/roles/"+customRoleID, nil, []*http.Cookie{adminSessCk}, adminHdr)
	requireStatus(t, rDel, http.StatusNoContent, "admin delete role")
	assertAuditRequestID(t, assertSingleAuditEvent(t, stack, "admin.role_deleted", "user", admin.ID, "role", customRoleID, secrets), rDel)

	uSessRevoke := stack.doJSON(t, http.MethodDelete, "/api/v1/admin/users/"+createdUID+"/sessions", nil, []*http.Cookie{adminSessCk}, adminHdr)
	requireStatus(t, uSessRevoke, http.StatusOK, "admin revoke user sessions")
	assertAuditRequestID(t, assertSingleAuditEvent(t, stack, "security.sessions_revoked", "user", admin.ID, "user", createdUID, secrets), uSessRevoke)

	uPkReset := stack.doJSON(t, http.MethodDelete, "/api/v1/admin/users/"+createdUID+"/passkeys", nil, []*http.Cookie{adminSessCk}, adminHdr)
	requireStatus(t, uPkReset, http.StatusOK, "admin reset user passkeys")
	assertAuditRequestID(t, assertSingleAuditEvent(t, stack, "security.passkeys_reset", "user", admin.ID, "user", createdUID, secrets), uPkReset)

	uDeact := stack.doJSON(t, http.MethodDelete, "/api/v1/admin/users/"+createdUID, nil, []*http.Cookie{adminSessCk}, adminHdr)
	requireStatus(t, uDeact, http.StatusNoContent, "admin deactivate user")
	row := assertSingleAuditEvent(t, stack, "admin.user_deactivated", "user", admin.ID, "user", createdUID, secrets)
	assertAuditRequestID(t, row, uDeact)

	// Tier label overrides -> admin.tier_labels_updated.
	tierRec := stack.doJSON(t, http.MethodPut, "/api/v1/admin/tier-labels", map[string]any{
		"version": 1,
		"manager": map[string]any{"ja": "チーム長", "en": "Team Lead"},
	}, []*http.Cookie{adminSessCk}, adminHdr)
	requireStatus(t, tierRec, http.StatusOK, "admin update tier labels")
	tierRow := assertSingleAuditEvent(t, stack, "admin.tier_labels_updated", "user", admin.ID, "system_config", "", secrets)
	assertAuditRequestID(t, tierRow, tierRec)
	if !strings.Contains(tierRow.MetadataJSON, `"Team Lead"`) || !strings.Contains(tierRow.MetadataJSON, `"チーム長"`) {
		t.Fatalf("admin.tier_labels_updated metadata missing persisted overrides: %s", tierRow.MetadataJSON)
	}
}

func TestDeactivateUser_KillsLiveSessionWithoutPriorRevoke(t *testing.T) {
	t.Parallel()
	stack := newEndpointStack(t)
	doc := loadOpenAPIDoc(t)

	const (
		adminPass = "deact-admin-password-2026"
		userPass  = "deact-user-password-2026" //nolint:gosec // G101: synthetic endpoint test password.
	)

	dept := stack.seedDepartment(t, "DEACT", "総務部", "General Affairs")
	admin := stack.seedUser(t, "deact.admin@example.com", adminPass, "総務 管理者", "GA Admin", dept.ID, org.TierDepartmentHead, "admin")
	victim := stack.seedUser(t, "deact.victim@example.com", userPass, "総務 社員", "GA Employee", dept.ID, org.TierEmployee, "applicant")

	// 1. Victim logs in fully and holds a live session cookie.
	victimSessCk, _ := stack.loginWithEmailOTP(t, doc, victim.Email, userPass)
	if me := stack.doJSON(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{victimSessCk}, nil); me.Code != http.StatusOK {
		t.Fatalf("victim /auth/me before deactivation = %d, want 200", me.Code)
	}

	// 2. Admin deactivates victim directly via DELETE /api/v1/admin/users/{userId} (NO prior /sessions revoke).
	adminSessCk, adminCSRF := stack.loginWithEmailOTP(t, doc, admin.Email, adminPass)
	deact := stack.doJSON(t, http.MethodDelete, "/api/v1/admin/users/"+victim.ID, nil,
		[]*http.Cookie{adminSessCk}, map[string]string{httpapi.CSRFHeaderName: adminCSRF})
	requireStatus(t, deact, http.StatusNoContent, "DELETE /admin/users/{victim}")

	// 3. Victim's SAME live cookie immediately gets 401 on GET /api/v1/auth/me.
	afterMe := stack.doJSON(t, http.MethodGet, "/api/v1/auth/me", nil, []*http.Cookie{victimSessCk}, nil)
	requireStatus(t, afterMe, http.StatusUnauthorized, "victim /auth/me after deactivation")
	assertMatchesOpenAPISchema(t, doc, "ErrorResponse", afterMe.Body.Bytes())

	// 4. Fresh login with the correct password is rejected (401) per OpenAPI contract.
	relogin := stack.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email": victim.Email, "password": userPass,
	}, nil, nil)
	requireStatus(t, relogin, http.StatusUnauthorized, "deactivated user login")
	assertMatchesOpenAPISchema(t, doc, "ErrorResponse", relogin.Body.Bytes())

	// 5. All session rows for victim are revoked in PostgreSQL.
	var activeCount int
	if err := stack.pool.QueryRow(t.Context(), `
		SELECT count(*) FROM sessions WHERE user_id = $1::uuid AND revoked_at IS NULL
	`, victim.ID).Scan(&activeCount); err != nil {
		t.Fatalf("query sessions for deactivated user: %v", err)
	}
	if activeCount != 0 {
		t.Fatalf("expected 0 unrevoked sessions for deactivated user, got %d", activeCount)
	}
}

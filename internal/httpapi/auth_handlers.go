package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
)

// LoginFlow executes primary email/password verification and 2fa_pending challenge issuance.
type LoginFlow interface {
	Login(ctx context.Context, email, password string) (auth.LoginResult, error)
}

// EmailOTPFlow verifies and resends 6-digit Email OTP 2FA codes.
type EmailOTPFlow interface {
	VerifyEmailOTP(ctx context.Context, in auth.VerifyEmailOTPInput) (auth.SessionIssued, error)
	ResendEmailOTP(ctx context.Context, preTok auth.PreAuthToken) (auth.ResendOTPResult, error)
}

// PasskeyLoginFlow orchestrates WebAuthn Passkey 2FA assertion ceremonies.
type PasskeyLoginFlow interface {
	BeginPasskeyLogin(ctx context.Context, preTok auth.PreAuthToken) (auth.PasskeyCeremonyBegin, error)
	FinishPasskeyLogin(ctx context.Context, in auth.FinishPasskeyLoginInput) (auth.SessionIssued, error)
}

// PasskeyRegistrationFlow orchestrates authenticated self-service Passkey registration ceremonies.
type PasskeyRegistrationFlow interface {
	BeginPasskeyRegistration(ctx context.Context, userID string) (auth.PasskeyCeremonyBegin, error)
	FinishPasskeyRegistration(ctx context.Context, in auth.FinishPasskeyRegistrationInput) (auth.PasskeyCredential, error)
}

// AccountFlow loads active caller profiles and orchestrates verified password changes.
type AccountFlow interface {
	GetActiveProfile(ctx context.Context, userID string) (auth.AuthenticatedProfile, error)
	ChangePassword(ctx context.Context, in auth.ChangePasswordInput) error
}

// SessionRevoker revokes an active session on logout.
type SessionRevoker interface {
	RevokeSession(ctx context.Context, sessionID, actorID string) error
}

// PreferencesUpdater persists a user's UI locale preference.
type PreferencesUpdater interface {
	UpdateUserPreferences(ctx context.Context, userID, locale string) (time.Time, error)
}

// PasskeyLister lists a user's enrolled WebAuthn credentials.
type PasskeyLister interface {
	ListPasskeysByUser(ctx context.Context, userID string) ([]auth.PasskeyCredential, error)
}

// PasskeyMutator renames and deletes owner-scoped WebAuthn credentials.
type PasskeyMutator interface {
	UpdatePasskeyLabelForUser(ctx context.Context, userID, passkeyID, label string) (auth.PasskeyCredential, error)
	DeletePasskeyForUser(ctx context.Context, userID, passkeyID string) error
}

// AdminUserSecurityStore revokes all sessions or resets all passkeys for a target user.
type AdminUserSecurityStore interface {
	AdminRevokeUserSessions(ctx context.Context, targetUserID, actorID string) (int, error)
	AdminResetUserPasskeys(ctx context.Context, targetUserID, actorID string) (int, error)
}

// AuthSingleCallStore groups the single-call auth persistence methods satisfied directly by *store.AuthStore.
type AuthSingleCallStore interface {
	SessionRevoker
	PreferencesUpdater
	PasskeyLister
	PasskeyMutator
	AdminUserSecurityStore
}

// OrgSingleCallStore groups the single-call org persistence methods satisfied directly by *store.OrgStore.
type OrgSingleCallStore interface {
	ActiveDepartmentLister
	AdminDepartmentReader
	AdminDepartmentWriter
	UserDirectoryLister
	AdminUserReader
	AdminUserWriter
	PermissionLister
	AdminRoleReader
	AdminRoleWriter
}

// Handler translates HTTP transport requests/responses to narrow domain service and store calls.
type Handler struct {
	env string

	// Auth multi-step orchestration flows (satisfied by *auth.Service).
	Login        LoginFlow
	OTP          EmailOTPFlow
	PasskeyLogin PasskeyLoginFlow
	PasskeyReg   PasskeyRegistrationFlow
	Account      AccountFlow

	// Auth single-call persistence dependencies (satisfied directly by *store.AuthStore).
	Sessions      SessionRevoker
	Preferences   PreferencesUpdater
	PasskeyList   PasskeyLister
	PasskeyManage PasskeyMutator
	UserSecurity  AdminUserSecurityStore

	// Org multi-step orchestration flows (satisfied by *org.Service).
	UserProvision UserProvisioner
	UserRoles     UserRoleAssigner

	// Org single-call persistence dependencies (satisfied directly by *store.OrgStore).
	ActiveDepts    ActiveDepartmentLister
	AdminDeptRead  AdminDepartmentReader
	AdminDeptWrite AdminDepartmentWriter
	UserDirectory  UserDirectoryLister
	AdminUserRead  AdminUserReader
	AdminUserWrite AdminUserWriter
	Permissions    PermissionLister
	AdminRoleRead  AdminRoleReader
	AdminRoleWrite AdminRoleWriter
}

// NewHandler wires concrete *auth.Service, *org.Service, and single-call stores into Handler's narrow fields.
func NewHandler(
	authSvc *auth.Service,
	authStore AuthSingleCallStore,
	orgSvc *org.Service,
	orgStore OrgSingleCallStore,
) *Handler {
	h := &Handler{}
	if authSvc != nil {
		h.Login = authSvc
		h.OTP = authSvc
		h.PasskeyLogin = authSvc
		h.PasskeyReg = authSvc
		h.Account = authSvc
	}
	if authStore != nil {
		h.Sessions = authStore
		h.Preferences = authStore
		h.PasskeyList = authStore
		h.PasskeyManage = authStore
		h.UserSecurity = authStore
	}
	if orgSvc != nil {
		h.UserProvision = orgSvc
		h.UserRoles = orgSvc
	}
	if orgStore != nil {
		h.ActiveDepts = orgStore
		h.AdminDeptRead = orgStore
		h.AdminDeptWrite = orgStore
		h.UserDirectory = orgStore
		h.AdminUserRead = orgStore
		h.AdminUserWrite = orgStore
		h.Permissions = orgStore
		h.AdminRoleRead = orgStore
		h.AdminRoleWrite = orgStore
	}
	return h
}

func (h *Handler) hasAuthRoutes() bool {
	return h.Login != nil ||
		h.OTP != nil ||
		h.PasskeyLogin != nil ||
		h.PasskeyReg != nil ||
		h.Account != nil ||
		h.Sessions != nil ||
		h.Preferences != nil ||
		h.PasskeyList != nil ||
		h.PasskeyManage != nil
}

func (h *Handler) hasOrgRoutes() bool {
	return h.UserProvision != nil ||
		h.UserRoles != nil ||
		h.ActiveDepts != nil ||
		h.AdminDeptRead != nil ||
		h.AdminDeptWrite != nil ||
		h.UserDirectory != nil ||
		h.AdminUserRead != nil ||
		h.AdminUserWrite != nil ||
		h.Permissions != nil ||
		h.AdminRoleRead != nil ||
		h.AdminRoleWrite != nil ||
		h.UserSecurity != nil
}

func registerAuthRoutes(v1 *echo.Group, h *Handler, sessionGuard, csrfGuard echo.MiddlewareFunc) {
	// Pre-auth endpoints (public or preAuthCookie — no full session yet).
	v1.POST("/auth/login", h.login)
	v1.POST("/auth/2fa/email/verify", h.verifyEmailOTP)
	v1.POST("/auth/2fa/email/resend", h.resendEmailOTP)
	v1.POST("/auth/2fa/passkey/begin", h.beginPasskeyLogin)
	v1.POST("/auth/2fa/passkey/finish", h.finishPasskeyLogin)

	// Authenticated session endpoints.
	authed := v1.Group("/auth", sessionGuard, csrfGuard)
	authed.DELETE("/session", h.logout)
	authed.GET("/me", h.getMe)
	authed.PUT("/me/preferences", h.updatePreferences)
	authed.PUT("/me/password", h.updatePassword)

	// Self-service Passkeys (§2.2).
	authed.GET("/me/passkeys", h.listMyPasskeys)
	authed.POST("/me/passkeys/begin", h.beginPasskeyRegistration)
	authed.POST("/me/passkeys/finish", h.finishPasskeyRegistration)
	authed.PUT("/me/passkeys/:passkeyId", h.updateMyPasskeyLabel)
	authed.DELETE("/me/passkeys/:passkeyId", h.deleteMyPasskey)
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r loginReq) Validate() error {
	email := strings.TrimSpace(r.Email)
	if email == "" || !strings.Contains(email, "@") {
		return &ValidationError{Field: "email", Message: "valid email is required"}
	}
	if r.Password == "" {
		return &ValidationError{Field: "password", Message: "password is required"}
	}
	return nil
}

type loginChallengeResp struct {
	Status           string        `json:"status"`
	AvailableMethods []auth.Method `json:"available_methods"`
	EmailOTPSent     bool          `json:"email_otp_sent"`
	ExpiresAt        time.Time     `json:"expires_at"`
}

func (h *Handler) login(c *echo.Context) error {
	if h.Login == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "login unavailable")
	}
	var req loginReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := req.Validate(); err != nil {
		return err
	}
	res, err := h.Login.Login(c.Request().Context(), req.Email, req.Password)
	if err != nil {
		return err
	}
	writeCookie(c, h.env, PreAuthCookieName, string(res.PreAuthToken), preAuthCookiePath, res.ExpiresAt, res.IssuedAt)
	return c.JSON(http.StatusOK, loginChallengeResp{
		Status:           "2fa_pending",
		AvailableMethods: res.AvailableMethods,
		EmailOTPSent:     res.EmailOTPSent,
		ExpiresAt:        res.ExpiresAt,
	})
}

type verifyEmailOTPReq struct {
	Code string `json:"code"`
}

func (r verifyEmailOTPReq) Validate() error {
	trimmed := strings.TrimSpace(r.Code)
	if len(trimmed) != 6 {
		return &ValidationError{Field: "code", Message: "must be a 6-digit numeric code"}
	}
	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] < '0' || trimmed[i] > '9' {
			return &ValidationError{Field: "code", Message: "must be a 6-digit numeric code"}
		}
	}
	return nil
}

type authCompleteResp struct {
	Authenticated bool        `json:"authenticated"`
	AuthMethod    auth.Method `json:"auth_method"`
}

func (h *Handler) verifyEmailOTP(c *echo.Context) error {
	if h.OTP == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "otp unavailable")
	}
	preTok, err := readPreAuthCookie(c, PreAuthCookieName)
	if err != nil {
		return err
	}
	var req verifyEmailOTPReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := req.Validate(); err != nil {
		return err
	}
	issued, err := h.OTP.VerifyEmailOTP(c.Request().Context(), auth.VerifyEmailOTPInput{
		PreAuthToken: preTok,
		Code:         req.Code,
		UserAgent:    c.Request().UserAgent(),
		IPAddress:    c.RealIP(),
	})
	if err != nil {
		return err
	}
	clearCookie(c, h.env, PreAuthCookieName, preAuthCookiePath)
	clearCookie(c, h.env, Passkey2FACookieName, passkey2FACookiePath)
	writeSessionCookie(c, h.env, issued)
	return c.JSON(http.StatusOK, authCompleteResp{
		Authenticated: true,
		AuthMethod:    issued.AuthMethod,
	})
}

type resendEmailOTPResp struct {
	EmailOTPSent      bool      `json:"email_otp_sent"`
	ExpiresAt         time.Time `json:"expires_at"`
	ResendAvailableAt time.Time `json:"resend_available_at"`
}

func (h *Handler) resendEmailOTP(c *echo.Context) error {
	if h.OTP == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "otp unavailable")
	}
	preTok, err := readPreAuthCookie(c, PreAuthCookieName)
	if err != nil {
		return err
	}
	res, err := h.OTP.ResendEmailOTP(c.Request().Context(), preTok)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, resendEmailOTPResp{
		EmailOTPSent:      res.EmailOTPSent,
		ExpiresAt:         res.ExpiresAt,
		ResendAvailableAt: res.ResendAvailableAt,
	})
}

type webAuthnOptionsResp struct {
	Options map[string]any `json:"options"`
}

func (h *Handler) beginPasskeyLogin(c *echo.Context) error {
	if h.PasskeyLogin == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "passkeys unavailable")
	}
	preTok, err := readPreAuthCookie(c, PreAuthCookieName)
	if err != nil {
		return err
	}
	begin, err := h.PasskeyLogin.BeginPasskeyLogin(c.Request().Context(), preTok)
	if err != nil {
		return err
	}
	optsMap, err := unmarshalOptionsMap(begin.OptionsJSON)
	if err != nil {
		return err
	}
	// Keep ringi_2fa_pending intact so Email OTP fallback remains usable (US-01 AC #3).
	writeCookie(c, h.env, Passkey2FACookieName, string(begin.CeremonyToken), passkey2FACookiePath, begin.ExpiresAt, begin.IssuedAt)
	return c.JSON(http.StatusOK, webAuthnOptionsResp{Options: optsMap})
}

type webAuthnAssertionReq struct {
	Credential map[string]any `json:"credential"`
}

func (r webAuthnAssertionReq) Validate() error {
	if len(r.Credential) == 0 {
		return &ValidationError{Field: "credential", Message: "credential assertion object is required"}
	}
	return nil
}

func (h *Handler) finishPasskeyLogin(c *echo.Context) error {
	if h.PasskeyLogin == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "passkeys unavailable")
	}
	preTok, err := readPreAuthCookie(c, PreAuthCookieName)
	if err != nil {
		return err
	}
	var req webAuthnAssertionReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := req.Validate(); err != nil {
		return err
	}
	credJSON, err := json.Marshal(req.Credential)
	if err != nil {
		return &ValidationError{Field: "credential", Message: "invalid credential payload"}
	}
	ceremonyTok, _ := readCookieValue(c.Request(), Passkey2FACookieName)

	issued, err := h.PasskeyLogin.FinishPasskeyLogin(c.Request().Context(), auth.FinishPasskeyLoginInput{
		PreAuthToken:  preTok,
		CeremonyToken: auth.PreAuthToken(strings.TrimSpace(ceremonyTok)),
		AssertionJSON: credJSON,
		UserAgent:     c.Request().UserAgent(),
		IPAddress:     c.RealIP(),
	})
	if err != nil {
		return err
	}
	clearCookie(c, h.env, PreAuthCookieName, preAuthCookiePath)
	clearCookie(c, h.env, Passkey2FACookieName, passkey2FACookiePath)
	writeSessionCookie(c, h.env, issued)
	return c.JSON(http.StatusOK, authCompleteResp{
		Authenticated: true,
		AuthMethod:    issued.AuthMethod,
	})
}

func (h *Handler) logout(c *echo.Context) error {
	if h.Sessions == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "sessions unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	if err := h.Sessions.RevokeSession(c.Request().Context(), p.SessionID, p.UserID); err != nil {
		return err
	}
	clearCookie(c, h.env, SessionCookieName, sessionCookiePath)
	return c.NoContent(http.StatusNoContent)
}

type authMeResp struct {
	ID                string           `json:"id"`
	Email             string           `json:"email"`
	DisplayNameJA     string           `json:"display_name_ja"`
	DisplayNameEN     string           `json:"display_name_en"`
	DepartmentID      string           `json:"department_id"`
	DepartmentCode    string           `json:"department_code"`
	DepartmentNameJA  string           `json:"department_name_ja"`
	DepartmentNameEN  string           `json:"department_name_en"`
	DepartmentTier    org.Tier         `json:"department_tier"`
	IsFinanceApprover bool             `json:"is_finance_approver"`
	Locale            string           `json:"locale"`
	Roles             []string         `json:"roles"`
	Permissions       []org.Permission `json:"permissions"`
	AuthMethod        auth.Method      `json:"auth_method"`
	PasskeyCount      int              `json:"passkey_count"`
	CSRFToken         string           `json:"csrf_token"`
}

func (h *Handler) getMe(c *echo.Context) error {
	if h.Account == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "account unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	profile, err := h.Account.GetActiveProfile(c.Request().Context(), p.UserID)
	if err != nil {
		return err
	}
	roles := profile.Roles
	if roles == nil {
		roles = []string{}
	}
	perms := profile.Permissions
	if perms == nil {
		perms = []org.Permission{}
	}
	return c.JSON(http.StatusOK, authMeResp{
		ID:                profile.ID,
		Email:             profile.Email,
		DisplayNameJA:     profile.DisplayNameJA,
		DisplayNameEN:     profile.DisplayNameEN,
		DepartmentID:      profile.DepartmentID,
		DepartmentCode:    profile.DepartmentCode,
		DepartmentNameJA:  profile.DepartmentNameJA,
		DepartmentNameEN:  profile.DepartmentNameEN,
		DepartmentTier:    profile.Tier,
		IsFinanceApprover: profile.IsFinanceApprover,
		Locale:            profile.Locale,
		Roles:             roles,
		Permissions:       perms,
		AuthMethod:        p.AuthMethod,
		PasskeyCount:      profile.PasskeyCount,
		CSRFToken:         p.CSRFToken,
	})
}

type updatePreferencesReq struct {
	Locale string `json:"locale"`
}

func (r updatePreferencesReq) Validate() error {
	if r.Locale != "ja" && r.Locale != "en" {
		return &ValidationError{Field: "locale", Message: "must be ja or en"}
	}
	return nil
}

type userPreferencesResp struct {
	Locale    string    `json:"locale"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (h *Handler) updatePreferences(c *echo.Context) error {
	if h.Preferences == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "preferences unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	var req updatePreferencesReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := req.Validate(); err != nil {
		return err
	}
	updatedAt, err := h.Preferences.UpdateUserPreferences(c.Request().Context(), p.UserID, req.Locale)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, userPreferencesResp{
		Locale:    req.Locale,
		UpdatedAt: updatedAt,
	})
}

type updatePasswordReq struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (r updatePasswordReq) Validate() error {
	if r.CurrentPassword == "" {
		return &ValidationError{Field: "current_password", Message: "current_password is required"}
	}
	return auth.ValidateNewPassword(r.NewPassword)
}

func (h *Handler) updatePassword(c *echo.Context) error {
	if h.Account == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "account unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	var req updatePasswordReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := req.Validate(); err != nil {
		return err
	}
	if err := h.Account.ChangePassword(c.Request().Context(), auth.ChangePasswordInput{
		UserID:           p.UserID,
		CurrentSessionID: p.SessionID,
		CurrentPassword:  req.CurrentPassword,
		NewPassword:      req.NewPassword,
	}); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

type passkeyItemView struct {
	ID             string     `json:"id"`
	Label          string     `json:"label"`
	Transports     []string   `json:"transports"`
	BackupEligible bool       `json:"backup_eligible"`
	BackupState    bool       `json:"backup_state"`
	LastUsedAt     *time.Time `json:"last_used_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

func toPasskeyItemView(cred auth.PasskeyCredential) passkeyItemView {
	transports := cred.Transports
	if transports == nil {
		transports = []string{}
	}
	return passkeyItemView{
		ID:             cred.ID,
		Label:          cred.Label,
		Transports:     transports,
		BackupEligible: cred.BackupEligible,
		BackupState:    cred.BackupState,
		LastUsedAt:     cred.LastUsedAt,
		CreatedAt:      cred.CreatedAt,
	}
}

func (h *Handler) listMyPasskeys(c *echo.Context) error {
	if h.PasskeyList == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "passkeys unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	creds, err := h.PasskeyList.ListPasskeysByUser(c.Request().Context(), p.UserID)
	if err != nil {
		return err
	}
	items := make([]passkeyItemView, 0, len(creds))
	for _, cred := range creds {
		items = append(items, toPasskeyItemView(cred))
	}
	return c.JSON(http.StatusOK, map[string]any{"passkeys": items})
}

func (h *Handler) beginPasskeyRegistration(c *echo.Context) error {
	if h.PasskeyReg == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "passkeys unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	begin, err := h.PasskeyReg.BeginPasskeyRegistration(c.Request().Context(), p.UserID)
	if err != nil {
		return err
	}
	optsMap, err := unmarshalOptionsMap(begin.OptionsJSON)
	if err != nil {
		return err
	}
	writeCookie(c, h.env, PasskeyRegCookieName, string(begin.CeremonyToken), passkeyRegCookiePath, begin.ExpiresAt, begin.IssuedAt)
	return c.JSON(http.StatusOK, webAuthnOptionsResp{Options: optsMap})
}

type passkeyRegFinishReq struct {
	Label      string         `json:"label"`
	Credential map[string]any `json:"credential"`
}

func (r passkeyRegFinishReq) Validate() error {
	if _, err := auth.ValidatePasskeyLabel(r.Label); err != nil {
		return err
	}
	if len(r.Credential) == 0 {
		return &ValidationError{Field: "credential", Message: "credential attestation object is required"}
	}
	return nil
}

func (h *Handler) finishPasskeyRegistration(c *echo.Context) error {
	if h.PasskeyReg == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "passkeys unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	var req passkeyRegFinishReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := req.Validate(); err != nil {
		return err
	}
	credJSON, err := json.Marshal(req.Credential)
	if err != nil {
		return &ValidationError{Field: "credential", Message: "invalid credential payload"}
	}
	ceremonyTok, _ := readCookieValue(c.Request(), PasskeyRegCookieName)

	saved, err := h.PasskeyReg.FinishPasskeyRegistration(c.Request().Context(), auth.FinishPasskeyRegistrationInput{
		UserID:          p.UserID,
		CeremonyToken:   auth.PreAuthToken(strings.TrimSpace(ceremonyTok)),
		Label:           req.Label,
		AttestationJSON: credJSON,
	})
	if err != nil {
		return err
	}
	clearCookie(c, h.env, PasskeyRegCookieName, passkeyRegCookiePath)
	return c.JSON(http.StatusCreated, toPasskeyItemView(saved))
}

type updatePasskeyLabelReq struct {
	Label string `json:"label"`
}

func (r updatePasskeyLabelReq) Validate() error {
	_, err := auth.ValidatePasskeyLabel(r.Label)
	return err
}

func (h *Handler) updateMyPasskeyLabel(c *echo.Context) error {
	if h.PasskeyManage == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "passkeys unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	var req updatePasskeyLabelReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := req.Validate(); err != nil {
		return err
	}
	updated, err := h.PasskeyManage.UpdatePasskeyLabelForUser(c.Request().Context(), p.UserID, c.Param("passkeyId"), req.Label)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toPasskeyItemView(updated))
}

func (h *Handler) deleteMyPasskey(c *echo.Context) error {
	if h.PasskeyManage == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "passkeys unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	if err := h.PasskeyManage.DeletePasskeyForUser(c.Request().Context(), p.UserID, c.Param("passkeyId")); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func readPreAuthCookie(c *echo.Context, name string) (auth.PreAuthToken, error) {
	ck, err := c.Request().Cookie(name)
	if err != nil || strings.TrimSpace(ck.Value) == "" {
		return "", auth.ErrUnauthenticated
	}
	return auth.PreAuthToken(strings.TrimSpace(ck.Value)), nil
}

func unmarshalOptionsMap(raw []byte) (map[string]any, error) {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("unmarshal webauthn options: %w", err)
	}
	return m, nil
}

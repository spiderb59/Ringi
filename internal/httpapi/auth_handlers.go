package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
)

const nilAuditEntityID = "00000000-0000-0000-0000-000000000000"

// Store-level conflict and reference sentinels returned by AuthBackend and OrgBackend implementations.
var (
	ErrConflict                   = errorString("conflict")
	ErrDuplicateEmail             = errorString("email already exists")
	ErrDuplicateDepartmentCode    = errorString("department code already exists")
	ErrDuplicateRoleCode          = errorString("role code already exists")
	ErrDuplicatePasskeyCredential = errorString("passkey credential already registered")
	ErrInvalidReference           = errorString("invalid reference")
)

type errorString string

func (e errorString) Error() string { return string(e) }

// AuditEntry describes an append-only audit_events record emitted from HTTP auth/security handlers.
type AuditEntry struct {
	ActorID      string
	OnBehalfOfID string
	DepartmentID string
	RequestID    string
	EventType    string
	EntityType   string
	EntityID     string
	Metadata     map[string]any
}

// AuthUserRecord holds credentials and 2FA enrolment state loaded during primary login.
type AuthUserRecord struct {
	ID            string
	Email         string
	PasswordHash  string
	DisplayNameJA string
	DisplayNameEN string
	DepartmentID  string
	Tier          org.Tier
	Locale        string
	IsActive      bool
	PasskeyCount  int
}

// AuthenticatedProfile holds the full caller context for session authentication and GET /api/v1/auth/me.
type AuthenticatedProfile struct {
	ID                string
	Email             string
	DisplayNameJA     string
	DisplayNameEN     string
	DepartmentID      string
	DepartmentCode    string
	DepartmentNameJA  string
	DepartmentNameEN  string
	Tier              org.Tier
	IsFinanceApprover bool
	Locale            string
	IsActive          bool
	Roles             []string
	Permissions       []org.Permission
	PasskeyCount      int
}

// AuthBackend is the narrow consumer-side persistence interface required by Unit 2 auth and passkey handlers.
type AuthBackend interface {
	RecordAuditEvent(ctx context.Context, entry AuditEntry) error
	GetAuthUserByEmail(ctx context.Context, email string) (AuthUserRecord, error)
	GetAuthenticatedProfile(ctx context.Context, userID string) (AuthenticatedProfile, error)

	CreateEmailOTPChallenge(ctx context.Context, ch auth.Challenge) error
	GetEmailOTPChallengeByToken(ctx context.Context, token auth.PreAuthToken) (auth.Challenge, error)
	RecordFailedOTPAttempt(ctx context.Context, challengeID, actorID string, meta map[string]any) (int, int, error)
	SaveRotatedEmailOTPChallenge(ctx context.Context, ch auth.Challenge) error

	CreatePasskeyChallenge(ctx context.Context, ch auth.PasskeyChallenge) error
	GetPasskeyChallengeByToken(ctx context.Context, token auth.PreAuthToken, wantKind auth.ChallengeKind) (auth.PasskeyChallenge, error)
	GetLatestPasskeyChallengeForUser(ctx context.Context, userID string, wantKind auth.ChallengeKind) (auth.PasskeyChallenge, error)

	ConsumeChallengeAndCreateSession(ctx context.Context, challengeID string, sess auth.Session, departmentID string) (auth.Session, error)
	CompletePasskeyLoginAndCreateSession(ctx context.Context, challengeID string, res auth.PasskeyLoginResult, sess auth.Session, departmentID string) (auth.Session, error)
	CompletePasskeyRegistration(ctx context.Context, challengeID string, cred auth.PasskeyCredential) (auth.PasskeyCredential, error)

	GetSessionByToken(ctx context.Context, rawToken string) (auth.Session, bool, error)
	TouchSession(ctx context.Context, sessionID string) error
	RevokeSession(ctx context.Context, sessionID, actorID string) error

	ChangeUserPassword(ctx context.Context, userID, currentSessionID, newPasswordHash string) (int, error)
	UpdateUserPreferences(ctx context.Context, userID, locale string) (time.Time, error)

	ListPasskeysByUser(ctx context.Context, userID string) ([]auth.PasskeyCredential, error)
	UpdatePasskeyLabelForUser(ctx context.Context, userID, passkeyID, label string) (auth.PasskeyCredential, error)
	DeletePasskeyForUser(ctx context.Context, userID, passkeyID string) error
	AdminResetUserPasskeys(ctx context.Context, targetUserID, actorID string) (int, error)
	AdminRevokeUserSessions(ctx context.Context, targetUserID, actorID string) (int, error)
}

var (
	dummyHashOnce sync.Once
	dummyPHCHash  string
)

func getDummyPasswordHash() string {
	dummyHashOnce.Do(func() {
		h, err := auth.HashPassword("dummy-nonexistent-user-timing-guard-password")
		if err == nil {
			dummyPHCHash = h
		}
	})
	return dummyPHCHash
}

type authHandlers struct {
	env        string
	backend    AuthBackend
	mailer     auth.OTPMailer
	passkeys   *auth.PasskeyService
	clock      auth.Clock
	otpPolicy  auth.OTPPolicy
	sessionTTL time.Duration
}

func newAuthHandlers(cfg Config) *authHandlers {
	clock := cfg.Clock
	if clock == nil {
		clock = time.Now
	}
	otpPol := cfg.OTPPolicy
	if otpPol.TTL <= 0 {
		otpPol = auth.DefaultOTPPolicy()
	}
	sessTTL := cfg.SessionTTL
	if sessTTL <= 0 {
		sessTTL = auth.DefaultSessionTTL
	}
	return &authHandlers{
		env:        cfg.Environment,
		backend:    cfg.Auth,
		mailer:     cfg.OTPMailer,
		passkeys:   cfg.Passkeys,
		clock:      clock,
		otpPolicy:  otpPol,
		sessionTTL: sessTTL,
	}
}

func registerAuthRoutes(v1 *echo.Group, h *authHandlers, sessionGuard, csrfGuard echo.MiddlewareFunc) {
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

func (h *authHandlers) login(c *echo.Context) error {
	ctx := c.Request().Context()
	var req loginReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := req.Validate(); err != nil {
		return err
	}

	email := strings.TrimSpace(req.Email)
	user, err := h.backend.GetAuthUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			// Run dummy argon2id verification so unknown-email timing matches known accounts.
			if dummy := getDummyPasswordHash(); dummy != "" {
				_, _ = auth.VerifyPassword(req.Password, dummy) // Deliberate dummy hash check for timing parity.
			}
			// Best-effort audit of failed login attempt; primary response remains 401 ErrInvalidCredentials.
			_ = h.backend.RecordAuditEvent(ctx, AuditEntry{
				EventType:  "auth.login_failed",
				EntityType: "user",
				EntityID:   nilAuditEntityID,
				Metadata:   map[string]any{"reason": "user_not_found"},
			})
			return auth.ErrInvalidCredentials
		}
		return err
	}

	ok, vErr := auth.VerifyPassword(req.Password, user.PasswordHash)
	if vErr != nil || !ok || !user.IsActive {
		reason := "bad_password"
		if !user.IsActive {
			reason = "user_inactive"
		}
		// Best-effort audit of failed login attempt; primary response remains 401 ErrInvalidCredentials.
		_ = h.backend.RecordAuditEvent(ctx, AuditEntry{
			ActorID:      user.ID,
			DepartmentID: user.DepartmentID,
			EventType:    "auth.login_failed",
			EntityType:   "user",
			EntityID:     user.ID,
			Metadata:     map[string]any{"reason": reason},
		})
		return auth.ErrInvalidCredentials
	}

	chID, err := newUUIDString()
	if err != nil {
		return err
	}
	ch, preTok, code, err := auth.IssueEmailOTPChallenge(chID, user.ID, h.clock, h.otpPolicy)
	if err != nil {
		return err
	}
	if err := h.backend.CreateEmailOTPChallenge(ctx, ch); err != nil {
		return err
	}

	displayName := user.DisplayNameJA
	if user.Locale == "en" && user.DisplayNameEN != "" {
		displayName = user.DisplayNameEN
	}
	if h.mailer != nil {
		if err := auth.SendLoginOTP(ctx, h.mailer, auth.EmailOTPMessage{
			ToEmail:     user.Email,
			DisplayName: displayName,
			Locale:      user.Locale,
			Code:        code,
			ExpiresAt:   ch.ExpiresAt,
		}); err != nil {
			return fmt.Errorf("deliver login email otp: %w", err)
		}
	}

	// Best-effort audit of 2fa_pending challenge issuance.
	_ = h.backend.RecordAuditEvent(ctx, AuditEntry{
		ActorID:      user.ID,
		DepartmentID: user.DepartmentID,
		EventType:    "auth.challenge_issued",
		EntityType:   "auth_challenge",
		EntityID:     ch.ID,
		Metadata: map[string]any{
			"passkey_available": user.PasskeyCount > 0,
		},
	})

	methods := make([]auth.Method, 0, 2)
	if user.PasskeyCount > 0 {
		methods = append(methods, auth.MethodPasskey)
	}
	methods = append(methods, auth.MethodEmailOTP)

	writeCookie(c, h.env, PreAuthCookieName, string(preTok), preAuthCookiePath, ch.ExpiresAt, h.clock())
	return c.JSON(http.StatusOK, loginChallengeResp{
		Status:           "2fa_pending",
		AvailableMethods: methods,
		EmailOTPSent:     h.mailer != nil,
		ExpiresAt:        ch.ExpiresAt,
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

func (h *authHandlers) verifyEmailOTP(c *echo.Context) error {
	ctx := c.Request().Context()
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

	ch, err := h.backend.GetEmailOTPChallengeByToken(ctx, preTok)
	if err != nil {
		return auth.ErrInvalidChallenge
	}

	now := h.clock()
	verifiedCh, vErr := auth.VerifyEmailOTP(ch, req.Code, now)
	if vErr != nil {
		if (errors.Is(vErr, auth.ErrInvalidOTP) || errors.Is(vErr, auth.ErrChallengeLockedOut)) && ch.Attempts < ch.MaxAttempts {
			// Best-effort attempt increment and auth.2fa_failed audit; return the domain verification error.
			_, _, _ = h.backend.RecordFailedOTPAttempt(ctx, ch.ID, ch.UserID, map[string]any{
				"method": string(auth.MethodEmailOTP),
			})
		} else {
			// Best-effort audit of expired/consumed OTP attempt.
			_ = h.backend.RecordAuditEvent(ctx, AuditEntry{
				ActorID:    ch.UserID,
				EventType:  "auth.2fa_failed",
				EntityType: "auth_challenge",
				EntityID:   ch.ID,
				Metadata: map[string]any{
					"method": string(auth.MethodEmailOTP),
					"reason": vErr.Error(),
				},
			})
		}
		return vErr
	}

	sessID, err := newUUIDString()
	if err != nil {
		return err
	}
	sess, rawSessTok, err := auth.NewSession(
		sessID,
		ch.UserID,
		auth.MethodEmailOTP,
		c.Request().UserAgent(),
		c.RealIP(),
		h.clock,
		h.sessionTTL,
	)
	if err != nil {
		return err
	}
	if _, err := h.backend.ConsumeChallengeAndCreateSession(ctx, verifiedCh.ID, sess, ""); err != nil {
		return err
	}

	clearCookie(c, h.env, PreAuthCookieName, preAuthCookiePath)
	clearCookie(c, h.env, Passkey2FACookieName, passkey2FACookiePath)
	writeCookie(c, h.env, SessionCookieName, string(rawSessTok), sessionCookiePath, sess.ExpiresAt, now)

	return c.JSON(http.StatusOK, authCompleteResp{
		Authenticated: true,
		AuthMethod:    auth.MethodEmailOTP,
	})
}

type resendEmailOTPResp struct {
	EmailOTPSent      bool      `json:"email_otp_sent"`
	ExpiresAt         time.Time `json:"expires_at"`
	ResendAvailableAt time.Time `json:"resend_available_at"`
}

func (h *authHandlers) resendEmailOTP(c *echo.Context) error {
	ctx := c.Request().Context()
	preTok, err := readPreAuthCookie(c, PreAuthCookieName)
	if err != nil {
		return err
	}
	ch, err := h.backend.GetEmailOTPChallengeByToken(ctx, preTok)
	if err != nil {
		return auth.ErrInvalidChallenge
	}

	now := h.clock()
	if !now.Before(ch.ExpiresAt) {
		return auth.ErrChallengeExpired
	}
	rotated, newCode, err := auth.ResendEmailOTP(ch, now, h.otpPolicy)
	if err != nil {
		return err
	}

	profile, err := h.backend.GetAuthenticatedProfile(ctx, ch.UserID)
	if err != nil || !profile.IsActive {
		return ErrUnauthenticated
	}
	if err := h.backend.SaveRotatedEmailOTPChallenge(ctx, rotated); err != nil {
		return err
	}

	displayName := profile.DisplayNameJA
	if profile.Locale == "en" && profile.DisplayNameEN != "" {
		displayName = profile.DisplayNameEN
	}
	if h.mailer != nil {
		if err := auth.SendLoginOTP(ctx, h.mailer, auth.EmailOTPMessage{
			ToEmail:     profile.Email,
			DisplayName: displayName,
			Locale:      profile.Locale,
			Code:        newCode,
			ExpiresAt:   rotated.ExpiresAt,
		}); err != nil {
			return fmt.Errorf("resend login email otp: %w", err)
		}
	}

	// Best-effort audit of OTP resend.
	_ = h.backend.RecordAuditEvent(ctx, AuditEntry{
		ActorID:      profile.ID,
		DepartmentID: profile.DepartmentID,
		EventType:    "auth.otp_resent",
		EntityType:   "auth_challenge",
		EntityID:     rotated.ID,
		Metadata: map[string]any{
			"resend_count": rotated.ResendCount,
		},
	})

	return c.JSON(http.StatusOK, resendEmailOTPResp{
		EmailOTPSent:      h.mailer != nil,
		ExpiresAt:         rotated.ExpiresAt,
		ResendAvailableAt: now.Add(h.otpPolicy.ResendCooldown),
	})
}

type webAuthnOptionsResp struct {
	Options map[string]any `json:"options"`
}

func (h *authHandlers) beginPasskeyLogin(c *echo.Context) error {
	if h.passkeys == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "passkeys unavailable")
	}
	ctx := c.Request().Context()
	pendingUserID, err := h.resolvePending2FAUserID(ctx, c)
	if err != nil {
		return err
	}

	profile, creds, err := h.loadActivePasskeyUser(ctx, pendingUserID)
	if err != nil {
		return err
	}
	chID, err := newUUIDString()
	if err != nil {
		return err
	}
	optionsBytes, pkCh, pkTok, err := h.passkeys.BeginLogin(chID, auth.PasskeyUser{
		ID:          profile.ID,
		Email:       profile.Email,
		DisplayName: profile.DisplayNameJA,
		Credentials: creds,
	})
	if err != nil {
		return err
	}
	if err := h.backend.CreatePasskeyChallenge(ctx, pkCh); err != nil {
		return err
	}

	optsMap, err := unmarshalOptionsMap(optionsBytes)
	if err != nil {
		return err
	}

	// Keep ringi_2fa_pending intact so Email OTP fallback remains usable (US-01 AC #3),
	// and store the WebAuthn ceremony token in ringi_2fa_passkey.
	writeCookie(c, h.env, Passkey2FACookieName, string(pkTok), passkey2FACookiePath, pkCh.ExpiresAt, h.clock())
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

func (h *authHandlers) finishPasskeyLogin(c *echo.Context) error {
	if h.passkeys == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "passkeys unavailable")
	}
	ctx := c.Request().Context()
	pendingUserID, err := h.resolvePending2FAUserID(ctx, c)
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

	var pkCh auth.PasskeyChallenge
	if ck, cErr := c.Request().Cookie(Passkey2FACookieName); cErr == nil && strings.TrimSpace(ck.Value) != "" {
		pkCh, err = h.backend.GetPasskeyChallengeByToken(ctx, auth.PreAuthToken(ck.Value), auth.ChallengeKindWebAuthnLogin)
	} else {
		pkCh, err = h.backend.GetLatestPasskeyChallengeForUser(ctx, pendingUserID, auth.ChallengeKindWebAuthnLogin)
	}
	if err != nil || pkCh.UserID != pendingUserID {
		return auth.ErrInvalidChallenge
	}

	profile, creds, err := h.loadActivePasskeyUser(ctx, pendingUserID)
	if err != nil {
		return err
	}

	consumedCh, loginRes, vErr := h.passkeys.FinishLogin(pkCh, auth.PasskeyUser{
		ID:          profile.ID,
		Email:       profile.Email,
		DisplayName: profile.DisplayNameJA,
		Credentials: creds,
	}, credJSON)
	if vErr != nil {
		// Best-effort audit of failed WebAuthn 2FA assertion; unauthenticated 2FA failures always map to 401.
		_ = h.backend.RecordAuditEvent(ctx, AuditEntry{
			ActorID:      profile.ID,
			DepartmentID: profile.DepartmentID,
			EventType:    "auth.2fa_failed",
			EntityType:   "auth_challenge",
			EntityID:     pkCh.ID,
			Metadata: map[string]any{
				"method": string(auth.MethodPasskey),
				"reason": vErr.Error(),
			},
		})
		return ErrUnauthenticated
	}

	now := h.clock()
	sessID, err := newUUIDString()
	if err != nil {
		return err
	}
	sess, rawSessTok, err := auth.NewSession(
		sessID,
		profile.ID,
		auth.MethodPasskey,
		c.Request().UserAgent(),
		c.RealIP(),
		h.clock,
		h.sessionTTL,
	)
	if err != nil {
		return err
	}
	if _, err := h.backend.CompletePasskeyLoginAndCreateSession(ctx, consumedCh.ID, loginRes, sess, profile.DepartmentID); err != nil {
		return err
	}

	clearCookie(c, h.env, PreAuthCookieName, preAuthCookiePath)
	clearCookie(c, h.env, Passkey2FACookieName, passkey2FACookiePath)
	writeCookie(c, h.env, SessionCookieName, string(rawSessTok), sessionCookiePath, sess.ExpiresAt, now)

	return c.JSON(http.StatusOK, authCompleteResp{
		Authenticated: true,
		AuthMethod:    auth.MethodPasskey,
	})
}

func (h *authHandlers) logout(c *echo.Context) error {
	ctx := c.Request().Context()
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	if err := h.backend.RevokeSession(ctx, p.SessionID, p.UserID); err != nil {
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

func (h *authHandlers) getMe(c *echo.Context) error {
	ctx := c.Request().Context()
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	profile, err := h.backend.GetAuthenticatedProfile(ctx, p.UserID)
	if err != nil {
		return err
	}
	if !profile.IsActive {
		return ErrUnauthenticated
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

func (h *authHandlers) updatePreferences(c *echo.Context) error {
	ctx := c.Request().Context()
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
	updatedAt, err := h.backend.UpdateUserPreferences(ctx, p.UserID, req.Locale)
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

func (h *authHandlers) updatePassword(c *echo.Context) error {
	ctx := c.Request().Context()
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

	profile, err := h.backend.GetAuthenticatedProfile(ctx, p.UserID)
	if err != nil {
		return err
	}
	userCreds, err := h.backend.GetAuthUserByEmail(ctx, profile.Email)
	if err != nil {
		return err
	}
	ok, vErr := auth.VerifyPassword(req.CurrentPassword, userCreds.PasswordHash)
	if vErr != nil || !ok {
		// Best-effort audit of failed password change verification.
		_ = h.backend.RecordAuditEvent(ctx, AuditEntry{
			ActorID:      p.UserID,
			DepartmentID: profile.DepartmentID,
			EventType:    "auth.password_change_failed",
			EntityType:   "user",
			EntityID:     p.UserID,
		})
		return auth.ErrInvalidCredentials
	}

	newHash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}
	if _, err := h.backend.ChangeUserPassword(ctx, p.UserID, p.SessionID, newHash); err != nil {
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

func (h *authHandlers) listMyPasskeys(c *echo.Context) error {
	ctx := c.Request().Context()
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	creds, err := h.backend.ListPasskeysByUser(ctx, p.UserID)
	if err != nil {
		return err
	}
	items := make([]passkeyItemView, 0, len(creds))
	for _, cred := range creds {
		items = append(items, toPasskeyItemView(cred))
	}
	return c.JSON(http.StatusOK, map[string]any{"passkeys": items})
}

func (h *authHandlers) beginPasskeyRegistration(c *echo.Context) error {
	if h.passkeys == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "passkeys unavailable")
	}
	ctx := c.Request().Context()
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	profile, creds, err := h.loadActivePasskeyUser(ctx, p.UserID)
	if err != nil {
		return err
	}

	chID, err := newUUIDString()
	if err != nil {
		return err
	}
	optionsBytes, pkCh, regTok, err := h.passkeys.BeginRegistration(chID, auth.PasskeyUser{
		ID:          profile.ID,
		Email:       profile.Email,
		DisplayName: profile.DisplayNameJA,
		Credentials: creds,
	})
	if err != nil {
		return err
	}
	if err := h.backend.CreatePasskeyChallenge(ctx, pkCh); err != nil {
		return err
	}
	optsMap, err := unmarshalOptionsMap(optionsBytes)
	if err != nil {
		return err
	}

	writeCookie(c, h.env, PasskeyRegCookieName, string(regTok), passkeyRegCookiePath, pkCh.ExpiresAt, h.clock())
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

func (h *authHandlers) finishPasskeyRegistration(c *echo.Context) error {
	if h.passkeys == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "passkeys unavailable")
	}
	ctx := c.Request().Context()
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

	var pkCh auth.PasskeyChallenge
	if ck, cErr := c.Request().Cookie(PasskeyRegCookieName); cErr == nil && strings.TrimSpace(ck.Value) != "" {
		pkCh, err = h.backend.GetPasskeyChallengeByToken(ctx, auth.PreAuthToken(ck.Value), auth.ChallengeKindWebAuthnRegister)
	} else {
		pkCh, err = h.backend.GetLatestPasskeyChallengeForUser(ctx, p.UserID, auth.ChallengeKindWebAuthnRegister)
	}
	if err != nil || pkCh.UserID != p.UserID {
		return &ValidationError{Field: "credential", Message: "no active passkey registration ceremony"}
	}

	profile, creds, err := h.loadActivePasskeyUser(ctx, p.UserID)
	if err != nil {
		return err
	}

	consumedCh, newCred, vErr := h.passkeys.FinishRegistration(pkCh, auth.PasskeyUser{
		ID:          profile.ID,
		Email:       profile.Email,
		DisplayName: profile.DisplayNameJA,
		Credentials: creds,
	}, req.Label, credJSON)
	if vErr != nil {
		// Registration failures under an authenticated session map to 422 validation failure per OpenAPI §2.2.
		return &ValidationError{Field: "credential", Message: "passkey attestation verification failed"}
	}

	saved, err := h.backend.CompletePasskeyRegistration(ctx, consumedCh.ID, newCred)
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

func (h *authHandlers) updateMyPasskeyLabel(c *echo.Context) error {
	ctx := c.Request().Context()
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
	updated, err := h.backend.UpdatePasskeyLabelForUser(ctx, p.UserID, c.Param("passkeyId"), req.Label)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toPasskeyItemView(updated))
}

func (h *authHandlers) deleteMyPasskey(c *echo.Context) error {
	ctx := c.Request().Context()
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	if err := h.backend.DeletePasskeyForUser(ctx, p.UserID, c.Param("passkeyId")); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *authHandlers) resolvePending2FAUserID(ctx context.Context, c *echo.Context) (string, error) {
	preTok, err := readPreAuthCookie(c, PreAuthCookieName)
	if err != nil {
		return "", err
	}
	now := h.clock()
	if emailCh, eErr := h.backend.GetEmailOTPChallengeByToken(ctx, preTok); eErr == nil {
		if emailCh.ConsumedAt != nil || !now.Before(emailCh.ExpiresAt) {
			return "", ErrUnauthenticated
		}
		return emailCh.UserID, nil
	}
	if pkCh, pErr := h.backend.GetPasskeyChallengeByToken(ctx, preTok, auth.ChallengeKindWebAuthnLogin); pErr == nil {
		if pkCh.ConsumedAt != nil || !now.Before(pkCh.ExpiresAt) {
			return "", ErrUnauthenticated
		}
		return pkCh.UserID, nil
	}
	return "", ErrUnauthenticated
}

func (h *authHandlers) loadActivePasskeyUser(ctx context.Context, userID string) (AuthenticatedProfile, []auth.PasskeyCredential, error) {
	profile, err := h.backend.GetAuthenticatedProfile(ctx, userID)
	if err != nil || !profile.IsActive {
		return AuthenticatedProfile{}, nil, ErrUnauthenticated
	}
	creds, err := h.backend.ListPasskeysByUser(ctx, userID)
	if err != nil {
		return AuthenticatedProfile{}, nil, err
	}
	return profile, creds, nil
}

func readPreAuthCookie(c *echo.Context, name string) (auth.PreAuthToken, error) {
	ck, err := c.Request().Cookie(name)
	if err != nil || strings.TrimSpace(ck.Value) == "" {
		return "", ErrUnauthenticated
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

func newUUIDString() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate uuid: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf(
		"%08x-%04x-%04x-%04x-%012x",
		b[0:4],
		b[4:6],
		b[6:8],
		b[8:10],
		b[10:16],
	), nil
}

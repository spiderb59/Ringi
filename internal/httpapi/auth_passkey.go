package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/reason"
)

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

// PasskeyLister lists a user's enrolled WebAuthn credentials.
type PasskeyLister interface {
	ListPasskeysByUser(ctx context.Context, userID string) ([]auth.PasskeyCredential, error)
}

// PasskeyMutator renames and deletes owner-scoped WebAuthn credentials.
type PasskeyMutator interface {
	UpdatePasskeyLabelForUser(ctx context.Context, userID, passkeyID, label string) (auth.PasskeyCredential, error)
	DeletePasskeyForUser(ctx context.Context, userID, passkeyID string) error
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
		return &ValidationError{Field: "credential", Reason: reason.Required, Message: "credential assertion object is required"}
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
		return &ValidationError{Field: "credential", Reason: reason.InvalidValue, Message: "invalid credential payload"}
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
		return &ValidationError{Field: "credential", Reason: reason.Required, Message: "credential attestation object is required"}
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
		return &ValidationError{Field: "credential", Reason: reason.InvalidValue, Message: "invalid credential payload"}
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

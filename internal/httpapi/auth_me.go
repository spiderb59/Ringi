package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/locale"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/reason"
)

// AccountFlow loads active caller profiles and orchestrates verified password changes.
type AccountFlow interface {
	GetActiveProfile(ctx context.Context, userID string) (auth.AuthenticatedProfile, error)
	ChangePassword(ctx context.Context, in auth.ChangePasswordInput) error
}

// PreferencesUpdater persists a user's UI locale preference.
type PreferencesUpdater interface {
	UpdateUserPreferences(ctx context.Context, userID, locale string) (time.Time, error)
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
	csrfToken := ""
	if tp, ok := h.Account.(interface{ CSRFTokenForSession(string) string }); ok {
		csrfToken = tp.CSRFTokenForSession(p.SessionID)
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
		CSRFToken:         csrfToken,
	})
}

type updatePreferencesReq struct {
	Locale string `json:"locale"`
}

func (r updatePreferencesReq) Validate() error {
	if _, err := locale.Parse(r.Locale); err != nil {
		return &ValidationError{Field: "locale", Reason: reason.InvalidChoice, Message: locale.ValidationMessage()}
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
		return &ValidationError{Field: "current_password", Reason: reason.Required, Message: "current_password is required"}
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

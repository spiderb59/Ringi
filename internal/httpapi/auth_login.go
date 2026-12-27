package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/reason"
)

// LoginFlow executes primary email/password verification and 2fa_pending challenge issuance.
type LoginFlow interface {
	Login(ctx context.Context, email, password string) (auth.LoginResult, error)
}

// SessionRevoker revokes an active session on logout.
type SessionRevoker interface {
	RevokeSession(ctx context.Context, sessionID, actorID string) error
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r loginReq) Validate() error {
	email := strings.TrimSpace(r.Email)
	if email == "" || !strings.Contains(email, "@") {
		return &ValidationError{Field: "email", Reason: reason.InvalidFormat, Message: "valid email is required"}
	}
	if r.Password == "" {
		return &ValidationError{Field: "password", Reason: reason.Required, Message: "password is required"}
	}
	if utf8.RuneCountInString(r.Password) > auth.MaxPasswordRunes {
		return &ValidationError{Field: "password", Reason: reason.TooLong, Params: reason.Params{"max": auth.MaxPasswordRunes}, Message: fmt.Sprintf("password must be at most %d characters", auth.MaxPasswordRunes)}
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

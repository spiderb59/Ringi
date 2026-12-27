package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/reason"
)

// EmailOTPFlow verifies and resends 6-digit Email OTP 2FA codes.
type EmailOTPFlow interface {
	VerifyEmailOTP(ctx context.Context, in auth.VerifyEmailOTPInput) (auth.SessionIssued, error)
	ResendEmailOTP(ctx context.Context, preTok auth.PreAuthToken) (auth.ResendOTPResult, error)
}

type verifyEmailOTPReq struct {
	Code string `json:"code"`
}

func (r verifyEmailOTPReq) Validate() error {
	trimmed := strings.TrimSpace(r.Code)
	if len(trimmed) != 6 {
		return &ValidationError{Field: "code", Reason: reason.InvalidFormat, Message: "must be a 6-digit numeric code"}
	}
	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] < '0' || trimmed[i] > '9' {
			return &ValidationError{Field: "code", Reason: reason.InvalidFormat, Message: "must be a 6-digit numeric code"}
		}
	}
	return nil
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

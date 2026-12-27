package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/spiderb59/ringi/internal/reason"
)

// EmailOTPMessage carries the payload needed by an SMTP/Mailpit transport to deliver a 2FA code.
type EmailOTPMessage struct {
	ToEmail     string
	DisplayName string
	Locale      string
	Code        string
	ExpiresAt   time.Time
	ValidFor    time.Duration
}

// OTPMailer is the narrow consumer-side interface for delivering 2FA Email OTP messages (SMTP/Mailpit in U2-C6/C7).
type OTPMailer interface {
	SendEmailOTP(ctx context.Context, msg EmailOTPMessage) error
}

// SendLoginOTP validates msg fields and dispatches the 2FA Email OTP via mailer.
func SendLoginOTP(ctx context.Context, mailer OTPMailer, msg EmailOTPMessage) error {
	if mailer == nil {
		return errors.New("otp mailer is required")
	}
	if strings.TrimSpace(msg.ToEmail) == "" {
		return &ValidationError{Field: "to_email", Reason: reason.Required, Message: "recipient email is required"}
	}
	if !isSixDigitNumeric(msg.Code) {
		return &ValidationError{Field: "code", Reason: reason.InvalidFormat, Message: "must be a 6-digit numeric code"}
	}
	return mailer.SendEmailOTP(ctx, msg)
}

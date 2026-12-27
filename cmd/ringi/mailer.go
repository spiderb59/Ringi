package main

import (
	"context"
	"errors"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/mail"
)

func buildSMTPMailer(cfg config.Config, renderer *mail.Renderer) *smtpOTPMailer {
	return &smtpOTPMailer{
		sender:   mail.NewSMTPSender(cfg.Mail.SMTPAddr, cfg.Mail.From, cfg.Mail.FromName),
		renderer: renderer,
	}
}

type smtpOTPMailer struct {
	sender   mail.Sender
	renderer *mail.Renderer
}

var _ auth.OTPMailer = (*smtpOTPMailer)(nil)

func (m *smtpOTPMailer) SendEmailOTP(ctx context.Context, msg auth.EmailOTPMessage) error {
	if m.renderer == nil {
		return errors.New("mail renderer is not configured")
	}
	rendered, err := m.renderer.RenderLoginOTP(msg.Locale, mail.LoginOTPData{
		DisplayName: msg.DisplayName,
		Code:        msg.Code,
		ValidFor:    msg.ValidFor,
		ExpiresAt:   msg.ExpiresAt,
	})
	if err != nil {
		return err
	}
	rendered.To = msg.ToEmail
	return m.sender.Send(ctx, rendered)
}

func buildMailRenderer(cfg config.Config) (*mail.Renderer, error) {
	return mail.NewRenderer(mail.RendererConfig{
		ProductName: cfg.ProductName,
		Environment: cfg.AppEnv,
		Year:        time.Now().UTC().Year(),
	})
}

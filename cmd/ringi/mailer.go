package main

import (
	"context"
	"fmt"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/mail"
)

func buildSMTPMailer(cfg config.Config) *smtpOTPMailer {
	return &smtpOTPMailer{
		sender: mail.NewSMTPSender(cfg.Mail.SMTPAddr, cfg.Mail.From, cfg.Mail.FromName),
	}
}

type smtpOTPMailer struct {
	sender mail.Sender
}

var _ auth.OTPMailer = (*smtpOTPMailer)(nil)

func (m *smtpOTPMailer) SendEmailOTP(ctx context.Context, msg auth.EmailOTPMessage) error {
	subject := "Ringi 二要素認証コード / Verification Code"
	text := fmt.Sprintf(
		"Ringi ログイン確認コード (Verification Code): %s\r\n有効期限 (Expires at): %s\r\n",
		msg.Code,
		msg.ExpiresAt.UTC().Format(time.RFC3339),
	)
	return m.sender.Send(ctx, mail.Message{
		To:      msg.ToEmail,
		Subject: subject,
		Text:    text,
	})
}

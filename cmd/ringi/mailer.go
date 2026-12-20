package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"os"
	"strings"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/config"
)

func buildSMTPMailer(cfg config.Config) *smtpOTPMailer {
	addr := strings.TrimSpace(os.Getenv("SMTP_ADDR"))
	if addr == "" {
		if strings.Contains(string(cfg.DatabaseURL), "@postgres:") {
			addr = "mailpit:1025"
		} else {
			addr = "localhost:1025"
		}
	}
	from := strings.TrimSpace(os.Getenv("SMTP_FROM"))
	if from == "" {
		from = "noreply@ringi.local"
	}
	return &smtpOTPMailer{addr: addr, from: from}
}

type smtpOTPMailer struct {
	addr string
	from string
}

var _ auth.OTPMailer = (*smtpOTPMailer)(nil)

func (m *smtpOTPMailer) SendEmailOTP(ctx context.Context, msg auth.EmailOTPMessage) error {
	cleanTo := sanitizeSMTPHeader(msg.ToEmail)
	if cleanTo == "" {
		return errors.New("empty recipient email")
	}

	host, _, err := net.SplitHostPort(m.addr)
	if err != nil {
		host = m.addr
	}

	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", m.addr)
	if err != nil {
		return fmt.Errorf("dial smtp %s: %w", m.addr, err)
	}
	if deadline, ok := ctx.Deadline(); ok {
		// Best-effort socket deadline propagation; client commands below still report I/O errors.
		_ = conn.SetDeadline(deadline)
	}

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		// Close underlying socket on handshake failure; primary handshake error is returned.
		_ = conn.Close()
		return fmt.Errorf("smtp handshake: %w", err)
	}
	defer func() {
		// Best-effort SMTP connection close after command completion.
		_ = client.Close()
	}()

	if err := client.Mail(m.from); err != nil {
		return fmt.Errorf("smtp mail from: %w", err)
	}
	if err := client.Rcpt(cleanTo); err != nil {
		return fmt.Errorf("smtp rcpt to: %w", err)
	}
	wc, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp data: %w", err)
	}

	subject := "Ringi 二要素認証コード / Verification Code"
	body := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n"+
			"Ringi ログイン確認コード (Verification Code): %s\r\n有効期限 (Expires at): %s\r\n",
		sanitizeSMTPHeader(m.from),
		cleanTo,
		subject,
		msg.Code,
		msg.ExpiresAt.UTC().Format(time.RFC3339),
	)
	if _, err := wc.Write([]byte(body)); err != nil {
		// Best-effort writer close when payload write fails.
		_ = wc.Close()
		return fmt.Errorf("smtp write body: %w", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("smtp finalize data: %w", err)
	}
	// Best-effort SMTP QUIT after DATA acceptance (250 OK already received).
	_ = client.Quit()
	return nil
}

func sanitizeSMTPHeader(s string) string {
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", "")
	return strings.TrimSpace(s)
}

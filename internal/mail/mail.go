// Package mail provides a standard-library-only SMTP transport and message validation.
package mail

import (
	"context"
	"errors"
	"fmt"
	"net"
	stdmail "net/mail"
	"net/smtp"
	"strings"
)

// Message represents an outbound email payload.
type Message struct {
	To      string
	Subject string
	Text    string
	HTML    string
}

// Validate checks that the message has a non-empty recipient and no CR/LF header injection characters.
func (m Message) Validate() error {
	if strings.ContainsAny(m.To, "\r\n") {
		return errors.New("recipient email must not contain CR or LF")
	}
	if strings.TrimSpace(m.To) == "" {
		return errors.New("empty recipient email")
	}
	if strings.ContainsAny(m.Subject, "\r\n") {
		return errors.New("subject must not contain CR or LF")
	}
	return nil
}

// Sender delivers validated outbound email messages.
type Sender interface {
	Send(ctx context.Context, msg Message) error
}

// SMTPSender delivers messages over plain SMTP (TLS/auth added in A7).
type SMTPSender struct {
	addr     string
	from     string
	fromName string
}

var _ Sender = (*SMTPSender)(nil)

// NewSMTPSender constructs an SMTPSender targeting addr with sender identity from/fromName.
func NewSMTPSender(addr, from, fromName string) *SMTPSender {
	return &SMTPSender{
		addr:     strings.TrimSpace(addr),
		from:     strings.TrimSpace(from),
		fromName: strings.TrimSpace(fromName),
	}
}

// Send validates msg and dispatches it via plain SMTP.
func (s *SMTPSender) Send(ctx context.Context, msg Message) error {
	if err := msg.Validate(); err != nil {
		return err
	}
	if strings.ContainsAny(s.from, "\r\n") || strings.ContainsAny(s.fromName, "\r\n") {
		return errors.New("sender header must not contain CR or LF")
	}
	to := strings.TrimSpace(msg.To)

	host, _, err := net.SplitHostPort(s.addr)
	if err != nil {
		host = s.addr
	}

	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", s.addr)
	if err != nil {
		return fmt.Errorf("dial smtp %s: %w", s.addr, err)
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

	if err := client.Mail(s.from); err != nil {
		return fmt.Errorf("smtp mail from: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("smtp rcpt to: %w", err)
	}
	wc, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp data: %w", err)
	}

	fromHeader := s.from
	if s.fromName != "" {
		fromHeader = (&stdmail.Address{Name: s.fromName, Address: s.from}).String()
	}

	payload := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		fromHeader,
		to,
		msg.Subject,
		msg.Text,
	)
	if _, err := wc.Write([]byte(payload)); err != nil {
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

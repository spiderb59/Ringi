// Package mail provides a standard-library-only MIME serializer, HTML/text renderer, and SMTP transport.
package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	stdmail "net/mail"
	"net/smtp"
	"net/textproto"
	"strings"
	"time"
)

// Message represents an outbound email payload.
type Message struct {
	To      string
	Subject string
	Text    string
	HTML    string
}

// Validate checks that the message has a valid recipient and no CR/LF header injection characters.
func (m Message) Validate() error {
	if strings.ContainsAny(m.To, "\r\n") {
		return errors.New("recipient email must not contain CR or LF")
	}
	to := strings.TrimSpace(m.To)
	if to == "" {
		return errors.New("empty recipient email")
	}
	if _, err := stdmail.ParseAddress(to); err != nil {
		return fmt.Errorf("invalid recipient email: %w", err)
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

// SMTPSender serializes MIME messages and delivers them over plain SMTP (TLS/auth added in A7).
type SMTPSender struct {
	addr     string
	from     string
	fromName string
	now      func() time.Time
}

var _ Sender = (*SMTPSender)(nil)

// NewSMTPSender constructs an SMTPSender targeting addr with sender identity from/fromName.
func NewSMTPSender(addr, from, fromName string) *SMTPSender {
	return &SMTPSender{
		addr:     strings.TrimSpace(addr),
		from:     strings.TrimSpace(from),
		fromName: strings.TrimSpace(fromName),
		now:      time.Now,
	}
}

// Send validates msg, serializes it as RFC 5322 MIME, and dispatches it via plain SMTP.
func (s *SMTPSender) Send(ctx context.Context, msg Message) error {
	if err := msg.Validate(); err != nil {
		return err
	}
	if strings.ContainsAny(s.from, "\r\n") || strings.ContainsAny(s.fromName, "\r\n") {
		return errors.New("sender header must not contain CR or LF")
	}
	to := strings.TrimSpace(msg.To)

	payload, err := s.serializeMessage(msg, to)
	if err != nil {
		return err
	}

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

	if _, err := wc.Write(payload); err != nil {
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

func (s *SMTPSender) serializeMessage(msg Message, to string) ([]byte, error) {
	nowFn := s.now
	if nowFn == nil {
		nowFn = time.Now
	}

	fromHeader := s.from
	if s.fromName != "" {
		fromHeader = (&stdmail.Address{Name: s.fromName, Address: s.from}).String()
	}

	msgID, err := generateMessageID(s.from)
	if err != nil {
		return nil, fmt.Errorf("generate message-id: %w", err)
	}

	var buf bytes.Buffer
	writeHeader := func(k, v string) {
		buf.WriteString(k)
		buf.WriteString(": ")
		buf.WriteString(v)
		buf.WriteString("\r\n")
	}

	writeHeader("From", fromHeader)
	writeHeader("To", to)
	writeHeader("Subject", mime.QEncoding.Encode("utf-8", msg.Subject))
	writeHeader("Date", nowFn().UTC().Format(time.RFC1123Z))
	writeHeader("Message-ID", msgID)
	writeHeader("MIME-Version", "1.0")

	if msg.HTML == "" {
		writeHeader("Content-Type", "text/plain; charset=UTF-8")
		writeHeader("Content-Transfer-Encoding", "quoted-printable")
		buf.WriteString("\r\n")
		if err := writeQuotedPrintable(&buf, msg.Text); err != nil {
			return nil, fmt.Errorf("encode text body: %w", err)
		}
		return buf.Bytes(), nil
	}

	mw := multipart.NewWriter(&buf)
	writeHeader("Content-Type", fmt.Sprintf("multipart/alternative; boundary=%q", mw.Boundary()))
	buf.WriteString("\r\n")

	if err := writeAlternativePart(mw, "text/plain; charset=UTF-8", msg.Text); err != nil {
		return nil, fmt.Errorf("encode plain part: %w", err)
	}
	if err := writeAlternativePart(mw, "text/html; charset=UTF-8", msg.HTML); err != nil {
		return nil, fmt.Errorf("encode html part: %w", err)
	}
	if err := mw.Close(); err != nil {
		return nil, fmt.Errorf("close multipart writer: %w", err)
	}
	return buf.Bytes(), nil
}

func writeAlternativePart(mw *multipart.Writer, contentType, body string) error {
	h := make(textproto.MIMEHeader)
	h.Set("Content-Type", contentType)
	h.Set("Content-Transfer-Encoding", "quoted-printable")
	part, err := mw.CreatePart(h)
	if err != nil {
		return err
	}
	return writeQuotedPrintable(part, body)
}

func writeQuotedPrintable(w io.Writer, body string) error {
	qw := quotedprintable.NewWriter(w)
	if _, err := io.WriteString(qw, body); err != nil {
		_ = qw.Close()
		return err
	}
	return qw.Close()
}

func generateMessageID(from string) (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	id := fmt.Sprintf("%s-%s-%s-%s-%s",
		hex.EncodeToString(raw[0:4]),
		hex.EncodeToString(raw[4:6]),
		hex.EncodeToString(raw[6:8]),
		hex.EncodeToString(raw[8:10]),
		hex.EncodeToString(raw[10:16]),
	)
	domain := "localhost"
	if at := strings.LastIndex(from, "@"); at >= 0 && at+1 < len(from) {
		candidate := strings.TrimSpace(from[at+1:])
		candidate = strings.TrimRight(candidate, ">")
		if candidate != "" && !strings.ContainsAny(candidate, " \t\r\n") {
			domain = candidate
		}
	}
	return fmt.Sprintf("<%s@%s>", id, domain), nil
}

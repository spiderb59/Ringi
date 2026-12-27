// Package mail provides a standard-library-only MIME serializer, HTML/text renderer, and SMTP transport.
package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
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

// TLSMode controls transport encryption for SMTPSender.
type TLSMode string

const (
	// TLSModeNone uses plain SMTP (permitted only for local dev/qa Mailpit).
	TLSModeNone TLSMode = "none"
	// TLSModeStartTLS upgrades a plain SMTP connection via mandatory STARTTLS (TLS 1.2+).
	TLSModeStartTLS TLSMode = "starttls"
	// TLSModeImplicit dials directly over TLS 1.2+.
	TLSModeImplicit TLSMode = "implicit"

	// DefaultSMTPTimeout bounds the total duration of a single SMTP delivery.
	DefaultSMTPTimeout = 10 * time.Second
	// DefaultSMTPMaxConcurrent bounds parallel outbound SMTP connections.
	DefaultSMTPMaxConcurrent = 8
)

// SMTPOptions configures SMTPSender transport, TLS, auth, deadline, and concurrency.
type SMTPOptions struct {
	Addr          string
	From          string
	FromName      string
	Username      string
	Password      string
	TLSMode       TLSMode
	Timeout       time.Duration
	MaxConcurrent int
	TLSConfig     *tls.Config
}

// SMTPSender serializes MIME messages and delivers them over SMTP with optional TLS 1.2+ and auth.
type SMTPSender struct {
	addr      string
	from      string
	fromName  string
	username  string
	password  string
	tlsMode   TLSMode
	timeout   time.Duration
	tlsConfig *tls.Config
	sem       chan struct{}
	now       func() time.Time
}

var _ Sender = (*SMTPSender)(nil)

// NewSMTPSender constructs an SMTPSender with default plain-SMTP settings (dev/qa Mailpit).
func NewSMTPSender(addr, from, fromName string) *SMTPSender {
	return NewSMTPSenderWithOptions(SMTPOptions{
		Addr:     addr,
		From:     from,
		FromName: fromName,
		TLSMode:  TLSModeNone,
	})
}

// NewSMTPSenderWithOptions constructs an SMTPSender with explicit TLS, auth, timeout, and semaphore bounds.
func NewSMTPSenderWithOptions(opts SMTPOptions) *SMTPSender {
	mode := opts.TLSMode
	if mode == "" {
		mode = TLSModeNone
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = DefaultSMTPTimeout
	}
	maxConc := opts.MaxConcurrent
	if maxConc <= 0 {
		maxConc = DefaultSMTPMaxConcurrent
	}
	return &SMTPSender{
		addr:      strings.TrimSpace(opts.Addr),
		from:      strings.TrimSpace(opts.From),
		fromName:  strings.TrimSpace(opts.FromName),
		username:  strings.TrimSpace(opts.Username),
		password:  opts.Password,
		tlsMode:   mode,
		timeout:   timeout,
		tlsConfig: opts.TLSConfig,
		sem:       make(chan struct{}, maxConc),
		now:       time.Now,
	}
}

// Send validates msg, enforces timeout and concurrency bounds, serializes MIME, and dispatches via SMTP.
func (s *SMTPSender) Send(ctx context.Context, msg Message) error {
	if err := msg.Validate(); err != nil {
		return err
	}
	if strings.ContainsAny(s.from, "\r\n") || strings.ContainsAny(s.fromName, "\r\n") {
		return errors.New("sender header must not contain CR or LF")
	}
	to := strings.TrimSpace(msg.To)

	sendCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	// Acquire bounded concurrency slot while honoring deadline/cancellation.
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	case <-sendCtx.Done():
		return fmt.Errorf("wait smtp slot: %w", sendCtx.Err())
	}

	payload, err := s.serializeMessage(msg, to)
	if err != nil {
		return err
	}

	host, _, err := net.SplitHostPort(s.addr)
	if err != nil {
		host = s.addr
	}

	tlsCfg := s.buildTLSConfig(host)
	var dialer net.Dialer
	var conn net.Conn
	if s.tlsMode == TLSModeImplicit {
		td := tls.Dialer{NetDialer: &dialer, Config: tlsCfg}
		conn, err = td.DialContext(sendCtx, "tcp", s.addr)
	} else {
		conn, err = dialer.DialContext(sendCtx, "tcp", s.addr)
	}
	if err != nil {
		return fmt.Errorf("dial smtp %s: %w", s.addr, err)
	}
	if deadline, ok := sendCtx.Deadline(); ok {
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

	isTLS := s.tlsMode == TLSModeImplicit
	if s.tlsMode == TLSModeStartTLS {
		ok, _ := client.Extension("STARTTLS")
		if !ok {
			return errors.New("smtp server does not advertise required STARTTLS")
		}
		if err := client.StartTLS(tlsCfg); err != nil {
			return fmt.Errorf("smtp starttls: %w", err)
		}
		isTLS = true
	}

	// Credentials are transmitted only over an encrypted TLS session.
	if isTLS && s.username != "" {
		if err := client.Auth(smtp.PlainAuth("", s.username, s.password, host)); err != nil {
			return fmt.Errorf("smtp auth: %w", err)
		}
	}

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

func (s *SMTPSender) buildTLSConfig(host string) *tls.Config {
	var cfg *tls.Config
	if s.tlsConfig != nil {
		cfg = s.tlsConfig.Clone()
	} else {
		cfg = &tls.Config{}
	}
	if cfg.ServerName == "" {
		cfg.ServerName = host
	}
	if cfg.MinVersion < tls.VersionTLS12 {
		cfg.MinVersion = tls.VersionTLS12
	}
	return cfg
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

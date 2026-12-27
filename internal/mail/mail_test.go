package mail_test

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	stdmail "net/mail"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/mail"
)

func TestMessage_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		msg     mail.Message
		wantErr bool
	}{
		{
			name: "valid message",
			msg: mail.Message{
				To:      "user@example.com",
				Subject: "Verification Code",
				Text:    "123456",
			},
			wantErr: false,
		},
		{
			name: "empty recipient rejected",
			msg: mail.Message{
				To:      "   ",
				Subject: "Verification Code",
				Text:    "123456",
			},
			wantErr: true,
		},
		{
			name: "invalid recipient syntax rejected",
			msg: mail.Message{
				To:      "not-an-email",
				Subject: "Verification Code",
			},
			wantErr: true,
		},
		{
			name: "CR in recipient rejected",
			msg: mail.Message{
				To:      "user@example.com\rBcc: evil@example.com",
				Subject: "Verification Code",
			},
			wantErr: true,
		},
		{
			name: "LF in recipient rejected",
			msg: mail.Message{
				To:      "user@example.com\nBcc: evil@example.com",
				Subject: "Verification Code",
			},
			wantErr: true,
		},
		{
			name: "CR in subject rejected",
			msg: mail.Message{
				To:      "user@example.com",
				Subject: "Hello\rInjected: yes",
			},
			wantErr: true,
		},
		{
			name: "LF in subject rejected",
			msg: mail.Message{
				To:      "user@example.com",
				Subject: "Hello\nInjected: yes",
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.msg.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Validate() error = %v, wantErr = %v", err, tc.wantErr)
			}
		})
	}
}

type fakeSMTPServer struct {
	ln       net.Listener
	rcptCode string

	mu       sync.Mutex
	mailFrom string
	rcptTo   string
	data     string
	wg       sync.WaitGroup
}

func startFakeSMTPServer(t *testing.T, rcptCode string) *fakeSMTPServer {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen fake smtp: %v", err)
	}
	if rcptCode == "" {
		rcptCode = "250 2.1.5 Ok"
	}
	srv := &fakeSMTPServer{ln: ln, rcptCode: rcptCode}
	srv.wg.Add(1)
	go srv.serve()
	t.Cleanup(func() {
		_ = ln.Close()
		srv.wg.Wait()
	})
	return srv
}

func (s *fakeSMTPServer) serve() {
	defer s.wg.Done()
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		s.handle(conn)
	}
}

func (s *fakeSMTPServer) handle(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	_, _ = conn.Write([]byte("220 fake.local ESMTP ready\r\n"))
	br := bufio.NewReader(conn)
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return
		}
		trimmed := strings.TrimRight(line, "\r\n")
		upper := strings.ToUpper(trimmed)
		switch {
		case strings.HasPrefix(upper, "EHLO"), strings.HasPrefix(upper, "HELO"):
			_, _ = conn.Write([]byte("250 fake.local\r\n"))
		case strings.HasPrefix(upper, "MAIL FROM:"):
			s.mu.Lock()
			s.mailFrom = trimmed
			s.mu.Unlock()
			_, _ = conn.Write([]byte("250 2.1.0 Ok\r\n"))
		case strings.HasPrefix(upper, "RCPT TO:"):
			s.mu.Lock()
			s.rcptTo = trimmed
			s.mu.Unlock()
			_, _ = conn.Write([]byte(s.rcptCode + "\r\n"))
		case upper == "DATA":
			_, _ = conn.Write([]byte("354 End data with <CR><LF>.<CR><LF>\r\n"))
			var b strings.Builder
			for {
				dl, derr := br.ReadString('\n')
				if derr != nil {
					return
				}
				if strings.TrimRight(dl, "\r\n") == "." {
					break
				}
				b.WriteString(dl)
			}
			s.mu.Lock()
			s.data = b.String()
			s.mu.Unlock()
			_, _ = conn.Write([]byte("250 2.0.0 Ok: queued\r\n"))
		case upper == "QUIT":
			_, _ = conn.Write([]byte("221 2.0.0 Bye\r\n"))
			return
		default:
			_, _ = conn.Write([]byte("250 Ok\r\n"))
		}
	}
}

func TestSMTPSender_Send(t *testing.T) {
	t.Parallel()

	t.Run("delivers multipart alternative with RFC 5322 headers and Q-encoded Japanese subject", func(t *testing.T) {
		t.Parallel()
		srv := startFakeSMTPServer(t, "")
		sender := mail.NewSMTPSender(srv.ln.Addr().String(), "noreply@ringi.local", "Ringi")

		wantSubject := "Ringi 二要素認証コード"
		wantText := "確認コード: 482910\r\n"
		wantHTML := "<html><body><p>確認コード: <strong>482910</strong></p></body></html>"

		err := sender.Send(t.Context(), mail.Message{
			To:      "alice@example.com",
			Subject: wantSubject,
			Text:    wantText,
			HTML:    wantHTML,
		})
		if err != nil {
			t.Fatalf("Send() error = %v", err)
		}

		srv.mu.Lock()
		raw := srv.data
		mailFrom := srv.mailFrom
		rcptTo := srv.rcptTo
		srv.mu.Unlock()

		if !strings.Contains(mailFrom, "noreply@ringi.local") {
			t.Fatalf("MAIL FROM = %q, want noreply@ringi.local", mailFrom)
		}
		if !strings.Contains(rcptTo, "alice@example.com") {
			t.Fatalf("RCPT TO = %q, want alice@example.com", rcptTo)
		}

		parsed, err := stdmail.ReadMessage(strings.NewReader(raw))
		if err != nil {
			t.Fatalf("ReadMessage() error = %v\nraw:\n%s", err, raw)
		}
		if got := parsed.Header.Get("From"); got != `"Ringi" <noreply@ringi.local>` {
			t.Fatalf("From = %q, want %q", got, `"Ringi" <noreply@ringi.local>`)
		}
		if got := parsed.Header.Get("To"); got != "alice@example.com" {
			t.Fatalf("To = %q, want alice@example.com", got)
		}
		if got := parsed.Header.Get("MIME-Version"); got != "1.0" {
			t.Fatalf("MIME-Version = %q, want 1.0", got)
		}
		if got := parsed.Header.Get("Date"); got == "" {
			t.Fatal("Date header missing")
		} else if _, derr := stdmail.ParseDate(got); derr != nil {
			t.Fatalf("Date header %q invalid: %v", got, derr)
		}
		if got := parsed.Header.Get("Message-ID"); !strings.HasPrefix(got, "<") || !strings.HasSuffix(got, "@ringi.local>") {
			t.Fatalf("Message-ID = %q, want <...@ringi.local>", got)
		}

		rawSubj := parsed.Header.Get("Subject")
		if !strings.Contains(rawSubj, "=?utf-8?q?") && !strings.Contains(rawSubj, "=?UTF-8?Q?") {
			t.Fatalf("Subject %q is not Q-encoded UTF-8", rawSubj)
		}
		dec := new(mime.WordDecoder)
		decodedSubj, err := dec.DecodeHeader(rawSubj)
		if err != nil {
			t.Fatalf("DecodeHeader(%q) error = %v", rawSubj, err)
		}
		if decodedSubj != wantSubject {
			t.Fatalf("decoded Subject = %q, want %q", decodedSubj, wantSubject)
		}

		ct, params, err := mime.ParseMediaType(parsed.Header.Get("Content-Type"))
		if err != nil {
			t.Fatalf("ParseMediaType() error = %v", err)
		}
		if ct != "multipart/alternative" {
			t.Fatalf("Content-Type = %q, want multipart/alternative", ct)
		}

		mr := multipart.NewReader(parsed.Body, params["boundary"])
		var contentTypes []string
		var bodies []string
		for {
			p, perr := mr.NextRawPart()
			if perr == io.EOF {
				break
			}
			if perr != nil {
				t.Fatalf("NextPart() error = %v", perr)
			}
			if cte := p.Header.Get("Content-Transfer-Encoding"); cte != "quoted-printable" {
				t.Fatalf("part Content-Transfer-Encoding = %q, want quoted-printable", cte)
			}
			pct, _, _ := mime.ParseMediaType(p.Header.Get("Content-Type"))
			contentTypes = append(contentTypes, pct)
			decoded, derr := io.ReadAll(quotedprintable.NewReader(p))
			if derr != nil {
				t.Fatalf("decode quoted-printable part: %v", derr)
			}
			bodies = append(bodies, string(decoded))
		}
		if len(contentTypes) != 2 || contentTypes[0] != "text/plain" || contentTypes[1] != "text/html" {
			t.Fatalf("MIME part order = %v, want [text/plain text/html]", contentTypes)
		}
		if !bytes.Equal([]byte(bodies[0]), []byte(wantText)) {
			t.Fatalf("plain part = %q, want %q", bodies[0], wantText)
		}
		if bodies[1] != wantHTML {
			t.Fatalf("html part = %q, want %q", bodies[1], wantHTML)
		}
	})

	t.Run("propagates smtp rcpt error", func(t *testing.T) {
		t.Parallel()
		srv := startFakeSMTPServer(t, "550 5.1.1 User unknown")
		sender := mail.NewSMTPSender(srv.ln.Addr().String(), "noreply@ringi.local", "")

		err := sender.Send(t.Context(), mail.Message{
			To:      "missing@example.com",
			Subject: "Test",
			Text:    "Body",
		})
		if err == nil || !strings.Contains(err.Error(), "550") {
			t.Fatalf("Send() error = %v, want 550 error", err)
		}
	})

	t.Run("honors canceled context", func(t *testing.T) {
		t.Parallel()
		srv := startFakeSMTPServer(t, "")
		sender := mail.NewSMTPSender(srv.ln.Addr().String(), "noreply@ringi.local", "")

		ctx, cancel := context.WithTimeout(t.Context(), 1*time.Nanosecond)
		cancel()
		err := sender.Send(ctx, mail.Message{
			To:      "alice@example.com",
			Subject: "Test",
			Text:    "Body",
		})
		if err == nil {
			t.Fatal("Send() succeeded with canceled context, want error")
		}
	})
}

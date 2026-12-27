package mail_test

import (
	"bufio"
	"context"
	"net"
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

	t.Run("delivers envelope and headers", func(t *testing.T) {
		t.Parallel()
		srv := startFakeSMTPServer(t, "")
		sender := mail.NewSMTPSender(srv.ln.Addr().String(), "noreply@ringi.local", "Ringi")

		err := sender.Send(t.Context(), mail.Message{
			To:      "alice@example.com",
			Subject: "Test Subject",
			Text:    "Hello body\r\n",
		})
		if err != nil {
			t.Fatalf("Send() error = %v", err)
		}

		srv.mu.Lock()
		defer srv.mu.Unlock()
		if !strings.Contains(srv.mailFrom, "noreply@ringi.local") {
			t.Fatalf("MAIL FROM = %q, want noreply@ringi.local", srv.mailFrom)
		}
		if !strings.Contains(srv.rcptTo, "alice@example.com") {
			t.Fatalf("RCPT TO = %q, want alice@example.com", srv.rcptTo)
		}
		if !strings.Contains(srv.data, "Subject: Test Subject\r\n") {
			t.Fatalf("DATA missing Subject: %q", srv.data)
		}
		if !strings.Contains(srv.data, "From: \"Ringi\" <noreply@ringi.local>\r\n") {
			t.Fatalf("DATA missing From header: %q", srv.data)
		}
		if !strings.Contains(srv.data, "Hello body\r\n") {
			t.Fatalf("DATA missing body: %q", srv.data)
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

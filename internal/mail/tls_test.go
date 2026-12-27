package mail_test

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/mail"
)

func selfSignedTLSConfig(t *testing.T) (*tls.Config, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tmpl := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		DNSNames:     []string{"localhost"},
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create cert: %v", err)
	}
	cert := tls.Certificate{
		Certificate: [][]byte{der},
		PrivateKey:  key,
	}
	parsed, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("parse cert: %v", err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(parsed)
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}, pool
}

type tlsFakeSMTP struct {
	ln            net.Listener
	serverTLS     *tls.Config
	advertiseTLS  bool
	implicitTLS   bool
	mu            sync.Mutex
	sawStartTLS   bool
	sawAuthPlain  bool
	receivedCount int
	wg            sync.WaitGroup
}

func startTLSFakeSMTP(t *testing.T, serverTLS *tls.Config, advertiseTLS, implicitTLS bool) *tlsFakeSMTP {
	t.Helper()
	var ln net.Listener
	var err error
	if implicitTLS {
		ln, err = tls.Listen("tcp", "127.0.0.1:0", serverTLS)
	} else {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	s := &tlsFakeSMTP{
		ln:           ln,
		serverTLS:    serverTLS,
		advertiseTLS: advertiseTLS,
		implicitTLS:  implicitTLS,
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		for {
			conn, aerr := ln.Accept()
			if aerr != nil {
				return
			}
			s.handle(conn)
		}
	}()
	t.Cleanup(func() {
		_ = ln.Close()
		s.wg.Wait()
	})
	return s
}

func (s *tlsFakeSMTP) handle(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	_, _ = conn.Write([]byte("220 fake.local ESMTP ready\r\n"))
	br := bufio.NewReader(conn)
	upgraded := s.implicitTLS
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return
		}
		trimmed := strings.TrimRight(line, "\r\n")
		upper := strings.ToUpper(trimmed)
		switch {
		case strings.HasPrefix(upper, "EHLO"), strings.HasPrefix(upper, "HELO"):
			_, _ = conn.Write([]byte("250-fake.local\r\n"))
			if s.advertiseTLS && !upgraded {
				_, _ = conn.Write([]byte("250-STARTTLS\r\n"))
			}
			if upgraded {
				_, _ = conn.Write([]byte("250-AUTH PLAIN\r\n"))
			}
			_, _ = conn.Write([]byte("250 OK\r\n"))
		case upper == "STARTTLS":
			s.mu.Lock()
			s.sawStartTLS = true
			s.mu.Unlock()
			_, _ = conn.Write([]byte("220 Ready to start TLS\r\n"))
			tlsConn := tls.Server(conn, s.serverTLS)
			if err := tlsConn.Handshake(); err != nil {
				return
			}
			conn = tlsConn
			br = bufio.NewReader(conn)
			upgraded = true
		case strings.HasPrefix(upper, "AUTH PLAIN"):
			s.mu.Lock()
			s.sawAuthPlain = true
			s.mu.Unlock()
			_, _ = conn.Write([]byte("235 2.7.0 Authentication successful\r\n"))
		case strings.HasPrefix(upper, "MAIL FROM:"), strings.HasPrefix(upper, "RCPT TO:"):
			_, _ = conn.Write([]byte("250 Ok\r\n"))
		case upper == "DATA":
			_, _ = conn.Write([]byte("354 End data\r\n"))
			for {
				dl, derr := br.ReadString('\n')
				if derr != nil {
					return
				}
				if strings.TrimRight(dl, "\r\n") == "." {
					break
				}
			}
			s.mu.Lock()
			s.receivedCount++
			s.mu.Unlock()
			_, _ = conn.Write([]byte("250 Ok\r\n"))
		case upper == "QUIT":
			_, _ = conn.Write([]byte("221 Bye\r\n"))
			return
		default:
			_, _ = conn.Write([]byte("250 Ok\r\n"))
		}
	}
}

func TestSMTPSender_TLSAndAuth(t *testing.T) {
	t.Parallel()
	serverTLS, rootPool := selfSignedTLSConfig(t)

	t.Run("starttls refuses server without STARTTLS extension", func(t *testing.T) {
		t.Parallel()
		srv := startTLSFakeSMTP(t, serverTLS, false, false)
		sender := mail.NewSMTPSenderWithOptions(mail.SMTPOptions{
			Addr:      srv.ln.Addr().String(),
			From:      "noreply@ringi.local",
			TLSMode:   mail.TLSModeStartTLS,
			TLSConfig: &tls.Config{RootCAs: rootPool, ServerName: "127.0.0.1", MinVersion: tls.VersionTLS12},
		})
		err := sender.Send(t.Context(), mail.Message{To: "a@example.com", Subject: "s", Text: "b"})
		if err == nil || !strings.Contains(err.Error(), "STARTTLS") {
			t.Fatalf("expected STARTTLS refusal error, got %v", err)
		}
	})

	t.Run("starttls upgrades and authenticates over TLS", func(t *testing.T) {
		t.Parallel()
		srv := startTLSFakeSMTP(t, serverTLS, true, false)
		sender := mail.NewSMTPSenderWithOptions(mail.SMTPOptions{
			Addr:      srv.ln.Addr().String(),
			From:      "noreply@ringi.local",
			Username:  "mailer",
			Password:  "secret",
			TLSMode:   mail.TLSModeStartTLS,
			TLSConfig: &tls.Config{RootCAs: rootPool, ServerName: "127.0.0.1", MinVersion: tls.VersionTLS12},
		})
		if err := sender.Send(t.Context(), mail.Message{To: "a@example.com", Subject: "s", Text: "b"}); err != nil {
			t.Fatalf("Send() error = %v", err)
		}
		srv.mu.Lock()
		defer srv.mu.Unlock()
		if !srv.sawStartTLS || !srv.sawAuthPlain || srv.receivedCount != 1 {
			t.Fatalf("unexpected state: starttls=%v auth=%v count=%d", srv.sawStartTLS, srv.sawAuthPlain, srv.receivedCount)
		}
	})

	t.Run("implicit dials over TLS and authenticates", func(t *testing.T) {
		t.Parallel()
		srv := startTLSFakeSMTP(t, serverTLS, false, true)
		sender := mail.NewSMTPSenderWithOptions(mail.SMTPOptions{
			Addr:      srv.ln.Addr().String(),
			From:      "noreply@ringi.local",
			Username:  "mailer",
			Password:  "secret",
			TLSMode:   mail.TLSModeImplicit,
			TLSConfig: &tls.Config{RootCAs: rootPool, ServerName: "127.0.0.1", MinVersion: tls.VersionTLS12},
		})
		if err := sender.Send(t.Context(), mail.Message{To: "a@example.com", Subject: "s", Text: "b"}); err != nil {
			t.Fatalf("Send() error = %v", err)
		}
		srv.mu.Lock()
		defer srv.mu.Unlock()
		if !srv.sawAuthPlain || srv.receivedCount != 1 {
			t.Fatalf("unexpected state: auth=%v count=%d", srv.sawAuthPlain, srv.receivedCount)
		}
	})

	t.Run("none mode never sends AUTH even when credentials are set", func(t *testing.T) {
		t.Parallel()
		srv := startTLSFakeSMTP(t, serverTLS, false, false)
		sender := mail.NewSMTPSenderWithOptions(mail.SMTPOptions{
			Addr:     srv.ln.Addr().String(),
			From:     "noreply@ringi.local",
			Username: "mailer",
			Password: "secret",
			TLSMode:  mail.TLSModeNone,
		})
		if err := sender.Send(t.Context(), mail.Message{To: "a@example.com", Subject: "s", Text: "b"}); err != nil {
			t.Fatalf("Send() error = %v", err)
		}
		srv.mu.Lock()
		defer srv.mu.Unlock()
		if srv.sawAuthPlain {
			t.Fatal("AUTH PLAIN must never be sent over plaintext none mode")
		}
	})

	t.Run("semaphore timeout cancels waiting sender", func(t *testing.T) {
		t.Parallel()
		// Hold the single slot open with a listener that accepts and blocks.
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("listen: %v", err)
		}
		defer func() { _ = ln.Close() }()
		done := make(chan struct{})
		go func() {
			defer close(done)
			c, aerr := ln.Accept()
			if aerr != nil {
				return
			}
			defer func() { _ = c.Close() }()
			<-done
		}()

		sender := mail.NewSMTPSenderWithOptions(mail.SMTPOptions{
			Addr:          ln.Addr().String(),
			From:          "noreply@ringi.local",
			TLSMode:       mail.TLSModeNone,
			Timeout:       200 * time.Millisecond,
			MaxConcurrent: 1,
		})

		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = sender.Send(t.Context(), mail.Message{To: "a@example.com", Subject: "s", Text: "b"})
		}()

		time.Sleep(25 * time.Millisecond)
		ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		defer cancel()
		if err := sender.Send(ctx, mail.Message{To: "b@example.com", Subject: "s", Text: "b"}); err == nil {
			t.Fatal("expected slot wait timeout error, got nil")
		}
		wg.Wait()
	})
}

package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/mail"
)

type fakeMailSender struct {
	got mail.Message
	err error
}

func (f *fakeMailSender) Send(_ context.Context, msg mail.Message) error {
	f.got = msg
	return f.err
}

func TestSMTPOTPMailer_SendEmailOTP(t *testing.T) {
	t.Parallel()

	renderer, err := mail.NewRenderer(mail.RendererConfig{
		ProductName: "Ringi",
		Environment: "development",
		Year:        2026,
	})
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	t.Run("renders localized subject, text, and html", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMailSender{}
		adapter := &smtpOTPMailer{sender: fake, renderer: renderer}
		exp := time.Date(2026, 12, 27, 1, 0, 0, 0, time.UTC)

		err := adapter.SendEmailOTP(t.Context(), auth.EmailOTPMessage{
			ToEmail:     "alice@example.com",
			DisplayName: "Alice",
			Locale:      "en",
			Code:        "123456",
			ExpiresAt:   exp,
			ValidFor:    5 * time.Minute,
		})
		if err != nil {
			t.Fatalf("SendEmailOTP() error = %v", err)
		}
		if fake.got.To != "alice@example.com" {
			t.Fatalf("To = %q, want alice@example.com", fake.got.To)
		}
		if fake.got.Subject != "Ringi verification code" {
			t.Fatalf("Subject = %q, want English subject", fake.got.Subject)
		}
		if !strings.Contains(fake.got.Text, "123456") || !strings.Contains(fake.got.Text, "Hello Alice") {
			t.Fatalf("Text = %q, missing code or greeting", fake.got.Text)
		}
		if !strings.Contains(fake.got.HTML, "123456") || !strings.Contains(fake.got.HTML, "Hello Alice") {
			t.Fatalf("HTML missing code or greeting")
		}
	})

	t.Run("propagates sender error", func(t *testing.T) {
		t.Parallel()
		wantErr := errors.New("smtp down")
		adapter := &smtpOTPMailer{sender: &fakeMailSender{err: wantErr}, renderer: renderer}

		err := adapter.SendEmailOTP(t.Context(), auth.EmailOTPMessage{
			ToEmail:   "alice@example.com",
			Code:      "123456",
			ExpiresAt: time.Now(),
		})
		if !errors.Is(err, wantErr) {
			t.Fatalf("SendEmailOTP() error = %v, want %v", err, wantErr)
		}
	})
}

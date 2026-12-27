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

	t.Run("preserves existing subject and body", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMailSender{}
		adapter := &smtpOTPMailer{sender: fake}
		exp := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)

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
		if fake.got.Subject != "Ringi 二要素認証コード / Verification Code" {
			t.Fatalf("Subject = %q, want existing bilingual subject", fake.got.Subject)
		}
		if !strings.Contains(fake.got.Text, "123456") || !strings.Contains(fake.got.Text, "2026-12-27T10:00:00Z") {
			t.Fatalf("Text = %q, missing code or expiry", fake.got.Text)
		}
	})

	t.Run("propagates sender error", func(t *testing.T) {
		t.Parallel()
		wantErr := errors.New("smtp down")
		adapter := &smtpOTPMailer{sender: &fakeMailSender{err: wantErr}}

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

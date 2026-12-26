package auth_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
)

type failingAuditRecorder struct {
	err error
}

func (f failingAuditRecorder) RecordAuditEvent(context.Context, auth.AuditEntry) error {
	return f.err
}

type notFoundLoginUsers struct{}

func (notFoundLoginUsers) GetAuthUserByEmail(context.Context, string) (auth.UserRecord, error) {
	return auth.UserRecord{}, auth.ErrNotFound
}

func TestServiceAuditFailureLogsAndIncrementsCounter(t *testing.T) {
	t.Parallel()

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))
	now := time.Date(2026, 12, 22, 14, 0, 0, 0, time.UTC)

	svc, err := auth.NewService(auth.ServiceConfig{
		Audit:       failingAuditRecorder{err: errors.New("audit ledger unavailable")},
		LoginUsers:  notFoundLoginUsers{},
		OTPAttempts: &stubOTPStore{},
		Throttles:   stubThrottleStore{},
		Logger:      logger,
		Clock:       func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	// Auth stays fail-open (returns ErrInvalidCredentials, not the audit error).
	_, err = svc.Login(context.Background(), "nobody@example.com", "wrong-password-123")
	if !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("Login() error = %v, want ErrInvalidCredentials", err)
	}
	if got := svc.AuditFailureCount(); got != 1 {
		t.Fatalf("AuditFailureCount() = %d, want 1", got)
	}
	logOut := logBuf.String()
	if !strings.Contains(logOut, "auth audit event write failed") || !strings.Contains(logOut, "audit ledger unavailable") {
		t.Fatalf("expected structured error log for audit failure, got: %s", logOut)
	}
}

func TestNewService_RequiresOTPAttemptsAndThrottles(t *testing.T) {
	t.Parallel()

	if _, err := auth.NewService(auth.ServiceConfig{Throttles: stubThrottleStore{}}); err == nil {
		t.Fatal("NewService with nil OTPAttempts succeeded, want error")
	}
	if _, err := auth.NewService(auth.ServiceConfig{OTPAttempts: &stubOTPStore{}}); err == nil {
		t.Fatal("NewService with nil Throttles succeeded, want error")
	}
}

package auth_test

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
)

func TestService_AuthenticateSession_TouchThrottleAndErrorLogging(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	baseSess, tok, err := auth.NewSession("s-1", "u-1", auth.MethodEmailOTP, "", "", func() time.Time { return now }, time.Hour)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}

	newSvc := func(lastSeen time.Time, touchErr error) (*auth.Service, *stubSessionStore) {
		sess := baseSess
		sess.LastSeenAt = lastSeen
		sessStore := &stubSessionStore{
			sessions: map[string]auth.Session{
				sess.ID: sess,
			},
			active:   map[string]bool{"u-1": true},
			touchErr: touchErr,
		}
		acctStore := &stubAccountStore{
			profiles: map[string]auth.AuthenticatedProfile{
				"u-1": {ID: "u-1", IsActive: true},
			},
		}
		svc, err := auth.NewService(auth.ServiceConfig{
			Sessions:    sessStore,
			Accounts:    acctStore,
			OTPAttempts: &stubOTPStore{},
			Throttles:   stubThrottleStore{},
			Clock:       func() time.Time { return now },
			CSRFSecret:  []byte("test-csrf-secret-32-bytes-minimum"),
		})
		if err != nil {
			t.Fatalf("NewService: %v", err)
		}
		return svc, sessStore
	}

	t.Run("skips touch when last_seen_at is within 1 minute", func(t *testing.T) {
		svc, sessStore := newSvc(now.Add(-30*time.Second), nil)
		p, err := svc.AuthenticateSession(t.Context(), string(tok))
		if err != nil {
			t.Fatalf("AuthenticateSession: %v", err)
		}
		if p.UserID != "u-1" {
			t.Fatalf("UserID = %q, want u-1", p.UserID)
		}
		if len(sessStore.touched) != 0 {
			t.Fatalf("expected touch to be throttled, got touched=%v", sessStore.touched)
		}
	})

	t.Run("touches when last_seen_at is at least 1 minute old", func(t *testing.T) {
		svc, sessStore := newSvc(now.Add(-time.Minute), nil)
		if _, err := svc.AuthenticateSession(t.Context(), string(tok)); err != nil {
			t.Fatalf("AuthenticateSession: %v", err)
		}
		if len(sessStore.touched) != 1 || sessStore.touched[0] != "s-1" {
			t.Fatalf("touched = %v, want [s-1]", sessStore.touched)
		}
	})

	t.Run("logs structured warning on touch failure without rejecting valid session", func(t *testing.T) {
		var buf bytes.Buffer
		prev := slog.Default()
		slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
		t.Cleanup(func() { slog.SetDefault(prev) })

		svc, sessStore := newSvc(now.Add(-2*time.Minute), errors.New("write contention"))
		p, err := svc.AuthenticateSession(t.Context(), string(tok))
		if err != nil {
			t.Fatalf("AuthenticateSession returned error on touch failure: %v", err)
		}
		if p.UserID != "u-1" {
			t.Fatalf("UserID = %q, want u-1", p.UserID)
		}
		if len(sessStore.touched) != 1 {
			t.Fatalf("touched = %v, want 1 attempt", sessStore.touched)
		}
		logged := buf.String()
		if !strings.Contains(logged, "failed to touch session last_seen_at") || !strings.Contains(logged, "write contention") {
			t.Fatalf("expected structured warning log for touch failure, got: %s", logged)
		}
	})
}

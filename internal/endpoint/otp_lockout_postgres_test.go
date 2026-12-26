package endpoint_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
)

func (s *endpointStack) startEmailOTPLogin(t *testing.T, email, password string) (*http.Cookie, string) {
	t.Helper()
	rec := s.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": password,
	}, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/auth/login(%s) = %d, body=%s", email, rec.Code, rec.Body.String())
	}
	preCk := findCookie(rec.Result().Cookies(), httpapi.PreAuthCookieName)
	if preCk == nil || preCk.Value == "" {
		t.Fatalf("missing %s cookie on login", httpapi.PreAuthCookieName)
	}
	return preCk, s.mailer.lastCodeFor(t, email)
}

func TestEmailOTP_ConcurrentWrongCodesBoundAttempts(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping real-Postgres OTP concurrency test in -short mode")
	}

	const iterations = 3
	for iter := 1; iter <= iterations; iter++ {
		s := newEndpointStack(t)
		dept := s.seedDepartment(t, "SEC", "セキュリティ", "Security")
		user := s.seedUser(t, "otp-race@ringi.local", "ValidPassphrase-2026!", "テスト", "Test", dept.ID, org.TierEmployee, "applicant")

		preCookie, correctCode := s.startEmailOTPLogin(t, user.Email, "ValidPassphrase-2026!")
		wrongCode := "000000"
		if correctCode == wrongCode {
			wrongCode = "999999"
		}

		// Launch 50 parallel wrong OTP verifications against the same challenge.
		const workers = 50
		start := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(workers)
		for range workers {
			go func() {
				defer wg.Done()
				<-start
				body, _ := json.Marshal(map[string]string{"code": wrongCode})
				req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/2fa/email/verify", bytes.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				req.AddCookie(preCookie)
				rec := httptest.NewRecorder()
				s.server.ServeHTTP(rec, req)
			}()
		}
		close(start)
		wg.Wait()

		var attempts, maxAttempts int
		if err := s.pool.QueryRow(t.Context(),
			`SELECT attempts, max_attempts FROM auth_challenges WHERE user_id = $1::uuid ORDER BY created_at DESC LIMIT 1`,
			user.ID,
		).Scan(&attempts, &maxAttempts); err != nil {
			t.Fatalf("iter %d: query auth_challenges: %v", iter, err)
		}
		if attempts > maxAttempts {
			t.Fatalf("iter %d: attempts = %d exceeds max_attempts = %d (concurrent OTP lockout race)", iter, attempts, maxAttempts)
		}
		if attempts != maxAttempts {
			t.Fatalf("iter %d: attempts = %d, want %d", iter, attempts, maxAttempts)
		}

		// Correct code submitted after hitting the lockout limit must fail with 429.
		body, _ := json.Marshal(map[string]string{"code": correctCode})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/2fa/email/verify", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(preCookie)
		rec := httptest.NewRecorder()
		s.server.ServeHTTP(rec, req)
		if rec.Code != http.StatusTooManyRequests {
			t.Fatalf("iter %d: valid code after lockout status = %d, want 429", iter, rec.Code)
		}
	}
}

func TestEmailOTP_ExpiredAndLockedChallengeCannotConsume(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping real-Postgres OTP expiry consume test in -short mode")
	}

	s := newEndpointStack(t)
	ctx := t.Context()
	dept := s.seedDepartment(t, "EXP", "期限確認", "Expiry")
	user := s.seedUser(t, "otp-expiry@ringi.local", "ValidPassphrase-2026!", "テスト", "Test", dept.ID, org.TierEmployee, "applicant")

	// 1. Expired challenge must be refused directly by store ConsumeChallengeAndCreateSession (SQL predicate).
	preCookie, code := s.startEmailOTPLogin(t, user.Email, "ValidPassphrase-2026!")

	var expiredChID string
	if err := s.pool.QueryRow(ctx,
		`UPDATE auth_challenges SET expires_at = now() - interval '1 minute' WHERE user_id = $1::uuid AND consumed_at IS NULL RETURNING id`,
		user.ID,
	).Scan(&expiredChID); err != nil {
		t.Fatalf("expire challenge: %v", err)
	}

	sess, _, err := auth.NewSession("00000000-0000-4000-8000-000000000901", user.ID, auth.MethodEmailOTP, "test", "127.0.0.1", s.clock.Now, time.Hour)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	sess.CSRFTokenHash = auth.HashCSRFToken("dummy-csrf-token-for-expiry-test")
	if _, err := s.authStore.ConsumeChallengeAndCreateSession(ctx, expiredChID, sess, dept.ID); err == nil {
		t.Fatal("ConsumeChallengeAndCreateSession succeeded on expired challenge, want error")
	}

	// HTTP verify with valid code on expired challenge must also fail and leave consumed_at NULL.
	body, _ := json.Marshal(map[string]string{"code": code})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/2fa/email/verify", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(preCookie)
	rec := httptest.NewRecorder()
	s.server.ServeHTTP(rec, req)
	if rec.Code == http.StatusOK {
		t.Fatalf("expired challenge verify returned 200, want error")
	}
	var consumedAt *time.Time
	if err := s.pool.QueryRow(ctx,
		`SELECT consumed_at FROM auth_challenges WHERE id = $1::uuid`,
		expiredChID,
	).Scan(&consumedAt); err != nil {
		t.Fatalf("query consumed_at: %v", err)
	}
	if consumedAt != nil {
		t.Fatalf("expired challenge was consumed at %v", consumedAt)
	}

	// 2. Over-limit challenge (attempts > max_attempts) must be refused directly by store ConsumeChallengeAndCreateSession.
	_, _ = s.startEmailOTPLogin(t, user.Email, "ValidPassphrase-2026!")
	var lockedChID string
	if err := s.pool.QueryRow(ctx,
		`UPDATE auth_challenges SET attempts = max_attempts + 1 WHERE user_id = $1::uuid AND consumed_at IS NULL RETURNING id`,
		user.ID,
	).Scan(&lockedChID); err != nil {
		t.Fatalf("lock challenge: %v", err)
	}
	sess2, _, err := auth.NewSession("00000000-0000-4000-8000-000000000902", user.ID, auth.MethodEmailOTP, "test", "127.0.0.1", s.clock.Now, time.Hour)
	if err != nil {
		t.Fatalf("NewSession(2): %v", err)
	}
	sess2.CSRFTokenHash = auth.HashCSRFToken("dummy-csrf-token-for-lock-test")
	if _, err := s.authStore.ConsumeChallengeAndCreateSession(ctx, lockedChID, sess2, dept.ID); err == nil {
		t.Fatal("ConsumeChallengeAndCreateSession succeeded on over-limit challenge, want error")
	}
}

func TestEmailOTP_FifthReservedAttemptAllowedSixthRejected(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping real-Postgres OTP final-attempt test in -short mode")
	}

	s := newEndpointStack(t)
	dept := s.seedDepartment(t, "FIN", "最終試行", "FinalAttempt")

	t.Run("4 wrong then correct on 5th succeeds", func(t *testing.T) {
		user := s.seedUser(t, "otp-5th-ok@ringi.local", "ValidPassphrase-2026!", "テスト", "Test", dept.ID, org.TierEmployee, "applicant")
		preCookie, correctCode := s.startEmailOTPLogin(t, user.Email, "ValidPassphrase-2026!")
		wrongCode := "000000"
		if correctCode == wrongCode {
			wrongCode = "999999"
		}

		for i := 1; i <= 4; i++ {
			rec := s.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{"code": wrongCode}, []*http.Cookie{preCookie}, nil)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("attempt %d status = %d, want 401", i, rec.Code)
			}
		}

		rec := s.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{"code": correctCode}, []*http.Cookie{preCookie}, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("5th attempt with correct code status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
		}
	})

	t.Run("5 wrong then correct on 6th fails", func(t *testing.T) {
		user := s.seedUser(t, "otp-6th-fail@ringi.local", "ValidPassphrase-2026!", "テスト", "Test", dept.ID, org.TierEmployee, "applicant")
		preCookie, correctCode := s.startEmailOTPLogin(t, user.Email, "ValidPassphrase-2026!")
		wrongCode := "000000"
		if correctCode == wrongCode {
			wrongCode = "999999"
		}

		for i := 1; i <= 4; i++ {
			rec := s.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{"code": wrongCode}, []*http.Cookie{preCookie}, nil)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("attempt %d status = %d, want 401", i, rec.Code)
			}
		}
		fifth := s.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{"code": wrongCode}, []*http.Cookie{preCookie}, nil)
		if fifth.Code != http.StatusTooManyRequests {
			t.Fatalf("5th wrong attempt status = %d, want 429", fifth.Code)
		}

		sixth := s.doJSON(t, http.MethodPost, "/api/v1/auth/2fa/email/verify", map[string]string{"code": correctCode}, []*http.Cookie{preCookie}, nil)
		if sixth.Code != http.StatusTooManyRequests {
			t.Fatalf("6th attempt with correct code status = %d, want 429 (body=%s)", sixth.Code, sixth.Body.String())
		}
	})
}

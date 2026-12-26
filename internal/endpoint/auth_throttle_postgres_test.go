package endpoint_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
)

func TestLoginThrottle_LockoutUnknownEmailParityAndReset(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping real-Postgres login throttle test in -short mode")
	}

	s := newEndpointStack(t)
	ctx := t.Context()
	dept := s.seedDepartment(t, "THR", "スロットル", "Throttle")
	knownEmail := "throttled@ringi.local"
	unknownEmail := "nonexistent@ringi.local"
	correctPass := "CorrectPassphrase-2026!"
	wrongPass := "WrongPassphrase-2026!"
	s.seedUser(t, knownEmail, correctPass, "制限", "Throttled", dept.ID, org.TierEmployee, "applicant")

	doLogin := func(email, password string) *httptest.ResponseRecorder {
		return s.doJSON(t, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email":    email,
			"password": password,
		}, nil, nil)
	}

	// 10 wrong attempts lock knownEmail.
	for i := 1; i <= 10; i++ {
		rec := doLogin(knownEmail, wrongPass)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("known attempt %d status = %d, want 401", i, rec.Code)
		}
	}

	// 20 additional attempts against the locked email must ALL return 429 and write ZERO extra audit events.
	var lockedKnown *httptest.ResponseRecorder
	for i := 1; i <= 20; i++ {
		pw := wrongPass
		if i == 1 {
			pw = correctPass
		}
		lockedKnown = doLogin(knownEmail, pw)
		if lockedKnown.Code != http.StatusTooManyRequests {
			t.Fatalf("locked known attempt %d status = %d, want 429 (body=%s)", i, lockedKnown.Code, lockedKnown.Body.String())
		}
	}

	// Verify exactly ONE auth.login_throttled audit row was written for knownEmail's lock (and zero PII/secrets).
	rowsBeforeUnknown, err := s.pool.Query(ctx, `SELECT metadata::text FROM audit_events WHERE event_type = 'auth.login_throttled'`)
	if err != nil {
		t.Fatalf("query auth.login_throttled audit_events (known): %v", err)
	}
	knownAuditCount := 0
	for rowsBeforeUnknown.Next() {
		var meta string
		if err := rowsBeforeUnknown.Scan(&meta); err != nil {
			rowsBeforeUnknown.Close()
			t.Fatalf("scan metadata: %v", err)
		}
		knownAuditCount++
		if strings.Contains(meta, knownEmail) || strings.Contains(meta, wrongPass) || strings.Contains(meta, correctPass) {
			rowsBeforeUnknown.Close()
			t.Fatalf("auth.login_throttled metadata leaked PII/secret: %s", meta)
		}
	}
	rowsBeforeUnknown.Close()
	if knownAuditCount != 1 {
		t.Fatalf("expected exactly 1 auth.login_throttled event after 20 attempts on locked email, got %d", knownAuditCount)
	}

	// Unknown email behaves identically after 10 failures.
	for i := 1; i <= 10; i++ {
		rec := doLogin(unknownEmail, wrongPass)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("unknown attempt %d status = %d, want 401", i, rec.Code)
		}
	}
	lockedUnknown := doLogin(unknownEmail, wrongPass)
	if lockedUnknown.Code != http.StatusTooManyRequests {
		t.Fatalf("locked unknown status = %d, want 429", lockedUnknown.Code)
	}
	if lockedKnown.Body.String() != lockedUnknown.Body.String() {
		t.Fatalf("429 body mismatch known vs unknown: %q vs %q", lockedKnown.Body.String(), lockedUnknown.Body.String())
	}

	// Total audit rows must be exactly 2 (1 for knownEmail lock start + 1 for unknownEmail lock start).
	rows, err := s.pool.Query(ctx, `SELECT metadata::text FROM audit_events WHERE event_type = 'auth.login_throttled'`)
	if err != nil {
		t.Fatalf("query auth.login_throttled audit_events: %v", err)
	}
	defer rows.Close()
	auditCount := 0
	for rows.Next() {
		var meta string
		if err := rows.Scan(&meta); err != nil {
			t.Fatalf("scan metadata: %v", err)
		}
		auditCount++
		if strings.Contains(meta, knownEmail) || strings.Contains(meta, unknownEmail) || strings.Contains(meta, wrongPass) || strings.Contains(meta, correctPass) {
			t.Fatalf("auth.login_throttled metadata leaked PII/secret: %s", meta)
		}
	}
	if auditCount != 2 {
		t.Fatalf("expected exactly 2 auth.login_throttled audit rows (1 per lock), got %d", auditCount)
	}

	// Advancing past 15m lock window allows valid login and resets failures.
	s.clock.Advance(15*time.Minute + time.Second)
	okRec := doLogin(knownEmail, correctPass)
	if okRec.Code != http.StatusOK {
		t.Fatalf("login after lock expiry status = %d, want 200 (body=%s)", okRec.Code, okRec.Body.String())
	}

	// Confirm throttle row was reset (deleting on success).
	var remaining int
	keyHash := auth.HashThrottleKey(auth.ThrottleScopeLoginEmail, knownEmail)
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM auth_throttles WHERE scope = 'login_email' AND key_hash = $1`,
		keyHash,
	).Scan(&remaining); err != nil {
		t.Fatalf("query auth_throttles: %v", err)
	}
	if remaining != 0 {
		t.Fatalf("expected throttle row reset after successful login, got %d", remaining)
	}
}

func TestChangePassword_ConcurrentCASOnlyOneSucceeds(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping real-Postgres password CAS test in -short mode")
	}

	s := newEndpointStack(t)
	doc := loadOpenAPIDoc(t)
	dept := s.seedDepartment(t, "CAS", "パスワードCAS", "PasswordCAS")
	email := "cas@ringi.local"
	oldPass := "InitialPassphrase-2026!"
	s.seedUser(t, email, oldPass, "同時変更", "Concurrent", dept.ID, org.TierEmployee, "applicant")

	sessCookie, csrf := s.loginWithEmailOTP(t, doc, email, oldPass)

	// Fire two concurrent password changes with the exact same current_password.
	const workers = 2
	start := make(chan struct{})
	codes := make([]int, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func(idx int) {
			defer wg.Done()
			<-start
			newPass := "UpdatedPassphrase-A-2026!"
			if idx == 1 {
				newPass = "UpdatedPassphrase-B-2026!"
			}
			body, _ := json.Marshal(map[string]string{
				"current_password": oldPass,
				"new_password":     newPass,
			})
			req := httptest.NewRequest(http.MethodPut, "/api/v1/auth/me/password", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-CSRF-Token", csrf)
			req.AddCookie(sessCookie)
			rec := httptest.NewRecorder()
			s.server.ServeHTTP(rec, req)
			codes[idx] = rec.Code
		}(i)
	}
	close(start)
	wg.Wait()

	var okCount, conflictCount int
	for _, c := range codes {
		switch c {
		case http.StatusNoContent:
			okCount++
		case http.StatusConflict:
			conflictCount++
		}
	}
	if okCount != 1 || conflictCount != 1 {
		t.Fatalf("concurrent password changes statuses = %v, want exactly one 204 and one 409", codes)
	}
}

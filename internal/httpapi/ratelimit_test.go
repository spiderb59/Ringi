package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/httpapi"
)

type stubLoginAlwaysInvalid struct{}

func (stubLoginAlwaysInvalid) Login(context.Context, string, string) (auth.LoginResult, error) {
	return auth.LoginResult{}, auth.ErrInvalidCredentials
}

type stubPrincipalAuth struct {
	byToken map[string]auth.Principal
}

func (s stubPrincipalAuth) Authenticate(r *http.Request) (auth.Principal, error) {
	ck, err := r.Cookie(httpapi.SessionCookieName)
	if err != nil {
		return auth.Principal{}, auth.ErrUnauthenticated
	}
	p, ok := s.byToken[ck.Value]
	if !ok {
		return auth.Principal{}, auth.ErrUnauthenticated
	}
	return p, nil
}

type stubRevoker struct{}

func (stubRevoker) RevokeSession(context.Context, string, string) error { return nil }

func TestRateLimiter_BurstRefillAnd429Shape(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	rl := httpapi.NewRateLimiter(httpapi.RateLimitConfig{
		Enabled:       true,
		AuthPerMinute: 6, // 1 token per 10s
		AuthBurst:     2,
		Clock:         func() time.Time { return now },
	})
	srv := httpapi.NewServer(fakeMetaStore{}, nil, httpapi.Config{
		RateLimiter: rl,
		Handler:     httpapi.NewHandler(httpapi.HandlerDeps{Login: stubLoginAlwaysInvalid{}}),
	})

	doLogin := func(email, remoteAddr string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]string{"email": email, "password": "SomePassword123!"})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = remoteAddr
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		return rec
	}

	// Burst of 2 allowed (401 from stubLoginAlwaysInvalid).
	if rec := doLogin("known@ringi.local", "203.0.113.10:1234"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("req 1 status = %d, want 401", rec.Code)
	}
	if rec := doLogin("unknown@ringi.local", "203.0.113.10:1234"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("req 2 status = %d, want 401", rec.Code)
	}

	// 3rd request hits 429; known vs unknown emails return identical 429 body + Retry-After.
	recKnown := doLogin("known@ringi.local", "203.0.113.10:1234")
	recUnknown := doLogin("unknown@ringi.local", "203.0.113.10:1234")
	if recKnown.Code != http.StatusTooManyRequests || recUnknown.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 for both known/unknown, got %d / %d", recKnown.Code, recUnknown.Code)
	}
	if recKnown.Body.String() != recUnknown.Body.String() {
		t.Fatalf("429 body differs known vs unknown: %q vs %q", recKnown.Body.String(), recUnknown.Body.String())
	}
	var errBody struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(recKnown.Body.Bytes(), &errBody); err != nil {
		t.Fatalf("unmarshal 429 body: %v", err)
	}
	if errBody.Error.Code != "rate_limited" {
		t.Fatalf("error.code = %q, want rate_limited", errBody.Error.Code)
	}
	ra, err := strconv.Atoi(recKnown.Header().Get("Retry-After"))
	if err != nil || ra < 1 {
		t.Fatalf("Retry-After = %q, want positive integer seconds", recKnown.Header().Get("Retry-After"))
	}

	// Per-IP isolation: another IP still succeeds.
	if rec := doLogin("known@ringi.local", "203.0.113.11:1234"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("different IP status = %d, want 401", rec.Code)
	}

	// Refill: advance 10s -> 1 token refilled -> allowed again.
	now = now.Add(10 * time.Second)
	if rec := doLogin("known@ringi.local", "203.0.113.10:1234"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("after refill status = %d, want 401", rec.Code)
	}
}

func TestRateLimiter_PerUserIsolationAndExemptRoutes(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	rl := httpapi.NewRateLimiter(httpapi.RateLimitConfig{
		Enabled:           true,
		MutationPerMinute: 6,
		MutationBurst:     1,
		ReadPerMinute:     6,
		ReadBurst:         1,
		Clock:             func() time.Time { return now },
	})
	authn := stubPrincipalAuth{
		byToken: map[string]auth.Principal{
			"tok-a": {UserID: "user-a", SessionID: "sess-a", CSRFTokenHash: auth.HashCSRFToken("csrf-a")},
			"tok-b": {UserID: "user-b", SessionID: "sess-b", CSRFTokenHash: auth.HashCSRFToken("csrf-b")},
		},
	}
	srv := httpapi.NewServer(fakeMetaStore{}, nil, httpapi.Config{
		Authenticator: authn,
		RateLimiter:   rl,
		Handler:       httpapi.NewHandler(httpapi.HandlerDeps{Sessions: stubRevoker{}}),
	})

	callLogout := func(token, csrf string) int {
		req := httptest.NewRequest(http.MethodDelete, "/api/v1/auth/session", nil)
		req.RemoteAddr = "198.51.100.1:4000"
		req.AddCookie(&http.Cookie{Name: httpapi.SessionCookieName, Value: token})
		req.Header.Set(httpapi.CSRFHeaderName, csrf)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		return rec.Code
	}

	if got := callLogout("tok-a", "csrf-a"); got != http.StatusNoContent {
		t.Fatalf("user-a first logout = %d, want 204", got)
	}
	if got := callLogout("tok-a", "csrf-a"); got != http.StatusTooManyRequests {
		t.Fatalf("user-a second logout = %d, want 429", got)
	}
	// Same IP, different authenticated user is isolated.
	if got := callLogout("tok-b", "csrf-b"); got != http.StatusNoContent {
		t.Fatalf("user-b first logout = %d, want 204", got)
	}

	// Exempt probes never trip rate limiters.
	for _, path := range []string{"/healthz", "/readyz"} {
		for i := range 10 {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.RemoteAddr = "198.51.100.1:4000"
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("%s req %d status = %d, want 200", path, i, rec.Code)
			}
		}
	}
}

func TestRateLimiter_CleanupAndOverflowCap(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	rl := httpapi.NewRateLimiter(httpapi.RateLimitConfig{
		Enabled:       true,
		AuthPerMinute: 6,
		AuthBurst:     1,
		MaxEntries:    2,
		IdleTTL:       30 * time.Minute,
		Clock:         func() time.Time { return now },
	})
	srv := httpapi.NewServer(fakeMetaStore{}, nil, httpapi.Config{
		RateLimiter: rl,
		Handler:     httpapi.NewHandler(httpapi.HandlerDeps{Login: stubLoginAlwaysInvalid{}}),
	})

	hit := func(remoteAddr string) int {
		body, _ := json.Marshal(map[string]string{"email": "a@b.local", "password": "SomePassword123!"})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = remoteAddr
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		return rec.Code
	}

	// Fill map to MaxEntries=2.
	if got := hit("198.51.100.1:1000"); got != http.StatusUnauthorized {
		t.Fatalf("ip1 = %d, want 401", got)
	}
	if got := hit("198.51.100.2:1000"); got != http.StatusUnauthorized {
		t.Fatalf("ip2 = %d, want 401", got)
	}
	// Overflow keys share ONE overflow limiter (burst 1): first allowed, second 429, map capped at 2.
	if got := hit("198.51.100.3:1000"); got != http.StatusUnauthorized {
		t.Fatalf("ip3 overflow first = %d, want 401", got)
	}
	if got := hit("198.51.100.4:1000"); got != http.StatusTooManyRequests {
		t.Fatalf("ip4 overflow second = %d, want 429", got)
	}
	if got := rl.EntryCount(); got != 2 {
		t.Fatalf("EntryCount = %d, want capped at 2", got)
	}

	// Advance past IdleTTL -> cleanup removes idle entries.
	now = now.Add(31 * time.Minute)
	if removed := rl.Cleanup(now); removed != 2 {
		t.Fatalf("Cleanup removed %d entries, want 2", removed)
	}
	if got := rl.EntryCount(); got != 0 {
		t.Fatalf("EntryCount after cleanup = %d, want 0", got)
	}
}

func TestRateLimiter_TrustedProxiesIgnoresUntrustedXFF(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	rl := httpapi.NewRateLimiter(httpapi.RateLimitConfig{
		Enabled:        true,
		AuthPerMinute:  6,
		AuthBurst:      1,
		TrustedProxies: []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")},
		Clock:          func() time.Time { return now },
	})
	srv := httpapi.NewServer(fakeMetaStore{}, nil, httpapi.Config{
		RateLimiter: rl,
		Handler:     httpapi.NewHandler(httpapi.HandlerDeps{Login: stubLoginAlwaysInvalid{}}),
	})

	hit := func(remoteAddr, xff string) int {
		body, _ := json.Marshal(map[string]string{"email": "a@b.local", "password": "SomePassword123!"})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = remoteAddr
		if xff != "" {
			req.Header.Set("X-Forwarded-For", xff)
		}
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		return rec.Code
	}

	// Untrusted caller spoofing X-Forwarded-For is still keyed by RemoteAddr -> 2nd call hits 429.
	if got := hit("203.0.113.50:1234", "1.1.1.1"); got != http.StatusUnauthorized {
		t.Fatalf("untrusted 1 = %d, want 401", got)
	}
	if got := hit("203.0.113.50:1234", "2.2.2.2"); got != http.StatusTooManyRequests {
		t.Fatalf("untrusted spoofed XFF = %d, want 429", got)
	}

	// Trusted proxy honors right-most untrusted client IP in X-Forwarded-For.
	if got := hit("10.0.0.5:1234", "203.0.113.70, 10.0.0.6"); got != http.StatusUnauthorized {
		t.Fatalf("trusted client 1 = %d, want 401", got)
	}
	if got := hit("10.0.0.5:1234", "203.0.113.71, 10.0.0.6"); got != http.StatusUnauthorized {
		t.Fatalf("trusted client 2 = %d, want 401", got)
	}
}

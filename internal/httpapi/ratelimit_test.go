package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"go.yaml.in/yaml/v3"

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
		req.AddCookie(&http.Cookie{Name: httpapi.SessionCookieName, Value: token}) //nolint:gosec // G124: synthetic inbound request cookie in unit test.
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

func TestRateLimiter_IPv6NormalizedTo64AndIPv4MappedUnchanged(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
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

	// Two direct IPv6 addresses in the same /64 share one bucket.
	if got := hit("[2001:db8:1:2::1]:1234", ""); got != http.StatusUnauthorized {
		t.Fatalf("ipv6 /64 first = %d, want 401", got)
	}
	if got := hit("[2001:db8:1:2::beef]:1234", ""); got != http.StatusTooManyRequests {
		t.Fatalf("ipv6 same /64 second = %d, want 429", got)
	}
	// Different /64 gets its own bucket.
	if got := hit("[2001:db8:1:3::1]:1234", ""); got != http.StatusUnauthorized {
		t.Fatalf("ipv6 different /64 = %d, want 401", got)
	}

	// Trusted proxy X-Forwarded-For IPv6 addresses in same /64 share one bucket.
	if got := hit("10.0.0.5:1234", "2001:db8:9:a::10"); got != http.StatusUnauthorized {
		t.Fatalf("xff ipv6 first = %d, want 401", got)
	}
	if got := hit("10.0.0.5:1234", "2001:db8:9:a::20"); got != http.StatusTooManyRequests {
		t.Fatalf("xff ipv6 same /64 = %d, want 429", got)
	}

	// IPv4-mapped IPv6 shares the IPv4 bucket unchanged (not /64-collapsed across IPv4s).
	if got := hit("[::ffff:203.0.113.80]:1234", ""); got != http.StatusUnauthorized {
		t.Fatalf("ipv4-mapped first = %d, want 401", got)
	}
	if got := hit("203.0.113.80:1234", ""); got != http.StatusTooManyRequests {
		t.Fatalf("plain ipv4 same addr = %d, want 429", got)
	}
	if got := hit("[::ffff:203.0.113.81]:1234", ""); got != http.StatusUnauthorized {
		t.Fatalf("ipv4-mapped different ipv4 = %d, want 401", got)
	}
}

func TestRateLimiter_RouteCoverage(t *testing.T) {
	t.Parallel()

	rl := httpapi.NewRateLimiter(httpapi.RateLimitConfig{Enabled: true})
	// One non-nil field per route group causes NewServer to register every /api/v1 route.
	srv := httpapi.NewServer(fakeMetaStore{}, nil, httpapi.Config{
		TestdataEnabled: true,
		DevTools:        &fakeDevToolsService{},
		RateLimiter:     rl,
		Handler: httpapi.NewHandler(httpapi.HandlerDeps{
			Login:       stubLoginAlwaysInvalid{},
			ActiveDepts: &stubActiveDeptLister{},
			Catalog:     stubCatalogFlow{},
			Workflow:    stubWorkflowFlow{},
			Notify:      stubNotifyFlow{},
			OpsAudit:    stubOpsAuditFlow{},
		}),
	})

	exempt := map[string]bool{}
	var registered []string
	for _, r := range srv.Router().Routes() {
		if !strings.HasPrefix(r.Path, "/api/v1/") {
			continue
		}
		if r.Method == "echo_route_not_found" {
			continue
		}
		key := r.Method + " " + r.Path
		registered = append(registered, key)
		if exempt[key] {
			continue
		}
		if _, ok := rl.RouteTier(r.Method, r.Path); !ok {
			t.Errorf("route %s has no rate-limit tier and is not on the exempt list", key)
		}
	}
	if len(registered) == 0 {
		t.Fatal("expected to check at least one /api/v1 route")
	}

	raw, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatalf("read openapi.yaml: %v", err)
	}
	var spec struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("unmarshal openapi.yaml: %v", err)
	}
	paramRe := regexp.MustCompile(`\{([^}]+)\}`)
	httpMethods := map[string]bool{
		"get": true, "post": true, "put": true, "delete": true, "patch": true,
	}
	var openAPIRoutes []string
	for path, methods := range spec.Paths {
		if !strings.HasPrefix(path, "/api/v1/") {
			continue
		}
		echoPath := paramRe.ReplaceAllString(path, ":$1")
		for m := range methods {
			if httpMethods[strings.ToLower(m)] {
				openAPIRoutes = append(openAPIRoutes, strings.ToUpper(m)+" "+echoPath)
			}
		}
	}
	slices.Sort(registered)
	slices.Sort(openAPIRoutes)
	if len(registered) != len(openAPIRoutes) {
		t.Errorf("registered /api/v1 route count = %d, OpenAPI count = %d", len(registered), len(openAPIRoutes))
	}
	if diff := cmp.Diff(openAPIRoutes, registered); diff != "" {
		t.Errorf("OpenAPI /api/v1 routes vs registered Echo routes mismatch (-openapi +registered):\n%s", diff)
	}
}

func TestRateLimiter_TierBurstsEnforcedThroughHelper(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	const (
		authBurst     = 2
		mutationBurst = 3
		readBurst     = 4
	)
	rl := httpapi.NewRateLimiter(httpapi.RateLimitConfig{
		Enabled:           true,
		AuthPerMinute:     1,
		AuthBurst:         authBurst,
		MutationPerMinute: 1,
		MutationBurst:     mutationBurst,
		ReadPerMinute:     1,
		ReadBurst:         readBurst,
		Clock:             func() time.Time { return now },
	})
	authn := stubPrincipalAuth{
		byToken: map[string]auth.Principal{
			"tok-burst": {UserID: "user-burst", SessionID: "sess-burst", CSRFTokenHash: auth.HashCSRFToken("csrf-burst")},
		},
	}
	srv := httpapi.NewServer(fakeMetaStore{}, nil, httpapi.Config{
		Authenticator: authn,
		RateLimiter:   rl,
		Handler: httpapi.NewHandler(httpapi.HandlerDeps{
			Login:    stubLoginAlwaysInvalid{},
			Sessions: stubRevoker{},
		}),
	})

	cases := []struct {
		name      string
		wantBurst int
		buildReq  func() *http.Request
	}{
		{
			name:      "auth tier (POST /api/v1/auth/login)",
			wantBurst: authBurst,
			buildReq: func() *http.Request {
				body, _ := json.Marshal(map[string]string{"email": "burst@ringi.local", "password": "SomePassword123!"})
				req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				req.RemoteAddr = "198.51.100.20:1000"
				return req
			},
		},
		{
			name:      "mutation tier (DELETE /api/v1/auth/session)",
			wantBurst: mutationBurst,
			buildReq: func() *http.Request {
				req := httptest.NewRequest(http.MethodDelete, "/api/v1/auth/session", nil)
				req.RemoteAddr = "198.51.100.21:1000"
				req.AddCookie(&http.Cookie{Name: httpapi.SessionCookieName, Value: "tok-burst"}) //nolint:gosec // G124: synthetic inbound request cookie in unit test.
				req.Header.Set(httpapi.CSRFHeaderName, "csrf-burst")
				return req
			},
		},
		{
			name:      "read tier (GET /api/v1/meta)",
			wantBurst: readBurst,
			buildReq: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/api/v1/meta", nil)
				req.RemoteAddr = "198.51.100.22:1000"
				return req
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			allowed := 0
			for i := 0; i < tc.wantBurst+2; i++ {
				rec := httptest.NewRecorder()
				srv.ServeHTTP(rec, tc.buildReq())
				if rec.Code == http.StatusTooManyRequests {
					if allowed != tc.wantBurst {
						t.Fatalf("first 429 arrived after %d allowed requests, want burst %d", allowed, tc.wantBurst)
					}
					return
				}
				allowed++
			}
			t.Fatalf("did not receive 429 within %d requests (expected burst %d)", tc.wantBurst+2, tc.wantBurst)
		})
	}
}

func TestOpenAPI_RateLimit429Coverage(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatalf("read openapi.yaml: %v", err)
	}
	content := string(raw)
	for _, ch := range []rune{'\u201c', '\u201d', '\u2018', '\u2019'} {
		if strings.ContainsRune(content, ch) {
			t.Fatalf("api/openapi.yaml contains non-ASCII curly quote %q", ch)
		}
	}

	var doc struct {
		Paths map[string]map[string]struct {
			Responses map[string]any `yaml:"responses"`
		} `yaml:"paths"`
		Components struct {
			Responses map[string]struct {
				Headers map[string]any `yaml:"headers"`
			} `yaml:"responses"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("unmarshal openapi.yaml: %v", err)
	}

	tmr, ok := doc.Components.Responses["TooManyRequests"]
	if !ok {
		t.Fatal("components.responses.TooManyRequests missing")
	}
	if _, hasRetry := tmr.Headers["Retry-After"]; !hasRetry {
		t.Fatal("components.responses.TooManyRequests missing Retry-After header")
	}

	exempt := map[string]bool{
		"/healthz":          true,
		"/readyz":           true,
		"/api/openapi.yaml": true,
	}
	covered := 0
	for path, methods := range doc.Paths {
		for verb, op := range methods {
			switch verb {
			case "get", "post", "put", "patch", "delete":
			default:
				continue
			}
			if exempt[path] {
				continue
			}
			if _, ok := op.Responses["429"]; !ok {
				t.Errorf("rate-limited operation %s %s missing 429 response in api/openapi.yaml", strings.ToUpper(verb), path)
			} else {
				covered++
			}
		}
	}
	if covered < 52 {
		t.Fatalf("expected at least 52 rate-limited operations documenting 429, got %d", covered)
	}
}

package config_test

import (
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/config"
)

func validConfig() config.Config {
	return config.Config{
		AppEnv:                 "development",
		HTTPAddr:               ":8080",
		DatabaseURL:            config.Secret("postgres://ringi:ringi@localhost:5434/ringi"),
		SessionSecret:          config.Secret("dev-local-only-placeholder-secret-ringi-2026"),
		DBMaxConns:             16,
		ShutdownTimeout:        10 * time.Second,
		RequestTimeout:         15 * time.Second,
		TestdataEnabled:        false,
		RateLimitEnabled:       true,
		RateLimitAuthPerMinute: 10,
		RateLimitAuthBurst:     20,
		Argon2MaxConcurrent:    2,
		ThrottleMaxFailures:    10,
		ThrottleWindow:         15 * time.Minute,
		ThrottleLockDuration:   15 * time.Minute,
		Version:                "0.1.0",
	}
}

func TestConfig_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		mutate  func(*config.Config)
		wantErr bool
	}{
		{
			name:    "valid defaults",
			mutate:  func(*config.Config) {},
			wantErr: false,
		},
		{
			name: "qa environment with testdata enabled and swagger cors origin allowed",
			mutate: func(c *config.Config) {
				c.AppEnv = "qa"
				c.TestdataEnabled = true
				c.DevCORSOrigin = "http://localhost:8081"
				c.SessionSecret = config.Secret("4c1f7e8a9b2d3c4e5f60718293a4b5c6d7e8f901a2b3c4d5e6f708192a3b4c5d")
			},
			wantErr: false,
		},
		{
			name: "testdata enabled forbidden in production",
			mutate: func(c *config.Config) {
				c.AppEnv = "production"
				c.TestdataEnabled = true
			},
			wantErr: true,
		},
		{
			name:    "unknown app_env rejected",
			mutate:  func(c *config.Config) { c.AppEnv = "staging-typo" },
			wantErr: true,
		},
		{
			name:    "explicit dev cors origin allowed in development",
			mutate:  func(c *config.Config) { c.DevCORSOrigin = "http://localhost:8081" },
			wantErr: false,
		},
		{
			name:    "wildcard dev cors origin rejected everywhere",
			mutate:  func(c *config.Config) { c.DevCORSOrigin = "*" },
			wantErr: true,
		},
		{
			name: "dev cors origin rejected in production",
			mutate: func(c *config.Config) {
				c.AppEnv = "production"
				c.DevCORSOrigin = "http://localhost:8081"
			},
			wantErr: true,
		},
		{
			name:    "missing database url",
			mutate:  func(c *config.Config) { c.DatabaseURL = "" },
			wantErr: true,
		},
		{
			name:    "non-positive db max conns",
			mutate:  func(c *config.Config) { c.DBMaxConns = 0 },
			wantErr: true,
		},
		{
			name:    "zero shutdown timeout",
			mutate:  func(c *config.Config) { c.ShutdownTimeout = 0 },
			wantErr: true,
		},
		{
			name:    "negative request timeout",
			mutate:  func(c *config.Config) { c.RequestTimeout = -1 * time.Second },
			wantErr: true,
		},
		{
			name:    "empty http addr",
			mutate:  func(c *config.Config) { c.HTTPAddr = "" },
			wantErr: true,
		},
		{
			name:    "session secret shorter than 32 chars rejected",
			mutate:  func(c *config.Config) { c.SessionSecret = config.Secret("too-short-secret") },
			wantErr: true,
		},
		{
			name: "placeholder session secret rejected in qa",
			mutate: func(c *config.Config) {
				c.AppEnv = "qa"
				c.SessionSecret = config.Secret("qa-local-only-placeholder-secret-ringi-2026")
			},
			wantErr: true,
		},
		{
			name: "real 64-char hex session secret accepted in qa",
			mutate: func(c *config.Config) {
				c.AppEnv = "qa"
				c.SessionSecret = config.Secret("4c1f7e8a9b2d3c4e5f60718293a4b5c6d7e8f901a2b3c4d5e6f708192a3b4c5d")
			},
			wantErr: false,
		},
		{
			name: "placeholder session secret rejected in production",
			mutate: func(c *config.Config) {
				c.AppEnv = "production"
				c.SessionSecret = config.Secret("dev-local-only-placeholder-secret-ringi-2026")
			},
			wantErr: true,
		},
		{
			name: "real 64-char hex session secret accepted in production",
			mutate: func(c *config.Config) {
				c.AppEnv = "production"
				c.SessionSecret = config.Secret("9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08")
			},
			wantErr: false,
		},
		{
			name: "rate_limit_enabled false allowed in development",
			mutate: func(c *config.Config) {
				c.AppEnv = "development"
				c.RateLimitEnabled = false
			},
			wantErr: false,
		},
		{
			name: "rate_limit_enabled false allowed in qa",
			mutate: func(c *config.Config) {
				c.AppEnv = "qa"
				c.SessionSecret = config.Secret("4c1f7e8a9b2d3c4e5f60718293a4b5c6d7e8f901a2b3c4d5e6f708192a3b4c5d")
				c.RateLimitEnabled = false
			},
			wantErr: false,
		},
		{
			name: "rate_limit_enabled false refused in production",
			mutate: func(c *config.Config) {
				c.AppEnv = "production"
				c.SessionSecret = config.Secret("9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08")
				c.RateLimitEnabled = false
			},
			wantErr: true,
		},
		{
			name:    "non-positive rate_limit_auth_per_minute rejected",
			mutate:  func(c *config.Config) { c.RateLimitAuthPerMinute = 0 },
			wantErr: true,
		},
		{
			name:    "non-positive rate_limit_auth_burst rejected",
			mutate:  func(c *config.Config) { c.RateLimitAuthBurst = 0 },
			wantErr: true,
		},
		{
			name:    "non-positive argon2_max_concurrent rejected",
			mutate:  func(c *config.Config) { c.Argon2MaxConcurrent = 0 },
			wantErr: true,
		},
		{
			name:    "non-positive auth_throttle_max_failures rejected",
			mutate:  func(c *config.Config) { c.ThrottleMaxFailures = 0 },
			wantErr: true,
		},
		{
			name:    "non-positive auth_throttle_window rejected",
			mutate:  func(c *config.Config) { c.ThrottleWindow = 0 },
			wantErr: true,
		},
		{
			name:    "non-positive auth_throttle_lock_duration rejected",
			mutate:  func(c *config.Config) { c.ThrottleLockDuration = 0 },
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := validConfig()
			tc.mutate(&cfg)
			err := cfg.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Validate() error = %v, wantErr = %v", err, tc.wantErr)
			}
		})
	}
}

func TestConfig_LoadTestdataFlag(t *testing.T) {
	t.Setenv("APP_ENV", "qa")
	t.Setenv("TESTDATA_ENABLED", "on")
	cfg, err := config.Load("dev")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.AppEnv != "qa" || !cfg.TestdataEnabled {
		t.Fatalf("got AppEnv=%q TestdataEnabled=%v, want qa/true", cfg.AppEnv, cfg.TestdataEnabled)
	}
}

func TestConfig_LoadInvalidDurationFailsFast(t *testing.T) {
	t.Setenv("SHUTDOWN_TIMEOUT", "not-a-duration")
	if _, err := config.Load("dev"); err == nil {
		t.Fatal("Load() succeeded on malformed SHUTDOWN_TIMEOUT, want error")
	}
}

func TestConfig_LoadTrustedProxies(t *testing.T) {
	t.Setenv("TRUSTED_PROXIES", "10.0.0.0/8, 192.168.1.5")
	cfg, err := config.Load("dev")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg.TrustedProxies) != 2 {
		t.Fatalf("got %d trusted proxies, want 2: %v", len(cfg.TrustedProxies), cfg.TrustedProxies)
	}
	t.Setenv("TRUSTED_PROXIES", "not-an-ip")
	if _, err := config.Load("dev"); err == nil {
		t.Fatal("Load() succeeded on malformed TRUSTED_PROXIES, want error")
	}
}

func TestSecret_Redaction(t *testing.T) {
	t.Parallel()

	s := config.Secret("postgres://user:supersecret@localhost:5434/ringi")
	if got := s.String(); got != "[REDACTED]" {
		t.Fatalf("String() = %q, want [REDACTED]", got)
	}
	if val := s.LogValue(); val.Kind() != slog.KindString || val.String() != "[REDACTED]" {
		t.Fatalf("LogValue() = %v, want [REDACTED]", val)
	}
	if strings.Contains(s.String(), "supersecret") {
		t.Fatal("secret leaked in String()")
	}
}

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
		AppEnv:          "development",
		HTTPAddr:        ":8080",
		DatabaseURL:     config.Secret("postgres://ringi:ringi@localhost:5434/ringi"),
		DBMaxConns:      16,
		ShutdownTimeout: 10 * time.Second,
		RequestTimeout:  15 * time.Second,
		Version:         "0.1.0",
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

func TestConfig_LoadInvalidDurationFailsFast(t *testing.T) {
	t.Setenv("SHUTDOWN_TIMEOUT", "not-a-duration")
	if _, err := config.Load("dev"); err == nil {
		t.Fatal("Load() succeeded on malformed SHUTDOWN_TIMEOUT, want error")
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

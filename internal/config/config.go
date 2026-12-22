// Package config loads and validates environment-driven service configuration.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

// Secret wraps sensitive configuration values so they are never printed to logs.
type Secret string

// String redacts the secret value when formatted with fmt.
func (Secret) String() string { return "[REDACTED]" }

// LogValue redacts the secret value in structured slog output.
func (Secret) LogValue() slog.Value { return slog.StringValue("[REDACTED]") }

// Config holds validated runtime configuration loaded from environment variables.
type Config struct {
	AppEnv          string
	HTTPAddr        string
	DatabaseURL     Secret
	SessionSecret   Secret
	DBMaxConns      int32
	ShutdownTimeout time.Duration
	RequestTimeout  time.Duration
	DevCORSOrigin   string
	TestdataEnabled bool
	Version         string
}

// Load reads configuration from environment variables with explicit defaults in one place.
func Load(defaultVersion string) (Config, error) {
	appEnv := getEnvDefault("APP_ENV", "development")
	addr := getEnvDefault("HTTP_ADDR", ":8080")
	dbURL := getEnvDefault("DATABASE_URL", "postgres://ringi:ringi@localhost:5434/ringi?sslmode=disable")
	sessionSecret := getEnvDefault("SESSION_SECRET", "dev-only-local-placeholder-session-secret")

	maxConns := int32(16)
	if raw := os.Getenv("DB_MAX_CONNS"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 32)
		if err != nil {
			return Config{}, fmt.Errorf("parse DB_MAX_CONNS: %w", err)
		}
		maxConns = int32(n)
	}

	shutdown := 10 * time.Second
	if raw := os.Getenv("SHUTDOWN_TIMEOUT"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("parse SHUTDOWN_TIMEOUT: %w", err)
		}
		shutdown = d
	}

	reqTimeout := 15 * time.Second
	if raw := os.Getenv("REQUEST_TIMEOUT"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("parse REQUEST_TIMEOUT: %w", err)
		}
		reqTimeout = d
	}

	testdataEnabled := strings.EqualFold(strings.TrimSpace(os.Getenv("TESTDATA_ENABLED")), "on")

	ver := os.Getenv("APP_VERSION")
	if ver == "" {
		ver = defaultVersion
	}
	if ver == "" {
		ver = "dev"
	}

	return Config{
		AppEnv:          appEnv,
		HTTPAddr:        addr,
		DatabaseURL:     Secret(dbURL),
		SessionSecret:   Secret(sessionSecret),
		DBMaxConns:      maxConns,
		ShutdownTimeout: shutdown,
		RequestTimeout:  reqTimeout,
		DevCORSOrigin:   os.Getenv("DEV_CORS_ORIGIN"),
		TestdataEnabled: testdataEnabled,
		Version:         ver,
	}, nil
}

// Validate checks required configuration invariants fail-fast before opening pools or listeners.
func (c Config) Validate() error {
	switch c.AppEnv {
	case "development", "qa", "production":
	default:
		return fmt.Errorf("app_env must be development, qa, or production, got %q", c.AppEnv)
	}
	if c.HTTPAddr == "" {
		return errors.New("http_addr is required")
	}
	if c.DatabaseURL == "" {
		return errors.New("database_url is required")
	}
	if len(c.SessionSecret) < 32 {
		return errors.New("session_secret must be at least 32 characters")
	}
	if (c.AppEnv == "production" || c.AppEnv == "qa") && strings.Contains(strings.ToLower(string(c.SessionSecret)), "placeholder") {
		return fmt.Errorf("session_secret must not use a placeholder value in %s", c.AppEnv)
	}
	if c.DBMaxConns <= 0 {
		return errors.New("db_max_conns must be positive")
	}
	if c.ShutdownTimeout <= 0 {
		return errors.New("shutdown_timeout must be positive")
	}
	if c.RequestTimeout <= 0 {
		return errors.New("request_timeout must be positive")
	}
	if c.DevCORSOrigin == "*" {
		return errors.New("wildcard dev_cors_origin is forbidden")
	}
	if c.AppEnv == "production" && c.DevCORSOrigin != "" {
		return errors.New("dev_cors_origin must be empty in production")
	}
	if c.AppEnv == "production" && c.TestdataEnabled {
		return errors.New("testdata_enabled must be off in production")
	}
	return nil
}

func getEnvDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

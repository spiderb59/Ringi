// Package config loads and validates environment-driven service configuration.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"os"
	"runtime"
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
	AppEnv                 string
	HTTPAddr               string
	DatabaseURL            Secret
	SessionSecret          Secret
	DBMaxConns             int32
	ShutdownTimeout        time.Duration
	RequestTimeout         time.Duration
	DevCORSOrigin          string
	TestdataEnabled        bool
	RateLimitEnabled       bool
	RateLimitAuthPerMinute int
	RateLimitAuthBurst     int
	Argon2MaxConcurrent    int
	TrustedProxies         []netip.Prefix
	ThrottleMaxFailures    int
	ThrottleWindow         time.Duration
	ThrottleLockDuration   time.Duration
	Version                string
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

	rateLimitEnabled := true
	if raw := strings.TrimSpace(os.Getenv("RATE_LIMIT_ENABLED")); raw != "" {
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("parse RATE_LIMIT_ENABLED: %w", err)
		}
		rateLimitEnabled = b
	}

	rateLimitAuthPerMin := 10
	if raw := strings.TrimSpace(os.Getenv("RATE_LIMIT_AUTH_PER_MINUTE")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("parse RATE_LIMIT_AUTH_PER_MINUTE: %w", err)
		}
		rateLimitAuthPerMin = n
	}

	rateLimitAuthBurst := 20
	if raw := strings.TrimSpace(os.Getenv("RATE_LIMIT_AUTH_BURST")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("parse RATE_LIMIT_AUTH_BURST: %w", err)
		}
		rateLimitAuthBurst = n
	}

	argon2Max := runtime.NumCPU()
	if argon2Max < 1 {
		argon2Max = 1
	}
	if raw := strings.TrimSpace(os.Getenv("ARGON2_MAX_CONCURRENT")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("parse ARGON2_MAX_CONCURRENT: %w", err)
		}
		argon2Max = n
	}

	trustedProxies, err := parseTrustedProxies(os.Getenv("TRUSTED_PROXIES"))
	if err != nil {
		return Config{}, fmt.Errorf("parse TRUSTED_PROXIES: %w", err)
	}

	throttleMaxFailures := 10
	if raw := strings.TrimSpace(os.Getenv("AUTH_THROTTLE_MAX_FAILURES")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("parse AUTH_THROTTLE_MAX_FAILURES: %w", err)
		}
		throttleMaxFailures = n
	}

	throttleWindow := 15 * time.Minute
	if raw := strings.TrimSpace(os.Getenv("AUTH_THROTTLE_WINDOW")); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("parse AUTH_THROTTLE_WINDOW: %w", err)
		}
		throttleWindow = d
	}

	throttleLock := 15 * time.Minute
	if raw := strings.TrimSpace(os.Getenv("AUTH_THROTTLE_LOCK_DURATION")); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("parse AUTH_THROTTLE_LOCK_DURATION: %w", err)
		}
		throttleLock = d
	}

	ver := os.Getenv("APP_VERSION")
	if ver == "" {
		ver = defaultVersion
	}
	if ver == "" {
		ver = "dev"
	}

	return Config{
		AppEnv:                 appEnv,
		HTTPAddr:               addr,
		DatabaseURL:            Secret(dbURL),
		SessionSecret:          Secret(sessionSecret),
		DBMaxConns:             maxConns,
		ShutdownTimeout:        shutdown,
		RequestTimeout:         reqTimeout,
		DevCORSOrigin:          os.Getenv("DEV_CORS_ORIGIN"),
		TestdataEnabled:        testdataEnabled,
		RateLimitEnabled:       rateLimitEnabled,
		RateLimitAuthPerMinute: rateLimitAuthPerMin,
		RateLimitAuthBurst:     rateLimitAuthBurst,
		Argon2MaxConcurrent:    argon2Max,
		TrustedProxies:         trustedProxies,
		ThrottleMaxFailures:    throttleMaxFailures,
		ThrottleWindow:         throttleWindow,
		ThrottleLockDuration:   throttleLock,
		Version:                ver,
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
	if c.AppEnv == "production" && !c.RateLimitEnabled {
		return errors.New("rate_limit_enabled must be true in production")
	}
	if c.RateLimitAuthPerMinute <= 0 {
		return errors.New("rate_limit_auth_per_minute must be positive")
	}
	if c.RateLimitAuthBurst <= 0 {
		return errors.New("rate_limit_auth_burst must be positive")
	}
	if c.Argon2MaxConcurrent <= 0 {
		return errors.New("argon2_max_concurrent must be positive")
	}
	if c.ThrottleMaxFailures <= 0 {
		return errors.New("auth_throttle_max_failures must be positive")
	}
	if c.ThrottleWindow <= 0 {
		return errors.New("auth_throttle_window must be positive")
	}
	if c.ThrottleLockDuration <= 0 {
		return errors.New("auth_throttle_lock_duration must be positive")
	}
	return nil
}

func parseTrustedProxies(raw string) ([]netip.Prefix, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	parts := strings.Split(trimmed, ",")
	out := make([]netip.Prefix, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item == "" {
			continue
		}
		if strings.Contains(item, "/") {
			pfx, err := netip.ParsePrefix(item)
			if err != nil {
				return nil, fmt.Errorf("invalid CIDR %q: %w", item, err)
			}
			out = append(out, pfx.Masked())
			continue
		}
		addr, err := netip.ParseAddr(item)
		if err != nil {
			return nil, fmt.Errorf("invalid IP %q: %w", item, err)
		}
		out = append(out, netip.PrefixFrom(addr, addr.BitLen()))
	}
	return out, nil
}

func getEnvDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

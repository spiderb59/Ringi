// Package config loads and validates environment-driven service configuration.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	stdmail "net/mail"
	"net/netip"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultProductName is the default product display name when PRODUCT_NAME is unset.
	DefaultProductName = "Ringi"
	// DefaultRequestTimeout is the single source of truth for the HTTP request timeout default.
	DefaultRequestTimeout = 15 * time.Second
)

const (
	defaultDevDatabaseURL    = "postgres://ringi:ringi@localhost:5434/ringi?sslmode=disable" //nolint:gosec // G101: local development docker-compose DSN fallback only.
	defaultReadHeaderTimeout = 5 * time.Second
	defaultReadTimeout       = 15 * time.Second
	defaultWriteTimeout      = 30 * time.Second
	defaultIdleTimeout       = 60 * time.Second
	defaultDBMaxConnLifetime = 30 * time.Minute
	defaultDBMaxConnIdleTime = 5 * time.Minute
	defaultDevWebAuthnRPID   = "localhost"
	defaultDevSMTPAddr       = "localhost:1025"
	defaultDevMailFrom       = "noreply@ringi.local"
	defaultShutdownTimeout   = 10 * time.Second
	defaultDBMaxConns        = int32(16)
)

var defaultDevWebAuthnOrigins = []string{
	"http://localhost:8080",
	"http://localhost:8090",
	"http://localhost:5173",
}

// Secret wraps sensitive configuration values so they are never printed to logs.
type Secret string

// String redacts the secret value when formatted with fmt.
func (Secret) String() string { return "[REDACTED]" }

// LogValue redacts the secret value in structured slog output.
func (Secret) LogValue() slog.Value { return slog.StringValue("[REDACTED]") }

// WebAuthnConfig holds Relying Party identity settings for WebAuthn passkeys.
type WebAuthnConfig struct {
	RPID          string
	RPDisplayName string
	RPOrigins     []string
}

// HTTPServerConfig holds net/http server timeout settings.
type HTTPServerConfig struct {
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
}

// DBPoolConfig holds PostgreSQL connection pool lifetime settings.
type DBPoolConfig struct {
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

// MailConfig holds SMTP transport, TLS, authentication, and sender identity settings.
type MailConfig struct {
	SMTPAddr string
	Username string
	Password Secret
	TLSMode  string
	From     string
	FromName string
}

// Config holds validated runtime configuration loaded from environment variables.
type Config struct {
	AppEnv                 string
	ProductName            string
	HTTPAddr               string
	MetricsAddr            string
	HTTPServer             HTTPServerConfig
	DatabaseURL            Secret
	DBPool                 DBPoolConfig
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
	WebAuthn               WebAuthnConfig
	Mail                   MailConfig
	Version                string
}

// Load reads configuration from environment variables with explicit defaults in one place.
// APP_ENV and SESSION_SECRET have no defaults and must be explicitly supplied.
func Load(defaultVersion string) (Config, error) {
	appEnv := strings.TrimSpace(os.Getenv("APP_ENV"))
	productName := strings.TrimSpace(getEnvDefault("PRODUCT_NAME", DefaultProductName))
	addr := getEnvDefault("HTTP_ADDR", ":8080")
	metricsAddr := strings.TrimSpace(os.Getenv("METRICS_ADDR"))
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" && appEnv == "development" {
		dbURL = defaultDevDatabaseURL
	}
	sessionSecret := os.Getenv("SESSION_SECRET")

	maxConns := defaultDBMaxConns
	if raw := os.Getenv("DB_MAX_CONNS"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 32)
		if err != nil {
			return Config{}, fmt.Errorf("parse DB_MAX_CONNS: %w", err)
		}
		maxConns = int32(n)
	}

	dbMaxConnLifetime, err := parseDurationEnv("DB_MAX_CONN_LIFETIME", defaultDBMaxConnLifetime)
	if err != nil {
		return Config{}, err
	}
	dbMaxConnIdleTime, err := parseDurationEnv("DB_MAX_CONN_IDLE_TIME", defaultDBMaxConnIdleTime)
	if err != nil {
		return Config{}, err
	}

	shutdown, err := parseDurationEnv("SHUTDOWN_TIMEOUT", defaultShutdownTimeout)
	if err != nil {
		return Config{}, err
	}

	reqTimeout, err := parseDurationEnv("REQUEST_TIMEOUT", DefaultRequestTimeout)
	if err != nil {
		return Config{}, err
	}

	readHeaderTimeout, err := parseDurationEnv("HTTP_READ_HEADER_TIMEOUT", defaultReadHeaderTimeout)
	if err != nil {
		return Config{}, err
	}
	readTimeout, err := parseDurationEnv("HTTP_READ_TIMEOUT", defaultReadTimeout)
	if err != nil {
		return Config{}, err
	}
	writeTimeout, err := parseDurationEnv("HTTP_WRITE_TIMEOUT", defaultWriteTimeout)
	if err != nil {
		return Config{}, err
	}
	idleTimeout, err := parseDurationEnv("HTTP_IDLE_TIMEOUT", defaultIdleTimeout)
	if err != nil {
		return Config{}, err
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

	throttleWindow, err := parseDurationEnv("AUTH_THROTTLE_WINDOW", 15*time.Minute)
	if err != nil {
		return Config{}, err
	}

	throttleLock, err := parseDurationEnv("AUTH_THROTTLE_LOCK_DURATION", 15*time.Minute)
	if err != nil {
		return Config{}, err
	}

	webAuthn := loadWebAuthnConfig(appEnv, productName)
	mailCfg := loadMailConfig(appEnv, productName)

	ver := os.Getenv("APP_VERSION")
	if ver == "" {
		ver = defaultVersion
	}
	if ver == "" {
		ver = "dev"
	}

	return Config{
		AppEnv:      appEnv,
		ProductName: productName,
		HTTPAddr:    addr,
		MetricsAddr: metricsAddr,
		HTTPServer: HTTPServerConfig{
			ReadHeaderTimeout: readHeaderTimeout,
			ReadTimeout:       readTimeout,
			WriteTimeout:      writeTimeout,
			IdleTimeout:       idleTimeout,
		},
		DatabaseURL: Secret(dbURL),
		DBPool: DBPoolConfig{
			MaxConnLifetime: dbMaxConnLifetime,
			MaxConnIdleTime: dbMaxConnIdleTime,
		},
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
		WebAuthn:               webAuthn,
		Mail:                   mailCfg,
		Version:                ver,
	}, nil
}

func loadWebAuthnConfig(appEnv, productName string) WebAuthnConfig {
	rpID := strings.TrimSpace(os.Getenv("WEBAUTHN_RP_ID"))
	if rpID == "" && (appEnv == "development" || appEnv == "qa") {
		rpID = defaultDevWebAuthnRPID
	}

	rpDisplay := strings.TrimSpace(os.Getenv("WEBAUTHN_RP_DISPLAY_NAME"))
	if rpDisplay == "" {
		rpDisplay = productName
	}

	var origins []string
	if rawOrigins := strings.TrimSpace(os.Getenv("WEBAUTHN_RP_ORIGINS")); rawOrigins != "" {
		for _, part := range strings.Split(rawOrigins, ",") {
			if o := strings.TrimSpace(part); o != "" {
				origins = append(origins, o)
			}
		}
	} else if appEnv == "development" || appEnv == "qa" {
		origins = append([]string(nil), defaultDevWebAuthnOrigins...)
	}

	return WebAuthnConfig{
		RPID:          rpID,
		RPDisplayName: rpDisplay,
		RPOrigins:     origins,
	}
}

func loadMailConfig(appEnv, productName string) MailConfig {
	smtpAddr := strings.TrimSpace(os.Getenv("SMTP_ADDR"))
	if smtpAddr == "" && (appEnv == "development" || appEnv == "qa") {
		smtpAddr = defaultDevSMTPAddr
	}
	tlsMode := strings.ToLower(strings.TrimSpace(os.Getenv("SMTP_TLS_MODE")))
	if tlsMode == "" {
		if appEnv == "production" {
			tlsMode = "starttls"
		} else {
			tlsMode = "none"
		}
	}
	from := strings.TrimSpace(os.Getenv("MAIL_FROM"))
	if from == "" && (appEnv == "development" || appEnv == "qa") {
		from = defaultDevMailFrom
	}
	fromName := strings.TrimSpace(os.Getenv("MAIL_FROM_NAME"))
	if fromName == "" {
		fromName = productName
	}
	return MailConfig{
		SMTPAddr: smtpAddr,
		Username: strings.TrimSpace(os.Getenv("SMTP_USERNAME")),
		Password: Secret(os.Getenv("SMTP_PASSWORD")),
		TLSMode:  tlsMode,
		From:     from,
		FromName: fromName,
	}
}

func parseDurationEnv(key string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}
	return d, nil
}

var sessionSecretPlaceholderMarkers = []string{
	"placeholder",
	"changeme",
	"change-me",
	"example",
	"replace",
	"dev-only",
	"dev-local",
	"todo",
	"secret-key",
	"your-secret",
}

func validateSessionSecret(appEnv, secret string) error {
	if secret == "" {
		return errors.New("session_secret is required")
	}
	if len(secret) < 32 {
		return errors.New("session_secret must be at least 32 characters")
	}
	if appEnv != "qa" && appEnv != "production" {
		return nil
	}
	lower := strings.ToLower(secret)
	for _, marker := range sessionSecretPlaceholderMarkers {
		if strings.Contains(lower, marker) {
			return fmt.Errorf("session_secret must not contain placeholder marker %q in %s", marker, appEnv)
		}
	}
	distinct := make(map[rune]struct{})
	for _, r := range secret {
		distinct[r] = struct{}{}
	}
	if len(distinct) < 12 {
		return fmt.Errorf("session_secret must contain at least 12 distinct characters in %s", appEnv)
	}
	return nil
}

// Validate checks required configuration invariants fail-fast before opening pools or listeners.
func (c Config) Validate() error {
	switch c.AppEnv {
	case "development", "qa", "production":
	case "":
		return errors.New("app_env is required (must be development, qa, or production)")
	default:
		return fmt.Errorf("app_env must be development, qa, or production, got %q", c.AppEnv)
	}
	if strings.TrimSpace(c.ProductName) == "" {
		return errors.New("product_name is required")
	}
	if c.HTTPAddr == "" {
		return errors.New("http_addr is required")
	}
	if err := c.validateMetricsAddr(); err != nil {
		return err
	}
	if c.HTTPServer.ReadHeaderTimeout <= 0 {
		return errors.New("http_read_header_timeout must be positive")
	}
	if c.HTTPServer.ReadTimeout <= 0 {
		return errors.New("http_read_timeout must be positive")
	}
	if c.HTTPServer.WriteTimeout <= 0 {
		return errors.New("http_write_timeout must be positive")
	}
	if c.HTTPServer.IdleTimeout <= 0 {
		return errors.New("http_idle_timeout must be positive")
	}
	if c.DatabaseURL == "" {
		return errors.New("database_url is required")
	}
	if c.DBPool.MaxConnLifetime <= 0 {
		return errors.New("db_max_conn_lifetime must be positive")
	}
	if c.DBPool.MaxConnIdleTime <= 0 {
		return errors.New("db_max_conn_idle_time must be positive")
	}
	if err := validateSessionSecret(c.AppEnv, string(c.SessionSecret)); err != nil {
		return err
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
	if err := c.validateWebAuthn(); err != nil {
		return err
	}
	if err := c.validateMail(); err != nil {
		return err
	}
	return nil
}

func (c Config) validateMail() error {
	switch c.Mail.TLSMode {
	case "none", "starttls", "implicit":
	default:
		return fmt.Errorf("smtp_tls_mode must be none, starttls, or implicit, got %q", c.Mail.TLSMode)
	}
	if c.AppEnv == "production" {
		if strings.TrimSpace(c.Mail.SMTPAddr) == "" {
			return errors.New("smtp_addr is required in production")
		}
		if strings.TrimSpace(c.Mail.From) == "" {
			return errors.New("mail_from is required in production")
		}
		if c.Mail.TLSMode == "none" {
			return errors.New("smtp_tls_mode must be starttls or implicit in production")
		}
		if strings.TrimSpace(c.Mail.Username) == "" || c.Mail.Password == "" {
			return errors.New("smtp_username and smtp_password are required in production")
		}
	}
	if addr := strings.TrimSpace(c.Mail.SMTPAddr); addr != "" {
		host, portStr, err := net.SplitHostPort(addr)
		if err != nil || strings.TrimSpace(host) == "" {
			return fmt.Errorf("smtp_addr must be host:port, got %q", c.Mail.SMTPAddr)
		}
		port, err := strconv.Atoi(portStr)
		if err != nil || port < 1 || port > 65535 {
			return fmt.Errorf("smtp_addr port must be 1..65535, got %q", portStr)
		}
	}
	if strings.ContainsAny(c.Mail.From, "\r\n") {
		return errors.New("mail_from must not contain CR or LF")
	}
	if from := strings.TrimSpace(c.Mail.From); from != "" {
		if _, err := stdmail.ParseAddress(from); err != nil {
			return fmt.Errorf("invalid mail_from address %q: %w", from, err)
		}
	}
	if strings.ContainsAny(c.Mail.FromName, "\r\n") {
		return errors.New("mail_from_name must not contain CR or LF")
	}
	return nil
}

func (c Config) validateMetricsAddr() error {
	if c.MetricsAddr == "" {
		return nil
	}
	if c.MetricsAddr == c.HTTPAddr {
		return errors.New("metrics_addr must be distinct from http_addr")
	}
	_, portStr, err := net.SplitHostPort(c.MetricsAddr)
	if err != nil {
		return fmt.Errorf("invalid metrics_addr %q: %w", c.MetricsAddr, err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("invalid metrics_addr port in %q", c.MetricsAddr)
	}
	return nil
}

func (c Config) validateWebAuthn() error {
	if c.AppEnv == "production" {
		if strings.TrimSpace(c.WebAuthn.RPID) == "" {
			return errors.New("webauthn_rp_id is required in production")
		}
		if len(c.WebAuthn.RPOrigins) == 0 {
			return errors.New("webauthn_rp_origins is required in production")
		}
	}
	for _, origin := range c.WebAuthn.RPOrigins {
		u, err := url.Parse(origin)
		if err != nil || u.Host == "" {
			return fmt.Errorf("invalid webauthn_rp_origins entry %q", origin)
		}
		if c.AppEnv == "production" && u.Scheme != "https" {
			return fmt.Errorf("webauthn_rp_origins entry %q must use https in production", origin)
		}
		if u.Scheme != "http" && u.Scheme != "https" {
			return fmt.Errorf("invalid webauthn_rp_origins scheme in %q", origin)
		}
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

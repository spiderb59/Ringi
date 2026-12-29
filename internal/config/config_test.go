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
		AppEnv:      "development",
		ProductName: "Ringi",
		HTTPAddr:    ":8080",
		HTTPServer: config.HTTPServerConfig{
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       15 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
		DatabaseURL: config.Secret("postgres://ringi:ringi@localhost:5434/ringi"),
		DBPool: config.DBPoolConfig{
			MaxConnLifetime: 30 * time.Minute,
			MaxConnIdleTime: 5 * time.Minute,
		},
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
		WebAuthn: config.WebAuthnConfig{
			RPID:          "localhost",
			RPDisplayName: "Ringi",
			RPOrigins:     []string{"http://localhost:8080"},
		},
		Mail: config.MailConfig{
			SMTPAddr: "localhost:1025",
			TLSMode:  "none",
			From:     "noreply@ringi.local",
			FromName: "Ringi",
		},
		Version: "0.1.0",
	}
}

func validProdMutate(c *config.Config) {
	c.AppEnv = "production"
	c.SessionSecret = config.Secret("9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08")
	c.WebAuthn = config.WebAuthnConfig{
		RPID:          "ringi.example.com",
		RPDisplayName: "Ringi",
		RPOrigins:     []string{"https://ringi.example.com"},
	}
	c.Mail = config.MailConfig{
		SMTPAddr: "smtp.example.com:587",
		Username: "mailer",
		Password: config.Secret("prod-smtp-password"),
		TLSMode:  "starttls",
		From:     "noreply@ringi.example.com",
		FromName: "Ringi",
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
				validProdMutate(c)
			},
			wantErr: false,
		},
		{
			name:    "empty product_name rejected",
			mutate:  func(c *config.Config) { c.ProductName = "   " },
			wantErr: true,
		},
		{
			name:    "non-positive http_read_header_timeout rejected",
			mutate:  func(c *config.Config) { c.HTTPServer.ReadHeaderTimeout = 0 },
			wantErr: true,
		},
		{
			name:    "non-positive http_read_timeout rejected",
			mutate:  func(c *config.Config) { c.HTTPServer.ReadTimeout = 0 },
			wantErr: true,
		},
		{
			name:    "non-positive http_write_timeout rejected",
			mutate:  func(c *config.Config) { c.HTTPServer.WriteTimeout = 0 },
			wantErr: true,
		},
		{
			name:    "non-positive http_idle_timeout rejected",
			mutate:  func(c *config.Config) { c.HTTPServer.IdleTimeout = 0 },
			wantErr: true,
		},
		{
			name:    "non-positive db_max_conn_lifetime rejected",
			mutate:  func(c *config.Config) { c.DBPool.MaxConnLifetime = 0 },
			wantErr: true,
		},
		{
			name:    "non-positive db_max_conn_idle_time rejected",
			mutate:  func(c *config.Config) { c.DBPool.MaxConnIdleTime = 0 },
			wantErr: true,
		},
		{
			name: "production requires webauthn_rp_id",
			mutate: func(c *config.Config) {
				validProdMutate(c)
				c.WebAuthn.RPID = ""
			},
			wantErr: true,
		},
		{
			name: "production requires webauthn_rp_origins",
			mutate: func(c *config.Config) {
				validProdMutate(c)
				c.WebAuthn.RPOrigins = nil
			},
			wantErr: true,
		},
		{
			name: "production rejects http webauthn origin",
			mutate: func(c *config.Config) {
				validProdMutate(c)
				c.WebAuthn.RPOrigins = []string{"http://ringi.example.com"}
			},
			wantErr: true,
		},
		{
			name: "invalid webauthn origin URL rejected",
			mutate: func(c *config.Config) {
				c.WebAuthn.RPOrigins = []string{"not-a-url"}
			},
			wantErr: true,
		},
		{
			name: "unsupported webauthn origin scheme rejected",
			mutate: func(c *config.Config) {
				c.WebAuthn.RPOrigins = []string{"ftp://localhost:8080"}
			},
			wantErr: true,
		},
		{
			name: "production requires smtp_addr",
			mutate: func(c *config.Config) {
				validProdMutate(c)
				c.Mail.SMTPAddr = ""
			},
			wantErr: true,
		},
		{
			name: "production requires mail_from",
			mutate: func(c *config.Config) {
				validProdMutate(c)
				c.Mail.From = ""
			},
			wantErr: true,
		},
		{
			name: "invalid smtp_addr missing port rejected",
			mutate: func(c *config.Config) {
				c.Mail.SMTPAddr = "mailpit"
			},
			wantErr: true,
		},
		{
			name: "invalid smtp_addr out of range port rejected",
			mutate: func(c *config.Config) {
				c.Mail.SMTPAddr = "mailpit:70000"
			},
			wantErr: true,
		},
		{
			name: "invalid mail_from address rejected",
			mutate: func(c *config.Config) {
				c.Mail.From = "not-an-email"
			},
			wantErr: true,
		},
		{
			name: "CR/LF in mail_from rejected",
			mutate: func(c *config.Config) {
				c.Mail.From = "noreply@ringi.local\r\nBcc: evil@example.com"
			},
			wantErr: true,
		},
		{
			name: "CR/LF in mail_from_name rejected",
			mutate: func(c *config.Config) {
				c.Mail.FromName = "Ringi\nInjected"
			},
			wantErr: true,
		},
		{
			name: "invalid smtp_tls_mode rejected",
			mutate: func(c *config.Config) {
				c.Mail.TLSMode = "opportunistic"
			},
			wantErr: true,
		},
		{
			name: "production rejects smtp_tls_mode none",
			mutate: func(c *config.Config) {
				validProdMutate(c)
				c.Mail.TLSMode = "none"
			},
			wantErr: true,
		},
		{
			name: "production requires smtp credentials",
			mutate: func(c *config.Config) {
				validProdMutate(c)
				c.Mail.Username = ""
				c.Mail.Password = ""
			},
			wantErr: true,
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

func TestConfig_LoadEnvDefaultsAndFallbacks(t *testing.T) {
	t.Run("missing APP_ENV and SESSION_SECRET stay empty and fail Validate", func(t *testing.T) {
		t.Setenv("APP_ENV", "")
		t.Setenv("SESSION_SECRET", "")
		cfg, err := config.Load("dev")
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if cfg.AppEnv != "" || cfg.SessionSecret != "" {
			t.Fatalf("expected empty APP_ENV/SESSION_SECRET defaults, got AppEnv=%q SessionSecret=%q", cfg.AppEnv, string(cfg.SessionSecret))
		}
		if err := cfg.Validate(); err == nil {
			t.Fatal("Validate() succeeded with empty APP_ENV/SESSION_SECRET, want error")
		}
	})

	t.Run("development defaults", func(t *testing.T) {
		t.Setenv("APP_ENV", "development")
		t.Setenv("DATABASE_URL", "")
		t.Setenv("PRODUCT_NAME", "")
		t.Setenv("WEBAUTHN_RP_ID", "")
		t.Setenv("WEBAUTHN_RP_DISPLAY_NAME", "")
		t.Setenv("WEBAUTHN_RP_ORIGINS", "")

		cfg, err := config.Load("dev")
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if cfg.ProductName != "Ringi" {
			t.Fatalf("ProductName = %q, want Ringi", cfg.ProductName)
		}
		if cfg.DatabaseURL == "" {
			t.Fatal("expected development DATABASE_URL fallback, got empty")
		}
		if cfg.HTTPServer.ReadHeaderTimeout != 5*time.Second ||
			cfg.HTTPServer.ReadTimeout != 15*time.Second ||
			cfg.HTTPServer.WriteTimeout != 30*time.Second ||
			cfg.HTTPServer.IdleTimeout != 60*time.Second {
			t.Fatalf("unexpected HTTPServer defaults: %+v", cfg.HTTPServer)
		}
		if cfg.DBPool.MaxConnLifetime != 30*time.Minute || cfg.DBPool.MaxConnIdleTime != 5*time.Minute {
			t.Fatalf("unexpected DBPool defaults: %+v", cfg.DBPool)
		}
		if cfg.WebAuthn.RPID != "localhost" {
			t.Fatalf("WebAuthn.RPID = %q, want localhost", cfg.WebAuthn.RPID)
		}
		if cfg.WebAuthn.RPDisplayName != "Ringi" {
			t.Fatalf("WebAuthn.RPDisplayName = %q, want Ringi", cfg.WebAuthn.RPDisplayName)
		}
		if len(cfg.WebAuthn.RPOrigins) != 3 {
			t.Fatalf("WebAuthn.RPOrigins = %v, want 3 localhost defaults", cfg.WebAuthn.RPOrigins)
		}
	})

	t.Run("qa has no database url default but keeps webauthn localhost defaults", func(t *testing.T) {
		t.Setenv("APP_ENV", "qa")
		t.Setenv("DATABASE_URL", "")
		t.Setenv("WEBAUTHN_RP_ID", "")
		t.Setenv("WEBAUTHN_RP_ORIGINS", "")

		cfg, err := config.Load("dev")
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if cfg.DatabaseURL != "" {
			t.Fatal("expected empty DATABASE_URL in qa when unset")
		}
		if cfg.WebAuthn.RPID != "localhost" || len(cfg.WebAuthn.RPOrigins) != 3 {
			t.Fatalf("expected localhost WebAuthn defaults in qa, got %+v", cfg.WebAuthn)
		}
	})

	t.Run("production has no database url or webauthn localhost defaults", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("DATABASE_URL", "")
		t.Setenv("WEBAUTHN_RP_ID", "")
		t.Setenv("WEBAUTHN_RP_ORIGINS", "")

		cfg, err := config.Load("dev")
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if cfg.DatabaseURL != "" {
			t.Fatal("expected empty DATABASE_URL in production when unset")
		}
		if cfg.WebAuthn.RPID != "" || len(cfg.WebAuthn.RPOrigins) != 0 {
			t.Fatalf("expected empty WebAuthn RPID/RPOrigins in production, got %+v", cfg.WebAuthn)
		}
	})

	t.Run("product name propagates to webauthn display name when unset", func(t *testing.T) {
		t.Setenv("APP_ENV", "development")
		t.Setenv("PRODUCT_NAME", "Acme Ringi")
		t.Setenv("WEBAUTHN_RP_DISPLAY_NAME", "")

		cfg, err := config.Load("dev")
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if cfg.WebAuthn.RPDisplayName != "Acme Ringi" {
			t.Fatalf("WebAuthn.RPDisplayName = %q, want Acme Ringi", cfg.WebAuthn.RPDisplayName)
		}

		t.Setenv("WEBAUTHN_RP_DISPLAY_NAME", "Custom RP")
		cfg, err = config.Load("dev")
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if cfg.WebAuthn.RPDisplayName != "Custom RP" {
			t.Fatalf("WebAuthn.RPDisplayName = %q, want Custom RP", cfg.WebAuthn.RPDisplayName)
		}
	})

	t.Run("mail defaults in dev/qa vs empty in production", func(t *testing.T) {
		t.Setenv("APP_ENV", "development")
		t.Setenv("PRODUCT_NAME", "Acme Ringi")
		t.Setenv("SMTP_ADDR", "")
		t.Setenv("MAIL_FROM", "")
		t.Setenv("MAIL_FROM_NAME", "")

		cfg, err := config.Load("dev")
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if cfg.Mail.SMTPAddr != "localhost:1025" || cfg.Mail.From != "noreply@ringi.local" || cfg.Mail.FromName != "Acme Ringi" {
			t.Fatalf("unexpected dev Mail defaults: %+v", cfg.Mail)
		}

		t.Setenv("APP_ENV", "production")
		cfg, err = config.Load("dev")
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if cfg.Mail.SMTPAddr != "" || cfg.Mail.From != "" || cfg.Mail.FromName != "Acme Ringi" {
			t.Fatalf("unexpected prod Mail defaults: %+v", cfg.Mail)
		}
	})
}

func TestConfig_LoadInvalidHTTPAndPoolDurations(t *testing.T) {
	keys := []string{
		"HTTP_READ_HEADER_TIMEOUT",
		"HTTP_READ_TIMEOUT",
		"HTTP_WRITE_TIMEOUT",
		"HTTP_IDLE_TIMEOUT",
		"DB_MAX_CONN_LIFETIME",
		"DB_MAX_CONN_IDLE_TIME",
	}
	for _, key := range keys {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, "bad-duration")
			if _, err := config.Load("dev"); err == nil {
				t.Fatalf("Load() succeeded with malformed %s, want error", key)
			}
		})
	}
}

func TestConfig_ValidateSessionSecretPolicy(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		env     string
		secret  string
		wantErr bool
	}{
		//nolint:gosec // G101: synthetic config validation test fixture.
		{name: "empty app_env rejected", env: "", secret: "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08", wantErr: true},
		{name: "empty secret rejected in dev", env: "development", secret: "", wantErr: true},
		{name: "short secret rejected in dev", env: "development", secret: "too-short-secret", wantErr: true},
		{name: "low entropy allowed in dev when >=32 chars", env: "development", secret: strings.Repeat("a", 32), wantErr: false},
		//nolint:gosec // G101: synthetic config validation test fixture.
		{name: "placeholder marker allowed in dev", env: "development", secret: "dev-local-only-placeholder-secret-ringi-2026", wantErr: false},
		{name: "low entropy rejected in qa", env: "qa", secret: strings.Repeat("a", 32), wantErr: true},
		//nolint:gosec // G101: synthetic config validation test fixture.
		{name: "low entropy rejected in production", env: "production", secret: "ab12ab12ab12ab12ab12ab12ab12ab12", wantErr: true},
		{name: "placeholder rejected in qa", env: "qa", secret: "ringi-placeholder-secret-value-2026-0001", wantErr: true},
		{name: "changeme rejected in qa", env: "qa", secret: "ringi-changeme-session-key-value-2026-01", wantErr: true},
		{name: "dev-only rejected in production", env: "production", secret: "dev-only-session-key-value-ringi-2026-01", wantErr: true},
		{name: "example rejected in production", env: "production", secret: "example-session-key-value-ringi-2026-001", wantErr: true},
		{name: "qa compose static secret passes qa policy", env: "qa", secret: "ringi-qa-compose-only-static-session-key-2026-0001", wantErr: false},
		//nolint:gosec // G101: synthetic config validation test fixture.
		{name: "random 64-hex passes production", env: "production", secret: "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08", wantErr: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := validConfig()
			if tc.env == "production" {
				validProdMutate(&cfg)
			} else {
				cfg.AppEnv = tc.env
			}
			cfg.SessionSecret = config.Secret(tc.secret)
			err := cfg.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Validate() env=%q error=%v, wantErr=%v", tc.env, err, tc.wantErr)
			}
		})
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

func TestConfig_MetricsAddrValidation(t *testing.T) {
	cases := []struct {
		name        string
		httpAddr    string
		metricsAddr string
		wantErr     bool
	}{
		{name: "empty disabled by default", httpAddr: ":8080", metricsAddr: "", wantErr: false},
		{name: "loopback internal port allowed", httpAddr: ":8080", metricsAddr: "127.0.0.1:9090", wantErr: false},
		{name: "cluster port allowed when distinct from HTTP_ADDR", httpAddr: ":8080", metricsAddr: ":9090", wantErr: false},
		{name: "same as HTTP_ADDR rejected", httpAddr: ":8080", metricsAddr: ":8080", wantErr: true},
		{name: "missing port rejected", httpAddr: ":8080", metricsAddr: "127.0.0.1", wantErr: true},
		{name: "out of range port rejected", httpAddr: ":8080", metricsAddr: "127.0.0.1:70000", wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := validConfig()
			cfg.HTTPAddr = tc.httpAddr
			cfg.MetricsAddr = tc.metricsAddr
			err := cfg.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Validate() HTTPAddr=%q MetricsAddr=%q err=%v, wantErr=%v", tc.httpAddr, tc.metricsAddr, err, tc.wantErr)
			}
		})
	}
}

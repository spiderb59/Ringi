---
name: go-config
description: Enforces Go service configuration: env-based config structs, fail-fast startup validation, defaults in one place, no config globals, secret redaction in logs, and rejecting Viper as default. Use when loading or validating application configuration. Not for secret storage/TLS policy (see go-security) or slog setup (see go-logging).
---

# Go Config

Baseline: **Go 1.25+**. Explicit env-driven config structs validated at startup; **Viper is rejected** as the default.

## Rules

### 1. Parse env vars into an explicit `Config` struct — reject `viper` by default
Use a small, explicit struct populated via `caarlos0/env/v11` (or stdlib `os.Getenv` helpers) in `main`, with all defaults declared in one place; do not use `spf13/viper`.
*Why:* Viper's global state, case-insensitive magic binding, and multi-source precedence hide misconfiguration until production.

```go
type Config struct {
	Addr        string        `env:"HTTP_ADDR" envDefault:":8080"`
	DatabaseURL string        `env:"DATABASE_URL,required"`
	Shutdown    time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`
}
```

### 2. Validate the entire `Config` fail-fast at startup before opening pools or listeners
Run `cfg.Validate()` immediately after loading in `main`, returning a clear error listing invalid or missing fields and exiting non-zero before starting servers.
*Why:* Failing fast at boot prevents half-initialized pods from passing liveness checks or failing minutes later on first request.

```go
func (c Config) Validate() error {
	if c.DatabaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	if c.Shutdown <= 0 {
		return errors.New("SHUTDOWN_TIMEOUT must be positive")
	}
	return nil
}
```

### 3. Pass `Config` (or sub-configs) via constructors — zero global config variables
Inject only the sub-struct or fields a component needs (`NewServer(cfg.HTTP, ...)`), never a package-level `var Cfg Config`.
*Why:* Global config couples every package to process-wide state and breaks parallel unit tests.

### 4. Redact secrets with `slog.LogValuer` or a custom `Secret` string type
Wrap sensitive fields (`DatabaseURL`, API keys) so `%v` and `slog` never print credentials to logs at startup or on error.
*Why:* Startup config dumps are a common source of credential leaks in log aggregators.

```go
type Secret string

func (Secret) String() string            { return "[REDACTED]" }
func (Secret) LogValue() slog.Value      { return slog.StringValue("[REDACTED]") }
```

## Checklist

- [ ] Env-based `Config` struct with defaults in one place (no `viper`, no global `Cfg`).
- [ ] `cfg.Validate()` runs fail-fast in `main` before starting servers/pools.
- [ ] Sub-configs are injected via constructors.
- [ ] Secrets implement `LogValue()` / `String()` redaction.

## References

- [Twelve-Factor Env Config and Viper Rejection](references/config-principles.md)

// Command ringi runs the Ringi HTTP server, embedded goose migrations, and test-data generation CLI.
package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/reqid"
)

// version is stamped at build time via -ldflags="-X main.version=...".
var version = "dev"

func main() {
	logger := slog.New(reqid.NewSlogHandler(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))
	slog.SetDefault(logger)

	if err := run(os.Args[1:]); err != nil {
		slog.Error("command exited with error", slog.Any("err", err))
		os.Exit(1)
	}
}

func run(args []string) error {
	cfg, err := config.Load(version)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("validate config: %w", err)
	}

	subcmd := "serve"
	var subArgs []string
	if len(args) > 0 {
		subcmd = args[0]
		subArgs = args[1:]
	}

	switch subcmd {
	case "serve":
		return runServe(cfg)
	case "migrate":
		return runMigrate(cfg)
	case "app:generate-test-data":
		return runGenerateTestDataCLI(cfg, subArgs)
	case "app:seed-dev-admin":
		return runSeedDevAdminCLI(cfg)
	case "admin:recover":
		return runAdminRecoverCLI(cfg, subArgs)
	case "dev:send-sample-mail":
		return runSendSampleMailCLI(cfg, subArgs)
	default:
		return fmt.Errorf("unknown command %q (expected serve, migrate, app:generate-test-data, app:seed-dev-admin, admin:recover, or dev:send-sample-mail)", subcmd)
	}
}

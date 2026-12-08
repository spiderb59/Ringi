// Command ringi runs the Ringi HTTP server, embedded goose migrations, and test-data generation CLI.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/store"
	"github.com/spiderb59/ringi/internal/testgen"
	"github.com/spiderb59/ringi/web"
)

// version is stamped at build time via -ldflags="-X main.version=...".
var version = "dev"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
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
	default:
		return fmt.Errorf("unknown command %q (expected serve, migrate, or app:generate-test-data)", subcmd)
	}
}

func openPool(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(string(cfg.DatabaseURL))
	if err != nil {
		return nil, fmt.Errorf("parse postgres config: %w", err)
	}
	poolCfg.MaxConns = cfg.DBMaxConns
	poolCfg.MaxConnLifetime = 30 * time.Minute
	poolCfg.MaxConnIdleTime = 5 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}
	return pool, nil
}

func runMigrate(cfg config.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := openPool(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()

	return store.MigrateUp(ctx, pool)
}

func runServe(cfg config.Config) error {
	sigCtx, stopSig := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSig()

	pool, err := openPool(sigCtx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := store.MigrateUp(sigCtx, pool); err != nil {
		return fmt.Errorf("migrate up: %w", err)
	}

	spaFS, err := fs.Sub(web.DistFS, "dist")
	if err != nil {
		return fmt.Errorf("sub web dist: %w", err)
	}

	st := store.New(pool, cfg.Version)
	reg := testgen.NewRegistry()
	eng := testgen.NewEngine(reg, time.Now)
	coord := store.NewTestdataCoordinator(st, eng)

	// Shutdown order per go-http-production: 1) HTTP drain -> 2) background worker exit -> 3) pool.Close().
	workerCtx, cancelWorker := context.WithCancel(context.Background())
	var workerDone <-chan struct{}
	if cfg.TestdataEnabled {
		w := testgen.NewWorker(coord, 250*time.Millisecond)
		coord.SetNotifier(w.Notify)
		workerDone = w.Start(workerCtx)
		slog.InfoContext(sigCtx, "testdata background worker started")
	}
	defer func() {
		cancelWorker()
		if workerDone != nil {
			<-workerDone
		}
	}()

	e := httpapi.NewServer(st, spaFS, httpapi.Config{
		Environment:     cfg.AppEnv,
		Version:         cfg.Version,
		RequestTimeout:  cfg.RequestTimeout,
		DevCORSOrigin:   cfg.DevCORSOrigin,
		TestdataEnabled: cfg.TestdataEnabled,
		DevTools:        coord,
	})

	sc := echo.StartConfig{
		Address:         cfg.HTTPAddr,
		GracefulTimeout: cfg.ShutdownTimeout,
		BeforeServeFunc: func(s *http.Server) error {
			s.ReadHeaderTimeout = 5 * time.Second
			s.ReadTimeout = 15 * time.Second
			s.WriteTimeout = 30 * time.Second
			s.IdleTimeout = 60 * time.Second
			return nil
		},
	}

	slog.InfoContext(sigCtx, "starting ringi http server",
		slog.String("addr", cfg.HTTPAddr),
		slog.String("env", cfg.AppEnv),
		slog.Bool("testdata_enabled", cfg.TestdataEnabled),
		slog.String("version", cfg.Version),
		slog.Any("database_url", cfg.DatabaseURL),
	)

	if err := sc.Start(sigCtx, e); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("http server: %w", err)
	}
	return nil
}

func runGenerateTestDataCLI(cfg config.Config, args []string) error {
	if !cfg.TestdataEnabled {
		return errors.New("TESTDATA_ENABLED must be 'on' to run app:generate-test-data")
	}

	fs := flag.NewFlagSet("app:generate-test-data", flag.ContinueOnError)
	allFlag := fs.Bool("all", false, "generate every registered pattern")
	countFlag := fs.Int("count", 1, "instances per pattern")
	seedFlag := fs.Int64("seed", time.Now().UnixNano(), "deterministic PRNG seed")
	cleanFlag := fs.Bool("clean", false, "clean existing generated batches first")
	asyncFlag := fs.Bool("async", false, "return immediately after enqueueing without waiting")

	// Allow positional pattern either before or after flags (e.g. `P1 --count=2` or `--all --clean`).
	var positional []string
	var flagArgs []string
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			flagArgs = append(flagArgs, a)
		} else {
			positional = append(positional, a)
		}
	}
	if err := fs.Parse(flagArgs); err != nil {
		return err
	}
	positional = append(positional, fs.Args()...)

	pattern := ""
	switch {
	case *allFlag:
		pattern = "all"
	case len(positional) == 1:
		pattern = strings.TrimSpace(positional[0])
	default:
		return errors.New("usage: ringi app:generate-test-data {<pattern>|--all} [--count=N] [--seed=S] [--clean] [--async]")
	}

	enqueueCtx, cancelEnqueue := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelEnqueue()

	pool, err := openPool(enqueueCtx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()

	st := store.New(pool, cfg.Version)
	reg := testgen.NewRegistry()
	eng := testgen.NewEngine(reg, time.Now)
	coord := store.NewTestdataCoordinator(st, eng)

	out, err := coord.EnqueueGenerate(enqueueCtx, httpapi.GenerateTestdataInput{
		Pattern: pattern,
		Count:   *countFlag,
		Seed:    *seedFlag,
		Clean:   *cleanFlag,
	})
	if err != nil {
		return err
	}

	if *asyncFlag {
		enc, _ := json.Marshal(out)
		_, _ = fmt.Fprintln(os.Stdout, string(enc))
		return nil
	}

	// Per ADR-017 / QA Q3: CLI waits for completion by default; interrupting stops watching without cancelling the background job.
	watchCtx, stopWatch := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopWatch()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-watchCtx.Done():
			_, _ = fmt.Fprintf(os.Stdout, "stopped watching; background job %s continues running\n", out.JobID)
			return nil
		case <-ticker.C:
			qctx, cancel := context.WithTimeout(watchCtx, 3*time.Second)
			job, err := coord.GetJob(qctx, out.JobID)
			cancel()
			if err != nil {
				if watchCtx.Err() != nil {
					_, _ = fmt.Fprintf(os.Stdout, "stopped watching; background job %s continues running\n", out.JobID)
					return nil
				}
				return err
			}
			switch job.Status {
			case "completed":
				summary, _ := json.Marshal(map[string]any{
					"job_id":   job.ID,
					"batch_id": out.BatchID,
					"status":   job.Status,
					"progress": job.Progress,
				})
				_, _ = fmt.Fprintln(os.Stdout, string(summary))
				return nil
			case "failed":
				msg := "unknown job failure"
				if job.Error != nil {
					msg = *job.Error
				}
				return fmt.Errorf("testdata job %s failed: %s", job.ID, msg)
			}
		}
	}
}

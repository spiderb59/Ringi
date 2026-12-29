package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/catalog"
	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/notify"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store"
	"github.com/spiderb59/ringi/internal/testgen"
	"github.com/spiderb59/ringi/web"
)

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

	st := store.New(pool, cfg.Version)
	orgStore := store.NewOrgStore(st)
	if err := orgStore.SeedRBAC(sigCtx); err != nil {
		return fmt.Errorf("seed rbac: %w", err)
	}
	authStore := store.NewAuthStore(st, time.Now)

	passkeySvc, err := buildPasskeyService(cfg.WebAuthn, time.Now)
	if err != nil {
		return fmt.Errorf("init passkey service: %w", err)
	}
	mailRenderer, err := buildMailRenderer(cfg)
	if err != nil {
		return fmt.Errorf("init mail renderer: %w", err)
	}
	otpMailer := buildSMTPMailer(cfg, mailRenderer)

	spaFS, err := fs.Sub(web.DistFS, "dist")
	if err != nil {
		return fmt.Errorf("sub web dist: %w", err)
	}

	authSvc, err := auth.NewService(auth.ServiceConfig{
		Audit:             authStore,
		LoginUsers:        authStore,
		OTPChallenges:     authStore,
		OTPAttempts:       authStore,
		PasskeyChallenges: authStore,
		PasskeyReader:     authStore,
		PasskeyCommitter:  authStore,
		Sessions:          authStore,
		SessionIssuer:     authStore,
		Accounts:          authStore,
		Throttles:         authStore,
		ThrottlePolicy: auth.ThrottlePolicy{
			MaxFailures:  cfg.ThrottleMaxFailures,
			Window:       cfg.ThrottleWindow,
			LockDuration: cfg.ThrottleLockDuration,
		},
		Mailer:              otpMailer,
		Passkeys:            passkeySvc,
		Clock:               time.Now,
		CSRFSecret:          []byte(cfg.SessionSecret),
		Argon2MaxConcurrent: cfg.Argon2MaxConcurrent,
	})
	if err != nil {
		return fmt.Errorf("init auth service: %w", err)
	}
	orgSvc := org.NewService(org.PasswordHasherFunc(auth.HashPassword), orgStore, orgStore).
		WithAuthorization(orgStore, orgStore)
	catalogStore := store.NewCatalogStore(pool)
	catalogSvc, err := catalog.NewService(catalogStore, uuid.NewString)
	if err != nil {
		return fmt.Errorf("init catalog service: %w", err)
	}
	workflowStore := store.NewWorkflowStore(pool, catalogStore)
	notifyStore := store.NewNotifyStore(pool)
	opsAuditStore := store.NewOpsAuditStore(pool, notifyStore)

	reg := buildTestdataRegistry(cfg, orgStore, orgSvc, catalogSvc, workflowStore, notifyStore)
	eng := testgen.NewEngine(reg, time.Now)
	coord := store.NewTestdataCoordinator(st, eng)

	// Shutdown order per go-http-production: 1) HTTP drain -> 2) background worker exit -> 3) pool.Close().
	workerCtx, cancelWorker := context.WithCancel(context.Background())
	reminderWorker := notify.NewReminderWorker(notifyStore, 15*time.Minute, notify.StaleStepThreshold, time.Now, slog.Default())
	reminderDone := make(chan struct{})
	go func() {
		defer close(reminderDone)
		reminderWorker.Run(workerCtx)
	}()
	defer func() {
		cancelWorker()
		<-reminderDone
	}()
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

	handlerDeps := httpapi.HandlerDeps{
		Login:          authSvc,
		OTP:            authSvc,
		PasskeyLogin:   authSvc,
		PasskeyReg:     authSvc,
		Account:        authSvc,
		Sessions:       authStore,
		Preferences:    authStore,
		PasskeyList:    authStore,
		PasskeyManage:  authStore,
		UserSecurity:   authStore,
		UserProvision:  orgSvc,
		UserRoles:      orgSvc,
		AdminAuth:      orgSvc,
		ActiveDepts:    orgStore,
		AdminDeptRead:  orgStore,
		AdminDeptWrite: orgStore,
		UserDirectory:  orgStore,
		AdminUserRead:  orgStore,
		AdminUserWrite: orgStore,
		Permissions:    orgStore,
		AdminRoleRead:  orgStore,
		AdminRoleWrite: orgStore,
		TierLabels:     orgStore,
		Catalog:        catalogSvc,
		Workflow:       workflowStore,
		Notify:         notifyStore,
		OpsAudit:       opsAuditStore,
	}
	if err := handlerDeps.Validate(); err != nil {
		return fmt.Errorf("validate handler deps: %w", err)
	}

	rl := httpapi.NewRateLimiter(httpapi.RateLimitConfig{
		Enabled:        cfg.RateLimitEnabled,
		AuthPerMinute:  cfg.RateLimitAuthPerMinute,
		AuthBurst:      cfg.RateLimitAuthBurst,
		TrustedProxies: cfg.TrustedProxies,
	})
	rl.StartCleanup(sigCtx)
	metricsCollector := httpapi.NewMetricsCollector()

	e := httpapi.NewServer(st, spaFS, httpapi.Config{
		Environment:     cfg.AppEnv,
		Version:         cfg.Version,
		RequestTimeout:  cfg.RequestTimeout,
		DevCORSOrigin:   cfg.DevCORSOrigin,
		TestdataEnabled: cfg.TestdataEnabled,
		DevTools:        coord,
		SessionVerifier: authSvc,
		Handler:         httpapi.NewHandler(handlerDeps),
		RateLimiter:     rl,
		Metrics:         metricsCollector,
	})

	if cfg.MetricsAddr != "" {
		metricsSrv := &http.Server{
			Addr:              cfg.MetricsAddr,
			Handler:           httpapi.NewMetricsMux(metricsCollector),
			ReadHeaderTimeout: cfg.HTTPServer.ReadHeaderTimeout,
			ReadTimeout:       cfg.HTTPServer.ReadTimeout,
			WriteTimeout:      cfg.HTTPServer.WriteTimeout,
			IdleTimeout:       cfg.HTTPServer.IdleTimeout,
		}
		metricsDone := make(chan struct{})
		go func() {
			defer close(metricsDone)
			if mErr := metricsSrv.ListenAndServe(); mErr != nil && !errors.Is(mErr, http.ErrServerClosed) {
				slog.ErrorContext(sigCtx, "internal metrics server stopped with error", slog.Any("err", mErr))
			}
		}()
		defer func() {
			drainCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
			defer cancel()
			if sErr := metricsSrv.Shutdown(drainCtx); sErr != nil {
				slog.WarnContext(drainCtx, "internal metrics server shutdown error", slog.Any("err", sErr))
			}
			<-metricsDone
		}()
		slog.InfoContext(sigCtx, "starting internal metrics listener", slog.String("metrics_addr", cfg.MetricsAddr))
	}

	sc := echo.StartConfig{
		Address:         cfg.HTTPAddr,
		GracefulTimeout: cfg.ShutdownTimeout,
		BeforeServeFunc: func(s *http.Server) error {
			s.ReadHeaderTimeout = cfg.HTTPServer.ReadHeaderTimeout
			s.ReadTimeout = cfg.HTTPServer.ReadTimeout
			s.WriteTimeout = cfg.HTTPServer.WriteTimeout
			s.IdleTimeout = cfg.HTTPServer.IdleTimeout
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

func buildPasskeyService(cfg config.WebAuthnConfig, clock auth.Clock) (*auth.PasskeyService, error) {
	return auth.NewPasskeyService(auth.PasskeyConfig{
		RPID:          cfg.RPID,
		RPDisplayName: cfg.RPDisplayName,
		RPOrigins:     cfg.RPOrigins,
		ChallengeTTL:  auth.DefaultPasskeyChallengeTTL,
		Clock:         clock,
	})
}

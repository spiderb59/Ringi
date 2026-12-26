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
	"strings"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/httpapi"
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

	passkeySvc, err := buildPasskeyService(time.Now)
	if err != nil {
		return fmt.Errorf("init passkey service: %w", err)
	}
	otpMailer := buildSMTPMailer(cfg)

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
	orgSvc := org.NewService(org.PasswordHasherFunc(auth.HashPassword), orgStore, orgStore)

	reg := buildTestdataRegistry(cfg, orgStore, orgSvc)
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

func buildPasskeyService(clock auth.Clock) (*auth.PasskeyService, error) {
	rpID := strings.TrimSpace(os.Getenv("WEBAUTHN_RP_ID"))
	if rpID == "" {
		rpID = "localhost"
	}
	rpDisplay := strings.TrimSpace(os.Getenv("WEBAUTHN_RP_DISPLAY_NAME"))
	if rpDisplay == "" {
		rpDisplay = "Ringi"
	}
	var origins []string
	if rawOrigins := strings.TrimSpace(os.Getenv("WEBAUTHN_RP_ORIGINS")); rawOrigins != "" {
		for _, part := range strings.Split(rawOrigins, ",") {
			if o := strings.TrimSpace(part); o != "" {
				origins = append(origins, o)
			}
		}
	}
	if len(origins) == 0 {
		origins = []string{
			"http://localhost:8080",
			"http://localhost:8090",
			"http://localhost:5173",
		}
	}
	return auth.NewPasskeyService(auth.PasskeyConfig{
		RPID:          rpID,
		RPDisplayName: rpDisplay,
		RPOrigins:     origins,
		ChallengeTTL:  auth.DefaultOTPPolicy().TTL,
		Clock:         clock,
	})
}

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
	"net"
	"net/http"
	"net/smtp"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/auth"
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

	if err := store.MigrateUp(ctx, pool); err != nil {
		return err
	}
	st := store.New(pool, cfg.Version)
	return store.NewOrgStore(st).SeedRBAC(ctx)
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
		Auth:            &storeAuthAdapter{s: authStore},
		Org:             &storeOrgAdapter{s: orgStore},
		OTPMailer:       otpMailer,
		Passkeys:        passkeySvc,
		Clock:           time.Now,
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

func buildSMTPMailer(cfg config.Config) *smtpOTPMailer {
	addr := strings.TrimSpace(os.Getenv("SMTP_ADDR"))
	if addr == "" {
		if strings.Contains(string(cfg.DatabaseURL), "@postgres:") {
			addr = "mailpit:1025"
		} else {
			addr = "localhost:1025"
		}
	}
	from := strings.TrimSpace(os.Getenv("SMTP_FROM"))
	if from == "" {
		from = "noreply@ringi.local"
	}
	return &smtpOTPMailer{addr: addr, from: from}
}

type smtpOTPMailer struct {
	addr string
	from string
}

var _ auth.OTPMailer = (*smtpOTPMailer)(nil)

func (m *smtpOTPMailer) SendEmailOTP(ctx context.Context, msg auth.EmailOTPMessage) error {
	cleanTo := sanitizeSMTPHeader(msg.ToEmail)
	if cleanTo == "" {
		return errors.New("empty recipient email")
	}

	host, _, err := net.SplitHostPort(m.addr)
	if err != nil {
		host = m.addr
	}

	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", m.addr)
	if err != nil {
		return fmt.Errorf("dial smtp %s: %w", m.addr, err)
	}
	if deadline, ok := ctx.Deadline(); ok {
		// Best-effort socket deadline propagation; client commands below still report I/O errors.
		_ = conn.SetDeadline(deadline)
	}

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		// Close underlying socket on handshake failure; primary handshake error is returned.
		_ = conn.Close()
		return fmt.Errorf("smtp handshake: %w", err)
	}
	defer func() {
		// Best-effort SMTP connection close after command completion.
		_ = client.Close()
	}()

	if err := client.Mail(m.from); err != nil {
		return fmt.Errorf("smtp mail from: %w", err)
	}
	if err := client.Rcpt(cleanTo); err != nil {
		return fmt.Errorf("smtp rcpt to: %w", err)
	}
	wc, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp data: %w", err)
	}

	subject := "Ringi 二要素認証コード / Verification Code"
	body := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n"+
			"Ringi ログイン確認コード (Verification Code): %s\r\n有効期限 (Expires at): %s\r\n",
		sanitizeSMTPHeader(m.from),
		cleanTo,
		subject,
		msg.Code,
		msg.ExpiresAt.UTC().Format(time.RFC3339),
	)
	if _, err := wc.Write([]byte(body)); err != nil {
		// Best-effort writer close when payload write fails.
		_ = wc.Close()
		return fmt.Errorf("smtp write body: %w", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("smtp finalize data: %w", err)
	}
	// Best-effort SMTP QUIT after DATA acceptance (250 OK already received).
	_ = client.Quit()
	return nil
}

func sanitizeSMTPHeader(s string) string {
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", "")
	return strings.TrimSpace(s)
}

// storeAuthAdapter bridges *store.AuthStore to httpapi.AuthBackend without creating a store<->httpapi import cycle.
type storeAuthAdapter struct {
	s *store.AuthStore
}

var _ httpapi.AuthBackend = (*storeAuthAdapter)(nil)

func (a *storeAuthAdapter) RecordAuditEvent(ctx context.Context, entry httpapi.AuditEntry) error {
	return mapStoreErr(a.s.RecordAuditEvent(ctx, store.AuditEntry{
		ActorID:      entry.ActorID,
		OnBehalfOfID: entry.OnBehalfOfID,
		DepartmentID: entry.DepartmentID,
		RequestID:    entry.RequestID,
		EventType:    entry.EventType,
		EntityType:   entry.EntityType,
		EntityID:     entry.EntityID,
		Metadata:     entry.Metadata,
	}))
}

func (a *storeAuthAdapter) GetAuthUserByEmail(ctx context.Context, email string) (httpapi.AuthUserRecord, error) {
	u, err := a.s.GetAuthUserByEmail(ctx, email)
	if err != nil {
		return httpapi.AuthUserRecord{}, mapStoreErr(err)
	}
	return httpapi.AuthUserRecord{
		ID:            u.ID,
		Email:         u.Email,
		PasswordHash:  u.PasswordHash,
		DisplayNameJA: u.DisplayNameJA,
		DisplayNameEN: u.DisplayNameEN,
		DepartmentID:  u.DepartmentID,
		Tier:          u.Tier,
		Locale:        u.Locale,
		IsActive:      u.IsActive,
		PasskeyCount:  u.PasskeyCount,
	}, nil
}

func (a *storeAuthAdapter) GetAuthenticatedProfile(ctx context.Context, userID string) (httpapi.AuthenticatedProfile, error) {
	p, err := a.s.GetAuthenticatedProfile(ctx, userID)
	if err != nil {
		return httpapi.AuthenticatedProfile{}, mapStoreErr(err)
	}
	return httpapi.AuthenticatedProfile{
		ID:                p.ID,
		Email:             p.Email,
		DisplayNameJA:     p.DisplayNameJA,
		DisplayNameEN:     p.DisplayNameEN,
		DepartmentID:      p.DepartmentID,
		DepartmentCode:    p.DepartmentCode,
		DepartmentNameJA:  p.DepartmentNameJA,
		DepartmentNameEN:  p.DepartmentNameEN,
		Tier:              p.Tier,
		IsFinanceApprover: p.IsFinanceApprover,
		Locale:            p.Locale,
		IsActive:          p.IsActive,
		Roles:             p.Roles,
		Permissions:       p.Permissions,
		PasskeyCount:      p.PasskeyCount,
	}, nil
}

func (a *storeAuthAdapter) CreateEmailOTPChallenge(ctx context.Context, ch auth.Challenge) error {
	return mapStoreErr(a.s.CreateEmailOTPChallenge(ctx, ch))
}

func (a *storeAuthAdapter) GetEmailOTPChallengeByToken(ctx context.Context, token auth.PreAuthToken) (auth.Challenge, error) {
	ch, err := a.s.GetEmailOTPChallengeByToken(ctx, token)
	return ch, mapStoreErr(err)
}

func (a *storeAuthAdapter) RecordFailedOTPAttempt(ctx context.Context, challengeID, actorID string, meta map[string]any) (int, int, error) {
	attempts, maxAttempts, err := a.s.RecordFailedOTPAttempt(ctx, challengeID, actorID, meta)
	return attempts, maxAttempts, mapStoreErr(err)
}

func (a *storeAuthAdapter) SaveRotatedEmailOTPChallenge(ctx context.Context, ch auth.Challenge) error {
	return mapStoreErr(a.s.SaveRotatedEmailOTPChallenge(ctx, ch))
}

func (a *storeAuthAdapter) CreatePasskeyChallenge(ctx context.Context, ch auth.PasskeyChallenge) error {
	return mapStoreErr(a.s.CreatePasskeyChallenge(ctx, ch))
}

func (a *storeAuthAdapter) GetPasskeyChallengeByToken(ctx context.Context, token auth.PreAuthToken, wantKind auth.ChallengeKind) (auth.PasskeyChallenge, error) {
	ch, err := a.s.GetPasskeyChallengeByToken(ctx, token, wantKind)
	return ch, mapStoreErr(err)
}

func (a *storeAuthAdapter) GetLatestPasskeyChallengeForUser(ctx context.Context, userID string, wantKind auth.ChallengeKind) (auth.PasskeyChallenge, error) {
	ch, err := a.s.GetLatestPasskeyChallengeForUser(ctx, userID, wantKind)
	return ch, mapStoreErr(err)
}

func (a *storeAuthAdapter) ConsumeChallengeAndCreateSession(ctx context.Context, challengeID string, sess auth.Session, departmentID string) (auth.Session, error) {
	out, err := a.s.ConsumeChallengeAndCreateSession(ctx, challengeID, sess, departmentID)
	return out, mapStoreErr(err)
}

func (a *storeAuthAdapter) CompletePasskeyLoginAndCreateSession(ctx context.Context, challengeID string, res auth.PasskeyLoginResult, sess auth.Session, departmentID string) (auth.Session, error) {
	out, err := a.s.CompletePasskeyLoginAndCreateSession(ctx, challengeID, res, sess, departmentID)
	return out, mapStoreErr(err)
}

func (a *storeAuthAdapter) CompletePasskeyRegistration(ctx context.Context, challengeID string, cred auth.PasskeyCredential) (auth.PasskeyCredential, error) {
	out, err := a.s.CompletePasskeyRegistration(ctx, challengeID, cred)
	return out, mapStoreErr(err)
}

func (a *storeAuthAdapter) GetSessionByToken(ctx context.Context, rawToken string) (auth.Session, bool, error) {
	sess, active, err := a.s.GetSessionByToken(ctx, rawToken)
	return sess, active, mapStoreErr(err)
}

func (a *storeAuthAdapter) TouchSession(ctx context.Context, sessionID string) error {
	return mapStoreErr(a.s.TouchSession(ctx, sessionID))
}

func (a *storeAuthAdapter) RevokeSession(ctx context.Context, sessionID, actorID string) error {
	return mapStoreErr(a.s.RevokeSession(ctx, sessionID, actorID))
}

func (a *storeAuthAdapter) ChangeUserPassword(ctx context.Context, userID, currentSessionID, newPasswordHash string) (int, error) {
	n, err := a.s.ChangeUserPassword(ctx, userID, currentSessionID, newPasswordHash)
	return n, mapStoreErr(err)
}

func (a *storeAuthAdapter) UpdateUserPreferences(ctx context.Context, userID, locale string) (time.Time, error) {
	t, err := a.s.UpdateUserPreferences(ctx, userID, locale)
	return t, mapStoreErr(err)
}

func (a *storeAuthAdapter) ListPasskeysByUser(ctx context.Context, userID string) ([]auth.PasskeyCredential, error) {
	creds, err := a.s.ListPasskeysByUser(ctx, userID)
	return creds, mapStoreErr(err)
}

func (a *storeAuthAdapter) UpdatePasskeyLabelForUser(ctx context.Context, userID, passkeyID, label string) (auth.PasskeyCredential, error) {
	cred, err := a.s.UpdatePasskeyLabelForUser(ctx, userID, passkeyID, label)
	return cred, mapStoreErr(err)
}

func (a *storeAuthAdapter) DeletePasskeyForUser(ctx context.Context, userID, passkeyID string) error {
	return mapStoreErr(a.s.DeletePasskeyForUser(ctx, userID, passkeyID))
}

func (a *storeAuthAdapter) AdminResetUserPasskeys(ctx context.Context, targetUserID, actorID string) (int, error) {
	n, err := a.s.AdminResetUserPasskeys(ctx, targetUserID, actorID)
	return n, mapStoreErr(err)
}

func (a *storeAuthAdapter) AdminRevokeUserSessions(ctx context.Context, targetUserID, actorID string) (int, error) {
	n, err := a.s.AdminRevokeUserSessions(ctx, targetUserID, actorID)
	return n, mapStoreErr(err)
}

// storeOrgAdapter bridges *store.OrgStore to httpapi.OrgBackend.
type storeOrgAdapter struct {
	s *store.OrgStore
}

var _ httpapi.OrgBackend = (*storeOrgAdapter)(nil)

func (a *storeOrgAdapter) ListActiveDepartments(ctx context.Context) ([]httpapi.DepartmentSummaryView, error) {
	rows, err := a.s.ListActiveDepartments(ctx)
	if err != nil {
		return nil, mapStoreErr(err)
	}
	out := make([]httpapi.DepartmentSummaryView, 0, len(rows))
	for _, r := range rows {
		out = append(out, httpapi.DepartmentSummaryView{
			ID:     r.ID,
			Code:   r.Code,
			NameJA: r.NameJA,
			NameEN: r.NameEN,
		})
	}
	return out, nil
}

func (a *storeOrgAdapter) ListAdminDepartments(ctx context.Context) ([]httpapi.AdminDepartmentView, error) {
	rows, err := a.s.ListAdminDepartments(ctx)
	if err != nil {
		return nil, mapStoreErr(err)
	}
	out := make([]httpapi.AdminDepartmentView, 0, len(rows))
	for _, r := range rows {
		out = append(out, toHTTPAdminDepartment(r))
	}
	return out, nil
}

func (a *storeOrgAdapter) GetAdminDepartment(ctx context.Context, departmentID string) (httpapi.AdminDepartmentView, error) {
	r, err := a.s.GetAdminDepartment(ctx, departmentID)
	if err != nil {
		return httpapi.AdminDepartmentView{}, mapStoreErr(err)
	}
	return toHTTPAdminDepartment(r), nil
}

func (a *storeOrgAdapter) CreateDepartment(ctx context.Context, in httpapi.CreateDepartmentParams) (httpapi.AdminDepartmentView, error) {
	r, err := a.s.CreateDepartment(ctx, store.CreateDepartmentInput{
		Code:                    in.Code,
		NameJA:                  in.NameJA,
		NameEN:                  in.NameEN,
		PrimarySectionChiefID:   in.PrimarySectionChiefID,
		PrimaryDepartmentHeadID: in.PrimaryDepartmentHeadID,
		IsActive:                in.IsActive,
		ActorID:                 in.ActorID,
	})
	if err != nil {
		return httpapi.AdminDepartmentView{}, mapStoreErr(err)
	}
	return toHTTPAdminDepartment(r), nil
}

func (a *storeOrgAdapter) UpdateDepartment(ctx context.Context, in httpapi.UpdateDepartmentParams) (httpapi.AdminDepartmentView, error) {
	r, err := a.s.UpdateDepartment(ctx, store.UpdateDepartmentInput{
		ID:                      in.ID,
		NameJA:                  in.NameJA,
		NameEN:                  in.NameEN,
		PrimarySectionChiefID:   in.PrimarySectionChiefID,
		PrimaryDepartmentHeadID: in.PrimaryDepartmentHeadID,
		IsActive:                in.IsActive,
		ActorID:                 in.ActorID,
	})
	if err != nil {
		return httpapi.AdminDepartmentView{}, mapStoreErr(err)
	}
	return toHTTPAdminDepartment(r), nil
}

func (a *storeOrgAdapter) DeleteDepartment(ctx context.Context, departmentID, actorID string) error {
	return mapStoreErr(a.s.DeleteDepartment(ctx, departmentID, actorID))
}

func (a *storeOrgAdapter) ListUserDirectory(ctx context.Context) ([]httpapi.UserDirectoryView, error) {
	rows, err := a.s.ListUserDirectory(ctx)
	if err != nil {
		return nil, mapStoreErr(err)
	}
	out := make([]httpapi.UserDirectoryView, 0, len(rows))
	for _, r := range rows {
		out = append(out, toHTTPUserDirectory(r))
	}
	return out, nil
}

func (a *storeOrgAdapter) ListAdminUsers(ctx context.Context, filter httpapi.AdminUserFilter) ([]httpapi.AdminUserView, error) {
	rows, err := a.s.ListAdminUsers(ctx, store.UserFilter{
		DepartmentID: filter.DepartmentID,
		Tier:         filter.Tier,
		RoleCode:     filter.RoleCode,
		IsActive:     filter.IsActive,
	})
	if err != nil {
		return nil, mapStoreErr(err)
	}
	out := make([]httpapi.AdminUserView, 0, len(rows))
	for _, r := range rows {
		out = append(out, toHTTPAdminUser(r))
	}
	return out, nil
}

func (a *storeOrgAdapter) GetAdminUser(ctx context.Context, userID string) (httpapi.AdminUserView, error) {
	r, err := a.s.GetAdminUser(ctx, userID)
	if err != nil {
		return httpapi.AdminUserView{}, mapStoreErr(err)
	}
	return toHTTPAdminUser(r), nil
}

func (a *storeOrgAdapter) CreateUser(ctx context.Context, in httpapi.CreateUserParams) (httpapi.AdminUserView, error) {
	r, err := a.s.CreateUser(ctx, store.CreateUserInput{
		Email:             in.Email,
		PasswordHash:      in.PasswordHash,
		DisplayNameJA:     in.DisplayNameJA,
		DisplayNameEN:     in.DisplayNameEN,
		DepartmentID:      in.DepartmentID,
		Tier:              in.Tier,
		ReportsToID:       in.ReportsToID,
		IsFinanceApprover: in.IsFinanceApprover,
		Locale:            in.Locale,
		IsActive:          in.IsActive,
		RoleIDs:           in.RoleIDs,
		ActorID:           in.ActorID,
	})
	if err != nil {
		return httpapi.AdminUserView{}, mapStoreErr(err)
	}
	return toHTTPAdminUser(r), nil
}

func (a *storeOrgAdapter) UpdateUser(ctx context.Context, in httpapi.UpdateUserParams) (httpapi.AdminUserView, error) {
	r, err := a.s.UpdateUser(ctx, store.UpdateUserInput{
		ID:                in.ID,
		DisplayNameJA:     in.DisplayNameJA,
		DisplayNameEN:     in.DisplayNameEN,
		DepartmentID:      in.DepartmentID,
		Tier:              in.Tier,
		ReportsToID:       in.ReportsToID,
		IsFinanceApprover: in.IsFinanceApprover,
		IsActive:          in.IsActive,
		ActorID:           in.ActorID,
	})
	if err != nil {
		return httpapi.AdminUserView{}, mapStoreErr(err)
	}
	return toHTTPAdminUser(r), nil
}

func (a *storeOrgAdapter) DeactivateUser(ctx context.Context, targetUserID, actorID string) (int, error) {
	n, err := a.s.DeactivateUser(ctx, targetUserID, actorID)
	return n, mapStoreErr(err)
}

func (a *storeOrgAdapter) ReplaceUserRoles(ctx context.Context, targetUserID string, roleIDs []string, actorID string) ([]string, error) {
	codes, err := a.s.ReplaceUserRoles(ctx, targetUserID, roleIDs, actorID)
	return codes, mapStoreErr(err)
}

func (a *storeOrgAdapter) ListPermissions(ctx context.Context) ([]httpapi.PermissionView, error) {
	rows, err := a.s.ListPermissions(ctx)
	if err != nil {
		return nil, mapStoreErr(err)
	}
	out := make([]httpapi.PermissionView, 0, len(rows))
	for _, r := range rows {
		out = append(out, httpapi.PermissionView{
			Code:          r.Code,
			DescriptionJA: r.DescriptionJA,
			DescriptionEN: r.DescriptionEN,
		})
	}
	return out, nil
}

func (a *storeOrgAdapter) ListRoles(ctx context.Context) ([]httpapi.RoleView, error) {
	rows, err := a.s.ListRoles(ctx)
	if err != nil {
		return nil, mapStoreErr(err)
	}
	out := make([]httpapi.RoleView, 0, len(rows))
	for _, r := range rows {
		out = append(out, toHTTPRole(r))
	}
	return out, nil
}

func (a *storeOrgAdapter) GetRole(ctx context.Context, roleID string) (httpapi.RoleView, error) {
	r, err := a.s.GetRole(ctx, roleID)
	if err != nil {
		return httpapi.RoleView{}, mapStoreErr(err)
	}
	return toHTTPRole(r), nil
}

func (a *storeOrgAdapter) CreateRole(ctx context.Context, in httpapi.CreateRoleParams) (httpapi.RoleView, error) {
	r, err := a.s.CreateRole(ctx, store.CreateRoleInput{
		Code:          in.Code,
		NameJA:        in.NameJA,
		NameEN:        in.NameEN,
		DescriptionJA: in.DescriptionJA,
		DescriptionEN: in.DescriptionEN,
		Permissions:   in.Permissions,
		ActorID:       in.ActorID,
	})
	if err != nil {
		return httpapi.RoleView{}, mapStoreErr(err)
	}
	return toHTTPRole(r), nil
}

func (a *storeOrgAdapter) UpdateRole(ctx context.Context, in httpapi.UpdateRoleParams) (httpapi.RoleView, error) {
	r, err := a.s.UpdateRole(ctx, store.UpdateRoleInput{
		ID:            in.ID,
		NameJA:        in.NameJA,
		NameEN:        in.NameEN,
		DescriptionJA: in.DescriptionJA,
		DescriptionEN: in.DescriptionEN,
		Permissions:   in.Permissions,
		ActorID:       in.ActorID,
	})
	if err != nil {
		return httpapi.RoleView{}, mapStoreErr(err)
	}
	return toHTTPRole(r), nil
}

func (a *storeOrgAdapter) DeleteRole(ctx context.Context, roleID, actorID string) error {
	return mapStoreErr(a.s.DeleteRole(ctx, roleID, actorID))
}

func toHTTPUserDirectory(r store.UserDirectoryRecord) httpapi.UserDirectoryView {
	return httpapi.UserDirectoryView{
		ID:            r.ID,
		DisplayNameJA: r.DisplayNameJA,
		DisplayNameEN: r.DisplayNameEN,
		DepartmentID:  r.DepartmentID,
		Tier:          r.Tier,
	}
}

func toHTTPAdminDepartment(r store.AdminDepartmentRecord) httpapi.AdminDepartmentView {
	heads := make([]httpapi.UserDirectoryView, 0, len(r.DepartmentHeads))
	for _, h := range r.DepartmentHeads {
		heads = append(heads, toHTTPUserDirectory(h))
	}
	return httpapi.AdminDepartmentView{
		ID:                      r.ID,
		Code:                    r.Code,
		NameJA:                  r.NameJA,
		NameEN:                  r.NameEN,
		PrimarySectionChiefID:   r.PrimarySectionChiefID,
		PrimaryDepartmentHeadID: r.PrimaryDepartmentHeadID,
		IsActive:                r.IsActive,
		MemberCount:             r.MemberCount,
		DepartmentHeads:         heads,
		CreatedAt:               r.CreatedAt,
		UpdatedAt:               r.UpdatedAt,
	}
}

func toHTTPAdminUser(r store.AdminUserRecord) httpapi.AdminUserView {
	return httpapi.AdminUserView{
		ID:                r.ID,
		Email:             r.Email,
		DisplayNameJA:     r.DisplayNameJA,
		DisplayNameEN:     r.DisplayNameEN,
		DepartmentID:      r.DepartmentID,
		Tier:              r.Tier,
		ReportsToID:       r.ReportsToID,
		IsFinanceApprover: r.IsFinanceApprover,
		Locale:            r.Locale,
		IsActive:          r.IsActive,
		Roles:             r.Roles,
		PasskeyCount:      r.PasskeyCount,
		CreatedAt:         r.CreatedAt,
		UpdatedAt:         r.UpdatedAt,
	}
}

func toHTTPRole(r store.RoleRecord) httpapi.RoleView {
	return httpapi.RoleView{
		ID:            r.ID,
		Code:          r.Code,
		NameJA:        r.NameJA,
		NameEN:        r.NameEN,
		DescriptionJA: r.DescriptionJA,
		DescriptionEN: r.DescriptionEN,
		IsSystem:      r.IsSystem,
		Permissions:   r.Permissions,
		UserCount:     r.UserCount,
		CreatedAt:     r.CreatedAt,
		UpdatedAt:     r.UpdatedAt,
	}
}

func mapStoreErr(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, store.ErrNotFound):
		return httpapi.ErrNotFound
	case errors.Is(err, store.ErrDuplicateEmail):
		return httpapi.ErrDuplicateEmail
	case errors.Is(err, store.ErrDuplicateDepartmentCode):
		return httpapi.ErrDuplicateDepartmentCode
	case errors.Is(err, store.ErrDuplicateRoleCode):
		return httpapi.ErrDuplicateRoleCode
	case errors.Is(err, store.ErrDuplicatePasskeyCredential):
		return httpapi.ErrDuplicatePasskeyCredential
	case errors.Is(err, store.ErrConflict):
		return httpapi.ErrConflict
	case errors.Is(err, store.ErrInvalidReference), errors.Is(err, store.ErrCheckViolation):
		return httpapi.ErrInvalidReference
	default:
		return err
	}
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

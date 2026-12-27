package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/locale"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store"
)

const (
	devHQDeptCode   = "HQ"
	devHQDeptNameJA = "本社"
	devHQDeptNameEN = "Head Office"
	devAdminNameJA  = "システム管理者"
	devAdminNameEN  = "System Administrator"
)

type devAdminSeedResult struct {
	Status string `json:"status"`
	Email  string `json:"email"`
	UserID string `json:"user_id,omitempty"`
}

func runSeedDevAdminCLI(cfg config.Config) error {
	email := os.Getenv("DEV_ADMIN_EMAIL")
	password := os.Getenv("DEV_ADMIN_PASSWORD")

	// Validate environment and required env vars before opening a DB connection.
	if err := validateDevAdminSeedArgs(cfg.AppEnv, email, password); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := openPool(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()

	st := store.New(pool, cfg.Version)
	orgStore := store.NewOrgStore(st)
	orgSvc := org.NewService(org.PasswordHasherFunc(auth.HashPassword), orgStore, orgStore)

	res, err := seedDevAdmin(ctx, cfg.AppEnv, email, password, orgStore, orgSvc)
	if err != nil {
		return err
	}
	enc, _ := json.Marshal(res)
	_, _ = fmt.Fprintln(os.Stdout, string(enc))
	return nil
}

func validateDevAdminSeedArgs(env, email, password string) error {
	if env != "development" {
		return fmt.Errorf("app:seed-dev-admin is allowed only when APP_ENV=development (got %q)", env)
	}
	if strings.TrimSpace(email) == "" {
		return errors.New("DEV_ADMIN_EMAIL is required")
	}
	if password == "" {
		return errors.New("DEV_ADMIN_PASSWORD is required")
	}
	if utf8.RuneCountInString(password) < auth.MinPasswordRunes {
		return fmt.Errorf("DEV_ADMIN_PASSWORD must be at least %d characters", auth.MinPasswordRunes)
	}
	return nil
}

func seedDevAdmin(
	ctx context.Context,
	env, rawEmail, password string,
	orgStore *store.OrgStore,
	orgSvc *org.Service,
) (devAdminSeedResult, error) {
	if err := validateDevAdminSeedArgs(env, rawEmail, password); err != nil {
		return devAdminSeedResult{}, err
	}
	email := strings.TrimSpace(rawEmail)

	users, err := orgStore.ListAdminUsers(ctx, store.UserFilter{})
	if err != nil {
		return devAdminSeedResult{}, fmt.Errorf("list existing users: %w", err)
	}
	for _, u := range users {
		if strings.EqualFold(u.Email, email) {
			return devAdminSeedResult{
				Status: "already_exists",
				Email:  u.Email,
				UserID: u.ID,
			}, nil
		}
	}
	for _, u := range users {
		if u.IsActive && slices.Contains(u.Roles, org.RoleCodeAdmin) {
			return devAdminSeedResult{}, fmt.Errorf("active system admin already exists: %s", u.Email)
		}
	}

	depts, err := orgStore.ListAdminDepartments(ctx)
	if err != nil {
		return devAdminSeedResult{}, fmt.Errorf("list departments: %w", err)
	}
	var deptID string
	for _, d := range depts {
		if strings.EqualFold(d.Code, devHQDeptCode) {
			deptID = d.ID
			break
		}
	}
	if deptID == "" {
		created, err := orgStore.CreateDepartment(ctx, store.CreateDepartmentInput{
			Code:     devHQDeptCode,
			NameJA:   devHQDeptNameJA,
			NameEN:   devHQDeptNameEN,
			IsActive: true,
		})
		if err != nil {
			return devAdminSeedResult{}, fmt.Errorf("create HQ department: %w", err)
		}
		deptID = created.ID
	}

	roles, err := orgStore.ListRoles(ctx)
	if err != nil {
		return devAdminSeedResult{}, fmt.Errorf("list roles: %w", err)
	}
	var adminRoleID string
	for _, r := range roles {
		if r.Code == org.RoleCodeAdmin {
			adminRoleID = r.ID
			break
		}
	}
	if adminRoleID == "" {
		return devAdminSeedResult{}, fmt.Errorf("built-in role %q not found (run migrate / SeedRBAC first)", org.RoleCodeAdmin)
	}

	created, err := orgSvc.ProvisionUser(ctx, org.ProvisionUserInput{
		Email:         email,
		Password:      password,
		DisplayNameJA: devAdminNameJA,
		DisplayNameEN: devAdminNameEN,
		DepartmentID:  deptID,
		Tier:          org.TierDepartmentHead,
		Locale:        string(locale.Default),
		RoleIDs:       []string{adminRoleID},
		// Empty ActorID causes insertAuditEntry to record actor_kind = "system" in the same transaction.
		ActorID: "",
	})
	if err != nil {
		return devAdminSeedResult{}, fmt.Errorf("provision dev admin %s: %w", email, err)
	}
	return devAdminSeedResult{
		Status: "created",
		Email:  created.Email,
		UserID: created.ID,
	}, nil
}

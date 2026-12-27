package main

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store"
)

func TestSeedDevAdmin_GuardsAndLifecycle(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping testcontainers dev-admin seeder test in -short mode")
	}

	ctx := context.Background()
	pgContainer, err := tcpostgres.Run(ctx,
		"postgres:17-alpine",
		tcpostgres.WithDatabase("ringi_test"),
		tcpostgres.WithUsername("ringi"),
		tcpostgres.WithPassword("ringi"),
		tcpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Fatalf("start postgres container: %v", err)
	}
	t.Cleanup(func() {
		termCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = pgContainer.Terminate(termCtx)
	})

	dsn, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("open pool: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := store.MigrateUp(ctx, pool); err != nil {
		t.Fatalf("MigrateUp: %v", err)
	}

	st := store.New(pool, "test")
	orgStore := store.NewOrgStore(st)
	authStore := store.NewAuthStore(st, time.Now)
	if err := orgStore.SeedRBAC(ctx); err != nil {
		t.Fatalf("SeedRBAC: %v", err)
	}
	orgSvc := org.NewService(org.PasswordHasherFunc(auth.HashPassword), orgStore, orgStore)

	const (
		adminEmail  = "sysadmin@local.test"
		otherEmail  = "second-admin@local.test"
		testPassVal = "DevAdmin-Test-Pass-2026!" //nolint:gosec // G101: synthetic test password.
	)

	// 1. Refuse non-development environments and invalid/missing env values without creating anything.
	for _, tc := range []struct {
		name     string
		env      string
		email    string
		password string
		wantErr  string
	}{
		{name: "refuse qa", env: "qa", email: adminEmail, password: testPassVal, wantErr: "APP_ENV=development"},
		{name: "refuse production", env: "production", email: adminEmail, password: testPassVal, wantErr: "APP_ENV=development"},
		{name: "missing email", env: "development", email: "", password: testPassVal, wantErr: "DEV_ADMIN_EMAIL"},
		{name: "missing password", env: "development", email: adminEmail, password: "", wantErr: "DEV_ADMIN_PASSWORD"},
		{name: "short password", env: "development", email: adminEmail, password: "short", wantErr: "at least 12 characters"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := seedDevAdmin(ctx, tc.env, tc.email, tc.password, orgStore, orgSvc)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("seedDevAdmin() err = %v, want substring %q", err, tc.wantErr)
			}
		})
	}

	usersBefore, err := orgStore.ListAdminUsers(ctx, store.UserFilter{})
	if err != nil {
		t.Fatalf("ListAdminUsers(before): %v", err)
	}
	if len(usersBefore) != 0 {
		t.Fatalf("expected 0 users after refused calls, got %d", len(usersBefore))
	}

	// 2. First run creates HQ department and single active admin user with system audit entry.
	res1, err := seedDevAdmin(ctx, "development", adminEmail, testPassVal, orgStore, orgSvc)
	if err != nil {
		t.Fatalf("seedDevAdmin(first): %v", err)
	}
	if res1.Status != "created" || res1.Email != adminEmail || res1.UserID == "" {
		t.Fatalf("unexpected first result: %+v", res1)
	}

	depts, err := orgStore.ListAdminDepartments(ctx)
	if err != nil {
		t.Fatalf("ListAdminDepartments: %v", err)
	}
	if len(depts) != 1 || depts[0].Code != devHQDeptCode || depts[0].NameJA != devHQDeptNameJA || depts[0].NameEN != devHQDeptNameEN {
		t.Fatalf("unexpected departments: %+v", depts)
	}

	var actorKind string
	if err := pool.QueryRow(ctx,
		`SELECT actor_kind FROM audit_events WHERE event_type = 'admin.user_created' AND entity_id = $1::uuid`,
		res1.UserID,
	).Scan(&actorKind); err != nil {
		t.Fatalf("query audit_events for created admin: %v", err)
	}
	if actorKind != "system" {
		t.Fatalf("audit actor_kind = %q, want %q", actorKind, "system")
	}

	// 3. Created admin authenticates and holds admin role + department_head tier + departments:manage permission.
	rec, err := authStore.GetAuthUserByEmail(ctx, adminEmail)
	if err != nil {
		t.Fatalf("GetAuthUserByEmail: %v", err)
	}
	ok, err := auth.VerifyPassword(testPassVal, rec.PasswordHash)
	if err != nil || !ok {
		t.Fatalf("VerifyPassword = %v, %v; want true, nil", ok, err)
	}
	prof, err := authStore.GetAuthenticatedProfile(ctx, rec.ID)
	if err != nil {
		t.Fatalf("GetAuthenticatedProfile: %v", err)
	}
	if prof.Tier != org.TierDepartmentHead || !slices.Contains(prof.Roles, "admin") || !slices.Contains(prof.Permissions, org.PermDepartmentsManage) {
		t.Fatalf("unexpected admin profile: tier=%s roles=%v perms=%v", prof.Tier, prof.Roles, prof.Permissions)
	}

	// 4. Second run with same email is an idempotent no-op.
	res2, err := seedDevAdmin(ctx, "development", adminEmail, testPassVal, orgStore, orgSvc)
	if err != nil {
		t.Fatalf("seedDevAdmin(second): %v", err)
	}
	if res2.Status != "already_exists" || res2.UserID != res1.UserID {
		t.Fatalf("unexpected second result: %+v", res2)
	}

	// 5. Different email when an active admin already exists is refused naming the conflict.
	_, err = seedDevAdmin(ctx, "development", otherEmail, testPassVal, orgStore, orgSvc)
	if err == nil || !strings.Contains(err.Error(), adminEmail) {
		t.Fatalf("seedDevAdmin(conflict) err = %v, want conflict naming %q", err, adminEmail)
	}
}

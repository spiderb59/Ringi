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

func TestRecoverAdmin_ConfirmIdempotentAndAudit(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping testcontainers admin:recover test in -short mode")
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

	dept, err := orgStore.CreateDepartment(ctx, org.CreateDepartmentInput{
		Code:     "OPS",
		NameJA:   "運用",
		NameEN:   "Operations",
		IsActive: true,
	})
	if err != nil {
		t.Fatalf("CreateDepartment: %v", err)
	}
	roles, err := orgStore.ListRoles(ctx)
	if err != nil {
		t.Fatalf("ListRoles: %v", err)
	}
	var applicantRoleID string
	for _, r := range roles {
		if r.Code == "applicant" {
			applicantRoleID = r.ID
		}
	}
	const userEmail = "recover-me@ringi.local"
	const origPass = "OriginalPassphrase-2026!"
	u, err := orgSvc.ProvisionUser(ctx, org.ProvisionUserInput{
		Email:         userEmail,
		Password:      origPass,
		DisplayNameJA: "復旧対象",
		DisplayNameEN: "Recover Me",
		DepartmentID:  dept.ID,
		Tier:          org.TierEmployee,
		Locale:        "ja",
		RoleIDs:       []string{applicantRoleID},
	})
	if err != nil {
		t.Fatalf("ProvisionUser: %v", err)
	}
	if _, err := orgStore.DeactivateUser(ctx, u.ID, "00000000-0000-4000-8000-000000000001"); err != nil {
		t.Fatalf("DeactivateUser: %v", err)
	}
	origCreds, err := authStore.GetAuthUserByEmail(ctx, userEmail)
	if err != nil {
		t.Fatalf("GetAuthUserByEmail(before): %v", err)
	}

	// 1. Refuse missing or non-"yes" confirmation.
	for _, confirm := range []string{"", "no", "true", "YES"} {
		if _, err := recoverAdmin(ctx, userEmail, confirm, orgStore); err == nil || !strings.Contains(err.Error(), "RECOVER_ADMIN_CONFIRM=yes") {
			t.Fatalf("recoverAdmin(confirm=%q) err = %v, want RECOVER_ADMIN_CONFIRM=yes error", confirm, err)
		}
	}
	if _, err := recoverAdmin(ctx, "", "yes", orgStore); err == nil {
		t.Fatal("recoverAdmin(empty email) succeeded, want error")
	}

	// 2. Recovery reactivates user, grants admin role, keeps password hash unchanged, writes system audit event.
	res1, err := recoverAdmin(ctx, userEmail, "yes", orgStore)
	if err != nil {
		t.Fatalf("recoverAdmin(first): %v", err)
	}
	if !res1.Reactivated || !res1.AdminRoleAdded || res1.AlreadyRecovered {
		t.Fatalf("unexpected first recover result: %+v", res1)
	}

	afterCreds, err := authStore.GetAuthUserByEmail(ctx, userEmail)
	if err != nil {
		t.Fatalf("GetAuthUserByEmail(after): %v", err)
	}
	if !afterCreds.IsActive {
		t.Fatal("expected user reactivated")
	}
	if afterCreds.PasswordHash != origCreds.PasswordHash {
		t.Fatal("recoverAdmin modified password_hash (must never set/reset password)")
	}
	prof, err := authStore.GetAuthenticatedProfile(ctx, u.ID)
	if err != nil {
		t.Fatalf("GetAuthenticatedProfile: %v", err)
	}
	if !slices.Contains(prof.Roles, "admin") {
		t.Fatalf("expected admin role granted, got %v", prof.Roles)
	}

	var actorKind string
	if err := pool.QueryRow(ctx,
		`SELECT actor_kind FROM audit_events WHERE event_type = 'admin.recovered' AND entity_id = $1::uuid LIMIT 1`,
		u.ID,
	).Scan(&actorKind); err != nil {
		t.Fatalf("query admin.recovered audit row: %v", err)
	}
	if actorKind != "system" {
		t.Fatalf("audit actor_kind = %q, want system", actorKind)
	}

	// 3. Second run is idempotent.
	res2, err := recoverAdmin(ctx, userEmail, "yes", orgStore)
	if err != nil {
		t.Fatalf("recoverAdmin(second): %v", err)
	}
	if res2.Reactivated || res2.AdminRoleAdded || !res2.AlreadyRecovered {
		t.Fatalf("unexpected second recover result: %+v", res2)
	}

	// 4. An admin locked by 10 failed logins can log in immediately after recovery.
	keyHash := auth.HashThrottleKey(auth.ThrottleScopeLoginEmail, userEmail)
	pol := auth.DefaultThrottlePolicy()
	now := time.Now().UTC()
	for i := 1; i <= pol.MaxFailures; i++ {
		if _, _, err := authStore.RecordThrottleFailure(ctx, auth.ThrottleScopeLoginEmail, keyHash, now, pol); err != nil {
			t.Fatalf("RecordThrottleFailure(%d): %v", i, err)
		}
	}
	locked, _, err := authStore.IsThrottled(ctx, auth.ThrottleScopeLoginEmail, keyHash, now)
	if err != nil || !locked {
		t.Fatalf("expected email locked after 10 failures: locked=%v err=%v", locked, err)
	}
	if _, err := recoverAdmin(ctx, userEmail, "yes", orgStore); err != nil {
		t.Fatalf("recoverAdmin(unlock): %v", err)
	}
	lockedAfter, _, err := authStore.IsThrottled(ctx, auth.ThrottleScopeLoginEmail, keyHash, now)
	if err != nil || lockedAfter {
		t.Fatalf("expected login_email throttle cleared after recovery: locked=%v err=%v", lockedAfter, err)
	}
}

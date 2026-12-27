package main

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store"
	"github.com/spiderb59/ringi/internal/testgen"
)

func TestBuildTestdataRegistry_GatedByTestdataEnabled(t *testing.T) {
	t.Parallel()

	offReg := buildTestdataRegistry(config.Config{TestdataEnabled: false}, nil, nil)
	if codes := offReg.Codes(); len(codes) != 0 {
		t.Fatalf("expected empty registry when TESTDATA_ENABLED=off, got %v", codes)
	}

	onReg := buildTestdataRegistry(config.Config{TestdataEnabled: true}, nil, nil)
	codes := onReg.Codes()
	if len(codes) != 1 || codes[0] != QAAccountsPattern {
		t.Fatalf("expected [%s] when TESTDATA_ENABLED=on, got %v", QAAccountsPattern, codes)
	}
}

func TestQAAccountsJourney_SeedsIdempotentlyAndVerifiesPasswords(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping postgres testdata journey test in -short mode")
	}
	t.Parallel()

	ctx := t.Context()
	pgCtr, err := tcpostgres.Run(ctx,
		"postgres:17-alpine",
		tcpostgres.WithDatabase("ringi_qa_seed_test"),
		tcpostgres.WithUsername("ringi"),
		tcpostgres.WithPassword("ringi"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		t.Fatalf("start postgres testcontainer: %v", err)
	}
	t.Cleanup(func() {
		_ = pgCtr.Terminate(ctx)
	})

	dsn, err := pgCtr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("get connection string: %v", err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pgxpool.New: %v", err)
	}
	defer pool.Close()

	if err := store.MigrateUp(ctx, pool); err != nil {
		t.Fatalf("MigrateUp: %v", err)
	}

	st := store.New(pool, "0.2.0-qa-test")
	orgStore := store.NewOrgStore(st)
	if err := orgStore.SeedRBAC(ctx); err != nil {
		t.Fatalf("SeedRBAC: %v", err)
	}
	authStore := store.NewAuthStore(st, time.Now)
	orgSvc := org.NewService(org.PasswordHasherFunc(auth.HashPassword), orgStore, orgStore)

	reg := buildTestdataRegistry(config.Config{TestdataEnabled: true}, orgStore, orgSvc)
	eng := testgen.NewEngine(reg, time.Now)
	coord := store.NewTestdataCoordinator(st, eng)

	runOnce := func() {
		t.Helper()
		out, err := coord.EnqueueGenerate(ctx, testgen.GenerateTestdataInput{
			Pattern: QAAccountsPattern,
			Count:   1,
			Seed:    42,
		})
		if err != nil {
			t.Fatalf("EnqueueGenerate: %v", err)
		}
		processed, err := coord.ProcessNext(ctx)
		if err != nil || !processed {
			t.Fatalf("ProcessNext: processed=%v err=%v", processed, err)
		}
		job, err := coord.GetJob(ctx, out.JobID)
		if err != nil {
			t.Fatalf("GetJob(%s): %v", out.JobID, err)
		}
		if job.Status != "completed" {
			t.Fatalf("job status = %q (err=%v), want completed", job.Status, job.Error)
		}
	}

	// Run 1: creates QA dept + admin@qa.local + applicant@qa.local.
	runOnce()

	depts, err := orgStore.ListAdminDepartments(ctx)
	if err != nil {
		t.Fatalf("ListAdminDepartments: %v", err)
	}
	if len(depts) != 1 || depts[0].Code != qaDeptCode {
		t.Fatalf("expected 1 QA department, got %+v", depts)
	}

	users, err := orgStore.ListAdminUsers(ctx, store.UserFilter{})
	if err != nil {
		t.Fatalf("ListAdminUsers: %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("expected 2 QA users, got %d (%+v)", len(users), users)
	}

	for _, tc := range []struct {
		email    string
		wantRole string
		wantPerm org.Permission
	}{
		{email: qaAdminEmail, wantRole: "admin", wantPerm: org.PermDepartmentsManage},
		{email: qaApplicantEmail, wantRole: "applicant", wantPerm: org.PermRequestsCreate},
	} {
		rec, err := authStore.GetAuthUserByEmail(ctx, tc.email)
		if err != nil {
			t.Fatalf("GetAuthUserByEmail(%s): %v", tc.email, err)
		}
		ok, err := auth.VerifyPassword(qaSeedPassword, rec.PasswordHash)
		if err != nil || !ok {
			t.Fatalf("VerifyPassword(%s) = %v, %v; want true, nil", tc.email, ok, err)
		}
		prof, err := authStore.GetAuthenticatedProfile(ctx, rec.ID)
		if err != nil {
			t.Fatalf("GetAuthenticatedProfile(%s): %v", tc.email, err)
		}
		foundRole := false
		for _, r := range prof.Roles {
			if r == tc.wantRole {
				foundRole = true
			}
		}
		if !foundRole {
			t.Fatalf("user %s roles = %v, want %s", tc.email, prof.Roles, tc.wantRole)
		}
		foundPerm := false
		for _, p := range prof.Permissions {
			if p == tc.wantPerm {
				foundPerm = true
			}
		}
		if !foundPerm {
			t.Fatalf("user %s permissions = %v, want %s", tc.email, prof.Permissions, tc.wantPerm)
		}
	}

	// Run 2: idempotent no-op (counts unchanged).
	runOnce()

	deptsAfter, err := orgStore.ListAdminDepartments(ctx)
	if err != nil {
		t.Fatalf("ListAdminDepartments(after): %v", err)
	}
	usersAfter, err := orgStore.ListAdminUsers(ctx, store.UserFilter{})
	if err != nil {
		t.Fatalf("ListAdminUsers(after): %v", err)
	}
	if len(deptsAfter) != 1 || len(usersAfter) != 2 {
		t.Fatalf("second run was not idempotent: depts=%d users=%d", len(deptsAfter), len(usersAfter))
	}
}

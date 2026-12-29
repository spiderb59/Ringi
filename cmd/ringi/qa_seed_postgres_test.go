package main

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/catalog"
	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store"
	"github.com/spiderb59/ringi/internal/testgen"
	"github.com/spiderb59/ringi/internal/workflow"
)

func TestBuildTestdataRegistry_GatedByTestdataEnabledAndBlockedInProduction(t *testing.T) {
	t.Parallel()

	offReg := buildTestdataRegistry(config.Config{AppEnv: "qa", TestdataEnabled: false}, nil, nil, nil, nil, nil)
	if codes := offReg.Codes(); len(codes) != 0 {
		t.Fatalf("expected empty registry when TESTDATA_ENABLED=off, got %v", codes)
	}

	prodReg := buildTestdataRegistry(config.Config{AppEnv: "production", TestdataEnabled: true}, nil, nil, nil, nil, nil)
	if codes := prodReg.Codes(); len(codes) != 0 {
		t.Fatalf("expected empty registry when APP_ENV=production even with TestdataEnabled=true, got %v", codes)
	}

	qaOnlyReg := buildTestdataRegistry(config.Config{AppEnv: "qa", TestdataEnabled: true}, nil, nil, nil, nil, nil)
	if diff := cmp.Diff([]string{QAAccountsPattern}, qaOnlyReg.Codes()); diff != "" {
		t.Fatalf("nil-adapter Codes() mismatch (-want +got):\n%s", diff)
	}
}

func TestRunGenerateTestDataCLI_StrictlyBlockedInProduction(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{
		{"--preset=demo"},
		{"--preset", "demo"},
		{"--all"},
		{"P1"},
	} {
		err := runGenerateTestDataCLI(config.Config{
			AppEnv:          "production",
			TestdataEnabled: true,
		}, args)
		if !errors.Is(err, testgen.ErrForbiddenInProduction) {
			t.Fatalf("runGenerateTestDataCLI(production, %v) = %v, want ErrForbiddenInProduction", args, err)
		}
	}

	errDisabled := runGenerateTestDataCLI(config.Config{
		AppEnv:          "development",
		TestdataEnabled: false,
	}, []string{"--preset=demo"})
	if !errors.Is(errDisabled, testgen.ErrTestdataDisabled) {
		t.Fatalf("runGenerateTestDataCLI(development, disabled) = %v, want ErrTestdataDisabled", errDisabled)
	}

	errUnknownPreset := runGenerateTestDataCLI(config.Config{
		AppEnv:          "qa",
		TestdataEnabled: true,
	}, []string{"--preset=unknown"})
	var valErr *testgen.ValidationError
	if !errors.As(errUnknownPreset, &valErr) || valErr.Field != "preset" {
		t.Fatalf("runGenerateTestDataCLI(unknown preset) = %v, want *testgen.ValidationError{Field:\"preset\"}", errUnknownPreset)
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
	catalogStore := store.NewCatalogStore(pool)
	catalogSvc, err := catalog.NewService(catalogStore, uuid.NewString)
	if err != nil {
		t.Fatalf("catalog.NewService: %v", err)
	}
	workflowStore := store.NewWorkflowStore(pool, catalogStore)
	notifyStore := store.NewNotifyStore(pool)

	reg := buildTestdataRegistry(config.Config{AppEnv: "qa", TestdataEnabled: true}, orgStore, orgSvc, catalogSvc, workflowStore, notifyStore)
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

func TestDemoPreset_SeedsAll10PersonasP1ToP10IdempotentlyAndCleansBatch(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping postgres demo preset test in -short mode")
	}
	t.Parallel()

	ctx := t.Context()
	pgCtr, err := tcpostgres.Run(ctx,
		"postgres:17-alpine",
		tcpostgres.WithDatabase("ringi_demo_preset_test"),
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

	st := store.New(pool, "0.9.0-demo-test")
	orgStore := store.NewOrgStore(st)
	if err := orgStore.SeedRBAC(ctx); err != nil {
		t.Fatalf("SeedRBAC: %v", err)
	}
	orgSvc := org.NewService(org.PasswordHasherFunc(auth.HashPassword), orgStore, orgStore)
	catalogStore := store.NewCatalogStore(pool)
	catalogSvc, err := catalog.NewService(catalogStore, uuid.NewString)
	if err != nil {
		t.Fatalf("catalog.NewService: %v", err)
	}
	workflowStore := store.NewWorkflowStore(pool, catalogStore)
	notifyStore := store.NewNotifyStore(pool)
	opsAuditStore := store.NewOpsAuditStore(pool, notifyStore)

	reg := buildTestdataRegistry(config.Config{AppEnv: "qa", TestdataEnabled: true}, orgStore, orgSvc, catalogSvc, workflowStore, notifyStore)
	wantCodes := []string{"qa-accounts", "demo", "P1", "P2", "P3", "P4", "P5", "P6", "P7", "P8", "P9", "P10"}
	if diff := cmp.Diff(wantCodes, reg.Codes()); diff != "" {
		t.Fatalf("registry Codes() mismatch (-want +got):\n%s", diff)
	}

	eng := testgen.NewEngine(reg, time.Now)
	coord := store.NewTestdataCoordinator(st, eng)

	runDemo := func() string {
		t.Helper()
		out, err := coord.EnqueueGenerate(ctx, testgen.GenerateTestdataInput{
			Pattern: string(testgen.PatternDemo),
			Count:   1,
			Seed:    2026,
		})
		if err != nil {
			t.Fatalf("EnqueueGenerate(demo): %v", err)
		}
		processed, err := coord.ProcessNext(ctx)
		if err != nil || !processed {
			t.Fatalf("ProcessNext(demo): processed=%v err=%v", processed, err)
		}
		job, err := coord.GetJob(ctx, out.JobID)
		if err != nil {
			t.Fatalf("GetJob(%s): %v", out.JobID, err)
		}
		if job.Status != "completed" {
			errMsg := ""
			if job.Error != nil {
				errMsg = *job.Error
			}
			t.Fatalf("demo job status = %q (err=%s), want completed", job.Status, errMsg)
		}
		return out.BatchID
	}

	// 1. First execution populates QA + 5 corporate departments, 16 users (2 QA + 14 corporate roster covering all 10 personas),
	// 4 request types, active proxy delegation, stale step reminder, and all P1-P10 requests.
	batch1ID := runDemo()

	depts, err := orgStore.ListAdminDepartments(ctx)
	if err != nil {
		t.Fatalf("ListAdminDepartments: %v", err)
	}
	if len(depts) != 6 {
		t.Fatalf("departments count = %d, want 6 (QA + PROD/SALES/CS/FIN/AUDIT)", len(depts))
	}
	var prodDept *org.AdminDepartment
	for i := range depts {
		if depts[i].Code == string(testgen.DeptCodeProduct) {
			prodDept = &depts[i]
		}
	}
	if prodDept == nil || len(prodDept.DepartmentHeads) < 2 {
		t.Fatalf("PROD department must have >= 2 active Department Heads, got %+v", prodDept)
	}

	users, err := orgStore.ListAdminUsers(ctx, store.UserFilter{})
	if err != nil {
		t.Fatalf("ListAdminUsers: %v", err)
	}
	wantUsers := 2 + len(testgen.DemoPersonas())
	if len(users) != wantUsers {
		t.Fatalf("users count = %d, want %d", len(users), wantUsers)
	}
	userIDByEmail := make(map[string]string, len(users))
	for _, u := range users {
		userIDByEmail[u.Email] = u.ID
	}

	// Verify auditor sees all 10 P1..P10 submitted requests in their expected target states.
	auditorActor := workflow.Actor{
		UserID:      userIDByEmail["kenji.fujimoto@ringi.local"],
		Permissions: []string{workflow.PermRequestsReadAllSubmitted},
	}
	wantStatusByTitle := map[string]workflow.RequestStatus{
		"[DEMO-P1] 大阪顧客訪問 新幹線・宿泊費精算":       workflow.StatusInReview,
		"[DEMO-P2] 営業支援CRM年間ライセンス契約":       workflow.StatusInReview,
		"[DEMO-P3] 検証環境クラウドGPUインスタンス調達":    workflow.StatusApproved,
		"[DEMO-P4] 懇親会飲食費精算（事前承認なし）":       workflow.StatusRejected,
		"[DEMO-P5] 展示会ブース設営業務委託":           workflow.StatusReturned,
		"[DEMO-P6] 法人向け提案資料デザイン外注":         workflow.StatusInReview,
		"[DEMO-P7] 夏季有給休暇申請（日程変更前）":        workflow.StatusWithdrawn,
		"[DEMO-P8] 名古屋支社出張交通費精算（代理承認）":     workflow.StatusInReview,
		"[DEMO-P9] カスタマーサポートシフト調整休暇申請（滞留）": workflow.StatusInReview,
		"[DEMO-P10] 四半期顧客セミナー会場費（10万円閾値）":  workflow.StatusInReview,
	}
	for title, wantStatus := range wantStatusByTitle {
		reqID, found, fErr := workflowStore.FindRequestIDByTitle(ctx, title)
		if fErr != nil || !found {
			t.Fatalf("FindRequestIDByTitle(%q): found=%v err=%v", title, found, fErr)
		}
		detail, dErr := workflowStore.GetDetail(ctx, auditorActor, reqID)
		if dErr != nil {
			t.Fatalf("auditor GetDetail(%q): %v", title, dErr)
		}
		if detail.Status != wantStatus {
			t.Fatalf("%q status = %s, want %s", title, detail.Status, wantStatus)
		}
		if title == "[DEMO-P6] 法人向け提案資料デザイン外注" && detail.Cycle != 2 {
			t.Fatalf("P6 cycle = %d, want 2 (Q1=B direct-resume)", detail.Cycle)
		}
		if title == "[DEMO-P10] 四半期顧客セミナー会場費（10万円閾値）" && len(detail.Steps) != 3 {
			t.Fatalf("P10 step count = %d, want 3 (>= 100,000 JPY threshold includes Sales Department Head)", len(detail.Steps))
		}
	}

	// Verify navbar unread notifications exist on Daichi Mori (delegation) and Mei Yoshida (stale reminder),
	// and Ops Dashboard sees stale_steps >= 1 and departments_missing_leaders >= 2.
	moriUnread, err := notifyStore.UnreadCount(ctx, userIDByEmail["daichi.mori@ringi.local"])
	if err != nil || moriUnread < 1 {
		t.Fatalf("Daichi Mori unread notifications = %d (err=%v), want >= 1", moriUnread, err)
	}
	yoshidaUnread, err := notifyStore.UnreadCount(ctx, userIDByEmail["mei.yoshida@ringi.local"])
	if err != nil || yoshidaUnread < 1 {
		t.Fatalf("Mei Yoshida unread notifications = %d (err=%v), want >= 1", yoshidaUnread, err)
	}
	opsSummary, err := opsAuditStore.GetOpsSummary(ctx)
	if err != nil {
		t.Fatalf("opsAuditStore.GetSummary: %v", err)
	}
	if opsSummary.StaleSteps < 1 || opsSummary.DepartmentsMissingLeaders < 2 || opsSummary.InReviewRequests < 5 {
		t.Fatalf("unexpected ops summary after demo seed: %+v", opsSummary)
	}

	// 2. Second execution is 100% idempotent (zero duplicate departments, users, or requests).
	batch2ID := runDemo()
	usersAfter, err := orgStore.ListAdminUsers(ctx, store.UserFilter{})
	if err != nil || len(usersAfter) != wantUsers {
		t.Fatalf("users after second run = %d (err=%v), want %d", len(usersAfter), err, wantUsers)
	}
	var totalReqs int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM requests`).Scan(&totalReqs); err != nil {
		t.Fatalf("count requests: %v", err)
	}
	if totalReqs != 10 {
		t.Fatalf("requests count after second run = %d, want 10", totalReqs)
	}

	// 3. Batch cleanup deletes recorded entities children-first with zero FK constraint errors.
	if _, err := coord.DeleteBatch(ctx, batch2ID, ""); err != nil {
		t.Fatalf("DeleteBatch(batch2): %v", err)
	}
	deleted, err := coord.DeleteBatch(ctx, batch1ID, "")
	if err != nil {
		t.Fatalf("DeleteBatch(batch1): %v", err)
	}
	if deleted == 0 {
		t.Fatal("expected DeleteBatch(batch1) to remove recorded demo rows, got 0")
	}
}

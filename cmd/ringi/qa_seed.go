package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/spiderb59/ringi/internal/catalog"
	"github.com/spiderb59/ringi/internal/config"
	"github.com/spiderb59/ringi/internal/locale"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store"
	"github.com/spiderb59/ringi/internal/testgen"
)

const (
	// QAAccountsPattern is the testdata pattern code that seeds isolated QA login accounts.
	QAAccountsPattern = "qa-accounts"

	// QA-only department and accounts for the isolated ringi-qa stack (never used in production).
	qaDeptCode       = "QA"
	qaDeptNameJA     = "QA部門"
	qaDeptNameEN     = "QA"
	qaAdminEmail     = "admin@qa.local"
	qaApplicantEmail = "applicant@qa.local"
	// QA-only password satisfying Ringi's 12+ character password policy (for isolated QA stack only).
	qaSeedPassword = "RingiQA-Local-2026!" //nolint:gosec // G101: documented QA-only seed password (gated by TESTDATA_ENABLED=on).
)

// buildTestdataRegistry constructs the unified test-data and demo journey registry.
// Journeys are registered ONLY when cfg.TestdataEnabled is true (TESTDATA_ENABLED=on) and never in production.
// Both `serve` (which executes queued jobs) and `app:generate-test-data` (which enqueues/runs them)
// call this single helper so their pattern sets (`qa-accounts`, `demo`, `P1`..`P10`) never drift.
func buildTestdataRegistry(
	cfg config.Config,
	orgStore *store.OrgStore,
	orgSvc *org.Service,
	catalogSvc *catalog.Service,
	workflowStore *store.WorkflowStore,
	notifyStore *store.NotifyStore,
) *testgen.Registry {
	reg := testgen.NewRegistry()
	if !cfg.TestdataEnabled || strings.EqualFold(strings.TrimSpace(cfg.AppEnv), "production") {
		return reg
	}
	qaFn := func(ctx context.Context, jctx testgen.JourneyContext) error {
		return runQAAccountsJourney(ctx, jctx, orgStore, orgSvc)
	}
	adapter := newDemoEnvAdapter(orgStore, orgSvc, catalogSvc, workflowStore, notifyStore)
	if adapter == nil {
		reg.Register(testgen.Journey{
			Code: QAAccountsPattern,
			Name: "QA admin and applicant accounts",
			Run:  qaFn,
		})
		return reg
	}
	testgen.RegisterDemoAndLifecycleJourneys(reg, adapter, qaFn)
	return reg
}

func runQAAccountsJourney(
	ctx context.Context,
	jctx testgen.JourneyContext,
	orgStore *store.OrgStore,
	orgSvc *org.Service,
) error {
	// 1. Ensure QA department exists (idempotent by code).
	depts, err := orgStore.ListAdminDepartments(ctx)
	if err != nil {
		return fmt.Errorf("list departments: %w", err)
	}
	var deptID string
	for _, d := range depts {
		if strings.EqualFold(d.Code, qaDeptCode) {
			deptID = d.ID
			break
		}
	}
	if deptID == "" {
		created, err := orgStore.CreateDepartment(ctx, store.CreateDepartmentInput{
			Code:     qaDeptCode,
			NameJA:   qaDeptNameJA,
			NameEN:   qaDeptNameEN,
			IsActive: true,
		})
		if err != nil {
			return fmt.Errorf("create QA department: %w", err)
		}
		deptID = created.ID
		if err := jctx.Record(ctx, "department", deptID); err != nil {
			return fmt.Errorf("record QA department: %w", err)
		}
	}

	// 2. Resolve built-in role IDs seeded by SeedRBAC (never mutate SeedRBAC here).
	roles, err := orgStore.ListRoles(ctx)
	if err != nil {
		return fmt.Errorf("list roles: %w", err)
	}
	roleIDs := make(map[string]string, len(roles))
	for _, r := range roles {
		roleIDs[r.Code] = r.ID
	}
	adminRoleID, ok := roleIDs[org.RoleCodeAdmin]
	if !ok {
		return fmt.Errorf("built-in role %q not found (run migrate / SeedRBAC first)", org.RoleCodeAdmin)
	}
	applicantRoleID, ok := roleIDs["applicant"]
	if !ok {
		return fmt.Errorf("built-in role %q not found (run migrate / SeedRBAC first)", "applicant")
	}

	// 3. Provision admin@qa.local and applicant@qa.local through real org.Service.ProvisionUser.
	accounts := []struct {
		email  string
		nameJA string
		nameEN string
		tier   org.Tier
		roleID string
	}{
		{
			email:  qaAdminEmail,
			nameJA: "QA 管理者",
			nameEN: "QA Admin",
			tier:   org.TierDepartmentHead,
			roleID: adminRoleID,
		},
		{
			email:  qaApplicantEmail,
			nameJA: "QA 申請者",
			nameEN: "QA Applicant",
			tier:   org.TierEmployee,
			roleID: applicantRoleID,
		},
	}

	existingUsers, err := orgStore.ListAdminUsers(ctx, store.UserFilter{DepartmentID: &deptID})
	if err != nil {
		return fmt.Errorf("list QA users: %w", err)
	}
	existingByEmail := make(map[string]struct{}, len(existingUsers))
	for _, u := range existingUsers {
		existingByEmail[strings.ToLower(u.Email)] = struct{}{}
	}

	for _, acct := range accounts {
		if _, exists := existingByEmail[strings.ToLower(acct.email)]; exists {
			continue
		}
		created, err := orgSvc.ProvisionUser(ctx, org.ProvisionUserInput{
			Email:         acct.email,
			Password:      qaSeedPassword,
			DisplayNameJA: acct.nameJA,
			DisplayNameEN: acct.nameEN,
			DepartmentID:  deptID,
			Tier:          acct.tier,
			Locale:        string(locale.Default),
			RoleIDs:       []string{acct.roleID},
		})
		if err != nil {
			return fmt.Errorf("provision QA user %s: %w", acct.email, err)
		}
		if err := jctx.Record(ctx, "user", created.ID); err != nil {
			return fmt.Errorf("record QA user %s: %w", acct.email, err)
		}
	}
	return nil
}

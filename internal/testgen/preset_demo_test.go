package testgen_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/testgen"
)

func TestValidatePresetExecution_FailClosedInProductionAndInvalidInputs(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name            string
		appEnv          string
		testdataEnabled bool
		preset          string
		wantPattern     string
		wantErrIs       error
		wantValField    string
	}{
		{
			name:            "production blocks demo preset even if testdataEnabled is true",
			appEnv:          "production",
			testdataEnabled: true,
			preset:          string(testgen.PresetDemo),
			wantErrIs:       testgen.ErrForbiddenInProduction,
		},
		{
			name:            "production case-insensitive blocks empty preset too",
			appEnv:          "PRODUCTION",
			testdataEnabled: true,
			preset:          "",
			wantErrIs:       testgen.ErrForbiddenInProduction,
		},
		{
			name:            "development with testdata off blocks preset",
			appEnv:          "development",
			testdataEnabled: false,
			preset:          string(testgen.PresetDemo),
			wantErrIs:       testgen.ErrTestdataDisabled,
		},
		{
			name:            "qa with testdata off blocks preset",
			appEnv:          "qa",
			testdataEnabled: false,
			preset:          string(testgen.PresetDemo),
			wantErrIs:       testgen.ErrTestdataDisabled,
		},
		{
			name:            "unknown preset fails closed with ValidationError",
			appEnv:          "qa",
			testdataEnabled: true,
			preset:          "production-dump",
			wantValField:    "preset",
		},
		{
			name:            "demo preset allowed in development when testdata enabled",
			appEnv:          "development",
			testdataEnabled: true,
			preset:          "demo",
			wantPattern:     string(testgen.PatternDemo),
		},
		{
			name:            "demo preset allowed in qa when testdata enabled",
			appEnv:          "qa",
			testdataEnabled: true,
			preset:          "demo",
			wantPattern:     string(testgen.PatternDemo),
		},
		{
			name:            "empty preset returns empty pattern when allowed",
			appEnv:          "qa",
			testdataEnabled: true,
			preset:          "",
			wantPattern:     "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := testgen.ValidatePresetExecution(tc.appEnv, tc.testdataEnabled, tc.preset)
			if tc.wantErrIs != nil {
				if !errors.Is(err, tc.wantErrIs) {
					t.Fatalf("error = %v, want errors.Is(%v)", err, tc.wantErrIs)
				}
				return
			}
			if tc.wantValField != "" {
				var valErr *testgen.ValidationError
				if !errors.As(err, &valErr) || valErr.Field != tc.wantValField {
					t.Fatalf("error = %v, want *ValidationError{Field:%q}", err, tc.wantValField)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.wantPattern {
				t.Fatalf("pattern = %q, want %q", got, tc.wantPattern)
			}
		})
	}
}

func TestDemoCatalogSpecs_CoverAll5Departments10PersonasAndP1ToP10(t *testing.T) {
	t.Parallel()

	depts := testgen.DemoDepartments()
	var deptCodes []testgen.DemoDeptCode
	for _, d := range depts {
		deptCodes = append(deptCodes, d.Code)
	}
	wantDepts := []testgen.DemoDeptCode{
		testgen.DeptCodeProduct,
		testgen.DeptCodeSales,
		testgen.DeptCodeCustomerService,
		testgen.DeptCodeFinance,
		testgen.DeptCodeInternalAudit,
	}
	if diff := cmp.Diff(wantDepts, deptCodes); diff != "" {
		t.Fatalf("DemoDepartments() codes mismatch (-want +got):\n%s", diff)
	}

	personas := testgen.DemoPersonas()
	if len(personas) < 10 {
		t.Fatalf("expected >= 10 personas for US-23, got %d", len(personas))
	}

	prodHeads := 0
	financeApprovers := 0
	auditors := 0
	seenPersonaKeys := make(map[string]bool)
	for _, p := range personas {
		if seenPersonaKeys[p.Email] {
			t.Fatalf("duplicate persona email %q", p.Email)
		}
		seenPersonaKeys[p.Email] = true
		if p.DeptCode == testgen.DeptCodeProduct && p.Tier == org.TierDepartmentHead {
			prodHeads++
		}
		if p.IsFinanceApprover {
			financeApprovers++
		}
		if slices.Contains(p.Roles, testgen.RoleCodeAuditor) {
			auditors++
			if len(p.Roles) != 1 {
				t.Fatalf("auditor %s must hold strictly read-only auditor role, got %v", p.Email, p.Roles)
			}
		}
	}
	if prodHeads < 2 {
		t.Fatalf("Product department must have >= 2 Department Heads per personas.md P4, got %d", prodHeads)
	}
	if financeApprovers < 1 {
		t.Fatalf("expected >= 1 finance_approver persona, got %d", financeApprovers)
	}
	if auditors != 1 {
		t.Fatalf("expected 1 read-only internal auditor persona, got %d", auditors)
	}

	journeys := testgen.DefaultLifecycleJourneys()
	var gotCodes []string
	for _, j := range journeys {
		gotCodes = append(gotCodes, j.Code)
	}
	wantCodes := []string{"P1", "P2", "P3", "P4", "P5", "P6", "P7", "P8", "P9", "P10"}
	if diff := cmp.Diff(wantCodes, gotCodes); diff != "" {
		t.Fatalf("DefaultLifecycleJourneys() codes mismatch (-want +got):\n%s", diff)
	}
}

type fakeDemoEnv struct {
	depts        map[testgen.DemoDeptCode]string
	leadersSet   map[testgen.DemoDeptCode][2]string
	users        map[string]string
	reqTypes     map[testgen.DemoReqTypeCode]string
	delegations  map[string]string
	requests     map[string]string
	submittedAt  map[string]time.Time
	sweptCutoffs []time.Time
	qaRuns       int
}

func newFakeDemoEnv() *fakeDemoEnv {
	return &fakeDemoEnv{
		depts:       make(map[testgen.DemoDeptCode]string),
		leadersSet:  make(map[testgen.DemoDeptCode][2]string),
		users:       make(map[string]string),
		reqTypes:    make(map[testgen.DemoReqTypeCode]string),
		delegations: make(map[string]string),
		requests:    make(map[string]string),
		submittedAt: make(map[string]time.Time),
	}
}

func (f *fakeDemoEnv) EnsureDepartment(_ context.Context, spec testgen.DemoDeptSpec) (string, bool, error) {
	if id, ok := f.depts[spec.Code]; ok {
		return id, false, nil
	}
	id := "dept-" + string(spec.Code)
	f.depts[spec.Code] = id
	return id, true, nil
}

func (f *fakeDemoEnv) SetDepartmentLeaders(_ context.Context, deptID string, chiefID, headID *string) error {
	for code, id := range f.depts {
		if id == deptID {
			var c, h string
			if chiefID != nil {
				c = *chiefID
			}
			if headID != nil {
				h = *headID
			}
			f.leadersSet[code] = [2]string{c, h}
		}
	}
	return nil
}

func (f *fakeDemoEnv) EnsurePersonaUser(_ context.Context, spec testgen.DemoPersonaSpec, _, _ string) (string, bool, error) {
	if id, ok := f.users[spec.Email]; ok {
		return id, false, nil
	}
	id := "user-" + spec.Key
	f.users[spec.Email] = id
	return id, true, nil
}

func (f *fakeDemoEnv) EnsureRequestType(_ context.Context, spec testgen.DemoReqTypeSpec) (string, bool, error) {
	if id, ok := f.reqTypes[spec.Code]; ok {
		return id, false, nil
	}
	id := "rt-" + string(spec.Code)
	f.reqTypes[spec.Code] = id
	return id, true, nil
}

func (f *fakeDemoEnv) EnsureDelegation(_ context.Context, principalID, delegateID string, _, _ time.Time, _ string) (string, bool, error) {
	key := principalID + "->" + delegateID
	if id, ok := f.delegations[key]; ok {
		return id, false, nil
	}
	id := "del-" + key
	f.delegations[key] = id
	return id, true, nil
}

func (f *fakeDemoEnv) FindRequestByTitle(_ context.Context, title string) (string, bool, error) {
	id, ok := f.requests[title]
	return id, ok, nil
}

func (f *fakeDemoEnv) ExecuteScenarioRequest(_ context.Context, req testgen.DemoScenarioRequest, asOf time.Time) (string, error) {
	id := "req-" + req.Code
	f.requests[req.Title] = id
	f.submittedAt[req.Code] = asOf
	return id, nil
}

func (f *fakeDemoEnv) SweepStaleReminders(_ context.Context, cutoff, _ time.Time) (int, error) {
	f.sweptCutoffs = append(f.sweptCutoffs, cutoff)
	return 1, nil
}

func TestDemoSeeder_IdempotentAndBackdatesStaleStepP9ViaClock(t *testing.T) {
	t.Parallel()

	fixedNow := time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	env := newFakeDemoEnv()
	reg := testgen.NewRegistry()
	testgen.RegisterDemoAndLifecycleJourneys(reg, env, func(context.Context, testgen.JourneyContext) error {
		env.qaRuns++
		return nil
	})

	eng := testgen.NewEngine(reg, func() time.Time { return fixedNow })

	// Run 1: seeds QA accounts, 5 departments, 12 users, 4 request types, 1 active delegation, and P1..P10 requests.
	var run1Ledger []testgen.RecordedEntity
	res1, err := eng.Execute(context.Background(), testgen.RunRequest{
		BatchID: "batch-1",
		Pattern: string(testgen.PatternDemo),
		Count:   1,
		Seed:    2026,
	}, func(_ context.Context, rec testgen.RecordedEntity) error {
		run1Ledger = append(run1Ledger, rec)
		return nil
	})
	if err != nil {
		t.Fatalf("Execute(demo) run 1 failed: %v", err)
	}
	if env.qaRuns != 1 {
		t.Fatalf("qaRuns = %d, want 1", env.qaRuns)
	}
	if len(env.depts) != 5 || len(env.reqTypes) != 4 || len(env.requests) != 10 || len(env.delegations) != 1 {
		t.Fatalf("unexpected seeded counts: depts=%d reqTypes=%d requests=%d delegations=%d",
			len(env.depts), len(env.reqTypes), len(env.requests), len(env.delegations))
	}
	if res1.GeneratedRecords != len(run1Ledger) || len(run1Ledger) == 0 {
		t.Fatalf("expected non-empty ledger matching GeneratedRecords=%d, got %d", res1.GeneratedRecords, len(run1Ledger))
	}

	// Verify P9 was backdated by >= 96h via injected Clock and stale reminder sweep ran.
	p9Time, ok := env.submittedAt["P9"]
	if !ok {
		t.Fatal("expected P9 scenario to execute")
	}
	if fixedNow.Sub(p9Time) < 72*time.Hour {
		t.Fatalf("P9 submittedAt = %v, expected > 72h before %v", p9Time, fixedNow)
	}
	if len(env.sweptCutoffs) != 1 {
		t.Fatalf("expected 1 stale-step sweep during demo seed, got %d", len(env.sweptCutoffs))
	}

	// Run 2: idempotent re-run creates zero duplicate records.
	var run2Ledger []testgen.RecordedEntity
	res2, err := eng.Execute(context.Background(), testgen.RunRequest{
		BatchID: "batch-2",
		Pattern: string(testgen.PatternDemo),
		Count:   1,
		Seed:    2026,
	}, func(_ context.Context, rec testgen.RecordedEntity) error {
		run2Ledger = append(run2Ledger, rec)
		return nil
	})
	if err != nil {
		t.Fatalf("Execute(demo) run 2 failed: %v", err)
	}
	if res2.GeneratedRecords != 0 || len(run2Ledger) != 0 {
		t.Fatalf("expected idempotent second run to create 0 new records, got GeneratedRecords=%d ledger=%d",
			res2.GeneratedRecords, len(run2Ledger))
	}
}

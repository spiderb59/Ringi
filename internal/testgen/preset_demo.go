package testgen

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spiderb59/ringi/internal/catalog"
	"github.com/spiderb59/ringi/internal/locale"
	"github.com/spiderb59/ringi/internal/notify"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/reason"
	"github.com/spiderb59/ringi/internal/workflow"
)

// PresetName identifies a supported CLI `--preset=<name>` over the unified journey engine (ADR-020).
type PresetName string

// PresetDemo is the canonical multi-department US-23 demo seed preset.
const PresetDemo PresetName = "demo"

// PatternCode identifies a registered journey code in testgen.Registry.
type PatternCode string

// Registered journey pattern codes across QA accounts, US-23 demo preset, and P1-P10 scenarios.
const (
	PatternQAAccounts PatternCode = "qa-accounts"
	PatternDemo       PatternCode = "demo"
	PatternP1         PatternCode = "P1"
	PatternP2         PatternCode = "P2"
	PatternP3         PatternCode = "P3"
	PatternP4         PatternCode = "P4"
	PatternP5         PatternCode = "P5"
	PatternP6         PatternCode = "P6"
	PatternP7         PatternCode = "P7"
	PatternP8         PatternCode = "P8"
	PatternP9         PatternCode = "P9"
	PatternP10        PatternCode = "P10"
)

// DemoDeptCode identifies one of the 5 corporate departments in personas.md / US-23.
type DemoDeptCode string

// Canonical multi-department codes seeded by PresetDemo.
const (
	DeptCodeProduct         DemoDeptCode = "PROD"
	DeptCodeSales           DemoDeptCode = "SALES"
	DeptCodeCustomerService DemoDeptCode = "CS"
	DeptCodeFinance         DemoDeptCode = "FIN"
	DeptCodeInternalAudit   DemoDeptCode = "AUDIT"
)

// DemoRoleCode identifies one of the 5 built-in managed RBAC roles seeded by SeedRBAC.
type DemoRoleCode string

// Canonical RBAC role codes used across US-23 personas.
const (
	RoleCodeApplicant     DemoRoleCode = "applicant"
	RoleCodeApprover      DemoRoleCode = "approver"
	RoleCodeWorkflowAdmin DemoRoleCode = "workflow_admin"
	RoleCodeAuditor       DemoRoleCode = "auditor"
	RoleCodeAdmin         DemoRoleCode = org.RoleCodeAdmin
)

// DemoReqTypeCode identifies one of the 4 canonical request types in the demo catalog.
type DemoReqTypeCode string

// Canonical request-type catalog codes seeded by PresetDemo.
const (
	ReqTypeExpense  DemoReqTypeCode = "EXPENSE"
	ReqTypePurchase DemoReqTypeCode = "PURCHASE"
	ReqTypeLeave    DemoReqTypeCode = "LEAVE"
	ReqTypeGeneral  DemoReqTypeCode = "GENERAL"
)

// DemoAuthorityThresholdYen is the corporate authority threshold (>= ¥100,000) inserting the Department Head step.
const DemoAuthorityThresholdYen int64 = 100_000

// DemoStaleBackdateOffset is the backdated step age (96h > 72h threshold) applied to P9 via injected Clock.
const DemoStaleBackdateOffset = 96 * time.Hour

// Persona key constants linking reporting chains, primary department leaders, and P1-P10 scenarios without magic strings.
const (
	PersonaKeySatoSalesEmp      = "kenta_sato"
	PersonaKeyTakahashiSalesMgr = "misaki_takahashi"
	PersonaKeyYamamotoSalesHead = "seiichi_yamamoto"
	PersonaKeyMoriSalesProxyMgr = "daichi_mori"
	PersonaKeyTanakaProdHead1   = "ren_tanaka"
	PersonaKeyWatanabeProdHead2 = "yui_watanabe"
	PersonaKeyKobayashiSysAdmin = "takumi_kobayashi"
	PersonaKeySuzukiProdEmp     = "hiroto_suzuki"
	PersonaKeyShimizuCSHead     = "naoki_shimizu"
	PersonaKeyYoshidaCSMgr      = "mei_yoshida"
	PersonaKeyKatoCSEmp         = "sora_kato"
	PersonaKeyItoFinance        = "haruka_ito"
	PersonaKeyNakamuraWFAdmin   = "ayaka_nakamura"
	PersonaKeyFujimotoAuditor   = "kenji_fujimoto"
)

// Fail-closed sentinel errors enforcing production safety on demo/testdata seeding.
var (
	ErrForbiddenInProduction = errors.New("demo and test-data seeding is strictly forbidden when APP_ENV=production")
	ErrTestdataDisabled      = errors.New("TESTDATA_ENABLED must be 'on' to run test-data or demo seeding")
)

// ValidatePresetExecution enforces fail-closed environment and preset rules before opening any DB connection.
func ValidatePresetExecution(appEnv string, testdataEnabled bool, preset string) (string, error) {
	if strings.EqualFold(strings.TrimSpace(appEnv), "production") {
		return "", ErrForbiddenInProduction
	}
	if !testdataEnabled {
		return "", ErrTestdataDisabled
	}
	trimmed := strings.TrimSpace(preset)
	switch PresetName(trimmed) {
	case "":
		return "", nil
	case PresetDemo:
		return string(PatternDemo), nil
	default:
		return "", &ValidationError{
			Field:   "preset",
			Reason:  reason.InvalidChoice,
			Message: fmt.Sprintf("unknown preset %q (supported: %s)", trimmed, PresetDemo),
		}
	}
}

// DemoDeptSpec defines one corporate department and its optional primary leaders (by PersonaKey).
type DemoDeptSpec struct {
	Code                     DemoDeptCode
	NameJA                   string
	NameEN                   string
	PrimarySectionChiefKey   string
	PrimaryDepartmentHeadKey string
}

// DemoPersonaSpec defines one US-23 corporate persona user account.
type DemoPersonaSpec struct {
	Key               string
	Email             string
	DisplayNameJA     string
	DisplayNameEN     string
	DeptCode          DemoDeptCode
	Tier              org.Tier
	ReportsToKey      string
	IsFinanceApprover bool
	Locale            locale.Locale
	Roles             []DemoRoleCode
}

// DemoStepSpec defines one workflow approval step in a demo request type.
type DemoStepSpec struct {
	NameJA       string
	NameEN       string
	TargetRole   catalog.TargetRole
	MinAmountYen *int64
}

// DemoReqTypeSpec defines one request type and its data-driven approval chain.
type DemoReqTypeSpec struct {
	Code          DemoReqTypeCode
	NameJA        string
	NameEN        string
	DescriptionJA string
	DescriptionEN string
	AmountPolicy  catalog.AmountPolicy
	FieldDefs     []catalog.FieldDef
	Steps         []DemoStepSpec
}

// DemoDecisionStep describes one real workflow transition executed during a scenario.
type DemoDecisionStep struct {
	ActorKey string
	Decision workflow.StepStatus
	Comment  string
}

// DemoScenarioRequest defines the end-to-end real-service execution recipe for one P1-P10 pattern.
type DemoScenarioRequest struct {
	Code           string
	ApplicantKey   string
	ApplicantID    string
	ReqTypeCode    DemoReqTypeCode
	RequestTypeID  string
	Title          string
	AmountYen      *int64
	Details        string
	RevisedDetails string
	FieldValues    map[string]any
	WatcherKeys    []string
	WatcherIDs     []string
	InitialComment string
	Decisions      []DemoDecisionStep
	ActorIDByKey   map[string]string
	ResubmitAfter  bool
	WithdrawReason string
}

// DemoEnvironmentOps is the narrow consumer interface implemented by the real service/store wiring in cmd/ringi.
type DemoEnvironmentOps interface {
	EnsureDepartment(ctx context.Context, spec DemoDeptSpec) (deptID string, created bool, err error)
	SetDepartmentLeaders(ctx context.Context, deptID string, chiefID, headID *string) error
	EnsurePersonaUser(ctx context.Context, spec DemoPersonaSpec, deptID, reportsToID string) (userID string, created bool, err error)
	EnsureRequestType(ctx context.Context, spec DemoReqTypeSpec) (requestTypeID string, created bool, err error)
	EnsureDelegation(ctx context.Context, principalID, delegateID string, startsAt, endsAt time.Time, reasonText string) (delegationID string, created bool, err error)
	FindRequestByTitle(ctx context.Context, title string) (requestID string, found bool, err error)
	ExecuteScenarioRequest(ctx context.Context, req DemoScenarioRequest, asOf time.Time) (requestID string, err error)
	SweepStaleReminders(ctx context.Context, cutoff, now time.Time) (dispatched int, err error)
}

// DemoDepartments returns the 5 corporate departments from personas.md / US-23.
// FIN and AUDIT intentionally leave one leader slot unset so /admin surfaces realistic org-health alerts.
func DemoDepartments() []DemoDeptSpec {
	return []DemoDeptSpec{
		{
			Code:                     DeptCodeProduct,
			NameJA:                   "プロダクト部",
			NameEN:                   "Product Department",
			PrimarySectionChiefKey:   PersonaKeyKobayashiSysAdmin,
			PrimaryDepartmentHeadKey: PersonaKeyTanakaProdHead1,
		},
		{
			Code:                     DeptCodeSales,
			NameJA:                   "営業部",
			NameEN:                   "Sales Department",
			PrimarySectionChiefKey:   PersonaKeyTakahashiSalesMgr,
			PrimaryDepartmentHeadKey: PersonaKeyYamamotoSalesHead,
		},
		{
			Code:                     DeptCodeCustomerService,
			NameJA:                   "カスタマーサービス部",
			NameEN:                   "Customer Service Department",
			PrimarySectionChiefKey:   PersonaKeyYoshidaCSMgr,
			PrimaryDepartmentHeadKey: PersonaKeyShimizuCSHead,
		},
		{
			Code:                     DeptCodeFinance,
			NameJA:                   "経理・管理部",
			NameEN:                   "Finance & Administration",
			PrimarySectionChiefKey:   PersonaKeyItoFinance,
			PrimaryDepartmentHeadKey: "",
		},
		{
			Code:                     DeptCodeInternalAudit,
			NameJA:                   "内部監査室",
			NameEN:                   "Internal Audit Office",
			PrimarySectionChiefKey:   "",
			PrimaryDepartmentHeadKey: PersonaKeyFujimotoAuditor,
		},
	}
}

// DemoPersonas returns the corporate user roster ordered top-down (department_head -> manager -> employee)
// so upward reports_to_id references resolve in a single deterministic pass.
// Covers all 10 personas in personas.md (incl. 2 Product Department Heads + Product engineer + CS Department Head).
func DemoPersonas() []DemoPersonaSpec {
	return []DemoPersonaSpec{
		// --- Product Department (2 Department Heads + System Admin Manager + Engineer Applicant) ---
		{
			Key:           PersonaKeyTanakaProdHead1,
			Email:         "ren.tanaka@ringi.local",
			DisplayNameJA: "田中 蓮",
			DisplayNameEN: "Ren Tanaka",
			DeptCode:      DeptCodeProduct,
			Tier:          org.TierDepartmentHead,
			Locale:        locale.JA,
			Roles:         []DemoRoleCode{RoleCodeApprover, RoleCodeApplicant},
		},
		{
			Key:           PersonaKeyWatanabeProdHead2,
			Email:         "yui.watanabe@ringi.local",
			DisplayNameJA: "渡辺 結衣",
			DisplayNameEN: "Yui Watanabe",
			DeptCode:      DeptCodeProduct,
			Tier:          org.TierDepartmentHead,
			Locale:        locale.JA,
			Roles:         []DemoRoleCode{RoleCodeApprover, RoleCodeApplicant},
		},
		{
			Key:           PersonaKeyKobayashiSysAdmin,
			Email:         "takumi.kobayashi@ringi.local",
			DisplayNameJA: "小林 拓海",
			DisplayNameEN: "Takumi Kobayashi",
			DeptCode:      DeptCodeProduct,
			Tier:          org.TierManager,
			ReportsToKey:  PersonaKeyTanakaProdHead1,
			Locale:        locale.JA,
			Roles:         []DemoRoleCode{RoleCodeAdmin, RoleCodeApprover, RoleCodeApplicant},
		},
		{
			Key:           PersonaKeySuzukiProdEmp,
			Email:         "hiroto.suzuki@ringi.local",
			DisplayNameJA: "鈴木 大翔",
			DisplayNameEN: "Hiroto Suzuki",
			DeptCode:      DeptCodeProduct,
			Tier:          org.TierEmployee,
			ReportsToKey:  PersonaKeyKobayashiSysAdmin,
			Locale:        locale.JA,
			Roles:         []DemoRoleCode{RoleCodeApplicant},
		},

		// --- Sales Department (Department Head + Section 1 Manager + Section 2 Proxy Manager + Employee Applicant) ---
		{
			Key:           PersonaKeyYamamotoSalesHead,
			Email:         "seiichi.yamamoto@ringi.local",
			DisplayNameJA: "山本 誠一",
			DisplayNameEN: "Seiichi Yamamoto",
			DeptCode:      DeptCodeSales,
			Tier:          org.TierDepartmentHead,
			Locale:        locale.JA,
			Roles:         []DemoRoleCode{RoleCodeApprover, RoleCodeApplicant},
		},
		{
			Key:           PersonaKeyTakahashiSalesMgr,
			Email:         "misaki.takahashi@ringi.local",
			DisplayNameJA: "高橋 美咲",
			DisplayNameEN: "Misaki Takahashi",
			DeptCode:      DeptCodeSales,
			Tier:          org.TierManager,
			ReportsToKey:  PersonaKeyYamamotoSalesHead,
			Locale:        locale.JA,
			Roles:         []DemoRoleCode{RoleCodeApprover, RoleCodeApplicant},
		},
		{
			Key:           PersonaKeyMoriSalesProxyMgr,
			Email:         "daichi.mori@ringi.local",
			DisplayNameJA: "森 大地",
			DisplayNameEN: "Daichi Mori",
			DeptCode:      DeptCodeSales,
			Tier:          org.TierManager,
			ReportsToKey:  PersonaKeyYamamotoSalesHead,
			Locale:        locale.JA,
			Roles:         []DemoRoleCode{RoleCodeApprover, RoleCodeApplicant},
		},
		{
			Key:           PersonaKeySatoSalesEmp,
			Email:         "kenta.sato@ringi.local",
			DisplayNameJA: "佐藤 健太",
			DisplayNameEN: "Kenta Sato",
			DeptCode:      DeptCodeSales,
			Tier:          org.TierEmployee,
			ReportsToKey:  PersonaKeyTakahashiSalesMgr,
			Locale:        locale.JA,
			Roles:         []DemoRoleCode{RoleCodeApplicant},
		},

		// --- Customer Service Department (Department Head + Manager + Employee) ---
		{
			Key:           PersonaKeyShimizuCSHead,
			Email:         "naoki.shimizu@ringi.local",
			DisplayNameJA: "清水 直樹",
			DisplayNameEN: "Naoki Shimizu",
			DeptCode:      DeptCodeCustomerService,
			Tier:          org.TierDepartmentHead,
			Locale:        locale.JA,
			Roles:         []DemoRoleCode{RoleCodeApprover, RoleCodeApplicant},
		},
		{
			Key:           PersonaKeyYoshidaCSMgr,
			Email:         "mei.yoshida@ringi.local",
			DisplayNameJA: "吉田 芽衣",
			DisplayNameEN: "Mei Yoshida",
			DeptCode:      DeptCodeCustomerService,
			Tier:          org.TierManager,
			ReportsToKey:  PersonaKeyShimizuCSHead,
			Locale:        locale.JA,
			Roles:         []DemoRoleCode{RoleCodeApprover, RoleCodeApplicant},
		},
		{
			Key:           PersonaKeyKatoCSEmp,
			Email:         "sora.kato@ringi.local",
			DisplayNameJA: "加藤 宙",
			DisplayNameEN: "Sora Kato",
			DeptCode:      DeptCodeCustomerService,
			Tier:          org.TierEmployee,
			ReportsToKey:  PersonaKeyYoshidaCSMgr,
			Locale:        locale.JA,
			Roles:         []DemoRoleCode{RoleCodeApplicant},
		},

		// --- Finance & Corporate Administration (Finance Final Approver + Workflow Admin) ---
		{
			Key:               PersonaKeyItoFinance,
			Email:             "haruka.ito@ringi.local",
			DisplayNameJA:     "伊藤 遥",
			DisplayNameEN:     "Haruka Ito",
			DeptCode:          DeptCodeFinance,
			Tier:              org.TierManager,
			IsFinanceApprover: true,
			Locale:            locale.JA,
			Roles:             []DemoRoleCode{RoleCodeApprover, RoleCodeApplicant},
		},
		{
			Key:           PersonaKeyNakamuraWFAdmin,
			Email:         "ayaka.nakamura@ringi.local",
			DisplayNameJA: "中村 彩香",
			DisplayNameEN: "Ayaka Nakamura",
			DeptCode:      DeptCodeFinance,
			Tier:          org.TierManager,
			Locale:        locale.JA,
			Roles:         []DemoRoleCode{RoleCodeWorkflowAdmin, RoleCodeApplicant},
		},

		// --- Internal Audit Office (Strictly Read-Only J-SOX Compliance Reviewer) ---
		{
			Key:           PersonaKeyFujimotoAuditor,
			Email:         "kenji.fujimoto@ringi.local",
			DisplayNameJA: "藤本 賢治",
			DisplayNameEN: "Kenji Fujimoto",
			DeptCode:      DeptCodeInternalAudit,
			Tier:          org.TierDepartmentHead,
			Locale:        locale.JA,
			Roles:         []DemoRoleCode{RoleCodeAuditor},
		},
	}
}

// DemoRequestTypes returns the 4 corporate request-type definitions with ¥100,000 authority threshold rules.
func DemoRequestTypes() []DemoReqTypeSpec {
	threshold := DemoAuthorityThresholdYen
	return []DemoReqTypeSpec{
		{
			Code:          ReqTypeExpense,
			NameJA:        "経費精算",
			NameEN:        "Expense Reimbursement",
			DescriptionJA: "出張旅費・交通費・交際費などの立替経費精算稟議（10万円以上は部長承認必須）",
			DescriptionEN: "Client travel, transit, and business expense reimbursement (>= ¥100,000 requires Department Head)",
			AmountPolicy:  catalog.AmountPolicyRequired,
			FieldDefs: []catalog.FieldDef{
				{Key: "expense_date", LabelJA: "発生日", LabelEN: "Expense Date", Kind: "date", Required: true},
				{Key: "purpose", LabelJA: "利用目的・訪問先", LabelEN: "Business Purpose", Kind: "text", Required: true},
			},
			Steps: []DemoStepSpec{
				{NameJA: "課長承認", NameEN: "Section Chief Approval", TargetRole: catalog.TargetRoleSectionChief},
				{NameJA: "部長承認", NameEN: "Department Head Approval", TargetRole: catalog.TargetRoleDepartmentHead, MinAmountYen: &threshold},
				{NameJA: "経理最終承認", NameEN: "Finance Final Approval", TargetRole: catalog.TargetRoleFinanceApprover},
			},
		},
		{
			Code:          ReqTypePurchase,
			NameJA:        "購買・契約稟議",
			NameEN:        "Vendor Purchase & Contract",
			DescriptionJA: "ソフトウェア・クラウド・外注委託などの購買稟議（10万円以上は部長承認必須）",
			DescriptionEN: "Software, cloud infrastructure, and vendor procurement (>= ¥100,000 requires Department Head)",
			AmountPolicy:  catalog.AmountPolicyRequired,
			FieldDefs: []catalog.FieldDef{
				{Key: "vendor_name", LabelJA: "取引先名", LabelEN: "Vendor Name", Kind: "text", Required: true},
			},
			Steps: []DemoStepSpec{
				{NameJA: "課長承認", NameEN: "Section Chief Approval", TargetRole: catalog.TargetRoleSectionChief},
				{NameJA: "部長承認", NameEN: "Department Head Approval", TargetRole: catalog.TargetRoleDepartmentHead, MinAmountYen: &threshold},
				{NameJA: "経理最終承認", NameEN: "Finance Final Approval", TargetRole: catalog.TargetRoleFinanceApprover},
			},
		},
		{
			Code:          ReqTypeLeave,
			NameJA:        "休暇申請",
			NameEN:        "Paid Leave Request",
			DescriptionJA: "年次有給休暇・特別休暇の部門内承認申請",
			DescriptionEN: "Department-internal paid annual or special leave approval",
			AmountPolicy:  catalog.AmountPolicyNone,
			FieldDefs: []catalog.FieldDef{
				{Key: "leave_date", LabelJA: "取得希望日", LabelEN: "Leave Date", Kind: "date", Required: true},
				{Key: "handover_notes", LabelJA: "引継ぎ事項", LabelEN: "Handover Notes", Kind: "textarea", Required: true},
			},
			Steps: []DemoStepSpec{
				{NameJA: "課長承認", NameEN: "Section Chief Approval", TargetRole: catalog.TargetRoleSectionChief},
			},
		},
		{
			Code:          ReqTypeGeneral,
			NameJA:        "一般稟議",
			NameEN:        "General Corporate Proposal",
			DescriptionJA: "規程改定・業務提携・社内施策などの一般稟議",
			DescriptionEN: "Policy updates, partnerships, and general internal proposals",
			AmountPolicy:  catalog.AmountPolicyOptional,
			FieldDefs: []catalog.FieldDef{
				{Key: "background", LabelJA: "背景・目的", LabelEN: "Background & Objective", Kind: "textarea", Required: true},
			},
			Steps: []DemoStepSpec{
				{NameJA: "課長承認", NameEN: "Section Chief Approval", TargetRole: catalog.TargetRoleSectionChief},
				{NameJA: "部長承認", NameEN: "Department Head Approval", TargetRole: catalog.TargetRoleDepartmentHead, MinAmountYen: &threshold},
			},
		},
	}
}

type demoFoundationIDs struct {
	deptByCode    map[DemoDeptCode]string
	userByKey     map[string]string
	reqTypeByCode map[DemoReqTypeCode]string
}

// RegisterDemoAndLifecycleJourneys registers `qa-accounts`, `demo` (`--preset=demo`), and `P1`..`P10`
// into the unified testgen.Registry with zero duplicated journey logic.
func RegisterDemoAndLifecycleJourneys(reg *Registry, ops DemoEnvironmentOps, qaAccountsFn JourneyFunc) {
	if reg == nil {
		return
	}
	if qaAccountsFn != nil {
		reg.Register(Journey{
			Code: string(PatternQAAccounts),
			Name: "QA admin and applicant accounts",
			Run:  qaAccountsFn,
		})
	}
	if ops == nil {
		return
	}

	seeder := &demoSeeder{ops: ops, qaAccountsFn: qaAccountsFn}

	reg.Register(Journey{
		Code: string(PatternDemo),
		Name: "Multi-department US-23 demo preset (10 personas + P1-P10)",
		Run:  seeder.runFullDemoPreset,
	})

	for _, spec := range DefaultLifecycleJourneys() {
		sc := spec
		reg.Register(Journey{
			Code: sc.Code,
			Name: sc.Name,
			Run: func(ctx context.Context, jctx JourneyContext) error {
				ids, err := seeder.ensureFoundation(ctx, jctx)
				if err != nil {
					return err
				}
				return seeder.runScenario(ctx, jctx, ids, PatternCode(sc.Code))
			},
		})
	}
}

type demoSeeder struct {
	ops          DemoEnvironmentOps
	qaAccountsFn JourneyFunc
}

func (s *demoSeeder) runFullDemoPreset(ctx context.Context, jctx JourneyContext) error {
	if s.qaAccountsFn != nil {
		if err := s.qaAccountsFn(ctx, jctx); err != nil {
			return fmt.Errorf("seed qa-accounts: %w", err)
		}
	}
	ids, err := s.ensureFoundation(ctx, jctx)
	if err != nil {
		return err
	}
	for _, spec := range DefaultLifecycleJourneys() {
		if err := s.runScenario(ctx, jctx, ids, PatternCode(spec.Code)); err != nil {
			return err
		}
	}
	return nil
}

func (s *demoSeeder) ensureFoundation(ctx context.Context, jctx JourneyContext) (demoFoundationIDs, error) {
	ids := demoFoundationIDs{
		deptByCode:    make(map[DemoDeptCode]string),
		userByKey:     make(map[string]string),
		reqTypeByCode: make(map[DemoReqTypeCode]string),
	}

	// 1. Ensure 5 corporate departments first (primary leaders wired after users exist).
	depts := DemoDepartments()
	for _, dSpec := range depts {
		deptID, created, err := s.ops.EnsureDepartment(ctx, dSpec)
		if err != nil {
			return ids, fmt.Errorf("ensure department %s: %w", dSpec.Code, err)
		}
		ids.deptByCode[dSpec.Code] = deptID
		if created {
			if err := jctx.Record(ctx, EntityTypeDepartment, deptID); err != nil {
				return ids, fmt.Errorf("record department %s: %w", dSpec.Code, err)
			}
		}
	}

	// 2. Provision corporate personas in top-down reporting order.
	for _, pSpec := range DemoPersonas() {
		deptID := ids.deptByCode[pSpec.DeptCode]
		reportsToID := ""
		if pSpec.ReportsToKey != "" {
			reportsToID = ids.userByKey[pSpec.ReportsToKey]
		}
		userID, created, err := s.ops.EnsurePersonaUser(ctx, pSpec, deptID, reportsToID)
		if err != nil {
			return ids, fmt.Errorf("ensure persona %s: %w", pSpec.Email, err)
		}
		ids.userByKey[pSpec.Key] = userID
		if created {
			if err := jctx.Record(ctx, EntityTypeUser, userID); err != nil {
				return ids, fmt.Errorf("record persona %s: %w", pSpec.Email, err)
			}
		}
	}

	// 3. Assign primary department leaders where configured.
	for _, dSpec := range depts {
		var chiefPtr, headPtr *string
		if dSpec.PrimarySectionChiefKey != "" {
			c := ids.userByKey[dSpec.PrimarySectionChiefKey]
			chiefPtr = &c
		}
		if dSpec.PrimaryDepartmentHeadKey != "" {
			h := ids.userByKey[dSpec.PrimaryDepartmentHeadKey]
			headPtr = &h
		}
		if chiefPtr != nil || headPtr != nil {
			if err := s.ops.SetDepartmentLeaders(ctx, ids.deptByCode[dSpec.Code], chiefPtr, headPtr); err != nil {
				return ids, fmt.Errorf("set leaders for %s: %w", dSpec.Code, err)
			}
		}
	}

	// 4. Ensure the 4 corporate request types and data-driven workflow steps.
	for _, rtSpec := range DemoRequestTypes() {
		rtID, created, err := s.ops.EnsureRequestType(ctx, rtSpec)
		if err != nil {
			return ids, fmt.Errorf("ensure request type %s: %w", rtSpec.Code, err)
		}
		ids.reqTypeByCode[rtSpec.Code] = rtID
		if created {
			if err := jctx.Record(ctx, EntityTypeRequestType, rtID); err != nil {
				return ids, fmt.Errorf("record request type %s: %w", rtSpec.Code, err)
			}
		}
	}

	return ids, nil
}

func (s *demoSeeder) runScenario(ctx context.Context, jctx JourneyContext, ids demoFoundationIDs, code PatternCode) error {
	now := time.Now().UTC()
	if jctx.Clock != nil {
		now = jctx.Clock().UTC()
	}

	// Ensure active proxy delegation for P8 before executing P8's proxy decision.
	if code == PatternP8 {
		delID, created, err := s.ops.EnsureDelegation(
			ctx,
			ids.userByKey[PersonaKeyTakahashiSalesMgr],
			ids.userByKey[PersonaKeyMoriSalesProxyMgr],
			now.Add(-2*time.Hour),
			now.Add(120*time.Hour),
			"年次有給休暇および出張期間中の営業第一課代理承認",
		)
		if err != nil {
			return fmt.Errorf("ensure P8 delegation: %w", err)
		}
		if created && delID != "" {
			if err := jctx.Record(ctx, EntityTypeDelegation, delID); err != nil {
				return fmt.Errorf("record P8 delegation: %w", err)
			}
		}
	}

	recipe, asOf := buildScenarioRecipe(code, ids, now)
	if _, exists, err := s.ops.FindRequestByTitle(ctx, recipe.Title); err != nil {
		return fmt.Errorf("lookup scenario %s (%q): %w", code, recipe.Title, err)
	} else if exists {
		return nil
	}

	reqID, err := s.ops.ExecuteScenarioRequest(ctx, recipe, asOf)
	if err != nil {
		return fmt.Errorf("execute scenario %s: %w", code, err)
	}
	if reqID != "" {
		if err := jctx.Record(ctx, LifecycleEntityType, reqID); err != nil {
			return fmt.Errorf("record scenario %s request: %w", code, err)
		}
	}

	if code == PatternP9 {
		if _, err := s.ops.SweepStaleReminders(ctx, now.Add(-notify.StaleStepThreshold), now); err != nil {
			return fmt.Errorf("sweep stale reminders for P9: %w", err)
		}
	}
	return nil
}

func int64Ptr(v int64) *int64 {
	return &v
}

func buildScenarioRecipe(code PatternCode, ids demoFoundationIDs, now time.Time) (DemoScenarioRequest, time.Time) {
	base := DemoScenarioRequest{
		Code:         string(code),
		ActorIDByKey: ids.userByKey,
	}

	var recipe DemoScenarioRequest
	asOf := now

	switch code {
	case PatternP1:
		recipe = base
		recipe.ApplicantKey = PersonaKeySatoSalesEmp
		recipe.ReqTypeCode = ReqTypeExpense
		recipe.Title = "[DEMO-P1] 大阪顧客訪問 新幹線・宿泊費精算"
		recipe.AmountYen = int64Ptr(48_000)
		recipe.Details = "関西主要取引先3社への四半期定例訪問に伴う新幹線往復および宿泊費の立替精算。"
		recipe.FieldValues = map[string]any{"expense_date": "2026-12-20", "purpose": "関西主要顧客3社 定例商談"}

	case PatternP2:
		recipe = base
		recipe.ApplicantKey = PersonaKeySatoSalesEmp
		recipe.ReqTypeCode = ReqTypePurchase
		recipe.Title = "[DEMO-P2] 営業支援CRM年間ライセンス契約"
		recipe.AmountYen = int64Ptr(180_000)
		recipe.Details = "インサイドセールス部門の案件可視化に向けたCRM追加シート年間契約（10万円以上のため部長承認ルート）。"
		recipe.FieldValues = map[string]any{"vendor_name": "株式会社クラウドセールスジャパン"}
		recipe.WatcherKeys = []string{PersonaKeyItoFinance}
		recipe.InitialComment = "来月請求予定のため経理・伊藤様を参考共有（Watcher）に追加しました。"
		recipe.Decisions = []DemoDecisionStep{
			{ActorKey: PersonaKeyTakahashiSalesMgr, Decision: workflow.StepStatusApproved, Comment: "営業第一課での導入効果を確認しました。部長決裁をお願いします。"},
		}

	case PatternP3:
		recipe = base
		recipe.ApplicantKey = PersonaKeySuzukiProdEmp
		recipe.ReqTypeCode = ReqTypePurchase
		recipe.Title = "[DEMO-P3] 検証環境クラウドGPUインスタンス調達"
		recipe.AmountYen = int64Ptr(240_000)
		recipe.Details = "検索推論ベンチマーク検証用の専用クラウドGPUインスタンス3ヶ月予約枠調達（決裁済・印刷ビュー対応）。"
		recipe.FieldValues = map[string]any{"vendor_name": "東京クラウドインフラ株式会社"}
		recipe.Decisions = []DemoDecisionStep{
			{ActorKey: PersonaKeyKobayashiSysAdmin, Decision: workflow.StepStatusApproved, Comment: "情報セキュリティ基準およびVPC分離構成を確認済です。"},
			{ActorKey: PersonaKeyTanakaProdHead1, Decision: workflow.StepStatusApproved, Comment: "Q1プロダクト開発予算内での執行を承認します。"},
			{ActorKey: PersonaKeyItoFinance, Decision: workflow.StepStatusApproved, Comment: "予算科目（研究開発費）および見積書番号を照合し最終承認します。"},
		}

	case PatternP4:
		recipe = base
		recipe.ApplicantKey = PersonaKeySatoSalesEmp
		recipe.ReqTypeCode = ReqTypeExpense
		recipe.Title = "[DEMO-P4] 懇親会飲食費精算（事前承認なし）"
		recipe.AmountYen = int64Ptr(65_000)
		recipe.Details = "取引先担当者との会食費用精算。"
		recipe.FieldValues = map[string]any{"expense_date": "2026-12-18", "purpose": "取引先会食"}
		recipe.Decisions = []DemoDecisionStep{
			{
				ActorKey: PersonaKeyTakahashiSalesMgr,
				Decision: workflow.StepStatusRejected,
				Comment:  "交際費規程第4条に基づき、1名あたり上限超過かつ事前申請がないため却下します。",
			},
		}

	case PatternP5:
		recipe = base
		recipe.ApplicantKey = PersonaKeySatoSalesEmp
		recipe.ReqTypeCode = ReqTypePurchase
		recipe.Title = "[DEMO-P5] 展示会ブース設営業務委託"
		recipe.AmountYen = int64Ptr(150_000)
		recipe.Details = "春季ITソリューション展示会のブース施工委託。"
		recipe.FieldValues = map[string]any{"vendor_name": "イベントプロモーション東京株式会社"}
		recipe.Decisions = []DemoDecisionStep{
			{ActorKey: PersonaKeyTakahashiSalesMgr, Decision: workflow.StepStatusApproved, Comment: "出展計画に沿った内容のため承認します。"},
			{
				ActorKey: PersonaKeyYamamotoSalesHead,
				Decision: workflow.StepStatusReturned,
				Comment:  "相見積もり書（2社以上）の比較内訳を明細に追記のうえ再申請してください。",
			},
		}

	case PatternP6:
		recipe = base
		recipe.ApplicantKey = PersonaKeySatoSalesEmp
		recipe.ReqTypeCode = ReqTypePurchase
		recipe.Title = "[DEMO-P6] 法人向け提案資料デザイン外注"
		recipe.AmountYen = int64Ptr(160_000)
		recipe.Details = "エンタープライズ顧客向け導入事例ホワイトペーパー制作委託（初版）。"
		recipe.RevisedDetails = "エンタープライズ顧客向けホワイトペーパー制作委託（修正版：納期1月25日・検収条件および2社比較見積を追記）。"
		recipe.FieldValues = map[string]any{"vendor_name": "株式会社デザインスタジオ青山"}
		recipe.Decisions = []DemoDecisionStep{
			{ActorKey: PersonaKeyTakahashiSalesMgr, Decision: workflow.StepStatusApproved, Comment: "営業企画として必要性を確認しました。"},
			{
				ActorKey: PersonaKeyYamamotoSalesHead,
				Decision: workflow.StepStatusReturned,
				Comment:  "納期スケジュールと検収条件を明細に追記して再申請してください。",
			},
		}
		recipe.ResubmitAfter = true

	case PatternP7:
		recipe = base
		recipe.ApplicantKey = PersonaKeyKatoCSEmp
		recipe.ReqTypeCode = ReqTypeLeave
		recipe.Title = "[DEMO-P7] 夏季有給休暇申請（日程変更前）"
		recipe.Details = "有給休暇取得申請。"
		recipe.FieldValues = map[string]any{"leave_date": "2027-01-15", "handover_notes": "一次対応窓口は佐藤・鈴木ペアへ引継ぎ済"}
		recipe.WithdrawReason = "顧客オンボーディング日程の変更に伴い、休暇取得日を来月へ振替えるため取り下げます。"

	case PatternP8:
		recipe = base
		recipe.ApplicantKey = PersonaKeySatoSalesEmp
		recipe.ReqTypeCode = ReqTypeExpense
		recipe.Title = "[DEMO-P8] 名古屋支社出張交通費精算（代理承認）"
		recipe.AmountYen = int64Ptr(55_000)
		recipe.Details = "名古屋支社合同営業会議への日帰り出張新幹線代精算（高橋課長不在のため森課長が代理承認）。"
		recipe.FieldValues = map[string]any{"expense_date": "2026-12-22", "purpose": "名古屋支社合同営業会議"}
		recipe.Decisions = []DemoDecisionStep{
			{
				ActorKey: PersonaKeyMoriSalesProxyMgr,
				Decision: workflow.StepStatusApproved,
				Comment:  "高橋課長の出張不在期間につき代理承認します。出張報告書と金額の一致を確認済です。",
			},
		}

	case PatternP9:
		recipe = base
		recipe.ApplicantKey = PersonaKeyKatoCSEmp
		recipe.ReqTypeCode = ReqTypeLeave
		recipe.Title = "[DEMO-P9] カスタマーサポートシフト調整休暇申請（滞留）"
		recipe.Details = "シフト調整に伴う有給休暇申請（72時間以上承認滞留・リマインド通知対象）。"
		recipe.FieldValues = map[string]any{"leave_date": "2027-01-22", "handover_notes": "夜間エスカレーション当番は別シフトへ調整済"}
		asOf = now.Add(-DemoStaleBackdateOffset)

	default: // PatternP10
		recipe = base
		recipe.ApplicantKey = PersonaKeySatoSalesEmp
		recipe.ReqTypeCode = ReqTypeExpense
		recipe.Title = "[DEMO-P10] 四半期顧客セミナー会場費（10万円閾値）"
		recipe.AmountYen = int64Ptr(DemoAuthorityThresholdYen)
		recipe.Details = "ちょうど100,000円の境界値ケース（職務権限規程により営業部長ステップが自動挿入されることを検証）。"
		recipe.FieldValues = map[string]any{"expense_date": "2026-12-25", "purpose": "四半期顧客向け活用セミナー会場費"}
		recipe.WatcherKeys = []string{PersonaKeyMoriSalesProxyMgr}
	}

	recipe.ApplicantID = ids.userByKey[recipe.ApplicantKey]
	recipe.RequestTypeID = ids.reqTypeByCode[recipe.ReqTypeCode]
	for _, wk := range recipe.WatcherKeys {
		if uid := ids.userByKey[wk]; uid != "" {
			recipe.WatcherIDs = append(recipe.WatcherIDs, uid)
		}
	}
	return recipe, asOf
}

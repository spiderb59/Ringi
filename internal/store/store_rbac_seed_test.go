package store

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/spiderb59/ringi/internal/org"
)

func TestSeedRBAC_IdempotentAndPreservesAdminEdits(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	_, orgSt, _ := newTestUnit2Stores(t)

	// Run 1: seeds all 16 closed permissions and 5 built-in system roles.
	if err := orgSt.SeedRBAC(ctx); err != nil {
		t.Fatalf("first SeedRBAC() error = %v", err)
	}

	perms, err := orgSt.ListPermissions(ctx)
	if err != nil {
		t.Fatalf("ListPermissions() error = %v", err)
	}
	wantCodes := org.AllPermissions()
	if len(perms) != len(wantCodes) {
		t.Fatalf("seeded permissions count = %d, want %d", len(perms), len(wantCodes))
	}
	for i, p := range perms {
		if p.Code != wantCodes[i] {
			t.Fatalf("permission[%d] = %q, want %q", i, p.Code, wantCodes[i])
		}
		if p.DescriptionJA == "" || p.DescriptionEN == "" {
			t.Fatalf("permission %q missing bilingual description: %+v", p.Code, p)
		}
	}

	roles1, err := orgSt.ListRoles(ctx)
	if err != nil {
		t.Fatalf("ListRoles() after first seed error = %v", err)
	}
	if len(roles1) != 5 {
		t.Fatalf("seeded roles count = %d, want 5", len(roles1))
	}

	roleIDByCode := make(map[string]string, len(roles1))
	permsByCode := make(map[string][]org.Permission, len(roles1))
	for _, r := range roles1 {
		if !r.IsSystem {
			t.Fatalf("seeded role %q must have IsSystem=true", r.Code)
		}
		roleIDByCode[r.Code] = r.ID
		permsByCode[r.Code] = r.Permissions
	}

	wantRolePerms := map[string][]org.Permission{
		"admin": {
			org.PermAdminDashboard,
			org.PermAdminDocs,
			org.PermAuditRead,
			org.PermCatalogManage,
			org.PermDelegationsManageAny,
			org.PermDepartmentsManage,
			org.PermJobsTrigger,
			org.PermRBACManage,
			org.PermUsersManage,
			org.PermUsersManage2FA,
		},
		"applicant": {
			org.PermRequestsCreate,
			org.PermRequestsReadOwn,
		},
		"approver": {
			org.PermDelegationsManageOwn,
			org.PermRequestsReadDepartmentSubordinates,
			org.PermStepsActAssigned,
		},
		"auditor": {
			org.PermAuditRead,
			org.PermRequestsReadAllSubmitted,
		},
		"workflow_admin": {
			org.PermCatalogManage,
			org.PermDepartmentsManage,
		},
	}
	if diff := cmp.Diff(wantRolePerms, permsByCode); diff != "" {
		t.Fatalf("seeded system role permissions mismatch (-want +got):\n%s", diff)
	}

	// Admin creates a custom role and customizes workflow_admin's display label/description.
	customRole, err := orgSt.CreateRole(ctx, CreateRoleInput{
		Code:          "finance_observer",
		NameJA:        "経理オブザーバー",
		NameEN:        "Finance Observer",
		DescriptionJA: "経理閲覧用カスタムロール",
		DescriptionEN: "Custom read-only observer for finance",
		Permissions:   []org.Permission{org.PermRequestsReadDepartmentSubordinates},
	})
	if err != nil {
		t.Fatalf("CreateRole(custom) error = %v", err)
	}
	if _, err := orgSt.UpdateRole(ctx, UpdateRoleInput{
		ID:            roleIDByCode["workflow_admin"],
		NameJA:        "ワークフロー統括",
		NameEN:        "Workflow Governance",
		DescriptionJA: "管理者による更新後の説明",
		DescriptionEN: "Admin customized description",
		Permissions:   []org.Permission{org.PermCatalogManage, org.PermDepartmentsManage, org.PermAuditRead},
	}); err != nil {
		t.Fatalf("UpdateRole(workflow_admin) error = %v", err)
	}

	// Run 2: SeedRBAC is re-executed (e.g., server restart).
	if err := orgSt.SeedRBAC(ctx); err != nil {
		t.Fatalf("second SeedRBAC() error = %v", err)
	}

	roles2, err := orgSt.ListRoles(ctx)
	if err != nil {
		t.Fatalf("ListRoles() after second seed error = %v", err)
	}
	if len(roles2) != 6 {
		t.Fatalf("roles count after second seed = %d, want 6 (5 system + 1 custom)", len(roles2))
	}
	for _, r := range roles2 {
		if origID, ok := roleIDByCode[r.Code]; ok && r.ID != origID {
			t.Fatalf("system role %q UUID changed on second seed: got %s, want %s", r.Code, r.ID, origID)
		}
		if r.Code == "finance_observer" {
			if r.ID != customRole.ID || r.IsSystem {
				t.Fatalf("custom role altered by SeedRBAC: %+v", r)
			}
			if diff := cmp.Diff([]org.Permission{org.PermRequestsReadDepartmentSubordinates}, r.Permissions); diff != "" {
				t.Fatalf("custom role permissions altered (-want +got):\n%s", diff)
			}
		}
		if r.Code == "workflow_admin" {
			if r.NameEN != "Workflow Governance" {
				t.Fatalf("admin display edit overwritten by SeedRBAC: got %q", r.NameEN)
			}
			wantEditedPerms := []org.Permission{org.PermAuditRead, org.PermCatalogManage, org.PermDepartmentsManage}
			if diff := cmp.Diff(wantEditedPerms, r.Permissions); diff != "" {
				t.Fatalf("admin permission edit on workflow_admin overwritten (-want +got):\n%s", diff)
			}
		}
	}
}

package org_test

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/spiderb59/ringi/internal/org"
)

func TestTier_ValidAndOrdering(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		tier      org.Tier
		wantValid bool
		wantRank  int
	}{
		{name: "employee", tier: org.TierEmployee, wantValid: true, wantRank: 1},
		{name: "manager", tier: org.TierManager, wantValid: true, wantRank: 2},
		{name: "department_head", tier: org.TierDepartmentHead, wantValid: true, wantRank: 3},
		{name: "empty", tier: "", wantValid: false, wantRank: 0},
		{name: "unknown", tier: "director", wantValid: false, wantRank: 0},
		{name: "case_sensitive", tier: "Manager", wantValid: false, wantRank: 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := tc.tier.Valid(); got != tc.wantValid {
				t.Fatalf("Tier(%q).Valid() = %v, want %v", tc.tier, got, tc.wantValid)
			}
			if got := tc.tier.Rank(); got != tc.wantRank {
				t.Fatalf("Tier(%q).Rank() = %d, want %d", tc.tier, got, tc.wantRank)
			}
		})
	}

	orderCases := []struct {
		name  string
		a     org.Tier
		b     org.Tier
		above bool
	}{
		{name: "manager_above_employee", a: org.TierManager, b: org.TierEmployee, above: true},
		{name: "head_above_manager", a: org.TierDepartmentHead, b: org.TierManager, above: true},
		{name: "head_above_employee", a: org.TierDepartmentHead, b: org.TierEmployee, above: true},
		{name: "same_tier_not_above", a: org.TierManager, b: org.TierManager, above: false},
		{name: "employee_not_above_manager", a: org.TierEmployee, b: org.TierManager, above: false},
		{name: "invalid_not_above_valid", a: "unknown", b: org.TierEmployee, above: false},
		{name: "valid_not_above_invalid", a: org.TierDepartmentHead, b: "unknown", above: false},
	}

	for _, tc := range orderCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := tc.a.IsAbove(tc.b); got != tc.above {
				t.Fatalf("%q.IsAbove(%q) = %v, want %v", tc.a, tc.b, got, tc.above)
			}
		})
	}
}

func TestResolveTierLabels(t *testing.T) {
	t.Parallel()

	defaults := org.DefaultTierLabels()

	tests := []struct {
		name      string
		overrides map[org.Tier]org.TierLabel
		want      map[org.Tier]org.TierLabel
	}{
		{
			name:      "nil_overrides_returns_defaults",
			overrides: nil,
			want:      defaults,
		},
		{
			name: "full_override_replaces_both_locales",
			overrides: map[org.Tier]org.TierLabel{
				org.TierManager: {JA: "チームリード", EN: "Team Lead"},
			},
			want: map[org.Tier]org.TierLabel{
				org.TierEmployee:       defaults[org.TierEmployee],
				org.TierManager:        {JA: "チームリード", EN: "Team Lead"},
				org.TierDepartmentHead: defaults[org.TierDepartmentHead],
			},
		},
		{
			name: "partial_override_falls_back_missing_locale",
			overrides: map[org.Tier]org.TierLabel{
				org.TierDepartmentHead: {JA: "本部長", EN: "   "},
				org.TierEmployee:       {JA: "", EN: "Associate"},
			},
			want: map[org.Tier]org.TierLabel{
				org.TierEmployee:       {JA: defaults[org.TierEmployee].JA, EN: "Associate"},
				org.TierManager:        defaults[org.TierManager],
				org.TierDepartmentHead: {JA: "本部長", EN: defaults[org.TierDepartmentHead].EN},
			},
		},
		{
			name: "unknown_tier_override_is_ignored",
			overrides: map[org.Tier]org.TierLabel{
				org.Tier("ceo"): {JA: "社長", EN: "CEO"},
			},
			want: defaults,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := org.ResolveTierLabels(tc.overrides)
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Fatalf("ResolveTierLabels() mismatch (-want +got):\n%s", diff)
			}
			// Labels never affect ordering or validity.
			if !org.TierDepartmentHead.IsAbove(org.TierManager) || !org.TierManager.IsAbove(org.TierEmployee) {
				t.Fatal("tier ordering changed after label resolution")
			}
		})
	}
}

type mapUserLookup map[string]org.UserRef

func (m mapUserLookup) GetUserRef(id string) (org.UserRef, bool) {
	u, ok := m[id]
	return u, ok
}

func TestValidateReportsTo(t *testing.T) {
	t.Parallel()

	const (
		deptProduct = "dept-product"
		deptSales   = "dept-sales"
	)

	users := mapUserLookup{
		"emp-1":  {ID: "emp-1", DepartmentID: deptProduct, Tier: org.TierEmployee, IsActive: true, ReportsToID: "mgr-1"},
		"mgr-1":  {ID: "mgr-1", DepartmentID: deptProduct, Tier: org.TierManager, IsActive: true, ReportsToID: "head-1"},
		"head-1": {ID: "head-1", DepartmentID: deptProduct, Tier: org.TierDepartmentHead, IsActive: true},
		"head-2": {ID: "head-2", DepartmentID: deptProduct, Tier: org.TierDepartmentHead, IsActive: true},
		"mgr-in": {ID: "mgr-in", DepartmentID: deptProduct, Tier: org.TierManager, IsActive: false},
		"sales-h": {
			ID: "sales-h", DepartmentID: deptSales, Tier: org.TierDepartmentHead, IsActive: true,
		},
		// Deliberate 2-node cycle in existing data for cycle detection.
		"cyc-a": {ID: "cyc-a", DepartmentID: deptProduct, Tier: org.TierManager, IsActive: true, ReportsToID: "cyc-b"},
		"cyc-b": {ID: "cyc-b", DepartmentID: deptProduct, Tier: org.TierDepartmentHead, IsActive: true, ReportsToID: "cyc-a"},
	}

	tests := []struct {
		name    string
		user    org.UserRef
		wantErr error
	}{
		{
			name:    "no_reports_to_allowed",
			user:    org.UserRef{ID: "emp-new", DepartmentID: deptProduct, Tier: org.TierEmployee, IsActive: true},
			wantErr: nil,
		},
		{
			name:    "employee_reports_to_same_dept_manager",
			user:    org.UserRef{ID: "emp-new", DepartmentID: deptProduct, Tier: org.TierEmployee, IsActive: true, ReportsToID: "mgr-1"},
			wantErr: nil,
		},
		{
			name:    "employee_reports_to_same_dept_head",
			user:    org.UserRef{ID: "emp-new", DepartmentID: deptProduct, Tier: org.TierEmployee, IsActive: true, ReportsToID: "head-2"},
			wantErr: nil,
		},
		{
			name:    "manager_reports_to_second_department_head",
			user:    org.UserRef{ID: "mgr-2", DepartmentID: deptProduct, Tier: org.TierManager, IsActive: true, ReportsToID: "head-2"},
			wantErr: nil,
		},
		{
			name:    "self_report_rejected",
			user:    org.UserRef{ID: "mgr-1", DepartmentID: deptProduct, Tier: org.TierManager, IsActive: true, ReportsToID: "mgr-1"},
			wantErr: org.ErrSelfReport,
		},
		{
			name:    "missing_manager_rejected",
			user:    org.UserRef{ID: "emp-new", DepartmentID: deptProduct, Tier: org.TierEmployee, IsActive: true, ReportsToID: "missing-id"},
			wantErr: org.ErrManagerNotFound,
		},
		{
			name:    "inactive_manager_rejected",
			user:    org.UserRef{ID: "emp-new", DepartmentID: deptProduct, Tier: org.TierEmployee, IsActive: true, ReportsToID: "mgr-in"},
			wantErr: org.ErrInactiveManager,
		},
		{
			name:    "cross_department_manager_rejected",
			user:    org.UserRef{ID: "emp-new", DepartmentID: deptProduct, Tier: org.TierEmployee, IsActive: true, ReportsToID: "sales-h"},
			wantErr: org.ErrCrossDepartmentManager,
		},
		{
			name:    "equal_tier_rejected",
			user:    org.UserRef{ID: "head-2", DepartmentID: deptProduct, Tier: org.TierDepartmentHead, IsActive: true, ReportsToID: "head-1"},
			wantErr: org.ErrInvalidTierOrder,
		},
		{
			name:    "lower_tier_rejected",
			user:    org.UserRef{ID: "head-1", DepartmentID: deptProduct, Tier: org.TierDepartmentHead, IsActive: true, ReportsToID: "mgr-1"},
			wantErr: org.ErrInvalidTierOrder,
		},
		{
			name:    "cycle_with_existing_chain_rejected",
			user:    org.UserRef{ID: "emp-new", DepartmentID: deptProduct, Tier: org.TierEmployee, IsActive: true, ReportsToID: "cyc-a"},
			wantErr: org.ErrHierarchyCycle,
		},
		{
			name:    "invalid_user_tier_rejected",
			user:    org.UserRef{ID: "emp-new", DepartmentID: deptProduct, Tier: "intern", IsActive: true, ReportsToID: "mgr-1"},
			wantErr: org.ErrInvalidTier,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := org.ValidateReportsTo(tc.user, users)
			if tc.wantErr == nil {
				if err != nil {
					t.Fatalf("ValidateReportsTo() unexpected error = %v", err)
				}
				return
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ValidateReportsTo() error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestValidatePrimaryLeader(t *testing.T) {
	t.Parallel()

	const (
		deptProduct = "dept-product"
		deptSales   = "dept-sales"
	)

	tests := []struct {
		name         string
		departmentID string
		requiredTier org.Tier
		leader       org.UserRef
		wantErr      error
	}{
		{
			name:         "valid_section_chief",
			departmentID: deptProduct,
			requiredTier: org.TierManager,
			leader:       org.UserRef{ID: "mgr-1", DepartmentID: deptProduct, Tier: org.TierManager, IsActive: true},
			wantErr:      nil,
		},
		{
			name:         "valid_department_head",
			departmentID: deptProduct,
			requiredTier: org.TierDepartmentHead,
			leader:       org.UserRef{ID: "head-1", DepartmentID: deptProduct, Tier: org.TierDepartmentHead, IsActive: true},
			wantErr:      nil,
		},
		{
			name:         "inactive_leader_rejected",
			departmentID: deptProduct,
			requiredTier: org.TierManager,
			leader:       org.UserRef{ID: "mgr-1", DepartmentID: deptProduct, Tier: org.TierManager, IsActive: false},
			wantErr:      org.ErrInvalidPrimaryLeader,
		},
		{
			name:         "wrong_department_rejected",
			departmentID: deptProduct,
			requiredTier: org.TierDepartmentHead,
			leader:       org.UserRef{ID: "sales-h", DepartmentID: deptSales, Tier: org.TierDepartmentHead, IsActive: true},
			wantErr:      org.ErrInvalidPrimaryLeader,
		},
		{
			name:         "wrong_tier_for_section_chief_rejected",
			departmentID: deptProduct,
			requiredTier: org.TierManager,
			leader:       org.UserRef{ID: "emp-1", DepartmentID: deptProduct, Tier: org.TierEmployee, IsActive: true},
			wantErr:      org.ErrInvalidPrimaryLeader,
		},
		{
			name:         "wrong_tier_for_department_head_rejected",
			departmentID: deptProduct,
			requiredTier: org.TierDepartmentHead,
			leader:       org.UserRef{ID: "mgr-1", DepartmentID: deptProduct, Tier: org.TierManager, IsActive: true},
			wantErr:      org.ErrInvalidPrimaryLeader,
		},
		{
			name:         "invalid_required_tier_rejected",
			departmentID: deptProduct,
			requiredTier: "vp",
			leader:       org.UserRef{ID: "head-1", DepartmentID: deptProduct, Tier: org.TierDepartmentHead, IsActive: true},
			wantErr:      org.ErrInvalidTier,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := org.ValidatePrimaryLeader(tc.departmentID, tc.requiredTier, tc.leader)
			if tc.wantErr == nil {
				if err != nil {
					t.Fatalf("ValidatePrimaryLeader() unexpected error = %v", err)
				}
				return
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ValidatePrimaryLeader() error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestPermission_ValidAndCatalog(t *testing.T) {
	t.Parallel()

	all := org.AllPermissions()
	if len(all) != 16 {
		t.Fatalf("AllPermissions() count = %d, want 16", len(all))
	}
	for _, p := range all {
		if !p.Valid() {
			t.Fatalf("catalog permission %q reported invalid", p)
		}
	}

	var unknown org.Permission = "nonexistent:perm"
	if unknown.Valid() {
		t.Fatalf("unknown permission %q reported valid", unknown)
	}
	if err := org.ValidatePermissions([]org.Permission{org.PermUsersManage, unknown}); err == nil {
		t.Fatal("ValidatePermissions() accepted unknown permission, want error")
	} else {
		var valErr *org.ValidationError
		if !errors.As(err, &valErr) {
			t.Fatalf("expected *ValidationError, got %T", err)
		}
	}
}

func TestRBAC_RoleAndDepartmentRules(t *testing.T) {
	t.Parallel()

	t.Run("system_role_cannot_be_deleted", func(t *testing.T) {
		err := org.ValidateDeleteRole(org.Role{ID: "r1", Code: "admin", IsSystem: true}, 0)
		if !errors.Is(err, org.ErrSystemRoleProtected) {
			t.Fatalf("err = %v, want ErrSystemRoleProtected", err)
		}
	})

	t.Run("assigned_custom_role_cannot_be_deleted", func(t *testing.T) {
		err := org.ValidateDeleteRole(org.Role{ID: "r2", Code: "finance_extra", IsSystem: false}, 2)
		if !errors.Is(err, org.ErrRoleInUse) {
			t.Fatalf("err = %v, want ErrRoleInUse", err)
		}
	})

	t.Run("unused_custom_role_can_be_deleted", func(t *testing.T) {
		if err := org.ValidateDeleteRole(org.Role{ID: "r3", Code: "temp", IsSystem: false}, 0); err != nil {
			t.Fatalf("unexpected err = %v", err)
		}
	})

	t.Run("system_role_code_cannot_change", func(t *testing.T) {
		err := org.ValidateRenameRoleCode(org.Role{ID: "r1", Code: "admin", IsSystem: true}, "superadmin")
		if !errors.Is(err, org.ErrSystemRoleProtected) {
			t.Fatalf("err = %v, want ErrSystemRoleProtected", err)
		}
	})

	t.Run("department_with_members_cannot_be_deleted", func(t *testing.T) {
		err := org.ValidateDeleteDepartment(1)
		if !errors.Is(err, org.ErrDepartmentInUse) {
			t.Fatalf("err = %v, want ErrDepartmentInUse", err)
		}
		if err := org.ValidateDeleteDepartment(0); err != nil {
			t.Fatalf("unexpected err = %v", err)
		}
	})
}

func TestValidateLastActiveAdmin(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name               string
		activeAdminCount   int64
		wasActiveAdmin     bool
		remainsActiveAdmin bool
		wantErr            error
	}{
		{name: "removing_only_active_admin_rejected", activeAdminCount: 1, wasActiveAdmin: true, remainsActiveAdmin: false, wantErr: org.ErrLastActiveAdmin},
		{name: "removing_admin_when_two_exist_allowed", activeAdminCount: 2, wasActiveAdmin: true, remainsActiveAdmin: false, wantErr: nil},
		{name: "updating_only_admin_who_stays_admin_allowed", activeAdminCount: 1, wasActiveAdmin: true, remainsActiveAdmin: true, wantErr: nil},
		{name: "deactivating_non_admin_allowed", activeAdminCount: 1, wasActiveAdmin: false, remainsActiveAdmin: false, wantErr: nil},
		{name: "zero_active_admins_rejects_drop", activeAdminCount: 0, wasActiveAdmin: true, remainsActiveAdmin: false, wantErr: org.ErrLastActiveAdmin},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := org.ValidateLastActiveAdmin(tc.activeAdminCount, tc.wasActiveAdmin, tc.remainsActiveAdmin)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ValidateLastActiveAdmin() error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

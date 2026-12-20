package store

import (
	"errors"
	"testing"

	"github.com/spiderb59/ringi/internal/org"
)

func TestOrgStore_HierarchyAndLeaderValidation(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	_, orgSt, _ := newTestUnit2Stores(t)
	if err := orgSt.SeedRBAC(ctx); err != nil {
		t.Fatalf("SeedRBAC() error = %v", err)
	}

	sales, err := orgSt.CreateDepartment(ctx, CreateDepartmentInput{
		Code:     "sales",
		NameJA:   "営業部",
		NameEN:   "Sales Department",
		IsActive: true,
	})
	if err != nil {
		t.Fatalf("CreateDepartment(sales) error = %v", err)
	}
	product, err := orgSt.CreateDepartment(ctx, CreateDepartmentInput{
		Code:     "product",
		NameJA:   "プロダクト部",
		NameEN:   "Product Department",
		IsActive: true,
	})
	if err != nil {
		t.Fatalf("CreateDepartment(product) error = %v", err)
	}

	salesMgr, err := orgSt.CreateUser(ctx, CreateUserInput{
		Email:         "mgr@sales.local",
		PasswordHash:  "hash",
		DisplayNameJA: "営業課長",
		DisplayNameEN: "Sales Manager",
		DepartmentID:  sales.ID,
		Tier:          org.TierManager,
		Locale:        "ja",
		IsActive:      true,
	})
	if err != nil {
		t.Fatalf("CreateUser(salesMgr) error = %v", err)
	}
	productHead, err := orgSt.CreateUser(ctx, CreateUserInput{
		Email:         "head@product.local",
		PasswordHash:  "hash",
		DisplayNameJA: "プロダクト部長",
		DisplayNameEN: "Product Head",
		DepartmentID:  product.ID,
		Tier:          org.TierDepartmentHead,
		Locale:        "ja",
		IsActive:      true,
	})
	if err != nil {
		t.Fatalf("CreateUser(productHead) error = %v", err)
	}

	// Valid upward same-department reports_to_id succeeds.
	emp, err := orgSt.CreateUser(ctx, CreateUserInput{
		Email:         "emp@sales.local",
		PasswordHash:  "hash",
		DisplayNameJA: "営業社員",
		DisplayNameEN: "Sales Employee",
		DepartmentID:  sales.ID,
		Tier:          org.TierEmployee,
		ReportsToID:   &salesMgr.ID,
		Locale:        "ja",
		IsActive:      true,
	})
	if err != nil {
		t.Fatalf("CreateUser(emp -> salesMgr) error = %v", err)
	}

	// Cross-department reports_to_id rejected with org.ErrCrossDepartmentManager.
	_, err = orgSt.CreateUser(ctx, CreateUserInput{
		Email:         "cross@sales.local",
		PasswordHash:  "hash",
		DisplayNameJA: "他部門参照",
		DisplayNameEN: "Cross Dept",
		DepartmentID:  sales.ID,
		Tier:          org.TierEmployee,
		ReportsToID:   &productHead.ID,
		Locale:        "ja",
		IsActive:      true,
	})
	if !errors.Is(err, org.ErrCrossDepartmentManager) {
		t.Fatalf("CreateUser(cross dept manager) error = %v, want %v", err, org.ErrCrossDepartmentManager)
	}

	// Tier-inversion / cycle attempt (salesMgr -> emp) rejected.
	_, err = orgSt.UpdateUser(ctx, UpdateUserInput{
		ID:            salesMgr.ID,
		DisplayNameJA: salesMgr.DisplayNameJA,
		DisplayNameEN: salesMgr.DisplayNameEN,
		DepartmentID:  sales.ID,
		Tier:          org.TierManager,
		ReportsToID:   &emp.ID,
		IsActive:      true,
	})
	if !errors.Is(err, org.ErrInvalidTierOrder) {
		t.Fatalf("UpdateUser(mgr -> emp) error = %v, want %v", err, org.ErrInvalidTierOrder)
	}

	// Primary leader validation: cross-department head rejected for sales department.
	_, err = orgSt.UpdateDepartment(ctx, UpdateDepartmentInput{
		ID:                      sales.ID,
		NameJA:                  sales.NameJA,
		NameEN:                  sales.NameEN,
		PrimaryDepartmentHeadID: &productHead.ID,
		IsActive:                true,
	})
	if !errors.Is(err, org.ErrInvalidPrimaryLeader) {
		t.Fatalf("UpdateDepartment(cross-dept head) error = %v, want %v", err, org.ErrInvalidPrimaryLeader)
	}

	// Deleting a department that still has members returns org.ErrDepartmentInUse.
	if err := orgSt.DeleteDepartment(ctx, sales.ID, ""); !errors.Is(err, org.ErrDepartmentInUse) {
		t.Fatalf("DeleteDepartment(sales with users) error = %v, want %v", err, org.ErrDepartmentInUse)
	}
}

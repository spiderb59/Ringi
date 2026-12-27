package catalog_test

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/spiderb59/ringi/internal/catalog"
)

func int64Ptr(v int64) *int64 { return &v }
func strPtr(v string) *string { return &v }

func TestValidateAmountPolicy(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		policy  catalog.AmountPolicy
		amount  *int64
		wantErr bool
	}{
		{name: "required with zero yen", policy: catalog.AmountPolicyRequired, amount: int64Ptr(0)},
		{name: "required with positive yen", policy: catalog.AmountPolicyRequired, amount: int64Ptr(100_000)},
		{name: "required with nil", policy: catalog.AmountPolicyRequired, amount: nil, wantErr: true},
		{name: "required with negative yen", policy: catalog.AmountPolicyRequired, amount: int64Ptr(-1), wantErr: true},
		{name: "optional with nil", policy: catalog.AmountPolicyOptional, amount: nil},
		{name: "optional with positive yen", policy: catalog.AmountPolicyOptional, amount: int64Ptr(500)},
		{name: "optional with negative yen", policy: catalog.AmountPolicyOptional, amount: int64Ptr(-10), wantErr: true},
		{name: "none with nil", policy: catalog.AmountPolicyNone, amount: nil},
		{name: "none with amount provided", policy: catalog.AmountPolicyNone, amount: int64Ptr(0), wantErr: true},
		{name: "unknown policy", policy: catalog.AmountPolicy("invalid"), amount: nil, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := catalog.ValidateAmountPolicy(tc.policy, tc.amount)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				var ve *catalog.ValidationError
				if !errors.As(err, &ve) {
					t.Fatalf("expected ValidationError, got %T: %v", err, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestResolveChain_AmountBoundariesAndRoles(t *testing.T) {
	t.Parallel()

	applicant := catalog.Applicant{ID: "u-applicant", DepartmentID: "dept-1"}
	chief := catalog.Approver{ID: "u-chief", DisplayNameJA: "課長", DisplayNameEN: "Chief", IsActive: true}
	headA := catalog.Approver{ID: "u-head-a", DisplayNameJA: "部長A", DisplayNameEN: "Head A", IsActive: true}
	headB := catalog.Approver{ID: "u-head-b", DisplayNameJA: "部長B", DisplayNameEN: "Head B", IsActive: true}
	finance := catalog.Approver{ID: "u-fin-1", DisplayNameJA: "経理", DisplayNameEN: "Finance", IsActive: true}
	exec := catalog.Approver{ID: "u-exec", DisplayNameJA: "役員", DisplayNameEN: "Exec", IsActive: true}
	inactive := catalog.Approver{ID: "u-inactive", DisplayNameJA: "退職", DisplayNameEN: "Inactive", IsActive: false}

	users := map[string]catalog.Approver{
		applicant.ID: {ID: applicant.ID, DisplayNameJA: "申請者", DisplayNameEN: "Applicant", IsActive: true},
		chief.ID:     chief,
		headA.ID:     headA,
		headB.ID:     headB,
		finance.ID:   finance,
		exec.ID:      exec,
		inactive.ID:  inactive,
	}

	steps := []catalog.WorkflowStep{
		{
			Position:   1,
			NameJA:     "課長承認",
			NameEN:     "Section Chief Approval",
			TargetKind: catalog.TargetKindRole,
			TargetRole: catalog.TargetRoleSectionChief,
		},
		{
			Position:     2,
			NameJA:       "部長承認",
			NameEN:       "Department Head Approval",
			TargetKind:   catalog.TargetKindRole,
			TargetRole:   catalog.TargetRoleDepartmentHead,
			MinAmountYen: int64Ptr(100_000),
		},
		{
			Position:     3,
			NameJA:       "経理承認",
			NameEN:       "Finance Approval",
			TargetKind:   catalog.TargetKindRole,
			TargetRole:   catalog.TargetRoleFinanceApprover,
			MinAmountYen: int64Ptr(100_000),
		},
	}

	baseLeaders := catalog.DepartmentLeaders{
		PrimarySectionChiefID:   chief.ID,
		SectionChiefs:           []catalog.Approver{chief},
		PrimaryDepartmentHeadID: headB.ID,
		DepartmentHeads:         []catalog.Approver{headB, headA},
	}

	tests := []struct {
		name        string
		applicant   catalog.Applicant
		leaders     catalog.DepartmentLeaders
		finance     []catalog.Approver
		steps       []catalog.WorkflowStep
		policy      catalog.AmountPolicy
		amount      *int64
		wantIDs     []string
		wantErr     error
		wantInvalid bool
	}{
		{
			name:      "99_999 excludes 100_000 threshold steps",
			applicant: applicant,
			leaders:   baseLeaders,
			finance:   []catalog.Approver{finance},
			steps:     steps,
			policy:    catalog.AmountPolicyRequired,
			amount:    int64Ptr(99_999),
			wantIDs:   []string{chief.ID},
		},
		{
			name:      "100_000 includes threshold steps (inclusive) and prefers primary head",
			applicant: applicant,
			leaders:   baseLeaders,
			finance:   []catalog.Approver{finance},
			steps:     steps,
			policy:    catalog.AmountPolicyRequired,
			amount:    int64Ptr(100_000),
			wantIDs:   []string{chief.ID, headB.ID, finance.ID},
		},
		{
			name:      "100_001 includes threshold steps",
			applicant: applicant,
			leaders:   baseLeaders,
			finance:   []catalog.Approver{finance},
			steps:     steps,
			policy:    catalog.AmountPolicyRequired,
			amount:    int64Ptr(100_001),
			wantIDs:   []string{chief.ID, headB.ID, finance.ID},
		},
		{
			name:      "multi-department-head without primary resolves deterministically by ID ASC",
			applicant: applicant,
			leaders: catalog.DepartmentLeaders{
				PrimarySectionChiefID: chief.ID,
				SectionChiefs:         []catalog.Approver{chief},
				DepartmentHeads:       []catalog.Approver{headB, headA},
			},
			finance: []catalog.Approver{finance},
			steps:   steps,
			policy:  catalog.AmountPolicyRequired,
			amount:  int64Ptr(100_000),
			wantIDs: []string{chief.ID, headA.ID, finance.ID},
		},
		{
			name:      "Q2=B self-approval rejected when applicant is resolved section chief",
			applicant: catalog.Applicant{ID: chief.ID, DepartmentID: "dept-1"},
			leaders:   baseLeaders,
			finance:   []catalog.Approver{finance},
			steps:     steps,
			policy:    catalog.AmountPolicyRequired,
			amount:    int64Ptr(1_000),
			wantErr:   catalog.ErrSelfApproval,
		},
		{
			name:      "Q2=B self-approval rejected for named user step",
			applicant: catalog.Applicant{ID: exec.ID, DepartmentID: "dept-1"},
			leaders:   baseLeaders,
			finance:   []catalog.Approver{finance},
			steps: []catalog.WorkflowStep{
				{
					Position:     1,
					NameJA:       "役員承認",
					NameEN:       "Exec Approval",
					TargetKind:   catalog.TargetKindUser,
					TargetUserID: strPtr(exec.ID),
				},
			},
			policy:  catalog.AmountPolicyNone,
			amount:  nil,
			wantErr: catalog.ErrSelfApproval,
		},
		{
			name:      "zero eligible section chief returns ErrNoEligibleApprover",
			applicant: applicant,
			leaders:   catalog.DepartmentLeaders{},
			finance:   []catalog.Approver{finance},
			steps:     steps,
			policy:    catalog.AmountPolicyRequired,
			amount:    int64Ptr(1_000),
			wantErr:   catalog.ErrNoEligibleApprover,
		},
		{
			name:      "zero eligible finance approver returns ErrNoEligibleApprover",
			applicant: applicant,
			leaders:   baseLeaders,
			finance:   nil,
			steps:     steps,
			policy:    catalog.AmountPolicyRequired,
			amount:    int64Ptr(100_000),
			wantErr:   catalog.ErrNoEligibleApprover,
		},
		{
			name:      "inactive named user returns ErrNoEligibleApprover",
			applicant: applicant,
			leaders:   baseLeaders,
			finance:   []catalog.Approver{finance},
			steps: []catalog.WorkflowStep{
				{
					Position:     1,
					NameJA:       "固定承認",
					NameEN:       "Named Approval",
					TargetKind:   catalog.TargetKindUser,
					TargetUserID: strPtr(inactive.ID),
				},
			},
			policy:  catalog.AmountPolicyNone,
			amount:  nil,
			wantErr: catalog.ErrNoEligibleApprover,
		},
		{
			name:        "negative amount rejected with ValidationError",
			applicant:   applicant,
			leaders:     baseLeaders,
			finance:     []catalog.Approver{finance},
			steps:       steps,
			policy:      catalog.AmountPolicyRequired,
			amount:      int64Ptr(-500),
			wantInvalid: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := catalog.ResolveChain(tc.applicant, tc.leaders, tc.finance, users, tc.steps, tc.policy, tc.amount)
			if tc.wantInvalid {
				var ve *catalog.ValidationError
				if !errors.As(err, &ve) {
					t.Fatalf("expected ValidationError, got %v", err)
				}
				return
			}
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			var gotIDs []string
			for _, step := range got {
				gotIDs = append(gotIDs, step.ApproverUserID)
			}
			if diff := cmp.Diff(tc.wantIDs, gotIDs); diff != "" {
				t.Fatalf("resolved approver IDs mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

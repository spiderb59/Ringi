package workflow_test

import (
	"errors"
	"testing"

	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/workflow"
)

func TestCanView_IDORMatrix(t *testing.T) {
	t.Parallel()

	draft := workflow.Request{
		ID:           "r-draft",
		ApplicantID:  "u-applicant",
		DepartmentID: "dept-sales",
		Status:       workflow.StatusDraft,
	}
	submitted := workflow.Request{
		ID:           "r-sub",
		ApplicantID:  "u-applicant",
		DepartmentID: "dept-sales",
		Status:       workflow.StatusInReview,
	}
	proxyActorID := "u-proxy-acted"
	steps := []workflow.StepInstance{
		{Position: 1, AssigneeUserID: "u-chief", ActedByUserID: &proxyActorID, Status: workflow.StepStatusApproved},
		{Position: 2, AssigneeUserID: "u-finance", Status: workflow.StepStatusActive},
	}
	watchers := []workflow.Watcher{
		{RequestID: submitted.ID, UserID: "u-watcher"},
	}

	tests := []struct {
		name   string
		req    workflow.Request
		actor  workflow.Actor
		tier   org.Tier
		wantOK bool
	}{
		{
			name:   "draft visible to applicant",
			req:    draft,
			actor:  workflow.Actor{UserID: "u-applicant", DepartmentID: "dept-sales", Tier: org.TierEmployee},
			tier:   org.TierEmployee,
			wantOK: true,
		},
		{
			name:   "draft hidden from same-dept head",
			req:    draft,
			actor:  workflow.Actor{UserID: "u-head", DepartmentID: "dept-sales", Tier: org.TierDepartmentHead},
			tier:   org.TierEmployee,
			wantOK: false,
		},
		{
			name:   "draft hidden from auditor",
			req:    draft,
			actor:  workflow.Actor{UserID: "u-auditor", DepartmentID: "dept-audit", Tier: org.TierEmployee, Permissions: []string{workflow.PermRequestsReadAllSubmitted}},
			tier:   org.TierEmployee,
			wantOK: false,
		},
		{
			name:   "submitted visible to applicant",
			req:    submitted,
			actor:  workflow.Actor{UserID: "u-applicant", DepartmentID: "dept-sales", Tier: org.TierEmployee},
			tier:   org.TierEmployee,
			wantOK: true,
		},
		{
			name:   "submitted visible to same-dept manager (upward)",
			req:    submitted,
			actor:  workflow.Actor{UserID: "u-mgr", DepartmentID: "dept-sales", Tier: org.TierManager},
			tier:   org.TierEmployee,
			wantOK: true,
		},
		{
			name:   "submitted visible to same-dept head (upward)",
			req:    submitted,
			actor:  workflow.Actor{UserID: "u-head", DepartmentID: "dept-sales", Tier: org.TierDepartmentHead},
			tier:   org.TierEmployee,
			wantOK: true,
		},
		{
			name:   "submitted hidden from same-dept peer (IDOR 404)",
			req:    submitted,
			actor:  workflow.Actor{UserID: "u-peer", DepartmentID: "dept-sales", Tier: org.TierEmployee},
			tier:   org.TierEmployee,
			wantOK: false,
		},
		{
			name:   "submitted hidden from subordinate (IDOR 404)",
			req:    submitted,
			actor:  workflow.Actor{UserID: "u-sub", DepartmentID: "dept-sales", Tier: org.TierEmployee},
			tier:   org.TierManager,
			wantOK: false,
		},
		{
			name:   "submitted hidden from cross-dept head (IDOR 404)",
			req:    submitted,
			actor:  workflow.Actor{UserID: "u-other-head", DepartmentID: "dept-product", Tier: org.TierDepartmentHead},
			tier:   org.TierEmployee,
			wantOK: false,
		},
		{
			name:   "submitted visible to cross-dept step assignee",
			req:    submitted,
			actor:  workflow.Actor{UserID: "u-finance", DepartmentID: "dept-finance", Tier: org.TierEmployee},
			tier:   org.TierEmployee,
			wantOK: true,
		},
		{
			name:   "submitted visible to active watcher",
			req:    submitted,
			actor:  workflow.Actor{UserID: "u-watcher", DepartmentID: "dept-product", Tier: org.TierEmployee},
			tier:   org.TierEmployee,
			wantOK: true,
		},
		{
			name:   "submitted hidden from removed watcher (IDOR 404)",
			req:    submitted,
			actor:  workflow.Actor{UserID: "u-ex-watcher", DepartmentID: "dept-product", Tier: org.TierEmployee},
			tier:   org.TierEmployee,
			wantOK: false,
		},
		{
			name:   "submitted visible to auditor",
			req:    submitted,
			actor:  workflow.Actor{UserID: "u-auditor", DepartmentID: "dept-audit", Tier: org.TierEmployee, Permissions: []string{workflow.PermRequestsReadAllSubmitted}},
			tier:   org.TierEmployee,
			wantOK: true,
		},
		{
			name:   "submitted visible to proxy delegate who acted on step",
			req:    submitted,
			actor:  workflow.Actor{UserID: proxyActorID, DepartmentID: "dept-cs", Tier: org.TierManager},
			tier:   org.TierEmployee,
			wantOK: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := workflow.CanView(tc.actor, tc.req, tc.tier, steps, watchers)
			if got != tc.wantOK {
				t.Fatalf("CanView() = %v, want %v", got, tc.wantOK)
			}
		})
	}
}

func TestCanActOnStep(t *testing.T) {
	t.Parallel()

	req := workflow.Request{ID: "r-1", ApplicantID: "u-app", Status: workflow.StatusInReview}
	step := workflow.StepInstance{ID: "s-1", AssigneeUserID: "u-chief", Status: workflow.StepStatusActive}

	cases := []struct {
		name         string
		actor        workflow.Actor
		req          workflow.Request
		step         workflow.StepInstance
		proxyAllowed bool
		wantErr      error
	}{
		{
			name:    "direct assignee allowed",
			actor:   workflow.Actor{UserID: "u-chief", Permissions: []string{workflow.PermStepsActAssigned}},
			req:     req,
			step:    step,
			wantErr: nil,
		},
		{
			name:         "verified proxy delegate allowed",
			actor:        workflow.Actor{UserID: "u-proxy", Permissions: []string{workflow.PermStepsActAssigned}},
			req:          req,
			step:         step,
			proxyAllowed: true,
			wantErr:      nil,
		},
		{
			name:         "proxy self-approval forbidden",
			actor:        workflow.Actor{UserID: "u-app", Permissions: []string{workflow.PermStepsActAssigned}},
			req:          req,
			step:         step,
			proxyAllowed: true,
			wantErr:      workflow.ErrForbidden,
		},
		{
			name:    "missing steps:act_assigned forbidden",
			actor:   workflow.Actor{UserID: "u-chief"},
			req:     req,
			step:    step,
			wantErr: workflow.ErrForbidden,
		},
		{
			name:    "non-assignee without proxy forbidden",
			actor:   workflow.Actor{UserID: "u-other", Permissions: []string{workflow.PermStepsActAssigned}},
			req:     req,
			step:    step,
			wantErr: workflow.ErrForbidden,
		},
		{
			name:    "inactive step returns conflict",
			actor:   workflow.Actor{UserID: "u-chief", Permissions: []string{workflow.PermStepsActAssigned}},
			req:     req,
			step:    workflow.StepInstance{ID: "s-1", AssigneeUserID: "u-chief", Status: workflow.StepStatusApproved},
			wantErr: workflow.ErrConflict,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := workflow.CanActOnStep(tc.actor, tc.req, tc.step, tc.proxyAllowed); !errors.Is(err, tc.wantErr) {
				t.Fatalf("CanActOnStep() = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

package org_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/spiderb59/ringi/internal/org"
)

type stubPermReader struct {
	userPerms map[string][]org.Permission
	userErr   error
	rolePerms []org.Permission
	roleErr   error
}

func (s *stubPermReader) GetUserPermissions(_ context.Context, userID string) ([]org.Permission, error) {
	if s.userErr != nil {
		return nil, s.userErr
	}
	return s.userPerms[userID], nil
}

func (s *stubPermReader) GetRolePermissions(_ context.Context, _ []string) ([]org.Permission, error) {
	if s.roleErr != nil {
		return nil, s.roleErr
	}
	return s.rolePerms, nil
}

type deniedCall struct {
	actorID    string
	targetType string
	targetID   string
	action     string
	missing    []org.Permission
}

type stubDeniedAuditor struct {
	calls []deniedCall
	err   error
}

func (s *stubDeniedAuditor) RecordActionDenied(_ context.Context, actorID, targetType, targetID, action string, missing []org.Permission) error {
	s.calls = append(s.calls, deniedCall{
		actorID:    actorID,
		targetType: targetType,
		targetID:   targetID,
		action:     action,
		missing:    missing,
	})
	return s.err
}

func TestPermissionPartition_ExhaustiveAndDisjoint(t *testing.T) {
	t.Parallel()

	all := org.AllPermissions()
	priv := org.PrivilegedPermissions()
	wf := org.WorkflowPermissions()

	seenPriv := make(map[org.Permission]int, len(priv))
	for _, p := range priv {
		seenPriv[p]++
		if !p.Valid() {
			t.Fatalf("privileged permission %q is not in closed catalog", p)
		}
		if !p.IsPrivileged() {
			t.Fatalf("privileged permission %q reported IsPrivileged()=false", p)
		}
	}
	for p, count := range seenPriv {
		if count != 1 {
			t.Fatalf("duplicate privileged permission %q (count=%d)", p, count)
		}
	}

	seenWF := make(map[org.Permission]int, len(wf))
	for _, p := range wf {
		seenWF[p]++
		if !p.Valid() {
			t.Fatalf("workflow permission %q is not in closed catalog", p)
		}
		if p.IsPrivileged() {
			t.Fatalf("workflow permission %q reported IsPrivileged()=true", p)
		}
		if seenPriv[p] > 0 {
			t.Fatalf("permission %q appears in both privileged and workflow partitions", p)
		}
	}
	for p, count := range seenWF {
		if count != 1 {
			t.Fatalf("duplicate workflow permission %q (count=%d)", p, count)
		}
	}

	for _, p := range all {
		inPriv := seenPriv[p] == 1
		inWF := seenWF[p] == 1
		if inPriv == inWF {
			t.Fatalf("permission %q must belong to exactly one partition (privileged=%v, workflow=%v)", p, inPriv, inWF)
		}
	}

	union := append(slices.Clone(priv), wf...)
	slices.Sort(union)
	want := slices.Clone(all)
	slices.Sort(want)
	if diff := cmp.Diff(want, union); diff != "" {
		t.Fatalf("partition union mismatch (-AllPermissions +union):\n%s", diff)
	}
}

func TestIsPrivilegedPermissionSubset_IgnoresWorkflowPermissions(t *testing.T) {
	t.Parallel()

	target := []org.Permission{
		org.PermRequestsCreate,
		org.PermRequestsReadOwn,
		org.PermStepsActAssigned,
		org.PermDelegationsManageOwn,
		org.PermRequestsReadDepartmentSubordinates,
		org.PermRequestsReadAllSubmitted,
	}
	if !org.IsPrivilegedPermissionSubset(target, []org.Permission{org.PermUsersManage}) {
		t.Fatal("expected workflow-only target to be manageable by users:manage actor")
	}
	if got := org.MissingPrivilegedPermissions(target, nil); len(got) != 0 {
		t.Fatalf("expected no missing privileged permissions, got %v", got)
	}

	withAudit := append(slices.Clone(target), org.PermAuditRead)
	gotMissing := org.MissingPrivilegedPermissions(withAudit, []org.Permission{org.PermUsersManage})
	if diff := cmp.Diff([]org.Permission{org.PermAuditRead}, gotMissing); diff != "" {
		t.Fatalf("MissingPrivilegedPermissions mismatch (-want +got):\n%s", diff)
	}
}

func TestIsPermissionSubset(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		required []org.Permission
		held     []org.Permission
		want     bool
		missing  []org.Permission
	}{
		{
			name:     "empty required is always subset",
			required: nil,
			held:     []org.Permission{org.PermUsersManage},
			want:     true,
		},
		{
			name:     "equal sets",
			required: []org.Permission{org.PermUsersManage, org.PermRBACManage},
			held:     []org.Permission{org.PermRBACManage, org.PermUsersManage},
			want:     true,
		},
		{
			name:     "strict subset",
			required: []org.Permission{org.PermUsersManage},
			held:     []org.Permission{org.PermUsersManage, org.PermRBACManage},
			want:     true,
		},
		{
			name:     "missing one sorted and deduplicated",
			required: []org.Permission{org.PermUsersManage, org.PermDepartmentsManage, org.PermAuditRead, org.PermAuditRead},
			held:     []org.Permission{org.PermUsersManage},
			want:     false,
			missing:  []org.Permission{org.PermAuditRead, org.PermDepartmentsManage},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			gotMissing := org.MissingPermissions(tc.required, tc.held)
			if diff := cmp.Diff(tc.missing, gotMissing); diff != "" {
				t.Fatalf("MissingPermissions mismatch (-want +got):\n%s", diff)
			}
			if got := org.IsPermissionSubset(tc.required, tc.held); got != tc.want {
				t.Fatalf("IsPermissionSubset() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestService_Authorization(t *testing.T) {
	t.Parallel()

	t.Run("target user allowed when permissions are subset", func(t *testing.T) {
		t.Parallel()
		perms := &stubPermReader{userPerms: map[string][]org.Permission{
			"u-low": {org.PermRequestsCreate},
		}}
		auditor := &stubDeniedAuditor{}
		svc := org.NewService(nil, nil, nil).WithAuthorization(perms, auditor)

		err := svc.AuthorizeTargetUser(t.Context(), "actor-1", []org.Permission{org.PermUsersManage, org.PermRequestsCreate}, "u-low", "user.deactivate")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(auditor.calls) != 0 {
			t.Fatalf("expected no audit calls, got %+v", auditor.calls)
		}
	})

	t.Run("target user denied and audited when actor lacks permission", func(t *testing.T) {
		t.Parallel()
		perms := &stubPermReader{userPerms: map[string][]org.Permission{
			"u-admin": {org.PermUsersManage, org.PermRBACManage},
		}}
		auditor := &stubDeniedAuditor{}
		svc := org.NewService(nil, nil, nil).WithAuthorization(perms, auditor)

		err := svc.AuthorizeTargetUser(t.Context(), "actor-1", []org.Permission{org.PermUsersManage}, "u-admin", "user.deactivate")
		if !errors.Is(err, org.ErrForbidden) {
			t.Fatalf("got err %v, want ErrForbidden", err)
		}
		want := []deniedCall{{
			actorID:    "actor-1",
			targetType: "user",
			targetID:   "u-admin",
			action:     "user.deactivate",
			missing:    []org.Permission{org.PermRBACManage},
		}}
		if diff := cmp.Diff(want, auditor.calls, cmp.AllowUnexported(deniedCall{})); diff != "" {
			t.Fatalf("denied audit mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("target lookup error passes through without audit", func(t *testing.T) {
		t.Parallel()
		wantErr := errors.New("not found")
		perms := &stubPermReader{userErr: wantErr}
		auditor := &stubDeniedAuditor{}
		svc := org.NewService(nil, nil, nil).WithAuthorization(perms, auditor)

		err := svc.AuthorizeTargetUser(t.Context(), "actor-1", []org.Permission{org.PermUsersManage}, "u-missing", "user.update")
		if !errors.Is(err, wantErr) {
			t.Fatalf("got err %v, want %v", err, wantErr)
		}
		if len(auditor.calls) != 0 {
			t.Fatalf("expected no audit calls, got %+v", auditor.calls)
		}
	})

	t.Run("role assignment denied when role grants permission actor lacks", func(t *testing.T) {
		t.Parallel()
		perms := &stubPermReader{rolePerms: []org.Permission{org.PermDepartmentsManage, org.PermUsersManage}}
		auditor := &stubDeniedAuditor{}
		svc := org.NewService(nil, nil, nil).WithAuthorization(perms, auditor)

		err := svc.AuthorizeRoleAssignment(t.Context(), "actor-1", []org.Permission{org.PermUsersManage, org.PermRBACManage}, "u-target", []string{"r-admin"}, "user.assign_roles")
		if !errors.Is(err, org.ErrForbidden) {
			t.Fatalf("got err %v, want ErrForbidden", err)
		}
		if len(auditor.calls) != 1 || auditor.calls[0].action != "user.assign_roles" {
			t.Fatalf("unexpected audit calls: %+v", auditor.calls)
		}
	})

	t.Run("role permissions denied when actor lacks granted permission", func(t *testing.T) {
		t.Parallel()
		auditor := &stubDeniedAuditor{}
		svc := org.NewService(nil, nil, nil).WithAuthorization(nil, auditor)

		err := svc.AuthorizeRolePermissions(t.Context(), "actor-1", []org.Permission{org.PermRBACManage}, "r-1", []org.Permission{org.PermDepartmentsManage}, "role.create")
		if !errors.Is(err, org.ErrForbidden) {
			t.Fatalf("got err %v, want ErrForbidden", err)
		}
		if len(auditor.calls) != 1 || auditor.calls[0].targetType != "role" {
			t.Fatalf("unexpected audit calls: %+v", auditor.calls)
		}
	})
}

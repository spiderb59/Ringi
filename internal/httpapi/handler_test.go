package httpapi_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/spiderb59/ringi/internal/audit"
	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/catalog"
	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/notify"
	"github.com/spiderb59/ringi/internal/opsdash"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/workflow"
)

type stubWorkflowFlow struct{}

func (stubWorkflowFlow) ListPendingDashboard(context.Context, workflow.Actor, workflow.ListParams) (workflow.PendingPage, error) {
	return workflow.PendingPage{}, nil
}
func (stubWorkflowFlow) ListMyRequests(context.Context, workflow.Actor, workflow.ListParams) (workflow.RequestPage, error) {
	return workflow.RequestPage{}, nil
}
func (stubWorkflowFlow) ListWatchedRequests(context.Context, workflow.Actor, workflow.ListParams) (workflow.RequestPage, error) {
	return workflow.RequestPage{}, nil
}
func (stubWorkflowFlow) ListDepartmentRequests(context.Context, workflow.Actor, workflow.ListParams) (workflow.RequestPage, error) {
	return workflow.RequestPage{}, nil
}
func (stubWorkflowFlow) CreateDraft(context.Context, workflow.Actor, workflow.CreateDraftInput) (workflow.RequestDetail, error) {
	return workflow.RequestDetail{}, nil
}
func (stubWorkflowFlow) GetDetail(context.Context, workflow.Actor, string) (workflow.RequestDetail, error) {
	return workflow.RequestDetail{}, nil
}
func (stubWorkflowFlow) UpdateDraft(context.Context, workflow.Actor, string, workflow.UpdateDraftInput) (workflow.RequestDetail, error) {
	return workflow.RequestDetail{}, nil
}
func (stubWorkflowFlow) DeleteDraft(context.Context, workflow.Actor, string) error { return nil }
func (stubWorkflowFlow) Submit(context.Context, workflow.Actor, string) (workflow.RequestDetail, error) {
	return workflow.RequestDetail{}, nil
}
func (stubWorkflowFlow) Resubmit(context.Context, workflow.Actor, string) (workflow.RequestDetail, error) {
	return workflow.RequestDetail{}, nil
}
func (stubWorkflowFlow) Withdraw(context.Context, workflow.Actor, string, string) (workflow.RequestDetail, error) {
	return workflow.RequestDetail{}, nil
}
func (stubWorkflowFlow) GetPrintPayload(context.Context, workflow.Actor, string) (workflow.RequestDetail, error) {
	return workflow.RequestDetail{}, nil
}
func (stubWorkflowFlow) DecideStep(context.Context, workflow.Actor, string, string, workflow.StepStatus, string) (workflow.RequestDetail, error) {
	return workflow.RequestDetail{}, nil
}
func (stubWorkflowFlow) ListWatchers(context.Context, workflow.Actor, string) ([]workflow.Watcher, error) {
	return nil, nil
}
func (stubWorkflowFlow) AddWatcher(context.Context, workflow.Actor, string, string) ([]workflow.Watcher, error) {
	return nil, nil
}
func (stubWorkflowFlow) RemoveWatcher(context.Context, workflow.Actor, string, string) error {
	return nil
}
func (stubWorkflowFlow) ListComments(context.Context, workflow.Actor, string) ([]workflow.Comment, error) {
	return nil, nil
}
func (stubWorkflowFlow) CreateComment(context.Context, workflow.Actor, string, string) (workflow.Comment, error) {
	return workflow.Comment{}, nil
}

type stubCatalogFlow struct{}

func (stubCatalogFlow) ListActiveRequestTypes(context.Context, catalog.ListParams) (catalog.RequestTypePage, error) {
	return catalog.RequestTypePage{}, nil
}
func (stubCatalogFlow) GetActiveRequestType(context.Context, string) (catalog.RequestType, error) {
	return catalog.RequestType{}, nil
}
func (stubCatalogFlow) PreviewChain(context.Context, catalog.Actor, string, *int64) (catalog.PreviewChainResult, error) {
	return catalog.PreviewChainResult{}, nil
}
func (stubCatalogFlow) ListAdminRequestTypes(context.Context, catalog.ListParams) (catalog.RequestTypePage, error) {
	return catalog.RequestTypePage{}, nil
}
func (stubCatalogFlow) GetAdminRequestType(context.Context, string) (catalog.RequestTypeDetail, error) {
	return catalog.RequestTypeDetail{}, nil
}
func (stubCatalogFlow) CreateRequestType(context.Context, catalog.Actor, catalog.CreateRequestTypeInput) (catalog.RequestTypeDetail, error) {
	return catalog.RequestTypeDetail{}, nil
}
func (stubCatalogFlow) UpdateRequestType(context.Context, catalog.Actor, string, catalog.UpdateRequestTypeInput) (catalog.RequestTypeDetail, error) {
	return catalog.RequestTypeDetail{}, nil
}
func (stubCatalogFlow) DeleteRequestType(context.Context, catalog.Actor, string) error { return nil }
func (stubCatalogFlow) GetRequestTypeSteps(context.Context, string) ([]catalog.WorkflowStep, error) {
	return nil, nil
}
func (stubCatalogFlow) ReplaceRequestTypeSteps(context.Context, catalog.Actor, string, []catalog.WorkflowStepInput) ([]catalog.WorkflowStep, error) {
	return nil, nil
}

type stubTierLabelStore struct{}

func (stubTierLabelStore) GetTierLabelOverrides(context.Context) (map[org.Tier]org.TierLabel, int, error) {
	return map[org.Tier]org.TierLabel{}, 1, nil
}
func (stubTierLabelStore) SaveTierLabelOverrides(_ context.Context, overrides map[org.Tier]org.TierLabel, expectedVersion int, _ string) (map[org.Tier]org.TierLabel, int, error) {
	return overrides, expectedVersion + 1, nil
}

type stubPasskeyLister struct{}

func (stubPasskeyLister) ListPasskeysByUser(context.Context, string) ([]auth.PasskeyCredential, error) {
	return nil, nil
}

type stubAdminAuthorizer struct{}

func (*stubAdminAuthorizer) AuthorizeTargetUser(context.Context, string, []org.Permission, string, string) error {
	return nil
}
func (*stubAdminAuthorizer) AuthorizeRoleAssignment(context.Context, string, []org.Permission, string, []string, string) error {
	return nil
}
func (*stubAdminAuthorizer) AuthorizeRolePermissions(context.Context, string, []org.Permission, string, []org.Permission, string) error {
	return nil
}

type stubNotifyFlow struct{}

func (stubNotifyFlow) ListDelegations(context.Context, string, bool, int, int) (notify.DelegationPage, error) {
	return notify.DelegationPage{}, nil
}
func (stubNotifyFlow) CreateDelegation(context.Context, string, []string, string, string, time.Time, time.Time, string) (notify.Delegation, error) {
	return notify.Delegation{}, nil
}
func (stubNotifyFlow) UpdateDelegation(context.Context, string, []string, string, time.Time, time.Time, string) (notify.Delegation, error) {
	return notify.Delegation{}, nil
}
func (stubNotifyFlow) RevokeDelegation(context.Context, string, []string, string) error {
	return nil
}
func (stubNotifyFlow) ListNotifications(context.Context, string, bool, int, int) (notify.NotificationPage, error) {
	return notify.NotificationPage{}, nil
}
func (stubNotifyFlow) UnreadCount(context.Context, string) (int64, error) { return 0, nil }
func (stubNotifyFlow) MarkRead(context.Context, string, string) error     { return nil }
func (stubNotifyFlow) MarkAllRead(context.Context, string) (int64, error) { return 0, nil }

type stubOpsAuditFlow struct{}

func (stubOpsAuditFlow) ListAuditEvents(context.Context, string, string, string, string, int, int) (opsdash.AuditEventPage, error) {
	return opsdash.AuditEventPage{}, nil
}
func (stubOpsAuditFlow) ExportAuditEvents(context.Context, string, string, string, string, string) ([]audit.EventRow, error) {
	return nil, nil
}
func (stubOpsAuditFlow) GetOpsSummary(context.Context) (opsdash.OpsSummary, error) {
	return opsdash.OpsSummary{}, nil
}
func (stubOpsAuditFlow) TriggerReminderSweep(context.Context) (int, error) { return 0, nil }

func validHandlerDeps(t *testing.T) httpapi.HandlerDeps {
	t.Helper()
	return httpapi.HandlerDeps{
		Login:          &stubLoginFlow{},
		OTP:            &stubOTPFlow{},
		PasskeyLogin:   &stubPasskeyLoginFlow{},
		PasskeyReg:     &stubPasskeyRegFlow{},
		Account:        &stubAccountFlow{},
		Sessions:       &stubSessionRevoker{},
		Preferences:    &stubPreferencesUpdater{},
		PasskeyList:    stubPasskeyLister{},
		PasskeyManage:  &stubPasskeyMutator{},
		UserSecurity:   &stubAdminUserSecurity{},
		UserProvision:  &stubUserProvisioner{},
		UserRoles:      &stubUserRoleAssigner{},
		AdminAuth:      &stubAdminAuthorizer{},
		ActiveDepts:    &stubActiveDeptLister{},
		AdminDeptRead:  &stubAdminDeptReader{},
		AdminDeptWrite: &stubAdminDeptWriter{},
		UserDirectory:  &stubUserDirectoryLister{},
		AdminUserRead:  &stubAdminUserReader{},
		AdminUserWrite: &stubAdminUserWriter{},
		Permissions:    &stubPermissionLister{},
		AdminRoleRead:  &stubAdminRoleReader{},
		AdminRoleWrite: &stubAdminRoleWriter{},
		TierLabels:     stubTierLabelStore{},
		Catalog:        stubCatalogFlow{},
		Workflow:       stubWorkflowFlow{},
		Notify:         stubNotifyFlow{},
		OpsAudit:       stubOpsAuditFlow{},
	}
}

func TestHandlerDeps_Validate(t *testing.T) {
	t.Parallel()

	t.Run("fully_populated_deps_returns_nil", func(t *testing.T) {
		t.Parallel()
		deps := validHandlerDeps(t)
		if err := deps.Validate(); err != nil {
			t.Fatalf("Validate() unexpected error: %v", err)
		}
	})

	t.Run("each_nil_field_reported", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			field string
			clear func(*httpapi.HandlerDeps)
		}{
			{field: "Login", clear: func(d *httpapi.HandlerDeps) { d.Login = nil }},
			{field: "OTP", clear: func(d *httpapi.HandlerDeps) { d.OTP = nil }},
			{field: "PasskeyLogin", clear: func(d *httpapi.HandlerDeps) { d.PasskeyLogin = nil }},
			{field: "PasskeyReg", clear: func(d *httpapi.HandlerDeps) { d.PasskeyReg = nil }},
			{field: "Account", clear: func(d *httpapi.HandlerDeps) { d.Account = nil }},
			{field: "Sessions", clear: func(d *httpapi.HandlerDeps) { d.Sessions = nil }},
			{field: "Preferences", clear: func(d *httpapi.HandlerDeps) { d.Preferences = nil }},
			{field: "PasskeyList", clear: func(d *httpapi.HandlerDeps) { d.PasskeyList = nil }},
			{field: "PasskeyManage", clear: func(d *httpapi.HandlerDeps) { d.PasskeyManage = nil }},
			{field: "UserSecurity", clear: func(d *httpapi.HandlerDeps) { d.UserSecurity = nil }},
			{field: "UserProvision", clear: func(d *httpapi.HandlerDeps) { d.UserProvision = nil }},
			{field: "UserRoles", clear: func(d *httpapi.HandlerDeps) { d.UserRoles = nil }},
			{field: "AdminAuth", clear: func(d *httpapi.HandlerDeps) { d.AdminAuth = nil }},
			{field: "ActiveDepts", clear: func(d *httpapi.HandlerDeps) { d.ActiveDepts = nil }},
			{field: "AdminDeptRead", clear: func(d *httpapi.HandlerDeps) { d.AdminDeptRead = nil }},
			{field: "AdminDeptWrite", clear: func(d *httpapi.HandlerDeps) { d.AdminDeptWrite = nil }},
			{field: "UserDirectory", clear: func(d *httpapi.HandlerDeps) { d.UserDirectory = nil }},
			{field: "AdminUserRead", clear: func(d *httpapi.HandlerDeps) { d.AdminUserRead = nil }},
			{field: "AdminUserWrite", clear: func(d *httpapi.HandlerDeps) { d.AdminUserWrite = nil }},
			{field: "Permissions", clear: func(d *httpapi.HandlerDeps) { d.Permissions = nil }},
			{field: "AdminRoleRead", clear: func(d *httpapi.HandlerDeps) { d.AdminRoleRead = nil }},
			{field: "AdminRoleWrite", clear: func(d *httpapi.HandlerDeps) { d.AdminRoleWrite = nil }},
			{field: "TierLabels", clear: func(d *httpapi.HandlerDeps) { d.TierLabels = nil }},
			{field: "Catalog", clear: func(d *httpapi.HandlerDeps) { d.Catalog = nil }},
			{field: "Workflow", clear: func(d *httpapi.HandlerDeps) { d.Workflow = nil }},
			{field: "Notify", clear: func(d *httpapi.HandlerDeps) { d.Notify = nil }},
			{field: "OpsAudit", clear: func(d *httpapi.HandlerDeps) { d.OpsAudit = nil }},
		}

		numFields := reflect.TypeFor[httpapi.HandlerDeps]().NumField()
		if len(cases) != numFields {
			t.Fatalf("test table covers %d fields, want %d fields on HandlerDeps", len(cases), numFields)
		}

		for _, tc := range cases {
			t.Run(tc.field, func(t *testing.T) {
				t.Parallel()
				deps := validHandlerDeps(t)
				tc.clear(&deps)

				err := deps.Validate()
				if err == nil {
					t.Fatalf("Validate() with nil %s = nil, want error naming %s", tc.field, tc.field)
				}
				want := "missing required handler dependencies: " + tc.field
				if diff := cmp.Diff(want, err.Error()); diff != "" {
					t.Fatalf("Validate() error mismatch (-want +got):\n%s", diff)
				}
			})
		}
	})

	t.Run("typed_nil_pointer_rejected", func(t *testing.T) {
		t.Parallel()
		deps := validHandlerDeps(t)
		var nilLogin *stubLoginFlow
		deps.Login = nilLogin

		err := deps.Validate()
		if err == nil {
			t.Fatal("Validate() with typed-nil Login = nil, want error naming Login")
		}
		want := "missing required handler dependencies: Login"
		if diff := cmp.Diff(want, err.Error()); diff != "" {
			t.Fatalf("Validate() typed-nil error mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("multiple_nil_fields_all_named", func(t *testing.T) {
		t.Parallel()
		deps := validHandlerDeps(t)
		deps.Login = nil
		deps.Sessions = nil
		deps.AdminRoleWrite = nil

		err := deps.Validate()
		if err == nil {
			t.Fatal("Validate() with multiple nil fields = nil, want error")
		}
		want := "missing required handler dependencies: Login, Sessions, AdminRoleWrite"
		if diff := cmp.Diff(want, err.Error()); diff != "" {
			t.Fatalf("Validate() multiple-nil error mismatch (-want +got):\n%s", diff)
		}

		allNilErr := (httpapi.HandlerDeps{}).Validate()
		if allNilErr == nil {
			t.Fatal("Validate() on zero HandlerDeps = nil, want error naming all fields")
		}
		wantAll := "missing required handler dependencies: Login, OTP, PasskeyLogin, PasskeyReg, Account, Sessions, Preferences, PasskeyList, PasskeyManage, UserSecurity, UserProvision, UserRoles, AdminAuth, ActiveDepts, AdminDeptRead, AdminDeptWrite, UserDirectory, AdminUserRead, AdminUserWrite, Permissions, AdminRoleRead, AdminRoleWrite, TierLabels, Catalog, Workflow, Notify, OpsAudit"
		if diff := cmp.Diff(wantAll, allNilErr.Error()); diff != "" {
			t.Fatalf("Validate() all-nil error mismatch (-want +got):\n%s", diff)
		}
	})
}

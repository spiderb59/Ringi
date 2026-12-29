package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/spiderb59/ringi/internal/catalog"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store"
	"github.com/spiderb59/ringi/internal/testgen"
	"github.com/spiderb59/ringi/internal/workflow"
)

type demoEnvAdapter struct {
	orgStore   *store.OrgStore
	orgSvc     *org.Service
	catalogSvc *catalog.Service
	workflow   *store.WorkflowStore
	notify     *store.NotifyStore
}

var _ testgen.DemoEnvironmentOps = (*demoEnvAdapter)(nil)

func newDemoEnvAdapter(
	orgStore *store.OrgStore,
	orgSvc *org.Service,
	catalogSvc *catalog.Service,
	workflowStore *store.WorkflowStore,
	notifyStore *store.NotifyStore,
) *demoEnvAdapter {
	if orgStore == nil || orgSvc == nil || catalogSvc == nil || workflowStore == nil || notifyStore == nil {
		return nil
	}
	return &demoEnvAdapter{
		orgStore:   orgStore,
		orgSvc:     orgSvc,
		catalogSvc: catalogSvc,
		workflow:   workflowStore,
		notify:     notifyStore,
	}
}

func (a *demoEnvAdapter) EnsureDepartment(ctx context.Context, spec testgen.DemoDeptSpec) (string, bool, error) {
	depts, err := a.orgStore.ListAdminDepartments(ctx)
	if err != nil {
		return "", false, fmt.Errorf("list departments: %w", err)
	}
	for _, d := range depts {
		if strings.EqualFold(d.Code, string(spec.Code)) {
			return d.ID, false, nil
		}
	}
	created, err := a.orgStore.CreateDepartment(ctx, store.CreateDepartmentInput{
		Code:     string(spec.Code),
		NameJA:   spec.NameJA,
		NameEN:   spec.NameEN,
		IsActive: true,
	})
	if err != nil {
		return "", false, err
	}
	return created.ID, true, nil
}

func (a *demoEnvAdapter) SetDepartmentLeaders(ctx context.Context, deptID string, chiefID, headID *string) error {
	dept, err := a.orgStore.GetAdminDepartment(ctx, deptID)
	if err != nil {
		return err
	}
	if ptrEqual(dept.PrimarySectionChiefID, chiefID) && ptrEqual(dept.PrimaryDepartmentHeadID, headID) {
		return nil
	}
	_, err = a.orgStore.UpdateDepartment(ctx, store.UpdateDepartmentInput{
		ID:                      dept.ID,
		NameJA:                  dept.NameJA,
		NameEN:                  dept.NameEN,
		PrimarySectionChiefID:   chiefID,
		PrimaryDepartmentHeadID: headID,
		IsActive:                dept.IsActive,
	})
	return err
}

func (a *demoEnvAdapter) EnsurePersonaUser(ctx context.Context, spec testgen.DemoPersonaSpec, deptID, reportsToID string) (string, bool, error) {
	users, err := a.orgStore.ListAdminUsers(ctx, store.UserFilter{})
	if err != nil {
		return "", false, fmt.Errorf("list users: %w", err)
	}
	for _, u := range users {
		if strings.EqualFold(u.Email, spec.Email) {
			return u.ID, false, nil
		}
	}

	roles, err := a.orgStore.ListRoles(ctx)
	if err != nil {
		return "", false, fmt.Errorf("list roles: %w", err)
	}
	roleIDByCode := make(map[string]string, len(roles))
	for _, r := range roles {
		roleIDByCode[r.Code] = r.ID
	}
	roleIDs := make([]string, 0, len(spec.Roles))
	for _, rc := range spec.Roles {
		rid, ok := roleIDByCode[string(rc)]
		if !ok {
			return "", false, fmt.Errorf("built-in role %q not found (run migrate / SeedRBAC first)", rc)
		}
		roleIDs = append(roleIDs, rid)
	}

	var reportsPtr *string
	if strings.TrimSpace(reportsToID) != "" {
		r := strings.TrimSpace(reportsToID)
		reportsPtr = &r
	}
	created, err := a.orgSvc.ProvisionUser(ctx, org.ProvisionUserInput{
		Email:             spec.Email,
		Password:          qaSeedPassword,
		DisplayNameJA:     spec.DisplayNameJA,
		DisplayNameEN:     spec.DisplayNameEN,
		DepartmentID:      deptID,
		Tier:              spec.Tier,
		ReportsToID:       reportsPtr,
		IsFinanceApprover: spec.IsFinanceApprover,
		Locale:            string(spec.Locale),
		RoleIDs:           roleIDs,
	})
	if err != nil {
		return "", false, err
	}
	return created.ID, true, nil
}

func (a *demoEnvAdapter) EnsureRequestType(ctx context.Context, spec testgen.DemoReqTypeSpec) (string, bool, error) {
	page, err := a.catalogSvc.ListAdminRequestTypes(ctx, catalog.ListParams{
		Search: string(spec.Code),
		Limit:  catalog.MaxListLimit,
	})
	if err != nil {
		return "", false, err
	}
	for _, rt := range page.RequestTypes {
		if strings.EqualFold(rt.Code, string(spec.Code)) {
			return rt.ID, false, nil
		}
	}

	actor, err := a.resolveCatalogActor(ctx)
	if err != nil {
		return "", false, err
	}
	created, err := a.catalogSvc.CreateRequestType(ctx, actor, catalog.CreateRequestTypeInput{
		Code:          string(spec.Code),
		NameJA:        spec.NameJA,
		NameEN:        spec.NameEN,
		DescriptionJA: spec.DescriptionJA,
		DescriptionEN: spec.DescriptionEN,
		AmountPolicy:  spec.AmountPolicy,
		FieldDefs:     spec.FieldDefs,
		IsActive:      true,
	})
	if err != nil {
		return "", false, err
	}

	steps := make([]catalog.WorkflowStepInput, 0, len(spec.Steps))
	for _, st := range spec.Steps {
		steps = append(steps, catalog.WorkflowStepInput{
			NameJA:       st.NameJA,
			NameEN:       st.NameEN,
			TargetKind:   catalog.TargetKindRole,
			TargetRole:   st.TargetRole,
			MinAmountYen: st.MinAmountYen,
		})
	}
	if _, err := a.catalogSvc.ReplaceRequestTypeSteps(ctx, actor, created.ID, steps); err != nil {
		return "", false, fmt.Errorf("configure steps for %s: %w", spec.Code, err)
	}
	return created.ID, true, nil
}

func (a *demoEnvAdapter) resolveCatalogActor(ctx context.Context) (catalog.Actor, error) {
	users, err := a.orgStore.ListAdminUsers(ctx, store.UserFilter{})
	if err != nil {
		return catalog.Actor{}, err
	}
	for _, u := range users {
		if strings.EqualFold(u.Email, "ayaka.nakamura@ringi.local") {
			return catalog.Actor{UserID: u.ID, DepartmentID: u.DepartmentID}, nil
		}
	}
	for _, u := range users {
		if u.IsActive {
			return catalog.Actor{UserID: u.ID, DepartmentID: u.DepartmentID}, nil
		}
	}
	return catalog.Actor{}, fmt.Errorf("no active user available to author catalog request types")
}

func (a *demoEnvAdapter) EnsureDelegation(
	ctx context.Context,
	principalID, delegateID string,
	startsAt, endsAt time.Time,
	reasonText string,
) (string, bool, error) {
	page, err := a.notify.ListDelegations(ctx, principalID, false, 100, 0)
	if err != nil {
		return "", false, err
	}
	for _, d := range page.Delegations {
		if d.PrincipalID == principalID && d.DelegateID == delegateID && d.RevokedAt == nil && d.EndsAt.After(startsAt) {
			return d.ID, false, nil
		}
	}
	created, err := a.notify.CreateDelegation(
		ctx,
		principalID,
		[]string{string(org.PermDelegationsManageOwn)},
		principalID,
		delegateID,
		startsAt,
		endsAt,
		reasonText,
	)
	if err != nil {
		return "", false, err
	}
	return created.ID, true, nil
}

func (a *demoEnvAdapter) FindRequestByTitle(ctx context.Context, title string) (string, bool, error) {
	return a.workflow.FindRequestIDByTitle(ctx, title)
}

func (a *demoEnvAdapter) ExecuteScenarioRequest(ctx context.Context, req testgen.DemoScenarioRequest, asOf time.Time) (string, error) {
	wf := a.workflow.WithClock(func() time.Time { return asOf })
	applicant := workflow.Actor{
		UserID:      req.ApplicantID,
		Permissions: []string{workflow.PermRequestsCreate, workflow.PermRequestsReadOwn},
	}

	draft, err := wf.CreateDraft(ctx, applicant, workflow.CreateDraftInput{
		RequestTypeID: req.RequestTypeID,
		Title:         req.Title,
		AmountYen:     req.AmountYen,
		Details:       req.Details,
		FieldValues:   req.FieldValues,
	})
	if err != nil {
		return "", fmt.Errorf("create draft: %w", err)
	}

	detail, err := wf.Submit(ctx, applicant, draft.ID)
	if err != nil {
		return "", fmt.Errorf("submit draft: %w", err)
	}

	for _, watcherID := range req.WatcherIDs {
		if _, wErr := wf.AddWatcher(ctx, applicant, detail.ID, watcherID); wErr != nil {
			return "", fmt.Errorf("add watcher: %w", wErr)
		}
	}
	if strings.TrimSpace(req.InitialComment) != "" {
		if _, cErr := wf.CreateComment(ctx, applicant, detail.ID, req.InitialComment); cErr != nil {
			return "", fmt.Errorf("create comment: %w", cErr)
		}
	}

	for i, dec := range req.Decisions {
		actorID := req.ActorIDByKey[dec.ActorKey]
		if actorID == "" {
			return "", fmt.Errorf("decision[%d] missing actor key %q", i, dec.ActorKey)
		}
		if detail.ActiveStepID == nil {
			return "", fmt.Errorf("decision[%d] expected active step on request %s", i, detail.ID)
		}
		approver := workflow.Actor{
			UserID: actorID,
			Permissions: []string{
				workflow.PermStepsActAssigned,
				workflow.PermRequestsReadDeptSubordinates,
				workflow.PermRequestsReadOwn,
			},
		}
		detail, err = wf.DecideStep(ctx, approver, detail.ID, *detail.ActiveStepID, dec.Decision, dec.Comment)
		if err != nil {
			return "", fmt.Errorf("decision[%d] (%s by %s): %w", i, dec.Decision, dec.ActorKey, err)
		}
	}

	if req.ResubmitAfter {
		newDetails := req.Details
		if strings.TrimSpace(req.RevisedDetails) != "" {
			newDetails = req.RevisedDetails
		}
		if _, uErr := wf.UpdateDraft(ctx, applicant, detail.ID, workflow.UpdateDraftInput{
			Title:       req.Title,
			AmountYen:   req.AmountYen,
			Details:     newDetails,
			FieldValues: req.FieldValues,
		}); uErr != nil {
			return "", fmt.Errorf("update returned request before resubmit: %w", uErr)
		}
		if _, rErr := wf.Resubmit(ctx, applicant, detail.ID); rErr != nil {
			return "", fmt.Errorf("resubmit returned request: %w", rErr)
		}
	}

	if strings.TrimSpace(req.WithdrawReason) != "" {
		if _, wErr := wf.Withdraw(ctx, applicant, detail.ID, req.WithdrawReason); wErr != nil {
			return "", fmt.Errorf("withdraw request: %w", wErr)
		}
	}

	return detail.ID, nil
}

func (a *demoEnvAdapter) SweepStaleReminders(ctx context.Context, cutoff, now time.Time) (int, error) {
	return a.notify.SweepStaleSteps(ctx, cutoff, now)
}

func ptrEqual(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

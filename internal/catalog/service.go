package catalog

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
)

// Store defines the persistence operations required by the catalog Service.
type Store interface {
	ListActiveRequestTypesPage(ctx context.Context, params ListParams) (RequestTypePage, error)
	ListAdminRequestTypesPage(ctx context.Context, params ListParams) (RequestTypePage, error)
	GetRequestTypeByID(ctx context.Context, id string) (RequestType, error)
	CreateRequestType(ctx context.Context, rt RequestType, audit AuditEntry) (RequestType, error)
	UpdateRequestType(ctx context.Context, id string, input UpdateRequestTypeInput, audit AuditEntry) (RequestType, error)
	DeleteRequestType(ctx context.Context, id string, audit AuditEntry) error
	ListWorkflowSteps(ctx context.Context, requestTypeID string) ([]WorkflowStep, error)
	ReplaceWorkflowSteps(ctx context.Context, requestTypeID string, steps []WorkflowStepInput, audit AuditEntry) ([]WorkflowStep, error)
	GetDepartmentLeaders(ctx context.Context, departmentID string) (DepartmentLeaders, error)
	GetUserDepartmentID(ctx context.Context, userID string) (string, error)
	ListActiveFinanceApprovers(ctx context.Context) ([]Approver, error)
	GetApproversByIDs(ctx context.Context, ids []string) (map[string]Approver, error)
}

// Service orchestrates request-type catalog management and data-driven chain preview.
type Service struct {
	store Store
	newID func() string
}

// NewService constructs a catalog Service with explicit non-nil store and ID generator.
func NewService(store Store, newID func() string) (*Service, error) {
	if store == nil {
		return nil, errors.New("catalog store is required")
	}
	if newID == nil {
		return nil, errors.New("catalog id generator is required")
	}
	return &Service{store: store, newID: newID}, nil
}

// NormalizeListParams validates and normalizes pagination, search, and sort parameters (Rule #9).
func NormalizeListParams(raw ListParams) (ListParams, error) {
	limit := raw.Limit
	if limit == 0 {
		limit = DefaultListLimit
	}
	if limit < 1 || limit > MaxListLimit {
		return ListParams{}, &ValidationError{Field: "limit", Message: "must be between 1 and 100"}
	}
	if raw.Offset < 0 {
		return ListParams{}, &ValidationError{Field: "offset", Message: "must be non-negative"}
	}
	search := strings.TrimSpace(raw.Search)
	if utf8.RuneCountInString(search) > MaxSearchRunes {
		return ListParams{}, &ValidationError{Field: "search", Message: "must be at most 100 characters"}
	}
	sortBy := strings.TrimSpace(raw.Sort)
	switch sortBy {
	case "", "code", "-code", "name", "-name":
	default:
		return ListParams{}, &ValidationError{Field: "sort", Message: "must be one of code, -code, name, -name"}
	}
	return ListParams{
		Search: search,
		Sort:   sortBy,
		Limit:  limit,
		Offset: raw.Offset,
	}, nil
}

// ListActiveRequestTypes lists active request types with server-side pagination, search, and sorting.
func (s *Service) ListActiveRequestTypes(ctx context.Context, raw ListParams) (RequestTypePage, error) {
	params, err := NormalizeListParams(raw)
	if err != nil {
		return RequestTypePage{}, err
	}
	return s.store.ListActiveRequestTypesPage(ctx, params)
}

// GetActiveRequestType fetches one active request type; inactive entries return ErrNotFound.
func (s *Service) GetActiveRequestType(ctx context.Context, id string) (RequestType, error) {
	rt, err := s.store.GetRequestTypeByID(ctx, id)
	if err != nil {
		return RequestType{}, err
	}
	if !rt.IsActive {
		return RequestType{}, ErrNotFound
	}
	return rt, nil
}

func (s *Service) resolveActor(ctx context.Context, actor Actor) (Actor, error) {
	if actor.DepartmentID != "" {
		return actor, nil
	}
	deptID, err := s.store.GetUserDepartmentID(ctx, actor.UserID)
	if err != nil {
		return Actor{}, err
	}
	actor.DepartmentID = deptID
	return actor, nil
}

// PreviewChain resolves the approval chain for the caller's department and entered amount_yen.
func (s *Service) PreviewChain(ctx context.Context, actor Actor, requestTypeID string, amountYen *int64) (PreviewChainResult, error) {
	actor, err := s.resolveActor(ctx, actor)
	if err != nil {
		return PreviewChainResult{}, err
	}
	rt, err := s.GetActiveRequestType(ctx, requestTypeID)
	if err != nil {
		return PreviewChainResult{}, err
	}
	steps, err := s.store.ListWorkflowSteps(ctx, requestTypeID)
	if err != nil {
		return PreviewChainResult{}, err
	}
	leaders, err := s.store.GetDepartmentLeaders(ctx, actor.DepartmentID)
	if err != nil {
		return PreviewChainResult{}, err
	}
	finance, err := s.store.ListActiveFinanceApprovers(ctx)
	if err != nil {
		return PreviewChainResult{}, err
	}

	userIDSet := make(map[string]bool)
	if leaders.PrimarySectionChiefID != "" {
		userIDSet[leaders.PrimarySectionChiefID] = true
	}
	if leaders.PrimaryDepartmentHeadID != "" {
		userIDSet[leaders.PrimaryDepartmentHeadID] = true
	}
	for _, st := range steps {
		if st.TargetKind == TargetKindUser && st.TargetUserID != nil && *st.TargetUserID != "" {
			userIDSet[*st.TargetUserID] = true
		}
	}
	ids := make([]string, 0, len(userIDSet))
	for id := range userIDSet {
		ids = append(ids, id)
	}
	usersByID := map[string]Approver{}
	if len(ids) > 0 {
		usersByID, err = s.store.GetApproversByIDs(ctx, ids)
		if err != nil {
			return PreviewChainResult{}, err
		}
	}

	resolved, err := ResolveChain(
		Applicant{ID: actor.UserID, DepartmentID: actor.DepartmentID},
		leaders,
		finance,
		usersByID,
		steps,
		rt.AmountPolicy,
		amountYen,
	)
	if err != nil {
		return PreviewChainResult{}, err
	}
	var amountCopy *int64
	if amountYen != nil {
		v := *amountYen
		amountCopy = &v
	}
	return PreviewChainResult{
		RequestTypeID: rt.ID,
		AmountYen:     amountCopy,
		Steps:         resolved,
	}, nil
}

// ListAdminRequestTypes lists all request types (active + inactive) with step counts.
func (s *Service) ListAdminRequestTypes(ctx context.Context, raw ListParams) (RequestTypePage, error) {
	params, err := NormalizeListParams(raw)
	if err != nil {
		return RequestTypePage{}, err
	}
	return s.store.ListAdminRequestTypesPage(ctx, params)
}

// GetAdminRequestType returns a request type along with its ordered workflow steps.
func (s *Service) GetAdminRequestType(ctx context.Context, id string) (RequestTypeDetail, error) {
	rt, err := s.store.GetRequestTypeByID(ctx, id)
	if err != nil {
		return RequestTypeDetail{}, err
	}
	steps, err := s.store.ListWorkflowSteps(ctx, id)
	if err != nil {
		return RequestTypeDetail{}, err
	}
	rt.StepCount = len(steps)
	return RequestTypeDetail{RequestType: rt, Steps: steps}, nil
}

// CreateRequestType validates and persists a new request type with an audit event.
func (s *Service) CreateRequestType(ctx context.Context, actor Actor, input CreateRequestTypeInput) (RequestTypeDetail, error) {
	code := strings.TrimSpace(input.Code)
	if code == "" || code != input.Code || utf8.RuneCountInString(code) > MaxCodeRunes {
		return RequestTypeDetail{}, &ValidationError{Field: "code", Message: "must be non-empty, trimmed, and at most 64 characters"}
	}
	if strings.TrimSpace(input.NameJA) == "" {
		return RequestTypeDetail{}, &ValidationError{Field: "name_ja", Message: "is required"}
	}
	if strings.TrimSpace(input.NameEN) == "" {
		return RequestTypeDetail{}, &ValidationError{Field: "name_en", Message: "is required"}
	}
	if input.AmountPolicy != AmountPolicyRequired && input.AmountPolicy != AmountPolicyOptional && input.AmountPolicy != AmountPolicyNone {
		return RequestTypeDetail{}, &ValidationError{Field: "amount_policy", Message: "must be one of required, optional, none"}
	}
	if err := ValidateFieldDefs(input.FieldDefs); err != nil {
		return RequestTypeDetail{}, err
	}
	fieldDefs := input.FieldDefs
	if fieldDefs == nil {
		fieldDefs = []FieldDef{}
	}
	actor, err := s.resolveActor(ctx, actor)
	if err != nil {
		return RequestTypeDetail{}, err
	}
	id := s.newID()
	rt := RequestType{
		ID:            id,
		Code:          code,
		NameJA:        strings.TrimSpace(input.NameJA),
		NameEN:        strings.TrimSpace(input.NameEN),
		DescriptionJA: strings.TrimSpace(input.DescriptionJA),
		DescriptionEN: strings.TrimSpace(input.DescriptionEN),
		AmountPolicy:  input.AmountPolicy,
		FieldDefs:     fieldDefs,
		IsActive:      input.IsActive,
	}
	audit := AuditEntry{
		ActorID:      actor.UserID,
		DepartmentID: actor.DepartmentID,
		EventType:    EventTypeCreated,
		EntityType:   "request_type",
		EntityID:     id,
		Metadata: map[string]any{
			"code":          rt.Code,
			"amount_policy": string(rt.AmountPolicy),
			"is_active":     rt.IsActive,
		},
	}
	created, err := s.store.CreateRequestType(ctx, rt, audit)
	if err != nil {
		return RequestTypeDetail{}, err
	}
	return RequestTypeDetail{RequestType: created, Steps: []WorkflowStep{}}, nil
}

// UpdateRequestType validates and updates metadata/fields for an existing request type.
func (s *Service) UpdateRequestType(ctx context.Context, actor Actor, id string, input UpdateRequestTypeInput) (RequestTypeDetail, error) {
	if strings.TrimSpace(input.NameJA) == "" {
		return RequestTypeDetail{}, &ValidationError{Field: "name_ja", Message: "is required"}
	}
	if strings.TrimSpace(input.NameEN) == "" {
		return RequestTypeDetail{}, &ValidationError{Field: "name_en", Message: "is required"}
	}
	if input.AmountPolicy != AmountPolicyRequired && input.AmountPolicy != AmountPolicyOptional && input.AmountPolicy != AmountPolicyNone {
		return RequestTypeDetail{}, &ValidationError{Field: "amount_policy", Message: "must be one of required, optional, none"}
	}
	if err := ValidateFieldDefs(input.FieldDefs); err != nil {
		return RequestTypeDetail{}, err
	}
	fieldDefs := input.FieldDefs
	if fieldDefs == nil {
		fieldDefs = []FieldDef{}
	}
	cleaned := UpdateRequestTypeInput{
		NameJA:        strings.TrimSpace(input.NameJA),
		NameEN:        strings.TrimSpace(input.NameEN),
		DescriptionJA: strings.TrimSpace(input.DescriptionJA),
		DescriptionEN: strings.TrimSpace(input.DescriptionEN),
		AmountPolicy:  input.AmountPolicy,
		FieldDefs:     fieldDefs,
		IsActive:      input.IsActive,
	}
	actor, err := s.resolveActor(ctx, actor)
	if err != nil {
		return RequestTypeDetail{}, err
	}
	audit := AuditEntry{
		ActorID:      actor.UserID,
		DepartmentID: actor.DepartmentID,
		EventType:    EventTypeUpdated,
		EntityType:   "request_type",
		EntityID:     id,
		Metadata: map[string]any{
			"amount_policy": string(cleaned.AmountPolicy),
			"is_active":     cleaned.IsActive,
		},
	}
	updated, err := s.store.UpdateRequestType(ctx, id, cleaned, audit)
	if err != nil {
		return RequestTypeDetail{}, err
	}
	steps, err := s.store.ListWorkflowSteps(ctx, id)
	if err != nil {
		return RequestTypeDetail{}, err
	}
	updated.StepCount = len(steps)
	return RequestTypeDetail{RequestType: updated, Steps: steps}, nil
}

// DeleteRequestType deletes an unused request type and records an audit event.
func (s *Service) DeleteRequestType(ctx context.Context, actor Actor, id string) error {
	actor, err := s.resolveActor(ctx, actor)
	if err != nil {
		return err
	}
	audit := AuditEntry{
		ActorID:      actor.UserID,
		DepartmentID: actor.DepartmentID,
		EventType:    EventTypeDeleted,
		EntityType:   "request_type",
		EntityID:     id,
		Metadata:     map[string]any{},
	}
	return s.store.DeleteRequestType(ctx, id, audit)
}

// GetRequestTypeSteps returns ordered workflow steps for an existing request type.
func (s *Service) GetRequestTypeSteps(ctx context.Context, requestTypeID string) ([]WorkflowStep, error) {
	if _, err := s.store.GetRequestTypeByID(ctx, requestTypeID); err != nil {
		return nil, err
	}
	return s.store.ListWorkflowSteps(ctx, requestTypeID)
}

// ReplaceRequestTypeSteps validates and atomically replaces ordered workflow steps for a request type.
func (s *Service) ReplaceRequestTypeSteps(ctx context.Context, actor Actor, requestTypeID string, steps []WorkflowStepInput) ([]WorkflowStep, error) {
	if _, err := s.store.GetRequestTypeByID(ctx, requestTypeID); err != nil {
		return nil, err
	}
	if err := ValidateStepInputs(steps); err != nil {
		return nil, err
	}
	// Verify every referenced named user exists and is active.
	userIDs := make([]string, 0)
	for _, st := range steps {
		if st.TargetKind == TargetKindUser && st.TargetUserID != nil {
			userIDs = append(userIDs, *st.TargetUserID)
		}
	}
	if len(userIDs) > 0 {
		users, err := s.store.GetApproversByIDs(ctx, userIDs)
		if err != nil {
			return nil, err
		}
		for _, id := range userIDs {
			u, ok := users[id]
			if !ok || !u.IsActive {
				return nil, &ValidationError{Field: "steps.target_user_id", Message: "target user not found or inactive"}
			}
		}
	}
	actor, err := s.resolveActor(ctx, actor)
	if err != nil {
		return nil, err
	}
	audit := AuditEntry{
		ActorID:      actor.UserID,
		DepartmentID: actor.DepartmentID,
		EventType:    EventTypeStepsSet,
		EntityType:   "request_type",
		EntityID:     requestTypeID,
		Metadata: map[string]any{
			"step_count": len(steps),
		},
	}
	return s.store.ReplaceWorkflowSteps(ctx, requestTypeID, steps, audit)
}

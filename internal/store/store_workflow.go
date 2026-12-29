package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/spiderb59/ringi/internal/catalog"
	"github.com/spiderb59/ringi/internal/notify"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store/dbgen"
	"github.com/spiderb59/ringi/internal/workflow"
)

// WorkflowStore implements transactional PostgreSQL persistence for requests,
// snapshotted step instances, watchers, comments, and audit events.
type WorkflowStore struct {
	pool    *pgxpool.Pool
	q       *dbgen.Queries
	catalog *CatalogStore
	clock   func() time.Time
}

// NewWorkflowStore constructs a WorkflowStore backed by the shared pgxpool.Pool.
func NewWorkflowStore(pool *pgxpool.Pool, cat *CatalogStore) *WorkflowStore {
	return &WorkflowStore{
		pool:    pool,
		q:       dbgen.New(pool),
		catalog: cat,
		clock:   time.Now,
	}
}

// WithClock returns a shallow copy of WorkflowStore using clock so concurrent callers never race on s.clock.
func (s *WorkflowStore) WithClock(clock func() time.Time) *WorkflowStore {
	if clock == nil {
		return s
	}
	cp := *s
	cp.clock = clock
	return &cp
}

func (s *WorkflowStore) now() time.Time {
	if s.clock != nil {
		return s.clock().UTC()
	}
	return time.Now().UTC()
}

func loadActiveDelegationsForPrincipal(ctx context.Context, q *dbgen.Queries, principalID string, asOf time.Time) ([]notify.Delegation, error) {
	pUID, err := ParseUUID(principalID)
	if err != nil {
		return nil, fmt.Errorf("parse principal uuid: %w", err)
	}
	rows, err := q.ListActiveDelegationsForPrincipal(ctx, dbgen.ListActiveDelegationsForPrincipalParams{
		PrincipalID: pUID,
		StartsAt:    pgtype.Timestamptz{Time: asOf, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	out := make([]notify.Delegation, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapDelegationRow(r))
	}
	return out, nil
}

func wfInt32(n int) (int32, error) {
	if n < 0 || n > math.MaxInt32 {
		return 0, &workflow.ValidationError{Field: "pagination", Message: "out of range"}
	}
	return int32(n), nil
}

func wfTimePtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func wfStrPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	v := t.String
	return &v
}

func wfUUIDPtr(u pgtype.UUID) *string {
	if !u.Valid {
		return nil
	}
	v := u.String()
	return &v
}

func mapRequestRow(r dbgen.Request) (workflow.Request, error) {
	fv := map[string]any{}
	if len(r.FieldValues) > 0 {
		if err := json.Unmarshal(r.FieldValues, &fv); err != nil {
			return workflow.Request{}, fmt.Errorf("decode request field_values: %w", err)
		}
	}
	return workflow.Request{
		ID:             r.ID.String(),
		RequestNumber:  r.RequestNumber,
		RequestTypeID:  r.RequestTypeID.String(),
		ApplicantID:    r.ApplicantID.String(),
		DepartmentID:   r.DepartmentID.String(),
		Title:          r.Title,
		AmountYen:      pgInt8ToPtr(r.AmountYen),
		Details:        r.Details,
		FieldValues:    fv,
		Status:         workflow.RequestStatus(r.Status),
		Cycle:          int(r.Cycle),
		ActiveStepID:   wfUUIDPtr(r.ActiveStepID),
		WithdrawReason: wfStrPtr(r.WithdrawReason),
		SubmittedAt:    wfTimePtr(r.SubmittedAt),
		DecidedAt:      wfTimePtr(r.DecidedAt),
		WithdrawnAt:    wfTimePtr(r.WithdrawnAt),
		CreatedAt:      r.CreatedAt.Time,
		UpdatedAt:      r.UpdatedAt.Time,
	}, nil
}

func mapStepInstanceRow(r dbgen.StepInstance) workflow.StepInstance {
	var targetRole string
	if r.TargetRole.Valid {
		targetRole = r.TargetRole.String
	}
	return workflow.StepInstance{
		ID:             r.ID.String(),
		RequestID:      r.RequestID.String(),
		Cycle:          int(r.Cycle),
		Position:       int(r.Position),
		NameJA:         r.NameJa,
		NameEN:         r.NameEn,
		TargetKind:     catalog.TargetKind(r.TargetKind),
		TargetRole:     targetRole,
		AssigneeUserID: r.AssigneeUserID.String(),
		ActedByUserID:  wfUUIDPtr(r.ActedByUserID),
		Status:         workflow.StepStatus(r.Status),
		Comment:        wfStrPtr(r.Comment),
		ActivatedAt:    wfTimePtr(r.ActivatedAt),
		DecidedAt:      wfTimePtr(r.DecidedAt),
		CreatedAt:      r.CreatedAt.Time,
		UpdatedAt:      r.UpdatedAt.Time,
	}
}

func mapWatcherRow(r dbgen.ListRequestWatchersRow) workflow.Watcher {
	return workflow.Watcher{
		RequestID:      r.RequestID.String(),
		UserID:         r.UserID.String(),
		AddedBy:        r.AddedBy.String(),
		DisplayNameJA:  r.DisplayNameJa,
		DisplayNameEN:  r.DisplayNameEn,
		DepartmentID:   r.DepartmentID.String(),
		DepartmentTier: r.DepartmentTier,
		CreatedAt:      r.CreatedAt.Time,
	}
}

func mapCommentRow(r dbgen.ListCommentsByRequestRow) workflow.Comment {
	return workflow.Comment{
		ID:           r.ID.String(),
		RequestID:    r.RequestID.String(),
		AuthorID:     r.AuthorID.String(),
		AuthorNameJA: r.DisplayNameJa,
		AuthorNameEN: r.DisplayNameEn,
		Body:         r.Body,
		CreatedAt:    r.CreatedAt.Time,
	}
}

func loadUserContextWith(ctx context.Context, db dbgen.DBTX, userID string) (deptID string, tier org.Tier, err error) {
	uid, err := ParseUUID(userID)
	if err != nil {
		return "", "", workflow.ErrNotFound
	}
	var d pgtype.UUID
	var t string
	if err := db.QueryRow(ctx, `SELECT department_id, department_tier FROM users WHERE id = $1`, uid).Scan(&d, &t); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", workflow.ErrNotFound
		}
		return "", "", err
	}
	return d.String(), org.Tier(t), nil
}

func (s *WorkflowStore) loadUserContext(ctx context.Context, userID string) (deptID string, tier org.Tier, err error) {
	return loadUserContextWith(ctx, s.pool, userID)
}

func (s *WorkflowStore) loadDetailTx(ctx context.Context, q *dbgen.Queries, reqRow dbgen.Request) (workflow.RequestDetail, error) {
	req, err := mapRequestRow(reqRow)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	stepRows, err := q.ListStepInstancesByRequest(ctx, reqRow.ID)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	steps := make([]workflow.StepInstance, 0, len(stepRows))
	for _, sr := range stepRows {
		steps = append(steps, mapStepInstanceRow(sr))
	}
	watchRows, err := q.ListRequestWatchers(ctx, reqRow.ID)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	watchers := make([]workflow.Watcher, 0, len(watchRows))
	for _, wr := range watchRows {
		watchers = append(watchers, mapWatcherRow(wr))
	}
	cmtRows, err := q.ListCommentsByRequest(ctx, reqRow.ID)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	comments := make([]workflow.Comment, 0, len(cmtRows))
	for _, cr := range cmtRows {
		comments = append(comments, mapCommentRow(cr))
	}
	return workflow.RequestDetail{
		Request:  req,
		Steps:    steps,
		Watchers: watchers,
		Comments: comments,
	}, nil
}

func (s *WorkflowStore) enrichActor(ctx context.Context, actor workflow.Actor) (workflow.Actor, error) {
	deptID, tier, err := s.loadUserContext(ctx, actor.UserID)
	if err != nil {
		return workflow.Actor{}, err
	}
	actor.DepartmentID = deptID
	actor.Tier = tier
	return actor, nil
}

func resolveChainForRequestWithCatalog(ctx context.Context, cat *CatalogStore, applicantID, deptID, requestTypeID string, amountYen *int64) ([]catalog.ResolvedStep, error) {
	rt, err := cat.GetRequestTypeByID(ctx, requestTypeID)
	if err != nil {
		if errors.Is(err, catalog.ErrNotFound) {
			return nil, workflow.ErrNotFound
		}
		return nil, err
	}
	if !rt.IsActive {
		return nil, workflow.ErrNotFound
	}
	steps, err := cat.ListWorkflowSteps(ctx, requestTypeID)
	if err != nil {
		return nil, err
	}
	leaders, err := cat.GetDepartmentLeaders(ctx, deptID)
	if err != nil {
		return nil, err
	}
	finance, err := cat.ListActiveFinanceApprovers(ctx)
	if err != nil {
		return nil, err
	}
	idSet := map[string]bool{}
	if leaders.PrimarySectionChiefID != "" {
		idSet[leaders.PrimarySectionChiefID] = true
	}
	if leaders.PrimaryDepartmentHeadID != "" {
		idSet[leaders.PrimaryDepartmentHeadID] = true
	}
	for _, st := range steps {
		if st.TargetKind == catalog.TargetKindUser && st.TargetUserID != nil && *st.TargetUserID != "" {
			idSet[*st.TargetUserID] = true
		}
	}
	ids := make([]string, 0, len(idSet))
	for id := range idSet {
		ids = append(ids, id)
	}
	usersByID := map[string]catalog.Approver{}
	if len(ids) > 0 {
		usersByID, err = cat.GetApproversByIDs(ctx, ids)
		if err != nil {
			return nil, err
		}
	}
	resolved, err := catalog.ResolveChain(
		catalog.Applicant{ID: applicantID, DepartmentID: deptID},
		leaders,
		finance,
		usersByID,
		steps,
		rt.AmountPolicy,
		amountYen,
	)
	if err != nil {
		return nil, err
	}
	if len(resolved) == 0 {
		return nil, &workflow.ValidationError{Field: "steps", Message: "request type has no applicable approval steps"}
	}
	return resolved, nil
}

// CreateDraft validates amount policy & field_values and inserts a private draft request.
func (s *WorkflowStore) CreateDraft(ctx context.Context, actor workflow.Actor, input workflow.CreateDraftInput) (workflow.RequestDetail, error) {
	actor, err := s.enrichActor(ctx, actor)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return workflow.RequestDetail{}, &workflow.ValidationError{Field: "title", Message: "is required"}
	}
	rt, err := s.catalog.GetRequestTypeByID(ctx, input.RequestTypeID)
	if err != nil {
		if errors.Is(err, catalog.ErrNotFound) {
			return workflow.RequestDetail{}, workflow.ErrNotFound
		}
		return workflow.RequestDetail{}, err
	}
	if !rt.IsActive {
		return workflow.RequestDetail{}, workflow.ErrNotFound
	}
	if err := catalog.ValidateAmountPolicy(rt.AmountPolicy, input.AmountYen); err != nil {
		return workflow.RequestDetail{}, err
	}
	fv := input.FieldValues
	if fv == nil {
		fv = map[string]any{}
	}
	if err := workflow.ValidateFieldValues(rt.FieldDefs, fv); err != nil {
		return workflow.RequestDetail{}, err
	}
	fvJSON, err := json.Marshal(fv)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	reqUUID, err := uuid.NewRandom()
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	rtUID, err := ParseUUID(rt.ID)
	if err != nil {
		return workflow.RequestDetail{}, workflow.ErrNotFound
	}
	appUID, err := ParseUUID(actor.UserID)
	if err != nil {
		return workflow.RequestDetail{}, workflow.ErrNotFound
	}
	deptUID, err := ParseUUID(actor.DepartmentID)
	if err != nil {
		return workflow.RequestDetail{}, workflow.ErrNotFound
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	row, err := q.CreateRequest(ctx, dbgen.CreateRequestParams{
		ID:            pgtype.UUID{Bytes: reqUUID, Valid: true},
		RequestTypeID: rtUID,
		ApplicantID:   appUID,
		DepartmentID:  deptUID,
		Title:         title,
		AmountYen:     int64ToPGInt8(input.AmountYen),
		Details:       strings.TrimSpace(input.Details),
		FieldValues:   fvJSON,
	})
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	if err := insertAuditEntry(ctx, q, AuditEntry{
		ActorID:      actor.UserID,
		DepartmentID: actor.DepartmentID,
		EventType:    workflow.EventTypeDraftCreated,
		EntityType:   "request",
		EntityID:     row.ID.String(),
		Metadata:     map[string]any{"request_type_id": rt.ID},
	}); err != nil {
		return workflow.RequestDetail{}, err
	}
	detail, err := s.loadDetailTx(ctx, q, row)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return workflow.RequestDetail{}, err
	}
	return detail, nil
}

// GetDetail enforces full department-chain/step-chain/watcher IDOR rules (returning 404 on denial).
func (s *WorkflowStore) GetDetail(ctx context.Context, actor workflow.Actor, requestID string) (workflow.RequestDetail, error) {
	actor, err := s.enrichActor(ctx, actor)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	reqUID, err := ParseUUID(requestID)
	if err != nil {
		return workflow.RequestDetail{}, workflow.ErrNotFound
	}
	reqRow, err := s.q.GetRequestByID(ctx, reqUID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return workflow.RequestDetail{}, workflow.ErrNotFound
		}
		return workflow.RequestDetail{}, err
	}
	detail, err := s.loadDetailTx(ctx, s.q, reqRow)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	_, applicantTier, err := s.loadUserContext(ctx, detail.ApplicantID)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	if !workflow.CanView(actor, detail.Request, applicantTier, detail.Steps, detail.Watchers) {
		if !s.hasActiveProxyView(ctx, actor.UserID, detail) {
			return workflow.RequestDetail{}, workflow.ErrNotFound
		}
	}
	return detail, nil
}

func (s *WorkflowStore) hasActiveProxyView(ctx context.Context, actorID string, detail workflow.RequestDetail) bool {
	if detail.Status != workflow.StatusInReview || actorID == detail.ApplicantID {
		return false
	}
	now := s.now()
	for _, st := range detail.Steps {
		if st.Cycle != detail.Cycle || st.Status != workflow.StepStatusActive {
			continue
		}
		dels, err := loadActiveDelegationsForPrincipal(ctx, s.q, st.AssigneeUserID, now)
		if err != nil {
			return false
		}
		if _, err := notify.CanActAsDelegate(actorID, st.AssigneeUserID, detail.ApplicantID, dels, now); err == nil {
			return true
		}
	}
	return false
}

// GetPrintPayload returns a formal print payload only for decided (approved/rejected) requests.
func (s *WorkflowStore) GetPrintPayload(ctx context.Context, actor workflow.Actor, requestID string) (workflow.RequestDetail, error) {
	detail, err := s.GetDetail(ctx, actor, requestID)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	if detail.Status != workflow.StatusApproved && detail.Status != workflow.StatusRejected {
		return workflow.RequestDetail{}, workflow.ErrNotDecided
	}
	return detail, nil
}

// UpdateDraft updates an owner's draft or returned request.
func (s *WorkflowStore) UpdateDraft(ctx context.Context, actor workflow.Actor, requestID string, input workflow.UpdateDraftInput) (workflow.RequestDetail, error) {
	actor, err := s.enrichActor(ctx, actor)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	reqUID, err := ParseUUID(requestID)
	if err != nil {
		return workflow.RequestDetail{}, workflow.ErrNotFound
	}
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return workflow.RequestDetail{}, &workflow.ValidationError{Field: "title", Message: "is required"}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	existing, err := q.GetRequestForUpdate(ctx, reqUID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return workflow.RequestDetail{}, workflow.ErrNotFound
		}
		return workflow.RequestDetail{}, err
	}
	if existing.ApplicantID.String() != actor.UserID {
		return workflow.RequestDetail{}, workflow.ErrNotFound
	}
	if existing.Status != string(workflow.StatusDraft) && existing.Status != string(workflow.StatusReturned) {
		return workflow.RequestDetail{}, workflow.ErrInvalidTransition
	}
	rt, err := s.catalog.WithTx(tx).GetRequestTypeByID(ctx, existing.RequestTypeID.String())
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	if err := catalog.ValidateAmountPolicy(rt.AmountPolicy, input.AmountYen); err != nil {
		return workflow.RequestDetail{}, err
	}
	fv := input.FieldValues
	if fv == nil {
		fv = map[string]any{}
	}
	if err := workflow.ValidateFieldValues(rt.FieldDefs, fv); err != nil {
		return workflow.RequestDetail{}, err
	}
	fvJSON, err := json.Marshal(fv)
	if err != nil {
		return workflow.RequestDetail{}, err
	}

	updated, err := q.UpdateRequestDraft(ctx, dbgen.UpdateRequestDraftParams{
		ID:          reqUID,
		Title:       title,
		AmountYen:   int64ToPGInt8(input.AmountYen),
		Details:     strings.TrimSpace(input.Details),
		FieldValues: fvJSON,
	})
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	if err := insertAuditEntry(ctx, q, AuditEntry{
		ActorID:      actor.UserID,
		DepartmentID: actor.DepartmentID,
		EventType:    workflow.EventTypeDraftUpdated,
		EntityType:   "request",
		EntityID:     updated.ID.String(),
		Metadata:     map[string]any{},
	}); err != nil {
		return workflow.RequestDetail{}, err
	}
	detail, err := s.loadDetailTx(ctx, q, updated)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return workflow.RequestDetail{}, err
	}
	return detail, nil
}

// DeleteDraft removes an owner's unsubmitted draft request.
func (s *WorkflowStore) DeleteDraft(ctx context.Context, actor workflow.Actor, requestID string) error {
	actor, err := s.enrichActor(ctx, actor)
	if err != nil {
		return err
	}
	reqUID, err := ParseUUID(requestID)
	if err != nil {
		return workflow.ErrNotFound
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	existing, err := q.GetRequestForUpdate(ctx, reqUID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return workflow.ErrNotFound
		}
		return err
	}
	if existing.ApplicantID.String() != actor.UserID {
		return workflow.ErrNotFound
	}
	if existing.Status != string(workflow.StatusDraft) {
		return workflow.ErrInvalidTransition
	}
	if _, err := q.DeleteRequestDraft(ctx, reqUID); err != nil {
		return err
	}
	if err := insertAuditEntry(ctx, q, AuditEntry{
		ActorID:      actor.UserID,
		DepartmentID: actor.DepartmentID,
		EventType:    workflow.EventTypeDraftDeleted,
		EntityType:   "request",
		EntityID:     requestID,
		Metadata:     map[string]any{},
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Submit resolves and snapshots the approval chain for a draft and activates step 1.
func (s *WorkflowStore) Submit(ctx context.Context, actor workflow.Actor, requestID string) (workflow.RequestDetail, error) {
	actor, err := s.enrichActor(ctx, actor)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	reqUID, err := ParseUUID(requestID)
	if err != nil {
		return workflow.RequestDetail{}, workflow.ErrNotFound
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	existing, err := q.GetRequestForUpdate(ctx, reqUID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return workflow.RequestDetail{}, workflow.ErrNotFound
		}
		return workflow.RequestDetail{}, err
	}
	if existing.ApplicantID.String() != actor.UserID {
		return workflow.RequestDetail{}, workflow.ErrNotFound
	}
	if existing.Status != string(workflow.StatusDraft) {
		return workflow.RequestDetail{}, workflow.ErrInvalidTransition
	}
	resolved, err := resolveChainForRequestWithCatalog(ctx, s.catalog.WithTx(tx), actor.UserID, existing.DepartmentID.String(), existing.RequestTypeID.String(), pgInt8ToPtr(existing.AmountYen))
	if err != nil {
		return workflow.RequestDetail{}, err
	}

	now := s.now()
	var activeStepID pgtype.UUID
	for i, rs := range resolved {
		stID, err := uuid.NewRandom()
		if err != nil {
			return workflow.RequestDetail{}, err
		}
		status := string(workflow.StepStatusPending)
		var activated pgtype.Timestamptz
		if i == 0 {
			status = string(workflow.StepStatusActive)
			activated = pgtype.Timestamptz{Time: now, Valid: true}
			activeStepID = pgtype.UUID{Bytes: stID, Valid: true}
		}
		var targetRole pgtype.Text
		if rs.TargetRole != "" {
			targetRole = pgtype.Text{String: string(rs.TargetRole), Valid: true}
		}
		assigneeUID, err := ParseUUID(rs.ApproverUserID)
		if err != nil {
			return workflow.RequestDetail{}, err
		}
		pos, err := wfInt32(rs.Position)
		if err != nil {
			return workflow.RequestDetail{}, err
		}
		if _, err := q.CreateStepInstance(ctx, dbgen.CreateStepInstanceParams{
			ID:             pgtype.UUID{Bytes: stID, Valid: true},
			RequestID:      reqUID,
			Cycle:          1,
			Position:       pos,
			NameJa:         rs.NameJA,
			NameEn:         rs.NameEN,
			TargetKind:     string(rs.TargetKind),
			TargetRole:     targetRole,
			AssigneeUserID: assigneeUID,
			Status:         status,
			ActivatedAt:    activated,
		}); err != nil {
			return workflow.RequestDetail{}, err
		}
	}

	updated, err := q.UpdateRequestLifecycle(ctx, dbgen.UpdateRequestLifecycleParams{
		ID:           reqUID,
		Status:       string(workflow.StatusInReview),
		Cycle:        1,
		ActiveStepID: activeStepID,
		SubmittedAt:  pgtype.Timestamptz{Time: now, Valid: true},
	})
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	if err := insertAuditEntry(ctx, q, AuditEntry{
		ActorID:      actor.UserID,
		DepartmentID: actor.DepartmentID,
		EventType:    workflow.EventTypeSubmitted,
		EntityType:   "request",
		EntityID:     updated.ID.String(),
		Metadata:     map[string]any{"cycle": 1, "step_count": len(resolved)},
	}); err != nil {
		return workflow.RequestDetail{}, err
	}
	detail, err := s.loadDetailTx(ctx, q, updated)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return workflow.RequestDetail{}, err
	}
	return detail, nil
}

// Resubmit starts a new cycle for a returned request, using Q1=B direct-resume unless the
// newly resolved chain structure changed.
func (s *WorkflowStore) Resubmit(ctx context.Context, actor workflow.Actor, requestID string) (workflow.RequestDetail, error) {
	actor, err := s.enrichActor(ctx, actor)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	reqUID, err := ParseUUID(requestID)
	if err != nil {
		return workflow.RequestDetail{}, workflow.ErrNotFound
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	existing, err := q.GetRequestForUpdate(ctx, reqUID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return workflow.RequestDetail{}, workflow.ErrNotFound
		}
		return workflow.RequestDetail{}, err
	}
	if existing.ApplicantID.String() != actor.UserID {
		return workflow.RequestDetail{}, workflow.ErrNotFound
	}
	if existing.Status != string(workflow.StatusReturned) {
		return workflow.RequestDetail{}, workflow.ErrInvalidTransition
	}
	resolved, err := resolveChainForRequestWithCatalog(ctx, s.catalog.WithTx(tx), actor.UserID, existing.DepartmentID.String(), existing.RequestTypeID.String(), pgInt8ToPtr(existing.AmountYen))
	if err != nil {
		return workflow.RequestDetail{}, err
	}

	allPrevRows, err := q.ListStepInstancesByRequest(ctx, reqUID)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	var prevCycle []workflow.StepInstance
	for _, r := range allPrevRows {
		if r.Cycle == existing.Cycle {
			prevCycle = append(prevCycle, mapStepInstanceRow(r))
		}
	}

	statuses, activeIdx := workflow.PlanResubmitStatuses(prevCycle, resolved)
	nextCycle := existing.Cycle + 1
	now := s.now()
	var activeStepID pgtype.UUID
	for i, rs := range resolved {
		stID, err := uuid.NewRandom()
		if err != nil {
			return workflow.RequestDetail{}, err
		}
		var activated pgtype.Timestamptz
		if i == activeIdx {
			activated = pgtype.Timestamptz{Time: now, Valid: true}
			activeStepID = pgtype.UUID{Bytes: stID, Valid: true}
		}
		var targetRole pgtype.Text
		if rs.TargetRole != "" {
			targetRole = pgtype.Text{String: string(rs.TargetRole), Valid: true}
		}
		assigneeUID, err := ParseUUID(rs.ApproverUserID)
		if err != nil {
			return workflow.RequestDetail{}, err
		}
		pos, err := wfInt32(rs.Position)
		if err != nil {
			return workflow.RequestDetail{}, err
		}
		if _, err := q.CreateStepInstance(ctx, dbgen.CreateStepInstanceParams{
			ID:             pgtype.UUID{Bytes: stID, Valid: true},
			RequestID:      reqUID,
			Cycle:          nextCycle,
			Position:       pos,
			NameJa:         rs.NameJA,
			NameEn:         rs.NameEN,
			TargetKind:     string(rs.TargetKind),
			TargetRole:     targetRole,
			AssigneeUserID: assigneeUID,
			Status:         string(statuses[i]),
			ActivatedAt:    activated,
		}); err != nil {
			return workflow.RequestDetail{}, err
		}
	}

	updated, err := q.UpdateRequestLifecycle(ctx, dbgen.UpdateRequestLifecycleParams{
		ID:           reqUID,
		Status:       string(workflow.StatusInReview),
		Cycle:        nextCycle,
		ActiveStepID: activeStepID,
		SubmittedAt:  existing.SubmittedAt,
	})
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	if err := insertAuditEntry(ctx, q, AuditEntry{
		ActorID:      actor.UserID,
		DepartmentID: actor.DepartmentID,
		EventType:    workflow.EventTypeResubmitted,
		EntityType:   "request",
		EntityID:     updated.ID.String(),
		Metadata:     map[string]any{"cycle": nextCycle, "resumed_index": activeIdx},
	}); err != nil {
		return workflow.RequestDetail{}, err
	}
	detail, err := s.loadDetailTx(ctx, q, updated)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return workflow.RequestDetail{}, err
	}
	return detail, nil
}

// Withdraw terminates an owner's in_review request with a >= 10 rune reason (US-13B).
func (s *WorkflowStore) Withdraw(ctx context.Context, actor workflow.Actor, requestID, rawReason string) (workflow.RequestDetail, error) {
	actor, err := s.enrichActor(ctx, actor)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	reasonText, err := workflow.ValidateSubstantiveComment("reason", rawReason)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	reqUID, err := ParseUUID(requestID)
	if err != nil {
		return workflow.RequestDetail{}, workflow.ErrNotFound
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	existing, err := q.GetRequestForUpdate(ctx, reqUID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return workflow.RequestDetail{}, workflow.ErrNotFound
		}
		return workflow.RequestDetail{}, err
	}
	if existing.ApplicantID.String() != actor.UserID {
		return workflow.RequestDetail{}, workflow.ErrNotFound
	}
	if existing.Status != string(workflow.StatusInReview) {
		return workflow.RequestDetail{}, workflow.ErrInvalidTransition
	}
	if err := q.CancelRemainingSteps(ctx, dbgen.CancelRemainingStepsParams{
		RequestID: reqUID,
		Cycle:     existing.Cycle,
	}); err != nil {
		return workflow.RequestDetail{}, err
	}
	now := s.now()
	updated, err := q.UpdateRequestLifecycle(ctx, dbgen.UpdateRequestLifecycleParams{
		ID:             reqUID,
		Status:         string(workflow.StatusWithdrawn),
		Cycle:          existing.Cycle,
		WithdrawReason: pgtype.Text{String: reasonText, Valid: true},
		SubmittedAt:    existing.SubmittedAt,
		WithdrawnAt:    pgtype.Timestamptz{Time: now, Valid: true},
	})
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	if err := insertAuditEntry(ctx, q, AuditEntry{
		ActorID:      actor.UserID,
		DepartmentID: actor.DepartmentID,
		EventType:    workflow.EventTypeWithdrawn,
		EntityType:   "request",
		EntityID:     updated.ID.String(),
		Metadata:     map[string]any{"cycle": existing.Cycle},
	}); err != nil {
		return workflow.RequestDetail{}, err
	}
	detail, err := s.loadDetailTx(ctx, q, updated)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return workflow.RequestDetail{}, err
	}
	return detail, nil
}

// DecideStep atomically executes approve, return, or reject with row-level locking.
func (s *WorkflowStore) DecideStep(ctx context.Context, actor workflow.Actor, requestID, stepID string, decision workflow.StepStatus, rawComment string) (workflow.RequestDetail, error) {
	actor, err := s.enrichActor(ctx, actor)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	var comment pgtype.Text
	if decision == workflow.StepStatusReturned || decision == workflow.StepStatusRejected {
		c, err := workflow.ValidateSubstantiveComment("comment", rawComment)
		if err != nil {
			return workflow.RequestDetail{}, err
		}
		comment = pgtype.Text{String: c, Valid: true}
	} else if trimmed := strings.TrimSpace(rawComment); trimmed != "" {
		comment = pgtype.Text{String: trimmed, Valid: true}
	}
	reqUID, err := ParseUUID(requestID)
	if err != nil {
		return workflow.RequestDetail{}, workflow.ErrNotFound
	}
	stepUID, err := ParseUUID(stepID)
	if err != nil {
		return workflow.RequestDetail{}, workflow.ErrNotFound
	}
	actorUID, err := ParseUUID(actor.UserID)
	if err != nil {
		return workflow.RequestDetail{}, workflow.ErrNotFound
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	existing, err := q.GetRequestForUpdate(ctx, reqUID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return workflow.RequestDetail{}, workflow.ErrNotFound
		}
		return workflow.RequestDetail{}, err
	}
	stepRow, err := q.GetStepInstanceForUpdate(ctx, dbgen.GetStepInstanceForUpdateParams{
		ID:        stepUID,
		RequestID: reqUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return workflow.RequestDetail{}, workflow.ErrNotFound
		}
		return workflow.RequestDetail{}, err
	}

	detail, err := s.loadDetailTx(ctx, q, existing)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	_, applicantTier, err := loadUserContextWith(ctx, tx, detail.ApplicantID)
	if err != nil {
		return workflow.RequestDetail{}, err
	}

	now := s.now()
	stepModel := mapStepInstanceRow(stepRow)
	activeDels, err := loadActiveDelegationsForPrincipal(ctx, q, stepModel.AssigneeUserID, now)
	if err != nil {
		return workflow.RequestDetail{}, err
	}

	hasActiveDelegation := false
	if detail.Status == workflow.StatusInReview && stepModel.Status == workflow.StepStatusActive {
		for _, d := range activeDels {
			if d.PrincipalID == stepModel.AssigneeUserID && d.DelegateID == actor.UserID && d.IsActiveAt(now) {
				hasActiveDelegation = true
				break
			}
		}
	}
	// IDOR non-enumeration: callers with neither request visibility nor an active delegation on
	// this active step receive 404 Not Found rather than a 403/409 status oracle.
	if !workflow.CanView(actor, detail.Request, applicantTier, detail.Steps, detail.Watchers) && !hasActiveDelegation {
		return workflow.RequestDetail{}, workflow.ErrNotFound
	}
	onBehalfOf, delErr := notify.CanActAsDelegate(actor.UserID, stepModel.AssigneeUserID, detail.ApplicantID, activeDels, now)
	if err := workflow.CanActOnStep(actor, detail.Request, stepModel, delErr == nil && onBehalfOf != ""); err != nil {
		return workflow.RequestDetail{}, err
	}
	if delErr != nil {
		return workflow.RequestDetail{}, workflow.ErrForbidden
	}
	actedOnBehalfUUID, err := parseOptionalPGUUID(onBehalfOf)
	if err != nil {
		return workflow.RequestDetail{}, err
	}

	affected, err := q.DecideStepInstance(ctx, dbgen.DecideStepInstanceParams{
		ID:                stepUID,
		RequestID:         reqUID,
		Status:            string(decision),
		ActedByUserID:     actorUID,
		Comment:           comment,
		ActedOnBehalfOfID: actedOnBehalfUUID,
	})
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	if affected != 1 {
		return workflow.RequestDetail{}, workflow.ErrConflict
	}

	nextStatus := string(workflow.StatusInReview)
	var activeStepID pgtype.UUID
	var decidedAt pgtype.Timestamptz
	var eventType string

	switch decision {
	case workflow.StepStatusApproved:
		eventType = workflow.EventTypeStepApproved
		allSteps, err := q.ListStepInstancesByRequest(ctx, reqUID)
		if err != nil {
			return workflow.RequestDetail{}, err
		}
		foundNext := false
		for _, st := range allSteps {
			if st.Cycle == existing.Cycle && st.Position > stepRow.Position && st.Status == string(workflow.StepStatusPending) {
				n, err := q.ActivateStepInstance(ctx, dbgen.ActivateStepInstanceParams{
					ID:        st.ID,
					RequestID: reqUID,
				})
				if err != nil {
					return workflow.RequestDetail{}, err
				}
				if n == 1 {
					activeStepID = st.ID
					foundNext = true
				}
				break
			}
		}
		if !foundNext {
			nextStatus = string(workflow.StatusApproved)
			decidedAt = pgtype.Timestamptz{Time: now, Valid: true}
		}
	case workflow.StepStatusReturned:
		eventType = workflow.EventTypeStepReturned
		nextStatus = string(workflow.StatusReturned)
		if err := q.CancelRemainingSteps(ctx, dbgen.CancelRemainingStepsParams{
			RequestID: reqUID,
			Cycle:     existing.Cycle,
		}); err != nil {
			return workflow.RequestDetail{}, err
		}
	case workflow.StepStatusRejected:
		eventType = workflow.EventTypeStepRejected
		nextStatus = string(workflow.StatusRejected)
		decidedAt = pgtype.Timestamptz{Time: now, Valid: true}
		if err := q.CancelRemainingSteps(ctx, dbgen.CancelRemainingStepsParams{
			RequestID: reqUID,
			Cycle:     existing.Cycle,
		}); err != nil {
			return workflow.RequestDetail{}, err
		}
	}

	updated, err := q.UpdateRequestLifecycle(ctx, dbgen.UpdateRequestLifecycleParams{
		ID:           reqUID,
		Status:       nextStatus,
		Cycle:        existing.Cycle,
		ActiveStepID: activeStepID,
		SubmittedAt:  existing.SubmittedAt,
		DecidedAt:    decidedAt,
	})
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	if err := insertAuditEntry(ctx, q, AuditEntry{
		ActorID:      actor.UserID,
		OnBehalfOfID: onBehalfOf,
		DepartmentID: actor.DepartmentID,
		EventType:    eventType,
		EntityType:   "request",
		EntityID:     updated.ID.String(),
		Metadata:     map[string]any{"step_id": stepID, "cycle": existing.Cycle},
	}); err != nil {
		return workflow.RequestDetail{}, err
	}
	if nextStatus == string(workflow.StatusApproved) {
		if err := insertAuditEntry(ctx, q, AuditEntry{
			ActorID:      actor.UserID,
			OnBehalfOfID: onBehalfOf,
			DepartmentID: actor.DepartmentID,
			EventType:    workflow.EventTypeRequestApproved,
			EntityType:   "request",
			EntityID:     updated.ID.String(),
			Metadata:     map[string]any{"cycle": existing.Cycle},
		}); err != nil {
			return workflow.RequestDetail{}, err
		}
	} else if nextStatus == string(workflow.StatusRejected) {
		if err := insertAuditEntry(ctx, q, AuditEntry{
			ActorID:      actor.UserID,
			OnBehalfOfID: onBehalfOf,
			DepartmentID: actor.DepartmentID,
			EventType:    workflow.EventTypeRequestRejected,
			EntityType:   "request",
			EntityID:     updated.ID.String(),
			Metadata:     map[string]any{"cycle": existing.Cycle},
		}); err != nil {
			return workflow.RequestDetail{}, err
		}
	}

	detail, err = s.loadDetailTx(ctx, q, updated)
	if err != nil {
		return workflow.RequestDetail{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return workflow.RequestDetail{}, err
	}
	return detail, nil
}

// ListPendingDashboard returns oldest-first active steps awaiting actor.
func (s *WorkflowStore) ListPendingDashboard(ctx context.Context, actor workflow.Actor, raw workflow.ListParams) (workflow.PendingPage, error) {
	params, err := workflow.NormalizeListParams(raw)
	if err != nil {
		return workflow.PendingPage{}, err
	}
	uid, err := ParseUUID(actor.UserID)
	if err != nil {
		return workflow.PendingPage{}, workflow.ErrNotFound
	}
	asOf := pgtype.Timestamptz{Time: s.now(), Valid: true}
	total, err := s.q.CountPendingRequestsForUser(ctx, dbgen.CountPendingRequestsForUserParams{
		AssigneeUserID: uid,
		AsOf:           asOf,
	})
	if err != nil {
		return workflow.PendingPage{}, err
	}
	lim, err := wfInt32(params.Limit)
	if err != nil {
		return workflow.PendingPage{}, err
	}
	off, err := wfInt32(params.Offset)
	if err != nil {
		return workflow.PendingPage{}, err
	}
	rows, err := s.q.ListPendingRequestsForUserPage(ctx, dbgen.ListPendingRequestsForUserPageParams{
		AssigneeUserID: uid,
		AsOf:           asOf,
		PageLimit:      lim,
		PageOffset:     off,
	})
	if err != nil {
		return workflow.PendingPage{}, err
	}
	out := make([]workflow.PendingRequestItem, 0, len(rows))
	for _, r := range rows {
		fv := map[string]any{}
		if len(r.FieldValues) > 0 {
			if err := json.Unmarshal(r.FieldValues, &fv); err != nil {
				return workflow.PendingPage{}, err
			}
		}
		out = append(out, workflow.PendingRequestItem{
			Request: workflow.Request{
				ID:             r.ID.String(),
				RequestNumber:  r.RequestNumber,
				RequestTypeID:  r.RequestTypeID.String(),
				ApplicantID:    r.ApplicantID.String(),
				DepartmentID:   r.DepartmentID.String(),
				Title:          r.Title,
				AmountYen:      pgInt8ToPtr(r.AmountYen),
				Details:        r.Details,
				FieldValues:    fv,
				Status:         workflow.RequestStatus(r.Status),
				Cycle:          int(r.Cycle),
				ActiveStepID:   wfUUIDPtr(r.ActiveStepID),
				WithdrawReason: wfStrPtr(r.WithdrawReason),
				SubmittedAt:    wfTimePtr(r.SubmittedAt),
				DecidedAt:      wfTimePtr(r.DecidedAt),
				WithdrawnAt:    wfTimePtr(r.WithdrawnAt),
				CreatedAt:      r.CreatedAt.Time,
				UpdatedAt:      r.UpdatedAt.Time,
			},
			PendingStepID:       r.PendingStepID.String(),
			PendingStepPosition: int(r.PendingStepPosition),
			PendingActivatedAt:  r.PendingActivatedAt.Time,
		})
	}
	return workflow.PendingPage{Requests: out, Total: int(total), Limit: params.Limit, Offset: params.Offset}, nil
}

// ListMyRequests returns paginated requests authored by actor.
func (s *WorkflowStore) ListMyRequests(ctx context.Context, actor workflow.Actor, raw workflow.ListParams) (workflow.RequestPage, error) {
	params, err := workflow.NormalizeListParams(raw)
	if err != nil {
		return workflow.RequestPage{}, err
	}
	uid, err := ParseUUID(actor.UserID)
	if err != nil {
		return workflow.RequestPage{}, workflow.ErrNotFound
	}
	var st pgtype.Text
	if params.Status != "" {
		st = pgtype.Text{String: params.Status, Valid: true}
	}
	var rt pgtype.UUID
	if params.RequestTypeID != "" {
		rt, err = ParseUUID(params.RequestTypeID)
		if err != nil {
			return workflow.RequestPage{}, &workflow.ValidationError{Field: "request_type_id", Message: "invalid uuid"}
		}
	}
	total, err := s.q.CountMyRequests(ctx, dbgen.CountMyRequestsParams{
		ApplicantID:   uid,
		Status:        st,
		RequestTypeID: rt,
	})
	if err != nil {
		return workflow.RequestPage{}, err
	}
	lim, err := wfInt32(params.Limit)
	if err != nil {
		return workflow.RequestPage{}, err
	}
	off, err := wfInt32(params.Offset)
	if err != nil {
		return workflow.RequestPage{}, err
	}
	rows, err := s.q.ListMyRequestsPage(ctx, dbgen.ListMyRequestsPageParams{
		ApplicantID:   uid,
		Status:        st,
		RequestTypeID: rt,
		PageLimit:     lim,
		PageOffset:    off,
	})
	if err != nil {
		return workflow.RequestPage{}, err
	}
	out := make([]workflow.Request, 0, len(rows))
	for _, r := range rows {
		m, err := mapRequestRow(r)
		if err != nil {
			return workflow.RequestPage{}, err
		}
		out = append(out, m)
	}
	return workflow.RequestPage{Requests: out, Total: int(total), Limit: params.Limit, Offset: params.Offset}, nil
}

// ListWatchedRequests returns submitted requests shared with actor as watcher/CC.
func (s *WorkflowStore) ListWatchedRequests(ctx context.Context, actor workflow.Actor, raw workflow.ListParams) (workflow.RequestPage, error) {
	params, err := workflow.NormalizeListParams(raw)
	if err != nil {
		return workflow.RequestPage{}, err
	}
	uid, err := ParseUUID(actor.UserID)
	if err != nil {
		return workflow.RequestPage{}, workflow.ErrNotFound
	}
	total, err := s.q.CountWatchedRequests(ctx, uid)
	if err != nil {
		return workflow.RequestPage{}, err
	}
	lim, err := wfInt32(params.Limit)
	if err != nil {
		return workflow.RequestPage{}, err
	}
	off, err := wfInt32(params.Offset)
	if err != nil {
		return workflow.RequestPage{}, err
	}
	rows, err := s.q.ListWatchedRequestsPage(ctx, dbgen.ListWatchedRequestsPageParams{
		UserID:     uid,
		PageLimit:  lim,
		PageOffset: off,
	})
	if err != nil {
		return workflow.RequestPage{}, err
	}
	out := make([]workflow.Request, 0, len(rows))
	for _, r := range rows {
		m, err := mapRequestRow(r)
		if err != nil {
			return workflow.RequestPage{}, err
		}
		out = append(out, m)
	}
	return workflow.RequestPage{Requests: out, Total: int(total), Limit: params.Limit, Offset: params.Offset}, nil
}

// ListDepartmentRequests returns submitted requests of lower-tier subordinates in actor's department.
func (s *WorkflowStore) ListDepartmentRequests(ctx context.Context, actor workflow.Actor, raw workflow.ListParams) (workflow.RequestPage, error) {
	actor, err := s.enrichActor(ctx, actor)
	if err != nil {
		return workflow.RequestPage{}, err
	}
	params, err := workflow.NormalizeListParams(raw)
	if err != nil {
		return workflow.RequestPage{}, err
	}
	deptUID, err := ParseUUID(actor.DepartmentID)
	if err != nil {
		return workflow.RequestPage{}, workflow.ErrNotFound
	}
	appUID, err := ParseUUID(actor.UserID)
	if err != nil {
		return workflow.RequestPage{}, workflow.ErrNotFound
	}
	total, err := s.q.CountDepartmentSubordinateRequests(ctx, dbgen.CountDepartmentSubordinateRequestsParams{
		DepartmentID: deptUID,
		ApplicantID:  appUID,
		CallerTier:   string(actor.Tier),
	})
	if err != nil {
		return workflow.RequestPage{}, err
	}
	lim, err := wfInt32(params.Limit)
	if err != nil {
		return workflow.RequestPage{}, err
	}
	off, err := wfInt32(params.Offset)
	if err != nil {
		return workflow.RequestPage{}, err
	}
	rows, err := s.q.ListDepartmentSubordinateRequestsPage(ctx, dbgen.ListDepartmentSubordinateRequestsPageParams{
		DepartmentID: deptUID,
		ApplicantID:  appUID,
		CallerTier:   string(actor.Tier),
		PageLimit:    lim,
		PageOffset:   off,
	})
	if err != nil {
		return workflow.RequestPage{}, err
	}
	out := make([]workflow.Request, 0, len(rows))
	for _, r := range rows {
		m, err := mapRequestRow(r)
		if err != nil {
			return workflow.RequestPage{}, err
		}
		out = append(out, m)
	}
	return workflow.RequestPage{Requests: out, Total: int(total), Limit: params.Limit, Offset: params.Offset}, nil
}

// ListWatchers returns watchers on a request visible to actor.
func (s *WorkflowStore) ListWatchers(ctx context.Context, actor workflow.Actor, requestID string) ([]workflow.Watcher, error) {
	detail, err := s.GetDetail(ctx, actor, requestID)
	if err != nil {
		return nil, err
	}
	return detail.Watchers, nil
}

// AddWatcher adds a read-only watcher to a request and emits watcher.added.
func (s *WorkflowStore) AddWatcher(ctx context.Context, actor workflow.Actor, requestID, targetUserID string) ([]workflow.Watcher, error) {
	detail, err := s.GetDetail(ctx, actor, requestID)
	if err != nil {
		return nil, err
	}
	actor, err = s.enrichActor(ctx, actor)
	if err != nil {
		return nil, err
	}
	_, applicantTier, err := s.loadUserContext(ctx, detail.ApplicantID)
	if err != nil {
		return nil, err
	}
	if !workflow.CanManageWatchers(actor, detail.Request, applicantTier, detail.Steps) {
		return nil, workflow.ErrForbidden
	}
	reqUID, err := ParseUUID(requestID)
	if err != nil {
		return nil, workflow.ErrNotFound
	}
	targetUID, err := ParseUUID(targetUserID)
	if err != nil {
		return nil, &workflow.ValidationError{Field: "user_id", Message: "invalid uuid"}
	}
	addedByUID, err := ParseUUID(actor.UserID)
	if err != nil {
		return nil, workflow.ErrNotFound
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	if err := q.AddRequestWatcher(ctx, dbgen.AddRequestWatcherParams{
		RequestID: reqUID,
		UserID:    targetUID,
		AddedBy:   addedByUID,
	}); err != nil {
		return nil, err
	}
	if err := insertAuditEntry(ctx, q, AuditEntry{
		ActorID:      actor.UserID,
		DepartmentID: actor.DepartmentID,
		EventType:    workflow.EventTypeWatcherAdded,
		EntityType:   "request",
		EntityID:     requestID,
		Metadata:     map[string]any{"watcher_user_id": targetUserID},
	}); err != nil {
		return nil, err
	}
	rows, err := q.ListRequestWatchers(ctx, reqUID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	out := make([]workflow.Watcher, 0, len(rows))
	for _, wr := range rows {
		out = append(out, mapWatcherRow(wr))
	}
	return out, nil
}

// RemoveWatcher removes a watcher from a request and emits watcher.removed.
func (s *WorkflowStore) RemoveWatcher(ctx context.Context, actor workflow.Actor, requestID, targetUserID string) error {
	detail, err := s.GetDetail(ctx, actor, requestID)
	if err != nil {
		return err
	}
	actor, err = s.enrichActor(ctx, actor)
	if err != nil {
		return err
	}
	_, applicantTier, err := s.loadUserContext(ctx, detail.ApplicantID)
	if err != nil {
		return err
	}
	if !workflow.CanManageWatchers(actor, detail.Request, applicantTier, detail.Steps) {
		return workflow.ErrForbidden
	}
	reqUID, err := ParseUUID(requestID)
	if err != nil {
		return workflow.ErrNotFound
	}
	targetUID, err := ParseUUID(targetUserID)
	if err != nil {
		return workflow.ErrNotFound
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	n, err := q.RemoveRequestWatcher(ctx, dbgen.RemoveRequestWatcherParams{
		RequestID: reqUID,
		UserID:    targetUID,
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return workflow.ErrNotFound
	}
	if err := insertAuditEntry(ctx, q, AuditEntry{
		ActorID:      actor.UserID,
		DepartmentID: actor.DepartmentID,
		EventType:    workflow.EventTypeWatcherRemoved,
		EntityType:   "request",
		EntityID:     requestID,
		Metadata:     map[string]any{"watcher_user_id": targetUserID},
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ListComments returns chronological comments on a request visible to actor.
func (s *WorkflowStore) ListComments(ctx context.Context, actor workflow.Actor, requestID string) ([]workflow.Comment, error) {
	detail, err := s.GetDetail(ctx, actor, requestID)
	if err != nil {
		return nil, err
	}
	return detail.Comments, nil
}

// CreateComment posts an immutable discussion comment and emits comment.created.
func (s *WorkflowStore) CreateComment(ctx context.Context, actor workflow.Actor, requestID, rawBody string) (workflow.Comment, error) {
	body := strings.TrimSpace(rawBody)
	if body == "" {
		return workflow.Comment{}, &workflow.ValidationError{Field: "body", Message: "is required"}
	}
	detail, err := s.GetDetail(ctx, actor, requestID)
	if err != nil {
		return workflow.Comment{}, err
	}
	actor, err = s.enrichActor(ctx, actor)
	if err != nil {
		return workflow.Comment{}, err
	}
	_, applicantTier, err := s.loadUserContext(ctx, detail.ApplicantID)
	if err != nil {
		return workflow.Comment{}, err
	}
	if !workflow.CanComment(actor, detail.Request, applicantTier, detail.Steps, detail.Watchers) {
		return workflow.Comment{}, workflow.ErrForbidden
	}
	reqUID, err := ParseUUID(requestID)
	if err != nil {
		return workflow.Comment{}, workflow.ErrNotFound
	}
	authorUID, err := ParseUUID(actor.UserID)
	if err != nil {
		return workflow.Comment{}, workflow.ErrNotFound
	}
	cmtID, err := uuid.NewRandom()
	if err != nil {
		return workflow.Comment{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return workflow.Comment{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	row, err := q.CreateComment(ctx, dbgen.CreateCommentParams{
		ID:        pgtype.UUID{Bytes: cmtID, Valid: true},
		RequestID: reqUID,
		AuthorID:  authorUID,
		Body:      body,
	})
	if err != nil {
		return workflow.Comment{}, err
	}
	if err := insertAuditEntry(ctx, q, AuditEntry{
		ActorID:      actor.UserID,
		DepartmentID: actor.DepartmentID,
		EventType:    workflow.EventTypeCommentCreated,
		EntityType:   "request",
		EntityID:     requestID,
		Metadata:     map[string]any{"comment_id": row.ID.String()},
	}); err != nil {
		return workflow.Comment{}, err
	}
	var nameJA, nameEN string
	if err := tx.QueryRow(ctx, `SELECT display_name_ja, display_name_en FROM users WHERE id = $1`, authorUID).Scan(&nameJA, &nameEN); err != nil {
		return workflow.Comment{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return workflow.Comment{}, err
	}
	return workflow.Comment{
		ID:           row.ID.String(),
		RequestID:    row.RequestID.String(),
		AuthorID:     row.AuthorID.String(),
		AuthorNameJA: nameJA,
		AuthorNameEN: nameEN,
		Body:         row.Body,
		CreatedAt:    row.CreatedAt.Time,
	}, nil
}

// FindRequestIDByTitle looks up an existing request ID by exact title (used for idempotent demo/QA seeding).
func (s *WorkflowStore) FindRequestIDByTitle(ctx context.Context, title string) (string, bool, error) {
	id, err := s.q.GetRequestIDByTitle(ctx, title)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("find request by title %q: %w", title, err)
	}
	return id.String(), true, nil
}

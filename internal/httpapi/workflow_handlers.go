package httpapi

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/workflow"
)

// WorkflowFlow is the consumer-side interface satisfied by *store.WorkflowStore.
type WorkflowFlow interface {
	ListPendingDashboard(ctx context.Context, actor workflow.Actor, raw workflow.ListParams) (workflow.PendingPage, error)
	ListMyRequests(ctx context.Context, actor workflow.Actor, raw workflow.ListParams) (workflow.RequestPage, error)
	ListWatchedRequests(ctx context.Context, actor workflow.Actor, raw workflow.ListParams) (workflow.RequestPage, error)
	ListDepartmentRequests(ctx context.Context, actor workflow.Actor, raw workflow.ListParams) (workflow.RequestPage, error)
	CreateDraft(ctx context.Context, actor workflow.Actor, input workflow.CreateDraftInput) (workflow.RequestDetail, error)
	GetDetail(ctx context.Context, actor workflow.Actor, requestID string) (workflow.RequestDetail, error)
	UpdateDraft(ctx context.Context, actor workflow.Actor, requestID string, input workflow.UpdateDraftInput) (workflow.RequestDetail, error)
	DeleteDraft(ctx context.Context, actor workflow.Actor, requestID string) error
	Submit(ctx context.Context, actor workflow.Actor, requestID string) (workflow.RequestDetail, error)
	Resubmit(ctx context.Context, actor workflow.Actor, requestID string) (workflow.RequestDetail, error)
	Withdraw(ctx context.Context, actor workflow.Actor, requestID, rawReason string) (workflow.RequestDetail, error)
	GetPrintPayload(ctx context.Context, actor workflow.Actor, requestID string) (workflow.RequestDetail, error)
	DecideStep(ctx context.Context, actor workflow.Actor, requestID, stepID string, decision workflow.StepStatus, rawComment string) (workflow.RequestDetail, error)
	ListWatchers(ctx context.Context, actor workflow.Actor, requestID string) ([]workflow.Watcher, error)
	AddWatcher(ctx context.Context, actor workflow.Actor, requestID, targetUserID string) ([]workflow.Watcher, error)
	RemoveWatcher(ctx context.Context, actor workflow.Actor, requestID, targetUserID string) error
	ListComments(ctx context.Context, actor workflow.Actor, requestID string) ([]workflow.Comment, error)
	CreateComment(ctx context.Context, actor workflow.Actor, requestID, rawBody string) (workflow.Comment, error)
}

type stepInstanceResp struct {
	ID             string     `json:"id"`
	RequestID      string     `json:"request_id"`
	Cycle          int        `json:"cycle"`
	Position       int        `json:"position"`
	NameJA         string     `json:"name_ja"`
	NameEN         string     `json:"name_en"`
	TargetKind     string     `json:"target_kind"`
	TargetRole     *string    `json:"target_role,omitempty"`
	AssigneeUserID string     `json:"assignee_user_id"`
	ActedByUserID  *string    `json:"acted_by_user_id,omitempty"`
	Status         string     `json:"status"`
	Comment        *string    `json:"comment,omitempty"`
	ActivatedAt    *time.Time `json:"activated_at,omitempty"`
	DecidedAt      *time.Time `json:"decided_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type watcherResp struct {
	RequestID      string    `json:"request_id"`
	UserID         string    `json:"user_id"`
	AddedBy        string    `json:"added_by"`
	DisplayNameJA  string    `json:"display_name_ja"`
	DisplayNameEN  string    `json:"display_name_en"`
	DepartmentID   string    `json:"department_id"`
	DepartmentTier string    `json:"department_tier"`
	CreatedAt      time.Time `json:"created_at"`
}

type commentResp struct {
	ID           string    `json:"id"`
	RequestID    string    `json:"request_id"`
	AuthorID     string    `json:"author_id"`
	AuthorNameJA string    `json:"author_name_ja"`
	AuthorNameEN string    `json:"author_name_en"`
	Body         string    `json:"body"`
	CreatedAt    time.Time `json:"created_at"`
}

type requestSummaryResp struct {
	ID             string         `json:"id"`
	RequestNumber  int64          `json:"request_number"`
	RequestTypeID  string         `json:"request_type_id"`
	ApplicantID    string         `json:"applicant_id"`
	DepartmentID   string         `json:"department_id"`
	Title          string         `json:"title"`
	AmountYen      *int64         `json:"amount_yen,omitempty"`
	Details        string         `json:"details"`
	FieldValues    map[string]any `json:"field_values"`
	Status         string         `json:"status"`
	Cycle          int            `json:"cycle"`
	ActiveStepID   *string        `json:"active_step_id,omitempty"`
	WithdrawReason *string        `json:"withdraw_reason,omitempty"`
	SubmittedAt    *time.Time     `json:"submitted_at,omitempty"`
	DecidedAt      *time.Time     `json:"decided_at,omitempty"`
	WithdrawnAt    *time.Time     `json:"withdrawn_at,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

type pendingRequestResp struct {
	requestSummaryResp
	PendingStepID       string    `json:"pending_step_id"`
	PendingStepPosition int       `json:"pending_step_position"`
	PendingActivatedAt  time.Time `json:"pending_activated_at"`
}

type requestDetailResp struct {
	requestSummaryResp
	Steps    []stepInstanceResp `json:"steps"`
	Watchers []watcherResp      `json:"watchers"`
	Comments []commentResp      `json:"comments"`
}

type requestListResp struct {
	Requests []requestSummaryResp `json:"requests"`
	Total    int                  `json:"total"`
	Limit    int                  `json:"limit"`
	Offset   int                  `json:"offset"`
}

type pendingRequestListResp struct {
	Requests []pendingRequestResp `json:"requests"`
	Total    int                  `json:"total"`
	Limit    int                  `json:"limit"`
	Offset   int                  `json:"offset"`
}

type watcherListResp struct {
	Watchers []watcherResp `json:"watchers"`
}

type commentListResp struct {
	Comments []commentResp `json:"comments"`
}

type createDraftReq struct {
	RequestTypeID string         `json:"request_type_id"`
	Title         string         `json:"title"`
	AmountYen     *int64         `json:"amount_yen"`
	Details       string         `json:"details"`
	FieldValues   map[string]any `json:"field_values"`
}

type updateDraftReq struct {
	Title       string         `json:"title"`
	AmountYen   *int64         `json:"amount_yen"`
	Details     string         `json:"details"`
	FieldValues map[string]any `json:"field_values"`
}

type reasonReq struct {
	Reason string `json:"reason"`
}

type commentBodyReq struct {
	Comment string `json:"comment"`
}

type addWatcherReq struct {
	UserID string `json:"user_id"`
}

type createCommentReq struct {
	Body string `json:"body"`
}

func toRequestSummaryResp(r workflow.Request) requestSummaryResp {
	fv := r.FieldValues
	if fv == nil {
		fv = map[string]any{}
	}
	return requestSummaryResp{
		ID:             r.ID,
		RequestNumber:  r.RequestNumber,
		RequestTypeID:  r.RequestTypeID,
		ApplicantID:    r.ApplicantID,
		DepartmentID:   r.DepartmentID,
		Title:          r.Title,
		AmountYen:      r.AmountYen,
		Details:        r.Details,
		FieldValues:    fv,
		Status:         string(r.Status),
		Cycle:          r.Cycle,
		ActiveStepID:   r.ActiveStepID,
		WithdrawReason: r.WithdrawReason,
		SubmittedAt:    r.SubmittedAt,
		DecidedAt:      r.DecidedAt,
		WithdrawnAt:    r.WithdrawnAt,
		CreatedAt:      r.CreatedAt,
		UpdatedAt:      r.UpdatedAt,
	}
}

func toWatcherResp(w workflow.Watcher) watcherResp {
	return watcherResp{
		RequestID:      w.RequestID,
		UserID:         w.UserID,
		AddedBy:        w.AddedBy,
		DisplayNameJA:  w.DisplayNameJA,
		DisplayNameEN:  w.DisplayNameEN,
		DepartmentID:   w.DepartmentID,
		DepartmentTier: w.DepartmentTier,
		CreatedAt:      w.CreatedAt,
	}
}

func toCommentResp(c workflow.Comment) commentResp {
	return commentResp{
		ID:           c.ID,
		RequestID:    c.RequestID,
		AuthorID:     c.AuthorID,
		AuthorNameJA: c.AuthorNameJA,
		AuthorNameEN: c.AuthorNameEN,
		Body:         c.Body,
		CreatedAt:    c.CreatedAt,
	}
}

func toRequestDetailResp(d workflow.RequestDetail) requestDetailResp {
	steps := make([]stepInstanceResp, 0, len(d.Steps))
	for _, st := range d.Steps {
		var role *string
		if st.TargetRole != "" {
			r := st.TargetRole
			role = &r
		}
		steps = append(steps, stepInstanceResp{
			ID:             st.ID,
			RequestID:      st.RequestID,
			Cycle:          st.Cycle,
			Position:       st.Position,
			NameJA:         st.NameJA,
			NameEN:         st.NameEN,
			TargetKind:     string(st.TargetKind),
			TargetRole:     role,
			AssigneeUserID: st.AssigneeUserID,
			ActedByUserID:  st.ActedByUserID,
			Status:         string(st.Status),
			Comment:        st.Comment,
			ActivatedAt:    st.ActivatedAt,
			DecidedAt:      st.DecidedAt,
			CreatedAt:      st.CreatedAt,
			UpdatedAt:      st.UpdatedAt,
		})
	}
	watchers := make([]watcherResp, 0, len(d.Watchers))
	for _, w := range d.Watchers {
		watchers = append(watchers, toWatcherResp(w))
	}
	comments := make([]commentResp, 0, len(d.Comments))
	for _, cm := range d.Comments {
		comments = append(comments, toCommentResp(cm))
	}
	return requestDetailResp{
		requestSummaryResp: toRequestSummaryResp(d.Request),
		Steps:              steps,
		Watchers:           watchers,
		Comments:           comments,
	}
}

func workflowActor(c *echo.Context) (workflow.Actor, error) {
	p, err := mustPrincipal(c)
	if err != nil {
		return workflow.Actor{}, err
	}
	perms := make([]string, 0, len(p.Permissions))
	for _, perm := range p.Permissions {
		perms = append(perms, string(perm))
	}
	return workflow.Actor{
		UserID:      p.UserID,
		Permissions: perms,
	}, nil
}

func parseWorkflowListParams(c *echo.Context) (workflow.ListParams, error) {
	p := workflow.ListParams{
		Status:        c.QueryParam("status"),
		RequestTypeID: c.QueryParam("request_type_id"),
	}
	if raw := c.QueryParam("limit"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return workflow.ListParams{}, &ValidationError{Field: "limit", Message: "must be an integer"}
		}
		p.Limit = v
	}
	if raw := c.QueryParam("offset"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return workflow.ListParams{}, &ValidationError{Field: "offset", Message: "must be an integer"}
		}
		p.Offset = v
	}
	return p, nil
}

func (h *Handler) listPendingDashboard(c *echo.Context) error {
	actor, err := workflowActor(c)
	if err != nil {
		return err
	}
	params, err := parseWorkflowListParams(c)
	if err != nil {
		return err
	}
	page, err := h.Workflow.ListPendingDashboard(c.Request().Context(), actor, params)
	if err != nil {
		return err
	}
	items := make([]pendingRequestResp, 0, len(page.Requests))
	for _, r := range page.Requests {
		items = append(items, pendingRequestResp{
			requestSummaryResp:  toRequestSummaryResp(r.Request),
			PendingStepID:       r.PendingStepID,
			PendingStepPosition: r.PendingStepPosition,
			PendingActivatedAt:  r.PendingActivatedAt,
		})
	}
	return c.JSON(http.StatusOK, pendingRequestListResp{Requests: items, Total: page.Total, Limit: page.Limit, Offset: page.Offset})
}

func (h *Handler) listMyRequests(c *echo.Context) error {
	actor, err := workflowActor(c)
	if err != nil {
		return err
	}
	params, err := parseWorkflowListParams(c)
	if err != nil {
		return err
	}
	page, err := h.Workflow.ListMyRequests(c.Request().Context(), actor, params)
	if err != nil {
		return err
	}
	items := make([]requestSummaryResp, 0, len(page.Requests))
	for _, r := range page.Requests {
		items = append(items, toRequestSummaryResp(r))
	}
	return c.JSON(http.StatusOK, requestListResp{Requests: items, Total: page.Total, Limit: page.Limit, Offset: page.Offset})
}

func (h *Handler) listWatchedRequests(c *echo.Context) error {
	actor, err := workflowActor(c)
	if err != nil {
		return err
	}
	params, err := parseWorkflowListParams(c)
	if err != nil {
		return err
	}
	page, err := h.Workflow.ListWatchedRequests(c.Request().Context(), actor, params)
	if err != nil {
		return err
	}
	items := make([]requestSummaryResp, 0, len(page.Requests))
	for _, r := range page.Requests {
		items = append(items, toRequestSummaryResp(r))
	}
	return c.JSON(http.StatusOK, requestListResp{Requests: items, Total: page.Total, Limit: page.Limit, Offset: page.Offset})
}

func (h *Handler) listDepartmentRequests(c *echo.Context) error {
	actor, err := workflowActor(c)
	if err != nil {
		return err
	}
	params, err := parseWorkflowListParams(c)
	if err != nil {
		return err
	}
	page, err := h.Workflow.ListDepartmentRequests(c.Request().Context(), actor, params)
	if err != nil {
		return err
	}
	items := make([]requestSummaryResp, 0, len(page.Requests))
	for _, r := range page.Requests {
		items = append(items, toRequestSummaryResp(r))
	}
	return c.JSON(http.StatusOK, requestListResp{Requests: items, Total: page.Total, Limit: page.Limit, Offset: page.Offset})
}

func (h *Handler) createRequestDraft(c *echo.Context) error {
	actor, err := workflowActor(c)
	if err != nil {
		return err
	}
	var req createDraftReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	detail, err := h.Workflow.CreateDraft(c.Request().Context(), actor, workflow.CreateDraftInput{
		RequestTypeID: req.RequestTypeID,
		Title:         req.Title,
		AmountYen:     req.AmountYen,
		Details:       req.Details,
		FieldValues:   req.FieldValues,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, toRequestDetailResp(detail))
}

func (h *Handler) getRequestDetail(c *echo.Context) error {
	actor, err := workflowActor(c)
	if err != nil {
		return err
	}
	detail, err := h.Workflow.GetDetail(c.Request().Context(), actor, c.Param("requestId"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toRequestDetailResp(detail))
}

func (h *Handler) updateRequestDraft(c *echo.Context) error {
	actor, err := workflowActor(c)
	if err != nil {
		return err
	}
	var req updateDraftReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	detail, err := h.Workflow.UpdateDraft(c.Request().Context(), actor, c.Param("requestId"), workflow.UpdateDraftInput{
		Title:       req.Title,
		AmountYen:   req.AmountYen,
		Details:     req.Details,
		FieldValues: req.FieldValues,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toRequestDetailResp(detail))
}

func (h *Handler) deleteRequestDraft(c *echo.Context) error {
	actor, err := workflowActor(c)
	if err != nil {
		return err
	}
	if err := h.Workflow.DeleteDraft(c.Request().Context(), actor, c.Param("requestId")); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) submitRequest(c *echo.Context) error {
	actor, err := workflowActor(c)
	if err != nil {
		return err
	}
	detail, err := h.Workflow.Submit(c.Request().Context(), actor, c.Param("requestId"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toRequestDetailResp(detail))
}

func (h *Handler) resubmitRequest(c *echo.Context) error {
	actor, err := workflowActor(c)
	if err != nil {
		return err
	}
	detail, err := h.Workflow.Resubmit(c.Request().Context(), actor, c.Param("requestId"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toRequestDetailResp(detail))
}

func (h *Handler) withdrawRequest(c *echo.Context) error {
	actor, err := workflowActor(c)
	if err != nil {
		return err
	}
	var req reasonReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	detail, err := h.Workflow.Withdraw(c.Request().Context(), actor, c.Param("requestId"), req.Reason)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toRequestDetailResp(detail))
}

func (h *Handler) getRequestPrint(c *echo.Context) error {
	actor, err := workflowActor(c)
	if err != nil {
		return err
	}
	detail, err := h.Workflow.GetPrintPayload(c.Request().Context(), actor, c.Param("requestId"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toRequestDetailResp(detail))
}

func (h *Handler) decideRequestStep(c *echo.Context, decision workflow.StepStatus) error {
	actor, err := workflowActor(c)
	if err != nil {
		return err
	}
	var req commentBodyReq
	if c.Request().ContentLength > 0 {
		if err := c.Bind(&req); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
		}
	}
	detail, err := h.Workflow.DecideStep(c.Request().Context(), actor, c.Param("requestId"), c.Param("stepId"), decision, req.Comment)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toRequestDetailResp(detail))
}

func (h *Handler) approveRequestStep(c *echo.Context) error {
	return h.decideRequestStep(c, workflow.StepStatusApproved)
}

func (h *Handler) returnRequestStep(c *echo.Context) error {
	return h.decideRequestStep(c, workflow.StepStatusReturned)
}

func (h *Handler) rejectRequestStep(c *echo.Context) error {
	return h.decideRequestStep(c, workflow.StepStatusRejected)
}

func (h *Handler) listRequestWatchers(c *echo.Context) error {
	actor, err := workflowActor(c)
	if err != nil {
		return err
	}
	watchers, err := h.Workflow.ListWatchers(c.Request().Context(), actor, c.Param("requestId"))
	if err != nil {
		return err
	}
	out := make([]watcherResp, 0, len(watchers))
	for _, w := range watchers {
		out = append(out, toWatcherResp(w))
	}
	return c.JSON(http.StatusOK, watcherListResp{Watchers: out})
}

func (h *Handler) addRequestWatcher(c *echo.Context) error {
	actor, err := workflowActor(c)
	if err != nil {
		return err
	}
	var req addWatcherReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	watchers, err := h.Workflow.AddWatcher(c.Request().Context(), actor, c.Param("requestId"), req.UserID)
	if err != nil {
		return err
	}
	out := make([]watcherResp, 0, len(watchers))
	for _, w := range watchers {
		out = append(out, toWatcherResp(w))
	}
	return c.JSON(http.StatusCreated, watcherListResp{Watchers: out})
}

func (h *Handler) removeRequestWatcher(c *echo.Context) error {
	actor, err := workflowActor(c)
	if err != nil {
		return err
	}
	if err := h.Workflow.RemoveWatcher(c.Request().Context(), actor, c.Param("requestId"), c.Param("userId")); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) listRequestComments(c *echo.Context) error {
	actor, err := workflowActor(c)
	if err != nil {
		return err
	}
	comments, err := h.Workflow.ListComments(c.Request().Context(), actor, c.Param("requestId"))
	if err != nil {
		return err
	}
	out := make([]commentResp, 0, len(comments))
	for _, cm := range comments {
		out = append(out, toCommentResp(cm))
	}
	return c.JSON(http.StatusOK, commentListResp{Comments: out})
}

func (h *Handler) createRequestComment(c *echo.Context) error {
	actor, err := workflowActor(c)
	if err != nil {
		return err
	}
	var req createCommentReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	cm, err := h.Workflow.CreateComment(c.Request().Context(), actor, c.Param("requestId"), req.Body)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, toCommentResp(cm))
}

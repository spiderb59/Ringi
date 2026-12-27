package httpapi

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/catalog"
)

// CatalogFlow is the consumer-side interface satisfied by *catalog.Service.
type CatalogFlow interface {
	ListActiveRequestTypes(ctx context.Context, raw catalog.ListParams) (catalog.RequestTypePage, error)
	GetActiveRequestType(ctx context.Context, id string) (catalog.RequestType, error)
	PreviewChain(ctx context.Context, actor catalog.Actor, requestTypeID string, amountYen *int64) (catalog.PreviewChainResult, error)
	ListAdminRequestTypes(ctx context.Context, raw catalog.ListParams) (catalog.RequestTypePage, error)
	GetAdminRequestType(ctx context.Context, id string) (catalog.RequestTypeDetail, error)
	CreateRequestType(ctx context.Context, actor catalog.Actor, input catalog.CreateRequestTypeInput) (catalog.RequestTypeDetail, error)
	UpdateRequestType(ctx context.Context, actor catalog.Actor, id string, input catalog.UpdateRequestTypeInput) (catalog.RequestTypeDetail, error)
	DeleteRequestType(ctx context.Context, actor catalog.Actor, id string) error
	GetRequestTypeSteps(ctx context.Context, requestTypeID string) ([]catalog.WorkflowStep, error)
	ReplaceRequestTypeSteps(ctx context.Context, actor catalog.Actor, requestTypeID string, steps []catalog.WorkflowStepInput) ([]catalog.WorkflowStep, error)
}

type requestTypeSummaryResp struct {
	ID            string             `json:"id"`
	Code          string             `json:"code"`
	NameJA        string             `json:"name_ja"`
	NameEN        string             `json:"name_en"`
	DescriptionJA string             `json:"description_ja"`
	DescriptionEN string             `json:"description_en"`
	AmountPolicy  string             `json:"amount_policy"`
	FieldDefs     []catalog.FieldDef `json:"field_defs"`
	IsActive      bool               `json:"is_active"`
	StepCount     int                `json:"step_count"`
	CreatedAt     time.Time          `json:"created_at"`
	UpdatedAt     time.Time          `json:"updated_at"`
}

type workflowStepResp struct {
	ID            string    `json:"id"`
	RequestTypeID string    `json:"request_type_id"`
	Position      int       `json:"position"`
	NameJA        string    `json:"name_ja"`
	NameEN        string    `json:"name_en"`
	TargetKind    string    `json:"target_kind"`
	TargetUserID  *string   `json:"target_user_id,omitempty"`
	TargetRole    *string   `json:"target_role,omitempty"`
	MinAmountYen  *int64    `json:"min_amount_yen,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type requestTypeDetailResp struct {
	requestTypeSummaryResp
	Steps []workflowStepResp `json:"steps"`
}

type requestTypeListResp struct {
	RequestTypes []requestTypeSummaryResp `json:"request_types"`
	Total        int                      `json:"total"`
	Limit        int                      `json:"limit"`
	Offset       int                      `json:"offset"`
}

type createRequestTypeReq struct {
	Code          string             `json:"code"`
	NameJA        string             `json:"name_ja"`
	NameEN        string             `json:"name_en"`
	DescriptionJA string             `json:"description_ja"`
	DescriptionEN string             `json:"description_en"`
	AmountPolicy  string             `json:"amount_policy"`
	FieldDefs     []catalog.FieldDef `json:"field_defs"`
	IsActive      *bool              `json:"is_active"`
}

type updateRequestTypeReq struct {
	NameJA        string             `json:"name_ja"`
	NameEN        string             `json:"name_en"`
	DescriptionJA string             `json:"description_ja"`
	DescriptionEN string             `json:"description_en"`
	AmountPolicy  string             `json:"amount_policy"`
	FieldDefs     []catalog.FieldDef `json:"field_defs"`
	IsActive      bool               `json:"is_active"`
}

type workflowStepInputReq struct {
	NameJA       string  `json:"name_ja"`
	NameEN       string  `json:"name_en"`
	TargetKind   string  `json:"target_kind"`
	TargetUserID *string `json:"target_user_id"`
	TargetRole   *string `json:"target_role"`
	MinAmountYen *int64  `json:"min_amount_yen"`
}

type replaceWorkflowStepsReq struct {
	Steps []workflowStepInputReq `json:"steps"`
}

type workflowStepListResp struct {
	Steps []workflowStepResp `json:"steps"`
}

type previewChainReq struct {
	AmountYen *int64 `json:"amount_yen"`
}

type resolvedChainStepResp struct {
	Position       int     `json:"position"`
	NameJA         string  `json:"name_ja"`
	NameEN         string  `json:"name_en"`
	TargetKind     string  `json:"target_kind"`
	TargetRole     *string `json:"target_role,omitempty"`
	MinAmountYen   *int64  `json:"min_amount_yen,omitempty"`
	ApproverUserID string  `json:"approver_user_id"`
	ApproverNameJA string  `json:"approver_name_ja"`
	ApproverNameEN string  `json:"approver_name_en"`
}

type previewChainResp struct {
	RequestTypeID string                  `json:"request_type_id"`
	AmountYen     *int64                  `json:"amount_yen,omitempty"`
	Steps         []resolvedChainStepResp `json:"steps"`
}

func toRequestTypeSummaryResp(rt catalog.RequestType) requestTypeSummaryResp {
	defs := rt.FieldDefs
	if defs == nil {
		defs = []catalog.FieldDef{}
	}
	return requestTypeSummaryResp{
		ID:            rt.ID,
		Code:          rt.Code,
		NameJA:        rt.NameJA,
		NameEN:        rt.NameEN,
		DescriptionJA: rt.DescriptionJA,
		DescriptionEN: rt.DescriptionEN,
		AmountPolicy:  string(rt.AmountPolicy),
		FieldDefs:     defs,
		IsActive:      rt.IsActive,
		StepCount:     rt.StepCount,
		CreatedAt:     rt.CreatedAt,
		UpdatedAt:     rt.UpdatedAt,
	}
}

func toWorkflowStepResp(st catalog.WorkflowStep) workflowStepResp {
	var role *string
	if st.TargetRole != "" {
		r := string(st.TargetRole)
		role = &r
	}
	return workflowStepResp{
		ID:            st.ID,
		RequestTypeID: st.RequestTypeID,
		Position:      st.Position,
		NameJA:        st.NameJA,
		NameEN:        st.NameEN,
		TargetKind:    string(st.TargetKind),
		TargetUserID:  st.TargetUserID,
		TargetRole:    role,
		MinAmountYen:  st.MinAmountYen,
		CreatedAt:     st.CreatedAt,
		UpdatedAt:     st.UpdatedAt,
	}
}

func toRequestTypeDetailResp(d catalog.RequestTypeDetail) requestTypeDetailResp {
	steps := make([]workflowStepResp, 0, len(d.Steps))
	for _, st := range d.Steps {
		steps = append(steps, toWorkflowStepResp(st))
	}
	return requestTypeDetailResp{
		requestTypeSummaryResp: toRequestTypeSummaryResp(d.RequestType),
		Steps:                  steps,
	}
}

func parseCatalogListParams(c *echo.Context) (catalog.ListParams, error) {
	p := catalog.ListParams{
		Search: c.QueryParam("search"),
		Sort:   c.QueryParam("sort"),
	}
	if raw := c.QueryParam("limit"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return catalog.ListParams{}, &ValidationError{Field: "limit", Message: "must be an integer"}
		}
		p.Limit = v
	}
	if raw := c.QueryParam("offset"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return catalog.ListParams{}, &ValidationError{Field: "offset", Message: "must be an integer"}
		}
		p.Offset = v
	}
	return p, nil
}

func catalogActorFromPrincipal(c *echo.Context) (catalog.Actor, error) {
	p, err := mustPrincipal(c)
	if err != nil {
		return catalog.Actor{}, err
	}
	return catalog.Actor{
		UserID: p.UserID,
	}, nil
}

func (h *Handler) listRequestTypes(c *echo.Context) error {
	params, err := parseCatalogListParams(c)
	if err != nil {
		return err
	}
	page, err := h.Catalog.ListActiveRequestTypes(c.Request().Context(), params)
	if err != nil {
		return err
	}
	items := make([]requestTypeSummaryResp, 0, len(page.RequestTypes))
	for _, rt := range page.RequestTypes {
		items = append(items, toRequestTypeSummaryResp(rt))
	}
	return c.JSON(http.StatusOK, requestTypeListResp{
		RequestTypes: items,
		Total:        page.Total,
		Limit:        page.Limit,
		Offset:       page.Offset,
	})
}

func (h *Handler) getRequestType(c *echo.Context) error {
	rt, err := h.Catalog.GetActiveRequestType(c.Request().Context(), c.Param("typeId"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toRequestTypeSummaryResp(rt))
}

func (h *Handler) previewRequestTypeChain(c *echo.Context) error {
	var req previewChainReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	actor, err := catalogActorFromPrincipal(c)
	if err != nil {
		return err
	}
	res, err := h.Catalog.PreviewChain(c.Request().Context(), actor, c.Param("typeId"), req.AmountYen)
	if err != nil {
		return err
	}
	steps := make([]resolvedChainStepResp, 0, len(res.Steps))
	for _, st := range res.Steps {
		var role *string
		if st.TargetRole != "" {
			r := string(st.TargetRole)
			role = &r
		}
		steps = append(steps, resolvedChainStepResp{
			Position:       st.Position,
			NameJA:         st.NameJA,
			NameEN:         st.NameEN,
			TargetKind:     string(st.TargetKind),
			TargetRole:     role,
			MinAmountYen:   st.MinAmountYen,
			ApproverUserID: st.ApproverUserID,
			ApproverNameJA: st.ApproverNameJA,
			ApproverNameEN: st.ApproverNameEN,
		})
	}
	return c.JSON(http.StatusOK, previewChainResp{
		RequestTypeID: res.RequestTypeID,
		AmountYen:     res.AmountYen,
		Steps:         steps,
	})
}

func (h *Handler) listAdminRequestTypes(c *echo.Context) error {
	params, err := parseCatalogListParams(c)
	if err != nil {
		return err
	}
	page, err := h.Catalog.ListAdminRequestTypes(c.Request().Context(), params)
	if err != nil {
		return err
	}
	items := make([]requestTypeSummaryResp, 0, len(page.RequestTypes))
	for _, rt := range page.RequestTypes {
		items = append(items, toRequestTypeSummaryResp(rt))
	}
	return c.JSON(http.StatusOK, requestTypeListResp{
		RequestTypes: items,
		Total:        page.Total,
		Limit:        page.Limit,
		Offset:       page.Offset,
	})
}

func (h *Handler) getAdminRequestType(c *echo.Context) error {
	detail, err := h.Catalog.GetAdminRequestType(c.Request().Context(), c.Param("typeId"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toRequestTypeDetailResp(detail))
}

func (h *Handler) createRequestType(c *echo.Context) error {
	var req createRequestTypeReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	actor, err := catalogActorFromPrincipal(c)
	if err != nil {
		return err
	}
	detail, err := h.Catalog.CreateRequestType(c.Request().Context(), actor, catalog.CreateRequestTypeInput{
		Code:          req.Code,
		NameJA:        req.NameJA,
		NameEN:        req.NameEN,
		DescriptionJA: req.DescriptionJA,
		DescriptionEN: req.DescriptionEN,
		AmountPolicy:  catalog.AmountPolicy(req.AmountPolicy),
		FieldDefs:     req.FieldDefs,
		IsActive:      isActive,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, toRequestTypeDetailResp(detail))
}

func (h *Handler) updateRequestType(c *echo.Context) error {
	var req updateRequestTypeReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	actor, err := catalogActorFromPrincipal(c)
	if err != nil {
		return err
	}
	detail, err := h.Catalog.UpdateRequestType(c.Request().Context(), actor, c.Param("typeId"), catalog.UpdateRequestTypeInput{
		NameJA:        req.NameJA,
		NameEN:        req.NameEN,
		DescriptionJA: req.DescriptionJA,
		DescriptionEN: req.DescriptionEN,
		AmountPolicy:  catalog.AmountPolicy(req.AmountPolicy),
		FieldDefs:     req.FieldDefs,
		IsActive:      req.IsActive,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toRequestTypeDetailResp(detail))
}

func (h *Handler) deleteRequestType(c *echo.Context) error {
	actor, err := catalogActorFromPrincipal(c)
	if err != nil {
		return err
	}
	if err := h.Catalog.DeleteRequestType(c.Request().Context(), actor, c.Param("typeId")); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) getRequestTypeSteps(c *echo.Context) error {
	steps, err := h.Catalog.GetRequestTypeSteps(c.Request().Context(), c.Param("typeId"))
	if err != nil {
		return err
	}
	out := make([]workflowStepResp, 0, len(steps))
	for _, st := range steps {
		out = append(out, toWorkflowStepResp(st))
	}
	return c.JSON(http.StatusOK, workflowStepListResp{Steps: out})
}

func (h *Handler) replaceRequestTypeSteps(c *echo.Context) error {
	var req replaceWorkflowStepsReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	inputs := make([]catalog.WorkflowStepInput, 0, len(req.Steps))
	for _, st := range req.Steps {
		var role catalog.TargetRole
		if st.TargetRole != nil {
			role = catalog.TargetRole(*st.TargetRole)
		}
		inputs = append(inputs, catalog.WorkflowStepInput{
			NameJA:       st.NameJA,
			NameEN:       st.NameEN,
			TargetKind:   catalog.TargetKind(st.TargetKind),
			TargetUserID: st.TargetUserID,
			TargetRole:   role,
			MinAmountYen: st.MinAmountYen,
		})
	}
	actor, err := catalogActorFromPrincipal(c)
	if err != nil {
		return err
	}
	steps, err := h.Catalog.ReplaceRequestTypeSteps(c.Request().Context(), actor, c.Param("typeId"), inputs)
	if err != nil {
		return err
	}
	out := make([]workflowStepResp, 0, len(steps))
	for _, st := range steps {
		out = append(out, toWorkflowStepResp(st))
	}
	return c.JSON(http.StatusOK, workflowStepListResp{Steps: out})
}

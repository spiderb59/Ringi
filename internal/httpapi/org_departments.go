package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/reason"
)

// ActiveDepartmentLister lists active departments for authenticated lookup pickers.
type ActiveDepartmentLister interface {
	ListActiveDepartments(ctx context.Context) ([]org.DepartmentSummary, error)
}

// AdminDepartmentReader loads administrative department summaries and details.
type AdminDepartmentReader interface {
	ListAdminDepartmentsPage(ctx context.Context, params org.ListParams) ([]org.AdminDepartment, int, error)
	GetAdminDepartment(ctx context.Context, departmentID string) (org.AdminDepartment, error)
}

// AdminDepartmentWriter executes single-call atomic department mutations.
type AdminDepartmentWriter interface {
	CreateDepartment(ctx context.Context, in org.CreateDepartmentInput) (org.AdminDepartment, error)
	UpdateDepartment(ctx context.Context, in org.UpdateDepartmentInput) (org.AdminDepartment, error)
	DeleteDepartment(ctx context.Context, departmentID, actorID string) error
}

type departmentSummaryResp struct {
	ID     string `json:"id"`
	Code   string `json:"code"`
	NameJA string `json:"name_ja"`
	NameEN string `json:"name_en"`
}

type adminDepartmentResp struct {
	ID                      string              `json:"id"`
	Code                    string              `json:"code"`
	NameJA                  string              `json:"name_ja"`
	NameEN                  string              `json:"name_en"`
	PrimarySectionChiefID   *string             `json:"primary_section_chief_id"`
	PrimaryDepartmentHeadID *string             `json:"primary_department_head_id"`
	IsActive                bool                `json:"is_active"`
	MemberCount             int                 `json:"member_count"`
	DepartmentHeads         []userDirectoryResp `json:"department_heads"`
	CreatedAt               time.Time           `json:"created_at"`
	UpdatedAt               time.Time           `json:"updated_at"`
}

func toDepartmentSummaryResp(d org.DepartmentSummary) departmentSummaryResp {
	return departmentSummaryResp{
		ID:     d.ID,
		Code:   d.Code,
		NameJA: d.NameJA,
		NameEN: d.NameEN,
	}
}

func toAdminDepartmentResp(d org.AdminDepartment) adminDepartmentResp {
	heads := make([]userDirectoryResp, 0, len(d.DepartmentHeads))
	for _, h := range d.DepartmentHeads {
		heads = append(heads, toUserDirectoryResp(h))
	}
	return adminDepartmentResp{
		ID:                      d.ID,
		Code:                    d.Code,
		NameJA:                  d.NameJA,
		NameEN:                  d.NameEN,
		PrimarySectionChiefID:   d.PrimarySectionChiefID,
		PrimaryDepartmentHeadID: d.PrimaryDepartmentHeadID,
		IsActive:                d.IsActive,
		MemberCount:             d.MemberCount,
		DepartmentHeads:         heads,
		CreatedAt:               d.CreatedAt,
		UpdatedAt:               d.UpdatedAt,
	}
}

func (h *Handler) listActiveDepartments(c *echo.Context) error {
	if h.ActiveDepts == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "departments unavailable")
	}
	depts, err := h.ActiveDepts.ListActiveDepartments(c.Request().Context())
	if err != nil {
		return err
	}
	items := make([]departmentSummaryResp, 0, len(depts))
	for _, d := range depts {
		items = append(items, toDepartmentSummaryResp(d))
	}
	return c.JSON(http.StatusOK, map[string]any{"departments": items})
}

var allowedDepartmentSorts = []string{"code", "-code", "name", "-name"}

func (h *Handler) listAdminDepartments(c *echo.Context) error {
	if h.AdminDeptRead == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "departments unavailable")
	}
	params, err := org.ParseListParams(
		c.QueryParam("limit"),
		c.QueryParam("offset"),
		c.QueryParam("search"),
		c.QueryParam("sort"),
		allowedDepartmentSorts,
		"code",
	)
	if err != nil {
		return err
	}
	depts, total, err := h.AdminDeptRead.ListAdminDepartmentsPage(c.Request().Context(), params)
	if err != nil {
		return err
	}
	items := make([]adminDepartmentResp, 0, len(depts))
	for _, d := range depts {
		items = append(items, toAdminDepartmentResp(d))
	}
	return c.JSON(http.StatusOK, map[string]any{
		"departments": items,
		"total":       total,
		"limit":       params.Limit,
		"offset":      params.Offset,
	})
}

func (h *Handler) getAdminDepartment(c *echo.Context) error {
	if h.AdminDeptRead == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "departments unavailable")
	}
	dept, err := h.AdminDeptRead.GetAdminDepartment(c.Request().Context(), c.Param("departmentId"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toAdminDepartmentResp(dept))
}

type createDepartmentReq struct {
	Code                    string  `json:"code"`
	NameJA                  string  `json:"name_ja"`
	NameEN                  string  `json:"name_en"`
	PrimarySectionChiefID   *string `json:"primary_section_chief_id"`
	PrimaryDepartmentHeadID *string `json:"primary_department_head_id"`
	IsActive                *bool   `json:"is_active"`
}

func (r createDepartmentReq) Validate() error {
	code := strings.TrimSpace(r.Code)
	if code == "" || utf8.RuneCountInString(code) > maxCodeRunes {
		return &ValidationError{Field: "code", Reason: reason.OutOfRange, Params: reason.Params{"min": 1, "max": 64}, Message: "must be between 1 and 64 characters"}
	}
	if strings.TrimSpace(r.NameJA) == "" {
		return &ValidationError{Field: "name_ja", Reason: reason.Required, Message: "name_ja is required"}
	}
	if strings.TrimSpace(r.NameEN) == "" {
		return &ValidationError{Field: "name_en", Reason: reason.Required, Message: "name_en is required"}
	}
	return nil
}

func (h *Handler) createDepartment(c *echo.Context) error {
	if h.AdminDeptWrite == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "departments unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	var req createDepartmentReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := req.Validate(); err != nil {
		return err
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	created, err := h.AdminDeptWrite.CreateDepartment(c.Request().Context(), org.CreateDepartmentInput{
		Code:                    strings.TrimSpace(req.Code),
		NameJA:                  strings.TrimSpace(req.NameJA),
		NameEN:                  strings.TrimSpace(req.NameEN),
		PrimarySectionChiefID:   req.PrimarySectionChiefID,
		PrimaryDepartmentHeadID: req.PrimaryDepartmentHeadID,
		IsActive:                isActive,
		ActorID:                 p.UserID,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, toAdminDepartmentResp(created))
}

type updateDepartmentReq struct {
	NameJA                  string  `json:"name_ja"`
	NameEN                  string  `json:"name_en"`
	PrimarySectionChiefID   *string `json:"primary_section_chief_id"`
	PrimaryDepartmentHeadID *string `json:"primary_department_head_id"`
	IsActive                *bool   `json:"is_active"`
}

func (r updateDepartmentReq) Validate() error {
	if strings.TrimSpace(r.NameJA) == "" {
		return &ValidationError{Field: "name_ja", Reason: reason.Required, Message: "name_ja is required"}
	}
	if strings.TrimSpace(r.NameEN) == "" {
		return &ValidationError{Field: "name_en", Reason: reason.Required, Message: "name_en is required"}
	}
	if r.IsActive == nil {
		return &ValidationError{Field: "is_active", Reason: reason.Required, Message: "is_active is required"}
	}
	return nil
}

func (h *Handler) updateDepartment(c *echo.Context) error {
	if h.AdminDeptWrite == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "departments unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	var req updateDepartmentReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := req.Validate(); err != nil {
		return err
	}
	updated, err := h.AdminDeptWrite.UpdateDepartment(c.Request().Context(), org.UpdateDepartmentInput{
		ID:                      c.Param("departmentId"),
		NameJA:                  strings.TrimSpace(req.NameJA),
		NameEN:                  strings.TrimSpace(req.NameEN),
		PrimarySectionChiefID:   req.PrimarySectionChiefID,
		PrimaryDepartmentHeadID: req.PrimaryDepartmentHeadID,
		IsActive:                *req.IsActive,
		ActorID:                 p.UserID,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toAdminDepartmentResp(updated))
}

func (h *Handler) deleteDepartment(c *echo.Context) error {
	if h.AdminDeptWrite == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "departments unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	if err := h.AdminDeptWrite.DeleteDepartment(c.Request().Context(), c.Param("departmentId"), p.UserID); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

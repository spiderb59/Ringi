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

// PermissionLister lists the closed RBAC permission catalog.
type PermissionLister interface {
	ListPermissions(ctx context.Context) ([]org.PermissionItem, error)
}

// AdminRoleReader loads managed RBAC role lists and details.
type AdminRoleReader interface {
	ListAdminRolesPage(ctx context.Context, params org.ListParams) ([]org.RoleDetail, int, error)
	GetRole(ctx context.Context, roleID string) (org.RoleDetail, error)
}

// AdminRoleWriter executes single-call atomic RBAC role mutations.
type AdminRoleWriter interface {
	CreateRole(ctx context.Context, in org.CreateRoleInput) (org.RoleDetail, error)
	UpdateRole(ctx context.Context, in org.UpdateRoleInput) (org.RoleDetail, error)
	DeleteRole(ctx context.Context, roleID, actorID string) error
}

type permissionResp struct {
	Code          org.Permission `json:"code"`
	DescriptionJA string         `json:"description_ja"`
	DescriptionEN string         `json:"description_en"`
}

type roleResp struct {
	ID            string           `json:"id"`
	Code          string           `json:"code"`
	NameJA        string           `json:"name_ja"`
	NameEN        string           `json:"name_en"`
	DescriptionJA string           `json:"description_ja"`
	DescriptionEN string           `json:"description_en"`
	IsSystem      bool             `json:"is_system"`
	Permissions   []org.Permission `json:"permissions"`
	UserCount     int              `json:"user_count"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
}

func toPermissionResp(p org.PermissionItem) permissionResp {
	return permissionResp{
		Code:          p.Code,
		DescriptionJA: p.DescriptionJA,
		DescriptionEN: p.DescriptionEN,
	}
}

func toRoleResp(r org.RoleDetail) roleResp {
	perms := r.Permissions
	if perms == nil {
		perms = []org.Permission{}
	}
	return roleResp{
		ID:            r.ID,
		Code:          r.Code,
		NameJA:        r.NameJA,
		NameEN:        r.NameEN,
		DescriptionJA: r.DescriptionJA,
		DescriptionEN: r.DescriptionEN,
		IsSystem:      r.IsSystem,
		Permissions:   perms,
		UserCount:     r.UserCount,
		CreatedAt:     r.CreatedAt,
		UpdatedAt:     r.UpdatedAt,
	}
}

func (h *Handler) listPermissions(c *echo.Context) error {
	if h.Permissions == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "permissions unavailable")
	}
	perms, err := h.Permissions.ListPermissions(c.Request().Context())
	if err != nil {
		return err
	}
	items := make([]permissionResp, 0, len(perms))
	for _, p := range perms {
		items = append(items, toPermissionResp(p))
	}
	return c.JSON(http.StatusOK, map[string]any{"permissions": items})
}

var allowedRoleSorts = []string{"code", "-code", "name", "-name"}

func (h *Handler) listRoles(c *echo.Context) error {
	if h.AdminRoleRead == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "roles unavailable")
	}
	params, err := org.ParseListParams(
		c.QueryParam("limit"),
		c.QueryParam("offset"),
		c.QueryParam("search"),
		c.QueryParam("sort"),
		allowedRoleSorts,
		"",
	)
	if err != nil {
		return err
	}
	roles, total, err := h.AdminRoleRead.ListAdminRolesPage(c.Request().Context(), params)
	if err != nil {
		return err
	}
	items := make([]roleResp, 0, len(roles))
	for _, r := range roles {
		items = append(items, toRoleResp(r))
	}
	return c.JSON(http.StatusOK, map[string]any{
		"roles":  items,
		"total":  total,
		"limit":  params.Limit,
		"offset": params.Offset,
	})
}

func (h *Handler) getRole(c *echo.Context) error {
	if h.AdminRoleRead == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "roles unavailable")
	}
	role, err := h.AdminRoleRead.GetRole(c.Request().Context(), c.Param("roleId"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toRoleResp(role))
}

type createRoleReq struct {
	Code          string           `json:"code"`
	NameJA        string           `json:"name_ja"`
	NameEN        string           `json:"name_en"`
	DescriptionJA string           `json:"description_ja"`
	DescriptionEN string           `json:"description_en"`
	Permissions   []org.Permission `json:"permissions"`
}

func (r createRoleReq) Validate() error {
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
	if r.Permissions == nil {
		return &ValidationError{Field: "permissions", Reason: reason.Required, Message: "permissions array is required"}
	}
	return org.ValidatePermissions(r.Permissions)
}

func (h *Handler) createRole(c *echo.Context) error {
	if h.AdminRoleWrite == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "roles unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	var req createRoleReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := req.Validate(); err != nil {
		return err
	}
	if h.AdminAuth != nil {
		if err := h.AdminAuth.AuthorizeRolePermissions(c.Request().Context(), p.UserID, p.Permissions, "", req.Permissions, "role.create"); err != nil {
			return err
		}
	}
	created, err := h.AdminRoleWrite.CreateRole(c.Request().Context(), org.CreateRoleInput{
		Code:          strings.TrimSpace(req.Code),
		NameJA:        strings.TrimSpace(req.NameJA),
		NameEN:        strings.TrimSpace(req.NameEN),
		DescriptionJA: req.DescriptionJA,
		DescriptionEN: req.DescriptionEN,
		Permissions:   req.Permissions,
		ActorID:       p.UserID,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, toRoleResp(created))
}

type updateRoleReq struct {
	NameJA        string           `json:"name_ja"`
	NameEN        string           `json:"name_en"`
	DescriptionJA *string          `json:"description_ja"`
	DescriptionEN *string          `json:"description_en"`
	Permissions   []org.Permission `json:"permissions"`
}

func (r updateRoleReq) Validate() error {
	if strings.TrimSpace(r.NameJA) == "" {
		return &ValidationError{Field: "name_ja", Reason: reason.Required, Message: "name_ja is required"}
	}
	if strings.TrimSpace(r.NameEN) == "" {
		return &ValidationError{Field: "name_en", Reason: reason.Required, Message: "name_en is required"}
	}
	if r.DescriptionJA == nil {
		return &ValidationError{Field: "description_ja", Reason: reason.Required, Message: "description_ja is required"}
	}
	if r.DescriptionEN == nil {
		return &ValidationError{Field: "description_en", Reason: reason.Required, Message: "description_en is required"}
	}
	if r.Permissions == nil {
		return &ValidationError{Field: "permissions", Reason: reason.Required, Message: "permissions array is required"}
	}
	return org.ValidatePermissions(r.Permissions)
}

func (h *Handler) updateRole(c *echo.Context) error {
	if h.AdminRoleWrite == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "roles unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	var req updateRoleReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := req.Validate(); err != nil {
		return err
	}
	roleID := c.Param("roleId")
	if h.AdminAuth != nil {
		if h.AdminRoleRead != nil {
			existing, err := h.AdminRoleRead.GetRole(c.Request().Context(), roleID)
			if err != nil {
				return err
			}
			if err := h.AdminAuth.AuthorizeRolePermissions(c.Request().Context(), p.UserID, p.Permissions, roleID, existing.Permissions, "role.update"); err != nil {
				return err
			}
		}
		if err := h.AdminAuth.AuthorizeRolePermissions(c.Request().Context(), p.UserID, p.Permissions, roleID, req.Permissions, "role.update"); err != nil {
			return err
		}
	}
	updated, err := h.AdminRoleWrite.UpdateRole(c.Request().Context(), org.UpdateRoleInput{
		ID:            roleID,
		NameJA:        strings.TrimSpace(req.NameJA),
		NameEN:        strings.TrimSpace(req.NameEN),
		DescriptionJA: *req.DescriptionJA,
		DescriptionEN: *req.DescriptionEN,
		Permissions:   req.Permissions,
		ActorID:       p.UserID,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toRoleResp(updated))
}

func (h *Handler) deleteRole(c *echo.Context) error {
	if h.AdminRoleWrite == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "roles unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	roleID := c.Param("roleId")
	if h.AdminAuth != nil && h.AdminRoleRead != nil {
		existing, err := h.AdminRoleRead.GetRole(c.Request().Context(), roleID)
		if err != nil {
			return err
		}
		if err := h.AdminAuth.AuthorizeRolePermissions(c.Request().Context(), p.UserID, p.Permissions, roleID, existing.Permissions, "role.delete"); err != nil {
			return err
		}
	}
	if err := h.AdminRoleWrite.DeleteRole(c.Request().Context(), roleID, p.UserID); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

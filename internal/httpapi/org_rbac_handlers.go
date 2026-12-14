package httpapi

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
)

const maxCodeRunes = 64

// DepartmentSummaryView mirrors OpenAPI DepartmentSummary.
type DepartmentSummaryView struct {
	ID     string `json:"id"`
	Code   string `json:"code"`
	NameJA string `json:"name_ja"`
	NameEN string `json:"name_en"`
}

// UserDirectoryView mirrors OpenAPI UserDirectoryItem.
type UserDirectoryView struct {
	ID            string   `json:"id"`
	DisplayNameJA string   `json:"display_name_ja"`
	DisplayNameEN string   `json:"display_name_en"`
	DepartmentID  string   `json:"department_id"`
	Tier          org.Tier `json:"department_tier"`
}

// AdminDepartmentView mirrors OpenAPI AdminDepartmentDetail.
type AdminDepartmentView struct {
	ID                      string              `json:"id"`
	Code                    string              `json:"code"`
	NameJA                  string              `json:"name_ja"`
	NameEN                  string              `json:"name_en"`
	PrimarySectionChiefID   *string             `json:"primary_section_chief_id"`
	PrimaryDepartmentHeadID *string             `json:"primary_department_head_id"`
	IsActive                bool                `json:"is_active"`
	MemberCount             int                 `json:"member_count"`
	DepartmentHeads         []UserDirectoryView `json:"department_heads"`
	CreatedAt               time.Time           `json:"created_at"`
	UpdatedAt               time.Time           `json:"updated_at"`
}

// CreateDepartmentParams carries validated input for creating a department.
type CreateDepartmentParams struct {
	Code                    string
	NameJA                  string
	NameEN                  string
	PrimarySectionChiefID   *string
	PrimaryDepartmentHeadID *string
	IsActive                bool
	ActorID                 string
}

// UpdateDepartmentParams carries validated input for updating a department.
type UpdateDepartmentParams struct {
	ID                      string
	NameJA                  string
	NameEN                  string
	PrimarySectionChiefID   *string
	PrimaryDepartmentHeadID *string
	IsActive                bool
	ActorID                 string
}

// AdminUserFilter carries optional query filters for ListAdminUsers.
type AdminUserFilter struct {
	DepartmentID *string
	Tier         *org.Tier
	RoleCode     *string
	IsActive     *bool
}

// AdminUserView mirrors OpenAPI AdminUserDetail.
type AdminUserView struct {
	ID                string    `json:"id"`
	Email             string    `json:"email"`
	DisplayNameJA     string    `json:"display_name_ja"`
	DisplayNameEN     string    `json:"display_name_en"`
	DepartmentID      string    `json:"department_id"`
	Tier              org.Tier  `json:"department_tier"`
	ReportsToID       *string   `json:"reports_to_id"`
	IsFinanceApprover bool      `json:"is_finance_approver"`
	Locale            string    `json:"locale"`
	IsActive          bool      `json:"is_active"`
	Roles             []string  `json:"roles"`
	PasskeyCount      int       `json:"passkey_count"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// CreateUserParams carries validated input (with pre-hashed password) for creating a user.
type CreateUserParams struct {
	Email             string
	PasswordHash      string
	DisplayNameJA     string
	DisplayNameEN     string
	DepartmentID      string
	Tier              org.Tier
	ReportsToID       *string
	IsFinanceApprover bool
	Locale            string
	IsActive          bool
	RoleIDs           []string
	ActorID           string
}

// UpdateUserParams carries validated input for updating a user.
type UpdateUserParams struct {
	ID                string
	DisplayNameJA     string
	DisplayNameEN     string
	DepartmentID      string
	Tier              org.Tier
	ReportsToID       *string
	IsFinanceApprover bool
	IsActive          bool
	ActorID           string
}

// PermissionView mirrors OpenAPI PermissionItem.
type PermissionView struct {
	Code          org.Permission `json:"code"`
	DescriptionJA string         `json:"description_ja"`
	DescriptionEN string         `json:"description_en"`
}

// RoleView mirrors OpenAPI RoleDetail.
type RoleView struct {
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

// CreateRoleParams carries validated input for creating a custom RBAC role.
type CreateRoleParams struct {
	Code          string
	NameJA        string
	NameEN        string
	DescriptionJA string
	DescriptionEN string
	Permissions   []org.Permission
	ActorID       string
}

// UpdateRoleParams carries validated input for updating an RBAC role.
type UpdateRoleParams struct {
	ID            string
	NameJA        string
	NameEN        string
	DescriptionJA string
	DescriptionEN string
	Permissions   []org.Permission
	ActorID       string
}

// OrgBackend is the narrow consumer-side persistence interface required by Unit 2 org, user, and RBAC handlers.
type OrgBackend interface {
	ListActiveDepartments(ctx context.Context) ([]DepartmentSummaryView, error)
	ListAdminDepartments(ctx context.Context) ([]AdminDepartmentView, error)
	GetAdminDepartment(ctx context.Context, departmentID string) (AdminDepartmentView, error)
	CreateDepartment(ctx context.Context, in CreateDepartmentParams) (AdminDepartmentView, error)
	UpdateDepartment(ctx context.Context, in UpdateDepartmentParams) (AdminDepartmentView, error)
	DeleteDepartment(ctx context.Context, departmentID, actorID string) error

	ListUserDirectory(ctx context.Context) ([]UserDirectoryView, error)
	ListAdminUsers(ctx context.Context, filter AdminUserFilter) ([]AdminUserView, error)
	GetAdminUser(ctx context.Context, userID string) (AdminUserView, error)
	CreateUser(ctx context.Context, in CreateUserParams) (AdminUserView, error)
	UpdateUser(ctx context.Context, in UpdateUserParams) (AdminUserView, error)
	DeactivateUser(ctx context.Context, targetUserID, actorID string) (int, error)
	ReplaceUserRoles(ctx context.Context, targetUserID string, roleIDs []string, actorID string) ([]string, error)

	ListPermissions(ctx context.Context) ([]PermissionView, error)
	ListRoles(ctx context.Context) ([]RoleView, error)
	GetRole(ctx context.Context, roleID string) (RoleView, error)
	CreateRole(ctx context.Context, in CreateRoleParams) (RoleView, error)
	UpdateRole(ctx context.Context, in UpdateRoleParams) (RoleView, error)
	DeleteRole(ctx context.Context, roleID, actorID string) error
}

type orgRBACHandlers struct {
	org  OrgBackend
	auth AuthBackend
}

func registerOrgRBACRoutes(v1 *echo.Group, h *orgRBACHandlers, sessionGuard, csrfGuard echo.MiddlewareFunc) {
	// Authenticated non-admin lookup routes (§2.3, §2.4).
	v1.GET("/departments", h.listActiveDepartments, sessionGuard)
	v1.GET("/users/directory", h.listUserDirectory, sessionGuard)

	// Admin Departments (§2.3 — departments:manage).
	deptAdmin := v1.Group("/admin/departments", sessionGuard, csrfGuard, requirePermissionMiddleware(org.PermDepartmentsManage))
	deptAdmin.GET("", h.listAdminDepartments)
	deptAdmin.POST("", h.createDepartment)
	deptAdmin.GET("/:departmentId", h.getAdminDepartment)
	deptAdmin.PUT("/:departmentId", h.updateDepartment)
	deptAdmin.DELETE("/:departmentId", h.deleteDepartment)

	// Admin Users (§2.4 — users:manage, rbac:manage, users:manage_2fa).
	usersManage := requirePermissionMiddleware(org.PermUsersManage)
	rbacManage := requirePermissionMiddleware(org.PermRBACManage)
	usersManage2FA := requirePermissionMiddleware(org.PermUsersManage2FA)

	adminUsers := v1.Group("/admin/users", sessionGuard, csrfGuard)
	adminUsers.GET("", h.listAdminUsers, usersManage)
	adminUsers.POST("", h.createAdminUser, usersManage)
	adminUsers.GET("/:userId", h.getAdminUser, usersManage)
	adminUsers.PUT("/:userId", h.updateAdminUser, usersManage)
	adminUsers.DELETE("/:userId", h.deactivateAdminUser, usersManage)
	adminUsers.PUT("/:userId/roles", h.replaceUserRoles, rbacManage)
	adminUsers.DELETE("/:userId/sessions", h.revokeUserSessions, usersManage)
	adminUsers.DELETE("/:userId/passkeys", h.resetUserPasskeys, usersManage2FA)

	// Managed RBAC Roles & Permissions (§2.5 — rbac:manage).
	rbacGroup := v1.Group("/admin/rbac", sessionGuard, csrfGuard, rbacManage)
	rbacGroup.GET("/permissions", h.listPermissions)
	rbacGroup.GET("/roles", h.listRoles)
	rbacGroup.POST("/roles", h.createRole)
	rbacGroup.GET("/roles/:roleId", h.getRole)
	rbacGroup.PUT("/roles/:roleId", h.updateRole)
	rbacGroup.DELETE("/roles/:roleId", h.deleteRole)
}

func (h *orgRBACHandlers) listActiveDepartments(c *echo.Context) error {
	ctx := c.Request().Context()
	depts, err := h.org.ListActiveDepartments(ctx)
	if err != nil {
		return err
	}
	if depts == nil {
		depts = []DepartmentSummaryView{}
	}
	return c.JSON(http.StatusOK, map[string]any{"departments": depts})
}

func (h *orgRBACHandlers) listAdminDepartments(c *echo.Context) error {
	ctx := c.Request().Context()
	depts, err := h.org.ListAdminDepartments(ctx)
	if err != nil {
		return err
	}
	if depts == nil {
		depts = []AdminDepartmentView{}
	}
	return c.JSON(http.StatusOK, map[string]any{"departments": depts})
}

func (h *orgRBACHandlers) getAdminDepartment(c *echo.Context) error {
	ctx := c.Request().Context()
	dept, err := h.org.GetAdminDepartment(ctx, c.Param("departmentId"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dept)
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
		return &ValidationError{Field: "code", Message: "must be between 1 and 64 characters"}
	}
	if strings.TrimSpace(r.NameJA) == "" {
		return &ValidationError{Field: "name_ja", Message: "name_ja is required"}
	}
	if strings.TrimSpace(r.NameEN) == "" {
		return &ValidationError{Field: "name_en", Message: "name_en is required"}
	}
	return nil
}

func (h *orgRBACHandlers) createDepartment(c *echo.Context) error {
	ctx := c.Request().Context()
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
	created, err := h.org.CreateDepartment(ctx, CreateDepartmentParams{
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
	return c.JSON(http.StatusCreated, created)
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
		return &ValidationError{Field: "name_ja", Message: "name_ja is required"}
	}
	if strings.TrimSpace(r.NameEN) == "" {
		return &ValidationError{Field: "name_en", Message: "name_en is required"}
	}
	if r.IsActive == nil {
		return &ValidationError{Field: "is_active", Message: "is_active is required"}
	}
	return nil
}

func (h *orgRBACHandlers) updateDepartment(c *echo.Context) error {
	ctx := c.Request().Context()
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
	updated, err := h.org.UpdateDepartment(ctx, UpdateDepartmentParams{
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
	return c.JSON(http.StatusOK, updated)
}

func (h *orgRBACHandlers) deleteDepartment(c *echo.Context) error {
	ctx := c.Request().Context()
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	if err := h.org.DeleteDepartment(ctx, c.Param("departmentId"), p.UserID); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *orgRBACHandlers) listUserDirectory(c *echo.Context) error {
	ctx := c.Request().Context()
	users, err := h.org.ListUserDirectory(ctx)
	if err != nil {
		return err
	}
	if users == nil {
		users = []UserDirectoryView{}
	}
	return c.JSON(http.StatusOK, map[string]any{"users": users})
}

func (h *orgRBACHandlers) listAdminUsers(c *echo.Context) error {
	ctx := c.Request().Context()
	var filter AdminUserFilter
	if rawDept := strings.TrimSpace(c.QueryParam("department_id")); rawDept != "" {
		filter.DepartmentID = &rawDept
	}
	if rawTier := strings.TrimSpace(c.QueryParam("department_tier")); rawTier != "" {
		tier := org.Tier(rawTier)
		if !tier.Valid() {
			return &ValidationError{Field: "department_tier", Message: "invalid department_tier"}
		}
		filter.Tier = &tier
	}
	if rawRole := strings.TrimSpace(c.QueryParam("role")); rawRole != "" {
		filter.RoleCode = &rawRole
	}
	if rawActive := strings.TrimSpace(c.QueryParam("is_active")); rawActive != "" {
		b, err := strconv.ParseBool(rawActive)
		if err != nil {
			return &ValidationError{Field: "is_active", Message: "must be true or false"}
		}
		filter.IsActive = &b
	}

	users, err := h.org.ListAdminUsers(ctx, filter)
	if err != nil {
		return err
	}
	if users == nil {
		users = []AdminUserView{}
	}
	return c.JSON(http.StatusOK, map[string]any{"users": users})
}

func (h *orgRBACHandlers) getAdminUser(c *echo.Context) error {
	ctx := c.Request().Context()
	user, err := h.org.GetAdminUser(ctx, c.Param("userId"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, user)
}

type createUserReq struct {
	Email             string   `json:"email"`
	Password          string   `json:"password"`
	DisplayNameJA     string   `json:"display_name_ja"`
	DisplayNameEN     string   `json:"display_name_en"`
	DepartmentID      string   `json:"department_id"`
	DepartmentTier    org.Tier `json:"department_tier"`
	ReportsToID       *string  `json:"reports_to_id"`
	IsFinanceApprover bool     `json:"is_finance_approver"`
	Locale            string   `json:"locale"`
	RoleIDs           []string `json:"role_ids"`
}

func (r createUserReq) Validate() error {
	email := strings.TrimSpace(r.Email)
	if email == "" || !strings.Contains(email, "@") {
		return &ValidationError{Field: "email", Message: "valid email is required"}
	}
	if err := auth.ValidateNewPassword(r.Password); err != nil {
		return err
	}
	if strings.TrimSpace(r.DisplayNameJA) == "" {
		return &ValidationError{Field: "display_name_ja", Message: "display_name_ja is required"}
	}
	if strings.TrimSpace(r.DisplayNameEN) == "" {
		return &ValidationError{Field: "display_name_en", Message: "display_name_en is required"}
	}
	if strings.TrimSpace(r.DepartmentID) == "" {
		return &ValidationError{Field: "department_id", Message: "department_id is required"}
	}
	if !r.DepartmentTier.Valid() {
		return org.ErrInvalidTier
	}
	if r.Locale != "" && r.Locale != "ja" && r.Locale != "en" {
		return &ValidationError{Field: "locale", Message: "must be ja or en"}
	}
	return nil
}

func (h *orgRBACHandlers) createAdminUser(c *echo.Context) error {
	ctx := c.Request().Context()
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	var req createUserReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := req.Validate(); err != nil {
		return err
	}
	pwHash, err := auth.HashPassword(req.Password)
	if err != nil {
		return err
	}
	locale := req.Locale
	if locale == "" {
		locale = "ja"
	}
	created, err := h.org.CreateUser(ctx, CreateUserParams{
		Email:             strings.TrimSpace(req.Email),
		PasswordHash:      pwHash,
		DisplayNameJA:     strings.TrimSpace(req.DisplayNameJA),
		DisplayNameEN:     strings.TrimSpace(req.DisplayNameEN),
		DepartmentID:      strings.TrimSpace(req.DepartmentID),
		Tier:              req.DepartmentTier,
		ReportsToID:       req.ReportsToID,
		IsFinanceApprover: req.IsFinanceApprover,
		Locale:            locale,
		IsActive:          true,
		RoleIDs:           req.RoleIDs,
		ActorID:           p.UserID,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, created)
}

type updateUserReq struct {
	DisplayNameJA     string   `json:"display_name_ja"`
	DisplayNameEN     string   `json:"display_name_en"`
	DepartmentID      string   `json:"department_id"`
	DepartmentTier    org.Tier `json:"department_tier"`
	ReportsToID       *string  `json:"reports_to_id"`
	IsFinanceApprover *bool    `json:"is_finance_approver"`
	IsActive          *bool    `json:"is_active"`
}

func (r updateUserReq) Validate() error {
	if strings.TrimSpace(r.DisplayNameJA) == "" {
		return &ValidationError{Field: "display_name_ja", Message: "display_name_ja is required"}
	}
	if strings.TrimSpace(r.DisplayNameEN) == "" {
		return &ValidationError{Field: "display_name_en", Message: "display_name_en is required"}
	}
	if strings.TrimSpace(r.DepartmentID) == "" {
		return &ValidationError{Field: "department_id", Message: "department_id is required"}
	}
	if !r.DepartmentTier.Valid() {
		return org.ErrInvalidTier
	}
	if r.IsFinanceApprover == nil {
		return &ValidationError{Field: "is_finance_approver", Message: "is_finance_approver is required"}
	}
	if r.IsActive == nil {
		return &ValidationError{Field: "is_active", Message: "is_active is required"}
	}
	return nil
}

func (h *orgRBACHandlers) updateAdminUser(c *echo.Context) error {
	ctx := c.Request().Context()
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	var req updateUserReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := req.Validate(); err != nil {
		return err
	}
	updated, err := h.org.UpdateUser(ctx, UpdateUserParams{
		ID:                c.Param("userId"),
		DisplayNameJA:     strings.TrimSpace(req.DisplayNameJA),
		DisplayNameEN:     strings.TrimSpace(req.DisplayNameEN),
		DepartmentID:      strings.TrimSpace(req.DepartmentID),
		Tier:              req.DepartmentTier,
		ReportsToID:       req.ReportsToID,
		IsFinanceApprover: *req.IsFinanceApprover,
		IsActive:          *req.IsActive,
		ActorID:           p.UserID,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, updated)
}

func (h *orgRBACHandlers) deactivateAdminUser(c *echo.Context) error {
	ctx := c.Request().Context()
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	if _, err := h.org.DeactivateUser(ctx, c.Param("userId"), p.UserID); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

type replaceUserRolesReq struct {
	RoleIDs []string `json:"role_ids"`
}

func (r replaceUserRolesReq) Validate() error {
	if r.RoleIDs == nil {
		return &ValidationError{Field: "role_ids", Message: "role_ids array is required"}
	}
	return nil
}

func (h *orgRBACHandlers) replaceUserRoles(c *echo.Context) error {
	ctx := c.Request().Context()
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	var req replaceUserRolesReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := req.Validate(); err != nil {
		return err
	}
	userID := c.Param("userId")
	if _, err := h.org.ReplaceUserRoles(ctx, userID, req.RoleIDs, p.UserID); err != nil {
		return err
	}
	updated, err := h.org.GetAdminUser(ctx, userID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, updated)
}

func (h *orgRBACHandlers) revokeUserSessions(c *echo.Context) error {
	if h.auth == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "auth backend unavailable")
	}
	ctx := c.Request().Context()
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	revoked, err := h.auth.AdminRevokeUserSessions(ctx, c.Param("userId"), p.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]int{"revoked_count": revoked})
}

func (h *orgRBACHandlers) resetUserPasskeys(c *echo.Context) error {
	if h.auth == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "auth backend unavailable")
	}
	ctx := c.Request().Context()
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	deleted, err := h.auth.AdminResetUserPasskeys(ctx, c.Param("userId"), p.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]int{"revoked_count": deleted})
}

func (h *orgRBACHandlers) listPermissions(c *echo.Context) error {
	ctx := c.Request().Context()
	perms, err := h.org.ListPermissions(ctx)
	if err != nil {
		return err
	}
	if perms == nil {
		perms = []PermissionView{}
	}
	return c.JSON(http.StatusOK, map[string]any{"permissions": perms})
}

func (h *orgRBACHandlers) listRoles(c *echo.Context) error {
	ctx := c.Request().Context()
	roles, err := h.org.ListRoles(ctx)
	if err != nil {
		return err
	}
	if roles == nil {
		roles = []RoleView{}
	}
	return c.JSON(http.StatusOK, map[string]any{"roles": roles})
}

func (h *orgRBACHandlers) getRole(c *echo.Context) error {
	ctx := c.Request().Context()
	role, err := h.org.GetRole(ctx, c.Param("roleId"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, role)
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
		return &ValidationError{Field: "code", Message: "must be between 1 and 64 characters"}
	}
	if strings.TrimSpace(r.NameJA) == "" {
		return &ValidationError{Field: "name_ja", Message: "name_ja is required"}
	}
	if strings.TrimSpace(r.NameEN) == "" {
		return &ValidationError{Field: "name_en", Message: "name_en is required"}
	}
	if r.Permissions == nil {
		return &ValidationError{Field: "permissions", Message: "permissions array is required"}
	}
	return org.ValidatePermissions(r.Permissions)
}

func (h *orgRBACHandlers) createRole(c *echo.Context) error {
	ctx := c.Request().Context()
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
	created, err := h.org.CreateRole(ctx, CreateRoleParams{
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
	return c.JSON(http.StatusCreated, created)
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
		return &ValidationError{Field: "name_ja", Message: "name_ja is required"}
	}
	if strings.TrimSpace(r.NameEN) == "" {
		return &ValidationError{Field: "name_en", Message: "name_en is required"}
	}
	if r.DescriptionJA == nil {
		return &ValidationError{Field: "description_ja", Message: "description_ja is required"}
	}
	if r.DescriptionEN == nil {
		return &ValidationError{Field: "description_en", Message: "description_en is required"}
	}
	if r.Permissions == nil {
		return &ValidationError{Field: "permissions", Message: "permissions array is required"}
	}
	return org.ValidatePermissions(r.Permissions)
}

func (h *orgRBACHandlers) updateRole(c *echo.Context) error {
	ctx := c.Request().Context()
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
	updated, err := h.org.UpdateRole(ctx, UpdateRoleParams{
		ID:            c.Param("roleId"),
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
	return c.JSON(http.StatusOK, updated)
}

func (h *orgRBACHandlers) deleteRole(c *echo.Context) error {
	ctx := c.Request().Context()
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	if err := h.org.DeleteRole(ctx, c.Param("roleId"), p.UserID); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

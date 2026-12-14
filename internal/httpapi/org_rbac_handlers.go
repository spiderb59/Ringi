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

// UserProvisioner executes multi-step user creation (password hashing + persistence).
type UserProvisioner interface {
	ProvisionUser(ctx context.Context, in org.ProvisionUserInput) (org.AdminUser, error)
}

// UserRoleAssigner executes multi-step user role replacement and reload.
type UserRoleAssigner interface {
	AssignUserRoles(ctx context.Context, targetUserID string, roleIDs []string, actorID string) (org.AdminUser, error)
}

// ActiveDepartmentLister lists active departments for authenticated lookup pickers.
type ActiveDepartmentLister interface {
	ListActiveDepartments(ctx context.Context) ([]org.DepartmentSummary, error)
}

// AdminDepartmentReader loads administrative department summaries and details.
type AdminDepartmentReader interface {
	ListAdminDepartments(ctx context.Context) ([]org.AdminDepartment, error)
	GetAdminDepartment(ctx context.Context, departmentID string) (org.AdminDepartment, error)
}

// AdminDepartmentWriter executes single-call atomic department mutations.
type AdminDepartmentWriter interface {
	CreateDepartment(ctx context.Context, in org.CreateDepartmentInput) (org.AdminDepartment, error)
	UpdateDepartment(ctx context.Context, in org.UpdateDepartmentInput) (org.AdminDepartment, error)
	DeleteDepartment(ctx context.Context, departmentID, actorID string) error
}

// UserDirectoryLister lists active users for safe directory pickers.
type UserDirectoryLister interface {
	ListUserDirectory(ctx context.Context) ([]org.UserDirectoryItem, error)
}

// AdminUserReader loads filtered and single administrative user records.
type AdminUserReader interface {
	ListAdminUsers(ctx context.Context, filter org.UserFilter) ([]org.AdminUser, error)
	GetAdminUser(ctx context.Context, userID string) (org.AdminUser, error)
}

// AdminUserWriter executes single-call atomic user updates and deactivations.
type AdminUserWriter interface {
	UpdateUser(ctx context.Context, in org.UpdateUserInput) (org.AdminUser, error)
	DeactivateUser(ctx context.Context, targetUserID, actorID string) (int, error)
}

// PermissionLister lists the closed RBAC permission catalog.
type PermissionLister interface {
	ListPermissions(ctx context.Context) ([]org.PermissionItem, error)
}

// AdminRoleReader loads managed RBAC role lists and details.
type AdminRoleReader interface {
	ListRoles(ctx context.Context) ([]org.RoleDetail, error)
	GetRole(ctx context.Context, roleID string) (org.RoleDetail, error)
}

// AdminRoleWriter executes single-call atomic RBAC role mutations.
type AdminRoleWriter interface {
	CreateRole(ctx context.Context, in org.CreateRoleInput) (org.RoleDetail, error)
	UpdateRole(ctx context.Context, in org.UpdateRoleInput) (org.RoleDetail, error)
	DeleteRole(ctx context.Context, roleID, actorID string) error
}

// Wire response DTOs owned exclusively by httpapi (byte-identical to OpenAPI 3.1 contract).
type departmentSummaryResp struct {
	ID     string `json:"id"`
	Code   string `json:"code"`
	NameJA string `json:"name_ja"`
	NameEN string `json:"name_en"`
}

type userDirectoryResp struct {
	ID            string   `json:"id"`
	DisplayNameJA string   `json:"display_name_ja"`
	DisplayNameEN string   `json:"display_name_en"`
	DepartmentID  string   `json:"department_id"`
	Tier          org.Tier `json:"department_tier"`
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

type adminUserResp struct {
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

func toDepartmentSummaryResp(d org.DepartmentSummary) departmentSummaryResp {
	return departmentSummaryResp{
		ID:     d.ID,
		Code:   d.Code,
		NameJA: d.NameJA,
		NameEN: d.NameEN,
	}
}

func toUserDirectoryResp(u org.UserDirectoryItem) userDirectoryResp {
	return userDirectoryResp{
		ID:            u.ID,
		DisplayNameJA: u.DisplayNameJA,
		DisplayNameEN: u.DisplayNameEN,
		DepartmentID:  u.DepartmentID,
		Tier:          u.Tier,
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

func toAdminUserResp(u org.AdminUser) adminUserResp {
	roles := u.Roles
	if roles == nil {
		roles = []string{}
	}
	return adminUserResp{
		ID:                u.ID,
		Email:             u.Email,
		DisplayNameJA:     u.DisplayNameJA,
		DisplayNameEN:     u.DisplayNameEN,
		DepartmentID:      u.DepartmentID,
		Tier:              u.Tier,
		ReportsToID:       u.ReportsToID,
		IsFinanceApprover: u.IsFinanceApprover,
		Locale:            u.Locale,
		IsActive:          u.IsActive,
		Roles:             roles,
		PasskeyCount:      u.PasskeyCount,
		CreatedAt:         u.CreatedAt,
		UpdatedAt:         u.UpdatedAt,
	}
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

func registerOrgRBACRoutes(v1 *echo.Group, h *Handler, sessionGuard, csrfGuard echo.MiddlewareFunc) {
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

func (h *Handler) listAdminDepartments(c *echo.Context) error {
	if h.AdminDeptRead == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "departments unavailable")
	}
	depts, err := h.AdminDeptRead.ListAdminDepartments(c.Request().Context())
	if err != nil {
		return err
	}
	items := make([]adminDepartmentResp, 0, len(depts))
	for _, d := range depts {
		items = append(items, toAdminDepartmentResp(d))
	}
	return c.JSON(http.StatusOK, map[string]any{"departments": items})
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

func (h *Handler) listUserDirectory(c *echo.Context) error {
	if h.UserDirectory == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "user directory unavailable")
	}
	users, err := h.UserDirectory.ListUserDirectory(c.Request().Context())
	if err != nil {
		return err
	}
	items := make([]userDirectoryResp, 0, len(users))
	for _, u := range users {
		items = append(items, toUserDirectoryResp(u))
	}
	return c.JSON(http.StatusOK, map[string]any{"users": items})
}

func (h *Handler) listAdminUsers(c *echo.Context) error {
	if h.AdminUserRead == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "users unavailable")
	}
	var filter org.UserFilter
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

	users, err := h.AdminUserRead.ListAdminUsers(c.Request().Context(), filter)
	if err != nil {
		return err
	}
	items := make([]adminUserResp, 0, len(users))
	for _, u := range users {
		items = append(items, toAdminUserResp(u))
	}
	return c.JSON(http.StatusOK, map[string]any{"users": items})
}

func (h *Handler) getAdminUser(c *echo.Context) error {
	if h.AdminUserRead == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "users unavailable")
	}
	user, err := h.AdminUserRead.GetAdminUser(c.Request().Context(), c.Param("userId"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toAdminUserResp(user))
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

func (h *Handler) createAdminUser(c *echo.Context) error {
	if h.UserProvision == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "user provisioning unavailable")
	}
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
	created, err := h.UserProvision.ProvisionUser(c.Request().Context(), org.ProvisionUserInput{
		Email:             req.Email,
		Password:          req.Password,
		DisplayNameJA:     req.DisplayNameJA,
		DisplayNameEN:     req.DisplayNameEN,
		DepartmentID:      req.DepartmentID,
		Tier:              req.DepartmentTier,
		ReportsToID:       req.ReportsToID,
		IsFinanceApprover: req.IsFinanceApprover,
		Locale:            req.Locale,
		RoleIDs:           req.RoleIDs,
		ActorID:           p.UserID,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, toAdminUserResp(created))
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

func (h *Handler) updateAdminUser(c *echo.Context) error {
	if h.AdminUserWrite == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "users unavailable")
	}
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
	updated, err := h.AdminUserWrite.UpdateUser(c.Request().Context(), org.UpdateUserInput{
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
	return c.JSON(http.StatusOK, toAdminUserResp(updated))
}

func (h *Handler) deactivateAdminUser(c *echo.Context) error {
	if h.AdminUserWrite == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "users unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	if _, err := h.AdminUserWrite.DeactivateUser(c.Request().Context(), c.Param("userId"), p.UserID); err != nil {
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

func (h *Handler) replaceUserRoles(c *echo.Context) error {
	if h.UserRoles == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "user roles unavailable")
	}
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
	updated, err := h.UserRoles.AssignUserRoles(c.Request().Context(), c.Param("userId"), req.RoleIDs, p.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toAdminUserResp(updated))
}

func (h *Handler) revokeUserSessions(c *echo.Context) error {
	if h.UserSecurity == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "user security unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	revoked, err := h.UserSecurity.AdminRevokeUserSessions(c.Request().Context(), c.Param("userId"), p.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]int{"revoked_count": revoked})
}

func (h *Handler) resetUserPasskeys(c *echo.Context) error {
	if h.UserSecurity == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "user security unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	deleted, err := h.UserSecurity.AdminResetUserPasskeys(c.Request().Context(), c.Param("userId"), p.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]int{"revoked_count": deleted})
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

func (h *Handler) listRoles(c *echo.Context) error {
	if h.AdminRoleRead == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "roles unavailable")
	}
	roles, err := h.AdminRoleRead.ListRoles(c.Request().Context())
	if err != nil {
		return err
	}
	items := make([]roleResp, 0, len(roles))
	for _, r := range roles {
		items = append(items, toRoleResp(r))
	}
	return c.JSON(http.StatusOK, map[string]any{"roles": items})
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
	updated, err := h.AdminRoleWrite.UpdateRole(c.Request().Context(), org.UpdateRoleInput{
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
	if err := h.AdminRoleWrite.DeleteRole(c.Request().Context(), c.Param("roleId"), p.UserID); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

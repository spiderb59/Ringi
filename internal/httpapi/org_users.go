package httpapi

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/locale"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/reason"
)

// UserProvisioner executes multi-step user creation (password hashing + persistence).
type UserProvisioner interface {
	ProvisionUser(ctx context.Context, in org.ProvisionUserInput) (org.AdminUser, error)
}

// UserRoleAssigner executes multi-step user role replacement and reload.
type UserRoleAssigner interface {
	AssignUserRoles(ctx context.Context, targetUserID string, roleIDs []string, actorID string) (org.AdminUser, error)
}

// AdminAuthorizer enforces actor-vs-target permission subset checks and records admin.action_denied on reject.
type AdminAuthorizer interface {
	AuthorizeTargetUser(ctx context.Context, actorID string, actorPerms []org.Permission, targetUserID, action string) error
	AuthorizeRoleAssignment(ctx context.Context, actorID string, actorPerms []org.Permission, targetUserID string, roleIDs []string, action string) error
	AuthorizeRolePermissions(ctx context.Context, actorID string, actorPerms []org.Permission, roleID string, perms []org.Permission, action string) error
}

// UserDirectoryLister lists active users for safe directory pickers.
type UserDirectoryLister interface {
	ListUserDirectory(ctx context.Context, page org.ListParams) ([]org.UserDirectoryItem, int, error)
}

// AdminUserReader loads filtered and single administrative user records.
type AdminUserReader interface {
	ListAdminUsersPage(ctx context.Context, filter org.UserFilter, params org.ListParams) ([]org.AdminUser, int, error)
	GetAdminUser(ctx context.Context, userID string) (org.AdminUser, error)
}

// AdminUserWriter executes single-call atomic user updates and deactivations.
type AdminUserWriter interface {
	UpdateUser(ctx context.Context, in org.UpdateUserInput) (org.AdminUser, error)
	DeactivateUser(ctx context.Context, targetUserID, actorID string) (int, error)
}

// AdminUserSecurityStore revokes all sessions or resets all passkeys for a target user.
type AdminUserSecurityStore interface {
	AdminRevokeUserSessions(ctx context.Context, targetUserID, actorID string) (int, error)
	AdminResetUserPasskeys(ctx context.Context, targetUserID, actorID string) (int, error)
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
	Manageable        bool      `json:"manageable"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func toAdminUserResp(u org.AdminUser, actorPerms []org.Permission) adminUserResp {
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
		Manageable:        org.IsPrivilegedPermissionSubset(u.Permissions, actorPerms),
		CreatedAt:         u.CreatedAt,
		UpdatedAt:         u.UpdatedAt,
	}
}

func (h *Handler) listUserDirectory(c *echo.Context) error {
	if h.UserDirectory == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "user directory unavailable")
	}
	params, err := org.ParseListParams(
		c.QueryParam("limit"),
		c.QueryParam("offset"),
		c.QueryParam("search"),
		"",
		nil,
		"",
	)
	if err != nil {
		return err
	}
	users, total, err := h.UserDirectory.ListUserDirectory(c.Request().Context(), params)
	if err != nil {
		return err
	}
	items := make([]userDirectoryResp, 0, len(users))
	for _, u := range users {
		items = append(items, toUserDirectoryResp(u))
	}
	return c.JSON(http.StatusOK, map[string]any{
		"users":  items,
		"total":  total,
		"limit":  params.Limit,
		"offset": params.Offset,
	})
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
			return &ValidationError{Field: "department_tier", Reason: reason.InvalidTier, Message: "invalid department_tier"}
		}
		filter.Tier = &tier
	}
	if rawRole := strings.TrimSpace(c.QueryParam("role")); rawRole != "" {
		filter.RoleCode = &rawRole
	}
	if rawActive := strings.TrimSpace(c.QueryParam("is_active")); rawActive != "" {
		b, err := strconv.ParseBool(rawActive)
		if err != nil {
			return &ValidationError{Field: "is_active", Reason: reason.InvalidChoice, Message: "must be true or false"}
		}
		filter.IsActive = &b
	}

	params, err := org.ParseListParams(
		c.QueryParam("limit"),
		c.QueryParam("offset"),
		c.QueryParam("search"),
		c.QueryParam("sort"),
		[]string{"email", "-email", "name", "-name"},
		"email",
	)
	if err != nil {
		return err
	}

	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	users, total, err := h.AdminUserRead.ListAdminUsersPage(c.Request().Context(), filter, params)
	if err != nil {
		return err
	}
	items := make([]adminUserResp, 0, len(users))
	for _, u := range users {
		items = append(items, toAdminUserResp(u, p.Permissions))
	}
	return c.JSON(http.StatusOK, map[string]any{
		"users":  items,
		"total":  total,
		"limit":  params.Limit,
		"offset": params.Offset,
	})
}

func (h *Handler) getAdminUser(c *echo.Context) error {
	if h.AdminUserRead == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "users unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	user, err := h.AdminUserRead.GetAdminUser(c.Request().Context(), c.Param("userId"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toAdminUserResp(user, p.Permissions))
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
		return &ValidationError{Field: "email", Reason: reason.InvalidFormat, Message: "valid email is required"}
	}
	if err := auth.ValidateNewPassword(r.Password); err != nil {
		return err
	}
	if strings.TrimSpace(r.DisplayNameJA) == "" {
		return &ValidationError{Field: "display_name_ja", Reason: reason.Required, Message: "display_name_ja is required"}
	}
	if strings.TrimSpace(r.DisplayNameEN) == "" {
		return &ValidationError{Field: "display_name_en", Reason: reason.Required, Message: "display_name_en is required"}
	}
	if strings.TrimSpace(r.DepartmentID) == "" {
		return &ValidationError{Field: "department_id", Reason: reason.Required, Message: "department_id is required"}
	}
	if !r.DepartmentTier.Valid() {
		return org.ErrInvalidTier
	}
	if r.Locale != "" {
		if _, err := locale.Parse(r.Locale); err != nil {
			return &ValidationError{Field: "locale", Reason: reason.InvalidChoice, Message: locale.ValidationMessage()}
		}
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
	if h.AdminAuth != nil {
		if err := h.AdminAuth.AuthorizeRoleAssignment(c.Request().Context(), p.UserID, p.Permissions, "", req.RoleIDs, "user.create"); err != nil {
			return err
		}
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
	return c.JSON(http.StatusCreated, toAdminUserResp(created, p.Permissions))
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
		return &ValidationError{Field: "display_name_ja", Reason: reason.Required, Message: "display_name_ja is required"}
	}
	if strings.TrimSpace(r.DisplayNameEN) == "" {
		return &ValidationError{Field: "display_name_en", Reason: reason.Required, Message: "display_name_en is required"}
	}
	if strings.TrimSpace(r.DepartmentID) == "" {
		return &ValidationError{Field: "department_id", Reason: reason.Required, Message: "department_id is required"}
	}
	if !r.DepartmentTier.Valid() {
		return org.ErrInvalidTier
	}
	if r.IsFinanceApprover == nil {
		return &ValidationError{Field: "is_finance_approver", Reason: reason.Required, Message: "is_finance_approver is required"}
	}
	if r.IsActive == nil {
		return &ValidationError{Field: "is_active", Reason: reason.Required, Message: "is_active is required"}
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
	targetID := c.Param("userId")
	if h.AdminAuth != nil {
		if err := h.AdminAuth.AuthorizeTargetUser(c.Request().Context(), p.UserID, p.Permissions, targetID, "user.update"); err != nil {
			return err
		}
	}
	updated, err := h.AdminUserWrite.UpdateUser(c.Request().Context(), org.UpdateUserInput{
		ID:                targetID,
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
	return c.JSON(http.StatusOK, toAdminUserResp(updated, p.Permissions))
}

func (h *Handler) deactivateAdminUser(c *echo.Context) error {
	if h.AdminUserWrite == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "users unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	targetID := c.Param("userId")
	if h.AdminAuth != nil {
		if err := h.AdminAuth.AuthorizeTargetUser(c.Request().Context(), p.UserID, p.Permissions, targetID, "user.deactivate"); err != nil {
			return err
		}
	}
	if _, err := h.AdminUserWrite.DeactivateUser(c.Request().Context(), targetID, p.UserID); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

type replaceUserRolesReq struct {
	RoleIDs []string `json:"role_ids"`
}

func (r replaceUserRolesReq) Validate() error {
	if r.RoleIDs == nil {
		return &ValidationError{Field: "role_ids", Reason: reason.Required, Message: "role_ids array is required"}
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
	targetID := c.Param("userId")
	if h.AdminAuth != nil {
		if err := h.AdminAuth.AuthorizeTargetUser(c.Request().Context(), p.UserID, p.Permissions, targetID, "user.assign_roles"); err != nil {
			return err
		}
		if err := h.AdminAuth.AuthorizeRoleAssignment(c.Request().Context(), p.UserID, p.Permissions, targetID, req.RoleIDs, "user.assign_roles"); err != nil {
			return err
		}
	}
	updated, err := h.UserRoles.AssignUserRoles(c.Request().Context(), targetID, req.RoleIDs, p.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, toAdminUserResp(updated, p.Permissions))
}

func (h *Handler) revokeUserSessions(c *echo.Context) error {
	if h.UserSecurity == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "user security unavailable")
	}
	p, err := mustPrincipal(c)
	if err != nil {
		return err
	}
	targetID := c.Param("userId")
	if h.AdminAuth != nil {
		if err := h.AdminAuth.AuthorizeTargetUser(c.Request().Context(), p.UserID, p.Permissions, targetID, "user.revoke_sessions"); err != nil {
			return err
		}
	}
	revoked, err := h.UserSecurity.AdminRevokeUserSessions(c.Request().Context(), targetID, p.UserID)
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
	targetID := c.Param("userId")
	if h.AdminAuth != nil {
		if err := h.AdminAuth.AuthorizeTargetUser(c.Request().Context(), p.UserID, p.Permissions, targetID, "user.reset_passkeys"); err != nil {
			return err
		}
	}
	deleted, err := h.UserSecurity.AdminResetUserPasskeys(c.Request().Context(), targetID, p.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]int{"revoked_count": deleted})
}

package httpapi

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/org"
)

func (h *Handler) hasAuthRoutes() bool {
	return h.Login != nil ||
		h.OTP != nil ||
		h.PasskeyLogin != nil ||
		h.PasskeyReg != nil ||
		h.Account != nil ||
		h.Sessions != nil ||
		h.Preferences != nil ||
		h.PasskeyList != nil ||
		h.PasskeyManage != nil
}

func (h *Handler) hasOrgRoutes() bool {
	return h.UserProvision != nil ||
		h.UserRoles != nil ||
		h.ActiveDepts != nil ||
		h.AdminDeptRead != nil ||
		h.AdminDeptWrite != nil ||
		h.UserDirectory != nil ||
		h.AdminUserRead != nil ||
		h.AdminUserWrite != nil ||
		h.Permissions != nil ||
		h.AdminRoleRead != nil ||
		h.AdminRoleWrite != nil ||
		h.TierLabels != nil ||
		h.UserSecurity != nil
}

func registerAuthRoutes(v1 *echo.Group, h *Handler, sessionGuard, csrfGuard echo.MiddlewareFunc, rl *RateLimiter) {
	authLimit := rl.Middleware(RateLimitTierAuth)
	mutLimit := rl.Middleware(RateLimitTierMutation)
	readLimit := rl.Middleware(RateLimitTierRead)

	// Pre-auth endpoints (public or preAuthCookie — no full session yet).
	rl.recordRouteTier(http.MethodPost, "/api/v1/auth/login", RateLimitTierAuth)
	v1.POST("/auth/login", h.login, authLimit)
	rl.recordRouteTier(http.MethodPost, "/api/v1/auth/2fa/email/verify", RateLimitTierAuth)
	v1.POST("/auth/2fa/email/verify", h.verifyEmailOTP, authLimit)
	rl.recordRouteTier(http.MethodPost, "/api/v1/auth/2fa/email/resend", RateLimitTierAuth)
	v1.POST("/auth/2fa/email/resend", h.resendEmailOTP, authLimit)
	rl.recordRouteTier(http.MethodPost, "/api/v1/auth/2fa/passkey/begin", RateLimitTierAuth)
	v1.POST("/auth/2fa/passkey/begin", h.beginPasskeyLogin, authLimit)
	rl.recordRouteTier(http.MethodPost, "/api/v1/auth/2fa/passkey/finish", RateLimitTierAuth)
	v1.POST("/auth/2fa/passkey/finish", h.finishPasskeyLogin, authLimit)

	// Authenticated session endpoints.
	authed := v1.Group("/auth", sessionGuard, csrfGuard)
	rl.recordRouteTier(http.MethodDelete, "/api/v1/auth/session", RateLimitTierMutation)
	authed.DELETE("/session", h.logout, mutLimit)
	rl.recordRouteTier(http.MethodGet, "/api/v1/auth/me", RateLimitTierRead)
	authed.GET("/me", h.getMe, readLimit)
	rl.recordRouteTier(http.MethodPut, "/api/v1/auth/me/preferences", RateLimitTierMutation)
	authed.PUT("/me/preferences", h.updatePreferences, mutLimit)
	rl.recordRouteTier(http.MethodPut, "/api/v1/auth/me/password", RateLimitTierAuth)
	authed.PUT("/me/password", h.updatePassword, authLimit)

	// Self-service Passkeys (§2.2).
	rl.recordRouteTier(http.MethodGet, "/api/v1/auth/me/passkeys", RateLimitTierRead)
	authed.GET("/me/passkeys", h.listMyPasskeys, readLimit)
	rl.recordRouteTier(http.MethodPost, "/api/v1/auth/me/passkeys/begin", RateLimitTierMutation)
	authed.POST("/me/passkeys/begin", h.beginPasskeyRegistration, mutLimit)
	rl.recordRouteTier(http.MethodPost, "/api/v1/auth/me/passkeys/finish", RateLimitTierMutation)
	authed.POST("/me/passkeys/finish", h.finishPasskeyRegistration, mutLimit)
	rl.recordRouteTier(http.MethodPut, "/api/v1/auth/me/passkeys/:passkeyId", RateLimitTierMutation)
	authed.PUT("/me/passkeys/:passkeyId", h.updateMyPasskeyLabel, mutLimit)
	rl.recordRouteTier(http.MethodDelete, "/api/v1/auth/me/passkeys/:passkeyId", RateLimitTierMutation)
	authed.DELETE("/me/passkeys/:passkeyId", h.deleteMyPasskey, mutLimit)
}

func registerOrgRBACRoutes(v1 *echo.Group, h *Handler, sessionGuard, csrfGuard echo.MiddlewareFunc, rl *RateLimiter) {
	mutLimit := rl.Middleware(RateLimitTierMutation)
	readLimit := rl.Middleware(RateLimitTierRead)

	// Authenticated non-admin lookup routes (§2.3, §2.4).
	rl.recordRouteTier(http.MethodGet, "/api/v1/departments", RateLimitTierRead)
	v1.GET("/departments", h.listActiveDepartments, sessionGuard, readLimit)
	rl.recordRouteTier(http.MethodGet, "/api/v1/users/directory", RateLimitTierRead)
	v1.GET("/users/directory", h.listUserDirectory, sessionGuard, readLimit)
	rl.recordRouteTier(http.MethodGet, "/api/v1/tier-labels", RateLimitTierRead)
	v1.GET("/tier-labels", h.getTierLabels, sessionGuard, readLimit)

	// Admin Departments (§2.3 — departments:manage).
	deptAdmin := v1.Group("/admin/departments", sessionGuard, csrfGuard, requirePermissionMiddleware(org.PermDepartmentsManage))
	rl.recordRouteTier(http.MethodGet, "/api/v1/admin/departments", RateLimitTierRead)
	deptAdmin.GET("", h.listAdminDepartments, readLimit)
	rl.recordRouteTier(http.MethodPost, "/api/v1/admin/departments", RateLimitTierMutation)
	deptAdmin.POST("", h.createDepartment, mutLimit)
	rl.recordRouteTier(http.MethodGet, "/api/v1/admin/departments/:departmentId", RateLimitTierRead)
	deptAdmin.GET("/:departmentId", h.getAdminDepartment, readLimit)
	rl.recordRouteTier(http.MethodPut, "/api/v1/admin/departments/:departmentId", RateLimitTierMutation)
	deptAdmin.PUT("/:departmentId", h.updateDepartment, mutLimit)
	rl.recordRouteTier(http.MethodDelete, "/api/v1/admin/departments/:departmentId", RateLimitTierMutation)
	deptAdmin.DELETE("/:departmentId", h.deleteDepartment, mutLimit)

	// Admin Tier Label Overrides (§2.3 — departments:manage).
	tierLabels := v1.Group("/admin/tier-labels", sessionGuard, csrfGuard, requirePermissionMiddleware(org.PermDepartmentsManage))
	rl.recordRouteTier(http.MethodPut, "/api/v1/admin/tier-labels", RateLimitTierMutation)
	tierLabels.PUT("", h.updateTierLabels, mutLimit)

	// Admin Users (§2.4 — users:manage, rbac:manage, users:manage_2fa).
	usersManage := requirePermissionMiddleware(org.PermUsersManage)
	rbacManage := requirePermissionMiddleware(org.PermRBACManage)
	usersManage2FA := requirePermissionMiddleware(org.PermUsersManage2FA)

	adminUsers := v1.Group("/admin/users", sessionGuard, csrfGuard)
	rl.recordRouteTier(http.MethodGet, "/api/v1/admin/users", RateLimitTierRead)
	adminUsers.GET("", h.listAdminUsers, usersManage, readLimit)
	rl.recordRouteTier(http.MethodPost, "/api/v1/admin/users", RateLimitTierMutation)
	adminUsers.POST("", h.createAdminUser, usersManage, mutLimit)
	rl.recordRouteTier(http.MethodGet, "/api/v1/admin/users/:userId", RateLimitTierRead)
	adminUsers.GET("/:userId", h.getAdminUser, usersManage, readLimit)
	rl.recordRouteTier(http.MethodPut, "/api/v1/admin/users/:userId", RateLimitTierMutation)
	adminUsers.PUT("/:userId", h.updateAdminUser, usersManage, mutLimit)
	rl.recordRouteTier(http.MethodDelete, "/api/v1/admin/users/:userId", RateLimitTierMutation)
	adminUsers.DELETE("/:userId", h.deactivateAdminUser, usersManage, mutLimit)
	rl.recordRouteTier(http.MethodPut, "/api/v1/admin/users/:userId/roles", RateLimitTierMutation)
	adminUsers.PUT("/:userId/roles", h.replaceUserRoles, rbacManage, mutLimit)
	rl.recordRouteTier(http.MethodDelete, "/api/v1/admin/users/:userId/sessions", RateLimitTierMutation)
	adminUsers.DELETE("/:userId/sessions", h.revokeUserSessions, usersManage, mutLimit)
	rl.recordRouteTier(http.MethodDelete, "/api/v1/admin/users/:userId/passkeys", RateLimitTierMutation)
	adminUsers.DELETE("/:userId/passkeys", h.resetUserPasskeys, usersManage2FA, mutLimit)

	// Managed RBAC Roles & Permissions (§2.5 — rbac:manage).
	rbacGroup := v1.Group("/admin/rbac", sessionGuard, csrfGuard, rbacManage)
	rl.recordRouteTier(http.MethodGet, "/api/v1/admin/rbac/permissions", RateLimitTierRead)
	rbacGroup.GET("/permissions", h.listPermissions, readLimit)
	rl.recordRouteTier(http.MethodGet, "/api/v1/admin/rbac/roles", RateLimitTierRead)
	rbacGroup.GET("/roles", h.listRoles, readLimit)
	rl.recordRouteTier(http.MethodPost, "/api/v1/admin/rbac/roles", RateLimitTierMutation)
	rbacGroup.POST("/roles", h.createRole, mutLimit)
	rl.recordRouteTier(http.MethodGet, "/api/v1/admin/rbac/roles/:roleId", RateLimitTierRead)
	rbacGroup.GET("/roles/:roleId", h.getRole, readLimit)
	rl.recordRouteTier(http.MethodPut, "/api/v1/admin/rbac/roles/:roleId", RateLimitTierMutation)
	rbacGroup.PUT("/roles/:roleId", h.updateRole, mutLimit)
	rl.recordRouteTier(http.MethodDelete, "/api/v1/admin/rbac/roles/:roleId", RateLimitTierMutation)
	rbacGroup.DELETE("/roles/:roleId", h.deleteRole, mutLimit)
}

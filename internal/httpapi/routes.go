package httpapi

import (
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
	v1.POST("/auth/login", h.login, authLimit)
	v1.POST("/auth/2fa/email/verify", h.verifyEmailOTP, authLimit)
	v1.POST("/auth/2fa/email/resend", h.resendEmailOTP, authLimit)
	v1.POST("/auth/2fa/passkey/begin", h.beginPasskeyLogin, authLimit)
	v1.POST("/auth/2fa/passkey/finish", h.finishPasskeyLogin, authLimit)

	// Authenticated session endpoints.
	authed := v1.Group("/auth", sessionGuard, csrfGuard)
	authed.DELETE("/session", h.logout, mutLimit)
	authed.GET("/me", h.getMe, readLimit)
	authed.PUT("/me/preferences", h.updatePreferences, mutLimit)
	authed.PUT("/me/password", h.updatePassword, authLimit)

	// Self-service Passkeys (§2.2).
	authed.GET("/me/passkeys", h.listMyPasskeys, readLimit)
	authed.POST("/me/passkeys/begin", h.beginPasskeyRegistration, mutLimit)
	authed.POST("/me/passkeys/finish", h.finishPasskeyRegistration, mutLimit)
	authed.PUT("/me/passkeys/:passkeyId", h.updateMyPasskeyLabel, mutLimit)
	authed.DELETE("/me/passkeys/:passkeyId", h.deleteMyPasskey, mutLimit)
}

func registerOrgRBACRoutes(v1 *echo.Group, h *Handler, sessionGuard, csrfGuard echo.MiddlewareFunc, rl *RateLimiter) {
	mutLimit := rl.Middleware(RateLimitTierMutation)
	readLimit := rl.Middleware(RateLimitTierRead)

	// Authenticated non-admin lookup routes (§2.3, §2.4).
	v1.GET("/departments", h.listActiveDepartments, sessionGuard, readLimit)
	v1.GET("/users/directory", h.listUserDirectory, sessionGuard, readLimit)
	v1.GET("/tier-labels", h.getTierLabels, sessionGuard, readLimit)

	// Admin Departments (§2.3 — departments:manage).
	deptAdmin := v1.Group("/admin/departments", sessionGuard, csrfGuard, requirePermissionMiddleware(org.PermDepartmentsManage))
	deptAdmin.GET("", h.listAdminDepartments, readLimit)
	deptAdmin.POST("", h.createDepartment, mutLimit)
	deptAdmin.GET("/:departmentId", h.getAdminDepartment, readLimit)
	deptAdmin.PUT("/:departmentId", h.updateDepartment, mutLimit)
	deptAdmin.DELETE("/:departmentId", h.deleteDepartment, mutLimit)

	// Admin Tier Label Overrides (§2.3 — departments:manage).
	tierLabels := v1.Group("/admin/tier-labels", sessionGuard, csrfGuard, requirePermissionMiddleware(org.PermDepartmentsManage))
	tierLabels.PUT("", h.updateTierLabels, mutLimit)

	// Admin Users (§2.4 — users:manage, rbac:manage, users:manage_2fa).
	usersManage := requirePermissionMiddleware(org.PermUsersManage)
	rbacManage := requirePermissionMiddleware(org.PermRBACManage)
	usersManage2FA := requirePermissionMiddleware(org.PermUsersManage2FA)

	adminUsers := v1.Group("/admin/users", sessionGuard, csrfGuard)
	adminUsers.GET("", h.listAdminUsers, usersManage, readLimit)
	adminUsers.POST("", h.createAdminUser, usersManage, mutLimit)
	adminUsers.GET("/:userId", h.getAdminUser, usersManage, readLimit)
	adminUsers.PUT("/:userId", h.updateAdminUser, usersManage, mutLimit)
	adminUsers.DELETE("/:userId", h.deactivateAdminUser, usersManage, mutLimit)
	adminUsers.PUT("/:userId/roles", h.replaceUserRoles, rbacManage, mutLimit)
	adminUsers.DELETE("/:userId/sessions", h.revokeUserSessions, usersManage, mutLimit)
	adminUsers.DELETE("/:userId/passkeys", h.resetUserPasskeys, usersManage2FA, mutLimit)

	// Managed RBAC Roles & Permissions (§2.5 — rbac:manage).
	rbacGroup := v1.Group("/admin/rbac", sessionGuard, csrfGuard, rbacManage)
	rbacGroup.GET("/permissions", h.listPermissions, readLimit)
	rbacGroup.GET("/roles", h.listRoles, readLimit)
	rbacGroup.POST("/roles", h.createRole, mutLimit)
	rbacGroup.GET("/roles/:roleId", h.getRole, readLimit)
	rbacGroup.PUT("/roles/:roleId", h.updateRole, mutLimit)
	rbacGroup.DELETE("/roles/:roleId", h.deleteRole, mutLimit)
}

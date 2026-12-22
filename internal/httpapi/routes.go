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

func registerAuthRoutes(v1 *echo.Group, h *Handler, sessionGuard, csrfGuard echo.MiddlewareFunc) {
	// Pre-auth endpoints (public or preAuthCookie — no full session yet).
	v1.POST("/auth/login", h.login)
	v1.POST("/auth/2fa/email/verify", h.verifyEmailOTP)
	v1.POST("/auth/2fa/email/resend", h.resendEmailOTP)
	v1.POST("/auth/2fa/passkey/begin", h.beginPasskeyLogin)
	v1.POST("/auth/2fa/passkey/finish", h.finishPasskeyLogin)

	// Authenticated session endpoints.
	authed := v1.Group("/auth", sessionGuard, csrfGuard)
	authed.DELETE("/session", h.logout)
	authed.GET("/me", h.getMe)
	authed.PUT("/me/preferences", h.updatePreferences)
	authed.PUT("/me/password", h.updatePassword)

	// Self-service Passkeys (§2.2).
	authed.GET("/me/passkeys", h.listMyPasskeys)
	authed.POST("/me/passkeys/begin", h.beginPasskeyRegistration)
	authed.POST("/me/passkeys/finish", h.finishPasskeyRegistration)
	authed.PUT("/me/passkeys/:passkeyId", h.updateMyPasskeyLabel)
	authed.DELETE("/me/passkeys/:passkeyId", h.deleteMyPasskey)
}

func registerOrgRBACRoutes(v1 *echo.Group, h *Handler, sessionGuard, csrfGuard echo.MiddlewareFunc) {
	// Authenticated non-admin lookup routes (§2.3, §2.4).
	v1.GET("/departments", h.listActiveDepartments, sessionGuard)
	v1.GET("/users/directory", h.listUserDirectory, sessionGuard)
	v1.GET("/tier-labels", h.getTierLabels, sessionGuard)

	// Admin Departments (§2.3 — departments:manage).
	deptAdmin := v1.Group("/admin/departments", sessionGuard, csrfGuard, requirePermissionMiddleware(org.PermDepartmentsManage))
	deptAdmin.GET("", h.listAdminDepartments)
	deptAdmin.POST("", h.createDepartment)
	deptAdmin.GET("/:departmentId", h.getAdminDepartment)
	deptAdmin.PUT("/:departmentId", h.updateDepartment)
	deptAdmin.DELETE("/:departmentId", h.deleteDepartment)

	// Admin Tier Label Overrides (§2.3 — departments:manage).
	tierLabels := v1.Group("/admin/tier-labels", sessionGuard, csrfGuard, requirePermissionMiddleware(org.PermDepartmentsManage))
	tierLabels.PUT("", h.updateTierLabels)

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

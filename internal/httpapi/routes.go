package httpapi

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/catalog"
	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/workflow"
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
		h.AdminAuth != nil ||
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

func (h *Handler) hasCatalogRoutes() bool {
	return h.Catalog != nil
}

func (h *Handler) hasWorkflowRoutes() bool {
	return h.Workflow != nil
}

func (h *Handler) hasNotifyRoutes() bool {
	return h.Notify != nil
}

func (h *Handler) hasOpsAuditRoutes() bool {
	return h.OpsAudit != nil
}

func registerAuthRoutes(v1 *echo.Group, h *Handler, sessionGuard, csrfGuard echo.MiddlewareFunc, rl *RateLimiter) {
	// Pre-auth endpoints (public or preAuthCookie — no full session yet).
	rl.route(v1, "/api/v1", http.MethodPost, "/auth/login", RateLimitTierAuth, h.login)
	rl.route(v1, "/api/v1", http.MethodPost, "/auth/2fa/email/verify", RateLimitTierAuth, h.verifyEmailOTP)
	rl.route(v1, "/api/v1", http.MethodPost, "/auth/2fa/email/resend", RateLimitTierAuth, h.resendEmailOTP)
	rl.route(v1, "/api/v1", http.MethodPost, "/auth/2fa/passkey/begin", RateLimitTierAuth, h.beginPasskeyLogin)
	rl.route(v1, "/api/v1", http.MethodPost, "/auth/2fa/passkey/finish", RateLimitTierAuth, h.finishPasskeyLogin)

	// Authenticated session endpoints.
	authed := v1.Group("/auth", sessionGuard, csrfGuard)
	rl.route(authed, "/api/v1/auth", http.MethodDelete, "/session", RateLimitTierMutation, h.logout)
	rl.route(authed, "/api/v1/auth", http.MethodGet, "/me", RateLimitTierRead, h.getMe)
	rl.route(authed, "/api/v1/auth", http.MethodPut, "/me/preferences", RateLimitTierMutation, h.updatePreferences)
	rl.route(authed, "/api/v1/auth", http.MethodPut, "/me/password", RateLimitTierAuth, h.updatePassword)

	// Self-service Passkeys (§2.2).
	rl.route(authed, "/api/v1/auth", http.MethodGet, "/me/passkeys", RateLimitTierRead, h.listMyPasskeys)
	rl.route(authed, "/api/v1/auth", http.MethodPost, "/me/passkeys/begin", RateLimitTierMutation, h.beginPasskeyRegistration)
	rl.route(authed, "/api/v1/auth", http.MethodPost, "/me/passkeys/finish", RateLimitTierMutation, h.finishPasskeyRegistration)
	rl.route(authed, "/api/v1/auth", http.MethodPut, "/me/passkeys/:passkeyId", RateLimitTierMutation, h.updateMyPasskeyLabel)
	rl.route(authed, "/api/v1/auth", http.MethodDelete, "/me/passkeys/:passkeyId", RateLimitTierMutation, h.deleteMyPasskey)
}

func registerOrgRBACRoutes(v1 *echo.Group, h *Handler, sessionGuard, csrfGuard echo.MiddlewareFunc, rl *RateLimiter) {
	// Authenticated non-admin lookup routes (§2.3, §2.4).
	rl.route(v1, "/api/v1", http.MethodGet, "/departments", RateLimitTierRead, h.listActiveDepartments, sessionGuard)
	rl.route(v1, "/api/v1", http.MethodGet, "/users/directory", RateLimitTierRead, h.listUserDirectory, sessionGuard)
	rl.route(v1, "/api/v1", http.MethodGet, "/tier-labels", RateLimitTierRead, h.getTierLabels, sessionGuard)

	// Admin Departments (§2.3 — departments:manage).
	deptAdmin := v1.Group("/admin/departments", sessionGuard, csrfGuard, requirePermissionMiddleware(org.PermDepartmentsManage))
	rl.route(deptAdmin, "/api/v1/admin/departments", http.MethodGet, "", RateLimitTierRead, h.listAdminDepartments)
	rl.route(deptAdmin, "/api/v1/admin/departments", http.MethodPost, "", RateLimitTierMutation, h.createDepartment)
	rl.route(deptAdmin, "/api/v1/admin/departments", http.MethodGet, "/:departmentId", RateLimitTierRead, h.getAdminDepartment)
	rl.route(deptAdmin, "/api/v1/admin/departments", http.MethodPut, "/:departmentId", RateLimitTierMutation, h.updateDepartment)
	rl.route(deptAdmin, "/api/v1/admin/departments", http.MethodDelete, "/:departmentId", RateLimitTierMutation, h.deleteDepartment)

	// Admin Tier Label Overrides (§2.3 — departments:manage).
	tierLabels := v1.Group("/admin/tier-labels", sessionGuard, csrfGuard, requirePermissionMiddleware(org.PermDepartmentsManage))
	rl.route(tierLabels, "/api/v1/admin/tier-labels", http.MethodPut, "", RateLimitTierMutation, h.updateTierLabels)

	// Admin Users (§2.4 — users:manage, rbac:manage, users:manage_2fa).
	usersManage := requirePermissionMiddleware(org.PermUsersManage)
	rbacManage := requirePermissionMiddleware(org.PermRBACManage)
	usersManage2FA := requirePermissionMiddleware(org.PermUsersManage2FA)

	adminUsers := v1.Group("/admin/users", sessionGuard, csrfGuard)
	rl.route(adminUsers, "/api/v1/admin/users", http.MethodGet, "", RateLimitTierRead, h.listAdminUsers, usersManage)
	rl.route(adminUsers, "/api/v1/admin/users", http.MethodPost, "", RateLimitTierMutation, h.createAdminUser, usersManage)
	rl.route(adminUsers, "/api/v1/admin/users", http.MethodGet, "/:userId", RateLimitTierRead, h.getAdminUser, usersManage)
	rl.route(adminUsers, "/api/v1/admin/users", http.MethodPut, "/:userId", RateLimitTierMutation, h.updateAdminUser, usersManage)
	rl.route(adminUsers, "/api/v1/admin/users", http.MethodDelete, "/:userId", RateLimitTierMutation, h.deactivateAdminUser, usersManage)
	rl.route(adminUsers, "/api/v1/admin/users", http.MethodPut, "/:userId/roles", RateLimitTierMutation, h.replaceUserRoles, rbacManage)
	rl.route(adminUsers, "/api/v1/admin/users", http.MethodDelete, "/:userId/sessions", RateLimitTierMutation, h.revokeUserSessions, usersManage)
	rl.route(adminUsers, "/api/v1/admin/users", http.MethodDelete, "/:userId/passkeys", RateLimitTierMutation, h.resetUserPasskeys, usersManage2FA)

	// Managed RBAC Roles & Permissions (§2.5 — rbac:manage).
	rbacGroup := v1.Group("/admin/rbac", sessionGuard, csrfGuard, rbacManage)
	rl.route(rbacGroup, "/api/v1/admin/rbac", http.MethodGet, "/permissions", RateLimitTierRead, h.listPermissions)
	rl.route(rbacGroup, "/api/v1/admin/rbac", http.MethodGet, "/roles", RateLimitTierRead, h.listRoles)
	rl.route(rbacGroup, "/api/v1/admin/rbac", http.MethodPost, "/roles", RateLimitTierMutation, h.createRole)
	rl.route(rbacGroup, "/api/v1/admin/rbac", http.MethodGet, "/roles/:roleId", RateLimitTierRead, h.getRole)
	rl.route(rbacGroup, "/api/v1/admin/rbac", http.MethodPut, "/roles/:roleId", RateLimitTierMutation, h.updateRole)
	rl.route(rbacGroup, "/api/v1/admin/rbac", http.MethodDelete, "/roles/:roleId", RateLimitTierMutation, h.deleteRole)
}

func registerCatalogRoutes(v1 *echo.Group, h *Handler, sessionGuard, csrfGuard echo.MiddlewareFunc, rl *RateLimiter) {
	requestsCreate := requirePermissionMiddleware(catalog.PermRequestsCreate)
	catalogManage := requirePermissionMiddleware(catalog.PermCatalogManage)

	// Authenticated catalog reads and chain preview.
	reqTypes := v1.Group("/request-types", sessionGuard)
	rl.route(reqTypes, "/api/v1/request-types", http.MethodGet, "", RateLimitTierRead, h.listRequestTypes)
	rl.route(reqTypes, "/api/v1/request-types", http.MethodGet, "/:typeId", RateLimitTierRead, h.getRequestType)
	rl.route(reqTypes, "/api/v1/request-types", http.MethodPost, "/:typeId/preview-chain", RateLimitTierMutation, h.previewRequestTypeChain, csrfGuard, requestsCreate)

	// Admin request-type and workflow-step configuration (catalog:manage).
	adminTypes := v1.Group("/admin/request-types", sessionGuard, csrfGuard, catalogManage)
	rl.route(adminTypes, "/api/v1/admin/request-types", http.MethodGet, "", RateLimitTierRead, h.listAdminRequestTypes)
	rl.route(adminTypes, "/api/v1/admin/request-types", http.MethodPost, "", RateLimitTierMutation, h.createRequestType)
	rl.route(adminTypes, "/api/v1/admin/request-types", http.MethodGet, "/:typeId", RateLimitTierRead, h.getAdminRequestType)
	rl.route(adminTypes, "/api/v1/admin/request-types", http.MethodPut, "/:typeId", RateLimitTierMutation, h.updateRequestType)
	rl.route(adminTypes, "/api/v1/admin/request-types", http.MethodDelete, "/:typeId", RateLimitTierMutation, h.deleteRequestType)
	rl.route(adminTypes, "/api/v1/admin/request-types", http.MethodGet, "/:typeId/steps", RateLimitTierRead, h.getRequestTypeSteps)
	rl.route(adminTypes, "/api/v1/admin/request-types", http.MethodPut, "/:typeId/steps", RateLimitTierMutation, h.replaceRequestTypeSteps)
}

func registerWorkflowRoutes(v1 *echo.Group, h *Handler, sessionGuard, csrfGuard echo.MiddlewareFunc, rl *RateLimiter) {
	stepsAct := requirePermissionMiddleware(workflow.PermStepsActAssigned)
	readOwn := requirePermissionMiddleware(workflow.PermRequestsReadOwn)
	createReq := requirePermissionMiddleware(workflow.PermRequestsCreate)
	readDept := requirePermissionMiddleware(workflow.PermRequestsReadDeptSubordinates)

	// Pending dashboard (§4.1).
	rl.route(v1, "/api/v1", http.MethodGet, "/dashboard/pending", RateLimitTierRead, h.listPendingDashboard, sessionGuard, stepsAct)

	// Requests & lifecycle (§4.1–§4.4).
	reqs := v1.Group("/requests", sessionGuard)
	rl.route(reqs, "/api/v1/requests", http.MethodGet, "", RateLimitTierRead, h.listMyRequests, readOwn)
	rl.route(reqs, "/api/v1/requests", http.MethodPost, "", RateLimitTierMutation, h.createRequestDraft, csrfGuard, createReq)
	rl.route(reqs, "/api/v1/requests", http.MethodGet, "/watched", RateLimitTierRead, h.listWatchedRequests)
	rl.route(reqs, "/api/v1/requests", http.MethodGet, "/department", RateLimitTierRead, h.listDepartmentRequests, readDept)
	rl.route(reqs, "/api/v1/requests", http.MethodGet, "/:requestId", RateLimitTierRead, h.getRequestDetail)
	rl.route(reqs, "/api/v1/requests", http.MethodPut, "/:requestId", RateLimitTierMutation, h.updateRequestDraft, csrfGuard)
	rl.route(reqs, "/api/v1/requests", http.MethodDelete, "/:requestId", RateLimitTierMutation, h.deleteRequestDraft, csrfGuard)
	rl.route(reqs, "/api/v1/requests", http.MethodPost, "/:requestId/submit", RateLimitTierMutation, h.submitRequest, csrfGuard)
	rl.route(reqs, "/api/v1/requests", http.MethodPost, "/:requestId/resubmit", RateLimitTierMutation, h.resubmitRequest, csrfGuard)
	rl.route(reqs, "/api/v1/requests", http.MethodPost, "/:requestId/withdraw", RateLimitTierMutation, h.withdrawRequest, csrfGuard)
	rl.route(reqs, "/api/v1/requests", http.MethodGet, "/:requestId/print", RateLimitTierRead, h.getRequestPrint)
	rl.route(reqs, "/api/v1/requests", http.MethodPost, "/:requestId/steps/:stepId/approve", RateLimitTierMutation, h.approveRequestStep, csrfGuard, stepsAct)
	rl.route(reqs, "/api/v1/requests", http.MethodPost, "/:requestId/steps/:stepId/return", RateLimitTierMutation, h.returnRequestStep, csrfGuard, stepsAct)
	rl.route(reqs, "/api/v1/requests", http.MethodPost, "/:requestId/steps/:stepId/reject", RateLimitTierMutation, h.rejectRequestStep, csrfGuard, stepsAct)
	rl.route(reqs, "/api/v1/requests", http.MethodGet, "/:requestId/watchers", RateLimitTierRead, h.listRequestWatchers)
	rl.route(reqs, "/api/v1/requests", http.MethodPost, "/:requestId/watchers", RateLimitTierMutation, h.addRequestWatcher, csrfGuard)
	rl.route(reqs, "/api/v1/requests", http.MethodDelete, "/:requestId/watchers/:userId", RateLimitTierMutation, h.removeRequestWatcher, csrfGuard)
	rl.route(reqs, "/api/v1/requests", http.MethodGet, "/:requestId/comments", RateLimitTierRead, h.listRequestComments)
	rl.route(reqs, "/api/v1/requests", http.MethodPost, "/:requestId/comments", RateLimitTierMutation, h.createRequestComment, csrfGuard)
}

func registerNotifyRoutes(v1 *echo.Group, h *Handler, sessionGuard, csrfGuard echo.MiddlewareFunc, rl *RateLimiter) {
	// Delegations (§6.1).
	del := v1.Group("/delegations", sessionGuard)
	rl.route(del, "/api/v1/delegations", http.MethodGet, "", RateLimitTierRead, h.listDelegations)
	rl.route(del, "/api/v1/delegations", http.MethodPost, "", RateLimitTierMutation, h.createDelegation, csrfGuard)
	rl.route(del, "/api/v1/delegations", http.MethodPut, "/:delegationId", RateLimitTierMutation, h.updateDelegation, csrfGuard)
	rl.route(del, "/api/v1/delegations", http.MethodDelete, "/:delegationId", RateLimitTierMutation, h.revokeDelegation, csrfGuard)

	// In-app notifications (§6.2).
	notifs := v1.Group("/notifications", sessionGuard)
	rl.route(notifs, "/api/v1/notifications", http.MethodGet, "", RateLimitTierRead, h.listNotifications)
	rl.route(notifs, "/api/v1/notifications", http.MethodGet, "/unread-count", RateLimitTierRead, h.getUnreadNotificationCount)
	rl.route(notifs, "/api/v1/notifications", http.MethodPut, "/read-all", RateLimitTierMutation, h.markAllNotificationsRead, csrfGuard)
	rl.route(notifs, "/api/v1/notifications", http.MethodPut, "/:notificationId/read", RateLimitTierMutation, h.markNotificationRead, csrfGuard)
}

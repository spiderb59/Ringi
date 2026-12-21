package httpapi

// Handler translates HTTP transport requests/responses to narrow domain service and store calls.
type Handler struct {
	env string

	// Auth multi-step orchestration flows (satisfied by *auth.Service).
	Login        LoginFlow
	OTP          EmailOTPFlow
	PasskeyLogin PasskeyLoginFlow
	PasskeyReg   PasskeyRegistrationFlow
	Account      AccountFlow

	// Auth single-call persistence dependencies (satisfied directly by *store.AuthStore).
	Sessions      SessionRevoker
	Preferences   PreferencesUpdater
	PasskeyList   PasskeyLister
	PasskeyManage PasskeyMutator
	UserSecurity  AdminUserSecurityStore

	// Org multi-step orchestration flows (satisfied by *org.Service).
	UserProvision UserProvisioner
	UserRoles     UserRoleAssigner

	// Org single-call persistence dependencies (satisfied directly by *store.OrgStore).
	ActiveDepts    ActiveDepartmentLister
	AdminDeptRead  AdminDepartmentReader
	AdminDeptWrite AdminDepartmentWriter
	UserDirectory  UserDirectoryLister
	AdminUserRead  AdminUserReader
	AdminUserWrite AdminUserWriter
	Permissions    PermissionLister
	AdminRoleRead  AdminRoleReader
	AdminRoleWrite AdminRoleWriter
}

// HandlerDeps carries consumer-sized dependencies (1-3 methods per field) for constructing a Handler.
type HandlerDeps struct {
	// Auth multi-step orchestration flows (satisfied by *auth.Service).
	Login        LoginFlow
	OTP          EmailOTPFlow
	PasskeyLogin PasskeyLoginFlow
	PasskeyReg   PasskeyRegistrationFlow
	Account      AccountFlow

	// Auth single-call persistence dependencies (satisfied directly by *store.AuthStore).
	Sessions      SessionRevoker
	Preferences   PreferencesUpdater
	PasskeyList   PasskeyLister
	PasskeyManage PasskeyMutator
	UserSecurity  AdminUserSecurityStore

	// Org multi-step orchestration flows (satisfied by *org.Service).
	UserProvision UserProvisioner
	UserRoles     UserRoleAssigner

	// Org single-call persistence dependencies (satisfied directly by *store.OrgStore).
	ActiveDepts    ActiveDepartmentLister
	AdminDeptRead  AdminDepartmentReader
	AdminDeptWrite AdminDepartmentWriter
	UserDirectory  UserDirectoryLister
	AdminUserRead  AdminUserReader
	AdminUserWrite AdminUserWriter
	Permissions    PermissionLister
	AdminRoleRead  AdminRoleReader
	AdminRoleWrite AdminRoleWriter
}

// NewHandler constructs a Handler from narrow consumer-side dependencies (1-3 methods each).
func NewHandler(deps HandlerDeps) *Handler {
	return &Handler{
		Login:          deps.Login,
		OTP:            deps.OTP,
		PasskeyLogin:   deps.PasskeyLogin,
		PasskeyReg:     deps.PasskeyReg,
		Account:        deps.Account,
		Sessions:       deps.Sessions,
		Preferences:    deps.Preferences,
		PasskeyList:    deps.PasskeyList,
		PasskeyManage:  deps.PasskeyManage,
		UserSecurity:   deps.UserSecurity,
		UserProvision:  deps.UserProvision,
		UserRoles:      deps.UserRoles,
		ActiveDepts:    deps.ActiveDepts,
		AdminDeptRead:  deps.AdminDeptRead,
		AdminDeptWrite: deps.AdminDeptWrite,
		UserDirectory:  deps.UserDirectory,
		AdminUserRead:  deps.AdminUserRead,
		AdminUserWrite: deps.AdminUserWrite,
		Permissions:    deps.Permissions,
		AdminRoleRead:  deps.AdminRoleRead,
		AdminRoleWrite: deps.AdminRoleWrite,
	}
}

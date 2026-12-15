package httpapi

import (
	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/org"
)

// AuthSingleCallStore groups the single-call auth persistence methods satisfied directly by *store.AuthStore.
type AuthSingleCallStore interface {
	SessionRevoker
	PreferencesUpdater
	PasskeyLister
	PasskeyMutator
	AdminUserSecurityStore
}

// OrgSingleCallStore groups the single-call org persistence methods satisfied directly by *store.OrgStore.
type OrgSingleCallStore interface {
	ActiveDepartmentLister
	AdminDepartmentReader
	AdminDepartmentWriter
	UserDirectoryLister
	AdminUserReader
	AdminUserWriter
	PermissionLister
	AdminRoleReader
	AdminRoleWriter
}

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

// NewHandler wires concrete *auth.Service, *org.Service, and single-call stores into Handler's narrow fields.
func NewHandler(
	authSvc *auth.Service,
	authStore AuthSingleCallStore,
	orgSvc *org.Service,
	orgStore OrgSingleCallStore,
) *Handler {
	h := &Handler{}
	if authSvc != nil {
		h.Login = authSvc
		h.OTP = authSvc
		h.PasskeyLogin = authSvc
		h.PasskeyReg = authSvc
		h.Account = authSvc
	}
	if authStore != nil {
		h.Sessions = authStore
		h.Preferences = authStore
		h.PasskeyList = authStore
		h.PasskeyManage = authStore
		h.UserSecurity = authStore
	}
	if orgSvc != nil {
		h.UserProvision = orgSvc
		h.UserRoles = orgSvc
	}
	if orgStore != nil {
		h.ActiveDepts = orgStore
		h.AdminDeptRead = orgStore
		h.AdminDeptWrite = orgStore
		h.UserDirectory = orgStore
		h.AdminUserRead = orgStore
		h.AdminUserWrite = orgStore
		h.Permissions = orgStore
		h.AdminRoleRead = orgStore
		h.AdminRoleWrite = orgStore
	}
	return h
}

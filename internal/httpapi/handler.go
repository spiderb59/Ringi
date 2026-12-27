package httpapi

import (
	"fmt"
	"reflect"
	"strings"
)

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
	AdminAuth     AdminAuthorizer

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
	TierLabels     TierLabelStore

	// Catalog orchestration flows (satisfied by *catalog.Service).
	Catalog CatalogFlow

	// Workflow lifecycle orchestration flows (satisfied by *store.WorkflowStore).
	Workflow WorkflowFlow

	// Delegation and notification flows (satisfied by *store.NotifyStore).
	Notify NotifyFlow

	// Audit explorer, CSV export, and ops dashboard flows (satisfied by *store.OpsAuditStore).
	OpsAudit OpsAuditFlow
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
	AdminAuth     AdminAuthorizer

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
	TierLabels     TierLabelStore

	// Catalog orchestration flows (satisfied by *catalog.Service).
	Catalog CatalogFlow

	// Workflow lifecycle orchestration flows (satisfied by *store.WorkflowStore).
	Workflow WorkflowFlow

	// Delegation and notification flows (satisfied by *store.NotifyStore).
	Notify NotifyFlow

	// Audit explorer, CSV export, and ops dashboard flows (satisfied by *store.OpsAuditStore).
	OpsAudit OpsAuditFlow
}

// Validate reports an error naming every nil dependency field on HandlerDeps (including
// typed-nil pointers wrapped in interface values). Callers at the composition root invoke
// Validate fail-fast at startup; NewHandler remains permissive so unit tests can wire
// partial dependencies.
func (d HandlerDeps) Validate() error {
	var missing []string
	check := func(name string, dep any) {
		if isNilDep(dep) {
			missing = append(missing, name)
		}
	}

	check("Login", d.Login)
	check("OTP", d.OTP)
	check("PasskeyLogin", d.PasskeyLogin)
	check("PasskeyReg", d.PasskeyReg)
	check("Account", d.Account)
	check("Sessions", d.Sessions)
	check("Preferences", d.Preferences)
	check("PasskeyList", d.PasskeyList)
	check("PasskeyManage", d.PasskeyManage)
	check("UserSecurity", d.UserSecurity)
	check("UserProvision", d.UserProvision)
	check("UserRoles", d.UserRoles)
	check("AdminAuth", d.AdminAuth)
	check("ActiveDepts", d.ActiveDepts)
	check("AdminDeptRead", d.AdminDeptRead)
	check("AdminDeptWrite", d.AdminDeptWrite)
	check("UserDirectory", d.UserDirectory)
	check("AdminUserRead", d.AdminUserRead)
	check("AdminUserWrite", d.AdminUserWrite)
	check("Permissions", d.Permissions)
	check("AdminRoleRead", d.AdminRoleRead)
	check("AdminRoleWrite", d.AdminRoleWrite)
	check("TierLabels", d.TierLabels)
	check("Catalog", d.Catalog)
	check("Workflow", d.Workflow)
	check("Notify", d.Notify)
	check("OpsAudit", d.OpsAudit)

	if len(missing) > 0 {
		return fmt.Errorf("missing required handler dependencies: %s", strings.Join(missing, ", "))
	}
	return nil
}

func isNilDep(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return rv.IsNil()
	default:
		return false
	}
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
		AdminAuth:      deps.AdminAuth,
		ActiveDepts:    deps.ActiveDepts,
		AdminDeptRead:  deps.AdminDeptRead,
		AdminDeptWrite: deps.AdminDeptWrite,
		UserDirectory:  deps.UserDirectory,
		AdminUserRead:  deps.AdminUserRead,
		AdminUserWrite: deps.AdminUserWrite,
		Permissions:    deps.Permissions,
		AdminRoleRead:  deps.AdminRoleRead,
		AdminRoleWrite: deps.AdminRoleWrite,
		TierLabels:     deps.TierLabels,
		Catalog:        deps.Catalog,
		Workflow:       deps.Workflow,
		Notify:         deps.Notify,
		OpsAudit:       deps.OpsAudit,
	}
}

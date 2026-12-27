package org

import (
	"errors"
	"fmt"
	"slices"

	"github.com/spiderb59/ringi/internal/reason"
)

// RoleCodeAdmin is the built-in system administrator role code seeded by SeedRBAC.
const RoleCodeAdmin = "admin"

// Permission represents a closed functional capability code in Ringi's managed RBAC catalog.
type Permission string

// Closed catalog of RBAC permission codes sourced from aidlc-docs/inception/{api-design,components,decisions}.md.
const (
	PermAdminDashboard                     Permission = "admin:dashboard"
	PermAdminDocs                          Permission = "admin:docs"
	PermAuditRead                          Permission = "audit:read"
	PermCatalogManage                      Permission = "catalog:manage"
	PermDelegationsManageAny               Permission = "delegations:manage_any"
	PermDelegationsManageOwn               Permission = "delegations:manage_own"
	PermDepartmentsManage                  Permission = "departments:manage"
	PermJobsTrigger                        Permission = "jobs:trigger"
	PermRBACManage                         Permission = "rbac:manage"
	PermRequestsCreate                     Permission = "requests:create"
	PermRequestsReadAllSubmitted           Permission = "requests:read_all_submitted"
	PermRequestsReadDepartmentSubordinates Permission = "requests:read_department_subordinates"
	PermRequestsReadOwn                    Permission = "requests:read_own"
	PermStepsActAssigned                   Permission = "steps:act_assigned"
	PermUsersManage                        Permission = "users:manage"
	PermUsersManage2FA                     Permission = "users:manage_2fa"
)

var allPermissions = []Permission{
	PermAdminDashboard,
	PermAdminDocs,
	PermAuditRead,
	PermCatalogManage,
	PermDelegationsManageAny,
	PermDelegationsManageOwn,
	PermDepartmentsManage,
	PermJobsTrigger,
	PermRBACManage,
	PermRequestsCreate,
	PermRequestsReadAllSubmitted,
	PermRequestsReadDepartmentSubordinates,
	PermRequestsReadOwn,
	PermStepsActAssigned,
	PermUsersManage,
	PermUsersManage2FA,
}

// AllPermissions returns a copy of the complete closed RBAC permission catalog.
func AllPermissions() []Permission {
	return slices.Clone(allPermissions)
}

// Valid reports whether p is a recognised permission code in the catalog.
func (p Permission) Valid() bool {
	return slices.Contains(allPermissions, p)
}

// ValidatePermissions checks that every supplied permission code belongs to the closed catalog.
func ValidatePermissions(perms []Permission) error {
	for _, p := range perms {
		if !p.Valid() {
			return &ValidationError{
				Field:   "permissions",
				Reason:  reason.InvalidChoice,
				Message: fmt.Sprintf("unknown permission %q", p),
			}
		}
	}
	return nil
}

// Domain sentinel errors for managed RBAC invariants (mapped to HTTP conflicts in U2-C7).
var (
	ErrSystemRoleProtected = errors.New("system role is protected")
	ErrRoleInUse           = errors.New("role cannot be deleted while assigned to users")
	ErrLastActiveAdmin     = errors.New("cannot remove or deactivate the last active rbac administrator")
)

// Role represents a managed RBAC role record; codes and names are runtime data, never constants.
type Role struct {
	ID       string
	Code     string
	IsSystem bool
}

// ValidateDeleteRole forbids deleting system roles or roles still assigned to users.
func ValidateDeleteRole(role Role, assignedUserCount int64) error {
	if role.IsSystem {
		return ErrSystemRoleProtected
	}
	if assignedUserCount > 0 {
		return ErrRoleInUse
	}
	return nil
}

// ValidateRenameRoleCode forbids changing the stable code of a system role.
func ValidateRenameRoleCode(role Role, newCode string) error {
	if role.IsSystem && newCode != role.Code {
		return ErrSystemRoleProtected
	}
	return nil
}

// ValidateLastActiveAdmin ensures an operation cannot leave the system with zero active users holding rbac:manage.
func ValidateLastActiveAdmin(activeAdminCount int64, targetWasActiveAdmin, targetRemainsActiveAdmin bool) error {
	if targetWasActiveAdmin && !targetRemainsActiveAdmin && activeAdminCount <= 1 {
		return ErrLastActiveAdmin
	}
	return nil
}

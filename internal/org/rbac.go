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

// privilegedPermissions are administrative capabilities enforced by the actor-vs-target subset rule.
var privilegedPermissions = []Permission{
	PermAdminDashboard,
	PermAdminDocs,
	PermAuditRead,
	PermCatalogManage,
	PermDelegationsManageAny,
	PermDepartmentsManage,
	PermJobsTrigger,
	PermRBACManage,
	PermUsersManage,
	PermUsersManage2FA,
}

// workflowPermissions are end-user/operational capabilities excluded from the admin subset rule
// so system administrators can manage applicants, approvers, and auditors without holding workflow rights.
var workflowPermissions = []Permission{
	PermDelegationsManageOwn,
	PermRequestsCreate,
	PermRequestsReadAllSubmitted,
	PermRequestsReadDepartmentSubordinates,
	PermRequestsReadOwn,
	PermStepsActAssigned,
}

// AllPermissions returns a copy of the complete closed RBAC permission catalog.
func AllPermissions() []Permission {
	return slices.Clone(allPermissions)
}

// PrivilegedPermissions returns a copy of the administrative permissions subject to actor-vs-target subset checks.
func PrivilegedPermissions() []Permission {
	return slices.Clone(privilegedPermissions)
}

// WorkflowPermissions returns a copy of the end-user/workflow permissions excluded from actor-vs-target subset checks.
func WorkflowPermissions() []Permission {
	return slices.Clone(workflowPermissions)
}

// IsPrivileged reports whether p is an administrative permission governed by the actor-vs-target subset rule.
func (p Permission) IsPrivileged() bool {
	return slices.Contains(privilegedPermissions, p)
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

// Domain sentinel errors for managed RBAC invariants (mapped to HTTP conflicts/forbidden).
var (
	ErrSystemRoleProtected = errors.New("system role is protected")
	ErrRoleInUse           = errors.New("role cannot be deleted while assigned to users")
	ErrLastActiveAdmin     = errors.New("cannot remove or deactivate the last active rbac administrator")
	ErrForbidden           = errors.New("insufficient permissions for target resource")
)

// MissingPermissions returns the sorted, deduplicated permissions present in required but absent from held.
// An empty slice means required is a subset of held.
func MissingPermissions(required, held []Permission) []Permission {
	if len(required) == 0 {
		return nil
	}
	heldSet := make(map[Permission]struct{}, len(held))
	for _, p := range held {
		heldSet[p] = struct{}{}
	}
	seen := make(map[Permission]struct{})
	var missing []Permission
	for _, p := range required {
		if _, ok := heldSet[p]; ok {
			continue
		}
		if _, dup := seen[p]; dup {
			continue
		}
		seen[p] = struct{}{}
		missing = append(missing, p)
	}
	slices.Sort(missing)
	return missing
}

// IsPermissionSubset reports whether every permission in required is present in held.
func IsPermissionSubset(required, held []Permission) bool {
	return len(MissingPermissions(required, held)) == 0
}

// MissingPrivilegedPermissions returns the sorted, deduplicated privileged permissions present in required
// but absent from held. Non-privileged workflow permissions are ignored.
func MissingPrivilegedPermissions(required, held []Permission) []Permission {
	if len(required) == 0 {
		return nil
	}
	var privRequired []Permission
	for _, p := range required {
		if p.IsPrivileged() {
			privRequired = append(privRequired, p)
		}
	}
	return MissingPermissions(privRequired, held)
}

// IsPrivilegedPermissionSubset reports whether every privileged permission in required is present in held.
func IsPrivilegedPermissionSubset(required, held []Permission) bool {
	return len(MissingPrivilegedPermissions(required, held)) == 0
}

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

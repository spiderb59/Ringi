package org

import (
	"errors"
	"time"
)

// Store-boundary conflict and reference sentinels for departments, users, and RBAC roles.
var (
	ErrConflict                = errors.New("conflict")
	ErrDuplicateDepartmentCode = errors.New("department code already exists")
	ErrDuplicateRoleCode       = errors.New("role code already exists")
	ErrInvalidReference        = errors.New("invalid reference")
)

// DepartmentSummary holds active department fields for lookup lists.
type DepartmentSummary struct {
	ID     string
	Code   string
	NameJA string
	NameEN string
}

// UserDirectoryItem holds non-sensitive active user fields for safe directory pickers and leader lists.
type UserDirectoryItem struct {
	ID            string
	DisplayNameJA string
	DisplayNameEN string
	DepartmentID  string
	Tier          Tier
}

// AdminDepartment holds full department detail including member count and active department heads.
type AdminDepartment struct {
	ID                      string
	Code                    string
	NameJA                  string
	NameEN                  string
	PrimarySectionChiefID   *string
	PrimaryDepartmentHeadID *string
	IsActive                bool
	MemberCount             int
	DepartmentHeads         []UserDirectoryItem
	CreatedAt               time.Time
	UpdatedAt               time.Time
}

// CreateDepartmentInput carries validated input for creating a department.
type CreateDepartmentInput struct {
	Code                    string
	NameJA                  string
	NameEN                  string
	PrimarySectionChiefID   *string
	PrimaryDepartmentHeadID *string
	IsActive                bool
	ActorID                 string
}

// UpdateDepartmentInput carries validated input for updating an existing department.
type UpdateDepartmentInput struct {
	ID                      string
	NameJA                  string
	NameEN                  string
	PrimarySectionChiefID   *string
	PrimaryDepartmentHeadID *string
	IsActive                bool
	ActorID                 string
}

// UserFilter specifies optional filters for listing admin user records.
type UserFilter struct {
	DepartmentID *string
	Tier         *Tier
	RoleCode     *string
	IsActive     *bool
}

// AdminUser holds full administrative user metadata, role codes, and enrolled passkey count.
type AdminUser struct {
	ID                string
	Email             string
	DisplayNameJA     string
	DisplayNameEN     string
	DepartmentID      string
	Tier              Tier
	ReportsToID       *string
	IsFinanceApprover bool
	Locale            string
	IsActive          bool
	Roles             []string
	Permissions       []Permission
	PasskeyCount      int
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// CreateUserInput carries validated user creation fields with an already-hashed password.
type CreateUserInput struct {
	Email             string
	PasswordHash      string
	DisplayNameJA     string
	DisplayNameEN     string
	DepartmentID      string
	Tier              Tier
	ReportsToID       *string
	IsFinanceApprover bool
	Locale            string
	IsActive          bool
	RoleIDs           []string
	ActorID           string
}

// ProvisionUserInput carries administrative user-creation parameters with a plaintext initial password.
type ProvisionUserInput struct {
	Email             string
	Password          string
	DisplayNameJA     string
	DisplayNameEN     string
	DepartmentID      string
	Tier              Tier
	ReportsToID       *string
	IsFinanceApprover bool
	Locale            string
	RoleIDs           []string
	ActorID           string
}

// UpdateUserInput carries validated fields for updating a user.
type UpdateUserInput struct {
	ID                string
	DisplayNameJA     string
	DisplayNameEN     string
	DepartmentID      string
	Tier              Tier
	ReportsToID       *string
	IsFinanceApprover bool
	IsActive          bool
	ActorID           string
}

// PermissionItem holds a closed permission code and its bilingual descriptions.
type PermissionItem struct {
	Code          Permission
	DescriptionJA string
	DescriptionEN string
}

// RoleDetail holds full RBAC role metadata, granted permissions, and assigned user count.
type RoleDetail struct {
	ID            string
	Code          string
	NameJA        string
	NameEN        string
	DescriptionJA string
	DescriptionEN string
	IsSystem      bool
	Permissions   []Permission
	UserCount     int
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// CreateRoleInput carries validated input for creating a custom RBAC role.
type CreateRoleInput struct {
	Code          string
	NameJA        string
	NameEN        string
	DescriptionJA string
	DescriptionEN string
	Permissions   []Permission
	ActorID       string
}

// UpdateRoleInput carries validated input for updating an RBAC role's metadata and permissions.
type UpdateRoleInput struct {
	ID            string
	NewCode       string
	NameJA        string
	NameEN        string
	DescriptionJA string
	DescriptionEN string
	Permissions   []Permission
	ActorID       string
}

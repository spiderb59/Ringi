package auth

import (
	"errors"
	"slices"

	"github.com/spiderb59/ringi/internal/org"
)

// NilAuditEntityID is the zero UUID recorded in audit_events when an unauthenticated attempt resolves no user row.
const NilAuditEntityID = "00000000-0000-0000-0000-000000000000"

// Core authentication and persistence sentinels shared across domain, store, and transport layers.
var (
	ErrUnauthenticated            = errors.New("unauthenticated")
	ErrNotFound                   = errors.New("not found")
	ErrDuplicateEmail             = errors.New("email already exists")
	ErrDuplicatePasskeyCredential = errors.New("passkey credential already registered")
	ErrPasskeysUnavailable        = errors.New("passkeys unavailable")
)

// Principal represents the authenticated caller resolved from a post-2FA session.
type Principal struct {
	UserID        string
	SessionID     string
	CSRFTokenHash []byte
	AuthMethod    Method
	Roles         []string
	Permissions   []org.Permission
}

// HasRole reports whether the principal holds the named role code.
func (p Principal) HasRole(role string) bool {
	return slices.Contains(p.Roles, role)
}

// HasPermission reports whether the principal holds perm in their effective RBAC permission set.
func (p Principal) HasPermission(perm org.Permission) bool {
	return slices.Contains(p.Permissions, perm)
}

// AuditEntry describes an append-only audit_events record with FK-free UUID snapshot columns.
type AuditEntry struct {
	ActorID      string
	OnBehalfOfID string
	DepartmentID string
	RequestID    string
	EventType    string
	EntityType   string
	EntityID     string
	Metadata     map[string]any
}

// UserRecord holds credentials and 2FA enrolment state loaded during primary login.
type UserRecord struct {
	ID            string
	Email         string
	PasswordHash  string
	DisplayNameJA string
	DisplayNameEN string
	DepartmentID  string
	Tier          org.Tier
	Locale        string
	IsActive      bool
	PasskeyCount  int
}

// AuthenticatedProfile holds the caller's profile, department metadata, and effective RBAC roles/permissions.
type AuthenticatedProfile struct {
	ID                string
	Email             string
	DisplayNameJA     string
	DisplayNameEN     string
	DepartmentID      string
	DepartmentCode    string
	DepartmentNameJA  string
	DepartmentNameEN  string
	Tier              org.Tier
	IsFinanceApprover bool
	Locale            string
	IsActive          bool
	Roles             []string
	Permissions       []org.Permission
	PasskeyCount      int
}

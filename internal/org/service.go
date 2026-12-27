package org

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/spiderb59/ringi/internal/locale"
)

// PasswordHasher hashes a plaintext initial password before user persistence.
type PasswordHasher interface {
	HashPassword(password string) (string, error)
}

// PasswordHasherFunc adapts a plain function to PasswordHasher.
type PasswordHasherFunc func(password string) (string, error)

// HashPassword implements PasswordHasher.
func (f PasswordHasherFunc) HashPassword(password string) (string, error) {
	return f(password)
}

// UserCreator persists a newly provisioned user record and initial role assignments atomically.
type UserCreator interface {
	CreateUser(ctx context.Context, in CreateUserInput) (AdminUser, error)
}

// UserRoleStore replaces a user's RBAC role assignments and reloads the updated admin user detail.
type UserRoleStore interface {
	ReplaceUserRoles(ctx context.Context, targetUserID string, roleIDs []string, actorID string) ([]string, error)
	GetAdminUser(ctx context.Context, userID string) (AdminUser, error)
}

// PermissionReader loads effective permissions for a user or a set of roles.
type PermissionReader interface {
	GetUserPermissions(ctx context.Context, userID string) ([]Permission, error)
	GetRolePermissions(ctx context.Context, roleIDs []string) ([]Permission, error)
}

// DeniedActionAuditor records append-only admin.action_denied audit events when actor-vs-target checks fail.
type DeniedActionAuditor interface {
	RecordActionDenied(ctx context.Context, actorID, targetType, targetID, action string, missing []Permission) error
}

// Service orchestrates multi-step organisation operations (user provisioning with password hashing,
// user role replacement with profile reload, and actor-vs-target subset authorization).
type Service struct {
	hasher  PasswordHasher
	creator UserCreator
	roles   UserRoleStore
	perms   PermissionReader
	auditor DeniedActionAuditor
}

// NewService constructs a concrete organisation domain Service.
func NewService(hasher PasswordHasher, creator UserCreator, roles UserRoleStore) *Service {
	return &Service{
		hasher:  hasher,
		creator: creator,
		roles:   roles,
	}
}

// WithAuthorization configures actor-vs-target subset checks and admin.action_denied audit logging.
func (s *Service) WithAuthorization(perms PermissionReader, auditor DeniedActionAuditor) *Service {
	s.perms = perms
	s.auditor = auditor
	return s
}

func (s *Service) enforceSubset(
	ctx context.Context,
	actorID string,
	actorPerms []Permission,
	requiredPerms []Permission,
	targetType string,
	targetID string,
	action string,
) error {
	missing := MissingPrivilegedPermissions(requiredPerms, actorPerms)
	if len(missing) == 0 {
		return nil
	}
	if s.auditor != nil {
		if err := s.auditor.RecordActionDenied(ctx, actorID, targetType, targetID, action, missing); err != nil {
			slog.ErrorContext(ctx, "failed to record admin.action_denied audit event",
				slog.String("actor_id", actorID),
				slog.String("target_type", targetType),
				slog.String("target_id", targetID),
				slog.String("action", action),
				slog.Any("err", err),
			)
		}
	}
	return ErrForbidden
}

// AuthorizeTargetUser verifies that the target user's effective permissions are a subset of actorPerms.
// If the check fails, it records admin.action_denied and returns ErrForbidden.
func (s *Service) AuthorizeTargetUser(ctx context.Context, actorID string, actorPerms []Permission, targetUserID, action string) error {
	if s.perms == nil {
		return nil
	}
	targetPerms, err := s.perms.GetUserPermissions(ctx, targetUserID)
	if err != nil {
		return err
	}
	return s.enforceSubset(ctx, actorID, actorPerms, targetPerms, "user", targetUserID, action)
}

// AuthorizeRoleAssignment verifies that all permissions granted by roleIDs are a subset of actorPerms.
// If the check fails, it records admin.action_denied and returns ErrForbidden.
func (s *Service) AuthorizeRoleAssignment(ctx context.Context, actorID string, actorPerms []Permission, targetUserID string, roleIDs []string, action string) error {
	if s.perms == nil || len(roleIDs) == 0 {
		return nil
	}
	rolePerms, err := s.perms.GetRolePermissions(ctx, roleIDs)
	if err != nil {
		return err
	}
	return s.enforceSubset(ctx, actorID, actorPerms, rolePerms, "user", targetUserID, action)
}

// AuthorizeRolePermissions verifies that all permissions in perms are a subset of actorPerms.
// If the check fails, it records admin.action_denied and returns ErrForbidden.
func (s *Service) AuthorizeRolePermissions(ctx context.Context, actorID string, actorPerms []Permission, roleID string, perms []Permission, action string) error {
	if len(perms) == 0 {
		return nil
	}
	return s.enforceSubset(ctx, actorID, actorPerms, perms, "role", roleID, action)
}

// ProvisionUser hashes the initial password, applies default locale and active status, and persists the user.
func (s *Service) ProvisionUser(ctx context.Context, in ProvisionUserInput) (AdminUser, error) {
	if s.hasher == nil || s.creator == nil {
		return AdminUser{}, errors.New("org user provisioning dependencies not configured")
	}
	pwHash, err := s.hasher.HashPassword(in.Password)
	if err != nil {
		return AdminUser{}, err
	}
	loc := strings.TrimSpace(in.Locale)
	if loc == "" {
		loc = string(locale.Default)
	}
	return s.creator.CreateUser(ctx, CreateUserInput{
		Email:             strings.TrimSpace(in.Email),
		PasswordHash:      pwHash,
		DisplayNameJA:     strings.TrimSpace(in.DisplayNameJA),
		DisplayNameEN:     strings.TrimSpace(in.DisplayNameEN),
		DepartmentID:      strings.TrimSpace(in.DepartmentID),
		Tier:              in.Tier,
		ReportsToID:       in.ReportsToID,
		IsFinanceApprover: in.IsFinanceApprover,
		Locale:            loc,
		IsActive:          true,
		RoleIDs:           in.RoleIDs,
		ActorID:           in.ActorID,
	})
}

// AssignUserRoles replaces targetUserID's role assignments and returns the reloaded AdminUser detail.
func (s *Service) AssignUserRoles(ctx context.Context, targetUserID string, roleIDs []string, actorID string) (AdminUser, error) {
	if s.roles == nil {
		return AdminUser{}, errors.New("org user role store not configured")
	}
	if _, err := s.roles.ReplaceUserRoles(ctx, targetUserID, roleIDs, actorID); err != nil {
		return AdminUser{}, err
	}
	return s.roles.GetAdminUser(ctx, targetUserID)
}

package org

import (
	"context"
	"errors"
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

// Service orchestrates multi-step organisation operations (user provisioning with password hashing,
// and user role replacement with profile reload). Single-call CRUD needs no service wrapper.
type Service struct {
	hasher  PasswordHasher
	creator UserCreator
	roles   UserRoleStore
}

// NewService constructs a concrete organisation domain Service.
func NewService(hasher PasswordHasher, creator UserCreator, roles UserRoleStore) *Service {
	return &Service{
		hasher:  hasher,
		creator: creator,
		roles:   roles,
	}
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

package org_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/spiderb59/ringi/internal/org"
)

type stubUserCreator struct {
	gotInput org.CreateUserInput
	out      org.AdminUser
	err      error
}

func (s *stubUserCreator) CreateUser(_ context.Context, in org.CreateUserInput) (org.AdminUser, error) {
	s.gotInput = in
	if s.err != nil {
		return org.AdminUser{}, s.err
	}
	return s.out, nil
}

type stubUserRoleStore struct {
	replacedUserID  string
	replacedRoleIDs []string
	replacedActorID string
	replaceErr      error

	fetchedUserID string
	fetchedUser   org.AdminUser
	fetchErr      error
}

func (s *stubUserRoleStore) ReplaceUserRoles(_ context.Context, targetUserID string, roleIDs []string, actorID string) ([]string, error) {
	s.replacedUserID = targetUserID
	s.replacedRoleIDs = roleIDs
	s.replacedActorID = actorID
	if s.replaceErr != nil {
		return nil, s.replaceErr
	}
	return []string{"approver"}, nil
}

func (s *stubUserRoleStore) GetAdminUser(_ context.Context, userID string) (org.AdminUser, error) {
	s.fetchedUserID = userID
	if s.fetchErr != nil {
		return org.AdminUser{}, s.fetchErr
	}
	return s.fetchedUser, nil
}

func TestService_ProvisionUser(t *testing.T) {
	t.Parallel()

	t.Run("hashes password defaults locale to ja and marks user active", func(t *testing.T) {
		t.Parallel()
		creator := &stubUserCreator{
			out: org.AdminUser{ID: "u-1", Email: "sato@ringi.local", Locale: "ja", IsActive: true},
		}
		hasher := org.PasswordHasherFunc(func(pw string) (string, error) {
			return "hashed:" + pw, nil
		})
		svc := org.NewService(hasher, creator, nil)

		got, err := svc.ProvisionUser(context.Background(), org.ProvisionUserInput{
			Email:             "  sato@ringi.local  ",
			Password:          "CorrectHorseBatteryStaple!1",
			DisplayNameJA:     " 佐藤 ",
			DisplayNameEN:     " Sato ",
			DepartmentID:      " dept-1 ",
			Tier:              org.TierManager,
			IsFinanceApprover: true,
			RoleIDs:           []string{"r-1"},
			ActorID:           "admin-1",
		})
		if err != nil {
			t.Fatalf("ProvisionUser() error = %v", err)
		}
		if got.ID != "u-1" {
			t.Fatalf("got.ID = %q, want u-1", got.ID)
		}
		//nolint:gosec // G101: synthetic unit test fixture value.
		wantIn := org.CreateUserInput{
			Email:             "sato@ringi.local",
			PasswordHash:      "hashed:CorrectHorseBatteryStaple!1",
			DisplayNameJA:     "佐藤",
			DisplayNameEN:     "Sato",
			DepartmentID:      "dept-1",
			Tier:              org.TierManager,
			IsFinanceApprover: true,
			Locale:            "ja",
			IsActive:          true,
			RoleIDs:           []string{"r-1"},
			ActorID:           "admin-1",
		}
		if diff := cmp.Diff(wantIn, creator.gotInput); diff != "" {
			t.Fatalf("CreateUserInput mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("propagates password hasher failure without calling store", func(t *testing.T) {
		t.Parallel()
		wantErr := errors.New("hash failure")
		creator := &stubUserCreator{}
		svc := org.NewService(org.PasswordHasherFunc(func(string) (string, error) {
			return "", wantErr
		}), creator, nil)

		if _, err := svc.ProvisionUser(context.Background(), org.ProvisionUserInput{Password: "pw"}); !errors.Is(err, wantErr) {
			t.Fatalf("ProvisionUser() error = %v, want %v", err, wantErr)
		}
		if creator.gotInput.Email != "" {
			t.Fatalf("expected CreateUser not to be called, got %+v", creator.gotInput)
		}
	})
}

func TestService_AssignUserRoles(t *testing.T) {
	t.Parallel()

	t.Run("replaces roles then reloads updated admin user", func(t *testing.T) {
		t.Parallel()
		store := &stubUserRoleStore{
			fetchedUser: org.AdminUser{ID: "u-2", Roles: []string{"approver"}},
		}
		svc := org.NewService(nil, nil, store)

		got, err := svc.AssignUserRoles(context.Background(), "u-2", []string{"r-approver"}, "admin-1")
		if err != nil {
			t.Fatalf("AssignUserRoles() error = %v", err)
		}
		if store.replacedUserID != "u-2" || store.fetchedUserID != "u-2" || store.replacedActorID != "admin-1" {
			t.Fatalf("unexpected call sequence: %+v", store)
		}
		if diff := cmp.Diff([]string{"approver"}, got.Roles); diff != "" {
			t.Fatalf("Roles mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("aborts reload when role replacement fails", func(t *testing.T) {
		t.Parallel()
		store := &stubUserRoleStore{replaceErr: org.ErrLastActiveAdmin}
		svc := org.NewService(nil, nil, store)

		if _, err := svc.AssignUserRoles(context.Background(), "u-2", nil, "admin-1"); !errors.Is(err, org.ErrLastActiveAdmin) {
			t.Fatalf("AssignUserRoles() error = %v, want ErrLastActiveAdmin", err)
		}
		if store.fetchedUserID != "" {
			t.Fatalf("expected GetAdminUser not to run after ReplaceUserRoles error, got %q", store.fetchedUserID)
		}
	})
}

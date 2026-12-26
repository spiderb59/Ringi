package endpoint_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/spiderb59/ringi/internal/org"
	"github.com/spiderb59/ringi/internal/store"
)

func countActiveAdmins(t *testing.T, s *endpointStack) int64 {
	t.Helper()
	var remaining int64
	if err := s.pool.QueryRow(t.Context(), `
		SELECT count(DISTINCT u.id)
		FROM users AS u
		JOIN user_roles AS ur ON ur.user_id = u.id
		JOIN role_permissions AS rp ON rp.role_id = ur.role_id
		WHERE u.is_active = true
		  AND rp.permission_code = 'rbac:manage'
	`).Scan(&remaining); err != nil {
		t.Fatalf("count active admins: %v", err)
	}
	return remaining
}

func TestLastAdminGuard_ConcurrentReplaceUserRolesNeverLeavesZeroAdmins(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping real-Postgres last-admin concurrency test in -short mode")
	}

	const rounds = 20
	for round := 1; round <= rounds; round++ {
		s := newEndpointStack(t)
		ctx := t.Context()
		dept := s.seedDepartment(t, "ADM", "管理", "Admin")
		applicantRoleID := s.roleIDByCode(t, "applicant")
		adminA := s.seedUser(t, "rur-a@ringi.local", "ValidPassphrase-2026!", "管理者A", "Admin A", dept.ID, org.TierDepartmentHead, "admin")
		adminB := s.seedUser(t, "rur-b@ringi.local", "ValidPassphrase-2026!", "管理者B", "Admin B", dept.ID, org.TierDepartmentHead, "admin")

		start := make(chan struct{})
		errs := make([]error, 2)
		var wg sync.WaitGroup
		wg.Add(2)
		for i, targetID := range []string{adminA.ID, adminB.ID} {
			actorID := adminB.ID
			if i == 1 {
				actorID = adminA.ID
			}
			go func(idx int, uid, aid string) {
				defer wg.Done()
				<-start
				_, errs[idx] = s.orgStore.ReplaceUserRoles(ctx, uid, []string{applicantRoleID}, aid)
			}(i, targetID, actorID)
		}
		close(start)
		wg.Wait()

		remaining := countActiveAdmins(t, s)
		succeeded := 0
		conflicts := 0
		for _, err := range errs {
			switch {
			case err == nil:
				succeeded++
			case errors.Is(err, org.ErrLastActiveAdmin):
				conflicts++
			}
		}
		if remaining == 0 {
			t.Fatalf("round %d: ZERO active admins left after concurrent ReplaceUserRoles (errs=%v)", round, errs)
		}
		if succeeded != 1 || conflicts != 1 || remaining != 1 {
			t.Fatalf("round %d: succeeded=%d conflicts=%d remaining=%d (errs=%v), want 1/1/1", round, succeeded, conflicts, remaining, errs)
		}
	}
}

func TestLastAdminGuard_ConcurrentUpdateRoleAndDeactivateNeverLeavesZeroAdmins(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping real-Postgres last-admin concurrency test in -short mode")
	}

	const rounds = 20
	for round := 1; round <= rounds; round++ {
		s := newEndpointStack(t)
		ctx := t.Context()
		dept := s.seedDepartment(t, "ADM", "管理", "Admin")
		customRole, err := s.orgStore.CreateRole(ctx, store.CreateRoleInput{
			Code:        "extra_admin",
			NameJA:      "追加管理者",
			NameEN:      "Extra Admin",
			Permissions: []org.Permission{org.PermRBACManage},
			ActorID:     "00000000-0000-4000-8000-000000000001",
		})
		if err != nil {
			t.Fatalf("round %d: CreateRole: %v", round, err)
		}
		adminA := s.seedUser(t, "upd-a@ringi.local", "ValidPassphrase-2026!", "管理者A", "Admin A", dept.ID, org.TierDepartmentHead, "admin")
		_ = s.seedUser(t, "upd-b@ringi.local", "ValidPassphrase-2026!", "管理者B", "Admin B", dept.ID, org.TierDepartmentHead, "extra_admin")

		start := make(chan struct{})
		errs := make([]error, 2)
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			_, errs[0] = s.orgStore.DeactivateUser(ctx, adminA.ID, "00000000-0000-4000-8000-000000000001")
		}()
		go func() {
			defer wg.Done()
			<-start
			_, errs[1] = s.orgStore.UpdateRole(ctx, store.UpdateRoleInput{
				ID:          customRole.ID,
				NameJA:      customRole.NameJA,
				NameEN:      customRole.NameEN,
				Permissions: []org.Permission{org.PermAuditRead},
				ActorID:     "00000000-0000-4000-8000-000000000001",
			})
		}()
		close(start)
		wg.Wait()

		remaining := countActiveAdmins(t, s)
		succeeded := 0
		conflicts := 0
		for _, err := range errs {
			switch {
			case err == nil:
				succeeded++
			case errors.Is(err, org.ErrLastActiveAdmin):
				conflicts++
			}
		}
		if remaining == 0 {
			t.Fatalf("round %d: ZERO active admins left after concurrent UpdateRole+DeactivateUser (errs=%v)", round, errs)
		}
		if succeeded != 1 || conflicts != 1 || remaining != 1 {
			t.Fatalf("round %d: succeeded=%d conflicts=%d remaining=%d (errs=%v), want 1/1/1", round, succeeded, conflicts, remaining, errs)
		}
	}
}

func TestLastAdminGuard_ConcurrentDeleteRoleAndDeactivateNeverLeavesZeroAdmins(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping real-Postgres last-admin concurrency test in -short mode")
	}

	const rounds = 20
	for round := 1; round <= rounds; round++ {
		s := newEndpointStack(t)
		ctx := t.Context()
		dept := s.seedDepartment(t, "ADM", "管理", "Admin")
		customRole, err := s.orgStore.CreateRole(ctx, store.CreateRoleInput{
			Code:        "temp_custom_role",
			NameJA:      "一時ロール",
			NameEN:      "Temp Custom Role",
			Permissions: []org.Permission{org.PermRBACManage},
			ActorID:     "00000000-0000-4000-8000-000000000001",
		})
		if err != nil {
			t.Fatalf("round %d: CreateRole: %v", round, err)
		}
		onlyAdmin := s.seedUser(t, "del-a@ringi.local", "ValidPassphrase-2026!", "管理者A", "Admin A", dept.ID, org.TierDepartmentHead, "admin")

		start := make(chan struct{})
		errs := make([]error, 2)
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			errs[0] = s.orgStore.DeleteRole(ctx, customRole.ID, "00000000-0000-4000-8000-000000000001")
		}()
		go func() {
			defer wg.Done()
			<-start
			_, errs[1] = s.orgStore.DeactivateUser(ctx, onlyAdmin.ID, "00000000-0000-4000-8000-000000000001")
		}()
		close(start)
		wg.Wait()

		remaining := countActiveAdmins(t, s)
		if errs[0] != nil {
			t.Fatalf("round %d: DeleteRole(unassigned custom role) err = %v, want nil", round, errs[0])
		}
		if !errors.Is(errs[1], org.ErrLastActiveAdmin) {
			t.Fatalf("round %d: DeactivateUser(onlyAdmin) err = %v, want ErrLastActiveAdmin", round, errs[1])
		}
		if remaining != 1 {
			t.Fatalf("round %d: remaining active admins = %d, want 1", round, remaining)
		}
	}
}

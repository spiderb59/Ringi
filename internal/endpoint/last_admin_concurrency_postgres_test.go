package endpoint_test

import (
	"sync"
	"testing"

	"github.com/spiderb59/ringi/internal/org"
)

func TestLastAdminGuard_ConcurrentDeactivationNeverLeavesZeroAdmins(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping real-Postgres last-admin concurrency test in -short mode")
	}

	const rounds = 20
	for round := 1; round <= rounds; round++ {
		s := newEndpointStack(t)
		ctx := t.Context()
		dept := s.seedDepartment(t, "ADM", "管理", "Admin")
		adminA := s.seedUser(t, "admin-a@ringi.local", "ValidPassphrase-2026!", "管理者A", "Admin A", dept.ID, org.TierDepartmentHead, "admin")
		adminB := s.seedUser(t, "admin-b@ringi.local", "ValidPassphrase-2026!", "管理者B", "Admin B", dept.ID, org.TierDepartmentHead, "admin")

		// Concurrently deactivate BOTH of the last two active admins.
		start := make(chan struct{})
		errs := make([]error, 2)
		var wg sync.WaitGroup
		wg.Add(2)
		for i, targetID := range []string{adminA.ID, adminB.ID} {
			go func(idx int, uid string) {
				defer wg.Done()
				<-start
				_, errs[idx] = s.orgStore.DeactivateUser(ctx, uid, "00000000-0000-4000-8000-000000000001")
			}(i, targetID)
		}
		close(start)
		wg.Wait()

		var remaining int64
		if err := s.pool.QueryRow(ctx, `
			SELECT count(DISTINCT u.id)
			FROM users AS u
			JOIN user_roles AS ur ON ur.user_id = u.id
			JOIN role_permissions AS rp ON rp.role_id = ur.role_id
			WHERE u.is_active = true
			  AND rp.permission_code = 'rbac:manage'
		`).Scan(&remaining); err != nil {
			t.Fatalf("round %d: count active admins: %v", round, err)
		}

		succeeded := 0
		for _, err := range errs {
			if err == nil {
				succeeded++
			}
		}
		if remaining == 0 {
			t.Fatalf("round %d: ZERO active admins left after concurrent deactivation (succeeded=%d, errs=%v)", round, succeeded, errs)
		}
		if succeeded != 1 || remaining != 1 {
			t.Fatalf("round %d: succeeded=%d remaining=%d (errs=%v), want exactly 1 succeeded and 1 remaining", round, succeeded, remaining, errs)
		}
	}
}

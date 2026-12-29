package endpoint_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/org"
)

// TestLifecycleTransitions_BlockOnRequestRowLock deterministically proves both DecideStep and
// Withdraw serialize upfront on `SELECT ... FROM requests WHERE id = $1 FOR UPDATE` before mutating
// any step_instances row: while an external transaction holds the request row lock, the competing
// HTTP call must be observed waiting on Lock in pg_stat_activity with step_instances still untouched.
// Removing FOR UPDATE from GetRequestForUpdate makes this test fail 100% deterministically.
func TestLifecycleTransitions_BlockOnRequestRowLock(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping postgres integration test in -short mode")
	}

	doc := loadOpenAPIDoc(t)
	stack := newEndpointStack(t)
	ctx := t.Context()

	dept := stack.seedDepartment(t, "LOCK_DEPT", "ロック検証部", "Lock Dept")
	admin := stack.seedAndLoginMatrixUser(t, doc, "lock-admin@ringi.test", "管理者", "Admin", dept.ID, org.TierDepartmentHead, org.RoleCodeAdmin)
	mgr := stack.seedAndLoginMatrixUser(t, doc, "lock-mgr@ringi.test", "課長", "Manager", dept.ID, org.TierManager, "approver", "applicant")
	emp := stack.seedAndLoginMatrixUser(t, doc, "lock-emp@ringi.test", "社員", "Employee", dept.ID, org.TierEmployee, "applicant")

	if _, err := stack.orgStore.UpdateDepartment(ctx, org.UpdateDepartmentInput{
		ID:                      dept.ID,
		NameJA:                  dept.NameJA,
		NameEN:                  dept.NameEN,
		PrimarySectionChiefID:   &mgr.user.ID,
		PrimaryDepartmentHeadID: &admin.user.ID,
		IsActive:                true,
		ActorID:                 admin.user.ID,
	}); err != nil {
		t.Fatalf("assign leaders: %v", err)
	}

	typeRec := stack.doJSON(t, http.MethodPost, "/api/v1/admin/request-types", map[string]any{
		"code":          "LOCK_TYPE",
		"name_ja":       "ロック検証",
		"name_en":       "Lock Probe",
		"amount_policy": "none",
		"field_defs":    []map[string]any{},
		"is_active":     true,
	}, admin.cookies, admin.csrfHdr)
	requireStatus(t, typeRec, http.StatusCreated, "create LOCK_TYPE")
	var rt struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(typeRec.Body.Bytes(), &rt); err != nil {
		t.Fatalf("decode type: %v", err)
	}
	requireStatus(t, stack.doJSON(t, http.MethodPut, "/api/v1/admin/request-types/"+rt.ID+"/steps", map[string]any{
		"steps": []map[string]any{
			{"name_ja": "課長承認", "name_en": "Manager", "target_kind": "role", "target_role": "applicant_section_chief"},
		},
	}, admin.cookies, admin.csrfHdr), http.StatusOK, "set steps")

	createSubmitted := func(t *testing.T, title string) (string, string) {
		t.Helper()
		draft := stack.doJSON(t, http.MethodPost, "/api/v1/requests", map[string]any{
			"request_type_id": rt.ID,
			"title":           title,
		}, emp.cookies, emp.csrfHdr)
		requireStatus(t, draft, http.StatusCreated, "create draft "+title)
		var created struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(draft.Body.Bytes(), &created); err != nil {
			t.Fatalf("decode draft: %v", err)
		}
		sub := stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+created.ID+"/submit", nil, emp.cookies, emp.csrfHdr)
		requireStatus(t, sub, http.StatusOK, "submit "+title)
		stID := extractSteps(t, assertMatchesOpenAPISchema(t, doc, "RequestDetail", sub.Body.Bytes()))[0]["id"].(string)
		return created.ID, stID
	}

	cases := []struct {
		name   string
		fireFn func(reqID, stepID string) int
	}{
		{
			name: "DecideStep_approve_blocks_on_requests_FOR_UPDATE_before_mutating_steps",
			fireFn: func(reqID, stepID string) int {
				r := stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+reqID+"/steps/"+stepID+"/approve",
					map[string]any{"comment": "ロック待機中の承認"}, mgr.cookies, mgr.csrfHdr)
				return r.Code
			},
		},
		{
			name: "Withdraw_blocks_on_requests_FOR_UPDATE_before_cancelling_steps",
			fireFn: func(reqID, _ string) int {
				r := stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+reqID+"/withdraw",
					map[string]any{"reason": "ロック待機中の取り下げ検証理由です"}, emp.cookies, emp.csrfHdr)
				return r.Code
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reqID, stepID := createSubmitted(t, tc.name)

			holder, err := stack.pool.Begin(ctx)
			if err != nil {
				t.Fatalf("begin lock holder: %v", err)
			}
			released := false
			defer func() {
				if !released {
					_ = holder.Rollback(ctx)
				}
			}()
			if _, err := holder.Exec(ctx, `SELECT 1 FROM requests WHERE id = $1::uuid FOR UPDATE`, reqID); err != nil {
				t.Fatalf("hold request row lock: %v", err)
			}

			done := make(chan int, 1)
			go func() {
				done <- tc.fireFn(reqID, stepID)
			}()

			// Note: sqlc prepends `-- name: GetRequestForUpdate :one\n` to the query text,
			// so match `%FROM requests WHERE id = $1 FOR UPDATE%` inside current_database().
			deadline := time.Now().Add(4 * time.Second)
			blockedOnSelect := false
			for time.Now().Before(deadline) && !blockedOnSelect {
				if err := stack.pool.QueryRow(ctx, `
					SELECT EXISTS (
						SELECT 1
						FROM pg_stat_activity
						WHERE datname = current_database()
						  AND wait_event_type = 'Lock'
						  AND state = 'active'
						  AND query LIKE '%FROM requests WHERE id = $1 FOR UPDATE%'
					)`).Scan(&blockedOnSelect); err != nil {
					t.Fatalf("query pg_stat_activity: %v", err)
				}
				if !blockedOnSelect {
					time.Sleep(15 * time.Millisecond)
				}
			}

			// Verify step_instances was NOT mutated prior to acquiring the request row lock!
			var stepStatus string
			if err := stack.pool.QueryRow(ctx, `SELECT status FROM step_instances WHERE id = $1::uuid`, stepID).Scan(&stepStatus); err != nil {
				t.Fatalf("query step status while lock held: %v", err)
			}
			if !blockedOnSelect {
				t.Fatalf("%s was never observed waiting on `SELECT ... FROM requests WHERE id = $1 FOR UPDATE` (step status=%q)", tc.name, stepStatus)
			}
			if stepStatus != "active" {
				t.Fatalf("step mutated to %q BEFORE request row lock was released", stepStatus)
			}

			select {
			case code := <-done:
				t.Fatalf("%s returned %d while request row lock was still held", tc.name, code)
			default:
			}

			if err := holder.Commit(ctx); err != nil {
				t.Fatalf("release request row lock: %v", err)
			}
			released = true

			select {
			case code := <-done:
				if code != http.StatusOK {
					t.Fatalf("%s after lock release = %d, want 200", tc.name, code)
				}
			case <-time.After(5 * time.Second):
				t.Fatalf("%s did not complete after lock release", tc.name)
			}
		})
	}
}

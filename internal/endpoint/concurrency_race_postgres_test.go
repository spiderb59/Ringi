package endpoint_test

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/spiderb59/ringi/internal/org"
)

func TestConcurrentStepTransitionRace_SelectForUpdateInvariants(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("skipping postgres integration test in -short mode")
	}

	doc := loadOpenAPIDoc(t)
	stack := newEndpointStack(t)
	ctx := t.Context()

	sales := stack.seedDepartment(t, "RACE_SALES", "並行検証営業部", "Race Sales")
	fin := stack.seedDepartment(t, "RACE_FIN", "並行検証経理部", "Race Finance")

	sysAdmin := stack.seedAndLoginMatrixUser(t, doc, "race-admin@ringi.test", "システム管理者", "Race Admin", sales.ID, org.TierDepartmentHead, org.RoleCodeAdmin)
	salesHead := stack.seedAndLoginMatrixUser(t, doc, "race-head@ringi.test", "営業部長", "Sales Head", sales.ID, org.TierDepartmentHead, "approver", "applicant")
	salesMgr := stack.seedAndLoginMatrixUser(t, doc, "race-mgr@ringi.test", "営業課長", "Sales Manager", sales.ID, org.TierManager, "approver", "applicant")
	proxyMgr := stack.seedAndLoginMatrixUser(t, doc, "race-proxy@ringi.test", "代理課長", "Proxy Manager", fin.ID, org.TierManager, "approver", "applicant")
	finApprover := stack.seedAndLoginMatrixUser(t, doc, "race-fin@ringi.test", "経理承認者", "Finance Approver", fin.ID, org.TierManager, "approver", "applicant")
	applicant := stack.seedAndLoginMatrixUser(t, doc, "race-app@ringi.test", "営業申請者", "Sales Applicant", sales.ID, org.TierEmployee, "applicant")

	if _, err := stack.pool.Exec(ctx, `UPDATE users SET is_finance_approver = false WHERE is_finance_approver = true`); err != nil {
		t.Fatalf("reset finance approvers: %v", err)
	}
	if _, err := stack.pool.Exec(ctx, `UPDATE users SET is_finance_approver = true WHERE id = $1::uuid`, finApprover.user.ID); err != nil {
		t.Fatalf("set finance approver: %v", err)
	}
	if _, err := stack.orgStore.UpdateDepartment(ctx, org.UpdateDepartmentInput{
		ID:                      sales.ID,
		NameJA:                  sales.NameJA,
		NameEN:                  sales.NameEN,
		PrimarySectionChiefID:   &salesMgr.user.ID,
		PrimaryDepartmentHeadID: &salesHead.user.ID,
		IsActive:                true,
		ActorID:                 sysAdmin.user.ID,
	}); err != nil {
		t.Fatalf("assign sales leaders: %v", err)
	}

	// Single-step chain: every competing mutation is terminal, so exactly one winner is the true serial invariant.
	typeRec := stack.doJSON(t, http.MethodPost, "/api/v1/admin/request-types", map[string]any{
		"code":          "RACE_EXPENSE",
		"name_ja":       "並行競合検証経費",
		"name_en":       "Concurrency Race Expense",
		"amount_policy": "required",
		"field_defs":    []map[string]any{},
		"is_active":     true,
	}, sysAdmin.cookies, sysAdmin.csrfHdr)
	requireStatus(t, typeRec, http.StatusCreated, "create RACE_EXPENSE")
	var rt struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(typeRec.Body.Bytes(), &rt); err != nil {
		t.Fatalf("decode request type: %v", err)
	}
	stepsRec := stack.doJSON(t, http.MethodPut, "/api/v1/admin/request-types/"+rt.ID+"/steps", map[string]any{
		"steps": []map[string]any{
			{"name_ja": "課長承認", "name_en": "Manager Approval", "target_kind": "role", "target_role": "applicant_section_chief"},
		},
	}, sysAdmin.cookies, sysAdmin.csrfHdr)
	requireStatus(t, stepsRec, http.StatusOK, "configure RACE_EXPENSE steps")

	// Disable the in-process HTTP rate limiter is already default in newEndpointStack (RateLimiter nil),
	// ensuring every concurrent goroutine reaches the PostgreSQL SELECT ... FOR UPDATE boundary directly.
	const rounds = 25

	type contestantResult struct {
		action string
		code   int
		body   string
	}

	for round := range rounds {
		t.Run(fmt.Sprintf("round_%02d", round+1), func(t *testing.T) {
			now := stack.clock.Now()

			// 1. Create fresh active delegation salesMgr -> proxyMgr for this round.
			delRec := stack.doJSON(t, http.MethodPost, "/api/v1/delegations", map[string]any{
				"delegate_id": proxyMgr.user.ID,
				"starts_at":   now.Add(-1 * time.Hour).Format(time.RFC3339),
				"ends_at":     now.Add(24 * time.Hour).Format(time.RFC3339),
				"reason":      fmt.Sprintf("Round %d proxy window", round+1),
			}, salesMgr.cookies, salesMgr.csrfHdr)
			requireStatus(t, delRec, http.StatusCreated, "create round delegation")
			var del struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(delRec.Body.Bytes(), &del); err != nil {
				t.Fatalf("decode delegation: %v", err)
			}

			// 2. Create and submit a fresh 2-step request so Step 1 is active and Step 2 is pending.
			draftRec := stack.doJSON(t, http.MethodPost, "/api/v1/requests", map[string]any{
				"request_type_id": rt.ID,
				"title":           fmt.Sprintf("並行トランザクション競合検証 #%d", round+1),
				"amount_yen":      55_000,
			}, applicant.cookies, applicant.csrfHdr)
			requireStatus(t, draftRec, http.StatusCreated, "create draft")
			var created struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(draftRec.Body.Bytes(), &created); err != nil {
				t.Fatalf("decode draft: %v", err)
			}

			subRec := stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+created.ID+"/submit", nil, applicant.cookies, applicant.csrfHdr)
			requireStatus(t, subRec, http.StatusOK, "submit request")
			steps := extractSteps(t, assertMatchesOpenAPISchema(t, doc, "RequestDetail", subRec.Body.Bytes()))
			if len(steps) != 1 {
				t.Fatalf("expected 1 step, got %d", len(steps))
			}
			step1ID := steps[0]["id"].(string)

			// 3. Fire 6 competing operations simultaneously on the SAME active step + delegation:
			//    - direct_approve (salesMgr)
			//    - direct_approve_dup (salesMgr duplicate click)
			//    - direct_reject (salesMgr)
			//    - direct_return (salesMgr)
			//    - applicant_withdraw (applicant)
			//    - proxy_approve (proxyMgr)
			//    - revoke_delegation (salesMgr revoking proxyMgr simultaneously!)
			type opSpec struct {
				name    string
				isState bool
				run     func() (int, string)
			}
			ops := []opSpec{
				{
					name:    "direct_approve",
					isState: true,
					run: func() (int, string) {
						r := stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+created.ID+"/steps/"+step1ID+"/approve",
							map[string]any{"comment": "課長による直接承認"}, salesMgr.cookies, salesMgr.csrfHdr)
						return r.Code, r.Body.String()
					},
				},
				{
					name:    "direct_approve_dup",
					isState: true,
					run: func() (int, string) {
						r := stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+created.ID+"/steps/"+step1ID+"/approve",
							map[string]any{"comment": "課長による重複承認クリック"}, salesMgr.cookies, salesMgr.csrfHdr)
						return r.Code, r.Body.String()
					},
				},
				{
					name:    "direct_reject",
					isState: true,
					run: func() (int, string) {
						r := stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+created.ID+"/steps/"+step1ID+"/reject",
							map[string]any{"comment": "予算超過および仕様未確定のため却下します。"}, salesMgr.cookies, salesMgr.csrfHdr)
						return r.Code, r.Body.String()
					},
				},
				{
					name:    "direct_return",
					isState: true,
					run: func() (int, string) {
						r := stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+created.ID+"/steps/"+step1ID+"/return",
							map[string]any{"comment": "相見積もりの内訳を追記して再提出してください。"}, salesMgr.cookies, salesMgr.csrfHdr)
						return r.Code, r.Body.String()
					},
				},
				{
					name:    "applicant_withdraw",
					isState: true,
					run: func() (int, string) {
						r := stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+created.ID+"/withdraw",
							map[string]any{"reason": "発注先変更のため一度本申請を取り下げます。"}, applicant.cookies, applicant.csrfHdr)
						return r.Code, r.Body.String()
					},
				},
				{
					name:    "proxy_approve",
					isState: true,
					run: func() (int, string) {
						r := stack.doJSON(t, http.MethodPost, "/api/v1/requests/"+created.ID+"/steps/"+step1ID+"/approve",
							map[string]any{"comment": "代理承認者として承認いたします。"}, proxyMgr.cookies, proxyMgr.csrfHdr)
						return r.Code, r.Body.String()
					},
				},
				{
					name:    "revoke_delegation",
					isState: false,
					run: func() (int, string) {
						r := stack.doJSON(t, http.MethodDelete, "/api/v1/delegations/"+del.ID,
							nil, salesMgr.cookies, salesMgr.csrfHdr)
						return r.Code, r.Body.String()
					},
				},
			}

			results := make([]contestantResult, len(ops))
			start := make(chan struct{})
			var wg sync.WaitGroup
			for idx, op := range ops {
				wg.Add(1)
				go func(i int, spec opSpec) {
					defer wg.Done()
					<-start
					code, body := spec.run()
					results[i] = contestantResult{action: spec.name, code: code, body: body}
				}(idx, op)
			}
			close(start)
			wg.Wait()

			// 4. Assert zero 5xx/deadlocks and strictly ONE state-transition winner across all 6 competing state mutations!
			var winners []string
			for i, res := range results {
				if !ops[i].isState {
					if res.code != http.StatusNoContent {
						t.Fatalf("revoke_delegation status = %d, want 204; body=%s", res.code, res.body)
					}
					continue
				}
				switch res.code {
				case http.StatusOK:
					winners = append(winners, res.action)
				case http.StatusConflict:
					// Expected losing status when another transition committed first.
				case http.StatusNotFound, http.StatusForbidden:
					// Allowed ONLY for proxy_approve if revoke_delegation committed before proxy_approve inspected delegations.
					if res.action != "proxy_approve" {
						t.Fatalf("unexpected %d for non-proxy action %s: %s", res.code, res.action, res.body)
					}
				default:
					t.Fatalf("unexpected status %d for %s: %s", res.code, res.action, res.body)
				}
			}

			if len(winners) != 1 {
				t.Fatalf("expected strictly 1 state-transition winner, got %d (%v); full results=%+v", len(winners), winners, results)
			}
			winner := winners[0]

			// 5. Verify PostgreSQL state + step_instances + audit_events invariants match the single winning operation!
			var reqStatus string
			var activeStep, decidedAt, withdrawnAt sql.NullString
			if err := stack.pool.QueryRow(ctx, `
				SELECT status, active_step_id::text, decided_at::text, withdrawn_at::text
				FROM requests WHERE id = $1::uuid
			`, created.ID).Scan(&reqStatus, &activeStep, &decidedAt, &withdrawnAt); err != nil {
				t.Fatalf("query request state: %v", err)
			}

			var s1Status string
			var s1ActedBy, s1OnBehalf sql.NullString
			if err := stack.pool.QueryRow(ctx, `
				SELECT status, acted_by_user_id::text, acted_on_behalf_of_id::text
				FROM step_instances WHERE id = $1::uuid
			`, step1ID).Scan(&s1Status, &s1ActedBy, &s1OnBehalf); err != nil {
				t.Fatalf("query step 1: %v", err)
			}

			var decisionAuditCount int
			if err := stack.pool.QueryRow(ctx, `
				SELECT count(*)
				FROM audit_events
				WHERE entity_id = $1::uuid
				  AND event_type IN ('step.approved', 'step.rejected', 'step.returned', 'request.withdrawn')
			`, created.ID).Scan(&decisionAuditCount); err != nil {
				t.Fatalf("count decision audit events: %v", err)
			}
			if decisionAuditCount != 1 {
				t.Fatalf("expected strictly 1 step/withdraw audit event for winner %s, got %d", winner, decisionAuditCount)
			}

			if activeStep.Valid {
				t.Fatalf("winner %s: terminal transition must clear active_step_id, got %v", winner, activeStep)
			}
			switch winner {
			case "direct_approve", "direct_approve_dup":
				if reqStatus != "approved" || !decidedAt.Valid || s1Status != "approved" {
					t.Fatalf("winner %s: request=%s decided=%v step=%s, want approved/approved", winner, reqStatus, decidedAt, s1Status)
				}
				if s1ActedBy.String != salesMgr.user.ID || s1OnBehalf.Valid {
					t.Fatalf("winner %s: acted_by=%v on_behalf=%v, want (%s, NULL)", winner, s1ActedBy, s1OnBehalf, salesMgr.user.ID)
				}
			case "proxy_approve":
				if reqStatus != "approved" || !decidedAt.Valid || s1Status != "approved" {
					t.Fatalf("winner proxy_approve: request=%s decided=%v step=%s", reqStatus, decidedAt, s1Status)
				}
				if s1ActedBy.String != proxyMgr.user.ID || !s1OnBehalf.Valid || s1OnBehalf.String != salesMgr.user.ID {
					t.Fatalf("winner proxy_approve: acted_by=%v on_behalf=%v, want (%s, %s)", s1ActedBy, s1OnBehalf, proxyMgr.user.ID, salesMgr.user.ID)
				}
			case "direct_reject":
				if reqStatus != "rejected" || !decidedAt.Valid || s1Status != "rejected" {
					t.Fatalf("winner direct_reject: request=%s decided=%v step=%s", reqStatus, decidedAt, s1Status)
				}
			case "direct_return":
				if reqStatus != "returned" || s1Status != "returned" {
					t.Fatalf("winner direct_return: request=%s step=%s", reqStatus, s1Status)
				}
			case "applicant_withdraw":
				if reqStatus != "withdrawn" || !withdrawnAt.Valid || s1Status != "cancelled" {
					t.Fatalf("winner applicant_withdraw: request=%s withdrawn=%v step=%s", reqStatus, withdrawnAt, s1Status)
				}
			}
		})
	}
}

package endpoint_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
)

func TestTierLabels_OptimisticConcurrencyPreventsLostUpdates(t *testing.T) {
	t.Parallel()
	stack := newEndpointStack(t)
	doc := loadOpenAPIDoc(t)

	dept := stack.seedDepartment(t, "TLOCK", "階層部", "Tier Dept")
	admin := stack.seedUser(t, "tier.admin@example.com", adminPW, "階層 管理者", "Tier Admin", dept.ID, org.TierDepartmentHead, "admin")
	adminCk, adminCSRF := stack.loginWithEmailOTP(t, doc, admin.Email, adminPW)
	hdr := map[string]string{httpapi.CSRFHeaderName: adminCSRF}

	// Both writers read version 1.
	get1 := stack.doJSON(t, http.MethodGet, "/api/v1/tier-labels", nil, []*http.Cookie{adminCk}, nil)
	requireStatus(t, get1, http.StatusOK, "GET tier-labels initial")
	initial := assertMatchesOpenAPISchema(t, doc, "TierLabelsResponse", get1.Body.Bytes())
	if int(initial["version"].(float64)) != 1 {
		t.Fatalf("initial version = %v, want 1", initial["version"])
	}

	// Writer A saves with version 1 -> 200, version becomes 2.
	putA := stack.doJSON(t, http.MethodPut, "/api/v1/admin/tier-labels", map[string]any{
		"version": 1,
		"manager": map[string]any{"ja": "リーダー", "en": "Team Lead"},
	}, []*http.Cookie{adminCk}, hdr)
	requireStatus(t, putA, http.StatusOK, "writer A PUT tier-labels")
	afterA := assertMatchesOpenAPISchema(t, doc, "TierLabelsResponse", putA.Body.Bytes())
	if int(afterA["version"].(float64)) != 2 {
		t.Fatalf("after A version = %v, want 2", afterA["version"])
	}
	auditsAfterA := len(queryAuditRowsByType(t, stack, "admin.tier_labels_updated"))

	// Writer B saves with stale version 1 -> 409 Conflict with current_version=2, no DB/audit write.
	putB := stack.doJSON(t, http.MethodPut, "/api/v1/admin/tier-labels", map[string]any{
		"version": 1,
		"manager": map[string]any{"ja": "上書き失敗", "en": "Stale Write"},
	}, []*http.Cookie{adminCk}, hdr)
	requireStatus(t, putB, http.StatusConflict, "writer B stale PUT tier-labels")
	var conflictBody struct {
		Error struct {
			Code           string `json:"code"`
			CurrentVersion int    `json:"current_version"`
		} `json:"error"`
	}
	if err := json.Unmarshal(putB.Body.Bytes(), &conflictBody); err != nil {
		t.Fatalf("decode 409 body: %v", err)
	}
	if conflictBody.Error.Code != "conflict" || conflictBody.Error.CurrentVersion != 2 {
		t.Fatalf("unexpected 409 body: %s", putB.Body.String())
	}
	if got := len(queryAuditRowsByType(t, stack, "admin.tier_labels_updated")); got != auditsAfterA {
		t.Fatalf("stale 409 PUT wrote audit row: before=%d after=%d", auditsAfterA, got)
	}

	// Verify Writer A's labels are completely intact.
	getFinal := stack.doJSON(t, http.MethodGet, "/api/v1/tier-labels", nil, []*http.Cookie{adminCk}, nil)
	final := assertMatchesOpenAPISchema(t, doc, "TierLabelsResponse", getFinal.Body.Bytes())
	mgrLbl := final["manager"].(map[string]any)["label"].(map[string]any)
	if mgrLbl["en"] != "Team Lead" || int(final["version"].(float64)) != 2 {
		t.Fatalf("writer A state corrupted: %+v", final)
	}
}

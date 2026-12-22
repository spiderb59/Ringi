package endpoint_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/spiderb59/ringi/internal/org"
)

func TestUserDirectory_PaginationSearchSafeProjectionAndValidation(t *testing.T) {
	t.Parallel()
	stack := newEndpointStack(t)
	doc := loadOpenAPIDoc(t)

	dept := stack.seedDepartment(t, "DIR", "名簿部", "Directory Dept")
	admin := stack.seedUser(t, "dir.admin@example.com", adminPW, "名簿 管理者", "Dir Admin", dept.ID, org.TierDepartmentHead, "admin")
	for i := range 24 {
		email := fmt.Sprintf("dir.member.%02d@example.com", i)
		nameJA := fmt.Sprintf("名簿社員 %02d", i)
		nameEN := fmt.Sprintf("DirMember %02d", i)
		if i == 3 {
			nameJA = "特殊検索 太郎"
			nameEN = "Special_50% Target"
		}
		stack.seedUser(t, email, adminPW, nameJA, nameEN, dept.ID, org.TierEmployee, "applicant")
	}

	sessCk, _ := stack.loginWithEmailOTP(t, doc, admin.Email, adminPW)

	// Page 1 (default limit=20)
	rec1 := stack.doJSON(t, http.MethodGet, "/api/v1/users/directory", nil, []*http.Cookie{sessCk}, nil)
	if rec1.Code != http.StatusOK {
		t.Fatalf("GET directory p1 = %d (%s), want 200", rec1.Code, rec1.Body.String())
	}
	body1 := assertMatchesOpenAPISchema(t, doc, "UserDirectoryListResponse", rec1.Body.Bytes())
	users1 := body1["users"].([]any)
	total := int(body1["total"].(float64))
	if total != 25 || len(users1) != 20 {
		t.Fatalf("p1 total=%d len=%d, want 25 and 20", total, len(users1))
	}
	// Safe projection: no email, roles, or passkey_count exposed.
	first := users1[0].(map[string]any)
	for _, forbidden := range []string{"email", "roles", "passkey_count"} {
		if _, exists := first[forbidden]; exists {
			t.Fatalf("directory item leaks forbidden field %q", forbidden)
		}
	}

	// Page 2 (offset=20) disjoint from Page 1
	rec2 := stack.doJSON(t, http.MethodGet, "/api/v1/users/directory?offset=20", nil, []*http.Cookie{sessCk}, nil)
	if rec2.Code != http.StatusOK {
		t.Fatalf("GET directory p2 = %d (%s), want 200", rec2.Code, rec2.Body.String())
	}
	body2 := assertMatchesOpenAPISchema(t, doc, "UserDirectoryListResponse", rec2.Body.Bytes())
	users2 := body2["users"].([]any)
	if len(users2) != 5 {
		t.Fatalf("p2 len=%d, want 5", len(users2))
	}
	seen := make(map[string]bool, total)
	for _, raw := range append(users1, users2...) {
		id := raw.(map[string]any)["id"].(string)
		if seen[id] {
			t.Fatalf("duplicate user id %s across pages", id)
		}
		seen[id] = true
	}

	// Offset beyond end returns empty array with full total.
	recEnd := stack.doJSON(t, http.MethodGet, "/api/v1/users/directory?offset=100", nil, []*http.Cookie{sessCk}, nil)
	bodyEnd := assertMatchesOpenAPISchema(t, doc, "UserDirectoryListResponse", recEnd.Body.Bytes())
	if len(bodyEnd["users"].([]any)) != 0 || int(bodyEnd["total"].(float64)) != 25 {
		t.Fatalf("offset beyond end unexpected body: %v", bodyEnd)
	}

	// Search EN/JA + literal % and _
	for _, q := range []string{"特殊検索", "Special_50%"} {
		rec := stack.doJSON(t, http.MethodGet, "/api/v1/users/directory?search="+url.QueryEscape(q), nil, []*http.Cookie{sessCk}, nil)
		body := assertMatchesOpenAPISchema(t, doc, "UserDirectoryListResponse", rec.Body.Bytes())
		if int(body["total"].(float64)) != 1 {
			t.Fatalf("search %q total = %v, want 1", q, body["total"])
		}
	}

	// 422 negatives
	for _, bad := range []string{
		"limit=0",
		"limit=101",
		"offset=-1",
		"search=" + strings.Repeat("a", 101),
	} {
		rec := stack.doJSON(t, http.MethodGet, "/api/v1/users/directory?"+bad, nil, []*http.Cookie{sessCk}, nil)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("GET /api/v1/users/directory?%s = %d, want 422", bad, rec.Code)
		}
	}
}

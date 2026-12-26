package endpoint_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
)

func TestAdminLists_PaginationSearchSortAndValidation(t *testing.T) {
	t.Parallel()
	stack := newEndpointStack(t)
	doc := loadOpenAPIDoc(t)

	deptMain := stack.seedDepartment(t, "MAIN", "本社管理", "Main HQ")
	deptSpecial := stack.seedDepartment(t, "LIT_100%", "特殊文字部", "Literal 100% Dept")
	admin := stack.seedUser(t, "pager.admin@example.com", adminPW, "ページ 管理者", "Pager Admin", deptMain.ID, org.TierDepartmentHead, "admin")

	// Seed 24 additional users (25 total) so default limit=20 spans 2 pages.
	for i := range 24 {
		email := fmt.Sprintf("member.%02d@example.com", i)
		nameJA := fmt.Sprintf("社員 %02d", i)
		nameEN := fmt.Sprintf("Member %02d", i)
		if i == 5 {
			nameJA = "特殊検索 太郎"
			nameEN = "Unique_50% Target"
		}
		targetDept := deptMain.ID
		if i%2 == 0 {
			targetDept = deptSpecial.ID
		}
		stack.seedUser(t, email, staffPW, nameJA, nameEN, targetDept, org.TierEmployee, "applicant")
	}

	adminCk, adminCSRF := stack.loginWithEmailOTP(t, doc, admin.Email, adminPW)
	adminHdr := map[string]string{httpapi.CSRFHeaderName: adminCSRF}
	ck := []*http.Cookie{adminCk}

	t.Run("users_pages_disjoint_union_equals_total_and_offset_beyond_end", func(t *testing.T) {
		p1Rec := stack.doJSON(t, http.MethodGet, "/api/v1/admin/users?sort=email", nil, ck, adminHdr)
		requireStatus(t, p1Rec, http.StatusOK, "GET users page 1")
		p1 := assertMatchesOpenAPISchema(t, doc, "AdminUserListResponse", p1Rec.Body.Bytes())
		if p1["total"].(float64) != 25 || p1["limit"].(float64) != 20 || p1["offset"].(float64) != 0 {
			t.Fatalf("unexpected page 1 meta: total=%v limit=%v offset=%v", p1["total"], p1["limit"], p1["offset"])
		}
		p1Items := p1["users"].([]any)
		if len(p1Items) != 20 {
			t.Fatalf("page 1 count = %d, want 20", len(p1Items))
		}

		p2Rec := stack.doJSON(t, http.MethodGet, "/api/v1/admin/users?sort=email&limit=20&offset=20", nil, ck, adminHdr)
		requireStatus(t, p2Rec, http.StatusOK, "GET users page 2")
		p2 := assertMatchesOpenAPISchema(t, doc, "AdminUserListResponse", p2Rec.Body.Bytes())
		p2Items := p2["users"].([]any)
		if len(p2Items) != 5 {
			t.Fatalf("page 2 count = %d, want 5", len(p2Items))
		}

		seen := make(map[string]struct{}, 25)
		for _, item := range append(p1Items, p2Items...) {
			id := item.(map[string]any)["id"].(string)
			if _, dup := seen[id]; dup {
				t.Fatalf("duplicate user id %q across pages", id)
			}
			seen[id] = struct{}{}
		}
		if len(seen) != 25 {
			t.Fatalf("union count = %d, want 25", len(seen))
		}

		beyondRec := stack.doJSON(t, http.MethodGet, "/api/v1/admin/users?limit=20&offset=100", nil, ck, adminHdr)
		requireStatus(t, beyondRec, http.StatusOK, "GET users offset beyond end")
		beyond := assertMatchesOpenAPISchema(t, doc, "AdminUserListResponse", beyondRec.Body.Bytes())
		if len(beyond["users"].([]any)) != 0 || beyond["total"].(float64) != 25 {
			t.Fatalf("offset beyond end unexpected: users=%d total=%v", len(beyond["users"].([]any)), beyond["total"])
		}
	})

	t.Run("search_en_ja_case_insensitive_literal_wildcards_and_no_match", func(t *testing.T) {
		// Users: EN case-insensitive, JA match, literal % and _, no-match.
		cases := []struct {
			path      string
			field     string
			schema    string
			wantTotal float64
		}{
			{"/api/v1/admin/users?search=" + url.QueryEscape("unique_50%"), "users", "AdminUserListResponse", 1},
			{"/api/v1/admin/users?search=" + url.QueryEscape("特殊検索"), "users", "AdminUserListResponse", 1},
			{"/api/v1/admin/users?search=" + url.QueryEscape("%"), "users", "AdminUserListResponse", 1},
			{"/api/v1/admin/users?search=" + url.QueryEscape("NO_SUCH_USER_XYZ"), "users", "AdminUserListResponse", 0},
			{"/api/v1/admin/users?department_id=" + deptSpecial.ID + "&search=" + url.QueryEscape("member.") + "&limit=5&offset=0", "users", "AdminUserListResponse", 12},
			{"/api/v1/admin/departments?search=" + url.QueryEscape("100%"), "departments", "AdminDepartmentListResponse", 1},
			{"/api/v1/admin/departments?search=" + url.QueryEscape("特殊文字"), "departments", "AdminDepartmentListResponse", 1},
			{"/api/v1/admin/departments?search=" + url.QueryEscape("lit_100"), "departments", "AdminDepartmentListResponse", 1},
			{"/api/v1/admin/departments?search=" + url.QueryEscape("NO_SUCH_DEPT"), "departments", "AdminDepartmentListResponse", 0},
			{"/api/v1/admin/rbac/roles?search=" + url.QueryEscape("admin"), "roles", "RoleListResponse", 2}, // admin + workflow_admin
			{"/api/v1/admin/rbac/roles?search=" + url.QueryEscape("内部監査"), "roles", "RoleListResponse", 1},
			{"/api/v1/admin/rbac/roles?search=" + url.QueryEscape("%"), "roles", "RoleListResponse", 0},
		}
		for _, tc := range cases {
			rec := stack.doJSON(t, http.MethodGet, tc.path, nil, ck, adminHdr)
			requireStatus(t, rec, http.StatusOK, "GET "+tc.path)
			body := assertMatchesOpenAPISchema(t, doc, tc.schema, rec.Body.Bytes())
			if body["total"].(float64) != tc.wantTotal {
				t.Fatalf("GET %s total = %v, want %v", tc.path, body["total"], tc.wantTotal)
			}
		}
	})

	t.Run("invalid_pagination_search_and_sort_return_422", func(t *testing.T) {
		longSearch := url.QueryEscape(strings.Repeat("a", 101))
		badPaths := []string{
			"/api/v1/admin/users?limit=0",
			"/api/v1/admin/users?limit=101",
			"/api/v1/admin/users?limit=abc",
			"/api/v1/admin/users?offset=-1",
			"/api/v1/admin/users?offset=abc",
			"/api/v1/admin/users?sort=password_hash",
			"/api/v1/admin/users?search=" + longSearch,
			"/api/v1/admin/departments?limit=0",
			"/api/v1/admin/departments?sort=unknown",
			"/api/v1/admin/rbac/roles?limit=101",
			"/api/v1/admin/rbac/roles?offset=-5",
			"/api/v1/admin/rbac/roles?sort=invalid",
		}
		for _, p := range badPaths {
			rec := stack.doJSON(t, http.MethodGet, p, nil, ck, adminHdr)
			requireStatus(t, rec, http.StatusUnprocessableEntity, "invalid query "+p)
			assertMatchesOpenAPISchema(t, doc, "ErrorResponse", rec.Body.Bytes())
		}
	})
}

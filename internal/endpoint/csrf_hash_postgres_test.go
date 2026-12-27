package endpoint_test

import (
	"bytes"
	"context"
	"net/http"
	"testing"

	"github.com/spiderb59/ringi/internal/auth"
	"github.com/spiderb59/ringi/internal/httpapi"
	"github.com/spiderb59/ringi/internal/org"
)

func TestCSRFTokenHashedAtRestAndVerifiedOnWrite(t *testing.T) {
	t.Parallel()
	stack := newEndpointStack(t)
	doc := loadOpenAPIDoc(t)
	ctx := context.Background()

	dept := stack.seedDepartment(t, "CSRF", "CSRF部", "CSRF Dept")
	admin := stack.seedUser(t, "csrf.admin@example.com", adminPW, "CSRF 管理者", "CSRF Admin", dept.ID, org.TierDepartmentHead, "admin")
	sessCk, csrf := stack.loginWithEmailOTP(t, doc, admin.Email, adminPW)

	// Valid CSRF token succeeds.
	okRec := stack.doJSON(t, http.MethodPut, "/api/v1/auth/me/preferences",
		map[string]string{"locale": "en"},
		[]*http.Cookie{sessCk},
		map[string]string{httpapi.CSRFHeaderName: csrf},
	)
	if okRec.Code != http.StatusOK {
		t.Fatalf("PUT preferences with valid CSRF = %d (%s), want 200", okRec.Code, okRec.Body.String())
	}

	// Wrong CSRF token is rejected with 403.
	badRec := stack.doJSON(t, http.MethodPut, "/api/v1/auth/me/preferences",
		map[string]string{"locale": "ja"},
		[]*http.Cookie{sessCk},
		map[string]string{httpapi.CSRFHeaderName: "wrong-csrf-token"},
	)
	if badRec.Code != http.StatusForbidden {
		t.Fatalf("PUT preferences with wrong CSRF = %d (%s), want 403", badRec.Code, badRec.Body.String())
	}

	// DB stores only the 32-byte SHA-256 digest and never the plaintext CSRF token.
	var storedHash []byte
	if err := stack.pool.QueryRow(ctx, `SELECT csrf_token_hash FROM sessions ORDER BY created_at DESC LIMIT 1`).Scan(&storedHash); err != nil {
		t.Fatalf("select csrf_token_hash: %v", err)
	}
	if len(storedHash) != 32 {
		t.Fatalf("csrf_token_hash length = %d, want 32", len(storedHash))
	}
	if bytes.Contains(storedHash, []byte(csrf)) {
		t.Fatal("stored csrf_token_hash contains plaintext CSRF token")
	}
	wantHash := auth.HashCSRFToken(csrf)
	if !bytes.Equal(storedHash, wantHash) {
		t.Fatalf("stored csrf_token_hash mismatch: got %x, want %x", storedHash, wantHash)
	}
}

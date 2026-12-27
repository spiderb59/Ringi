package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/spiderb59/ringi/internal/httpapi"
)

func TestSecurityHeadersMiddleware(t *testing.T) {
	srv := httpapi.NewServer(fakeMetaStore{}, nil, httpapi.Config{Environment: "development", Version: "test"})

	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{name: "healthz", path: "/healthz", wantStatus: http.StatusOK},
		{name: "meta", path: "/api/v1/meta", wantStatus: http.StatusOK},
		{name: "not found", path: "/api/v1/does-not-exist", wantStatus: http.StatusNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			for header, want := range map[string]string{
				"X-Content-Type-Options": "nosniff",
				"Referrer-Policy":        "strict-origin-when-cross-origin",
				"X-Frame-Options":        "DENY",
			} {
				if got := rec.Header().Get(header); got != want {
					t.Errorf("%s = %q, want %q", header, got, want)
				}
			}
		})
	}
}
